# Security policy

Watchdog is a security tool, so it holds itself to the standard it measures.

## Reporting a vulnerability

**Do not open a public issue for a security bug.** A public report is a
disclosure before there is a fix, which is the opposite of what it should be.

Report privately through GitHub's ["Report a vulnerability"][advisories] button
(Security → Advisories), or email the maintainer listed on the repository. A
report gets an acknowledgement within a few days and a fix or a plan before any
public mention.

[advisories]: https://docs.github.com/en/code-security/security-advisories

## What is in scope

- **Server-side request forgery.** The scanner connects to hostnames a stranger
  supplies. If any input reaches a loopback, private, link-local or
  cloud-metadata address, that is a vulnerability. The guard is
  `internal/scanner/guard.go`; it enforces at the dialer's `Control` hook so a
  name that resolves public then private (DNS rebinding) is still caught.
- **Amplification.** The public scan endpoint contacts arbitrary hosts. Any way
  to make it hit a third party harder than the documented rate and concurrency
  limits allow is in scope.
- **Cross-tenant access.** Every stored query is scoped by user. A path to read
  or change another account's domains is in scope.
- **Credential exposure.** The `audit` CLI reads a provider token from the
  environment and must never transmit or log it.

## What is not

- Findings *about a scanned site* — a weak grade, an expired certificate. Those
  are the product working. Report them to the site's owner, not here.
- Denial of service that requires more resources than the target has.
- Anything against a host you are not authorised to test.

## Design decisions that are security controls

These are deliberate; changing them is a security change, and a PR that does so
must say so:

- The public scan endpoint **stores nothing** — no record of who scanned what.
- The API **fails closed**: `api.New` refuses to build a handler with no
  identity provider unless `AllowAnonymous` is set explicitly.
- The hosted service **never accepts a provider credential**. Credentialed
  checks live only in the CLI, so there is no token store to breach.

## Dependency posture

Reviewed 2026-10-10 (Go 1.26.9, Next.js 16.4.0):

- **Go:** `govulncheck` reports zero reachable vulnerabilities. The toolchain is
  pinned in `go.mod` (`toolchain go1.26.9`) and CI builds against it, so a stdlib
  CVE cannot regress silently. `gosec` is clean; the one `InsecureSkipVerify`
  (`internal/scanner/cert.go`) is intentional — the scanner inspects broken
  certificates and re-verifies the chain in `verifyChain` — and carries a
  documented `#nosec G402`.
- **Web:** no `critical` advisories. The remaining `high` advisories are the
  `eslint-config-next → fast-glob → micromatch → braces` chain, which is
  **dev-only linter tooling, never shipped to the runtime**; its only forced fix
  is a breaking downgrade that reintroduces a Next.js version mismatch, so it is
  left for Dependabot to resolve upstream. `sharp`'s image CVEs are unreachable
  because the app uses no `next/image` optimization.

Dependabot (`.github/dependabot.yml`) keeps all three ecosystems current weekly.
