"use client";

import { useState, useTransition } from "react";
import { publicScan } from "@/lib/actions";
import { Button } from "../ui/Button";
import { Tag } from "../ui/Tag";
import { HeaderCheckRow } from "../HeaderCheckRow";
import { MetricCard } from "../MetricCard";
import { certSummary, formatDate, gradeScheme, registrationSummary, severityScheme } from "@/lib/present";
import type { Report } from "@/lib/types";

const SEVERITY_LABEL: Record<string, string> = {
  ok: "Healthy",
  warning: "Expiring soon",
  critical: "Needs attention",
};

export function PublicScanForm({ initialHost = "" }: { initialHost?: string }) {
  const [host, setHost] = useState(initialHost);
  const [report, setReport] = useState<Report | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, startTransition] = useTransition();

  function run(event: React.FormEvent) {
    event.preventDefault();
    const target = host.trim();
    if (!target) return;

    setError(null);
    startTransition(async () => {
      const result = await publicScan(target);
      if (result.ok) {
        setReport(result.report);
      } else {
        setReport(null);
        setError(result.message);
      }
    });
  }

  return (
    <div className="flex flex-col gap-6">
      <form onSubmit={run} className="flex gap-3">
        <input
          value={host}
          onChange={(e) => setHost(e.target.value)}
          placeholder="gtbank.com"
          aria-label="Domain to scan"
          autoComplete="off"
          spellCheck={false}
          className="h-11 flex-1 rounded-control border border-line bg-surface px-4 text-sm text-fg outline-none placeholder:text-fg-subtle focus:border-brand"
        />
        <Button type="submit" size="large" disabled={pending || !host.trim()}>
          {pending ? "Scanning…" : "Scan"}
        </Button>
      </form>

      {error ? (
        <div
          role="alert"
          className="rounded-card border border-danger/30 bg-danger-tint px-5 py-3 text-[13px] text-danger"
        >
          {error}
        </div>
      ) : null}

      {report ? <Result report={report} /> : null}
    </div>
  );
}

function Result({ report }: { report: Report }) {
  const cert = certSummary(report.cert);
  const registration = registrationSummary(report.registration);

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center gap-3">
        <h2 className="font-mono text-xl font-medium text-fg">{report.domain}</h2>
        <Tag scheme={severityScheme[report.severity]}>
          {SEVERITY_LABEL[report.severity]}
        </Tag>
      </div>

      <div className="flex flex-col gap-4 sm:flex-row">
        <MetricCard
          label="TLS CERTIFICATE"
          value={cert.label}
          sub={
            report.cert.not_after
              ? `expires ${formatDate(report.cert.not_after)}`
              : "—"
          }
          meta={report.cert.issuer || report.cert.error || "—"}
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
            report.registration.registrar ||
            report.registration.error ||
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
      </div>

      <section className="rounded-card border border-line bg-surface p-[22px]">
        <div className="flex flex-col gap-1 pb-2">
          <h3 className="text-sm font-semibold text-fg">Header grade breakdown</h3>
          <p className="text-xs text-fg-muted">
            Weights sum to 100, so the score reads directly as a percentage.
            Rubric version {report.headers.rubric_version}.
          </p>
        </div>
        {report.headers.checks?.length ? (
          report.headers.checks.map((check) => (
            <HeaderCheckRow key={check.header} check={check} />
          ))
        ) : (
          <p className="py-3 text-[13px] text-fg-muted">
            Nothing to grade — the site did not respond over HTTPS.
          </p>
        )}
      </section>

      <p className="text-xs text-fg-subtle">
        Not stored. This result exists only in your browser — reload the page and
        it is gone.
      </p>
    </div>
  );
}
