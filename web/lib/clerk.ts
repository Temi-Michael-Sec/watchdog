/**
 * The one place that knows whether an identity provider is wired up, and the
 * one place that fetches the caller's token to forward to the Go API.
 *
 * Everything degrades gracefully when Clerk is not configured: the app keeps
 * building and running in the single-user development mode it has today, and
 * flips to real, multi-tenant auth the moment the keys are present. That mirrors
 * the Go side, which falls back to a development identity unless AUTH_JWKS_URL
 * and AUTH_ISSUER are set.
 */
// No top-level `server-only` marker: pure presentation helpers in lib/data.ts
// are imported by client components, and that module imports getAccessToken
// from here. The server SDK is pulled in lazily inside getAccessToken (at call
// time only), so it never reaches a client bundle, and @clerk/nextjs/server is
// itself server-only — a client that actually called this would fail loudly.
export const authConfigured = Boolean(
  process.env.NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY
);

/**
 * The caller's access token, to forward to the Go API as a bearer token, or
 * null when no provider is configured.
 *
 * The Go verifier checks this token's signature against Clerk's JWKS and its
 * issuer on every request, so it is the real trust boundary — the frontend
 * only carries the token across, it does not vouch for it.
 */
export async function getAccessToken(): Promise<string | null> {
  if (!authConfigured) return null;

  // Imported lazily so a build without Clerk keys never loads the server SDK.
  const { auth } = await import("@clerk/nextjs/server");
  const { getToken } = await auth();
  return (await getToken()) ?? null;
}

/**
 * Where sign-in and sign-up land when no `redirect_url` says otherwise.
 * Clerk's own default is "/", the public landing page, which has nothing for a
 * signed-in user to do — the first thing someone who just signed in wants is
 * their domains.
 */
export const AFTER_AUTH_URL = "/domains";

/**
 * Whether the current request carries a signed-in session. Always false in
 * development mode, without loading the Clerk SDK, so public pages can ask it
 * unconditionally.
 */
export async function isSignedIn(): Promise<boolean> {
  if (!authConfigured) return false;

  const { auth } = await import("@clerk/nextjs/server");
  const { userId } = await auth();
  return userId !== null;
}
