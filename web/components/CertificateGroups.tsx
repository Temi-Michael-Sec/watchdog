"use client";

import { useState, type ReactNode } from "react";
import { formatDate, relativeTime, type CertificateGroup } from "@/lib/present";
import type { CtIssuance } from "@/lib/types";
import { Pagination } from "./ui/Pagination";

const COLUMNS = "grid grid-cols-[110px_150px_minmax(0,1fr)_110px] items-start gap-4";

/** Names shown in a row before the rest fold behind "+N more". */
const NAMES_SHOWN = 3;

/**
 * The certificate table, one row per distinct set of names, a page at a time.
 * Interactive only where it has to be: paging, and expanding a group's earlier
 * certificates or a certificate's full name list.
 */
export function CertificateGroups({
  groups,
  pageSize = 10,
}: {
  groups: CertificateGroup[];
  pageSize?: number;
}) {
  const [page, setPage] = useState(1);
  const [open, setOpen] = useState<ReadonlySet<string>>(new Set());

  const toggle = (key: string) =>
    setOpen((prev) => {
      const next = new Set(prev);
      if (next.has(key)) next.delete(key);
      else next.add(key);
      return next;
    });

  const visible = groups.slice((page - 1) * pageSize, page * pageSize);

  return (
    <div className="flex flex-col gap-3">
      <div className="overflow-x-auto">
        <div className="flex min-w-[620px] flex-col">
          <div className={`${COLUMNS} border-b border-divider pb-2 text-[10px] font-medium tracking-widest text-fg-subtle`}>
            <span>ISSUED</span>
            <span>BY</span>
            <span>FOR</span>
            <span className="text-right">FIRST SEEN</span>
          </div>

          {visible.map((group) => {
            const expanded = open.has(group.key);
            const renewals = group.earlier.length;
            return (
              <div key={group.key} className="border-b border-divider last:border-b-0">
                <Row cert={group.latest}>
                  <Names names={group.names} />
                  {renewals > 0 ? (
                    <button
                      type="button"
                      onClick={() => toggle(group.key)}
                      aria-expanded={expanded}
                      className="mt-1 self-start text-[11px] font-medium text-brand hover:underline"
                    >
                      {expanded ? "Hide" : "Show"} {renewals} earlier{" "}
                      {renewals === 1 ? "certificate" : "certificates"}
                    </button>
                  ) : null}
                </Row>
                {expanded
                  ? group.earlier.map((cert) => (
                      <Row key={cert.fingerprint} cert={cert} muted>
                        <span className="font-mono text-[11px] text-fg-subtle">
                          earlier certificate
                        </span>
                      </Row>
                    ))
                  : null}
              </div>
            );
          })}
        </div>
      </div>

      <Pagination
        label="Certificates"
        page={page}
        pageSize={pageSize}
        total={groups.length}
        onPage={(next) => {
          setPage(next);
          setOpen(new Set()); // an expanded row on another page is noise
        }}
      />
    </div>
  );
}

/**
 * A certificate's names. One certificate can cover hundreds (a bank's shared
 * certificate for every internal service), which as plain text buries the table;
 * the first few are shown and the rest fold away.
 */
function Names({ names }: { names: string[] }) {
  const [all, setAll] = useState(false);
  const hidden = names.length - NAMES_SHOWN;
  const shown = all || hidden <= 0 ? names : names.slice(0, NAMES_SHOWN);

  return (
    <div className="flex flex-col gap-0.5">
      <span className="font-mono text-xs break-all text-fg">{shown.join(", ")}</span>
      {hidden > 0 ? (
        <button
          type="button"
          onClick={() => setAll((v) => !v)}
          aria-expanded={all}
          className="self-start text-[11px] font-medium text-fg-muted hover:text-fg hover:underline"
        >
          {all ? "Show fewer names" : `+${hidden} more ${hidden === 1 ? "name" : "names"}`}
        </button>
      ) : null}
    </div>
  );
}

function Row({
  cert,
  muted = false,
  children,
}: {
  cert: CtIssuance;
  muted?: boolean;
  children: ReactNode;
}) {
  return (
    <div className={`${COLUMNS} ${muted ? "py-2 pl-3 opacity-70" : "py-3"}`}>
      <span className="font-mono text-xs text-fg-muted">
        {cert.not_before ? formatDate(cert.not_before) : "—"}
      </span>
      <span className="truncate text-xs text-fg-muted">{cert.issuer || "—"}</span>
      <div className="flex min-w-0 flex-col">{children}</div>
      {/* Relative to "now", which differs by a moment between server and
          browser render; the mismatch is expected, not a bug. */}
      <span suppressHydrationWarning className="text-right text-[11px] text-fg-subtle">
        {relativeTime(cert.first_seen)}
      </span>
    </div>
  );
}
