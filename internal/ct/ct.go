// Package ct reads Certificate Transparency logs.
//
// Every certificate a public CA issues must be published to append-only logs
// that anyone can search — browsers refuse certificates that were not. Two
// useful things follow.
//
// Discovery: certificates list the hostnames they cover, so the logs enumerate
// subdomains nobody remembers creating. Watchdog otherwise only knows about
// domains somebody typed in.
//
// Rogue issuance: a certificate obtained for a domain by someone who should not
// have one appears in the logs within hours. From outside the organisation
// there is no other way to find out.
package ct

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const lookupTimeout = 30 * time.Second

type Issuance struct {
	// Fingerprint identifies the certificate independently of which log
	// aggregator reported it. See fingerprint() for why it is computed rather
	// than taken from the source.
	Fingerprint string    `json:"fingerprint"`
	DNSNames    []string  `json:"dns_names"`
	Issuer      string    `json:"issuer"`
	NotBefore   time.Time `json:"not_before"`
	NotAfter    time.Time `json:"not_after"`
	Revoked     bool      `json:"revoked,omitempty"`
}

type Result struct {
	Domain string `json:"domain"`
	// Source names the aggregator that answered, because they disagree and
	// they go down.
	Source    string     `json:"source"`
	Issuances []Issuance `json:"issuances"`
	// Hostnames is every distinct non-wildcard name seen across all
	// certificates — the discovery half of the feature.
	Hostnames []string `json:"hostnames"`
}

// Source is one CT log aggregator.
type Source interface {
	Name() string
	Fetch(ctx context.Context, client *http.Client, domain string) ([]Issuance, error)
}

type Client struct {
	sources []Source
	http    *http.Client
}

func New(sources ...Source) *Client {
	if len(sources) == 0 {
		sources = DefaultSources()
	}
	return &Client{sources: sources, http: &http.Client{Timeout: lookupTimeout}}
}

// DefaultSources is Cert Spotter first, crt.sh second.
//
// Both are free community services and both fall over: crt.sh returned 502 for
// the whole of one afternoon while this was being written. A single source
// would make the feature unavailable whenever that happens.
func DefaultSources() []Source {
	return []Source{CertSpotter{}, CrtSh{}}
}

// Discover queries each source in turn and returns the first complete answer.
func (c *Client) Discover(ctx context.Context, domain string) (Result, error) {
	var errs []string

	for _, source := range c.sources {
		issuances, err := source.Fetch(ctx, c.http, domain)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", source.Name(), err))
			continue
		}
		return Result{
			Domain:    domain,
			Source:    source.Name(),
			Issuances: issuances,
			Hostnames: hostnamesFrom(issuances),
		}, nil
	}
	return Result{}, fmt.Errorf("no certificate transparency source answered (%s)",
		strings.Join(errs, "; "))
}

// hostnamesFrom collapses every certificate's names into one sorted set.
//
// Wildcards are dropped: "*.example.com" is not a host anyone can connect to,
// and keeping it would put a name in the inventory that can never be scanned.
func hostnamesFrom(issuances []Issuance) []string {
	seen := map[string]struct{}{}
	for _, issuance := range issuances {
		for _, name := range issuance.DNSNames {
			name = strings.ToLower(strings.TrimSpace(name))
			if name == "" || strings.HasPrefix(name, "*.") {
				continue
			}
			seen[name] = struct{}{}
		}
	}

	hostnames := make([]string, 0, len(seen))
	for name := range seen {
		hostnames = append(hostnames, name)
	}
	sort.Strings(hostnames)
	return hostnames
}

