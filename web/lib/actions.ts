"use server";

import { revalidatePath } from "next/cache";
import type { Report } from "./types";
import { getAccessToken } from "./clerk";

/**
 * Write operations, run on the Next server so the API is never exposed to the
 * browser and the session token never leaves the server.
 */

const API_URL = process.env.WATCHDOG_API_URL;

export interface ActionResult {
  ok: boolean;
  /** Present on success — the host as the server normalised it. */
  domain?: string;
  message?: string;
}

const NOT_CONFIGURED: ActionResult = {
  ok: false,
  message:
    "WATCHDOG_API_URL is not set, so there is no API to talk to. Copy web/.env.example to web/.env.local and run `make serve`.",
};

async function call(path: string, init?: RequestInit): Promise<Response> {
  const token = await getAccessToken();
  return fetch(`${API_URL}${path}`, {
    ...init,
    cache: "no-store",
    headers: {
      accept: "application/json",
      ...(token ? { authorization: `Bearer ${token}` } : {}),
      ...(init?.headers ?? {}),
    },
  });
}

/** Surfaces the API's own message rather than a generic failure. */
async function messageFrom(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as { error?: string };
    if (body.error) return body.error;
  } catch {
    // fall through to the status line
  }
  return `The API responded ${res.status}.`;
}

export async function addDomain(host: string): Promise<ActionResult> {
  if (!API_URL) return NOT_CONFIGURED;

  try {
    const res = await call("/api/domains", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ host }),
    });
    if (!res.ok) return { ok: false, message: await messageFrom(res) };

    const report = (await res.json()) as Report;
    revalidatePath("/domains");
    revalidatePath("/alerts");
    return { ok: true, domain: report.domain };
  } catch (cause) {
    return { ok: false, message: reason(cause) };
  }
}

export async function rescanDomain(host: string): Promise<ActionResult> {
  if (!API_URL) return NOT_CONFIGURED;

  try {
    const res = await call(`/api/domains/${encodeURIComponent(host)}/rescan`, {
      method: "POST",
    });
    if (!res.ok) return { ok: false, message: await messageFrom(res) };

    revalidatePath("/domains");
    revalidatePath("/alerts");
    revalidatePath(`/domains/${host}`);
    return { ok: true, domain: host };
  } catch (cause) {
    return { ok: false, message: reason(cause) };
  }
}

export async function deleteDomain(host: string): Promise<ActionResult> {
  if (!API_URL) return NOT_CONFIGURED;

  try {
    const res = await call(`/api/domains/${encodeURIComponent(host)}`, {
      method: "DELETE",
    });
    if (!res.ok) return { ok: false, message: await messageFrom(res) };

    revalidatePath("/domains");
    revalidatePath("/alerts");
    return { ok: true, domain: host };
  } catch (cause) {
    return { ok: false, message: reason(cause) };
  }
}

/**
 * Rescans every domain, one request each.
 *
 * Not the cron endpoint: that deliberately skips anything scanned recently,
 * which is right for a schedule and wrong for a person who just pressed a
 * button and is watching for the answer.
 */
export async function rescanAll(): Promise<ActionResult> {
  if (!API_URL) return NOT_CONFIGURED;

  try {
    const res = await call("/api/domains");
    if (!res.ok) return { ok: false, message: await messageFrom(res) };

    const reports = (await res.json()) as Report[];
    if (reports.length === 0) {
      return { ok: false, message: "There are no domains to rescan yet." };
    }

    const results = await Promise.all(
      reports.map((r) =>
        call(`/api/domains/${encodeURIComponent(r.domain)}/rescan`, {
          method: "POST",
        }).then(
          (response) => response.ok,
          () => false
        )
      )
    );
    const failed = results.filter((ok) => !ok).length;

    revalidatePath("/domains");
    revalidatePath("/alerts");
    return {
      ok: failed === 0,
      message:
        failed === 0
          ? `${results.length} domains rescanned.`
          : `${results.length - failed} of ${results.length} rescanned; ${failed} failed.`,
    };
  } catch (cause) {
    return { ok: false, message: reason(cause) };
  }
}

function reason(cause: unknown): string {
  return cause instanceof Error ? cause.message : String(cause);
}

/**
 * One anonymous scan. Nothing is stored — see the API handler for why.
 */
export async function publicScan(
  host: string
): Promise<{ ok: true; report: Report } | { ok: false; message: string }> {
  if (!API_URL) return { ok: false, message: NOT_CONFIGURED.message! };

  try {
    const res = await call("/api/scan", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ host }),
    });
    if (!res.ok) return { ok: false, message: await messageFrom(res) };
    return { ok: true, report: (await res.json()) as Report };
  } catch (cause) {
    return { ok: false, message: reason(cause) };
  }
}
