// Package store persists domains and their scan history in Postgres.
package store

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"watchdog/internal/ct"
	"watchdog/internal/scanner"
)

//go:embed migrations/*.sql
var migrations embed.FS

// ErrNotFound is returned when a lookup matches no row. Callers turn this into
// a 404 rather than a 500.
var ErrNotFound = errors.New("not found")

type Store struct{ pool *pgxpool.Pool }

// Open connects and verifies the connection. The DSN is a standard Postgres
// URL, which is what Neon hands out.
func Open(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

// Migrate applies every migration in filename order.
//
// Each one is written to be idempotent, so this is safe to run on every boot —
// which matters when the process is a function that may cold-start at any time.
func (s *Store) Migrate(ctx context.Context) error {
	entries, err := migrations.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		sql, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if _, err := s.pool.Exec(ctx, string(sql)); err != nil {
			return fmt.Errorf("migrate %s: %w", name, err)
		}
	}
	return nil
}

type Domain struct {
	ID                string     `json:"id"`
	Host              string     `json:"host"`
	RegistrableDomain string     `json:"registrable_domain,omitempty"`
	Suffix            string     `json:"suffix,omitempty"`
	Delegated         bool       `json:"delegated"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

// EnsureUser upserts by the identity provider's user id and returns our id.
//
// Auth is not wired yet, so this is also what the development stub calls. When
// a real provider lands, external_id is whatever it issues.
func (s *Store) EnsureUser(ctx context.Context, externalID, email string) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (external_id, email)
		VALUES ($1, $2)
		ON CONFLICT (external_id) DO UPDATE SET email = EXCLUDED.email
		RETURNING id`, externalID, email).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("ensure user: %w", err)
	}
	return id, nil
}

// AddDomain normalizes the input, resolves what is actually registrable, and
// stores both. Re-adding a host the user already has returns the existing row
// rather than failing, so the "add" button is idempotent.
func (s *Store) AddDomain(ctx context.Context, userID, rawHost string) (Domain, error) {
	host, err := scanner.NormalizeDomain(rawHost)
	if err != nil {
		return Domain{}, err
	}

	// A failure here is not fatal: the certificate and header checks still
	// work on a host whose registration we cannot resolve.
	var registrable, suffix string
	var delegated bool
	if reg, err := scanner.RegistrableDomain(host); err == nil {
		registrable, suffix, delegated = reg.Domain, reg.Suffix, reg.Delegated
	}

	var d Domain
	err = s.pool.QueryRow(ctx, `
		INSERT INTO domains (user_id, host, registrable_domain, suffix, delegated)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), $5)
		ON CONFLICT (user_id, host) DO UPDATE
			SET registrable_domain = EXCLUDED.registrable_domain,
			    suffix             = EXCLUDED.suffix,
			    delegated          = EXCLUDED.delegated
		RETURNING id, host, COALESCE(registrable_domain, ''), COALESCE(suffix, ''),
		          delegated, verified_at, created_at`,
		userID, host, registrable, suffix, delegated,
	).Scan(&d.ID, &d.Host, &d.RegistrableDomain, &d.Suffix, &d.Delegated, &d.VerifiedAt, &d.CreatedAt)
	if err != nil {
		return Domain{}, fmt.Errorf("add domain: %w", err)
	}
	return d, nil
}

func (s *Store) GetDomain(ctx context.Context, userID, host string) (Domain, error) {
	var d Domain
	err := s.pool.QueryRow(ctx, `
		SELECT id, host, COALESCE(registrable_domain, ''), COALESCE(suffix, ''),
		       delegated, verified_at, created_at
		FROM domains WHERE user_id = $1 AND host = $2`, userID, host,
	).Scan(&d.ID, &d.Host, &d.RegistrableDomain, &d.Suffix, &d.Delegated, &d.VerifiedAt, &d.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Domain{}, ErrNotFound
	}
	if err != nil {
		return Domain{}, fmt.Errorf("get domain: %w", err)
	}
	return d, nil
}

