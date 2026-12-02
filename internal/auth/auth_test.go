package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testIssuer = "https://example.clerk.accounts.dev"
	testKid    = "test-key-1"
)

type fixture struct {
	key      *rsa.PrivateKey
	verifier *Verifier
	requests *int
}

func newFixture(t *testing.T, audience string) fixture {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"keys":[{"kid":"` + testKid + `","kty":"RSA","alg":"RS256","use":"sig","n":"` +
			base64.RawURLEncoding.EncodeToString(key.N.Bytes()) + `","e":"` +
			base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()) + `"}]}`))
	}))
	t.Cleanup(server.Close)

	verifier, err := NewVerifier(Config{
		JWKSURL:  server.URL,
		Issuer:   testIssuer,
		Audience: audience,
	})
	if err != nil {
		t.Fatalf("new verifier: %v", err)
	}
	return fixture{key: key, verifier: verifier, requests: &requests}
}

func (f fixture) mint(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = testKid
	signed, err := token.SignedString(f.key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signed
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"iss":   testIssuer,
		"sub":   "user_2abc",
		"email": "you@example.com",
		"exp":   time.Now().Add(time.Hour).Unix(),
		"iat":   time.Now().Unix(),
	}
}

func TestVerifyAcceptsAValidToken(t *testing.T) {
	f := newFixture(t, "")

	identity, err := f.verifier.Verify(context.Background(), f.mint(t, validClaims()))
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if identity.Subject != "user_2abc" {
		t.Errorf("subject = %q, want %q", identity.Subject, "user_2abc")
	}
	if identity.Email != "you@example.com" {
		t.Errorf("email = %q, want %q", identity.Email, "you@example.com")
	}
}

// The two classic JWT forgeries. Both are stopped by the algorithm allowlist
// before the key is ever looked up, which is why that line exists.
func TestVerifyRejectsAlgorithmConfusion(t *testing.T) {
	f := newFixture(t, "")

	t.Run("alg=none", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodNone, validClaims())
		token.Header["kid"] = testKid
		raw, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		if _, err := f.verifier.Verify(context.Background(), raw); err == nil {
			t.Fatal("an unsigned token was accepted")
		}
	})

	t.Run("HS256 signed with the public key", func(t *testing.T) {
		// The attack: treat the RSA public key — which is published — as an
		// HMAC shared secret.
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims())
		token.Header["kid"] = testKid
		raw, err := token.SignedString(f.key.N.Bytes())
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		if _, err := f.verifier.Verify(context.Background(), raw); err == nil {
			t.Fatal("an HMAC-forged token was accepted")
		}
	})
}

func TestVerifyRejectsBadClaims(t *testing.T) {
	f := newFixture(t, "")

	cases := map[string]func(jwt.MapClaims){
		"expired":       func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Hour).Unix() },
		"wrong issuer":  func(c jwt.MapClaims) { c["iss"] = "https://attacker.example" },
		"no expiry":     func(c jwt.MapClaims) { delete(c, "exp") },
		"empty subject": func(c jwt.MapClaims) { c["sub"] = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			claims := validClaims()
			mutate(claims)
			if _, err := f.verifier.Verify(context.Background(), f.mint(t, claims)); err == nil {
				t.Fatalf("%s was accepted", name)
			}
		})
	}
}

func TestVerifyChecksAudienceWhenConfigured(t *testing.T) {
	f := newFixture(t, "watchdog")

	claims := validClaims()
	claims["aud"] = "some-other-app"
	if _, err := f.verifier.Verify(context.Background(), f.mint(t, claims)); err == nil {
		t.Fatal("a token for a different audience was accepted")
	}

	claims["aud"] = "watchdog"
	if _, err := f.verifier.Verify(context.Background(), f.mint(t, claims)); err != nil {
		t.Fatalf("correct audience rejected: %v", err)
	}
}

// An unknown key id must not let a caller drive unlimited outbound requests to
// the identity provider.
func TestUnknownKeyIsRateLimited(t *testing.T) {
	f := newFixture(t, "")

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, validClaims())
	token.Header["kid"] = "not-a-real-key"
	raw, err := token.SignedString(f.key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	for range 5 {
		if _, err := f.verifier.Verify(context.Background(), raw); err == nil {
			t.Fatal("a token with an unknown key id was accepted")
		}
	}
	if *f.requests > 1 {
		t.Errorf("JWKS fetched %d times for repeated unknown key ids, want at most 1", *f.requests)
	}
}

func TestIdentifyRequiresBearerHeader(t *testing.T) {
	f := newFixture(t, "")

	for _, header := range []string{"", "Basic abc", "Bearer", "Bearer   "} {
		req := httptest.NewRequest(http.MethodGet, "/api/domains", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		if _, err := f.verifier.Identify(req); err == nil {
			t.Errorf("Authorization %q was accepted", header)
		}
	}
}

func TestNewVerifierRequiresIssuer(t *testing.T) {
	if _, err := NewVerifier(Config{JWKSURL: "https://example.test/jwks"}); err == nil {
		t.Fatal("a verifier without a pinned issuer was created")
	}
}
