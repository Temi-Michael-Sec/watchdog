import Link from "next/link";
import { Tag } from "./ui/Tag";
import { certSummary, gradeScheme, registrationSummary, relativeTime } from "@/lib/present";
import type { Report } from "@/lib/types";

/**
 * Single source of truth for the table grid, shared by the header and every
 * row so the columns cannot drift apart.
 */
export const COLUMNS =
  "grid grid-cols-[minmax(0,1fr)_190px_190px_140px_110px] items-center gap-4 px-5";

export function DomainRow({ report }: { report: Report }) {
  const cert = certSummary(report.cert);
  const registration = registrationSummary(report.registration);

  return (
    <Link
      href={`/domains/${report.domain}`}
      className={`${COLUMNS} border-b border-divider py-3.5 transition last:border-b-0 hover:bg-canvas`}
    >
      <span className="truncate font-mono text-sm font-medium text-fg">
        {report.domain}
      </span>

      <span>
        <Tag scheme={cert.scheme}>{cert.label}</Tag>
      </span>

      <span className="font-mono text-[13px] text-fg-muted">
        {registration.label}
      </span>

      <span>
        <Tag scheme={gradeScheme(report.headers.grade)}>
          {report.headers.error
            ? "unreachable"
            : `${report.headers.grade} · ${report.headers.score}`}
        </Tag>
      </span>

      <span className="text-right text-[11px] text-fg-subtle">
        {relativeTime(report.checked_at)}
      </span>
    </Link>
  );
}
