package ct

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

const certSpotterBody = `[
  {"dns_names":["*.paystack.com","paystack.com"],
   "issuer":{"friendly_name":"Amazon Trust Services","name":"C=US, O=Amazon, CN=Amazon RSA 2048 M04"},
   "not_before":"2025-11-12T00:00:00Z","not_after":"2026-12-11T23:59:59Z","revoked":false},
  {"dns_names":["api.paystack.com","dashboard.paystack.com"],
   "issuer":{"friendly_name":"Let's Encrypt","name":"C=US, O=Let's Encrypt, CN=R11"},
   "not_before":"2026-06-01T00:00:00Z","not_after":"2026-08-30T00:00:00Z","revoked":false}
]`

// crt.sh packs names into one newline-separated field and omits the Z.
const crtShBody = `[
  {"issuer_name":"C=US, O=Let's Encrypt, CN=R11",
   "name_value":"api.paystack.com\ndashboard.paystack.com",
   "not_before":"2026-06-01T00:00:00","not_after":"2026-08-30T00:00:00"}
]`

func serve(t *testing.T, status int, body string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestDiscoverCollectsHostnames(t *testing.T) {
	client := New(CertSpotter{BaseURL: serve(t, http.StatusOK, certSpotterBody)})

	got, err := client.Discover(context.Background(), "paystack.com")
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if got.Source != "certspotter" {
		t.Errorf("source = %q", got.Source)
	}
	if len(got.Issuances) != 2 {
		t.Fatalf("issuances = %d, want 2", len(got.Issuances))
	}

	// Wildcards are dropped: "*.paystack.com" is not a host anyone can connect
	// to, and it would put an unscannable name in the inventory.
	want := []string{"api.paystack.com", "dashboard.paystack.com", "paystack.com"}
	if !slices.Equal(got.Hostnames, want) {
		t.Errorf("hostnames = %v, want %v", got.Hostnames, want)
	}
}

// The whole point of storing these is alerting on new ones, so falling back to
// the second source must not make every certificate look newly discovered.
func TestFingerprintIsStableAcrossSources(t *testing.T) {
	spotter := New(CertSpotter{BaseURL: serve(t, http.StatusOK, certSpotterBody)})
	crtsh := New(CrtSh{BaseURL: serve(t, http.StatusOK, crtShBody)})

	fromSpotter, err := spotter.Discover(context.Background(), "paystack.com")
	if err != nil {
		t.Fatalf("certspotter: %v", err)
	}
	fromCrtSh, err := crtsh.Discover(context.Background(), "paystack.com")
	if err != nil {
		t.Fatalf("crt.sh: %v", err)
	}

	// Both reported the same Let's Encrypt certificate.
	var spotterPrint string
	for _, issuance := range fromSpotter.Issuances {
		if slices.Contains(issuance.DNSNames, "api.paystack.com") {
			spotterPrint = issuance.Fingerprint
		}
	}
	if spotterPrint == "" {
		t.Fatal("did not find the shared certificate in the certspotter result")
	}
	if fromCrtSh.Issuances[0].Fingerprint != spotterPrint {
		t.Errorf("fingerprints differ across sources:\n  certspotter %s\n  crt.sh      %s",
			spotterPrint, fromCrtSh.Issuances[0].Fingerprint)
	}
}

// crt.sh was returning 502 for an entire afternoon while this was written.
func TestDiscoverFallsBackWhenTheFirstSourceIsDown(t *testing.T) {
	client := New(
		CertSpotter{BaseURL: serve(t, http.StatusBadGateway, "<html>502</html>")},
		CrtSh{BaseURL: serve(t, http.StatusOK, crtShBody)},
	)

	got, err := client.Discover(context.Background(), "paystack.com")
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if got.Source != "crt.sh" {
		t.Errorf("source = %q, want the fallback to have answered", got.Source)
	}
}

func TestDiscoverReportsWhenNothingAnswers(t *testing.T) {
	client := New(
		CertSpotter{BaseURL: serve(t, http.StatusBadGateway, "")},
		CrtSh{BaseURL: serve(t, http.StatusInternalServerError, "")},
	)

	if _, err := client.Discover(context.Background(), "paystack.com"); err == nil {
		t.Fatal("expected an error when every source failed")
	}
}
