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

	"watchdog/internal/ct"
)

// ctCommand reads Certificate Transparency logs. No database, no account, no
// credential — the logs are public, which is the point of them.
func ctCommand(args []string) {
	flags := flag.NewFlagSet("ct", flag.ExitOnError)
	asJSON := flags.Bool("json", false, "emit the full result as JSON")
	namesOnly := flags.Bool("names", false, "print only the discovered hostnames, one per line")
	_ = flags.Parse(permute(flags, args))

	if flags.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: watchdog ct [flags] <domain>")
		os.Exit(2)
	}
	domain := flags.Arg(0)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	result, err := ct.New().Discover(ctx, domain)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	switch {
	case *asJSON:
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(result)

	case *namesOnly:
		// Pipeable: watchdog ct example.com -names | xargs watchdog
		for _, host := range result.Hostnames {
			fmt.Println(host)
		}

	default:
		fmt.Printf("%s — %d certificates, %d distinct hostnames (via %s)\n\n",
			result.Domain, len(result.Issuances), len(result.Hostnames), result.Source)

		fmt.Println("Hostnames")
		for _, host := range result.Hostnames {
			fmt.Println("  " + host)
		}

		fmt.Println("\nCertificates")
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		for _, issuance := range result.Issuances {
			names := strings.Join(issuance.DNSNames, ", ")
			if len(names) > 58 {
				names = names[:57] + "…"
			}
			fmt.Fprintf(w, "  %s\t%s\t%s\n",
				issuance.NotBefore.Format("2006-01-02"), issuance.Issuer, names)
		}
		_ = w.Flush()

		fmt.Printf("\nEvery certificate a public CA issues is published to these logs, so this\n" +
			"is what anyone can learn about the domain. A name here that you do not\n" +
			"recognise is either forgotten infrastructure or a certificate somebody\n" +
			"obtained without asking you.\n")
	}
}
