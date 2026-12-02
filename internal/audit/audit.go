// Package audit performs the checks that need a credential.
//
// Nothing here runs in the hosted service. These checks read an API token for a
// DNS provider or registrar, and a service that accepts other people's tokens
// is a credential store — a different security posture, a different liability,
// and a different answer to "what happens if the database leaks" than storing
// public scan results.
//
// So they live in the CLI, where the token stays on the operator's own machine
// and is never transmitted to us at all.
package audit

import (
	"context"
	"net"
	"sort"
	"strings"
)

// Record is one DNS record, in the shape every provider agrees on.
type Record struct {
	Type    string
	Name    string
	Content string
}

// Zone is a provider's view of one domain.
type Zone struct {
	ID      string
	Name    string
	Status  string
	DNSSEC  string
	Records []Record
}

// Provider is a DNS or registrar API. One implementation today; the interface
// exists so the CLI command does not have to know which.
type Provider interface {
	Name() string
	Zone(ctx context.Context, domain string) (Zone, error)
}

// Finding is one thing worth a human's attention.
type Finding struct {
	Severity string // "critical" | "warning" | "info"
	Title    string
	Detail   string
	Subjects []string
}

// Resolver reports whether a name resolves. Injected so the analysis is
// testable without DNS.
type Resolver func(ctx context.Context, host string) bool

// LiveResolver is the real one.
func LiveResolver(ctx context.Context, host string) bool {
	addrs, err := net.DefaultResolver.LookupHost(ctx, host)
	return err == nil && len(addrs) > 0
}

// Analyze compares what Certificate Transparency knows against what the DNS
// zone actually contains.
//
// This is the whole reason the two halves are worth having together. CT is a
// public record of every name someone got a certificate for; the zone is the
// private record of what currently exists. The interesting findings are in the
// gap between them.
func Analyze(ctx context.Context, zone Zone, ctHostnames []string, resolve Resolver) []Finding {
	if resolve == nil {
		resolve = LiveResolver
	}

	inZone := map[string]struct{}{}
	for _, record := range zone.Records {
		inZone[strings.ToLower(strings.TrimSuffix(record.Name, "."))] = struct{}{}
	}

	var findings []Finding

	// A certificate exists for a name the zone has no record for. Either the
	// service was decommissioned and its certificate was never revoked, or the
	// name is served from somewhere nobody is tracking.
	var orphaned []string
	for _, host := range ctHostnames {
		host = strings.ToLower(strings.TrimSuffix(host, "."))
		if _, ok := inZone[host]; !ok {
			orphaned = append(orphaned, host)
		}
	}
	if len(orphaned) > 0 {
		sort.Strings(orphaned)
		findings = append(findings, Finding{
			Severity: "warning",
			Title:    "Certificates exist for names with no DNS record",
			Detail: "A certificate was issued for these names but the zone has no record for them. " +
				"Either the service was retired without revoking its certificate, or it is served from " +
				"infrastructure this zone does not describe.",
			Subjects: orphaned,
		})
	}

	// A CNAME pointing at a target that does not resolve is the classic
	// subdomain takeover: whoever claims that target inherits the name.
	var dangling []string
	for _, record := range zone.Records {
		if !strings.EqualFold(record.Type, "CNAME") {
			continue
		}
		target := strings.TrimSuffix(strings.TrimSpace(record.Content), ".")
		if target == "" {
			continue
		}
		if !resolve(ctx, target) {
			dangling = append(dangling, record.Name+" → "+target)
		}
	}
	if len(dangling) > 0 {
		sort.Strings(dangling)
		findings = append(findings, Finding{
			Severity: "critical",
			Title:    "CNAME records pointing at targets that do not resolve",
			Detail: "If the target belongs to a service where anyone can claim an unused name, " +
				"whoever claims it serves content on your subdomain — with a valid certificate, " +
				"because they can pass the domain validation your own CNAME grants them.",
			Subjects: dangling,
		})
	}

	if !strings.EqualFold(zone.DNSSEC, "active") {
		findings = append(findings, Finding{
			Severity: "info",
			Title:    "DNSSEC is not active",
			Detail: "Without it, a resolver cannot tell a forged answer from a real one. " +
				"Status reported as: " + orUnknown(zone.DNSSEC),
		})
	}

	return findings
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "unknown"
	}
	return s
}
