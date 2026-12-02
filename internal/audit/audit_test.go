package audit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func neverResolves(context.Context, string) bool  { return false }
func alwaysResolves(context.Context, string) bool { return true }

func TestAnalyzeFindsOrphanedCertificates(t *testing.T) {
	zone := Zone{
		Name:   "example.com",
		DNSSEC: "active",
		Records: []Record{
			{Type: "A", Name: "example.com", Content: "1.2.3.4"},
			{Type: "A", Name: "www.example.com", Content: "1.2.3.4"},
		},
	}
	// CT knows about a name the zone does not describe.
	ctHosts := []string{"example.com", "www.example.com", "old-staging.example.com"}

	findings := Analyze(context.Background(), zone, ctHosts, alwaysResolves)

	var found *Finding
	for i := range findings {
		if strings.Contains(findings[i].Title, "no DNS record") {
			found = &findings[i]
		}
	}
	if found == nil {
		t.Fatalf("expected an orphaned-certificate finding, got %d findings", len(findings))
	}
	if len(found.Subjects) != 1 || found.Subjects[0] != "old-staging.example.com" {
		t.Errorf("subjects = %v, want just old-staging.example.com", found.Subjects)
	}
}

func TestAnalyzeFindsDanglingCNAMEs(t *testing.T) {
	zone := Zone{
		Name:   "example.com",
		DNSSEC: "active",
		Records: []Record{
			{Type: "CNAME", Name: "shop.example.com", Content: "shop.myservice.io"},
		},
	}

	findings := Analyze(context.Background(), zone, nil, neverResolves)

	if len(findings) == 0 || findings[0].Severity != "critical" {
		t.Fatalf("a dangling CNAME must be critical; got %+v", findings)
	}
	if !strings.Contains(findings[0].Subjects[0], "shop.myservice.io") {
		t.Errorf("subject = %v", findings[0].Subjects)
	}

	// The same record is unremarkable when the target resolves.
	if findings := Analyze(context.Background(), zone, nil, alwaysResolves); len(findings) != 0 {
		t.Errorf("a resolving CNAME should not be reported: %+v", findings)
	}
}

func TestAnalyzeFlagsInactiveDNSSEC(t *testing.T) {
	zone := Zone{Name: "example.com", DNSSEC: "disabled"}

	findings := Analyze(context.Background(), zone, nil, alwaysResolves)
	if len(findings) != 1 || findings[0].Severity != "info" {
		t.Fatalf("findings = %+v, want one info finding", findings)
	}
}

// Cloudflare reports failures inside a 200 as often as it does with a status
// code, so the envelope has to be checked rather than the status.
func TestCloudflareSurfacesEnvelopeErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":false,"errors":[{"message":"Invalid API Token"}],"result":null}`))
	}))
	defer server.Close()

	provider := &Cloudflare{Token: "bad", BaseURL: server.URL}
	_, err := provider.Zone(context.Background(), "example.com")
	if err == nil {
		t.Fatal("a 200 carrying success:false was treated as success")
	}
	if !strings.Contains(err.Error(), "Invalid API Token") {
		t.Errorf("error = %v, want it to carry Cloudflare's own message", err)
	}
}

func TestCloudflareReadsAZone(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/zones", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"result":[{"id":"z1","name":"example.com","status":"active"}]}`))
	})
	mux.HandleFunc("/zones/z1/dns_records", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"result":[{"type":"CNAME","name":"shop.example.com","content":"shop.myservice.io"}]}`))
	})
	mux.HandleFunc("/zones/z1/dnssec", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"result":{"status":"active"}}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	provider := &Cloudflare{Token: "good", BaseURL: server.URL}
	zone, err := provider.Zone(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("zone: %v", err)
	}
	if zone.ID != "z1" || zone.DNSSEC != "active" || len(zone.Records) != 1 {
		t.Errorf("zone = %+v", zone)
	}
}
