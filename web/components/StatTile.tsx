import type { Stat } from "@/lib/present";

export function StatTile({ label, value, caption }: Stat) {
  return (
    <div className="flex flex-1 flex-col gap-1.5 rounded-card border border-line bg-surface px-5 py-[18px]">
      <span className="text-[11px] font-medium tracking-wide text-fg-muted">
        {label}
      </span>
      <span className="text-3xl font-semibold text-fg">{value}</span>
      <span className="truncate text-[11px] text-fg-subtle">{caption}</span>
    </div>
  );
}
