package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"watchdog/internal/api"
	"watchdog/internal/ct"
	"watchdog/internal/scanner"
	"watchdog/internal/store"
)

const cronSecret = "test-secret"

// newServer wires a handler against a real Postgres, with the network stubbed
// out. Skips unless TEST_DATABASE_URL points somewhere disposable.
func newServer(t *testing.T) (http.Handler, *store.Store) {
	t.Helper()
	return newServerWith(t, nil)
}

func newServerWith(t *testing.T, tweak func(*api.Config)) (http.Handler, *store.Store) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database integration test")
	}
	ctx := context.Background()

	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(db.Close)

	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Truncate before *and* after. Cleaning up only on entry leaves the last
	// test's stub rows behind, and TEST_DATABASE_URL usually points at the
	// same database `make serve` uses — so the dashboard ends up displaying
	// invented scans as though they were real.
	truncate := func() {
		conn, err := pgx.Connect(ctx, dsn)
		if err != nil {
			t.Fatalf("connect for truncate: %v", err)
		}
		defer conn.Close(ctx)
		if _, err := conn.Exec(ctx,
			`TRUNCATE alerts, scans, domains, users RESTART IDENTITY CASCADE`); err != nil {
			t.Fatalf("truncate: %v", err)
		}
	}
	truncate()
	t.Cleanup(truncate)

	cfg := api.Config{
		Store:          db,
		AllowAnonymous: true, // tests run without an identity provider
		CronSecret:     cronSecret,
		// Never touch the network from a test. The scanner has its own tests.
		Scan: func(_ context.Context, host string) (scanner.Report, error) {
			return scanner.Report{
				Domain:    host,
				CheckedAt: time.Now().UTC(),
				Severity:  scanner.SeverityWarning,
				Cert: scanner.CertResult{
					Status: scanner.CertExpiring, DaysRemaining: 22,
					Issuer: "Test CA", NotAfter: time.Now().Add(22 * 24 * time.Hour),
				},
				Registration: scanner.RegistrationResult{
					Source: scanner.SourceRDAP, Registrar: "Test Registrar",
				},
				Headers: scanner.HeaderResult{Grade: scanner.GradeA, Score: 90},
			}, nil
		},
		RescanFloor: time.Hour,
		// Never reach a live CT aggregator from a test.
		DiscoverCT: func(_ context.Context, domain string) (ct.Result, error) {
			return ct.Result{
				Domain: domain,
				Source: "stub",
				Issuances: []ct.Issuance{
					{Fingerprint: "aaa", DNSNames: []string{domain}, Issuer: "Test CA"},
					{Fingerprint: "bbb", DNSNames: []string{"api." + domain, "*." + domain}, Issuer: "Test CA"},
				},
			}, nil
		},
	}
	if tweak != nil {
		tweak(&cfg)
	}
	return api.New(cfg), db
}

func do(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestDomainLifecycle(t *testing.T) {
	h, _ := newServer(t)

	// Adding scans immediately, so the response already carries a verdict.
	rec := do(t, h, "POST", "/api/domains", map[string]string{
		"host": "https://GTBank.com/personal-banking?x=1",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d, body %s", rec.Code, rec.Body)
	}
	var created scanner.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	// The URL should have been reduced to a bare hostname on the way in.
	if created.Domain != "gtbank.com" {
		t.Errorf("stored domain = %q, want %q", created.Domain, "gtbank.com")
	}
	if created.Headers.Score != 90 {
		t.Errorf("score = %d, want 90", created.Headers.Score)
	}

	// Re-adding the same host is idempotent, not an error.
	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("re-add: status %d, body %s", rec.Code, rec.Body)
	}

	rec = do(t, h, "GET", "/api/domains", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status %d", rec.Code)
	}
	var listed []scanner.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("list returned %d domains, want 1 (re-adding must not duplicate)", len(listed))
	}

	if rec := do(t, h, "GET", "/api/domains/gtbank.com", nil); rec.Code != http.StatusOK {
		t.Errorf("get: status %d, body %s", rec.Code, rec.Body)
	}
	if rec := do(t, h, "POST", "/api/domains/gtbank.com/rescan", nil); rec.Code != http.StatusOK {
		t.Errorf("rescan: status %d, body %s", rec.Code, rec.Body)
	}
	if rec := do(t, h, "DELETE", "/api/domains/gtbank.com", nil); rec.Code != http.StatusNoContent {
		t.Errorf("delete: status %d, body %s", rec.Code, rec.Body)
	}
	if rec := do(t, h, "GET", "/api/domains/gtbank.com", nil); rec.Code != http.StatusNotFound {
		t.Errorf("get after delete: status %d, want 404", rec.Code)
	}
}

