import { describe, it, expect, vi, beforeEach } from "vitest";

describe("auth fallback", () => {
  beforeEach(() => {
    vi.resetModules();
    vi.unstubAllEnvs();
  });

  it("authConfigured is false when no Clerk publishable key is set", async () => {
    vi.stubEnv("NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY", "");
    const { authConfigured } = await import("@/lib/clerk");
    expect(authConfigured).toBe(false);
  });

  it("getAccessToken returns null in development mode, without importing the Clerk SDK", async () => {
    vi.stubEnv("NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY", "");
    const { getAccessToken } = await import("@/lib/clerk");
    // Must not throw and must not require a ClerkProvider — this is what keeps
    // the app running as a single development user with no provider wired.
    await expect(getAccessToken()).resolves.toBeNull();
  });

  it("authConfigured is true once a publishable key is present", async () => {
    vi.stubEnv("NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY", "pk_test_123");
    const { authConfigured } = await import("@/lib/clerk");
    expect(authConfigured).toBe(true);
  });
});
