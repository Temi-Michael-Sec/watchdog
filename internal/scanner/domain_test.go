package scanner

import "testing"

func TestNormalizeDomain(t *testing.T) {
	valid := map[string]string{
		"example.com":                       "example.com",
		"  EXAMPLE.com  ":                   "example.com",
		"https://Shop.Example.com/cart?x=1": "shop.example.com",
		"http://example.com":                "example.com",
		"example.com:8443":                  "example.com",
		"example.com.":                      "example.com",
		"http://user:pass@example.com/":     "example.com",
		"sub.domain.example.co.uk":          "sub.domain.example.co.uk",
		"xn--80ak6aa92e.com":                "xn--80ak6aa92e.com",
	}
	for in, want := range valid {
		got, err := NormalizeDomain(in)
		if err != nil {
			t.Errorf("NormalizeDomain(%q) returned error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("NormalizeDomain(%q) = %q, want %q", in, got, want)
		}
	}

	invalid := []string{
		"",
		"   ",
		"localhost",
		"not a domain",
		"-bad.com",
		"bad-.com",
		"exam_ple.com",
		"example..com",
		// IP literals are not domains, in every form they arrive in.
		"8.8.8.8",
		"1.1.1.1",
		"93.184.216.34",
		"https://8.8.8.8/path",
		"8.8.8.8:443",
		"::1",
		"[2606:4700:4700::1111]",
		"[::1]:443",
		"2001:4860:4860::8888",
	}
	for _, in := range invalid {
		if got, err := NormalizeDomain(in); err == nil {
			t.Errorf("NormalizeDomain(%q) = %q, want an error", in, got)
		}
	}
}

func TestTLD(t *testing.T) {
	cases := map[string]string{
		"example.com":    "com",
		"a.b.example.ng": "ng",
		"example.co.uk":  "uk",
		"nodot":          "",
	}
	for in, want := range cases {
		if got := TLD(in); got != want {
			t.Errorf("TLD(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRegistrableDomain(t *testing.T) {
	registrable := map[string]string{
		"gtbank.com":         "gtbank.com",
		"expired.badssl.com": "badssl.com",
		"www.google.com":     "google.com",
		// "com.ng" is two labels of public suffix, so the registrable domain
		// is three labels long. Counting labels would get this wrong.
		"gtbank.com.ng":     "gtbank.com.ng",
		"www.gtbank.com.ng": "gtbank.com.ng",
		"bbc.co.uk":         "bbc.co.uk",
		"news.bbc.co.uk":    "bbc.co.uk",
		"shop.app.com":      "app.com",
		// A private suffix is itself a domain the provider registered.
		"vercel.app": "vercel.app",
	}
	for host, want := range registrable {
		got, err := RegistrableDomain(host)
		if err != nil {
			t.Errorf("RegistrableDomain(%q) returned error: %v", host, err)
			continue
		}
		if got.Delegated {
			t.Errorf("RegistrableDomain(%q) reported delegated, want registrable %q", host, want)
			continue
		}
		if got.Domain != want {
			t.Errorf("RegistrableDomain(%q).Domain = %q, want %q", host, got.Domain, want)
		}
	}

	// Hosts handed out under a provider's domain have nothing of their own to
	// renew, and must not inherit the provider's expiry date.
	delegated := map[string]string{
		"watchdog.vercel.app":  "vercel.app",
		"watchdog.netlify.app": "netlify.app",
		"temi.github.io":       "github.io",
	}
	for host, wantSuffix := range delegated {
		got, err := RegistrableDomain(host)
		if err != nil {
			t.Errorf("RegistrableDomain(%q) returned error: %v", host, err)
			continue
		}
		if !got.Delegated {
			t.Errorf("RegistrableDomain(%q) = %q, want delegated", host, got.Domain)
		}
		if got.Suffix != wantSuffix {
			t.Errorf("RegistrableDomain(%q).Suffix = %q, want %q", host, got.Suffix, wantSuffix)
		}
		if got.Domain != "" {
			t.Errorf("RegistrableDomain(%q).Domain = %q, want empty", host, got.Domain)
		}
	}

	// A bare public suffix is the shelf, not the product.
	for _, host := range []string{"com.ng", "co.uk", "com"} {
		if got, err := RegistrableDomain(host); err == nil {
			t.Errorf("RegistrableDomain(%q) = %+v, want an error", host, got)
		}
	}
}
