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
