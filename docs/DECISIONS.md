# Decisions

Answers to the open questions, with reasons. Where a choice is genuinely close,
the alternative is named rather than hidden.

---

## 1. Deployment shape

**Next.js on Vercel; the Go scanner runs as a Vercel Go Function triggered by a
Vercel Cron Job.**

The tempting alternative is to rewrite the scanner in TypeScript so everything
is one language. Reject that: the whole point of this project is that the Go
work and the Next.js work sit in one artifact. Deleting the Go is deleting the
reason the project exists.

The scanner suits a function better than it looks. One scan is a TLS handshake
plus two HTTP requests — a few seconds, bounded, no state between runs. The
default function timeout is 300s, and a batch of 50 domains at concurrency 8
finishes well inside that. Fluid Compute keeps instances warm between
invocations.

Where this stops working: when one cron pass can no longer finish inside the
timeout. The fix at that point is to shard by domain id across several cron
entries, not to move hosts. Move to a long-lived container only if you add
something genuinely continuous, such as per-minute uptime checks.

---

## 2. Database — **Neon Postgres**

From what the Marketplace actually offers today (`vercel integration discover
--category storage`): Neon, Supabase, Prisma Postgres, Amazon Aurora DSQL,
Aurora PostgreSQL, Nile.

Neon, because database branching maps onto Vercel preview deployments — every
PR gets its own copy of the data, which matters when the thing you are changing
is a scoring rubric and you want to see the effect on real rows. It also scales
to zero, and this app is idle 23 hours a day.

**Supabase is the real alternative**, and it wins if you want auth and Postgres
from one vendor (see §4). Choosing Neon means choosing two vendors and getting
a cleaner separation.

Provision with `vercel integration add neon`, then `vercel env pull`. Do not
hand-wire a connection string.

### Schema sketch

```sql
users (
  id            uuid primary key,
  email         citext not null unique,
  created_at    timestamptz not null default now()
);

domains (
  id                 uuid primary key,
  user_id            uuid not null references users(id) on delete cascade,
  host               text not null,           -- what we connect to
  registrable_domain text,                    -- what RDAP is asked about
  suffix             text,                    -- public suffix that terminated it
  delegated          boolean not null default false,
  verified_at        timestamptz,             -- see §6
  verification_token text,
  created_at         timestamptz not null default now(),
  unique (user_id, host)
);

scans (
  id           bigserial primary key,
  domain_id    uuid not null references domains(id) on delete cascade,
  checked_at   timestamptz not null,
  severity     text not null,
  cert         jsonb not null,
  registration jsonb not null,
  headers      jsonb not null
);
create index on scans (domain_id, checked_at desc);

alerts (
  id             bigserial primary key,
  domain_id      uuid not null references domains(id) on delete cascade,
  kind           text not null,        -- 'cert' | 'registration'
  threshold_days int  not null,        -- 30 | 14 | 7 | 1
  deadline       date not null,        -- the expiry this alert was about
  sent_at        timestamptz not null default now(),
  unique (domain_id, kind, threshold_days, deadline)
);
```

The `alerts` unique constraint is the part worth getting right. Without
`deadline` in the key you cannot tell "we already warned about this expiry"
from "this is a new expiry" — so either you email every single day from day 30
to day 1, or you go silent after a renewal resets the clock. Keying on the
expiry date makes the first alert per threshold fire exactly once, and makes a
renewal automatically arm the next cycle.

The three `jsonb` columns store the scanner's output verbatim. Go already
defines the shape and the UI already consumes it; adding a third hand-written
column mapping is work that buys nothing until you need to query across scans.

---

## 3. Rate limiting

Two different problems that share a name. Both need answering.

### Outbound — being a good citizen

You are making requests to machines that did not ask for them.

| Control | Value | Why |
| --- | --- | --- |
| Concurrent scans | 8 | already `scanner.DefaultConcurrency` |
| Per-registry RDAP | 1 request / 2s | registries 429 aggressively; already detected, needs backoff |
| Re-scan floor | 6 hours | a certificate cannot meaningfully change faster |
| Identify yourself | `User-Agent` with contact URL | already set in `rdap.go` |

