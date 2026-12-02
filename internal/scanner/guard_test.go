package scanner

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func TestPubliclyRoutable(t *testing.T) {
	blocked := map[string]string{
		"127.0.0.1":   "loopback",
		"::1":         "loopback",
		"10.0.0.5":    "private",
		"192.168.1.1": "private",
		"172.16.0.1":  "private",
		"fd00::1":     "private",
		// The one that matters most: the cloud metadata endpoint, which hands
		// out credentials to anything that can reach it.
		"169.254.169.254": "link-local",
		"0.0.0.0":         "unspecified",
		"224.0.0.1":       "multicast",
		"100.64.0.1":      "carrier-grade NAT",
		"198.18.0.1":      "benchmarking range",
		"192.0.2.1":       "documentation range",
	}
	for address, why := range blocked {
		if err := PubliclyRoutable(net.ParseIP(address)); err == nil {
			t.Errorf("%s (%s) was allowed as a scan target", address, why)
		}
	}

	allowed := []string{"1.1.1.1", "8.8.8.8", "93.184.216.34", "2606:4700:4700::1111"}
	for _, address := range allowed {
		if err := PubliclyRoutable(net.ParseIP(address)); err != nil {
			t.Errorf("public address %s was refused: %v", address, err)
		}
	}

	if err := PubliclyRoutable(nil); err == nil {
		t.Error("a nil address was allowed")
	}
}

// The guard has to hold at the dialer, not just in a helper nobody calls.
func TestScannerRefusesLoopbackTargets(t *testing.T) {
	got := CheckCert(context.Background(), "localhost", time.Now())

	if got.Status != CertUnreachable {
		t.Fatalf("status = %s, want %s — localhost must not be scannable", got.Status, CertUnreachable)
	}
	if !strings.Contains(got.Error, "non-public") {
		t.Errorf("error = %q, want it to explain the address was refused", got.Error)
	}
}

func TestGuardedControlRejectsPrivateAddresses(t *testing.T) {
	if err := publicOnlyControl("tcp", "169.254.169.254:80", nil); err == nil {
		t.Error("the cloud metadata address was allowed through the dialer")
	}
	if err := publicOnlyControl("tcp", "1.1.1.1:443", nil); err != nil {
		t.Errorf("a public address was refused: %v", err)
	}
}
