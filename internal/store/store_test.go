package store_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"watchdog/internal/scanner"
	"watchdog/internal/store"
)

func newStore(t *testing.T) (*store.Store, string) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database test")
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

	truncate := func() {
		conn, err := pgx.Connect(ctx, dsn)
		if err != nil {
			t.Fatalf("connect: %v", err)
		}
		defer conn.Close(ctx)
		if _, err := conn.Exec(ctx,
			`TRUNCATE alerts, scans, domains, users RESTART IDENTITY CASCADE`); err != nil {
			t.Fatalf("truncate: %v", err)
		}
	}
	truncate()
	t.Cleanup(truncate)

	userID, err := db.EnsureUser(ctx, "test-user", "test@example.com")
	if err != nil {
		t.Fatalf("ensure user: %v", err)
	}
	return db, userID
}

func report(host string, at time.Time) scanner.Report {
	return scanner.Report{
		Domain:    host,
		CheckedAt: at,
		Severity:  scanner.SeverityOK,
		Cert:      scanner.CertResult{Status: scanner.CertOK, DaysRemaining: 60},
		Headers:   scanner.HeaderResult{Grade: scanner.GradeA, Score: 95},
	}
}

func TestPruneScansKeepsTheNewestEvenWhenItIsOld(t *testing.T) {
	db, userID := newStore(t)
	ctx := context.Background()

	domain, err := db.AddDomain(ctx, userID, "gtbank.com")
	if err != nil {
		t.Fatalf("add domain: %v", err)
	}

	now := time.Now()
	ages := []time.Duration{
		1 * time.Hour,        // inside the window
		10 * 24 * time.Hour,  // inside
		45 * 24 * time.Hour,  // outside
		200 * 24 * time.Hour, // far outside
	}
	for _, age := range ages {
		if err := db.SaveScan(ctx, domain.ID, report("gtbank.com", now.Add(-age))); err != nil {
			t.Fatalf("save scan: %v", err)
		}
	}

	pruned, err := db.PruneScans(ctx, 30*24*time.Hour)
	if err != nil {
		t.Fatalf("prune: %v", err)
	}
	if pruned != 2 {
		t.Errorf("pruned %d scans, want 2", pruned)
	}

	history, err := db.ScanHistory(ctx, userID, "gtbank.com", 50)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("history has %d entries, want 2", len(history))
	}
}

// A domain nobody has scanned for months must still show its last known state.
// Pruning it away would blank the dashboard for exactly the domains most likely
// to be broken.
func TestPruneScansNeverEmptiesADomain(t *testing.T) {
	db, userID := newStore(t)
	ctx := context.Background()

	domain, err := db.AddDomain(ctx, userID, "forgotten.com")
	if err != nil {
		t.Fatalf("add domain: %v", err)
	}
	// One scan, a year old. Everything about it is past the retention window.
	if err := db.SaveScan(ctx, domain.ID, report("forgotten.com", time.Now().AddDate(-1, 0, 0))); err != nil {
		t.Fatalf("save scan: %v", err)
	}

	if _, err := db.PruneScans(ctx, 30*24*time.Hour); err != nil {
		t.Fatalf("prune: %v", err)
	}

	reports, err := db.LatestReports(ctx, userID)
	if err != nil {
		t.Fatalf("latest reports: %v", err)
	}
	if len(reports) != 1 {
		t.Fatalf("the domain vanished from the dashboard after pruning: %d reports", len(reports))
	}
}

func TestCountDomains(t *testing.T) {
	db, userID := newStore(t)
	ctx := context.Background()

	for _, host := range []string{"a.com", "b.com", "c.com"} {
		if _, err := db.AddDomain(ctx, userID, host); err != nil {
			t.Fatalf("add %s: %v", host, err)
		}
	}
	// Re-adding must not inflate the count.
	if _, err := db.AddDomain(ctx, userID, "a.com"); err != nil {
		t.Fatalf("re-add: %v", err)
	}

	n, err := db.CountDomains(ctx, userID)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 3 {
		t.Errorf("count = %d, want 3", n)
	}
}
