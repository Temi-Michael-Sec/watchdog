// Package scanner performs the three independent expiry and hygiene checks
// that make up a Watchdog scan: the TLS certificate, the domain registration,
// and the HTTP security headers.
//
// Each check fails on its own terms. A domain whose registry has no RDAP
// server still gets a certificate reading and a header grade — a partial
// answer beats a blank row.
package scanner

import (
	"context"
	"sync"
	"time"
)

// Severity is the worst thing found across all three checks. It is what the
// dashboard sorts and colours by.
type Severity string

const (
	SeverityOK       Severity = "ok"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

// DefaultConcurrency bounds outbound scans. Each one is a TLS handshake plus
// two HTTP requests, so this is politeness to the targets as much as it is
// resource control.
const DefaultConcurrency = 8

// registrationWarnDays mirrors ExpiringSoon for domain registration. Domains
// renew yearly rather than every 90 days, but the recovery window after a
// lapse is far less forgiving, so the warning starts at the same place.
const registrationWarnDays = 30

type Report struct {
	Domain       string             `json:"domain"`
	CheckedAt    time.Time          `json:"checked_at"`
	Severity     Severity           `json:"severity"`
	Cert         CertResult         `json:"cert"`
	Registration RegistrationResult `json:"registration"`
	Headers      HeaderResult       `json:"headers"`
}

// Scan runs all three checks concurrently. It returns an error only when the
// input isn't a domain at all; every other failure is recorded inside the
// report.
func Scan(ctx context.Context, rawDomain string) (Report, error) {
	domain, err := NormalizeDomain(rawDomain)
	if err != nil {
		return Report{}, err
	}

	now := time.Now().UTC()
	rep := Report{Domain: domain, CheckedAt: now}

	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); rep.Cert = CheckCert(ctx, domain, now) }()
	go func() { defer wg.Done(); rep.Registration = CheckRegistration(ctx, domain, now) }()
	go func() { defer wg.Done(); rep.Headers = CheckHeaders(ctx, domain) }()
	wg.Wait()

	rep.Severity = rep.worstSeverity()
	return rep, nil
}

// ScanAll scans domains through a bounded worker pool, returning results in
// input order. Invalid input yields a report carrying the parse error rather
// than dropping the row, so the caller can show the user what they typed.
func ScanAll(ctx context.Context, domains []string, concurrency int) []Report {
	if concurrency < 1 {
		concurrency = DefaultConcurrency
	}

	reports := make([]Report, len(domains))
	sem := make(chan struct{}, concurrency)

	var wg sync.WaitGroup
	for i, d := range domains {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			rep, err := Scan(ctx, d)
			if err != nil {
				rep = Report{
					Domain:    d,
					CheckedAt: time.Now().UTC(),
					Severity:  SeverityCritical,
					Cert:      CertResult{Status: CertUnreachable, Error: err.Error()},
				}
			}
			reports[i] = rep
		}()
	}
	wg.Wait()
	return reports
}

func (r Report) worstSeverity() Severity {
	worst := SeverityOK
	raise := func(s Severity) {
		if s == SeverityCritical || (s == SeverityWarning && worst == SeverityOK) {
			worst = s
		}
	}

	switch r.Cert.Status {
	case CertExpired, CertMismatch, CertUntrusted, CertUnreachable:
		raise(SeverityCritical)
	case CertExpiring:
		raise(SeverityWarning)
	}

	// An unknown registration expiry is not a warning. We genuinely do not
	// know, and crying wolf over every .ng domain would train users to ignore
	// the colour entirely.
	if d := r.Registration.DaysRemaining; d != nil {
		switch {
		case *d <= 0:
			raise(SeverityCritical)
		case *d <= registrationWarnDays:
			raise(SeverityWarning)
		}
	}

	// Weak headers are a finding, never an outage. They cap at warning.
	switch r.Headers.Grade {
	case GradeD, GradeF:
		raise(SeverityWarning)
	}

	return worst
}
