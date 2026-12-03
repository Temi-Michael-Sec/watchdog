// Package api exposes the scanner and its stored history over HTTP.
//
// The handler is a plain http.Handler with no framework and no server of its
// own, so the same routes serve a local process (cmd/watchdogd) and a Vercel
// Go Function without changing.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"watchdog/internal/ct"
	"watchdog/internal/scanner"
	"watchdog/internal/store"
)

// Identity is whatever the identity provider tells us about the caller.
//
// This is the seam for auth. Clerk, Stack Auth and Neon Auth all reduce to the
// same two fields, so the provider can be chosen later without the routes,
// the store or the schema changing.
type Identity struct {
	ExternalID string
	Email      string
}

type Config struct {
	Store *store.Store

	// Scan defaults to scanner.Scan. Injected so handler tests do not need
	// the network.
	Scan func(ctx context.Context, host string) (scanner.Report, error)

	// DiscoverCT reads Certificate Transparency logs. Defaults to a live
	// client; injected in tests for the same reason as Scan.
	DiscoverCT func(ctx context.Context, domain string) (ct.Result, error)

	// Identify resolves the caller from the request (a verified token, in
	// deployment). When nil, the server has no way to tell users apart.
	Identify func(*http.Request) (Identity, error)

	// AllowAnonymous must be set explicitly to run without Identify. It maps
	// every request to a single shared user, which is a legitimate local
	// convenience and a data breach in production — so it is opt-in and never
	// the default. New refuses to build a handler that has neither.
	AllowAnonymous bool

	// CronSecret guards the scheduled endpoint. Required in deployment.
	CronSecret string

	// RescanFloor is how stale a scan must be before the cron re-runs it.
	RescanFloor time.Duration

	// BatchLimit caps domains per cron invocation so one pass finishes inside
	// the function timeout.
	BatchLimit int

	// Limits is the free tier. Zero values are filled in with the defaults.
	Limits Limits

	// PublicScanLimit and PublicScanWindow bound the unauthenticated scan
	// endpoint. This is the control that keeps a public scanner from being a
	// way to point traffic at somebody else's server for free.
	PublicScanLimit  int
	PublicScanWindow time.Duration

	// TrustProxyHeaders makes rate limiting read X-Forwarded-For. Only enable
	// it behind a proxy that overwrites the header; otherwise any caller can
	// forge a new identity per request and the limit stops meaning anything.
	TrustProxyHeaders bool

	Logger *slog.Logger
}

// DevIdentity owns every domain when no identity provider is configured.
var DevIdentity = Identity{ExternalID: "dev-user", Email: "dev@localhost"}

const (
	defaultRescanFloor = 6 * time.Hour
	defaultBatchLimit  = 50

	defaultPublicScanLimit  = 5
	defaultPublicScanWindow = time.Minute

	// A public scan is three round trips to a stranger's server; past this it
	// is not coming back.
	publicScanTimeout = 45 * time.Second

	// Ceiling on anonymous scans in flight at once, across all callers.
	maxConcurrentPublicScans = 16
)

type server struct {
	cfg           Config
	log           *slog.Logger
	publicLimiter *limiter
	rescanLimiter *limiter
	// publicSlots caps how many anonymous scans run at once. The per-IP rate
	// limit does not bound a botnet of IPs, and each public scan holds three
	// upstream round trips open for up to 45s — so without a ceiling the
	// endpoint is a way to exhaust the process. A full channel means "busy".
	publicSlots chan struct{}
}

