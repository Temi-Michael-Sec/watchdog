package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ExpirySource records how we learned a domain's expiry date — or that we
// didn't. Rendering "unknown" honestly is a product decision: a guessed date
// on a monitoring dashboard is worse than no date, because someone will
// trust it.
type ExpirySource string

const (
	SourceRDAP    ExpirySource = "rdap"
	SourceUnknown ExpirySource = "unknown"
	// SourceDelegated marks a host that sits under a hosting provider's own
	// domain — watchdog.vercel.app, temi.github.io. There is no registration
	// to expire, so there is nothing to warn about.
	SourceDelegated ExpirySource = "delegated"
	// SourceWHOIS is reserved. RDAP coverage is thin for some ccTLDs (.ng
	// among them) and legacy WHOIS is the only fallback, but parsing its
	// free-text output is a v1.1 problem.
	SourceWHOIS ExpirySource = "whois"
)

const (
	rdapBootstrapURL = "https://data.iana.org/rdap/dns.json"
	rdapTimeout      = 15 * time.Second
	// The bootstrap registry changes when a TLD is added or moves operator —
	// a handful of times a year. Daily is generous.
	rdapBootstrapTTL = 24 * time.Hour
)

const userAgent = "watchdog/0.1 (+https://github.com/watchdog) TLS and domain expiry monitor"

