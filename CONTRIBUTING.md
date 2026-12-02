# Contributing

## Before you write code

Open an issue for anything beyond a small fix. It is cheaper to agree on the
shape of a change in a paragraph than in a rejected pull request.

## The bar for a change

Watchdog aims to read like the code already there. Concretely:

- **A behaviour change comes with a test that fails without it.** The test
  suite is the specification; a change the tests do not notice is a change
  nobody can rely on.
- **Every value shown to a user is real.** No invented sample data, no guessed
  dates. When something is unknown, the code says "unknown" — that rule is the
  whole premise of the product (see the README).
- **Comments say why, not what.** The reader can see what the code does.

## Running the checks locally

CI runs exactly these, so run them before you push:

```bash
make fmt          # gofmt
make vet          # go vet
make test         # unit tests (no database needed)
make test-db      # includes the database-backed tests
cd web && npm run test    # Vitest: logic, data layer, auth fallback, components
cd web && npm run build   # typecheck + build the dashboard
```

`golangci-lint run` and `govulncheck ./...` also run in CI; install them if you
want to reproduce those locally.

## How a pull request is reviewed

Every PR is reviewed against this checklist before merge. CI enforces the
mechanical half; a human enforces the rest.

**Automated (CI must be green):**

- [ ] `gofmt`, `go vet`, `golangci-lint` clean
- [ ] `go test ./...` and the database suite pass
- [ ] `govulncheck` reports no known-vulnerable dependencies
- [ ] `gosec` raises nothing new
- [ ] the web app typechecks, its Vitest suite passes, and it builds

**Human review:**

- [ ] The change does what the PR says and no more; unrelated churn is split out.
- [ ] New behaviour has a test that fails without the change.
- [ ] No secret, token, or personal data is committed. No real email addresses
      in source — use a neutral placeholder or the session.
- [ ] Any new outbound request goes through the scanner's guarded dialer, or
      justifies why not. New input that becomes a network destination is treated
      as hostile.
- [ ] Anything touching a control named in `SECURITY.md` says so explicitly and
      explains why it is still safe.
- [ ] User-facing limits and copy match what the code actually enforces.

## Commits

Small, focused commits with a message that explains the reasoning. The history
is documentation.
