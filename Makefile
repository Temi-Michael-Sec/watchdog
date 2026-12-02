# `./...` would descend into web/node_modules, which ships a stray Go file.
GO_PKGS := ./cmd/... ./internal/... ./spike/...

# Load .env when it exists, so `make serve` can talk to Neon instead of local
# Postgres. Anything already set in the shell wins over the file.
-include .env
export

# Fallback database for development and for the integration tests.
TEST_DB ?= postgres://$(USER)@localhost:5432/watchdog_dev?sslmode=disable

DB_URL := $(or $(DATABASE_URL),$(TEST_DB))

.PHONY: help cli db serve web dev test test-db vet fmt

help:
	@echo 'Watchdog — make targets'
	@echo
	@echo '  make cli DOMAINS="a.com b.com"  scan from the terminal, no database'
	@echo '  make db                         create the local watchdog_dev database'
	@echo '  make serve                      API on :8080  (uses DATABASE_URL, else local)'
	@echo '  make web                        dashboard on :3000'
	@echo '  make dev                        both at once'
	@echo
	@echo '  make test                       Go tests'
	@echo '  make test-db                    Go tests including the database ones'
	@echo '  make vet / make fmt             vet and format'
	@echo
	@echo "  database: $(DB_URL)"

# Scan straight from the terminal. Needs nothing but Go.
DOMAINS ?= google.com gtbank.com
cli:
	go run ./cmd/watchdog -v $(DOMAINS)

db:
	createdb watchdog_dev || true

serve:
	DATABASE_URL='$(DB_URL)' CRON_SECRET='$(or $(CRON_SECRET),dev-secret)' go run ./cmd/watchdogd

web:
	cd web && npm run dev

# Run the API and the dashboard together, against live data.
#
# `make dev` means "I want the whole stack", so it writes web/.env.local if it
# is missing. Running `npm run dev` alone still gets the bundled sample data —
# that split is deliberate, so neither entry point surprises you.
dev: web/.env.local
	$(MAKE) -j2 serve web

web/.env.local:
	cp web/.env.example web/.env.local
	@echo "wrote web/.env.local — dashboard will read live data from :8080"

test:
	go test $(GO_PKGS)

# Same suite with the database-backed tests switched on. They skip silently
# without TEST_DATABASE_URL, so `make test` stays runnable anywhere. -p 1
# because the store and api packages share (and truncate) the one database.
test-db:
	TEST_DATABASE_URL='$(TEST_DB)' go test -p 1 $(GO_PKGS)

vet:
	go vet $(GO_PKGS)

fmt:
	gofmt -l -w cmd internal spike
