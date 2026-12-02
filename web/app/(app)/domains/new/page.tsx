import { AddDomainForm } from "@/components/AddDomainForm";

const CHECKS = [
  [
    "Certificate",
    "Expiry, issuer, and whether the certificate is actually valid for this hostname. Those last two are different failures with different fixes.",
  ],
  [
    "Registration",
    "Expiry and registrar via RDAP. Shown as “unknown” when the registry has no answer — never guessed.",
  ],
  [
    "Headers",
    "HSTS, CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy and Permissions-Policy, weighted to a score out of 100.",
  ],
];

export default function AddDomainPage() {
  return (
    <>
      <header className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold text-fg">Add domain</h1>
        <p className="text-[13px] text-fg-muted">
          No agent to install and no API key. Watchdog only reads what the domain
          already tells the public internet.
        </p>
      </header>

      <div className="flex items-start gap-6">
        <AddDomainForm />

        <aside className="flex w-[380px] flex-col gap-[18px] rounded-card border border-line bg-surface p-6">
          <h2 className="text-sm font-semibold text-fg">What gets checked</h2>
          {CHECKS.map(([title, body]) => (
            <div key={title} className="flex flex-col gap-1">
              <span className="text-xs font-medium text-fg">{title}</span>
              <span className="text-xs text-fg-muted">{body}</span>
            </div>
          ))}
        </aside>
      </div>
    </>
  );
}
