import { ButtonLink } from "@/components/ui/Button";
import { RescanAllButton } from "@/components/RescanAllButton";
import { ApiNotice } from "@/components/ApiNotice";
import { COLUMNS, DomainRow } from "@/components/DomainRow";
import { StatTile } from "@/components/StatTile";
import { getReports } from "@/lib/data";
import { dashboardStats, relativeTime } from "@/lib/present";

const HEADINGS = ["DOMAIN", "CERTIFICATE", "REGISTRATION", "HEADERS", "LAST SCAN"];

/**
 * Never prerender this page.
 *
 * Without it, a build that runs before WATCHDOG_API_URL is set produces static
 * HTML from the sample data, and that HTML keeps being served even once the
 * API is live — a monitoring dashboard frozen at build time, showing figures
 * that look current and are not.
 */
export const dynamic = "force-dynamic";

export default async function DomainsPage() {
  const { reports, error } = await getReports();

  const lastScan = reports
    .map((r) => r.checked_at)
    .sort()
    .at(-1);

  return (
    <>
      <header className="flex items-center justify-between">
        <div className="flex flex-col gap-0.5">
          <h1 className="text-2xl font-semibold text-fg">Domains</h1>
          <p className="text-[13px] text-fg-muted">
            {reports.length} monitored
            {lastScan ? ` · last full scan ${relativeTime(lastScan)}` : null}
          </p>
        </div>
        <div className="flex gap-3">
          <RescanAllButton count={reports.length} />
          <ButtonLink href="/domains/new">Add domain</ButtonLink>
        </div>
      </header>

      <ApiNotice error={error} />

      {reports.length === 0 && !error ? (
        <section className="flex flex-col items-start gap-3 rounded-card border border-line bg-surface px-6 py-10">
          <h2 className="text-sm font-semibold text-fg">Nothing being watched yet</h2>
          <p className="max-w-[52ch] text-[13px] text-fg-muted">
            Add a domain and Watchdog will read its certificate, its
            registration and its response headers straight away. No agent, no
            API key, no permission needed from the site.
          </p>
          <ButtonLink href="/domains/new">Add your first domain</ButtonLink>
        </section>
      ) : null}

      {reports.length > 0 ? (
        <>
          <section className="grid grid-cols-2 gap-4 lg:grid-cols-4">
            {dashboardStats(reports).map((stat) => (
              <StatTile key={stat.label} {...stat} />
            ))}
          </section>

          <section className="overflow-hidden rounded-card border border-line bg-surface">
            <div className="overflow-x-auto">
              <div className="min-w-[760px]">
                <div
                  className={`${COLUMNS} border-b border-divider bg-inset py-2.5 text-[10px] font-medium tracking-widest text-fg-subtle`}
                >
                  {HEADINGS.map((h, i) => (
                    <span key={h} className={i === HEADINGS.length - 1 ? "text-right" : ""}>
                      {h}
                    </span>
                  ))}
                </div>
                {reports.map((report) => (
                  <DomainRow key={report.domain} report={report} />
                ))}
              </div>
            </div>
          </section>
        </>
      ) : null}
    </>
  );
}