func TestRejectsGarbageHostname(t *testing.T) {
	h, _ := newServer(t)

	rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "localhost"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (no TLD); body %s", rec.Code, rec.Body)
	}
}

func TestCronRequiresSecret(t *testing.T) {
	h, _ := newServer(t)

	if rec := do(t, h, "POST", "/api/cron/scan", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated cron: status %d, want 401", rec.Code)
	}

	req := httptest.NewRequest("POST", "/api/cron/scan", nil)
	req.Header.Set("Authorization", "Bearer "+cronSecret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticated cron: status %d, body %s", rec.Code, rec.Body)
	}
}

// A domain scanned more recently than the rescan floor must not be re-scanned
// by the cron. That floor is politeness to the machines we connect to.
func TestCronRespectsRescanFloor(t *testing.T) {
	h, _ := newServer(t)

	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d", rec.Code)
	}

	req := httptest.NewRequest("POST", "/api/cron/scan", nil)
	req.Header.Set("Authorization", "Bearer "+cronSecret)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var result struct {
		Due     int `json:"due"`
		Scanned int `json:"scanned"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if result.Due != 0 || result.Scanned != 0 {
		t.Errorf("due=%d scanned=%d, want 0/0 — the domain was just scanned",
			result.Due, result.Scanned)
	}
}

func TestScanHistoryAccumulates(t *testing.T) {
	h, _ := newServer(t)

	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d", rec.Code)
	}
	// Adding scans once; each rescan should append rather than replace.
	for range 2 {
		if rec := do(t, h, "POST", "/api/domains/gtbank.com/rescan", nil); rec.Code != http.StatusOK {
			t.Fatalf("rescan: status %d", rec.Code)
		}
	}

	rec := do(t, h, "GET", "/api/domains/gtbank.com/history", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("history: status %d, body %s", rec.Code, rec.Body)
	}

	var history []scanner.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &history); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(history) != 3 {
		t.Fatalf("history has %d entries, want 3 (one add plus two rescans)", len(history))
	}
	// Newest first, so the caller can render a timeline without re-sorting.
	for i := 1; i < len(history); i++ {
		if history[i].CheckedAt.After(history[i-1].CheckedAt) {
			t.Errorf("entry %d is newer than entry %d; history must be newest first", i, i-1)
		}
	}
}

func TestScanHistoryOfUnknownDomainIs404(t *testing.T) {
	h, _ := newServer(t)

	if rec := do(t, h, "GET", "/api/domains/never-added.com/history", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

// The public endpoint is the one anybody can reach, so its limits are the ones
// that have to hold.
func TestPublicScanIsRateLimited(t *testing.T) {
	h, _ := newServerWith(t, func(cfg *api.Config) {
		cfg.PublicScanLimit = 2
		cfg.PublicScanWindow = time.Minute
	})

	for i := range 2 {
		rec := do(t, h, "POST", "/api/scan", map[string]string{"host": "gtbank.com"})
		if rec.Code != http.StatusOK {
			t.Fatalf("scan %d: status %d, body %s", i+1, rec.Code, rec.Body)
		}
	}

	rec := do(t, h, "POST", "/api/scan", map[string]string{"host": "gtbank.com"})
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third scan: status %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("a 429 must say when to try again")
	}
}

// A public scan must leave no trace: no user, no domain row, no scan row.
func TestPublicScanStoresNothing(t *testing.T) {
	h, db := newServer(t)

	if rec := do(t, h, "POST", "/api/scan", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusOK {
		t.Fatalf("scan: status %d, body %s", rec.Code, rec.Body)
	}

	userID, err := db.EnsureUser(context.Background(), api.DevIdentity.ExternalID, api.DevIdentity.Email)
	if err != nil {
		t.Fatalf("ensure user: %v", err)
	}
	reports, err := db.LatestReports(context.Background(), userID)
	if err != nil {
		t.Fatalf("latest reports: %v", err)
	}
	if len(reports) != 0 {
		t.Fatalf("public scan persisted %d domains; it must store nothing", len(reports))
	}
}

func TestPublicScanRejectsGarbage(t *testing.T) {
	h, _ := newServer(t)

	if rec := do(t, h, "POST", "/api/scan", map[string]string{"host": "localhost"}); rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestDomainCapIsEnforced(t *testing.T) {
	h, _ := newServerWith(t, func(cfg *api.Config) {
		cfg.Limits.MaxDomains = 2
	})

	for _, host := range []string{"gtbank.com", "paystack.com"} {
		if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": host}); rec.Code != http.StatusCreated {
			t.Fatalf("add %s: status %d", host, rec.Code)
		}
	}

	rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "jumia.com.ng"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("third domain: status %d, want 403", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "up to 2 domains") {
		t.Errorf("the refusal should quote the limit; got %s", rec.Body)
	}

	// Being at the cap must not stop you re-adding something already watched.
	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Errorf("re-adding an existing domain at the cap: status %d, want 201", rec.Code)
	}
}

func TestRescanBudgetIsEnforced(t *testing.T) {
	h, _ := newServerWith(t, func(cfg *api.Config) {
		cfg.Limits.RescansPerHour = 1
	})

	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d", rec.Code)
	}
	if rec := do(t, h, "POST", "/api/domains/gtbank.com/rescan", nil); rec.Code != http.StatusOK {
		t.Fatalf("first rescan: status %d", rec.Code)
	}

	rec := do(t, h, "POST", "/api/domains/gtbank.com/rescan", nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second rescan: status %d, want 429", rec.Code)
	}
	// The message has to say scheduled scans keep running, or it reads as
	// "monitoring has stopped".
	if !strings.Contains(rec.Body.String(), "Scheduled scans still run") {
		t.Errorf("refusal should reassure that monitoring continues; got %s", rec.Body)
	}
}

func TestLimitsEndpointReportsUsage(t *testing.T) {
	h, _ := newServerWith(t, func(cfg *api.Config) {
		cfg.Limits.MaxDomains = 7
		cfg.Limits.RetentionDays = 30
	})

	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d", rec.Code)
	}

	rec := do(t, h, "GET", "/api/limits", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("limits: status %d", rec.Code)
	}

	var body struct {
		Limits struct {
			MaxDomains    int `json:"max_domains"`
			RetentionDays int `json:"retention_days"`
		} `json:"limits"`
		Usage struct {
			Domains int `json:"domains"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Limits.MaxDomains != 7 || body.Limits.RetentionDays != 30 {
		t.Errorf("limits = %+v, want the configured values", body.Limits)
	}
	if body.Usage.Domains != 1 {
		t.Errorf("usage.domains = %d, want 1", body.Usage.Domains)
	}
}