The gap today is that a 429 is reported and then dropped. It should back off and
retry the next cycle. RDAP is the only endpoint here strict enough to care.

### Inbound — not becoming an amplifier

The real inbound risk is that on-demand rescan turns your app into a free,
anonymous way to make someone else's server receive traffic. Two layers:

- **Vercel WAF rate limiting** for crude per-IP protection at the edge. No code,
  runs before your function is invoked, so abuse costs nothing.
- **Upstash Redis** with a sliding window for per-account quotas — 10 on-demand
  scans per hour on unverified domains, 60 on verified ones. Available as
  `upstash/upstash-kv`.

Scheduled daily scans do not touch either budget. Only user-triggered work does.

Worth noting the mechanism you just experienced from the other side: Figma
capped this session at 20 MCP calls a month, and the cap did exactly its job —
it made a shared resource survive a heavy consumer. Yours should behave the
same way, and should say plainly what the limit is and when it resets, which is
the part Figma's error message did not do.

---

## 4. Auth — **Clerk**, with a caveat you should weigh

Clerk is the native Marketplace integration: `vercel integration add clerk`
provisions the keys, `clerkMiddleware()` protects routes, and `<SignIn />` is a
drop-in. Fastest path to a working, secure login.

**The caveat is §5.** If the repository is public, Clerk means anyone who clones
it needs a Clerk account before the app will start. For a portfolio project
that people are meant to read *and run*, that is real friction, and "I wired up
auth" is arguably a better signal than "I bought auth."

So:

- **Shipping a hosted demo quickly, repo public but not expected to be run** →
  Clerk.
- **Repo meant to be cloned and run by strangers** → Auth.js v5 with a Postgres
  adapter and email magic links through Resend. No extra vendor.
- **If you pick Supabase in §2** → use Supabase Auth and skip this decision.

**§8 changes the weighting here.** Magic-link auth is email, so Auth.js needs a
verified sending domain before anyone can log in at all. Clerk sends its
verification mail from Clerk's own infrastructure, so it works today with no
domain of yours. Until you own a domain, Clerk is not just the faster option —
it is the only one of the three that functions.

Either way, keep the session lookup behind one `lib/auth.ts` function so the
choice is reversible.

### What is built

The **verification half is done and tested** — `internal/auth`. It validates
RS256 tokens against a provider's JWKS document, pins the issuer, requires an
expiry, and allows a little clock skew. Tests cover both classic JWT forgeries:
`alg=none`, and `alg=HS256` signed with the RSA public key as the HMAC secret.
An unknown key id triggers at most one refetch per minute, so a stream of bogus
tokens cannot be turned into a stream of outbound requests.

None of it is Clerk-specific. Two environment variables switch provider:

```
AUTH_ISSUER=https://<subdomain>.clerk.accounts.dev
AUTH_JWKS_URL=https://<subdomain>.clerk.accounts.dev/.well-known/jwks.json
```

With them unset, `watchdogd` logs a warning and attributes every request to a
single development user. With `WATCHDOG_ENV=production` and no provider, it
refuses to start — an anonymous deployment should be impossible by accident,
not merely unlikely.

The **issuing half needs an account I cannot create.** Sign-in and sign-up
screens exist with real validation, error and loading states, and both say
plainly that no provider is configured rather than presenting a form that
cannot work. `web/lib/auth.ts` has one function where Clerk's `useSignIn` /
`useSignUp` calls go.

Remaining: create the Clerk application, set the two variables above plus
`NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`, and pass the session token through to the
API in `web/lib/data.ts`.

### Neon Auth — not yet

Neon Auth provisions authentication via **Stack Auth** and mirrors user
profiles into `neon_auth.users_sync`. It is not a Clerk integration; Clerk and
Neon are combined a different way, by having Clerk webhooks write into your own
users table.

Two reasons to leave it switched off for now:

**It bundles a provider decision.** Turning it on means choosing Stack Auth
over Clerk. That may be the right call, but it should be made deliberately in
this section, not as a checkbox during database creation.

**The problem it solves is already solved here.** Its pitch is that user rows
land in Postgres so foreign keys work. `store.EnsureUser` upserts on the first
authenticated request, keyed on `users.external_id`, which is deliberately
provider-agnostic — a Clerk id, a Stack Auth id and a `neon_auth.users_sync.id`
all fit the same column with no migration. Whatever we pick, the Go API has to
verify the provider's token against its JWKS itself, and that work is identical
either way.

Not verified: whether Neon Auth can be enabled after a project already exists.
Neon's docs site refused the connection twice while researching this, so that
detail comes from secondary sources — check the toggle in the Neon console
before relying on it.

---

## 5. Open source — **yes, MIT, public**

It is a portfolio piece. The code being readable is the entire point, and a
private repo with a screenshot proves nothing.

Three conditions:

1. **No bundled scan data at all.** The sample fixture has been removed; every
   figure comes from the API. That also removes the risk of a customer's domain
   list — competitive information — being committed by accident.
2. **A `SECURITY.md` that states intent.** This is a dual-use tool: the same
   code that watches your own certificates surveys someone else's. Say plainly
   that it performs read-only, unauthenticated checks against public endpoints,
   at a rate below a single visitor, and give an abuse contact.
3. **`README` keeps naming its limits.** It already says it cannot see internal
   certificates, mTLS, or anything behind a VPN. Keep that.

---

## 6. Domain ownership and abuse

Your instinct was right on one half and wrong on the other.

### "…and making them inaccessible — I feel this is not possible"

Correct, and worth stating in the README. One scan is one TLS handshake and one
HTTP `HEAD`, once a day. That is less traffic than a single person visiting the
site once. There is no volume, no retry storm, and nothing written. You cannot
take a site down with it, and you should not pretend the risk exists.

The risk that *does* exist is **amplification** — not that one scan is heavy,
but that an anonymous user could queue thousands. That is a rate-limiting
problem (§3), not a permissions problem, and it is solved before it reaches the
scanner.

### "…allow just scanning personal domains"

This one *is* possible, and it is standard: prove control of the domain.

- **DNS TXT** — `_watchdog-verify.example.com` contains a token you generated.
  Works even when nothing is served over HTTP.
- **HTTP well-known file** — `/.well-known/watchdog-verify.txt`. Easier for
  people on managed hosting who cannot edit DNS.

Same mechanism as Google Search Console. Neither is hard; the DNS one is a
single `net.LookupTXT`.

**But think before you require it.** The earlier research made the point that
working on domains you do *not* own is a feature: agencies check a client's
sites before onboarding, and teams check a vendor's posture before signing. All
of that is public information, obtained the same way a browser obtains it.
Requiring verification to look at all would remove a real use case.

The middle path, which is what I would build:

| | Unverified | Verified |
| --- | --- | --- |
| Daily scan | yes | yes |
| On-demand rescan | 10/hour | 60/hour |
| Email + webhook alerts | no | yes |
| Retained scan history | 7 days | full |

Verification gates the things that cost you money and imply a duty of care.
Looking stays open, because looking is what a browser does anyway.

---

## 7. Multi-layer suffixes — **done**

`.com.ng`, `.co.uk`, `.vercel.app`, `.github.io` cannot be handled by counting
labels. `internal/scanner/domain.go` now walks the Public Suffix List via
`golang.org/x/net/publicsuffix`, and the distinction that matters is ICANN
section versus private section:

| Host | Registrable domain | Behaviour |
| --- | --- | --- |
| `expired.badssl.com` | `badssl.com` | RDAP queried on the short name |
| `www.gtbank.com.ng` | `gtbank.com.ng` | `com.ng` is two labels of suffix |
| `news.bbc.co.uk` | `bbc.co.uk` | same |
| `swr.vercel.app` | — | delegated; nothing to renew |
| `temi.github.io` | — | delegated |
| `vercel.app` | `vercel.app` | the provider's own domain, genuinely registered |
| `com.ng` | — | error: a suffix, not a domain |

