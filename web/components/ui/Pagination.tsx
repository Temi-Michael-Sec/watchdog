"use client";

import { pageItems } from "@/lib/present";

/**
 * Numbered pagination: "Showing 11–20 of 56" with Prev, page numbers and Next.
 * Renders nothing when everything fits on one page.
 */
export function Pagination({
  page,
  pageSize,
  total,
  onPage,
  label,
}: {
  /** 1-based. */
  page: number;
  pageSize: number;
  total: number;
  onPage: (page: number) => void;
  /** What is being paged, for screen readers: "Certificates", "Hostnames". */
  label: string;
}) {
  const pageCount = Math.ceil(total / pageSize);
  if (pageCount <= 1) return null;

  const first = (page - 1) * pageSize + 1;
  const last = Math.min(page * pageSize, total);
  const button =
    "min-w-7 rounded-md px-2 py-1 text-xs font-medium transition-colors disabled:cursor-not-allowed disabled:opacity-40";

  return (
    <nav
      aria-label={`${label} pages`}
      className="flex flex-wrap items-center justify-between gap-3 pt-1"
    >
      <span className="text-[11px] text-fg-subtle">
        Showing {first}–{last} of {total}
      </span>
      <div className="flex items-center gap-1">
        <button
          type="button"
          className={`${button} text-fg-muted hover:bg-canvas hover:text-fg`}
          onClick={() => onPage(page - 1)}
          disabled={page === 1}
          aria-label="Previous page"
        >
          ‹ Prev
        </button>
        {pageItems(page, pageCount).map((item, i) =>
          item === "gap" ? (
            <span key={`gap-${i}`} className="px-1 text-xs text-fg-subtle" aria-hidden>
              …
            </span>
          ) : (
            <button
              key={item}
              type="button"
              className={`${button} ${
                item === page
                  ? "bg-fg text-surface"
                  : "text-fg-muted hover:bg-canvas hover:text-fg"
              }`}
              onClick={() => onPage(item)}
              aria-current={item === page ? "page" : undefined}
              aria-label={`Page ${item}`}
            >
              {item}
            </button>
          )
        )}
        <button
          type="button"
          className={`${button} text-fg-muted hover:bg-canvas hover:text-fg`}
          onClick={() => onPage(page + 1)}
          disabled={page === pageCount}
          aria-label="Next page"
        >
          Next ›
        </button>
      </div>
    </nav>
  );
}