func (s *Store) DeleteDomain(ctx context.Context, userID, host string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM domains WHERE user_id = $1 AND host = $2`, userID, host)
	if err != nil {
		return fmt.Errorf("delete domain: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SaveScan records one scan. The three result structs are stored as jsonb
// exactly as the scanner produced them.
func (s *Store) SaveScan(ctx context.Context, domainID string, r scanner.Report) error {
	cert, err := json.Marshal(r.Cert)
	if err != nil {
		return err
	}
	registration, err := json.Marshal(r.Registration)
	if err != nil {
		return err
	}
	headers, err := json.Marshal(r.Headers)
	if err != nil {
		return err
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO scans (domain_id, checked_at, severity, cert, registration, headers)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		domainID, r.CheckedAt, string(r.Severity), cert, registration, headers)
	if err != nil {
		return fmt.Errorf("save scan: %w", err)
	}
	return nil
}

// LatestReports returns the most recent scan for each of the user's domains.
//
// Domains with no scan yet are omitted — AddDomain scans before returning, so
// in practice every domain has one. That keeps a "pending" state out of the
// API and out of the UI's type definitions.
func (s *Store) LatestReports(ctx context.Context, userID string) ([]scanner.Report, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.host, s.checked_at, s.severity, s.cert, s.registration, s.headers
		FROM domains d
		JOIN LATERAL (
			SELECT checked_at, severity, cert, registration, headers
			FROM scans WHERE domain_id = d.id
			ORDER BY checked_at DESC LIMIT 1
		) s ON true
		WHERE d.user_id = $1
		ORDER BY d.host`, userID)
	if err != nil {
		return nil, fmt.Errorf("latest reports: %w", err)
	}
	defer rows.Close()

	reports := []scanner.Report{}
	for rows.Next() {
		r, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, rows.Err()
}

func (s *Store) LatestReport(ctx context.Context, userID, host string) (scanner.Report, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.host, s.checked_at, s.severity, s.cert, s.registration, s.headers
		FROM domains d
		JOIN LATERAL (
			SELECT checked_at, severity, cert, registration, headers
			FROM scans WHERE domain_id = d.id
			ORDER BY checked_at DESC LIMIT 1
		) s ON true
		WHERE d.user_id = $1 AND d.host = $2`, userID, host)
	if err != nil {
		return scanner.Report{}, fmt.Errorf("latest report: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return scanner.Report{}, err
		}
		return scanner.Report{}, ErrNotFound
	}
	return scanReport(rows)
}

// StoredIssuance is a CT observation with the moment we first saw it.
type StoredIssuance struct {
	ct.Issuance
	FirstSeen time.Time `json:"first_seen"`
}

// SaveIssuances records CT observations and returns only the ones that were
// not already known for this domain.
//
// "Newly inserted" is the signal. The database's uniqueness constraint decides
// what is new, rather than the application comparing lists — so a concurrent
// second scan cannot report the same certificate as new twice.
func (s *Store) SaveIssuances(ctx context.Context, domainID string, issuances []ct.Issuance) ([]ct.Issuance, error) {
	var fresh []ct.Issuance

	for _, issuance := range issuances {
		var inserted string
		err := s.pool.QueryRow(ctx, `
			INSERT INTO ct_certificates
			    (domain_id, fingerprint, dns_names, issuer, not_before, not_after)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (domain_id, fingerprint) DO NOTHING
			RETURNING fingerprint`,
			domainID, issuance.Fingerprint, issuance.DNSNames, issuance.Issuer,
			nullableTime(issuance.NotBefore), nullableTime(issuance.NotAfter),
		).Scan(&inserted)

		if errors.Is(err, pgx.ErrNoRows) {
			continue // already known
		}
		if err != nil {
			return nil, fmt.Errorf("save issuance: %w", err)
		}
		fresh = append(fresh, issuance)
	}
	return fresh, nil
}

// ListIssuances returns the certificates seen for a domain, newest first.
func (s *Store) ListIssuances(ctx context.Context, userID, host string, limit int) ([]StoredIssuance, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	rows, err := s.pool.Query(ctx, `
		SELECT c.fingerprint, c.dns_names, COALESCE(c.issuer, ''),
		       c.not_before, c.not_after, c.first_seen
		FROM ct_certificates c
		JOIN domains d ON d.id = c.domain_id
		WHERE d.user_id = $1 AND d.host = $2
		ORDER BY c.first_seen DESC, c.not_before DESC
		LIMIT $3`, userID, host, limit)
	if err != nil {
		return nil, fmt.Errorf("list issuances: %w", err)
	}
	defer rows.Close()

	out := []StoredIssuance{}
	for rows.Next() {
		var (
			item                StoredIssuance
			notBefore, notAfter *time.Time
		)
		if err := rows.Scan(&item.Fingerprint, &item.DNSNames, &item.Issuer,
			&notBefore, &notAfter, &item.FirstSeen); err != nil {
			return nil, err
		}
		if notBefore != nil {
			item.NotBefore = *notBefore
		}
		if notAfter != nil {
			item.NotAfter = *notAfter
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// MarkCTChecked records that the domain's Certificate Transparency logs were
// just read successfully, whether or not they held anything new.
func (s *Store) MarkCTChecked(ctx context.Context, domainID string) error {
	if _, err := s.pool.Exec(ctx,
		`UPDATE domains SET ct_checked_at = now() WHERE id = $1`, domainID); err != nil {
		return fmt.Errorf("mark ct checked: %w", err)
	}
	return nil
}

// CTCheckedAt is when the user's domain last had its Certificate Transparency
// logs read, or nil if they never have. ErrNotFound if the user does not watch
// the domain.
func (s *Store) CTCheckedAt(ctx context.Context, userID, host string) (*time.Time, error) {
	var at *time.Time
	err := s.pool.QueryRow(ctx,
		`SELECT ct_checked_at FROM domains WHERE user_id = $1 AND host = $2`,
		userID, host,
	).Scan(&at)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("ct checked at: %w", err)
	}
	return at, nil
}

// nullableTime keeps a zero time out of the database as NULL, so "we do not
// know when this was issued" is not stored as the year 1.
func nullableTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// CountDomains is how many domains a user is watching, for enforcing the cap.
func (s *Store) CountDomains(ctx context.Context, userID string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM domains WHERE user_id = $1`, userID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count domains: %w", err)
	}
	return n, nil
}

