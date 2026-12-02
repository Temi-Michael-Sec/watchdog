import { NextResponse, type NextRequest } from "next/server";
import { clerkMiddleware, createRouteMatcher } from "@clerk/nextjs/server";

/**
 * Route protection, gated on Clerk being configured.
 *
 * With keys present, the authenticated app routes require a session and
 * anonymous visitors are redirected to sign in. Without keys, this is a
 * pass-through so local development and the public pages keep working — the
 * same graceful fallback the rest of the app uses.
 *
 * The clerkMiddleware handler is built eagerly: the factory does not need keys,
 * only running it does, and it is only ever run when enabled.
 */
const enabled = Boolean(process.env.NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY);

const isProtected = createRouteMatcher([
  "/domains(.*)",
  "/alerts(.*)",
  "/settings(.*)",
]);

const clerk = clerkMiddleware(async (auth, req) => {
  if (isProtected(req)) {
    await auth.protect();
  }
});

export default function middleware(req: NextRequest, event: unknown) {
  if (!enabled) return NextResponse.next();
  // @ts-expect-error clerk's event type is its own; we pass Next's through.
  return clerk(req, event);
}

export const config = {
  matcher: [
    "/((?!_next|[^?]*\\.(?:html?|css|js(?!on)|jpe?g|webp|png|gif|svg|ttf|woff2?|ico|csv|docx?|xlsx?|zip|webmanifest)).*)",
    "/(api|trpc)(.*)",
  ],
};
