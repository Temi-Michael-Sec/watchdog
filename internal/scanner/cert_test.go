package scanner

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"testing"
	"time"
)

func TestCheckCertStatuses(t *testing.T) {
	now := time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		certHost   string
		askedHost  string
		notBefore  time.Time
		notAfter   time.Time
		wantStatus CertStatus
		wantDays   int
	}{
		{
			name:       "healthy certificate",
			certHost:   "example.com",
			askedHost:  "example.com",
			notBefore:  now.AddDate(0, 0, -10),
			notAfter:   now.AddDate(0, 0, 80),
			wantStatus: CertOK,
			wantDays:   80,
		},
		{
			name:       "inside the 30 day window",
			certHost:   "example.com",
			askedHost:  "example.com",
			notBefore:  now.AddDate(0, 0, -60),
			notAfter:   now.AddDate(0, 0, 12),
			wantStatus: CertExpiring,
			wantDays:   12,
		},
		{
			name:       "already expired",
			certHost:   "example.com",
			askedHost:  "example.com",
			notBefore:  now.AddDate(0, 0, -100),
			notAfter:   now.AddDate(0, 0, -3),
			wantStatus: CertExpired,
			wantDays:   -3,
		},
		{
			name:       "valid certificate for the wrong host",
			certHost:   "other.example.org",
			askedHost:  "example.com",
			notBefore:  now.AddDate(0, 0, -10),
			notAfter:   now.AddDate(0, 0, 80),
			wantStatus: CertMismatch,
			wantDays:   80,
		},
		{
			// Expiry is the louder browser error and the one with a clear
			// fix, so it must win over a hostname mismatch.
			name:       "expired and mismatched reports as expired",
			certHost:   "other.example.org",
			askedHost:  "example.com",
			notBefore:  now.AddDate(0, 0, -100),
			notAfter:   now.AddDate(0, 0, -1),
			wantStatus: CertExpired,
			wantDays:   -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, roots := serveTLS(t, tt.certHost, tt.notBefore, tt.notAfter)

			got := checkCertAt(context.Background(), addr, tt.askedHost, now, roots, true)
			if got.Status != tt.wantStatus {
				t.Errorf("status = %s (%s), want %s", got.Status, got.Error, tt.wantStatus)
			}
			if got.DaysRemaining != tt.wantDays {
				t.Errorf("days remaining = %d, want %d", got.DaysRemaining, tt.wantDays)
			}
			if got.Subject != tt.certHost {
				t.Errorf("subject = %q, want %q", got.Subject, tt.certHost)
			}
		})
	}
}

func TestCheckCertUnreachable(t *testing.T) {
	// Port 1 on the loopback refuses immediately, so this stays fast.
	got := checkCertAt(context.Background(), "127.0.0.1:1", "example.com", time.Now(), nil, true)
	if got.Status != CertUnreachable {
		t.Fatalf("status = %s, want %s", got.Status, CertUnreachable)
	}
	if got.Error == "" {
		t.Error("expected an error message explaining why the dial failed")
	}
}

// serveTLS starts a TLS listener presenting a certificate with the given
// validity window. It returns the address plus a trust pool containing that
// certificate, so the fixture stands in for a properly trusted chain.
func serveTLS(t *testing.T, host string, notBefore, notAfter time.Time) (string, *x509.CertPool) {
	t.Helper()

	cert := selfSigned(t, host, notBefore, notAfter)
	roots := x509.NewCertPool()
	parsed, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatalf("parse fixture certificate: %v", err)
	}
	roots.AddCert(parsed)
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			// The client only needs the handshake; nothing is written after.
			go func() {
				defer conn.Close()
				_ = conn.(*tls.Conn).HandshakeContext(context.Background())
			}()
		}
	}()

	return ln.Addr().String(), roots
}

func selfSigned(t *testing.T, host string, notBefore, notAfter time.Time) tls.Certificate {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	tmpl := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: host},
		DNSNames:              []string{host},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// A chain that does not reach a trusted root must not report as healthy.
// Before this check existed, self-signed.badssl.com came back as "725 days"
// while every browser refused to load the page.
func TestCheckCertUntrusted(t *testing.T) {
	now := time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)
	addr, _ := serveTLS(t, "example.com", now.AddDate(0, 0, -10), now.AddDate(0, 0, 700))

	// An empty pool trusts nothing, which is what an unknown CA looks like.
	got := checkCertAt(context.Background(), addr, "example.com", now, x509.NewCertPool(), true)

	if got.Status != CertUntrusted {
		t.Fatalf("status = %s, want %s", got.Status, CertUntrusted)
	}
	if got.Error == "" {
		t.Error("expected an error explaining why the chain was rejected")
	}
	// The dates are still reported — they are genuinely fine, and the point is
	// that healthy dates are not sufficient.
	if got.DaysRemaining != 700 {
		t.Errorf("days remaining = %d, want 700", got.DaysRemaining)
	}
	if got.TLSVersion == "" {
		t.Error("expected the negotiated TLS version to be recorded")
	}
}
