import Link from "next/link";

/**
 * Shown before the user types anything, not after they press the button.
 *
 * A form that looks working and fails on submit wastes the reader's time and
 * teaches them not to trust the screen.
 */
export function UnconfiguredNotice() {
  return (
    <div className="flex flex-col gap-2 rounded-card border border-line bg-inset px-4 py-3">
      <p className="text-xs text-fg-muted">
        <span className="font-medium text-fg">Accounts are not wired up yet.</span>{" "}
        The API verifies signed tokens from any OIDC provider, but no provider
        keys are configured, so there is nothing to sign in to. Every request is
        currently attributed to a single development user.
      </p>
      <Link href="/domains" className="text-xs font-medium text-brand">
        Continue to the dashboard →
      </Link>
    </div>
  );
}
