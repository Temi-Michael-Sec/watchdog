// Command watchdog scans domains from the command line.
//
// It is the same scanner the API and scheduler will call, exercised without a
// database, so the checks can be developed and demoed independently of the
// rest of the app.
//
//	watchdog google.com gtbank.com
//	watchdog -json -c 16 example.com
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"text/tabwriter"

	"watchdog/internal/scanner"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "ct":
			ctCommand(os.Args[2:])
			return
		case "audit":
			auditCommand(os.Args[2:])
			return
		case "help", "-h", "--help":
			usage()
			return
		}
	}
	// No subcommand: the arguments are domains to scan. This is the original
	// behaviour and stays the default.
	scanCommand(os.Args[1:])
}

func usage() {
	fmt.Fprint(os.Stderr, `watchdog — certificate, domain and header checks

  watchdog <domain>...          scan domains
  watchdog ct <domain>          list certificates from Certificate Transparency logs
  watchdog audit <domain>       checks that need a provider API token

Scan flags:
  -v      break down every header check
  -json   emit the full report as JSON
  -c N    how many domains to scan at once

The audit reads its token from the environment, never a flag — a flag lands in
shell history and is visible in ps to every other user on the machine.
`)
}

// permute moves flags ahead of positional arguments.
//
// Go's flag package stops parsing at the first non-flag argument, so
// `watchdog ct example.com -names` would silently ignore the flag and then
// complain about the argument count. Flags that take a value have that value
// carried along with them, which is why this consults the FlagSet rather than
// just looking for a leading dash.
func permute(fs *flag.FlagSet, args []string) []string {
	var flagArgs, positional []string

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			positional = append(positional, arg)
			continue
		}

		flagArgs = append(flagArgs, arg)

		name := strings.TrimLeft(arg, "-")
		if strings.Contains(name, "=") {
			continue // value is attached
		}
		defined := fs.Lookup(name)
		if defined == nil {
			continue // unknown; let the FlagSet report it
		}
		if boolean, ok := defined.Value.(interface{ IsBoolFlag() bool }); ok && boolean.IsBoolFlag() {
			continue
		}
		if i+1 < len(args) {
			i++
			flagArgs = append(flagArgs, args[i])
		}
	}

	return append(flagArgs, positional...)
}

func scanCommand(args []string) {
	flags := flag.NewFlagSet("scan", flag.ExitOnError)
	asJSON := flags.Bool("json", false, "emit the full report as JSON")
	concurrency := flags.Int("c", scanner.DefaultConcurrency, "how many domains to scan at once")
	verbose := flags.Bool("v", false, "list every header check, not just the grade")
	_ = flags.Parse(permute(flags, args))

	domains := flags.Args()
	if len(domains) == 0 {
		usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	reports := scanner.ScanAll(ctx, domains, *concurrency)

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(reports); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		printTable(reports)
		if *verbose {
			printHeaderDetail(reports)
		}
	}

	// Exit non-zero when anything is critical, so this is usable as a cron or
	// CI check.
	for _, r := range reports {
		if r.Severity == scanner.SeverityCritical {
			os.Exit(1)
		}
	}
}

func printTable(reports []scanner.Report) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "DOMAIN\tCERTIFICATE\tREGISTRATION\tHEADERS")

	for _, r := range reports {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			r.Domain, certCell(r.Cert), registrationCell(r.Registration), headerCell(r.Headers))
	}
	_ = w.Flush()
}

func certCell(c scanner.CertResult) string {
	switch c.Status {
	case scanner.CertUnreachable:
		return "unreachable: " + truncate(c.Error, 40)
	case scanner.CertUntrusted:
		return "UNTRUSTED chain: " + truncate(c.Error, 34)
	case scanner.CertMismatch:
		return "wrong host (valid for " + strings.Join(c.DNSNames[:min(2, len(c.DNSNames))], ", ") + ")"
	case scanner.CertExpired:
		return fmt.Sprintf("EXPIRED %d days ago", -c.DaysRemaining)
	default:
		return fmt.Sprintf("%d days (%s)", c.DaysRemaining, c.Issuer)
	}
}

func registrationCell(r scanner.RegistrationResult) string {
	if r.Source == scanner.SourceDelegated {
		return "n/a — subdomain of " + r.Suffix
	}
	if r.DaysRemaining == nil {
		return "unknown — " + truncate(r.Error, 40)
	}
	if r.Registrar == "" {
		return fmt.Sprintf("%d days", *r.DaysRemaining)
	}
	return fmt.Sprintf("%d days (%s)", *r.DaysRemaining, r.Registrar)
}

func headerCell(h scanner.HeaderResult) string {
	if h.Error != "" {
		return "unreachable: " + truncate(h.Error, 40)
	}
	return fmt.Sprintf("%s  %d/100", h.Grade, h.Score)
}

func printHeaderDetail(reports []scanner.Report) {
	for _, r := range reports {
		if len(r.Headers.Checks) == 0 {
			continue
		}
		fmt.Printf("\n%s — grade %s\n", r.Domain, r.Headers.Grade)

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		for _, c := range r.Headers.Checks {
			fmt.Fprintf(w, "  %s\t%d/%d\t%s\n", c.Header, c.Points, c.MaxPoints, c.Note)
		}
		_ = w.Flush()
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
