import type { Scheme } from "@/lib/types";

/** Mirrors the SDS `Tag` component set, Variant=Secondary. */
const SCHEMES: Record<Scheme, string> = {
  positive: "bg-positive-tint text-positive",
  warning: "bg-warning-tint text-warning",
  danger: "bg-danger-tint text-danger",
  neutral: "bg-neutral-tint text-neutral",
  brand: "bg-brand/10 text-brand",
};

export function Tag({ scheme, children }: { scheme: Scheme; children: React.ReactNode }) {
  return (
    <span
      className={`inline-flex items-center rounded-control px-2 py-0.5 text-xs font-medium whitespace-nowrap ${SCHEMES[scheme]}`}
    >
      {children}
    </span>
  );
}
