# What the scan covers, and what it misses

Answering "is the header breakdown completely in the loop, and what should we
have that we don't?" honestly. Short version: the certificate side is now
solid, the header side is a defensible v1 with one real hole, and several
things we already collect were being thrown away.

---

## Covered today

**Certificate** — expiry, hostname match, **chain trust**, negotiated TLS
version, signature algorithm, chain length, SAN count.

**Registration** — expiry, registrar, registry status codes, registrable-domain
resolution through the Public Suffix List, and detection of provider-delegated
hosts.

**Headers** — an HTTP→HTTPS redirect probe plus six response headers,
weighted to 100 (rubric version 2).

## Fixed in this pass

**Chain trust was not validated.** `InsecureSkipVerify` is what lets us inspect
a broken certificate at all, but nothing was re-running the validation it turns
off. `self-signed.badssl.com` reported **"725 days"** — healthy, comfortable,
and completely wrong, because every browser refuses to load that page. There is
now a `untrusted` status, ranked critical, and `verifyChain` re-runs validation
against the system trust store. Verified against `self-signed.badssl.com` and
`untrusted-root.badssl.com`, with `gtbank.com` still clean.

**Three fields were collected and hidden.** `registration.statuses` in
particular: gtbank.com carries six registry locks, including
`client transfer prohibited`. A domain *without* that lock can be transferred
without a registrar hold — a genuine hijacking exposure, and we had the data
and showed nothing. Now on the detail screen, along with TLS version and
signature algorithm.

---

## The header rubric is not complete

It covers the six that matter most and it is a reasonable v1. Three gaps:

### 1. ~~We never test `http://`~~ — fixed

Done, and it is now the first row of every breakdown. A HEAD to `http://host`
with redirects deliberately *not* followed, worth 15 points:

| Response | Points |
| --- | --- |
| 301 or 308 to `https://` | 15 |
| 302 or 307 to `https://` | 10 — upgrades this visit, but tells browsers not to remember, and HSTS preload requires a permanent redirect |
| 200 — serves content over plain HTTP | 0 |
| Redirect that stays on `http://`, or a relative one | 0 |
| Connection refused | 15 — nothing is listening, so there is no downgrade path |
| Timeout or any other error | **not scored** |

That last row matters more than it looks. Treating every connection error as
"nothing on port 80" hands a perfect score to exactly the site the check exists
to catch — a slow or filtered host would look ideal. Only `ECONNREFUSED` is a
definite answer; anything else is unknown, so the check sets its maximum to zero
and drops out of both sides of the ratio. The percentage is computed against the
points actually available, so an unknown never reads as a failure.

Verified against `neverssl.com`, which exists to serve plain HTTP: 0/15,
"plain HTTP serves content instead of redirecting".

### 2. Nothing in the cross-origin isolation family

`Cross-Origin-Opener-Policy`, `Cross-Origin-Embedder-Policy` and
`Cross-Origin-Resource-Policy` are absent from the rubric. COOP in particular
is what isolates a browsing context against cross-window attacks.

### 3. The rubric can only reward, never penalise

Every check adds points for a header being present and correct. Nothing
subtracts for a header being present and *harmful*:

| Value | Why it should cost points |
| --- | --- |
| `X-XSS-Protection: 1; mode=block` | The legacy auditor it enables introduced its own vulnerabilities. `0` is the correct modern value. |
| `Access-Control-Allow-Origin: *` | Combined with credentials, a real misconfiguration. |
| `Server`, `X-Powered-By` | Version disclosure — free reconnaissance. |

A site can currently score A while advertising its exact nginx version.

### Rubric versions

| Check | v1 | v2 (current) |
| --- | --- | --- |
| HTTP → HTTPS redirect | — | **15** |
| Strict-Transport-Security | 25 | 22 |
| Content-Security-Policy | 25 | 22 |
| X-Frame-Options / frame-ancestors | 15 | 13 |
| X-Content-Type-Options | 15 | 13 |
| Referrer-Policy | 10 | 8 |
| Permissions-Policy | 10 | 7 |
| Cross-origin isolation (COOP + CORP) | — | still missing |
| Penalties for harmful values | — | still missing |

Re-weighting moved every grade, so each result now records `rubric_version`.
Without it a stored history silently mixes scores that were never comparable —
gtbank.com reads 90 under v1 and 91 under v2 having changed nothing.

Adding the cross-origin family and the penalties would be v3, and would move
every grade again.

---

## Not collected at all

Ordered by value for this product.

| Missing | Why it matters | Cost |
| --- | --- | --- |
| Registration created / last-changed dates | RDAP already returns these events; we parse only `expiration` | trivial |
| HSTS preload list membership | max-age alone does not protect the very first visit | static list, or an API |
| CAA records | controls which CAs may issue for the domain; absence means any CA can | one DNS lookup |
| Nameservers | delegation changes are an early indicator of a hijack | one DNS lookup |
| Public key size | RSA-1024 is weak; we report the signature algorithm but not key size | trivial, already parsed |
| DNSSEC | RDAP exposes `secureDNS` | trivial |
| Certificate revocation (OCSP / CRL) | a revoked certificate is still "valid" by dates | genuinely hard; browsers barely do it |
| Certificate Transparency / SCTs | detects certificates issued for your domain without your knowledge | needs a CT log API |
| Cipher suite | TLS 1.2 with a bad suite is still weak | available in `ConnectionState` |
| Apex vs `www` parity | one having a certificate and the other not is a common outage | doubles the scan |