func New(cfg Config) http.Handler {
	if cfg.Scan == nil {
		cfg.Scan = scanner.Scan
	}
	if cfg.DiscoverCT == nil {
		cfg.DiscoverCT = ct.New().Discover
	}
	if cfg.Identify == nil {
		// Fail closed at construction. A server that boots into "everyone is
		// the same account" is worse than one that refuses to boot, and this
		// is the only place that guarantee can hold regardless of which
		// entrypoint (watchdogd, a Vercel function) wired the config.
		if !cfg.AllowAnonymous {
			panic("api.New: no Identify configured and AllowAnonymous is false; " +
				"refusing to serve every request as one shared user")
		}
		cfg.Identify = func(*http.Request) (Identity, error) { return DevIdentity, nil }
	}
	if cfg.RescanFloor == 0 {
		cfg.RescanFloor = defaultRescanFloor
	}
	if cfg.BatchLimit == 0 {
		cfg.BatchLimit = defaultBatchLimit
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.PublicScanLimit == 0 {
		cfg.PublicScanLimit = defaultPublicScanLimit
	}
	if cfg.PublicScanWindow == 0 {
		cfg.PublicScanWindow = defaultPublicScanWindow
	}
	if cfg.Limits.MaxDomains == 0 {
		cfg.Limits.MaxDomains = defaultMaxDomains
	}
	if cfg.Limits.RescansPerHour == 0 {
		cfg.Limits.RescansPerHour = defaultRescansPerHour
	}
	if cfg.Limits.RetentionDays == 0 {
		cfg.Limits.RetentionDays = defaultRetentionDays
	}
	cfg.Limits.PublicScansPerWindow = cfg.PublicScanLimit
	cfg.Limits.PublicScanWindow = humanWindow(cfg.PublicScanWindow)

	s := &server{
		cfg:           cfg,
		log:           cfg.Logger,
		publicLimiter: newLimiter(cfg.PublicScanLimit, cfg.PublicScanWindow),
		rescanLimiter: newLimiter(cfg.Limits.RescansPerHour, time.Hour),
		publicSlots:   make(chan struct{}, maxConcurrentPublicScans),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("POST /api/scan", s.publicScan)
	mux.HandleFunc("GET /api/limits", s.limits)
	mux.HandleFunc("GET /api/domains", s.listDomains)
	mux.HandleFunc("POST /api/domains", s.addDomain)
	mux.HandleFunc("GET /api/domains/{host}", s.getDomain)
	mux.HandleFunc("GET /api/domains/{host}/history", s.domainHistory)
	mux.HandleFunc("GET /api/domains/{host}/certificates", s.domainCertificates)
	mux.HandleFunc("DELETE /api/domains/{host}", s.deleteDomain)
	mux.HandleFunc("POST /api/domains/{host}/rescan", s.rescanDomain)
	mux.HandleFunc("POST /api/cron/scan", s.cronScan)
	return mux
}

// --- handlers ---------------------------------------------------------------

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// publicScan runs one scan for an anonymous caller and returns it without
// storing anything.
//
// Nothing is written to the database on purpose. A log of who scanned what
// would be a privacy liability and a competitive-intelligence file, and the
// feature does not need it.
//
// Everything reported here is already public: it is what any browser sees on
// an ordinary visit. The scanner's address guard refuses private and
// link-local destinations, so this cannot be used to reach inside the network
// it runs in.
func (s *server) publicScan(w http.ResponseWriter, r *http.Request) {
	key := clientKey(r, s.cfg.TrustProxyHeaders)
	if allowed, retryAfter := s.publicLimiter.allow(key, time.Now()); !allowed {
		seconds := int(retryAfter.Seconds()) + 1
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf(
			"Too many scans from this address. Try again in %d seconds.", seconds))
		return
	}

	var body struct {
		Host string `json:"host"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body must be JSON with a \"host\" field")
		return
	}

	host, err := scanner.NormalizeDomain(body.Host)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Take a slot or shed load. Never block waiting for one: a queue of
	// anonymous callers each holding a request open is the pile-up this
	// guards against.
	select {
	case s.publicSlots <- struct{}{}:
		defer func() { <-s.publicSlots }()
	default:
		w.Header().Set("Retry-After", "5")
		writeError(w, http.StatusServiceUnavailable,
			"The scanner is busy. Try again in a few seconds.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), publicScanTimeout)
	defer cancel()

	report, err := s.cfg.Scan(ctx, host)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *server) limits(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}
	domains, err := s.cfg.Store.CountDomains(r.Context(), userID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, limitsResponse{
		Limits: s.cfg.Limits,
		Usage:  Usage{Domains: domains},
	})
}

func (s *server) listDomains(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}
	reports, err := s.cfg.Store.LatestReports(r.Context(), userID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, reports)
}

func (s *server) addDomain(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}

	var body struct {
		Host string `json:"host"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "body must be JSON with a \"host\" field")
		return
	}

	// Checked before the insert, and re-adding an existing domain is exempt —
	// otherwise someone at the cap could not refresh a domain they already
	// watch.
	count, err := s.cfg.Store.CountDomains(r.Context(), userID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if count >= s.cfg.Limits.MaxDomains {
		_, lookupErr := s.cfg.Store.GetDomain(r.Context(), userID, normalizedOrRaw(body.Host))
		alreadyWatched := lookupErr == nil
		if !alreadyWatched {
			writeError(w, http.StatusForbidden, fmt.Sprintf(
				"The free tier watches up to %d domains and you have %d. Remove one to add another.",
				s.cfg.Limits.MaxDomains, count))
			return
		}
	}

	domain, err := s.cfg.Store.AddDomain(r.Context(), userID, body.Host)
	if err != nil {
		// A rejected hostname is the user's typo, not a server fault.
		if !errors.Is(err, store.ErrNotFound) && domain.ID == "" {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		s.fail(w, r, err)
		return
	}

	// Scan before responding so a domain always has at least one scan. That
	// keeps a "pending" state out of the API and out of the UI's types, and
	// it is what the "Add and scan now" button promises.
	report, err := s.scanAndSave(r.Context(), domain)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	// Read the CT logs now as well. The scheduled scan skips a domain scanned
	// minutes ago, so without this a new domain waits up to RescanFloor before
	// the dashboard can say anything about its other hostnames. Best-effort,
	// as in the cron: the aggregators are free services that go down, which is
	// no reason to refuse the domain, and a failed read leaves the domain
	// "not checked yet" rather than "nothing found". Bounded because a person
	// is waiting on this response.
	ctCtx, cancel := context.WithTimeout(r.Context(), addCTTimeout)
	if _, err := s.refreshCT(ctCtx, domain); err != nil {
		s.log.WarnContext(r.Context(), "certificate transparency read on add failed",
			"host", domain.Host, "error", err)
	}
	cancel()

	writeJSON(w, http.StatusCreated, report)
}

// addCTTimeout caps the CT read when a domain is added. The client allows
// longer per source, which suits the cron; here someone is watching a spinner.
const addCTTimeout = 15 * time.Second

func (s *server) getDomain(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}
	host, ok := s.host(w, r)
	if !ok {
		return
	}

	report, err := s.cfg.Store.LatestReport(r.Context(), userID, host)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *server) domainHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}
	host, ok := s.host(w, r)
	if !ok {
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	history, err := s.cfg.Store.ScanHistory(r.Context(), userID, host, limit)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(history) == 0 {
		// No scans means no such domain for this user; an empty array would
		// read as "watched, never checked", which is not a state we allow.
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, history)
}