// fingerprint identifies a certificate by what it says rather than by the id
// its reporter assigned.
//
// Cert Spotter returns a SHA-256 of the certificate; crt.sh returns its own row
// id and a serial. Keying on either would mean that falling back to the second
// source makes every certificate look newly discovered — and the whole point of
// storing these is to alert on genuinely new ones.
//
// The issuer is deliberately excluded. The two feeds do not describe it the
// same way: Cert Spotter reports "Let's Encrypt" where crt.sh reports
// "C=US, O=Let's Encrypt, CN=R11", and no normalisation reconciles a friendly
// name with a distinguished name. Identity is therefore the set of names plus
// the validity window, which both report identically.
//
// Two certificates with the same names and the same validity window to the
// second, from different CAs, would collide. The cost of that is one missed
// notification; the cost of getting it wrong the other way is a false alert on
// every certificate every time a source goes down.
func fingerprint(names []string, notBefore, notAfter time.Time) string {
	normalized := make([]string, len(names))
	for i, n := range names {
		normalized[i] = strings.ToLower(strings.TrimSpace(n))
	}
	sort.Strings(normalized)

	sum := sha256.Sum256([]byte(strings.Join(normalized, ",") + "|" +
		notBefore.UTC().Format(time.RFC3339) + "|" +
		notAfter.UTC().Format(time.RFC3339)))
	return hex.EncodeToString(sum[:])
}

// Times in these feeds are RFC 3339 in theory and not always in practice.
var timeLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func fetchJSON(ctx context.Context, client *http.Client, endpoint string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "watchdog/0.1 certificate transparency lookup")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("responded %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// --- Cert Spotter ----------------------------------------------------------

type CertSpotter struct{ BaseURL string }

func (CertSpotter) Name() string { return "certspotter" }

func (s CertSpotter) Fetch(ctx context.Context, client *http.Client, domain string) ([]Issuance, error) {
	base := s.BaseURL
	if base == "" {
		base = "https://api.certspotter.com"
	}

	endpoint := fmt.Sprintf(
		"%s/v1/issuances?domain=%s&include_subdomains=true&expand=dns_names&expand=issuer",
		strings.TrimSuffix(base, "/"), url.QueryEscape(domain))

	var rows []struct {
		DNSNames []string `json:"dns_names"`
		Issuer   struct {
			Name         string `json:"name"`
			FriendlyName string `json:"friendly_name"`
		} `json:"issuer"`
		NotBefore string `json:"not_before"`
		NotAfter  string `json:"not_after"`
		Revoked   bool   `json:"revoked"`
	}
	if err := fetchJSON(ctx, client, endpoint, &rows); err != nil {
		return nil, err
	}

	issuances := make([]Issuance, 0, len(rows))
	for _, row := range rows {
		issuer := row.Issuer.FriendlyName
		if issuer == "" {
			issuer = row.Issuer.Name
		}
		notBefore, notAfter := parseTime(row.NotBefore), parseTime(row.NotAfter)
		issuances = append(issuances, Issuance{
			Fingerprint: fingerprint(row.DNSNames, notBefore, notAfter),
			DNSNames:    row.DNSNames,
			Issuer:      issuer,
			NotBefore:   notBefore,
			NotAfter:    notAfter,
			Revoked:     row.Revoked,
		})
	}
	return issuances, nil
}

// --- crt.sh ----------------------------------------------------------------

type CrtSh struct{ BaseURL string }

func (CrtSh) Name() string { return "crt.sh" }

func (s CrtSh) Fetch(ctx context.Context, client *http.Client, domain string) ([]Issuance, error) {
	base := s.BaseURL
	if base == "" {
		base = "https://crt.sh"
	}

	endpoint := fmt.Sprintf("%s/?q=%s&output=json",
		strings.TrimSuffix(base, "/"), url.QueryEscape("%."+domain))

	var rows []struct {
		IssuerName string `json:"issuer_name"`
		NameValue  string `json:"name_value"`
		NotBefore  string `json:"not_before"`
		NotAfter   string `json:"not_after"`
	}
	if err := fetchJSON(ctx, client, endpoint, &rows); err != nil {
		return nil, err
	}

	issuances := make([]Issuance, 0, len(rows))
	for _, row := range rows {
		// crt.sh packs every name into one newline-separated string.
		names := strings.Split(row.NameValue, "\n")
		notBefore, notAfter := parseTime(row.NotBefore), parseTime(row.NotAfter)
		issuances = append(issuances, Issuance{
			Fingerprint: fingerprint(names, notBefore, notAfter),
			DNSNames:    names,
			Issuer:      row.IssuerName,
			NotBefore:   notBefore,
			NotAfter:    notAfter,
		})
	}
	return issuances, nil
}
