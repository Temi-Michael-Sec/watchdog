# Authentication

Watchdog uses **Clerk** for sign-in on the frontend and verifies Clerk's signed
tokens on the Go API. The two halves are decoupled: the API trusts nothing the
frontend says, only a token it has verified against the provider's public keys.

Clerk is the default because the frontend is Vercel-native and Clerk is a native
Vercel Marketplace integration. The Go verifier (`internal/auth`) is
provider-agnostic — any OIDC provider that signs RS256 tokens and publishes a
JWKS works, so switching to Neon Auth, Auth0 or another provider is a change of
two environment variables, not a change of code.

## How it fits together

```
browser ──sign in──▶ Clerk ──session token──▶ Next.js (server)
                                                  │  attaches Authorization: Bearer <token>
                                                  ▼
                                          Go API ──verifies token vs Clerk JWKS──▶ your account
```

- The Next middleware (`web/middleware.ts`) gates `/domains`, `/alerts` and
  `/settings`, redirecting anonymous visitors to `/signin`.
- `web/lib/clerk.ts` fetches the caller's token server-side; `lib/data.ts` and
  `lib/actions.ts` forward it to the Go API on every request.
- The Go API (`internal/auth`) verifies the signature, the issuer, and
  expiry, then maps the token's `sub` to a user. `sub` → `users.external_id`.

## Graceful fallback (important)

With **no keys set, everything still builds and runs** in single-user
development mode: the middleware is a pass-through, the sign-in page shows an
honest "not wired up" notice, and every request is attributed to one shared
development user. This mirrors the Go side, which falls back the same way unless
`AUTH_JWKS_URL` and `AUTH_ISSUER` are set — and which **refuses to boot** in that
state when `WATCHDOG_ENV=production`, so production can never silently run open.

## Turning it on

### 1. Provision Clerk

Fastest, on Vercel:

```bash
vercel integration add clerk
```

This auto-provisions `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY` and `CLERK_SECRET_KEY`.
Or create an application in the Clerk dashboard and copy the same two keys.

### 2. Frontend env (`web/.env.local`)

```env
NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_...
CLERK_SECRET_KEY=sk_...
NEXT_PUBLIC_CLERK_SIGN_IN_URL=/signin
NEXT_PUBLIC_CLERK_SIGN_UP_URL=/signup
```

### 3. API env (`.env`)

From the Clerk dashboard (API Keys → Show JWKS URL / Issuer):

```env
AUTH_JWKS_URL=https://<your-subdomain>.clerk.accounts.dev/.well-known/jwks.json
AUTH_ISSUER=https://<your-subdomain>.clerk.accounts.dev
```

### 4. Verify (needs the keys — cannot be checked without them)

- `npm run build` in `web/` still succeeds.
- Visiting `/domains` while signed out redirects to `/signin`.
- After signing in, the dashboard loads and the sidebar shows your name/email.
- A request with no/!valid token returns 401 from the API; a valid one is
  attributed to your account (check the `users` table has your `external_id`).
- Two different accounts cannot see each other's domains.

> The code is wired and typechecks, and the no-keys path is verified end to end.
> The keyed runtime above could not be exercised here because provisioning needs
> your Clerk account — it is the one step that has to happen on your side.
