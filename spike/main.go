// Spike: does the hard part work?
//
// Dials each domain over TLS and prints what the certificate says.
// InsecureSkipVerify is deliberate — we want to *inspect* broken certs,
// not refuse to talk to them. This is a read-only diagnostic, never a
// transport for real data.
//
//	go run ./spike google.com expired.badssl.com gtbank.com
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

const dialTimeout = 8 * time.Second

func main() {
	domains := os.Args[1:]
	if len(domains) == 0 {
		domains = []string{"google.com"}
	}
	for _, d := range domains {
		report(d)
	}
}

func report(domain string) {
	fmt.Printf("\n%s\n%s\n", domain, strings.Repeat("-", len(domain)))

	chain, err := fetchChain(domain)
	if err != nil {
		fmt.Printf("  unreachable: %v\n", err)
		return
	}

	leaf := chain[0]
	days := int(time.Until(leaf.NotAfter).Hours() / 24)

	fmt.Printf("  subject     %s\n", leaf.Subject.CommonName)
	fmt.Printf("  issuer      %s\n", leaf.Issuer.CommonName)
	fmt.Printf("  valid from  %s\n", leaf.NotBefore.Format(time.DateOnly))
	fmt.Printf("  expires     %s  (%s)\n", leaf.NotAfter.Format(time.DateOnly), humanDays(days))
	fmt.Printf("  chain       %d certs\n", len(chain))
	fmt.Printf("  names       %s\n", strings.Join(leaf.DNSNames, ", "))

	// Hostname match is a separate failure from expiry — a cert can be
	// perfectly valid and still be the wrong cert for this domain.
	if err := leaf.VerifyHostname(domain); err != nil {
		fmt.Printf("  MISMATCH    %v\n", err)
	}
}

func fetchChain(domain string) ([]*x509.Certificate, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	dialer := &tls.Dialer{Config: &tls.Config{
		InsecureSkipVerify: true,   // #nosec G402 -- intentional: the spike inspects broken certs; read-only diagnostic dial, nothing is sent
		ServerName:         domain, // drives SNI; without it we get the default vhost cert
	}}

	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(domain, "443"))
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	chain := conn.(*tls.Conn).ConnectionState().PeerCertificates
	if len(chain) == 0 {
		return nil, fmt.Errorf("server presented no certificates")
	}
	return chain, nil
}

func humanDays(d int) string {
	switch {
	case d < 0:
		return fmt.Sprintf("EXPIRED %d days ago", -d)
	case d == 0:
		return "expires today"
	case d == 1:
		return "1 day left"
	default:
		return fmt.Sprintf("%d days left", d)
	}
}
