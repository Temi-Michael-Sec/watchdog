import { describe, it, expect, vi, beforeEach } from "vitest";
import type { ReactElement } from "react";

// Stand-ins for Clerk's widgets: the test only cares which props they get.
vi.mock("@clerk/nextjs", () => ({
  SignIn: () => null,
  SignUp: () => null,
}));

type Props = Record<string, unknown>;

describe("ClerkAuth redirects", () => {
  beforeEach(() => {
    vi.resetModules();
    vi.stubEnv("NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY", "pk_test_123");
  });

  // Without a fallback, Clerk sends a freshly signed-in user to "/", the public
  // landing page, instead of their dashboard.
  it.each(["signin", "signup"] as const)("%s lands on the dashboard by default", async (mode) => {
    const { ClerkAuth } = await import("@/components/auth/ClerkAuth");
    const el = (await ClerkAuth({ mode })) as ReactElement<Props>;
    expect(el.props.fallbackRedirectUrl).toBe("/domains");
  });

  it("switching between sign-in and sign-up keeps the dashboard as the destination", async () => {
    const { ClerkAuth } = await import("@/components/auth/ClerkAuth");
    const signIn = (await ClerkAuth({ mode: "signin" })) as ReactElement<Props>;
    const signUp = (await ClerkAuth({ mode: "signup" })) as ReactElement<Props>;
    expect(signIn.props.signUpFallbackRedirectUrl).toBe("/domains");
    expect(signUp.props.signInFallbackRedirectUrl).toBe("/domains");
  });
});
