# Design brief — public pages

A prompt for an AI design tool (v0, Figma Make, Lovable, Claude), plus the
reasoning behind the parts that are not negotiable.

The landing page and the public scan page are already built and running. Use
this to redesign them, to brief a designer, or to generate alternatives worth
comparing against what exists.

---

## The prompt

Copy everything between the rules.

---

Design two public pages for **Watchdog**, a monitoring tool for people who run
websites. Not a dashboard — these are the pages a stranger sees first.

**What the product does.** Three things expire on every website, on different
clocks, and they are almost never owned by the same person: the domain
registration (every 1–2 years), the TLS certificate (usually every 90 days), and
the security headers (which never expire but can be missing). Watchdog reads all
three for a list of domains, on one page, and warns before any of them lapses.

**Who it is for.** A solo developer or small agency running between three and
forty domains. Someone who has been burned once — a certificate lapsed on a
Saturday, checkout went down, and nobody noticed until a customer said so. They
are technical, busy, and sceptical of marketing.

**The core sentence.** Everyone knows certificates expire. They still get caught,
because the renewal notice goes to an inbox nobody reads and no single screen
shows every site at once.

### Page 1 — Landing

In this order:

1. **Hero.** Headline: *Three clocks run on every website.* Beneath it, two short
   paragraphs: the clocks belong to different people, and Watchdog is the one
   page that shows all of them. Two calls to action — "Scan a domain — no
   account" (primary) and "start watching your own" (secondary text link).
2. **What actually breaks.** A three-row table: the thing, what happens when it
   lapses, how often it renews. Domain / TLS certificate / Security headers.
   Concrete consequences, not adjectives: "The site disappears. Someone else can
   buy the name." — not "catastrophic downtime".
3. **What it checks.** Three cards — Certificate, Registration, Headers — each
   two or three sentences describing what is actually read.
4. **No agent, no API key, no permission needed.** Explain that every check is
   protocol-level and works identically against any host, so there is nothing to
   install on the thing being watched. Then, in the same section and the same
   size type, state the ceiling: it only sees what is publicly exposed, and
   cannot see internal certificates, mTLS, or anything behind a VPN.
5. **Closing call to action.** Repeat the public scan, with a note that nothing
   is stored.

### Page 2 — Public scan

A single input and a Scan button, above the fold, no account required.

Results show: the domain with a status tag; three metric cards (certificate days
remaining, registration days remaining, header grade out of 100); and a header
breakdown table listing every check with points earned out of points available
and a plain-language note for anything that lost points.

Below the tool, a permanent section titled **What this does, and what it does
not**, containing all five of these, unabbreviated:

- **Only public information.** One TLS handshake, one HTTP `HEAD` request, one
  public registry lookup — the same three things a browser does on an ordinary
  visit. Nothing is logged in to, nothing is guessed, no vulnerability is probed.
- **Nothing is stored.** The result exists in the visitor's browser and nowhere
  else. No record is kept of which domains were scanned, by whom, or when.
- **You may scan domains you do not own.** This is deliberate. Checking a vendor
  or a client before relying on them is a legitimate reason to look, and
  everything reported is already published to anyone who visits the site.
- **Scans are rate limited** per address. One scan is lighter than a single
  visitor, but an unlimited endpoint would be a way to point traffic at someone
  else's server.
- **Private addresses are refused.** Names resolving to loopback, private or
  link-local addresses are rejected at the socket, so the tool cannot be turned
  inward.

### Visual direction

- **Typography: monospaced throughout** — Geist Mono for headings, body,
  buttons, everything. Not a code-block accent; the whole interface. It suits an
  infrastructure tool and makes a domain name look identical wherever it appears.
- **Light, quiet, high contrast.** White surfaces on a light grey canvas, thin
  borders, generous space. No gradients, no glassmorphism, no dark "hacker"
  aesthetic, no neon.
- **Colour carries meaning and nothing else.** Green for healthy, amber for
  expiring, red for expired or broken, grey for genuinely unknown. Blue is for
  interactive elements only. A page with nothing wrong should be almost entirely
  black, white and grey.
- **Content width around 980px**, single column, comfortable line length.
- Built on Figma's **Simple Design System** tokens: `Background/Default/*`,
  `Text/Default/*`, `Border/Default/*`, `Background/{Positive,Warning,Danger}/*`,
  `Space/*`, `Radius/*`. Never a raw hex value.

### Tone

Precise, calm, specific. Short sentences. Concrete consequences over adjectives.
The reader is a peer, not a lead.

State the product's limits in the same voice and the same size as its strengths.
A tool that names its own boundary is more trustworthy than one that oversells,
and this audience will notice either way.

### Do not

- Do not invent testimonials, customer logos, user counts, or "trusted by"
  claims. There are no customers yet, and a fake one is the fastest way to lose
  this audience.
- Do not use fear. No countdown timers, no red alarm imagery, no "your site is
  at risk!". The facts are alarming enough stated plainly, and manufactured
  urgency in a security product reads as a tell.
- Do not imply the tool finds vulnerabilities, performs penetration testing, or
  sees anything private. It reads three public things.
- Do not hide the limits in a footer or an accordion. They are part of the pitch.
- Do not add a cookie banner for tracking that does not exist, and do not add
  the tracking.
- Do not gate the scan behind an email address.

---

## Why the constrained parts are constrained

**The "what this does not do" block is not legal boilerplate.** It is the
product's credibility. This is a dual-use tool: the same code that watches your
own certificates surveys somebody else's. Saying plainly what it reads, that it
stores nothing, and that it refuses to look inward is what separates a
monitoring tool from a scanner people are wary of. It belongs on the page, at
full size.

**"Nothing is stored" is an architectural commitment, not copy.** The public
scan endpoint writes no row. A log of which domains were scanned by which
visitor would be both a privacy liability and a competitive-intelligence file,
and the feature does not need one. If that ever changes, the sentence has to
change first.

**"You may scan domains you do not own" is stated rather than buried.** Earlier
research found that checking a vendor or a client is a real use case, and
everything reported is public. Being quiet about it would look like something to
hide. Being explicit sets the expectation that this is observation, not
intrusion.

**The rate limit is a safety control with a user-facing face.** The risk with a
public scanner was never that one scan is heavy — it is that an anonymous
visitor could queue thousands and aim them at a third party. Saying so, in the
visitor's terms, explains a restriction that would otherwise feel arbitrary.

**Refusing private addresses is enforced in code, at the socket.** Names that
resolve to loopback or link-local addresses — including the cloud metadata
endpoint that hands out credentials — are rejected by the dialer, which sees the
address the kernel is about to connect to. A pre-flight DNS lookup would not
catch a name that resolves differently the second time.

**No fear, on purpose.** The audience has been burned before and does not need
persuading that certificates expire. What they need is to believe the numbers.
Alarm imagery undermines that.
