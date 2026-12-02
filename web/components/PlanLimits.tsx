import type { LimitsResponse } from "@/lib/types";

/**
 * Every limit, in the visitor's terms, with why it exists.
 *
 * A limit nobody can find is indistinguishable from a bug: the first time
 * somebody hits one, they should recognise it rather than discover it.
 */
export function PlanLimits({ data }: { data: LimitsResponse }) {
  const { limits, usage } = data;

  const rows = [
    {
      name: "Domains watched",
      value: `${usage.domains} of ${limits.max_domains}`,
      why: "Each domain is three network requests a day, every day. Remove one to add another.",
      near: usage.domains >= limits.max_domains,
    },
    {
      name: "On-demand rescans",
      value: `${limits.rescans_per_hour} per hour`,
      why: "Pressing Rescan contacts the site immediately. Scheduled daily scans are unlimited and do not count against this.",
    },
    {
      name: "Scan history kept",
      value: `${limits.retention_days} days`,
      why: "Older scans are deleted automatically. The most recent scan for each domain is always kept, however old it is, because that is the domain's current state.",
    },
    {
      name: "Public scans",
      value: `${limits.public_scans_per_window} per ${limits.public_scan_window}`,
      why: "Applies to the signed-out scan page, counted per IP address. Nothing from a public scan is stored at all.",
    },
  ];

  return (
    <section className="flex w-[720px] flex-col gap-5 rounded-card border border-line bg-surface p-[22px]">
      <div className="flex flex-col gap-1">
        <h2 className="text-sm font-semibold text-fg">Plan and limits</h2>
        <p className="text-xs text-fg-muted">
          Watchdog is free, and these are what keep it that way. Every number
          here is served by the API, so it is the same one actually enforced.
        </p>
      </div>

      <dl className="flex flex-col">
        {rows.map((row) => (
          <div
            key={row.name}
            className="flex flex-col gap-1 border-b border-divider py-3 last:border-b-0"
          >
            <div className="flex items-baseline justify-between gap-4">
              <dt className="text-[13px] font-medium text-fg">{row.name}</dt>
              <dd
                className={`font-mono text-[13px] ${row.near ? "text-warning" : "text-fg-muted"}`}
              >
                {row.value}
              </dd>
            </div>
            <p className="text-xs text-fg-subtle">{row.why}</p>
          </div>
        ))}
      </dl>

      <p className="text-xs text-fg-subtle">
        There is one tier and it is free. If a limit is in your way, say so —
        they are set where they are to keep costs predictable, not to sell you
        anything.
      </p>
    </section>
  );
}
