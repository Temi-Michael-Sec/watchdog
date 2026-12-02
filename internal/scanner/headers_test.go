package scanner

import (
	"errors"
	"net"
	"net/http"
	"os"
	"syscall"
	"testing"
)

// Redirect findings used by the header table below. Building them through
// gradeRedirect rather than by hand keeps the two rubrics honest with each
// other.
func fullRedirect() HeaderCheck { return gradeRedirect(301, "https://example.com/", nil) }
func noRedirect() HeaderCheck   { return gradeRedirect(200, "", nil) }

func TestGradeRedirect(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		location string
		dialErr  error
		want     int
		wantMax  int
	}{
		{"permanent redirect to https", 301, "https://example.com/", nil, weightRedirect, weightRedirect},
		{"308 permanent redirect", 308, "https://example.com/", nil, weightRedirect, weightRedirect},
		// Still upgrades this visit, but tells browsers not to remember, and
		// the HSTS preload list will not accept it.
		{"temporary redirect", 302, "https://example.com/", nil, weightRedirect * 2 / 3, weightRedirect},
		{"307 temporary redirect", 307, "https://example.com/", nil, weightRedirect * 2 / 3, weightRedirect},
		// Redirecting to a different host over https is fine — apex to www is
		// an ordinary arrangement.
		{"redirect to another host over https", 301, "https://www.example.com/", nil, weightRedirect, weightRedirect},
		{"serves content over plain http", 200, "", nil, 0, weightRedirect},
		{"redirects but stays on http", 301, "http://example.com/", nil, 0, weightRedirect},
		{"redirect with no Location header", 302, "", nil, 0, weightRedirect},
		{"relative redirect is not an upgrade", 301, "/home", nil, 0, weightRedirect},
		{"plain http errors", 404, "", nil, 0, weightRedirect},
		// Refused is a definite answer: nothing is listening, so there is no
		// downgrade path at all.
		{
			"connection refused means no listener", 0, "",
			&net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)},
			weightRedirect, weightRedirect,
		},
		// A timeout is not an answer. Scoring it either way would be a lie, so
		// it drops out of the total entirely.
		{
			"timeout is indeterminate, not a pass", 0, "",
			&net.OpError{Op: "dial", Err: errors.New("i/o timeout")},
			0, 0,
		},
		{"unclassified error is indeterminate", 0, "", errors.New("boom"), 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := gradeRedirect(tt.status, tt.location, tt.dialErr)
			if got.Points != tt.want {
				t.Errorf("points = %d, want %d (note: %s)", got.Points, tt.want, got.Note)
			}
			if got.MaxPoints != tt.wantMax {
				t.Errorf("max points = %d, want %d", got.MaxPoints, tt.wantMax)
			}
		})
	}
}

