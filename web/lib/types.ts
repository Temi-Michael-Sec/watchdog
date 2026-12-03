/**
 * Mirrors the JSON emitted by `go run ./cmd/watchdog -json`.
 *
 * The Go scanner is the single source of truth for verdicts — severity, cert
 * status and header score are all computed there and consumed here as-is.
 * Nothing in the UI re-derives them.
 */

export type Severity = "ok" | "warning" | "critical";

export type CertStatus =
  | "ok"
  | "expiring"
  | "expired"
  | "mismatch"
  /** Chain does not reach a trusted root: self-signed, unknown CA, or a
   *  missing intermediate. Dates can be fine and the browser still blocks. */
  | "untrusted"
  | "unreachable";

export type ExpirySource = "rdap" | "whois" | "unknown" | "delegated";

export type Grade = "A" | "B" | "C" | "D" | "F";

/** The visual schemes shared with the SDS `Tag` component's Scheme property. */
export type Scheme = "positive" | "warning" | "danger" | "neutral" | "brand";

export interface CertResult {
  status: CertStatus;
  subject: string;
  issuer: string;
  not_before: string;
  not_after: string;
  days_remaining: number;
  dns_names: string[] | null;
  chain_length: number;
  /** Protocol actually negotiated, e.g. "TLS 1.3". */
  tls_version?: string;
  /** Exposes weak signing such as SHA-1. */
  signature_algorithm?: string;
  error?: string;
}

export interface RegistrationResult {
  source: ExpirySource;
  /** The registrable domain actually queried — often shorter than the host. */
  registered_domain?: string;
  /** The public suffix that terminated the host name. */
  suffix?: string;
  expires_at?: string;
  days_remaining?: number;
  registrar?: string;
  statuses?: string[];
  error?: string;
}

export interface HeaderCheck {
  header: string;
  present: boolean;
  value?: string;
  points: number;
  max_points: number;
  note?: string;
}

export interface HeaderResult {
  grade: Grade;
  score: number;
  /**
   * Which version of the rubric produced this score. Re-weighting changes
   * every grade, so scores from different versions are not comparable.
   */
  rubric_version: number;
  final_url?: string;
  checks: HeaderCheck[] | null;
  error?: string;
}

export interface Report {
  domain: string;
  checked_at: string;
  severity: Severity;
  cert: CertResult;
  registration: RegistrationResult;
  headers: HeaderResult;
}

/** The free tier, served by the API so the UI can never quote a stale figure. */
export interface Limits {
  max_domains: number;
  rescans_per_hour: number;
  retention_days: number;
  public_scans_per_window: number;
  public_scan_window: string;
}

export interface Usage {
  domains: number;
}

export interface LimitsResponse {
  limits: Limits;
  usage: Usage;
}

export interface CtIssuance {
  fingerprint: string;
  dns_names: string[];
  issuer: string;
  not_before: string;
  not_after: string;
  first_seen: string;
  revoked?: boolean;
}

export interface CertificateLog {
  certificates: CtIssuance[];
  /** Every distinct hostname seen — including ones nobody added. */
  hostnames: string[];
  /**
   * When the logs were last read successfully; null if they never have been.
   * Empty lists only mean "none" when this is set.
   */
  checked_at: string | null;
}
