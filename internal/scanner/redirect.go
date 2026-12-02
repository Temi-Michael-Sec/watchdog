package scanner

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const redirectTimeout = 10 * time.Second

// probeRedirect asks the plaintext endpoint what it does, without following
// the answer.
//
// Every other check in this package talks to https:// only, which means a site
// that happily serves plain HTTP and never redirects has been scoring
// identically to one that redirects properly. That is close to grading the
// wrong thing: HSTS only takes effect after a successful HTTPS response, so
// without a redirect the very first visit is downgradeable and the policy
// never arrives.
func probeRedirect(ctx context.Context, domain string) (status int, location string, err error) {
	ctx, cancel := context.WithTimeout(ctx, redirectTimeout)
	defer cancel()

	client := &http.Client{
		Transport: guardedTransport(),
		// The redirect itself is the thing being measured, so following it
		// would destroy the evidence.
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "http://"+domain, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	return resp.StatusCode, resp.Header.Get("Location"), nil
}

// gradeRedirect is pure so the rubric can be tested without a network.
func gradeRedirect(status int, location string, dialErr error) HeaderCheck {
	c := HeaderCheck{Header: "HTTP → HTTPS redirect", MaxPoints: weightRedirect}

	if dialErr != nil {
		if errors.Is(dialErr, syscall.ECONNREFUSED) {
			// Refused is a definite answer: nothing is listening, so there is
			// no plaintext path to downgrade to.
			c.Points = weightRedirect
			c.Present = true
			c.Value = "connection refused on port 80"
			c.Note = "nothing is served over plain HTTP, so there is nothing to downgrade"
			return c
		}

		// Anything else — a timeout, a DNS failure, a reset — means we do not
		// know. Awarding full marks here would hand a perfect score to exactly
		// the site this check exists to catch, and awarding zero would punish
		// a site for our own network trouble. So it is scored out of nothing
		// and drops out of the total.
		c.MaxPoints = 0
		c.Note = "could not be determined: " + dialErr.Error()
		return c
	}

	c.Present = true
	c.Value = fmt.Sprintf("%d %s", status, location)

	if status < 300 || status > 399 {
		if status >= 200 && status < 300 {
			c.Note = "plain HTTP serves content instead of redirecting"
		} else {
			c.Note = fmt.Sprintf("plain HTTP answered %d rather than redirecting", status)
		}
		return c
	}

	target, err := url.Parse(strings.TrimSpace(location))
	switch {
	case err != nil || location == "":
		c.Note = "redirects without a usable Location header"
		return c
	case target.Scheme == "http":
		// Seen in the wild on load balancers whose nodes disagree: plain HTTP
		// redirecting to plain HTTP. The connection is never upgraded, and if
		// it points at itself the browser loops until it gives up.
		c.Note = "redirects to another plain-HTTP URL, so the connection is never upgraded"
		return c
	case target.Scheme != "https":
		c.Note = "redirects, but not to https"
		return c
	}

	switch status {
	case http.StatusMovedPermanently, http.StatusPermanentRedirect:
		c.Points = weightRedirect
	default:
		// A temporary redirect still upgrades this visit, but it tells
		// browsers not to remember, and the HSTS preload list requires a
		// permanent one.
		c.Points = weightRedirect * 2 / 3
		c.Note = fmt.Sprintf("uses a temporary redirect (%d); 301 is required for HSTS preload", status)
	}
	return c
}