// PruneScans deletes scan history older than the retention window and returns
// how many rows went.
//
// The newest scan for each domain is always kept, however old it is. That row
// is the domain's current state — deleting it because nothing has scanned
// recently would blank the dashboard for exactly the domains most likely to be
// broken.
func (s *Store) PruneScans(ctx context.Context, retention time.Duration) (int64, error) {
	cutoff := time.Now().Add(-retention)

	tag, err := s.pool.Exec(ctx, `
		DELETE FROM scans
		WHERE checked_at < $1
		  AND id NOT IN (
		      SELECT DISTINCT ON (domain_id) id
		      FROM scans
		      ORDER BY domain_id, checked_at DESC
		  )`, cutoff)
	if err != nil {
		return 0, fmt.Errorf("prune scans: %w", err)
	}
	return tag.RowsAffected(), nil
}

// ScanHistory returns a domain's scans, newest first.
//
// Every scan has always been written; until now only the newest was ever read
// back. The history is what turns a snapshot into a record — "this graded A
// until the twelfth" is the question a monitoring tool exists to answer.
func (s *Store) ScanHistory(ctx context.Context, userID, host string, limit int) ([]scanner.Report, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	rows, err := s.pool.Query(ctx, `
		SELECT d.host, s.checked_at, s.severity, s.cert, s.registration, s.headers
		FROM domains d
		JOIN scans s ON s.domain_id = d.id
		WHERE d.user_id = $1 AND d.host = $2
		ORDER BY s.checked_at DESC
		LIMIT $3`, userID, host, limit)
	if err != nil {
		return nil, fmt.Errorf("scan history: %w", err)
	}
	defer rows.Close()

	reports := []scanner.Report{}
	for rows.Next() {
		r, err := scanReport(rows)
		if err != nil {
			return nil, err
		}
		reports = append(reports, r)
	}
	return reports, rows.Err()
}

// DueForScan returns domains whose newest scan is older than staleness, oldest
// first. Domains never scanned come first.
//
// This is the re-scan floor: a certificate cannot meaningfully change faster
// than this, so re-checking sooner is traffic sent to someone else's server
// for no reason.
func (s *Store) DueForScan(ctx context.Context, staleness time.Duration, limit int) ([]Domain, error) {
	cutoff := time.Now().Add(-staleness)

	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.host, COALESCE(d.registrable_domain, ''), COALESCE(d.suffix, ''),
		       d.delegated, d.verified_at, d.created_at
		FROM domains d
		LEFT JOIN LATERAL (
			SELECT checked_at FROM scans WHERE domain_id = d.id
			ORDER BY checked_at DESC LIMIT 1
		) s ON true
		WHERE s.checked_at IS NULL OR s.checked_at < $1
		ORDER BY s.checked_at ASC NULLS FIRST
		LIMIT $2`, cutoff, limit)
	if err != nil {
		return nil, fmt.Errorf("due for scan: %w", err)
	}
	defer rows.Close()

	domains := []Domain{}
	for rows.Next() {
		var d Domain
		if err := rows.Scan(&d.ID, &d.Host, &d.RegistrableDomain, &d.Suffix,
			&d.Delegated, &d.VerifiedAt, &d.CreatedAt); err != nil {
			return nil, err
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func scanReport(rows pgx.Rows) (scanner.Report, error) {
	var (
		r                           scanner.Report
		severity                    string
		cert, registration, headers []byte
	)
	if err := rows.Scan(&r.Domain, &r.CheckedAt, &severity, &cert, &registration, &headers); err != nil {
		return scanner.Report{}, err
	}
	r.Severity = scanner.Severity(severity)
	if err := json.Unmarshal(cert, &r.Cert); err != nil {
		return scanner.Report{}, fmt.Errorf("decode cert: %w", err)
	}
	if err := json.Unmarshal(registration, &r.Registration); err != nil {
		return scanner.Report{}, fmt.Errorf("decode registration: %w", err)
	}
	if err := json.Unmarshal(headers, &r.Headers); err != nil {
		return scanner.Report{}, fmt.Errorf("decode headers: %w", err)
	}
	return r, nil
}
