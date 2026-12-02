package api

import (
	"fmt"
	"time"
)

// Limits are the free tier. There is one tier, it is free, and these exist to
// keep it that way: every number below is either a cost that scales with use
// or a way the service could be pointed at somebody else.
//
// They are defined once, enforced by the API, and served to the UI at
// GET /api/limits so the dashboard can never quote a figure that disagrees
// with the one actually applied.
type Limits struct {
	// MaxDomains caps how many domains one account watches. Each one is three
	// network round trips a day, forever.
	MaxDomains int `json:"max_domains"`

	// RescansPerHour bounds user-triggered scans. Scheduled scans do not count
	// against it — only work a person asked for on the spot.
	RescansPerHour int `json:"rescans_per_hour"`

	// RetentionDays is how long scan history is kept. Older scans are deleted,
	// except the most recent for each domain, which is that domain's current
	// state and is never removed.
	RetentionDays int `json:"retention_days"`

	// PublicScansPerWindow bounds the unauthenticated scan endpoint per IP
	// address. Nothing from a public scan is stored at all.
	PublicScansPerWindow int    `json:"public_scans_per_window"`
	PublicScanWindow     string `json:"public_scan_window"`
}

const (
	defaultMaxDomains     = 10
	defaultRescansPerHour = 20
	defaultRetentionDays  = 30
)

// Retention returns the cutoff age for scan history.
func (l Limits) Retention() time.Duration {
	return time.Duration(l.RetentionDays) * 24 * time.Hour
}

// Usage is what the caller has consumed, served alongside the limits so the UI
// can show "3 of 10" without doing its own arithmetic.
type Usage struct {
	Domains int `json:"domains"`
}

type limitsResponse struct {
	Limits Limits `json:"limits"`
	Usage  Usage  `json:"usage"`
}

// humanWindow formats a rate-limit window for a sentence rather than a log
// line: "5 scans per minute", not "5 scans per 1m0s".
func humanWindow(d time.Duration) string {
	switch {
	case d == time.Minute:
		return "minute"
	case d == time.Hour:
		return "hour"
	case d < time.Hour:
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	default:
		return fmt.Sprintf("%d hours", int(d.Hours()))
	}
}
