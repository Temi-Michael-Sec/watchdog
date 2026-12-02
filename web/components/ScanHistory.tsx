import { Tag } from "./ui/Tag";
import { certSummary, gradeScheme, relativeTime, severityScheme } from "@/lib/present";
import type { Report } from "@/lib/types";

const SEVERITY_LABEL: Record<string, string> = {
  ok: "Healthy",
  warning: "Expiring soon",
  critical: "Needs attention",
};

/**
 * What actually changed between one scan and the older one beneath it.
 *
 * A list of forty identical rows tells you nothing. The changes are the
 * content; everything else is just proof the check ran.
 */
function changesFrom(current: Report, previous: Report | undefined): string[] {
  if (!previous) return [];
  const changes: string[] = [];

  if (current.severity !== previous.severity) {
    changes.push(
      `${SEVERITY_LABEL[previous.severity]} → ${SEVERITY_LABEL[current.severity]}`,
    );
  }
  if (current.cert.status !== previous.cert.status) {
    changes.push(
      `certificate ${previous.cert.status} → ${current.cert.status}`,
    );
  }
  if (current.headers.grade !== previous.headers.grade) {
    changes.push(
      `headers ${previous.headers.grade} → ${current.headers.grade}`,
    );
  }
  if (current.cert.not_after !== previous.cert.not_after) {
    changes.push("certificate renewed");
  }
  return changes;
}

export function ScanHistory({ history }: { history: Report[] }) {
  if (history.length === 0) {
    return <p className="text-[13px] text-fg-muted">No scans recorded yet.</p>;
  }

  return (
    <div className="overflow-x-auto">
      <ol className="flex min-w-[560px] flex-col">
        {history.map((scan, i) => {
          const changes = changesFrom(scan, history[i + 1]);
          const cert = certSummary(scan.cert);

          return (
            <li
              key={scan.checked_at}
              className="grid grid-cols-[150px_150px_minmax(0,1fr)] items-start gap-4 border-b border-divider py-3 last:border-b-0"
            >
              <span className="text-xs text-fg-muted">
                {relativeTime(scan.checked_at)}
              </span>

              <span className="flex flex-wrap gap-1.5">
                <Tag scheme={severityScheme[scan.severity]}>
                  {SEVERITY_LABEL[scan.severity]}
                </Tag>
              </span>

              <span className="flex flex-col gap-1">
                <span className="font-mono text-xs text-fg-muted">
                  cert {cert.label} · headers{" "}
                  {scan.headers.error
                    ? "unreachable"
                    : `${scan.headers.grade}·${scan.headers.score}`}
                </span>
                {changes.length > 0 ? (
                  <span className="flex flex-wrap gap-1.5">
                    {changes.map((change) => (
                      <Tag
                        key={change}
                        scheme={gradeScheme(scan.headers.grade)}
                      >
                        {change}
                      </Tag>
                    ))}
                  </span>
                ) : i === history.length - 1 ? (
                  <span className="text-xs text-fg-subtle">first scan</span>
                ) : (
                  <span className="text-xs text-fg-subtle">no change</span>
                )}
              </span>
            </li>
          );
        })}
      </ol>
    </div>
  );
}
