import Link from "next/link";
import type { ReactNode } from "react";
import { ShieldIcon } from "../ShieldIcon";

export function PublicChrome({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col bg-canvas">
      <header className="border-b border-line bg-surface">
        <div className="mx-auto flex w-full max-w-[980px] items-center justify-between px-6 py-4">
          <Link href="/" className="flex items-center gap-2">
            <ShieldIcon size={22} />
            <span className="text-base font-semibold text-fg">Watchdog</span>
          </Link>
          <nav className="flex items-center gap-5 text-[13px]">
            <Link href="/scan" className="text-fg-muted hover:text-fg">
              Scan a domain
            </Link>
            <Link href="/signin" className="font-medium text-brand">
              Sign in
            </Link>
          </nav>
        </div>
      </header>

      <main className="mx-auto w-full max-w-[980px] flex-1 px-6 py-12">
        {children}
      </main>

      <footer className="border-t border-line bg-surface">
        <div className="mx-auto flex w-full max-w-[980px] flex-col gap-2 px-6 py-6 text-xs text-fg-muted">
          <p>
            Watchdog reads only what a domain already tells the public internet:
            one TLS handshake, one HTTP request, one registry lookup. No account
            on the target is needed and none is used.
          </p>
          <p className="text-fg-subtle">
            It cannot see internal certificates, mTLS, or anything behind a VPN,
            and it never guesses a date it could not read.
          </p>
        </div>
      </footer>
    </div>
  );
}
