/**
 * Pure presentation helpers — no I/O, no server imports.
 *
 * These are imported by both server and client components, so this module must
 * never pull in anything server-only (the API client, the auth SDK). Keeping it
 * separate from lib/data.ts is what lets client components use these helpers
 * without dragging the server graph into the browser bundle.
 */
import type {
  CertResult,
  CtIssuance,
  Grade,
  RegistrationResult,
  Report,
  Scheme,
  Severity,
} from "./types";

/** Warning threshold, mirroring `scanner.ExpiringSoon` and `registrationWarnDays`. */
export const EXPIRING_SOON_DAYS = 30;

export const severityScheme: Record<Severity, Scheme> = {
  ok: "positive",
  warning: "warning",
  critical: "danger",
};

export function certSummary(cert: CertResult): { label: string; scheme: Scheme } {
  switch (cert.status) {
    case "unreachable":
      return { label: "unreachable", scheme: "danger" };
    case "mismatch":
      return { label: "wrong host", scheme: "danger" };
    case "untrusted":
      return { label: "untrusted", scheme: "danger" };
    case "expired":
      return { label: `expired ${Math.abs(cert.days_remaining)}d ago`, scheme: "danger" };
    case "expiring":
      return { label: `${cert.days_remaining} days`, scheme: "warning" };
    default:
      return { label: `${cert.days_remaining} days`, scheme: "positive" };
  }
}

/**
 * An unknown registration expiry is deliberately `neutral`, not `warning`.
 * RDAP coverage is thin for several ccTLDs and crying wolf over every one of
 * them would train people to ignore the colour entirely.
 */
export function registrationSummary(
  reg: RegistrationResult
): { label: string; scheme: Scheme } {
  if (reg.source === "delegated") {
    return { label: "n/a", scheme: "neutral" };
  }
  if (reg.days_remaining === undefined || reg.days_remaining === null) {
    return { label: "unknown", scheme: "neutral" };
  }
  if (reg.days_remaining <= 0) return { label: "expired", scheme: "danger" };
  if (reg.days_remaining <= EXPIRING_SOON_DAYS) {
    return { label: `${reg.days_remaining} days`, scheme: "warning" };
  }
  return { label: `${reg.days_remaining} days`, scheme: "neutral" };
}

export function gradeScheme(grade: Grade): Scheme {
  if (grade === "A" || grade === "B") return "positive";
  if (grade === "C" || grade === "D") return "warning";
  return "danger";
}

export interface Stat {
  label: string;
  value: string;
  caption: string;
}

export function dashboardStats(rows: Report[]): Stat[] {
  const critical = rows.filter((r) => r.severity === "critical");

  const expiring = rows.filter(
    (r) =>
      r.cert.status === "expiring" ||
      (r.registration.days_remaining !== undefined &&
        r.registration.days_remaining > 0 &&
        r.registration.days_remaining <= EXPIRING_SOON_DAYS)
  );
  const soonest = [...expiring].sort(
    (a, b) => a.cert.days_remaining - b.cert.days_remaining
  )[0];

  const weak = rows.filter(
    (r) => r.headers.grade === "D" || r.headers.grade === "F"
  );

  const registrars = new Set(
    rows.map((r) => r.registration.registrar).filter(Boolean)
  );

  return [
    {
      label: "DOMAINS MONITORED",
      value: String(rows.length),
      caption: `across ${registrars.size} registrars`,
    },
    {
      label: "CRITICAL",
      value: String(critical.length),
      caption: critical.length
        ? critical.map((r) => r.domain).join(", ")
        : "nothing needs attention",
    },
    {
      label: `EXPIRING WITHIN ${EXPIRING_SOON_DAYS} DAYS`,
      value: String(expiring.length),
      caption: soonest
        ? `soonest: ${soonest.domain}, ${soonest.cert.days_remaining} days`
        : "no deadlines approaching",
    },
    {
      label: "WEAK HEADERS",
      value: String(weak.length),
      caption: "graded D or below",
    },
  ];
}

const RELATIVE = new Intl.RelativeTimeFormat("en", { numeric: "auto" });

export function relativeTime(iso: string, now: number = Date.now()): string {
  const seconds = Math.round((new Date(iso).getTime() - now) / 1000);
  const units: [Intl.RelativeTimeFormatUnit, number][] = [
    ["second", 60],
    ["minute", 60],
    ["hour", 24],
    ["day", 30],
    ["month", 12],
  ];
  let value = seconds;
  for (const [unit, step] of units) {
    if (Math.abs(value) < step) return RELATIVE.format(value, unit);
    value = Math.round(value / step);
  }
  return RELATIVE.format(value, "year");
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

/** One distinct set of certificate names, with every issuance for it. */
export interface CertificateGroup {
  /** The names, lower-cased and sorted, joined: stable across renewals. */
  key: string;
  names: string[];
  latest: CtIssuance;
  /** Older issuances for the same names, newest first. */
  earlier: CtIssuance[];
}

/**
 * Groups Certificate Transparency issuances by the exact set of names they
 * cover. A hostname renewing every 60–90 days, or a CDN rotating its edge
 * certificate weekly, is then one row with a count instead of a column of
 * near-identical lines that read as duplicates. Groups are ordered by their
 * newest issuance, so whatever changed most recently is on top.
 */
export function groupIssuances(certs: CtIssuance[]): CertificateGroup[] {
  // Issue date where the log gave one; otherwise when we first saw it, so an
  // undated certificate is still ordered rather than sunk to the bottom.
  const issued = (c: CtIssuance) =>
    Date.parse(c.not_before) || Date.parse(c.first_seen) || 0;

  const byKey = new Map<string, CtIssuance[]>();
  for (const cert of certs) {
    const key = cert.dns_names
      .map((n) => n.trim().toLowerCase())
      .sort()
      .join(",");
    byKey.set(key, [...(byKey.get(key) ?? []), cert]);
  }

  return [...byKey]
    .map(([key, list]) => {
      const newestFirst = [...list].sort((a, b) => issued(b) - issued(a));
      return {
        key,
        names: key.split(","),
        latest: newestFirst[0],
        earlier: newestFirst.slice(1),
      };
    })
    .sort((a, b) => issued(b.latest) - issued(a.latest));
}

/** A page number, or a gap standing for the pages between two numbers. */
export type PageItem = number | "gap";

/**
 * The page buttons to show: always the first and last page, the current page
 * and its neighbours, and a gap for each run that was skipped. Keeps the control
 * the same width whether a list has 3 pages or 30.
 */
export function pageItems(current: number, pageCount: number): PageItem[] {
  if (pageCount <= 7) {
    return Array.from({ length: pageCount }, (_, i) => i + 1);
  }
  const keep = new Set([1, pageCount, current - 1, current, current + 1]);
  // Near either end, show a few more pages instead of a gap of one.
  if (current <= 3) [2, 3, 4].forEach((p) => keep.add(p));
  if (current >= pageCount - 2) [pageCount - 3, pageCount - 2, pageCount - 1].forEach((p) => keep.add(p));

  const pages = [...keep].filter((p) => p >= 1 && p <= pageCount).sort((a, b) => a - b);
  const items: PageItem[] = [];
  pages.forEach((page, i) => {
    if (i > 0 && page - pages[i - 1] > 1) items.push("gap");
    items.push(page);
  });
  return items;
}