// The signal is "seen for the first time", so a pass over unchanged logs must
// report nothing new — otherwise every daily run would alert. Adding the domain
// already reads the logs once, so the cron only counts what appeared since.
func TestCertificateTransparencyReportsOnlyNewCertificates(t *testing.T) {
	calls := 0
	h, _ := newServerWith(t, func(cfg *api.Config) {
		// Not zero: api.New treats a zero floor as "unset" and substitutes the
		// six-hour default, which would leave nothing due.
		cfg.RescanFloor = time.Nanosecond
		// The first read (on add) sees two certificates; every later read sees
		// a third, newly issued one.
		cfg.DiscoverCT = func(_ context.Context, domain string) (ct.Result, error) {
			calls++
			issuances := []ct.Issuance{
				{Fingerprint: "aaa", DNSNames: []string{domain}, Issuer: "Test CA"},
				{Fingerprint: "bbb", DNSNames: []string{"api." + domain, "*." + domain}, Issuer: "Test CA"},
			}
			if calls > 1 {
				issuances = append(issuances,
					ct.Issuance{Fingerprint: "ccc", DNSNames: []string{"admin." + domain}, Issuer: "Test CA"})
			}
			return ct.Result{Domain: domain, Source: "stub", Issuances: issuances}, nil
		}
	})

	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d", rec.Code)
	}

	runCron := func() int64 {
		req := httptest.NewRequest("POST", "/api/cron/scan", nil)
		req.Header.Set("Authorization", "Bearer "+cronSecret)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("cron: status %d, body %s", rec.Code, rec.Body)
		}
		var body struct {
			NewCertificates int64 `json:"new_certificates"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		return body.NewCertificates
	}

	if first := runCron(); first != 1 {
		t.Fatalf("first pass found %d new certificates, want 1 — the two seen on add are not new", first)
	}
	if second := runCron(); second != 0 {
		t.Errorf("second pass found %d new certificates, want 0 — nothing changed", second)
	}

	listing := certificates(t, h, "gtbank.com")
	if len(listing.Certificates) != 3 {
		t.Errorf("stored %d certificates, want 3", len(listing.Certificates))
	}
	// Discovery: the subdomains were never added by anyone, and the wildcard is
	// dropped because it is not a host you can connect to.
	want := []string{"admin.gtbank.com", "api.gtbank.com", "gtbank.com"}
	if !slices.Equal(listing.Hostnames, want) {
		t.Errorf("hostnames = %v, want %v", listing.Hostnames, want)
	}
}

// A new domain must not wait for the scheduled scan to learn its other
// hostnames: that scan skips anything scanned within RescanFloor, so the
// dashboard would show nothing for hours.
func TestAddingADomainReadsCertificateTransparencyImmediately(t *testing.T) {
	h, _ := newServer(t) // RescanFloor is an hour: the cron would skip it

	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d", rec.Code)
	}

	listing := certificates(t, h, "gtbank.com")
	if listing.CheckedAt == nil {
		t.Fatal("checked_at is null right after adding — the logs were not read")
	}
	if want := []string{"api.gtbank.com", "gtbank.com"}; !slices.Equal(listing.Hostnames, want) {
		t.Errorf("hostnames = %v, want %v", listing.Hostnames, want)
	}
}

// When the CT aggregators are down, adding still succeeds, and the domain says
// it was never checked. An empty list with a timestamp would claim the logs
// were read and held nothing.
func TestFailedCertificateTransparencyReadLeavesDomainUnchecked(t *testing.T) {
	h, _ := newServerWith(t, func(cfg *api.Config) {
		cfg.DiscoverCT = func(context.Context, string) (ct.Result, error) {
			return ct.Result{}, errors.New("aggregator unavailable")
		}
	})

	if rec := do(t, h, "POST", "/api/domains", map[string]string{"host": "gtbank.com"}); rec.Code != http.StatusCreated {
		t.Fatalf("add: status %d — a CT outage must not refuse the domain", rec.Code)
	}

	listing := certificates(t, h, "gtbank.com")
	if listing.CheckedAt != nil {
		t.Errorf("checked_at = %v, want null — the read failed", listing.CheckedAt)
	}
	if len(listing.Certificates) != 0 {
		t.Errorf("stored %d certificates from a failed read", len(listing.Certificates))
	}
}

func TestCertificatesForAnUnwatchedDomainIsNotFound(t *testing.T) {
	h, _ := newServer(t)
	if rec := do(t, h, "GET", "/api/domains/never-added.com/certificates", nil); rec.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404 — an empty list would read as checked", rec.Code)
	}
}

type certificateListing struct {
	Certificates []map[string]any `json:"certificates"`
	Hostnames    []string         `json:"hostnames"`
	CheckedAt    *time.Time       `json:"checked_at"`
}

func certificates(t *testing.T, h http.Handler, host string) certificateListing {
	t.Helper()
	rec := do(t, h, "GET", "/api/domains/"+host+"/certificates", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("certificates: status %d, body %s", rec.Code, rec.Body)
	}
	var listing certificateListing
	if err := json.Unmarshal(rec.Body.Bytes(), &listing); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return listing
}

// The fail-safe: building a handler with no identity provider and without
// explicitly allowing anonymous access must refuse, not silently serve every
// request as one shared user.
func TestNewFailsClosedWithoutIdentity(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("api.New did not panic when Identify was nil and AllowAnonymous was false")
		}
	}()
	api.New(api.Config{CronSecret: "set", AllowAnonymous: false})
}