// domainCertificates lists every certificate seen in Certificate Transparency
// logs for this domain and its subdomains.
func (s *server) domainCertificates(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}
	host, ok := s.host(w, r)
	if !ok {
		return
	}

	// Read first: it is also the ownership check, so an unknown domain is a
	// 404 rather than an empty list that reads as "checked, nothing there".
	checkedAt, err := s.cfg.Store.CTCheckedAt(r.Context(), userID, host)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	issuances, err := s.cfg.Store.ListIssuances(r.Context(), userID, host, limit)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	// Hostnames nobody typed in: the discovery half of the feature.
	seen := map[string]struct{}{}
	for _, issuance := range issuances {
		for _, name := range issuance.DNSNames {
			name = strings.ToLower(strings.TrimSpace(name))
			if name != "" && !strings.HasPrefix(name, "*.") {
				seen[name] = struct{}{}
			}
		}
	}
	hostnames := make([]string, 0, len(seen))
	for name := range seen {
		hostnames = append(hostnames, name)
	}
	sort.Strings(hostnames)

	writeJSON(w, http.StatusOK, map[string]any{
		"certificates": issuances,
		"hostnames":    hostnames,
		// null until the logs have been read once. Without it, an empty list
		// cannot be told apart from "never looked".
		"checked_at": checkedAt,
	})
}

func (s *server) deleteDomain(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}
	host, ok := s.host(w, r)
	if !ok {
		return
	}

	if err := s.cfg.Store.DeleteDomain(r.Context(), userID, host); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) rescanDomain(w http.ResponseWriter, r *http.Request) {
	userID, ok := s.user(w, r)
	if !ok {
		return
	}
	host, ok := s.host(w, r)
	if !ok {
		return
	}

	domain, err := s.cfg.Store.GetDomain(r.Context(), userID, host)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	// Deliberately not subject to RescanFloor — this is a person waiting for
	// an answer. It is bounded per account instead, because on-demand work is
	// the part a user can spend without limit.
	if allowed, retryAfter := s.rescanLimiter.allow(userID, time.Now()); !allowed {
		minutes := int(retryAfter.Minutes()) + 1
		w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, fmt.Sprintf(
			"You have used all %d on-demand rescans for this hour. Scheduled scans still run; try again in %d minutes.",
			s.cfg.Limits.RescansPerHour, minutes))
		return
	}

	report, err := s.scanAndSave(r.Context(), domain)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// cronScan rescans every domain whose newest scan is older than RescanFloor.
