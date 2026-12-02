# Watchdog

Three clocks run on every website, and they are almost never owned by the same person:

| Clock | Renews | What a lapse looks like |
| --- | --- | --- |
| Domain registration | every 1–2 years | the site vanishes, and the name becomes available to anyone |
| TLS certificate | typically every 90 days | browsers show a full-page "Not Secure" interstitial |
| Security headers | never expire | nothing visible — until it matters |

Everybody knows certificates expire. They still get caught, because the renewal notice goes to an inbox nobody reads, the domain sits on a founder's personal card, and no single screen shows every site at once.

Watchdog is that screen.

## What it does

Point it at a list of domains. For each one it reports:

- **Certificate** — issuer, validity window, days remaining, negotiated TLS version, signature algorithm, whether the chain reaches a trusted root, and whether the certificate is actually valid *for that hostname*. Expired, untrusted and wrong-host are separate verdicts, because they are different bugs with different fixes.
- **Registration** — expiry date and registrar, via RDAP.
- **Headers** — a weighted A–F grade across HSTS, CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy and Permissions-Policy.

Nothing needs to be installed on the target. No API key, no agent, no IAM role, no cooperation from the site being checked — it is a TLS handshake and an HTTP request, so it works identically against a bank, a Shopify store and a Kubernetes ingress.

## Try it

```bash
go run ./cmd/watchdog google.com gtbank.com paystack.com
```

```
DOMAIN        CERTIFICATE                                       REGISTRATION                       HEADERS
google.com    66 days (WR2)                                     753 days (MarkMonitor Inc.)        F  15/100
gtbank.com    22 days (GlobalSign Atlas R46 DV TLS CA 2026 Q2)  1670 days (MarkMonitor Inc.)       A  90/100
paystack.com  42 days (WE1)                                     339 days (Amazon Registrar, Inc.)  A  90/100
```

The command exits non-zero when anything is critical, so it works as a cron or
CI check today.

### CLI reference

`watchdog help` prints this. Flags may appear before or after the domain.

| Command | Flags | Does |
| --- | --- | --- |
| `watchdog <domain>...` | `-v` full header breakdown · `-json` machine output · `-c N` concurrency | scan one or more domains |
| `watchdog ct <domain>` | `-json` · `-names` (one hostname per line, for piping) | list certificates from public CT logs |
| `watchdog audit <domain>` | `-provider cloudflare` · `-no-ct` skip the CT cross-reference | credentialed checks; reads `CLOUDFLARE_API_TOKEN` from the environment |

These are the command-line tool's flags and live here and in `watchdog help`.
They are not part of the hosted app — the landing page is the web product, which
has its own controls, so the CLI flags deliberately do not appear there.

That `F` for Google is correct, not a bug: its homepage sends `x-frame-options` and a *report-only* CSP, which enforces nothing.

What it does **not** yet check is written down honestly in
[docs/COVERAGE.md](docs/COVERAGE.md) — including the fact that nothing currently
tests whether `http://` redirects to `https://`.

## Running it

`make help` lists everything. There are three levels, and you only need the one
that matches what you want to see.

### 1. Just scan something — no database, no server

```bash
make cli DOMAINS="gtbank.com jumia.com.ng"
```

Needs Go and nothing else. This is the whole engine.

### 2. The whole thing

```bash
make db      # create watchdog_dev locally, once
make dev     # API on :8080, dashboard on :3000
```

`make dev` writes `web/.env.local` for you if it is missing.

There is no bundled sample data: every figure on every screen comes from a real
scan through the API. Start the dashboard without the API and it tells you so
rather than showing numbers that look current.

Add a domain and it is scanned immediately:

```bash
curl -X POST localhost:8080/api/domains -H 'content-type: application/json' -d '{"host":"gtbank.com"}'
```

To use Neon instead of local Postgres, put its pooled connection string in a
root `.env` as `DATABASE_URL`. The Makefile loads `.env` automatically and
`make serve` prefers it. The schema applies itself on boot.

If the dashboard is pointed at the API and cannot reach it, it says so and
renders nothing — it will not fall back to the sample figures.

## Public pages

`/` is the landing page and `/scan` is a public scan: paste a domain, get the
same three answers the dashboard gives, with no account.

`POST /api/scan` is unauthenticated by design — it is what makes the tool
findable. It stores nothing, is rate limited per address, and the scanner
refuses to dial loopback, private or link-local addresses at the socket, so it
cannot be used to reach inside the network it runs in. See
[docs/DESIGN-BRIEF.md](docs/DESIGN-BRIEF.md) for what those pages say and why.

## Free tier

There is one tier and it is free. The limits exist to bound the parts that cost
money or could be aimed at somebody else, not to sell anything.