The private-section case is the subtle one. `swr.vercel.app` has no registration
of its own, and reporting Vercel's expiry date against it would be worse than
reporting nothing: a real date attached to the wrong name, which someone would
act on. It reports `n/a` and says why.

This fixed a live bug — `expired.badssl.com` previously showed "not found in
registry" because the full hostname was being sent to the registry. It now
correctly reports 227 days.

---

## 8. Email needs a domain — so webhooks ship first

Resend cannot send to arbitrary addresses until you verify a sending domain by
adding DNS records to it. Without one, you get test mode: mail from
`onboarding@resend.dev`, deliverable only to the address that owns the Resend
account.

This is not a Resend quirk and switching provider does not avoid it. Every
transactional sender requires domain verification, because that is what
separates them from spam. There is no provider that will send mail as you
without proof you are you.

Three ways forward, and they are not exclusive:

**Buy a domain.** Around $10 a year, and you need one for the deployed app
regardless — `watchdog.something` reads better than a `vercel.app` subdomain on
a portfolio. It also lets Watchdog monitor its own certificate, which is a
detail worth having in the README.

**Ship webhooks first, and treat email as a second transport.** A webhook is an
outbound HTTP POST. No DNS, no domain, no deliverability, no reputation. The
Settings screen already has "Webhook URL (optional)" — promote it to the
primary channel for v1 and email becomes v1.1.

**Use test mode to build the pipeline.** Sending to your own inbox is enough to
prove the whole path end to end: threshold crossed → dedupe key checked → alert
recorded → message sent.

### What this changes in the code

Alerting should not be "the thing that sends email". Split it:

1. **Deciding** — a threshold was crossed and this `(domain, kind, threshold,
   deadline)` has not fired. Pure logic over the `alerts` table, testable
   without a network.
2. **Delivering** — an `Alerter` interface with one method. `WebhookAlerter`
   ships now. `EmailAlerter` is added later without the decision logic changing
   at all.

That split is worth making anyway. Needing it this early is a convenience, not
a cost.

---

## Build order

1. Provision Neon, pull env vars.
2. Schema + migrations. `scans` write path first.
3. Go HTTP handler over the existing scanner, deployed as a Vercel Go Function.
4. Vercel Cron hitting it daily; `web/lib/data.ts` switches from fixture to fetch.
5. Auth (§4), then per-user domain lists.
6. Domain verification (§6) and inbound rate limits (§3).
7. Alert decision logic + `WebhookAlerter`, using the `alerts` dedupe key above.
8. **Once you own a domain:** verify it with Resend, add `EmailAlerter`.

Steps 1–4 turn the dashboard live. Everything after that is product, and none
of it is blocked on owning a domain except step 8.

---

## 9. Screens still missing

Nav is Domains / Alerts / Settings. `/alerts` used to 404 — it exists now and
forecasts what is due to fire from the latest scan, saying openly that nothing
is delivered yet.

Ranked by value:

| Screen | Why | Cost |
| --- | --- | --- |
| **Scan history per domain** | Every scan is already stored and only the newest is ever shown. "This graded A until 12 August" is the question a monitoring tool exists to answer, and the data is sitting in the table unused | one query, one view |
| **Account** | Sign out, change email, delete account. The sidebar shows a name today with nothing behind it | small, but blocked on auth |
| **Domain verification** | Section 6 gates alerts and higher rate limits on proving ownership. Needs the TXT record shown, a check button, and a verified badge | one DNS lookup plus a flow |
| **Forgot password** | An auth flow without it is not finished | provider-supplied |
| **Branded 404 / error** | `/alerts` showed the stock Next 404. A monitoring product should not look broken when a link is | ~20 lines |

Deliberately out of v1, matching the original scope: **team members** and
**billing**. Neither earns its place until somebody other than the author has
an account.

The first row is the one to build next. It needs no auth, no new provider and
no new table — only a query against scans that already exist.