The first six are cheap and would land in a day. Revocation and Certificate
Transparency are their own projects — and CT monitoring is arguably a stronger
product than expiry monitoring, so it deserves its own decision rather than
being smuggled in as a checkbox.

---

## What stays out, deliberately

Nothing here inspects anything non-public: no port scanning, no probing beyond
a single `HEAD`, no authenticated requests. The README's boundary statement
holds, and the checks above are all still things a browser does on an ordinary
visit.

---

## What needs more than a scan

Everything above is obtained without cooperation from the target. This is what
sits beyond that line, and what each thing costs to reach.

### Tier A — public, just not collected yet

No credentials, no permission, no relationship. These are as obtainable as
anything already implemented; they simply have not been built.

| Detail | Why it matters | Source |
| --- | --- | --- |
| ~~**Certificate Transparency logs**~~ **— built** | Two aggregators with fallback, fingerprinted so a source change does not re-report everything. `watchdog ct`, and refreshed with the daily scan | Public CT logs |
| **Dangling CNAME detection** | A subdomain pointing at a deprovisioned bucket or app can be claimed by someone else. Combined with CT discovery, this is subdomain-takeover monitoring | DNS + fingerprinting |
| **CAA records** | Controls which CAs may issue for the domain. Absent means any CA may | One DNS lookup |
| **DNSSEC status** | Whether responses are signed | RDAP `secureDNS` |
| **Nameserver changes** | A delegation change nobody made is an early hijack signal | One DNS lookup |
| **Registration created / changed dates** | RDAP already returns these events; only `expiration` is parsed | Already fetched |
| **HSTS preload membership** | `max-age` alone does not protect the first visit ever made | Static list |

**The first two are the interesting pair.** "What domains do we even have?" is the
question large organisations genuinely cannot answer — shadow IT, acquisitions,
a marketing campaign from 2021. CT logs answer it from public data, and the
answer immediately produces work: each discovered subdomain is another thing to
check, and some of them will point at infrastructure that no longer exists.

That is an enterprise-grade capability with no credential handling at all.

### Tier B — needs the organisation to connect an account

This is where the genuinely invisible data lives. All of it requires an API
token from a third party the customer already pays.

| Detail | Why it is invisible from outside | Source |
| --- | --- | --- |
| **Auto-renew on or off** | RDAP publishes the expiry *date*. It says nothing about *intent* | Registrar API |
| **Payment method health** | The actual root cause of most lapses is an expired card, not forgetfulness | Registrar API |
| **Registrant contact validity** | Whether renewal notices are going to an inbox anybody reads | Registrar API |
| **ACME / certbot renewal health** | Whether the last six renewal attempts silently failed | CA account or host |
| **Full DNS zone** | Complete record inventory, TTLs, records never referenced publicly | DNS provider API |
| **Cloud certificate inventory** | Certificates on load balancers with no public listener, or in an unused region | AWS ACM, GCP |

**Auto-renew is the single most valuable hidden field.** A domain 400 days from
expiry with auto-renew off and a dead card is more dangerous than one 20 days
out that renews itself — and an external scan ranks those two exactly backwards,
showing the first as healthy and the second as a warning. Nothing observable
from the public internet can correct that.

The same shape applies to certificates. A scan sees "expires in 20 days" and
cannot see "the renewal job has failed every night for a week". The date is the
symptom; the broken job is the fault.

**The cost of this tier is not engineering.** Accepting registrar and DNS tokens
turns the service into a credential store. That is a different security posture,
a different liability, and a different conversation about retention than storing
public scan results — which is all it holds today. It should be entered
deliberately, with scoped read-only tokens, encryption at rest, and a clear
answer to "what happens if this database leaks", not as a feature ticket.

### Tier C — needs an agent inside the network

Internal certificates, mTLS, service-mesh certificates, anything on a private
port. Reaching these requires software running inside the perimeter.

**This contradicts a stated promise.** "No agent to install" is currently on the
landing page, and it is a real reason the tool works against anything. Adding an
agent does not extend the product; it makes it a second product with different
adoption friction. Worth doing only as an explicit decision, never by drift.

### Status

**Tier A: Certificate Transparency is built.** The rest of that table is not.

**Tier B is built, in the CLI only** — `watchdog audit`, reading a provider
token from the environment. The hosted service has no code path that accepts a
credential, which keeps it out of the credential-store business entirely.

### Original recommendation

Build Tier A first, and specifically CT log monitoring. It serves the
organisational use case, needs no credentials, no trust relationship and no
change to the security posture, and it is the one feature that catches an attack
rather than an oversight.

Tier B is where a paid tier would eventually live, if there is ever one — the
data is genuinely valuable and genuinely unobtainable elsewhere. It should not
be started until there is a real answer for holding other people's tokens.