| Limit | Value | What it means |
| --- | --- | --- |
| Domains watched | 10 | Each is three network requests a day, forever |
| On-demand rescans | 20/hour | Pressing Rescan contacts the site now. Scheduled daily scans are unlimited and do not count |
| Scan history | 30 days | Older scans are deleted. The newest scan per domain is **always** kept |
| Public scans | 5/minute per IP | The signed-out scan page. Nothing from it is stored at all |

`GET /api/limits` serves these along with current usage, so the dashboard can
never quote a number that differs from the one enforced. All four are
configurable by environment variable.

**Retention keeps the newest scan for each domain regardless of age.** That row
is the domain's current state; deleting it because nothing had scanned recently
would blank the dashboard for exactly the domains most likely to be broken.
Pruning runs with the daily cron, and there are tests for both halves of that
rule.

## The API

| Route | Does |
| --- | --- |
| `GET /api/health` | liveness |
| `GET /api/domains` | latest scan for each of your domains |
| `POST /api/domains` | add a domain **and scan it** before responding |
| `GET /api/domains/{host}` | latest scan for one domain |
| `DELETE /api/domains/{host}` | remove it and its history |
| `POST /api/domains/{host}/rescan` | scan now |
| `POST /api/cron/scan` | rescan everything past the staleness floor |
| `POST /api/scan` | **public**, unauthenticated, rate limited, stores nothing |
| `GET /api/limits` | the free tier limits plus your current usage |
| `GET /api/domains/{host}/certificates` | certificates seen in public CT logs |

`POST /api/domains` scans before it returns, so a domain always has at least one
scan. That keeps a "pending" state out of the API and out of the dashboard's
type definitions.

`POST /api/cron/scan` requires `Authorization: Bearer $CRON_SECRET` and refuses
every request while that variable is unset. An unguarded scan endpoint is
precisely the amplification vector this project should not ship.

It is `net/http` with no framework and no server of its own, so the same routes
serve `cmd/watchdogd` and a Vercel Go Function unchanged.

`make test-db` runs the database-backed tests. They skip silently without
`TEST_DATABASE_URL`, so `make test` stays runnable anywhere.

## What it deliberately does not do

It only sees what is publicly exposed. It cannot tell you anything about internal certificates, mTLS, or hosts behind a VPN.

RDAP coverage is uneven — several ccTLDs, `.ng` among them, have thin or absent RDAP service. When the registry has nothing to say, the expiry is recorded as `unknown` with the reason attached. It is never guessed. A wrong date on a monitoring dashboard is worse than a missing one, because somebody will trust it.

## Layout

```
cmd/watchdog/      CLI over the scanner
cmd/watchdogd/     HTTP server for local dev and self-hosting
internal/api/      routes, auth seam, cron endpoint
internal/store/    Postgres persistence + schema migration
web/               Next.js dashboard (App Router, Tailwind v4)
  app/               five screens: sign in, domains, add, detail, settings
  components/        UI primitives mirroring Figma's Simple Design System
design/            design tokens and the staged Figma build scripts
internal/scanner/  the three checks
  cert.go            TLS handshake, chain and hostname verification
  rdap.go            IANA bootstrap + registry lookup for domain expiry
  headers.go         the A–F rubric (pure; no network, no clock)
  scanner.go         runs all three concurrently, worst-of severity
  domain.go          turns pasted input into a bare hostname
spike/             throwaway proof that reading a certificate works
```

Still to come: Postgres storage, a daily scheduler with 30/14/7/1-day alert thresholds, email alerts, and the Next.js dashboard.

## Authentication

Sign-in is **Clerk** on the frontend; the Go API verifies Clerk's signed tokens
against its JWKS (`internal/auth`, provider-agnostic). With no keys set the app
runs in single-user development mode and says so; setting the keys turns on real
multi-tenant auth. Full setup and the fit between the two halves is in
[docs/AUTH.md](docs/AUTH.md).

## Open source

MIT licensed — see [LICENSE](LICENSE). Free to use, run, and build on.

- **Contributing and the review checklist:** [CONTRIBUTING.md](CONTRIBUTING.md)
- **Reporting a vulnerability:** [SECURITY.md](SECURITY.md) — privately, never a public issue
- **How changes are audited:** every push and pull request runs
  [CI](.github/workflows/ci.yml) — gofmt, `go vet`, the full test suite with a
  real Postgres, `govulncheck`, `gosec`, `golangci-lint`, the web Vitest suite, and the web build.
  Dependency updates arrive weekly via Dependabot. Security-critical files have
  named owners in [CODEOWNERS](.github/CODEOWNERS).

## Requirements

Go 1.26+. No external dependencies.
