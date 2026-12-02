package api

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimiterEvictsIdleKeys(t *testing.T) {
	l := newLimiter(5, time.Minute)
	base := time.Now()

	// A thousand one-shot callers, each seen once and never again — the shape
	// of the public endpoint's traffic.
	for i := 0; i < 1000; i++ {
		l.allow(fingerprintKey(i), base)
	}
	if len(l.hits) != 1000 {
		t.Fatalf("expected 1000 tracked keys, got %d", len(l.hits))
	}

	// A later request, past the window, must trigger the sweep and drop the
	// stale keys instead of growing the map forever.
	l.allow("fresh", base.Add(2*time.Minute))
	if len(l.hits) != 1 {
		t.Errorf("idle keys were not evicted: %d keys remain, want 1", len(l.hits))
	}
}

func TestClientKeyUsesRightmostForwardedEntry(t *testing.T) {
	r := httptest.NewRequest("POST", "/api/scan", nil)
	r.RemoteAddr = "10.0.0.1:5000"
	// The client forged the leftmost value; the trusted proxy appended the
	// real one on the right.
	r.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.9")

	if got := clientKey(r, true); got != "203.0.113.9" {
		t.Errorf("clientKey = %q, want the rightmost (proxy-added) entry 203.0.113.9", got)
	}

	// Without trustProxy the header is ignored entirely.
	if got := clientKey(r, false); got != "10.0.0.1" {
		t.Errorf("clientKey = %q, want the socket address when proxy is not trusted", got)
	}
}

func fingerprintKey(i int) string {
	return "caller-" + time.Duration(i).String()
}
