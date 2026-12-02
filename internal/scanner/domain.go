package scanner

import (
	"fmt"
	"net"
	"strings"

	"golang.org/x/net/publicsuffix"
)

// NormalizeDomain turns whatever a human pasted into a bare hostname.
//
// The "add domain" screen is a single text box, so it receives
// "https://Shop.Example.com/cart?x=1", "example.com:443" and "example.com."
// with roughly equal frequency. All three are the same domain.
func NormalizeDomain(raw string) (string, error) {
	d := strings.ToLower(strings.TrimSpace(raw))

	if i := strings.Index(d, "://"); i >= 0 {
		d = d[i+3:]
	}
	// Credentials, path, query and fragment are all noise to us.
	if i := strings.IndexAny(d, "/?#"); i >= 0 {
		d = d[:i]
	}
	if i := strings.LastIndex(d, "@"); i >= 0 {
		d = d[i+1:]
	}
	// A bracketed IPv6 literal — [::1]:443 — has its port stripped here; the
	// brackets are removed just below, before the IP check.
	if strings.HasPrefix(d, "[") {
		if end := strings.Index(d, "]"); end >= 0 {
			d = d[1:end]
		}
	} else if i := strings.LastIndex(d, ":"); i >= 0 {
		d = d[:i] // strip an IPv4/hostname port
	}
	d = strings.TrimSuffix(d, ".")

	// Reject IP literals outright. Watchdog watches domains: registration
	// (RDAP via the DNS bootstrap) is meaningless for a bare address, and
	// letting one through produced nonsense like ".8 has no RDAP server".
	// The SSRF guard already refuses private addresses at dial time; this
	// refuses every address, cleanly, at the front door.
	if ip := net.ParseIP(d); ip != nil {
		return "", fmt.Errorf("%q is an IP address; Watchdog watches domains, not addresses", raw)
	}

	if err := validateHostname(d); err != nil {
		return "", fmt.Errorf("%q is not a domain: %w", raw, err)
	}
	return d, nil
}

func validateHostname(d string) error {
	switch {
	case d == "":
		return fmt.Errorf("empty")
	case len(d) > 253:
		return fmt.Errorf("longer than 253 characters")
	case !strings.Contains(d, "."):
		return fmt.Errorf("no top-level domain")
	}

	for _, label := range strings.Split(d, ".") {
		if label == "" {
			return fmt.Errorf("empty label")
		}
		if len(label) > 63 {
			return fmt.Errorf("label %q is longer than 63 characters", label)
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return fmt.Errorf("label %q starts or ends with a hyphen", label)
		}
		for _, r := range label {
			isLetter := r >= 'a' && r <= 'z'
			isDigit := r >= '0' && r <= '9'
			if !isLetter && !isDigit && r != '-' {
				return fmt.Errorf("label %q contains %q", label, r)
			}
		}
	}
	return nil
}

// TLD returns the last label, which is what the RDAP bootstrap registry is
// keyed on. Returns "" if there isn't one.
func TLD(domain string) string {
	i := strings.LastIndex(domain, ".")
	if i < 0 {
		return ""
	}
	return domain[i+1:]
}

// Registrable describes which name, if any, actually holds a registration.
//
// This is the difference between the host we connect to and the name someone
// pays a registrar for each year. They are frequently not the same:
//
//	expired.badssl.com   → badssl.com        registered
//	www.gtbank.com.ng    → gtbank.com.ng     registered ("com.ng" is a suffix)
//	watchdog.vercel.app  → —                 delegated, nothing to renew
type Registrable struct {
	// Domain is the name to ask RDAP about. Empty when nothing is registrable.
	Domain string
	// Suffix is the public suffix that terminated the name.
	Suffix string
	// Delegated marks a host handed out under a provider's own domain.
	Delegated bool
}

// RegistrableDomain walks the Public Suffix List to find the registrable
// domain for a host.
//
// Counting labels does not work. ".com.ng" and ".co.uk" are two labels of
// suffix, ".app" is one, and ".vercel.app" is a suffix that a company owns
// privately. Only the list knows which is which.
func RegistrableDomain(host string) (Registrable, error) {
	suffix, icann := publicsuffix.PublicSuffix(host)

	if host == suffix {
		if icann {
			// "com.ng" is not something anyone registers — it is the shelf,
			// not the product.
			return Registrable{Suffix: suffix},
				fmt.Errorf("%q is a public suffix, not a registrable domain", host)
		}
		// A private suffix is itself an ordinary domain that the provider
		// registered — vercel.app really is Vercel's. Ask about it directly.
		return Registrable{Domain: lastTwoLabels(host), Suffix: suffix}, nil
	}

	if !icann {
		// A subdomain the provider hands out. It has no registration of its
		// own, and showing the provider's expiry date here would be worse
		// than showing nothing: it is a real date attached to the wrong name.
		return Registrable{Suffix: suffix, Delegated: true}, nil
	}

	domain, err := publicsuffix.EffectiveTLDPlusOne(host)
	if err != nil {
		return Registrable{Suffix: suffix}, err
	}
	return Registrable{Domain: domain, Suffix: suffix}, nil
}

func lastTwoLabels(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return host
	}
	return strings.Join(parts[len(parts)-2:], ".")
}
