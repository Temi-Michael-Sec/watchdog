import type { HeaderCheck } from "@/lib/types";

export function HeaderCheckRow({ check }: { check: HeaderCheck }) {
  const full = check.points === check.max_points;
  const none = check.points === 0;

  return (
    <div className="grid grid-cols-[300px_80px_minmax(0,1fr)] items-center gap-4 border-b border-divider py-3 last:border-b-0">
      <span className="font-mono text-[13px] font-medium text-fg">
        {check.header}
      </span>
      <span
        className={`font-mono text-[13px] ${
          full ? "text-positive" : none ? "text-danger" : "text-warning"
        }`}
      >
        {check.points}/{check.max_points}
      </span>
      <span className="text-xs text-fg-muted">{check.note || "—"}</span>
    </div>
  );
}
