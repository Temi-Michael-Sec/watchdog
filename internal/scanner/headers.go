package scanner

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Grade string

const (
	GradeA Grade = "A"
	GradeB Grade = "B"
	GradeC Grade = "C"
	GradeD Grade = "D"
	GradeF Grade = "F"
)

// Header weights. These sum to 100, so a score reads directly as a percentage.
//
// HSTS and CSP carry the most because they are the two that actually stop an
// attack rather than making one marginally harder. The rest are cheap
// one-line wins, which is why they are weighted like one-line wins.
//
// The redirect check earns its 15 because HSTS depends on it: the policy only
// arrives after a successful HTTPS response, so without a redirect the first
// visit is downgradeable and the header never lands.
const (
	weightRedirect    = 15
	weightHSTS        = 22
	weightCSP         = 22
	weightFrameOpts   = 13
	weightNoSniff     = 13
	weightReferrer    = 8
	weightPermissions = 7
)

// rubricVersion is recorded on every result. Re-weighting changes every score,
// so without this a stored history silently mixes grades that were never
// comparable.
const rubricVersion = 2

// Grade boundaries, as a percentage of the 100 available points.
const (
	minScoreA = 90
	minScoreB = 80
	minScoreC = 70
	minScoreD = 60
)

// hstsStrongMaxAge is one year in seconds — the minimum the browser preload
// list accepts. Anything shorter leaves a window and earns half credit.
const hstsStrongMaxAge = 31536000

const headerFetchTimeout = 15 * time.Second

type HeaderCheck struct {
	Header    string `json:"header"`
	Present   bool   `json:"present"`
	Value     string `json:"value,omitempty"`
	Points    int    `json:"points"`
	MaxPoints int    `json:"max_points"`
	Note      string `json:"note,omitempty"`
}

type HeaderResult struct {
	Grade         Grade         `json:"grade"`
	Score         int           `json:"score"`
	RubricVersion int           `json:"rubric_version"`
	FinalURL      string        `json:"final_url,omitempty"`
	Checks        []HeaderCheck `json:"checks"`
	Error         string        `json:"error,omitempty"`
}

// CheckHeaders grades a domain's HTTPS response headers, and separately asks
// the plaintext endpoint whether it redirects.
//
// The two are independent endpoints, so they run concurrently — a scan is
// already three round trips to somebody else's server and should not become
// four in sequence.
func CheckHeaders(ctx context.Context, domain string) HeaderResult {
	var (
		status   int
		location string
		probeErr error
		wg       sync.WaitGroup
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		status, location, probeErr = probeRedirect(ctx, domain)
	}()

	resp, err := fetchHead(ctx, "https://"+domain)
	wg.Wait()

	redirect := gradeRedirect(status, location, probeErr)

	if err != nil {
		// The redirect finding is still worth reporting: knowing a host serves
		// plain HTTP while HTTPS is broken is more useful than a bare error.
		return HeaderResult{
			Grade:         GradeF,
			RubricVersion: rubricVersion,
			Checks:        []HeaderCheck{redirect},
			Error:         err.Error(),
		}
	}
	defer resp.Body.Close()

	res := GradeHeaders(resp.Header, redirect)
	res.FinalURL = resp.Request.URL.String()
	return res
}

// GradeHeaders is deliberately pure: no network, no clock. Everything about
// the rubric can be tested by handing it a header map and a redirect finding.
func GradeHeaders(h http.Header, redirect HeaderCheck) HeaderResult {
	csp := strings.TrimSpace(h.Get("Content-Security-Policy"))

	checks := []HeaderCheck{
		redirect,
		gradeHSTS(strings.TrimSpace(h.Get("Strict-Transport-Security"))),
		gradeCSP(csp),
		gradeFrameOptions(strings.TrimSpace(h.Get("X-Frame-Options")), csp),
		gradeNoSniff(strings.TrimSpace(h.Get("X-Content-Type-Options"))),
		gradeReferrer(strings.TrimSpace(h.Get("Referrer-Policy"))),
		gradePermissions(strings.TrimSpace(h.Get("Permissions-Policy"))),
	}

	// Scored against the points actually available rather than a hardcoded
	// 100. A check that could not be determined sets MaxPoints to zero and so
	// drops out of both sides of the ratio — the percentage stays truthful
	// instead of quietly counting an unknown as a failure.
	earned, available := 0, 0
	for _, c := range checks {
		earned += c.Points
		available += c.MaxPoints
	}

	score := 0
	if available > 0 {
		score = int(math.Round(float64(earned) / float64(available) * 100))
	}

	return HeaderResult{
		Grade:         scoreToGrade(score),
		Score:         score,
		RubricVersion: rubricVersion,
		Checks:        checks,
	}
}

func scoreToGrade(score int) Grade {
	switch {
	case score >= minScoreA:
		return GradeA
	case score >= minScoreB:
		return GradeB
	case score >= minScoreC:
		return GradeC
	case score >= minScoreD:
		return GradeD
	default:
		return GradeF
	}
}

