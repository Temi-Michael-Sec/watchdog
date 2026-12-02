import type { CertificateLog, LimitsResponse, Report } from "./types";

/**
 * Every figure on every screen comes from the scanner, through the API.
 *
 * There is deliberately no bundled sample data and no fallback. The premise of
 * this product is that a stale or invented number on a monitoring screen is
 * worse than no number, because somebody will act on it — so when the API
 * cannot be reached the app says so and shows nothing.
 */
export interface Feed {
  reports: Report[];
  error?: string;
}

import { getAccessToken } from "./clerk";

const API_URL = process.env.WATCHDOG_API_URL;

const NOT_CONFIGURED =
  "WATCHDOG_API_URL is not set. Copy web/.env.example to web/.env.local, then start the API with `make serve`.";

async function call(path: string): Promise<Response> {
  // Forward the caller's token so the Go API attributes the request to the
  // right account. Null in development mode, where the API serves a shared
  // development identity.
  const token = await getAccessToken();
  return fetch(`${API_URL}${path}`, {
    // Monitoring data must never be served from a cache. The entire value of
    // the page is that the number is current.
    cache: "no-store",
    headers: {
      accept: "application/json",
      ...(token ? { authorization: `Bearer ${token}` } : {}),
    },
  });
}

export async function getReports(): Promise<Feed> {
  if (!API_URL) return { reports: [], error: NOT_CONFIGURED };

  try {
    const res = await call("/api/domains");
    if (!res.ok) throw new Error(`API responded ${res.status}`);
    return { reports: (await res.json()) as Report[] };
  } catch (cause) {
    return { reports: [], error: reason(cause) };
  }
}

export interface SingleFeed {
  report: Report | null;
  error?: string;
}

export async function getReport(host: string): Promise<SingleFeed> {
  if (!API_URL) return { report: null, error: NOT_CONFIGURED };

  try {
    const res = await call(`/api/domains/${encodeURIComponent(host)}`);
    if (res.status === 404) return { report: null };
    if (!res.ok) throw new Error(`API responded ${res.status}`);
    return { report: (await res.json()) as Report };
  } catch (cause) {
    return { report: null, error: reason(cause) };
  }
}

export interface HistoryFeed {
  history: Report[];
  error?: string;
}

/** Every scan recorded for a domain, newest first. */
export async function getHistory(host: string, limit = 25): Promise<HistoryFeed> {
  if (!API_URL) return { history: [], error: NOT_CONFIGURED };

  try {
    const res = await call(
      `/api/domains/${encodeURIComponent(host)}/history?limit=${limit}`
    );
    if (res.status === 404) return { history: [] };
    if (!res.ok) throw new Error(`API responded ${res.status}`);
    return { history: (await res.json()) as Report[] };
  } catch (cause) {
    return { history: [], error: reason(cause) };
  }
}

export interface CertificateFeed {
  log: CertificateLog | null;
  error?: string;
}

/** Certificates seen in public CT logs for a domain and its subdomains. */
export async function getCertificates(host: string): Promise<CertificateFeed> {
  if (!API_URL) return { log: null, error: NOT_CONFIGURED };

  try {
    const res = await call(`/api/domains/${encodeURIComponent(host)}/certificates`);
    if (res.status === 404) return { log: null };
    if (!res.ok) throw new Error(`API responded ${res.status}`);
    return { log: (await res.json()) as CertificateLog };
  } catch (cause) {
    return { log: null, error: reason(cause) };
  }
}

export interface LimitsFeed {
  data: LimitsResponse | null;
  error?: string;
}

/**
 * The limits come from the API rather than being repeated in the UI, so the
 * number shown is always the number enforced.
 */
export async function getLimits(): Promise<LimitsFeed> {
  if (!API_URL) return { data: null, error: NOT_CONFIGURED };

  try {
    const res = await call("/api/limits");
    if (!res.ok) throw new Error(`API responded ${res.status}`);
    return { data: (await res.json()) as LimitsResponse };
  } catch (cause) {
    return { data: null, error: reason(cause) };
  }
}

function reason(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}
