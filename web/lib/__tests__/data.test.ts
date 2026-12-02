import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";

// Isolate the data layer from the real auth module; vary the token per test.
const { getToken } = vi.hoisted(() => ({ getToken: vi.fn() }));
vi.mock("@/lib/clerk", () => ({
  authConfigured: true,
  getAccessToken: () => getToken(),
}));

function mockFetch(impl: () => Partial<Response> | Promise<Partial<Response>>) {
  const fn = vi.fn(
    async (_input: RequestInfo | URL, _init?: RequestInit) =>
      (await impl()) as unknown as Response
  );
  vi.stubGlobal("fetch", fn);
  return fn;
}

const jsonOk = (body: unknown): Partial<Response> => ({
  ok: true,
  status: 200,
  json: async () => body,
});

beforeEach(() => {
  vi.resetModules();
  vi.unstubAllEnvs();
  getToken.mockReset();
  getToken.mockResolvedValue(null);
});
afterEach(() => vi.unstubAllGlobals());

async function load(apiUrl: string | undefined) {
  vi.stubEnv("WATCHDOG_API_URL", apiUrl ?? "");
  return import("@/lib/data");
}

describe("getReports", () => {
  it("returns an error (not sample data) when the API URL is unset", async () => {
    const { getReports } = await load(undefined);
    const feed = await getReports();
    expect(feed.reports).toEqual([]);
    expect(feed.error).toMatch(/WATCHDOG_API_URL/);
  });

  it("parses the API response on success", async () => {
    mockFetch(() => jsonOk([{ domain: "gtbank.com" }]));
    const { getReports } = await load("http://api.test");
    const feed = await getReports();
    expect(feed.error).toBeUndefined();
    expect(feed.reports).toEqual([{ domain: "gtbank.com" }]);
  });

  it("reports an error and shows NOTHING when the API is unreachable — never stale figures", async () => {
    mockFetch(() => {
      throw new Error("fetch failed");
    });
    const { getReports } = await load("http://api.test");
    const feed = await getReports();
    expect(feed.reports).toEqual([]);
    expect(feed.error).toMatch(/fetch failed/);
  });

  it("surfaces a non-OK status as an error", async () => {
    mockFetch(() => ({ ok: false, status: 500, json: async () => ({}) }));
    const { getReports } = await load("http://api.test");
    const feed = await getReports();
    expect(feed.error).toMatch(/500/);
  });
});

describe("getReport", () => {
  it("returns a null report (no error) on 404 — a domain simply not watched", async () => {
    mockFetch(() => ({ ok: false, status: 404, json: async () => ({}) }));
    const { getReport } = await load("http://api.test");
    const feed = await getReport("absent.com");
    expect(feed.report).toBeNull();
    expect(feed.error).toBeUndefined();
  });
});

describe("token forwarding", () => {
  it("attaches the caller's bearer token when one is available", async () => {
    getToken.mockResolvedValue("session-token-abc");
    const fetchFn = mockFetch(() => jsonOk([]));
    const { getReports } = await load("http://api.test");
    await getReports();

    const init = fetchFn.mock.calls[0][1];
    expect(init?.headers).toMatchObject({
      authorization: "Bearer session-token-abc",
    });
  });

  it("sends no authorization header in development mode (null token)", async () => {
    getToken.mockResolvedValue(null);
    const fetchFn = mockFetch(() => jsonOk([]));
    const { getReports } = await load("http://api.test");
    await getReports();

    const init = fetchFn.mock.calls[0][1];
    const headers = init?.headers as Record<string, string>;
    expect(headers.authorization).toBeUndefined();
    // Monitoring data must never be cached.
    expect(init?.cache).toBe("no-store");
  });
});