func TestGradeHeaders(t *testing.T) {
	tests := []struct {
		name      string
		redirect  HeaderCheck
		headers   map[string]string
		wantScore int
		wantGrade Grade
	}{
		{
			name:     "everything set correctly",
			redirect: fullRedirect(),
			headers: map[string]string{
				"Strict-Transport-Security": "max-age=31536000; includeSubDomains; preload",
				"Content-Security-Policy":   "default-src 'self'",
				"X-Frame-Options":           "DENY",
				"X-Content-Type-Options":    "nosniff",
				"Referrer-Policy":           "no-referrer",
				"Permissions-Policy":        "geolocation=(), camera=()",
			},
			wantScore: 100,
			wantGrade: GradeA,
		},
		{
			name:      "bare server with nothing set",
			redirect:  noRedirect(),
			headers:   map[string]string{},
			wantScore: 0,
			wantGrade: GradeF,
		},
		{
			// The case the redirect check exists for: every header perfect, but
			// plain HTTP still serves the site.
			name:     "perfect headers but no HTTPS redirect",
			redirect: noRedirect(),
			headers: map[string]string{
				"Strict-Transport-Security": "max-age=31536000",
				"Content-Security-Policy":   "default-src 'self'",
				"X-Frame-Options":           "DENY",
				"X-Content-Type-Options":    "nosniff",
				"Referrer-Policy":           "no-referrer",
				"Permissions-Policy":        "geolocation=()",
			},
			wantScore: 85,
			wantGrade: GradeB,
		},
		{
			name:     "CSP allowing unsafe-inline loses part of its weight",
			redirect: fullRedirect(),
			headers: map[string]string{
				"Strict-Transport-Security": "max-age=63072000",
				"Content-Security-Policy":   "default-src 'self'; script-src 'self' 'unsafe-inline'",
				"X-Frame-Options":           "SAMEORIGIN",
				"X-Content-Type-Options":    "nosniff",
				"Referrer-Policy":           "strict-origin-when-cross-origin",
				"Permissions-Policy":        "geolocation=()",
			},
			wantScore: 91,
			wantGrade: GradeA,
		},
		{
			name:     "CSP frame-ancestors stands in for X-Frame-Options",
			redirect: fullRedirect(),
			headers: map[string]string{
				"Strict-Transport-Security": "max-age=31536000",
				"Content-Security-Policy":   "default-src 'self'; frame-ancestors 'none'",
				"X-Content-Type-Options":    "nosniff",
				"Referrer-Policy":           "no-referrer",
				"Permissions-Policy":        "geolocation=()",
			},
			wantScore: 100,
			wantGrade: GradeA,
		},
		{
			name:     "HSTS shorter than a year earns half credit",
			redirect: fullRedirect(),
			headers: map[string]string{
				"Strict-Transport-Security": "max-age=3600",
				"Content-Security-Policy":   "default-src 'self'",
				"X-Frame-Options":           "DENY",
				"X-Content-Type-Options":    "nosniff",
				"Referrer-Policy":           "no-referrer",
				"Permissions-Policy":        "geolocation=()",
			},
			wantScore: 89,
			wantGrade: GradeB,
		},
		{
			name:     "HSTS without max-age is decoration",
			redirect: noRedirect(),
			headers: map[string]string{
				"Strict-Transport-Security": "includeSubDomains",
				"X-Content-Type-Options":    "nosniff",
			},
			wantScore: 13,
			wantGrade: GradeF,
		},
		{
			name:      "unsafe-url referrer policy scores nothing",
			redirect:  noRedirect(),
			headers:   map[string]string{"Referrer-Policy": "unsafe-url"},
			wantScore: 0,
			wantGrade: GradeF,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := http.Header{}
			for k, v := range tt.headers {
				h.Set(k, v)
			}

			got := GradeHeaders(h, tt.redirect)
			if got.Score != tt.wantScore {
				t.Errorf("score = %d, want %d", got.Score, tt.wantScore)
				for _, c := range got.Checks {
					t.Logf("  %-28s %d/%d %s", c.Header, c.Points, c.MaxPoints, c.Note)
				}
			}
			if got.Grade != tt.wantGrade {
				t.Errorf("grade = %s, want %s", got.Grade, tt.wantGrade)
			}
			if got.RubricVersion != rubricVersion {
				t.Errorf("rubric version = %d, want %d", got.RubricVersion, rubricVersion)
			}
		})
	}
}

// When a check cannot be determined it leaves the ratio alone: a site with
// otherwise perfect headers still scores 100, not 85.
func TestIndeterminateCheckDoesNotCountAgainstTheScore(t *testing.T) {
	h := http.Header{}
	for k, v := range map[string]string{
		"Strict-Transport-Security": "max-age=31536000",
		"Content-Security-Policy":   "default-src 'self'",
		"X-Frame-Options":           "DENY",
		"X-Content-Type-Options":    "nosniff",
		"Referrer-Policy":           "no-referrer",
		"Permissions-Policy":        "geolocation=()",
	} {
		h.Set(k, v)
	}

	indeterminate := gradeRedirect(0, "", errors.New("i/o timeout"))
	got := GradeHeaders(h, indeterminate)

	if got.Score != 100 {
		t.Errorf("score = %d, want 100 — an unknown check must not read as a failure", got.Score)
		for _, c := range got.Checks {
			t.Logf("  %-28s %d/%d %s", c.Header, c.Points, c.MaxPoints, c.Note)
		}
	}
}

func TestWeightsSumTo100(t *testing.T) {
	// The score is presented to users as a percentage. If the weights ever
	// stop summing to 100 that becomes a lie, so pin it here.
	total := weightRedirect + weightHSTS + weightCSP + weightFrameOpts +
		weightNoSniff + weightReferrer + weightPermissions
	if total != 100 {
		t.Fatalf("header weights sum to %d, want 100", total)
	}
}

func TestParseMaxAge(t *testing.T) {
	cases := []struct {
		in     string
		want   int
		wantOK bool
	}{
		{"max-age=31536000", 31536000, true},
		{"max-age=31536000; includeSubDomains; preload", 31536000, true},
		{"includeSubDomains; max-age=600", 600, true},
		{"MAX-AGE=600", 600, true},
		{`max-age="600"`, 600, true},
		{"includeSubDomains", 0, false},
		{"max-age=abc", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		got, ok := parseMaxAge(c.in)
		if got != c.want || ok != c.wantOK {
			t.Errorf("parseMaxAge(%q) = %d, %v; want %d, %v", c.in, got, ok, c.want, c.wantOK)
		}
	}
}