type RegistrationResult struct {
	Source ExpirySource `json:"source"`
	// RegisteredDomain is the name actually queried, which is often shorter
	// than the host being monitored.
	RegisteredDomain string     `json:"registered_domain,omitempty"`
	Suffix           string     `json:"suffix,omitempty"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
	DaysRemaining    *int       `json:"days_remaining,omitempty"`
	Registrar        string     `json:"registrar,omitempty"`
	Statuses         []string   `json:"statuses,omitempty"`
	Error            string     `json:"error,omitempty"`
}

// CheckRegistration looks up when the domain's registration expires.
//
// This is the check most likely to come back empty, and that is expected
// rather than exceptional — see ExpirySource.
func CheckRegistration(ctx context.Context, host string, now time.Time) RegistrationResult {
	// Registries know about registrable domains, not hosts. Asking about
	// "expired.badssl.com" returns nothing; asking about "badssl.com" works.
	reg, err := RegistrableDomain(host)
	if err != nil {
		return RegistrationResult{Source: SourceUnknown, Suffix: reg.Suffix, Error: err.Error()}
	}
	if reg.Delegated {
		return RegistrationResult{
			Source: SourceDelegated,
			Suffix: reg.Suffix,
			Error:  fmt.Sprintf("handed out under %s — no registration of its own", reg.Suffix),
		}
	}

	partial := RegistrationResult{
		Source:           SourceUnknown,
		RegisteredDomain: reg.Domain,
		Suffix:           reg.Suffix,
	}

	base, err := rdapServerFor(ctx, TLD(reg.Domain))
	if err != nil {
		partial.Error = err.Error()
		return partial
	}

	doc, err := fetchRDAP(ctx, base, reg.Domain)
	if err != nil {
		partial.Error = err.Error()
		return partial
	}

	res := RegistrationResult{
		Source:           SourceRDAP,
		RegisteredDomain: reg.Domain,
		Suffix:           reg.Suffix,
		Registrar:        doc.registrar(),
		Statuses:         doc.Status,
	}
	expiry, ok := doc.expiration()
	if !ok {
		res.Source = SourceUnknown
		res.Error = fmt.Sprintf(".%s RDAP server returned no expiration event", TLD(reg.Domain))
		return res
	}
	days := int(expiry.Sub(now).Hours() / 24)
	res.ExpiresAt = &expiry
	res.DaysRemaining = &days
	return res
}

// --- bootstrap registry -----------------------------------------------------

var bootstrap struct {
	sync.Mutex
	servers   map[string]string // tld -> RDAP base URL
	fetchedAt time.Time
}

func rdapServerFor(ctx context.Context, tld string) (string, error) {
	bootstrap.Lock()
	defer bootstrap.Unlock()

	if time.Since(bootstrap.fetchedAt) > rdapBootstrapTTL || bootstrap.servers == nil {
		servers, err := fetchBootstrap(ctx)
		if err != nil {
			// Keep serving a stale registry rather than failing every scan
			// because IANA had a bad minute.
			if bootstrap.servers == nil {
				return "", fmt.Errorf("rdap bootstrap unavailable: %w", err)
			}
		} else {
			bootstrap.servers = servers
			bootstrap.fetchedAt = time.Now()
		}
	}

	base, ok := bootstrap.servers[tld]
	if !ok {
		return "", fmt.Errorf(".%s has no RDAP server in the IANA registry", tld)
	}
	return base, nil
}

func fetchBootstrap(ctx context.Context) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, rdapTimeout)
	defer cancel()

	var doc struct {
		// Each service is [ [tlds...], [urls...] ].
		Services [][][]string `json:"services"`
	}
	if err := getJSON(ctx, rdapBootstrapURL, "application/json", &doc); err != nil {
		return nil, err
	}

	servers := make(map[string]string, 1500)
	for _, svc := range doc.Services {
		if len(svc) < 2 || len(svc[1]) == 0 {
			continue
		}
		base := svc[1][0]
		for _, u := range svc[1] {
			if strings.HasPrefix(u, "https://") { // prefer TLS where offered
				base = u
				break
			}
		}
		for _, tld := range svc[0] {
			servers[strings.ToLower(tld)] = base
		}
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("bootstrap registry was empty")
	}
	return servers, nil
}

// --- domain lookup ----------------------------------------------------------

type rdapDomain struct {
	Status []string `json:"status"`
	Events []struct {
		Action string `json:"eventAction"`
		Date   string `json:"eventDate"`
	} `json:"events"`
	Entities []struct {
		Roles      []string `json:"roles"`
		VcardArray []any    `json:"vcardArray"`
	} `json:"entities"`
}

func fetchRDAP(ctx context.Context, base, domain string) (*rdapDomain, error) {
	ctx, cancel := context.WithTimeout(ctx, rdapTimeout)
	defer cancel()

	url := strings.TrimSuffix(base, "/") + "/domain/" + domain

	var doc rdapDomain
	if err := getJSON(ctx, url, "application/rdap+json", &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func (d *rdapDomain) expiration() (time.Time, bool) {
	for _, e := range d.Events {
		if !strings.EqualFold(e.Action, "expiration") {
			continue
		}
		if t, ok := parseRDAPTime(e.Date); ok {
			return t, true
		}
	}
	return time.Time{}, false
}

func (d *rdapDomain) registrar() string {
	for _, e := range d.Entities {
		for _, role := range e.Roles {
			if strings.EqualFold(role, "registrar") {
				if name := vcardFullName(e.VcardArray); name != "" {
					return name
				}
			}
		}
	}
	return ""
}

// vcardFullName digs the "fn" property out of jCard, which is JSON shaped
// like a Lisp program: ["vcard", [["fn", {}, "text", "GoDaddy.com, LLC"], ...]].
func vcardFullName(vcard []any) string {
	if len(vcard) < 2 {
		return ""
	}
	props, ok := vcard[1].([]any)
	if !ok {
		return ""
	}
	for _, p := range props {
		prop, ok := p.([]any)
		if !ok || len(prop) < 4 {
			continue
		}
		if name, _ := prop[0].(string); !strings.EqualFold(name, "fn") {
			continue
		}
		if value, ok := prop[3].(string); ok {
			return value
		}
	}
	return ""
}

// RDAP mandates RFC 3339, and registry operators disagree. These are the
// deviations seen in practice.
var rdapTimeLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02T15:04:05Z0700",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

func parseRDAPTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range rdapTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func getJSON(ctx context.Context, url, accept string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", userAgent)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("not found in registry")
	case resp.StatusCode == http.StatusTooManyRequests:
		return fmt.Errorf("registry rate-limited the lookup")
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("registry returned %s", resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(out)
}
