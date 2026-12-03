import { describe, it, expect, vi, beforeEach } from "vitest";

describe("isSignedIn", () => {
  beforeEach(() => {
    vi.resetModules();
    vi.unstubAllEnvs();
  });

  // Public pages call this unconditionally, so in development mode it must
  // answer without loading Clerk or needing a ClerkProvider.
  it("is false in development mode, without importing the Clerk SDK", async () => {
    vi.stubEnv("NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY", "");
    const { isSignedIn } = await import("@/lib/clerk");
    await expect(isSignedIn()).resolves.toBe(false);
  });

  it("reflects the Clerk session when auth is configured", async () => {
    vi.stubEnv("NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY", "pk_test_123");
    vi.doMock("@clerk/nextjs/server", () => ({
      auth: async () => ({ userId: "user_123" }),
    }));
    const { isSignedIn } = await import("@/lib/clerk");
    await expect(isSignedIn()).resolves.toBe(true);
  });
});
