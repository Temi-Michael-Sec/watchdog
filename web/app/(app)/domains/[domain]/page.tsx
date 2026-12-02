import Link from "next/link";
import { notFound } from "next/navigation";
import { DomainActions } from "@/components/DomainActions";
import { Tag } from "@/components/ui/Tag";
import { HeaderCheckRow } from "@/components/HeaderCheckRow";
import { CertificateLog } from "@/components/CertificateLog";
import { ScanHistory } from "@/components/ScanHistory";
import { MetricCard } from "@/components/MetricCard";
import { getCertificates, getHistory, getReport } from "@/lib/data";
import { certSummary, formatDate, gradeScheme, registrationSummary, relativeTime, severityScheme } from "@/lib/present";

function Fact({ term, value }: { term: string; value: string }) {
  return (
    <div className="flex justify-between gap-4">
      <dt className="text-fg-muted">{term}</dt>
      <dd className="truncate text-fg">{value}</dd>
    </div>
  );
}

const SEVERITY_LABEL = {
  ok: "Healthy",
  warning: "Expiring soon",
  critical: "Needs attention",
};

export default async function DomainDetailPage({
  params,
}: PageProps<"/domains/[domain]">) {
  const { domain } = await params;
  const host = decodeURIComponent(domain);
  const [{ report, error }, { history }, { log }] = await Promise.all([
    getReport(host),
    getHistory(host),
    getCertificates(host),
  ]);

  // A backend that is down is a different situation from a domain that is not
  // being watched, and must not be reported as a 404.
  if (error) {
    return (
      <div className="rounded-card border border-danger/30 bg-danger-tint px-5 py-4">
        <p className="text-[13px] font-medium text-danger">
          Could not reach the scanner API
        </p>
        <p className="mt-1 font-mono text-xs text-danger/80">{error}</p>
      </div>
    );
  }
  if (!report) notFound();

  const cert = certSummary(report.cert);
  const registration = registrationSummary(report.registration);
  const problem = report.cert.error || report.headers.error;

  return (
    <>
      <Link href="/domains" className="text-[11px] text-fg-subtle hover:text-fg-muted">
        Domains › {report.domain}
      </Link>

      <header className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <h1 className="font-mono text-2xl font-medium text-fg">{report.domain}</h1>
          <Tag scheme={severityScheme[report.severity]}>
            {SEVERITY_LABEL[report.severity]}
          </Tag>
        </div>
        <DomainActions host={report.domain} />
      </header>

      {problem ? (
        <div className="rounded-card border border-danger/30 bg-danger-tint px-5 py-4">
          <p className="text-[13px] font-medium text-danger">
            {report.cert.status === "mismatch"
              ? "The certificate is valid, but not for this hostname."
              : "This domain could not be scanned cleanly."}
          </p>
          <p className="mt-1 font-mono text-xs break-all text-danger/80">{problem}</p>
        </div>
      ) : null}

      <section className="flex gap-4">
        <MetricCard
          label="TLS CERTIFICATE"
          value={cert.label}
          sub={`expires ${formatDate(report.cert.not_after)}`}
          meta={report.cert.issuer || "—"}
          scheme={cert.scheme}
        />
        <MetricCard
          label="DOMAIN REGISTRATION"
          value={registration.label}
          sub={
            report.registration.expires_at
              ? `expires ${formatDate(report.registration.expires_at)}`
              : report.registration.source === "delegated"
                ? "nothing to renew"
                : "no registry answer"
          }
          meta={
            report.registration.registrar
              ? `${report.registration.registrar} · ${report.registration.registered_domain}`
              : report.registration.error ||
                `source: ${report.registration.source}`
          }
          scheme={registration.scheme}
        />
        <MetricCard
          label="SECURITY HEADERS"
          value={
            report.headers.error
              ? "—"
              : `${report.headers.grade} · ${report.headers.score}`
          }
          sub={
            report.headers.error
              ? "site unreachable over HTTPS"
              : `${report.headers.score} of 100 points`
          }
          meta={report.headers.final_url || "—"}
          scheme={
            report.headers.error ? "danger" : gradeScheme(report.headers.grade)
          }
        />
      </section>

      <section className="flex flex-col gap-3 rounded-card border border-line bg-surface p-[22px]">
        <h2 className="text-sm font-semibold text-fg">Connection</h2>
        <dl className="grid grid-cols-2 gap-x-8 gap-y-2 text-xs">
          <Fact term="Presented for" value={report.cert.subject || "—"} />
          <Fact term="Chain length" value={`${report.cert.chain_length} certificates`} />
          <Fact term="Valid from" value={formatDate(report.cert.not_before)} />
          <Fact
            term="Covers"
            value={`${report.cert.dns_names?.length ?? 0} hostnames`}
          />
          <Fact term="TLS version" value={report.cert.tls_version || "—"} />
          <Fact
            term="Signature"
            value={report.cert.signature_algorithm || "—"}
          />
          {report.registration.registered_domain ? (
            <Fact
              term="Registered name"
              value={report.registration.registered_domain}
            />
          ) : null}
          {report.registration.suffix ? (
            <Fact term="Public suffix" value={report.registration.suffix} />
          ) : null}
        </dl>

        {report.registration.statuses?.length ? (
          <div className="flex flex-col gap-1.5 border-t border-divider pt-3">
            <span className="text-xs text-fg-muted">
              Registry status
              {report.registration.statuses.some((s) =>
                s.toLowerCase().includes("transfer prohibited")
              )
                ? " — transfer lock is on"
                : " — no transfer lock, this domain can be moved without a registrar hold"}
            </span>
            <div className="flex flex-wrap gap-1.5">
              {report.registration.statuses.map((status) => (
                <Tag
                  key={status}
                  scheme={
                    status.toLowerCase().includes("prohibited")
                      ? "positive"
                      : "neutral"
                  }
                >
                  {status}
                </Tag>
              ))}
            </div>
          </div>
        ) : null}
      </section>

      <section className="rounded-card border border-line bg-surface p-[22px]">
        <div className="flex flex-col gap-1 pb-3">
          <h2 className="text-sm font-semibold text-fg">Header grade breakdown</h2>
          <p className="text-xs text-fg-muted">
            Weights sum to 100, so the score reads directly as a percentage.
          </p>
        </div>

        {report.headers.checks?.length ? (
          report.headers.checks.map((check) => (
            <HeaderCheckRow key={check.header} check={check} />
          ))
        ) : (
          <p className="py-3 text-[13px] text-fg-muted">
            No headers to grade — the site did not respond over HTTPS.
          </p>
        )}
      </section>

      {log ? (
        <section className="rounded-card border border-line bg-surface p-[22px]">
          <div className="flex flex-col gap-1 pb-3">
            <h2 className="text-sm font-semibold text-fg">
              Certificate transparency
            </h2>
            <p className="text-xs text-fg-muted">
              Every certificate a public CA issues is published to append-only
              logs. This is what those logs say about {report.domain}.
            </p>
          </div>
          <CertificateLog log={log} watched={report.domain} />
        </section>
      ) : null}

      <section className="rounded-card border border-line bg-surface p-[22px]">
        <div className="flex flex-col gap-1 pb-2">
          <h2 className="text-sm font-semibold text-fg">Scan history</h2>
          <p className="text-xs text-fg-muted">
            {history.length === 1
              ? "One scan so far. Press Rescan to start building a record."
              : `The last ${history.length} scans, newest first.`}
          </p>
        </div>
        <ScanHistory history={history} />
      </section>
    </>
  );
}
