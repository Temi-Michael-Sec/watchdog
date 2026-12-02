// Package auth verifies bearer tokens against a provider's JWKS endpoint.
//
// Nothing here is specific to one identity provider. Clerk, Stack Auth and
// Auth0 all issue standard OIDC tokens signed with RSA and publish their public
// keys as a JWKS document, so switching provider is a change of two
// environment variables rather than a change of code.
package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Identity is what a verified token says about the caller.
type Identity struct {
	// Subject is the provider's own user id, stored as users.external_id.
	Subject string
	Email   string
}

type Config struct {
	// JWKSURL is where the provider publishes its signing keys.
	JWKSURL string
	// Issuer must match the token's `iss` claim exactly. This is what stops a
	// validly-signed token from somebody else's tenant being accepted.
	Issuer string
	// Audience is optional; when set, `aud` must contain it.
	Audience string
}

type Verifier struct {
	keys     *keySet
	issuer   string
	audience string
}

func NewVerifier(cfg Config) (*Verifier, error) {
	if cfg.JWKSURL == "" {
		return nil, fmt.Errorf("auth: JWKS URL is required")
	}
	if cfg.Issuer == "" {
		// Without a pinned issuer any provider's token would be accepted, so
		// this is a refusal rather than a default.
		return nil, fmt.Errorf("auth: issuer is required")
	}
	return &Verifier{
		keys:     newKeySet(cfg.JWKSURL),
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
	}, nil
}

// Identify pulls the bearer token off the request and verifies it.
func (v *Verifier) Identify(r *http.Request) (Identity, error) {
	raw, ok := bearerToken(r)
	if !ok {
		return Identity{}, fmt.Errorf("auth: no bearer token")
	}
	return v.Verify(r.Context(), raw)
}

func (v *Verifier) Verify(ctx context.Context, raw string) (Identity, error) {
	options := []jwt.ParserOption{
		// The allowlist is the important line. Without it a token could claim
		// alg=none, or alg=HS256 signed with the public key as the shared
		// secret — the classic JWT confusion attacks.
		jwt.WithValidMethods([]string{"RS256", "RS384", "RS512"}),
		jwt.WithIssuer(v.issuer),
		jwt.WithExpirationRequired(),
		// Tolerate a little clock drift between us and the provider.
		jwt.WithLeeway(30 * time.Second),
	}
	if v.audience != "" {
		options = append(options, jwt.WithAudience(v.audience))
	}

	claims := jwt.MapClaims{}
	_, err := jwt.NewParser(options...).ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		kid, _ := token.Header["kid"].(string)
		if kid == "" {
			return nil, fmt.Errorf("token has no kid header")
		}
		return v.keys.key(ctx, kid)
	})
	if err != nil {
		return Identity{}, fmt.Errorf("auth: %w", err)
	}

	subject, _ := claims["sub"].(string)
	if subject == "" {
		return Identity{}, fmt.Errorf("auth: token has no subject")
	}

	return Identity{Subject: subject, Email: emailFrom(claims)}, nil
}

// emailFrom copes with the small disagreements between providers about what
// the email claim is called.
func emailFrom(claims jwt.MapClaims) string {
	for _, name := range []string{"email", "email_address", "primary_email_address"} {
		if value, ok := claims[name].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	if len(header) < 7 || !strings.EqualFold(header[:7], "bearer ") {
		return "", false
	}
	token := strings.TrimSpace(header[7:])
	return token, token != ""
}

// --- JWKS ------------------------------------------------------------------

// refetchInterval bounds how often an unknown key id can trigger a fetch.
// Without it, a stream of bogus tokens becomes a stream of outbound requests
// to the provider.
const refetchInterval = time.Minute

const jwksTimeout = 10 * time.Second

type keySet struct {
	url    string
	client *http.Client

	mu        sync.RWMutex
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time
}

func newKeySet(url string) *keySet {
	return &keySet{
		url:    url,
		client: &http.Client{Timeout: jwksTimeout},
		keys:   map[string]*rsa.PublicKey{},
	}
}

func (k *keySet) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	k.mu.RLock()
	key, ok := k.keys[kid]
	stale := time.Since(k.fetchedAt) > refetchInterval
	k.mu.RUnlock()

	if ok {
		return key, nil
	}
	if !stale {
		// Providers rotate keys, so an unknown kid is worth one refetch — but
		// only after the cooldown.
		return nil, fmt.Errorf("unknown key id %q", kid)
	}

	if err := k.refresh(ctx); err != nil {
		return nil, err
	}

	k.mu.RLock()
	defer k.mu.RUnlock()
	if key, ok := k.keys[kid]; ok {
		return key, nil
	}
	return nil, fmt.Errorf("unknown key id %q", kid)
}

func (k *keySet) refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, jwksTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, k.url, nil)
	if err != nil {
		return err
	}
	resp, err := k.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch jwks: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch jwks: %s", resp.Status)
	}

	var doc struct {
		Keys []struct {
			Kid string `json:"kid"`
			Kty string `json:"kty"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return fmt.Errorf("decode jwks: %w", err)
	}

	keys := make(map[string]*rsa.PublicKey, len(doc.Keys))
	for _, entry := range doc.Keys {
		if entry.Kty != "RSA" || entry.Kid == "" {
			continue
		}
		modulus, err := base64.RawURLEncoding.DecodeString(entry.N)
		if err != nil {
			continue
		}
		exponent, err := base64.RawURLEncoding.DecodeString(entry.E)
		if err != nil {
			continue
		}
		keys[entry.Kid] = &rsa.PublicKey{
			N: new(big.Int).SetBytes(modulus),
			E: int(new(big.Int).SetBytes(exponent).Int64()),
		}
	}
	if len(keys) == 0 {
		return fmt.Errorf("jwks contained no usable RSA keys")
	}

	k.mu.Lock()
	k.keys = keys
	k.fetchedAt = time.Now()
	k.mu.Unlock()
	return nil
}
