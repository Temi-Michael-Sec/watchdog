import type { Scheme } from "@/lib/types";

const VALUE_COLOR: Record<Scheme, string> = {
  positive: "text-positive",
  warning: "text-warning",
  danger: "text-danger",
  neutral: "text-fg",
  brand: "text-brand",
};

export function MetricCard({
  label,
  value,
  sub,
  meta,
  scheme = "neutral",
}: {
  label: string;
  value: string;
  sub: string;
  meta: string;
  scheme?: Scheme;
}) {
  return (
    <div className="flex flex-1 flex-col gap-1.5 rounded-card border border-line bg-surface px-[22px] py-5">
      <span className="text-[10px] font-medium tracking-widest text-fg-subtle">
        {label}
      </span>
      <span className={`text-3xl font-semibold ${VALUE_COLOR[scheme]}`}>{value}</span>
      <span className="font-mono text-xs text-fg-muted">{sub}</span>
      <span className="truncate text-[11px] text-fg-subtle">{meta}</span>
    </div>
  );
}
