import { Tag } from "@/components/ui/Tag";
import { ApiNotice } from "@/components/ApiNotice";
import { getReports } from "@/lib/data";
import { formatDate } from "@/lib/present";
import type { Report } from "@/lib/types";

export const dynamic = "force-dynamic";

/** Mirrors the thresholds in the settings screen and the `alerts` table. */
const THRESHOLDS = [30, 14, 7, 1];

interface Upcoming {
  domain: string;
  kind: string;
  days: number;
  deadline: string;
  nextThreshold: number | null;
}

/**
 * Derived from the latest scan rather than from the alerts table.
 *
 * Nothing has been delivered yet — see docs/DECISIONS.md section 8 — so this
 * shows what *would* fire, computed from real expiry dates. It is a forecast,
 * and it says so, rather than presenting an empty table as though all is well.
 */
function upcoming(reports: Report[]): Upcoming[] {
  const rows: Upcoming[] = [];

  for (const report of reports) {
    const certDays = report.cert.days_remaining;
    if (report.cert.status === "expiring" || (certDays > 0 && certDays <= 30)) {
      rows.push({
        domain: report.domain,
        kind: "Certificate",
        days: certDays,
        deadline: report.cert.not_after,
        nextThreshold: THRESHOLDS.filter((t) => t <= certDays).at(0) ?? null,
      });
    }

    const regDays = report.registration.days_remaining;
    if (regDays !== undefined && regDays > 0 && regDays <= 30) {
      rows.push({
        domain: report.domain,
        kind: "Registration",
        days: regDays,
        deadline: report.registration.expires_at ?? "",
        nextThreshold: THRESHOLDS.filter((t) => t <= regDays).at(0) ?? null,
      });
    }
  }

  return rows.sort((a, b) => a.days - b.days);
}

export default async function AlertsPage() {
  const { reports, error } = await getReports();
  const rows = upcoming(reports);

  return (
    <>
      <header className="flex flex-col gap-0.5">
        <h1 className="text-2xl font-semibold text-fg">Alerts</h1>
        <p className="text-[13px] text-fg-muted">
          What is due to fire, and when.
        </p>
      </header>

      <ApiNotice error={error} />

      <div className="rounded-card border border-line bg-inset px-5 py-3">
        <p className="text-xs text-fg-muted">
          <span className="font-medium text-fg">Delivery is not wired up yet.</span>{" "}
          These are forecasts calculated from the latest scan, not a record of
          messages sent. Webhooks ship first because they need no sending
          domain; email follows.
        </p>
      </div>

      <section className="overflow-hidden rounded-card border border-line bg-surface">
        <div className="grid grid-cols-[minmax(0,1fr)_150px_140px_160px] items-center gap-4 border-b border-divider bg-inset px-5 py-2.5 text-[10px] font-medium tracking-widest text-fg-subtle">
          <span>DOMAIN</span>
          <span>WHAT EXPIRES</span>
          <span>REMAINING</span>
          <span>NEXT ALERT AT</span>
        </div>

        {rows.length === 0 ? (
          <p className="px-5 py-8 text-[13px] text-fg-muted">
            Nothing inside the {THRESHOLDS[0]}-day window. Everything being
            watched has more runway than that.
          </p>
        ) : (
          rows.map((row) => (
            <div
              key={`${row.domain}-${row.kind}`}
              className="grid grid-cols-[minmax(0,1fr)_150px_140px_160px] items-center gap-4 border-b border-divider px-5 py-3.5 last:border-b-0"
            >
              <span className="truncate font-mono text-sm font-medium text-fg">
                {row.domain}
              </span>
              <span className="text-[13px] text-fg-muted">{row.kind}</span>
              <span>
                <Tag scheme={row.days <= 7 ? "danger" : "warning"}>
                  {row.days} days
                </Tag>
              </span>
              <span className="text-[13px] text-fg-muted">
                {row.nextThreshold
                  ? `${row.nextThreshold} days out`
                  : row.deadline
                    ? formatDate(row.deadline)
                    : "—"}
              </span>
            </div>
          ))
        )}
      </section>
    </>
  );
}
