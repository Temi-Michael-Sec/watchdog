package api

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// limiter is a fixed-window counter keyed by client.
//
// In-memory, so it is per-instance: two instances behind a load balancer each
// allow the full quota. That is a known limit, not an oversight — a shared
// counter needs Redis, and this is the control that has to exist before the
// public endpoint ships at all.
type limiter struct {
	mu        sync.Mutex
	hits      map[string][]time.Time
	limit     int
	window    time.Duration
	lastSweep time.Time
}

func newLimiter(limit int, window time.Duration) *limiter {
	return &limiter{hits: map[string][]time.Time{}, limit: limit, window: window}
}

// allow records an attempt and reports whether it may proceed, along with how
// long to wait if not.
func (l *limiter) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)

	// Pruning the current key on access is not enough: a caller seen once and
	// never again leaves an entry forever, and the public endpoint sees a new
	// IP on every request. Sweep the whole map about once per window so the
	// map is bounded by *active* callers, not by every IP ever seen —
	// otherwise it is a slow memory-exhaustion DoS.
	if now.Sub(l.lastSweep) > l.window {
		for key, times := range l.hits {
			if len(times) == 0 || times[len(times)-1].Before(cutoff) {
				delete(l.hits, key)
			}
		}
		l.lastSweep = now
	}
	kept := l.hits[key][:0]
	for _, at := range l.hits[key] {
		if at.After(cutoff) {
			kept = append(kept, at)
		}
	}

	if len(kept) >= l.limit {
		l.hits[key] = kept
		return false, kept[0].Add(l.window).Sub(now)
	}

	l.hits[key] = append(kept, now)
	return true, 0
}

// clientKey identifies the caller for rate limiting.
//
// X-Forwarded-For is only consulted when the deployment says it sits behind a
// proxy. Trusting it unconditionally would make the limit meaningless: anyone
// could send a different value on every request and never be counted twice.
func clientKey(r *http.Request, trustProxy bool) string {
	if trustProxy {
		// Use the RIGHTMOST entry, not the leftmost. Proxies append the
		// address they received the connection from, so the last hop is the
		// one our own trusted proxy added and is the only value a client
		// cannot forge. The leftmost is fully client-controlled and would let
		// a caller mint a fresh identity per request to evade the limit.
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			parts := strings.Split(forwarded, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				if ip := strings.TrimSpace(parts[i]); ip != "" {
					return ip
				}
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
