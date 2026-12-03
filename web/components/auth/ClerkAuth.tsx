import { AFTER_AUTH_URL, authConfigured } from "@/lib/clerk";
import { UnconfiguredNotice } from "./UnconfiguredNotice";

/**
 * Renders Clerk's sign-in or sign-up when a provider is configured, and an
 * honest notice otherwise — never a form that looks real and cannot work.
 *
 * `routing="hash"` lets Clerk's flows live at /signin and /signup without the
 * catch-all route segments its defaults expect, so the existing URLs stay put.
 *
 * Kept as a server component with a lazy import, so a build without Clerk keys
 * never pulls in the client SDK.
 */
export async function ClerkAuth({ mode }: { mode: "signin" | "signup" }) {
  if (!authConfigured) return <UnconfiguredNotice />;

  const { SignIn, SignUp } = await import("@clerk/nextjs");

  // Nudge Clerk's widget towards the app's monospace, light aesthetic. The
  // rest is left to Clerk's defaults rather than guessed at.
  const appearance = {
    variables: { fontFamily: "var(--font-geist-mono), monospace" },
    elements: { card: "shadow-none", rootBox: "w-full" },
  };

  // fallbackRedirectUrl only applies when the URL carries no redirect_url, so a
  // visitor bounced here from a protected page still returns to that page. It
  // also covers visiting these pages while already signed in: Clerk redirects
  // immediately, and landing on the public home page looked like a dead button.
  return mode === "signin" ? (
    <SignIn
      routing="hash"
      appearance={appearance}
      signUpUrl="/signup"
      fallbackRedirectUrl={AFTER_AUTH_URL}
      signUpFallbackRedirectUrl={AFTER_AUTH_URL}
    />
  ) : (
    <SignUp
      routing="hash"
      appearance={appearance}
      signInUrl="/signin"
      fallbackRedirectUrl={AFTER_AUTH_URL}
      signInFallbackRedirectUrl={AFTER_AUTH_URL}
    />
  );
}
