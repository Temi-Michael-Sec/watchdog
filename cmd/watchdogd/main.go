// Command watchdogd serves the Watchdog API.
//
// Deployment runs the same routes inside a Vercel Go Function; this binary is
// for local development and for anyone self-hosting.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"watchdog/internal/api"
	"watchdog/internal/auth"
	"watchdog/internal/store"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	if err := run(log); err != nil {
		log.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set (Neon connection string, or a local postgres URL)")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.Migrate(ctx); err != nil {
		return err
	}
	log.Info("schema applied")

	identify, err := identifier(log)
	if err != nil {
		return err
	}

	handler := api.New(api.Config{
		Store:    db,
		Identify: identify,
		// identifier returns nil only in non-production dev mode, where it has
		// already logged the warning; opt into the shared-user fallback here so
		// api.New does not fail closed.
		AllowAnonymous: identify == nil,
		CronSecret:     os.Getenv("CRON_SECRET"),
		RescanFloor:    durationEnv("RESCAN_FLOOR", 6*time.Hour),
		Logger:         log,

		Limits: api.Limits{
			MaxDomains:     intEnv("MAX_DOMAINS", 10),
			RescansPerHour: intEnv("RESCANS_PER_HOUR", 20),
			RetentionDays:  intEnv("RETENTION_DAYS", 30),
		},

		PublicScanLimit:  intEnv("PUBLIC_SCAN_LIMIT", 5),
		PublicScanWindow: durationEnv("PUBLIC_SCAN_WINDOW", time.Minute),
		// Only true behind a proxy that overwrites X-Forwarded-For. Anywhere
		// else it hands every caller an unlimited supply of identities.
		TrustProxyHeaders: os.Getenv("TRUST_PROXY_HEADERS") == "true",
	})

	srv := &http.Server{
		Addr:              ":" + port(),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		// Generous: one request may scan a domain, and a scan is three
		// network round trips to a machine we do not control.
		WriteTimeout: 2 * time.Minute,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// identifier wires token verification when an identity provider is
// configured, and otherwise attributes every request to a single development
// user.
//
// Running without a provider is a legitimate local convenience and an
// unacceptable production state, so it is allowed loudly and refused outright
// when WATCHDOG_ENV says production.
func identifier(log *slog.Logger) (func(*http.Request) (api.Identity, error), error) {
	jwksURL := os.Getenv("AUTH_JWKS_URL")
	issuer := os.Getenv("AUTH_ISSUER")

	if jwksURL == "" || issuer == "" {
		if os.Getenv("WATCHDOG_ENV") == "production" {
			return nil, errors.New(
				"AUTH_JWKS_URL and AUTH_ISSUER are required when WATCHDOG_ENV=production")
		}
		log.Warn("no identity provider configured — every request is attributed " +
			"to a single development user; set AUTH_JWKS_URL and AUTH_ISSUER to enable sign-in")
		return nil, nil // api.New falls back to its development identity
	}

	verifier, err := auth.NewVerifier(auth.Config{
		JWKSURL:  jwksURL,
		Issuer:   issuer,
		Audience: os.Getenv("AUTH_AUDIENCE"),
	})
	if err != nil {
		return nil, err
	}
	log.Info("identity provider configured", "issuer", issuer)

	return func(r *http.Request) (api.Identity, error) {
		identity, err := verifier.Identify(r)
		if err != nil {
			return api.Identity{}, err
		}
		return api.Identity{ExternalID: identity.Subject, Email: identity.Email}, nil
	}, nil
}

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

func intEnv(key string, fallback int) int {
	if raw := os.Getenv(key); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			return n
		}
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	if d, err := time.ParseDuration(raw); err == nil {
		return d
	}
	if mins, err := strconv.Atoi(raw); err == nil {
		return time.Duration(mins) * time.Minute
	}
	return fallback
}
