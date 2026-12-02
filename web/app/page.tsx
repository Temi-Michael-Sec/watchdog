import Link from "next/link";
import { PublicChrome } from "@/components/public/PublicChrome";
import { ButtonLink } from "@/components/ui/Button";

export const metadata = {
  title: "Watchdog — certificate and domain monitoring",
  description:
    "Certificates, domain registration and security headers for every site you run, on one page. Alerts before anything breaks.",
};

const CLOCKS = [
  {
    thing: "Domain",
    what: "The name itself. Rented, yearly.",
    when: "every 1–2 years",
    fails: "The site disappears. Someone else can buy the name.",
  },
  {
    thing: "TLS certificate",
    what: "The padlock in the address bar.",
    when: "typically every 90 days",
    fails: "A full-page “Not Secure” warning. Visitors leave.",
  },
  {
    thing: "Security headers",
    what: "Settings that block whole classes of attack.",
    when: "never",
    fails: "Nothing visible — until it matters.",
  },
];

const CHECKS = [
  {
    title: "Certificate",
    body: "Expiry, issuer, negotiated TLS version, and whether the chain reaches a trusted root. Expired, untrusted and wrong-hostname are three different verdicts, because they are three different bugs with three different fixes.",
  },
  {
    title: "Registration",
    body: "Expiry and registrar via RDAP, resolved through the Public Suffix List so a name like example.com.ng is looked up correctly. When the registry has no answer it says “unknown” — never a guess.",
  },
  {
    title: "Headers",
    body: "An HTTP→HTTPS redirect probe plus six response headers, weighted to a score out of 100. The rubric is published and versioned, so a grade can be argued with.",
  },
];

export default function LandingPage() {
  return (
    <PublicChrome>
      <div className="flex flex-col gap-16">
        <section className="flex flex-col gap-5">
          <h1 className="max-w-[20ch] text-4xl leading-tight font-semibold text-fg">
            Three clocks run on every website.
          </h1>
          <p className="max-w-[62ch] text-sm text-fg-muted">
            They expire on different dates, and they are almost never owned by
            the same person. A certificate issued by a developer who left, on a
            domain registered to a founder&rsquo;s personal card, renewing
            through a cron job nobody has logged into for a year.
          </p>
          <p className="max-w-[62ch] text-sm text-fg-muted">
            Watchdog is the one page that shows all of them, for every site you
            run, and tells you before any of them breaks.
          </p>
          <div className="flex flex-wrap items-center gap-3 pt-1">
            <ButtonLink href="/scan">Scan a domain — no account</ButtonLink>
            <Link href="/signup" className="text-[13px] font-medium text-brand">
              Or start watching your own →
            </Link>
          </div>
        </section>

        <section className="flex flex-col gap-4">
          <h2 className="text-lg font-semibold text-fg">What actually breaks</h2>
          <div className="overflow-hidden rounded-card border border-line bg-surface">
            <div className="hidden gap-4 border-b border-divider bg-inset px-5 py-2.5 text-[10px] font-medium tracking-widest text-fg-subtle sm:grid sm:grid-cols-[180px_minmax(0,1fr)_170px]">
              <span>WHAT</span>
              <span>WHEN IT LAPSES</span>
              <span>RENEWS</span>
            </div>
            {CLOCKS.map((clock) => (
              <div
                key={clock.thing}
                className="flex flex-col gap-1.5 border-b border-divider px-5 py-4 last:border-b-0 sm:grid sm:grid-cols-[180px_minmax(0,1fr)_170px] sm:gap-4"
              >
                <span className="flex flex-col gap-0.5">
                  <span className="text-[13px] font-medium text-fg">
                    {clock.thing}
                  </span>
                  <span className="text-xs text-fg-subtle">{clock.what}</span>
                </span>
                <span className="text-[13px] text-fg-muted">{clock.fails}</span>
                <span className="font-mono text-xs text-fg-muted">
                  <span className="text-fg-subtle sm:hidden">renews </span>
                  {clock.when}
                </span>
              </div>
            ))}
          </div>
        </section>

        <section className="flex flex-col gap-4">
          <h2 className="text-lg font-semibold text-fg">What it checks</h2>
          <div className="flex flex-col gap-4 md:flex-row">
            {CHECKS.map((check) => (
              <div
                key={check.title}
                className="flex flex-1 flex-col gap-2 rounded-card border border-line bg-surface p-5"
              >
                <h3 className="text-[13px] font-medium text-fg">{check.title}</h3>
                <p className="text-xs text-fg-muted">{check.body}</p>
              </div>
            ))}
          </div>
        </section>

        <section className="flex flex-col gap-4">
          <h2 className="text-lg font-semibold text-fg">
            No agent. No API key. No permission needed.
          </h2>
          <p className="max-w-[62ch] text-sm text-fg-muted">
            Everything here is protocol-level and public. A TLS handshake and an
            HTTP request work the same against a Nigerian bank, a Shopify store
            and a Kubernetes ingress, so there is nothing to install and nothing
            to configure on the thing being watched. Time to first answer is one
            text field.
          </p>
          <p className="max-w-[62ch] text-sm text-fg-muted">
            The ceiling is the same fact stated the other way round: it only sees
            what is publicly exposed. Internal certificates, mTLS and anything
            behind a VPN are invisible to it, and it will say so rather than
            imply otherwise.
          </p>
        </section>

        <section className="flex flex-col items-start gap-3 rounded-panel border border-line bg-surface p-8">
          <h2 className="text-lg font-semibold text-fg">
            Try it on something you care about
          </h2>
          <p className="max-w-[58ch] text-[13px] text-fg-muted">
            No sign-up, nothing stored, and the result is the same one the
            dashboard would show you.
          </p>
          <ButtonLink href="/scan">Scan a domain</ButtonLink>
        </section>
      </div>
    </PublicChrome>
  );
}
