package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"watchdog/internal/audit"
	"watchdog/internal/ct"
)

// auditCommand runs the checks that need a provider API token.
//
// This exists only in the CLI. The hosted service never asks for a token and
// has nowhere to put one: accepting other people's credentials would make it a
// credential store, which is a different security posture and a different
// liability than holding public scan results. Here the token stays on the
// operator's machine and is never sent to us.
func auditCommand(args []string) {
	flags := flag.NewFlagSet("audit", flag.ExitOnError)
	provider := flags.String("provider", "cloudflare", "DNS provider to read (cloudflare)")
	skipCT := flags.Bool("no-ct", false, "skip the Certificate Transparency cross-reference")
	_ = flags.Parse(permute(flags, args))

	if flags.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: watchdog audit [flags] <domain>")
		fmt.Fprintln(os.Stderr, "\nReads CLOUDFLARE_API_TOKEN from the environment.")
		os.Exit(2)
	}
	domain := flags.Arg(0)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	var dns audit.Provider
	switch strings.ToLower(*provider) {
	case "cloudflare":
		cloudflare, err := audit.CloudflareFromEnv()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		dns = cloudflare
	default:
		fmt.Fprintf(os.Stderr, "unknown provider %q\n", *provider)
		os.Exit(2)
	}

	zone, err := dns.Zone(ctx, domain)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// The cross-reference is the point: Certificate Transparency is the public
	// record of every name someone got a certificate for, and the zone is the
	// private record of what exists. The findings live in the gap.
	var hostnames []string
	if !*skipCT {
		result, err := ct.New().Discover(ctx, domain)
		if err != nil {
			fmt.Fprintf(os.Stderr, "certificate transparency lookup failed, "+
				"continuing without it: %v\n\n", err)
		} else {
			hostnames = result.Hostnames
		}
	}

	findings := audit.Analyze(ctx, zone, hostnames, audit.LiveResolver)

	fmt.Printf("%s — %s zone %q, %d DNS records, DNSSEC %s\n",
		domain, dns.Name(), zone.Name, len(zone.Records), orDash(zone.DNSSEC))
	if len(hostnames) > 0 {
		fmt.Printf("cross-referenced against %d hostnames from certificate transparency\n", len(hostnames))
	}
	fmt.Println()

	if len(findings) == 0 {
		fmt.Println("Nothing to report.")
		return
	}

	critical := 0
	for _, finding := range findings {
		if finding.Severity == "critical" {
			critical++
		}
		fmt.Printf("[%s] %s\n", strings.ToUpper(finding.Severity), finding.Title)
		fmt.Printf("  %s\n", wrap(finding.Detail, 74, "  "))
		for _, subject := range finding.Subjects {
			fmt.Printf("    · %s\n", subject)
		}
		fmt.Println()
	}

	if critical > 0 {
		os.Exit(1)
	}
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// wrap breaks a paragraph at a sensible width so findings stay readable in a
// terminal.
func wrap(text string, width int, indent string) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return ""
	}

	var lines []string
	line := words[0]
	for _, word := range words[1:] {
		if len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = word
			continue
		}
		line += " " + word
	}
	lines = append(lines, line)
	return strings.Join(lines, "\n"+indent)
}