func gradeHSTS(v string) HeaderCheck {
	c := HeaderCheck{Header: "Strict-Transport-Security", Value: v, MaxPoints: weightHSTS, Present: v != ""}
	if v == "" {
		c.Note = "missing — the first visit can still be downgraded to HTTP"
		return c
	}
	maxAge, ok := parseMaxAge(v)
	switch {
	case !ok:
		c.Note = "no max-age directive, so the header does nothing"
	case maxAge >= hstsStrongMaxAge:
		c.Points = weightHSTS
	default:
		c.Points = weightHSTS / 2
		c.Note = fmt.Sprintf("max-age is %ds; one year (%ds) is the accepted minimum", maxAge, hstsStrongMaxAge)
	}
	return c
}

func gradeCSP(v string) HeaderCheck {
	c := HeaderCheck{Header: "Content-Security-Policy", Value: v, MaxPoints: weightCSP, Present: v != ""}
	if v == "" {
		c.Note = "missing — no restriction on where scripts may load from"
		return c
	}
	// A policy that allows inline script is still better than nothing, but it
	// leaves the main XSS door open, so it does not earn full marks.
	lower := strings.ToLower(v)
	if strings.Contains(lower, "'unsafe-inline'") || strings.Contains(lower, "'unsafe-eval'") {
		c.Points = weightCSP * 3 / 5
		c.Note = "allows unsafe-inline or unsafe-eval, which undercuts most of the protection"
		return c
	}
	c.Points = weightCSP
	return c
}

func gradeFrameOptions(v, csp string) HeaderCheck {
	c := HeaderCheck{Header: "X-Frame-Options", Value: v, MaxPoints: weightFrameOpts, Present: v != ""}

	switch strings.ToUpper(v) {
	case "DENY", "SAMEORIGIN":
		c.Points = weightFrameOpts
		return c
	}
	// frame-ancestors is the modern replacement and supersedes this header
	// wherever both are understood. Penalising a site for using the better
	// mechanism would be a bug in the rubric, not a finding about the site.
	if strings.Contains(strings.ToLower(csp), "frame-ancestors") {
		c.Points = weightFrameOpts
		c.Note = "superseded by CSP frame-ancestors"
		return c
	}
	if v == "" {
		c.Note = "missing — the page can be framed for clickjacking"
	} else {
		c.Note = fmt.Sprintf("%q is not a recognised value", v)
	}
	return c
}

func gradeNoSniff(v string) HeaderCheck {
	c := HeaderCheck{Header: "X-Content-Type-Options", Value: v, MaxPoints: weightNoSniff, Present: v != ""}
	if strings.EqualFold(v, "nosniff") {
		c.Points = weightNoSniff
		return c
	}
	c.Note = "should be exactly \"nosniff\""
	return c
}

func gradeReferrer(v string) HeaderCheck {
	c := HeaderCheck{Header: "Referrer-Policy", Value: v, MaxPoints: weightReferrer, Present: v != ""}
	switch {
	case v == "":
		c.Note = "missing — full URLs leak to third parties"
	case strings.EqualFold(v, "unsafe-url"):
		c.Note = "unsafe-url leaks the full URL, including to plain HTTP"
	default:
		c.Points = weightReferrer
	}
	return c
}

func gradePermissions(v string) HeaderCheck {
	c := HeaderCheck{Header: "Permissions-Policy", Value: v, MaxPoints: weightPermissions, Present: v != ""}
	if v == "" {
		c.Note = "missing — camera, microphone and geolocation are unrestricted for embeds"
		return c
	}
	c.Points = weightPermissions
	return c
}

// parseMaxAge pulls max-age out of a directive list like
// "max-age=31536000; includeSubDomains; preload".
func parseMaxAge(v string) (int, bool) {
	for _, part := range strings.Split(v, ";") {
		part = strings.TrimSpace(strings.ToLower(part))
		raw, ok := strings.CutPrefix(part, "max-age=")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(strings.Trim(strings.TrimSpace(raw), `"`))
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func fetchHead(ctx context.Context, url string) (*http.Response, error) {
	ctx, cancel := context.WithTimeout(ctx, headerFetchTimeout)
	defer cancel()

	client := &http.Client{Transport: guardedTransport()}

	resp, err := doRequest(ctx, client, http.MethodHead, url)
	if err != nil {
		return nil, err
	}
	// Plenty of servers and CDNs refuse HEAD outright. Falling back to GET
	// costs a body we throw away, but it is the difference between grading a
	// site and reporting a false failure.
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented {
		_ = resp.Body.Close() // discarding this response to retry with GET
		return doRequest(ctx, client, http.MethodGet, url)
	}
	return resp, nil
}

func doRequest(ctx context.Context, client *http.Client, method, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if method == http.MethodGet {
		// We only ever want the headers; drain a bounded amount so the
		// connection can be reused, then stop. A drain error is immaterial —
		// the caller reads headers, not the body.
		_, _ = io.CopyN(io.Discard, resp.Body, 1<<16)
	}
	return resp, nil
}
