import { describe, it, expect } from "vitest";
import {
  certSummary,
  registrationSummary,
  gradeScheme,
  severityScheme,
  dashboardStats,
  relativeTime,
  formatDate,
  EXPIRING_SOON_DAYS,
} from "@/lib/present";
import type { CertResult, RegistrationResult, Report } from "@/lib/types";

const cert = (o: Partial<CertResult> = {}): CertResult =>
  ({ status: "ok", days_remaining: 90, not_after: "", ...o }) as CertResult;

const reg = (o: Partial<RegistrationResult> = {}): RegistrationResult =>
  ({ source: "rdap", ...o }) as RegistrationResult;

const report = (o: Partial<Report> = {}): Report =>
  ({
    domain: "example.com",
    checked_at: "2026-10-19T12:00:00Z",
    severity: "ok",
    cert: cert(),
    registration: reg(),
    headers: { grade: "A", score: 95, rubric_version: 2, checks: [] },
    ...o,
  }) as Report;

describe("certSummary", () => {
  it("maps each failure status to danger with a readable label", () => {
    expect(certSummary(cert({ status: "unreachable" }))).toEqual({ label: "unreachable", scheme: "danger" });
    expect(certSummary(cert({ status: "mismatch" }))).toEqual({ label: "wrong host", scheme: "danger" });
    expect(certSummary(cert({ status: "untrusted" }))).toEqual({ label: "untrusted", scheme: "danger" });
  });

  it("reports an expired cert as danger with the days since expiry", () => {
    expect(certSummary(cert({ status: "expired", days_remaining: -4 }))).toEqual({
      label: "expired 4d ago",
      scheme: "danger",
    });
  });

  it("warns while expiring and stays positive when healthy", () => {
    expect(certSummary(cert({ status: "expiring", days_remaining: 12 }))).toEqual({ label: "12 days", scheme: "warning" });
    expect(certSummary(cert({ status: "ok", days_remaining: 80 }))).toEqual({ label: "80 days", scheme: "positive" });
  });
});

describe("registrationSummary", () => {
  it("shows delegated hosts as n/a (neutral), not a warning", () => {
    expect(registrationSummary(reg({ source: "delegated" }))).toEqual({ label: "n/a", scheme: "neutral" });
  });

  it("treats an unknown expiry as neutral, never a warning — the core honesty rule", () => {
    expect(registrationSummary(reg({ days_remaining: undefined }))).toEqual({ label: "unknown", scheme: "neutral" });
  });

  it("flags expired as danger and within-window as warning", () => {
    expect(registrationSummary(reg({ days_remaining: 0 }))).toEqual({ label: "expired", scheme: "danger" });
    expect(registrationSummary(reg({ days_remaining: -5 }))).toEqual({ label: "expired", scheme: "danger" });
    expect(registrationSummary(reg({ days_remaining: EXPIRING_SOON_DAYS }))).toEqual({ label: "30 days", scheme: "warning" });
  });

  it("is neutral (not positive) when comfortably in the future", () => {
    expect(registrationSummary(reg({ days_remaining: 400 }))).toEqual({ label: "400 days", scheme: "neutral" });
  });
});

describe("gradeScheme", () => {
  it("buckets A/B positive, C/D warning, F danger", () => {
    expect(gradeScheme("A")).toBe("positive");
    expect(gradeScheme("B")).toBe("positive");
    expect(gradeScheme("C")).toBe("warning");
    expect(gradeScheme("D")).toBe("warning");
    expect(gradeScheme("F")).toBe("danger");
  });
});

describe("severityScheme", () => {
  it("maps the scanner's severities to colour schemes", () => {
    expect(severityScheme).toEqual({ ok: "positive", warning: "warning", critical: "danger" });
  });
});

describe("dashboardStats", () => {
  it("counts critical, expiring and weak-header domains, and the soonest deadline", () => {
    const rows: Report[] = [
      report({ domain: "a.com", severity: "critical", cert: cert({ status: "expired", days_remaining: -2 }), registration: reg({ registrar: "R1" }), headers: { grade: "F", score: 0, rubric_version: 2, checks: [] } }),
      report({ domain: "b.com", severity: "warning", cert: cert({ status: "expiring", days_remaining: 12 }), registration: reg({ registrar: "R1" }), headers: { grade: "A", score: 95, rubric_version: 2, checks: [] } }),
      report({ domain: "c.com", severity: "ok", cert: cert({ status: "ok", days_remaining: 200 }), registration: reg({ registrar: "R2", days_remaining: 400 }), headers: { grade: "D", score: 60, rubric_version: 2, checks: [] } }),
    ];

    const [domains, critical, expiring, weak] = dashboardStats(rows);

    expect(domains).toMatchObject({ value: "3", caption: "across 2 registrars" });
    expect(critical).toMatchObject({ value: "1", caption: "a.com" });
    // b.com (cert expiring) is the only one inside the window; its days lead the caption.
    expect(expiring).toMatchObject({ value: "1", caption: "soonest: b.com, 12 days" });
    // a.com (F) and c.com (D) are both weak.
    expect(weak.value).toBe("2");
  });

  it("reads cleanly when nothing is wrong", () => {
    const rows = [report({ severity: "ok", cert: cert({ status: "ok", days_remaining: 300 }), registration: reg({ days_remaining: 400 }) })];
    const [, critical, expiring] = dashboardStats(rows);
    expect(critical.caption).toBe("nothing needs attention");
    expect(expiring.caption).toBe("no deadlines approaching");
  });
});

describe("relativeTime", () => {
  const now = Date.parse("2026-10-19T12:00:00Z");
  it("formats past and future relative to a fixed now", () => {
    expect(relativeTime("2026-10-19T11:58:00Z", now)).toBe("2 minutes ago");
    expect(relativeTime("2026-10-19T10:00:00Z", now)).toBe("2 hours ago");
    expect(relativeTime("2026-10-22T12:00:00Z", now)).toBe("in 3 days");
  });
});

describe("formatDate", () => {
  it("formats an ISO date as a short, unambiguous day-month-year", () => {
    expect(formatDate("2026-09-14T00:00:00Z")).toBe("14 Sept 2026");
  });
});