// Intended for a Vercel Cron Job, not for browsers.
func (s *server) cronScan(w http.ResponseWriter, r *http.Request) {
	if !s.authorizeCron(w, r) {
		return
	}

	due, err := s.cfg.Store.DueForScan(r.Context(), s.cfg.RescanFloor, s.cfg.BatchLimit)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	var scanned, failed, newCerts int
	for _, domain := range due {
		if _, err := s.scanAndSave(r.Context(), domain); err != nil {
			// One unreachable host must not abandon the rest of the batch.
			s.log.WarnContext(r.Context(), "scan failed",
				"host", domain.Host, "error", err)
			failed++
			continue
		}
		scanned++

		// Certificate Transparency is refreshed on the same schedule, and
		// failure here never fails the scan: the CT aggregators are free
		// community services that go down, and a missing certificate list is
		// not a reason to lose an expiry reading.
		fresh, err := s.refreshCT(r.Context(), domain)
		if err != nil {
			s.log.WarnContext(r.Context(), "certificate transparency refresh failed",
				"host", domain.Host, "error", err)
			continue
		}
		newCerts += fresh
	}

	// Retention runs with the schedule rather than on its own timer: the cron
	// is already the thing that wakes up daily, and one job is one thing to
	// keep working.
	pruned, err := s.cfg.Store.PruneScans(r.Context(), s.cfg.Limits.Retention())
	if err != nil {
		s.log.ErrorContext(r.Context(), "prune failed", "error", err)
	}

	writeJSON(w, http.StatusOK, map[string]int64{
		"due": int64(len(due)), "scanned": int64(scanned),
		"failed": int64(failed), "pruned": pruned,
		"new_certificates": int64(newCerts),
	})
}

// --- helpers ----------------------------------------------------------------

// refreshCT records any certificate not seen before and returns how many were
// new. A domain whose registration is delegated still has certificates, so
// this runs for every domain.
func (s *server) refreshCT(ctx context.Context, domain store.Domain) (int, error) {
	result, err := s.cfg.DiscoverCT(ctx, domain.Host)
	if err != nil {
		return 0, err
	}

	fresh, err := s.cfg.Store.SaveIssuances(ctx, domain.ID, result.Issuances)
	if err != nil {
		return 0, err
	}
	// Only after the save: a domain is "checked" once its certificates are
	// actually stored, never on the strength of a lookup we then lost.
	if err := s.cfg.Store.MarkCTChecked(ctx, domain.ID); err != nil {
		return len(fresh), err
	}
	for _, issuance := range fresh {
		s.log.InfoContext(ctx, "new certificate observed",
			"host", domain.Host, "issuer", issuance.Issuer,
			"names", strings.Join(issuance.DNSNames, ","))
	}
	return len(fresh), nil
}

func (s *server) scanAndSave(ctx context.Context, domain store.Domain) (scanner.Report, error) {
	report, err := s.cfg.Scan(ctx, domain.Host)
	if err != nil {
		return scanner.Report{}, err
	}
	if err := s.cfg.Store.SaveScan(ctx, domain.ID, report); err != nil {
		return scanner.Report{}, err
	}
	return report, nil
}

func (s *server) user(w http.ResponseWriter, r *http.Request) (string, bool) {
	identity, err := s.cfg.Identify(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "not signed in")
		return "", false
	}
	userID, err := s.cfg.Store.EnsureUser(r.Context(), identity.ExternalID, identity.Email)
	if err != nil {
		s.fail(w, r, err)
		return "", false
	}
	return userID, true
}

func (s *server) host(w http.ResponseWriter, r *http.Request) (string, bool) {
	host, err := scanner.NormalizeDomain(r.PathValue("host"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return "", false
	}
	return host, true
}

func (s *server) authorizeCron(w http.ResponseWriter, r *http.Request) bool {
	if s.cfg.CronSecret == "" {
		// Refusing is the safe default. An unguarded scan endpoint is exactly
		// the amplification vector this project is supposed to avoid.
		writeError(w, http.StatusServiceUnavailable, "cron secret not configured")
		return false
	}
	got := r.Header.Get("Authorization")
	want := "Bearer " + s.cfg.CronSecret
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		writeError(w, http.StatusUnauthorized, "bad cron secret")
		return false
	}
	return true
}

func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	s.log.ErrorContext(r.Context(), "request failed",
		"method", r.Method, "path", r.URL.Path, "error", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// normalizedOrRaw is best-effort: if the host cannot be normalised the caller
// is about to get a validation error anyway.
func normalizedOrRaw(host string) string {
	if normalized, err := scanner.NormalizeDomain(host); err == nil {
		return normalized
	}
	return host
}
