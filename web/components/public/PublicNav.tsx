import Link from "next/link";

/**
 * The public header's links. A signed-in visitor gets a way back to the
 * dashboard instead of a "Sign in" link that can only bounce them around.
 */
export function PublicNav({ signedIn }: { signedIn: boolean }) {
  return (
    <nav className="flex items-center gap-5 text-[13px]">
      <Link href="/scan" className="text-fg-muted hover:text-fg">
        Scan a domain
      </Link>
      {signedIn ? (
        <Link href="/domains" className="font-medium text-brand">
          Dashboard
        </Link>
      ) : (
        <Link href="/signin" className="font-medium text-brand">
          Sign in
        </Link>
      )}
    </nav>
  );
}
