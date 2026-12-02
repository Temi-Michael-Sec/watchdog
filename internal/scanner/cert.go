package scanner

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"time"
)

// CertStatus is the verdict the dashboard renders as a colour.
type CertStatus string

const (
	CertOK       CertStatus = "ok"
	CertExpiring CertStatus = "expiring"
	CertExpired  CertStatus = "expired"
	CertMismatch CertStatus = "mismatch"
	// CertUntrusted covers a chain that does not lead to a trusted root:
	// self-signed, an unknown CA, or a missing intermediate. The dates can be
	// perfectly valid and the browser will still refuse to load the page.
	CertUntrusted   CertStatus = "untrusted"
	CertUnreachable CertStatus = "unreachable"
)

// ExpiringSoon is where a certificate stops being "fine" and becomes a
// countdown. The alert thresholds (30/14/7/1 days) live in the scheduler —
// this constant only decides what colour the row is.
const ExpiringSoon = 30 * 24 * time.Hour

const certDialTimeout = 10 * time.Second

type CertResult struct {
	Status        CertStatus `json:"status"`
	Subject       string     `json:"subject"`
	Issuer        string     `json:"issuer"`
	NotBefore     time.Time  `json:"not_before"`
	NotAfter      time.Time  `json:"not_after"`
	DaysRemaining int        `json:"days_remaining"`
	DNSNames      []string   `json:"dns_names"`
	ChainLength   int        `json:"chain_length"`
	// TLSVersion is the protocol actually negotiated, e.g. "TLS 1.3". A site
	// still accepting TLS 1.0 is a finding even when its certificate is fine.
	TLSVersion string `json:"tls_version,omitempty"`
	// SignatureAlgorithm exposes weak signing, such as SHA-1.
	SignatureAlgorithm string `json:"signature_algorithm,omitempty"`
	Error              string `json:"error,omitempty"`
}

// CheckCert dials the domain on 443 and reports on the leaf certificate.
//
// now is a parameter rather than a call to time.Now so that expiry maths is
// testable without waiting three months.
func CheckCert(ctx context.Context, domain string, now time.Time) CertResult {
	return checkCertAt(ctx, net.JoinHostPort(domain, "443"), domain, now, nil, false)
}

// checkCertAt splits the address from the name so tests can point at a local
// server while still asking "is this cert valid for example.com?".
//
// roots overrides the trust anchors; nil means the system pool. Tests pass
// their own so a self-signed fixture can stand in for a trusted chain, and set
// allowPrivate so they can dial a loopback listener.
func checkCertAt(ctx context.Context, addr, domain string, now time.Time, roots *x509.CertPool, allowPrivate bool) CertResult {
	chain, state, err := dialChain(ctx, addr, domain, allowPrivate)
	if err != nil {
		return CertResult{Status: CertUnreachable, Error: err.Error()}
	}

	leaf := chain[0]
	res := CertResult{
		Subject:       leaf.Subject.CommonName,
		Issuer:        leaf.Issuer.CommonName,
		NotBefore:     leaf.NotBefore,
		NotAfter:      leaf.NotAfter,
		DaysRemaining: int(leaf.NotAfter.Sub(now).Hours() / 24),
		DNSNames:      leaf.DNSNames,
		ChainLength:   len(chain),

		TLSVersion:         tlsVersionName(state.Version),
		SignatureAlgorithm: leaf.SignatureAlgorithm.String(),
	}

	hostErr := leaf.VerifyHostname(domain)
	trustErr := verifyChain(chain, now, roots)

	// Order matters: these are not mutually exclusive, and we report the one
	// the visitor's browser would complain about most loudly. An expired cert
	// and a cert for the wrong host are genuinely different bugs with
	// different fixes, which is why they are separate statuses rather than a
	// single "invalid".
	switch {
	case now.After(leaf.NotAfter):
		res.Status = CertExpired
	case trustErr != nil:
		res.Status = CertUntrusted
		res.Error = trustErr.Error()
	case hostErr != nil:
		res.Status = CertMismatch
		res.Error = hostErr.Error()
	case leaf.NotAfter.Sub(now) < ExpiringSoon:
		res.Status = CertExpiring
	default:
		res.Status = CertOK
	}
	return res
}

// dialChain performs a TLS handshake purely to read the certificate chain.
//
// InsecureSkipVerify is deliberate and safe here: the whole job is to inspect
// certificates that fail verification. Nothing is ever sent over this
// connection, so there is no data to expose to an impostor.
func dialChain(ctx context.Context, addr, serverName string, allowPrivate bool) ([]*x509.Certificate, tls.ConnectionState, error) {
	ctx, cancel := context.WithTimeout(ctx, certDialTimeout)
	defer cancel()

	dialer := &tls.Dialer{NetDialer: newDialer(allowPrivate), Config: &tls.Config{
		// Intentional: the scanner's job is to inspect certificates that fail
		// verification (expired, untrusted, wrong host), so verification is
		// turned off here and re-run deliberately in verifyChain. Nothing is
		// ever sent over this connection, so there is no data to expose.
		InsecureSkipVerify: true, // #nosec G402 -- intentional: chain is re-verified in verifyChain; read-only inspection dial, nothing is sent

		// ServerName drives SNI. Without it a shared host hands back the
		// default vhost's certificate and every result is wrong.
		ServerName: serverName,
	}}

	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, tls.ConnectionState{}, err
	}
	defer conn.Close()

	state := conn.(*tls.Conn).ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return nil, state, fmt.Errorf("server presented no certificates")
	}
	return state.PeerCertificates, state, nil
}

// verifyChain re-runs the validation that InsecureSkipVerify turned off.
//
// Skipping verification is what lets us inspect a broken certificate at all,
// but it also means nothing has checked that the chain reaches a trusted root.
// Without this, a self-signed certificate reports as healthy with a comfortable
// number of days remaining, while every browser refuses to load the page.
//
// Hostname and expiry are checked separately by the caller, so they are
// excluded here to keep the three failures distinguishable.
func verifyChain(chain []*x509.Certificate, now time.Time, roots *x509.CertPool) error {
	intermediates := x509.NewCertPool()
	for _, cert := range chain[1:] {
		intermediates.AddCert(cert)
	}

	_, err := chain[0].Verify(x509.VerifyOptions{
		Roots:         roots, // nil means the system trust store
		Intermediates: intermediates,
		CurrentTime:   now,
	})
	return err
}

func tlsVersionName(version uint16) string {
	switch version {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS10:
		return "TLS 1.0"
	default:
		return ""
	}
}
