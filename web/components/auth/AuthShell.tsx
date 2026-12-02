import Link from "next/link";
import type { ReactNode } from "react";
import { ShieldIcon } from "../ShieldIcon";

export function AuthShell({
  title,
  subtitle,
  children,
  footer,
}: {
  title: string;
  subtitle: string;
  children: ReactNode;
  footer: ReactNode;
}) {
  return (
    <main className="flex min-h-screen items-center justify-center bg-canvas p-6">
      <div className="flex w-full max-w-[420px] flex-col gap-5 rounded-panel border border-line bg-surface p-7">
        <Link href="/" className="flex items-center gap-2">
          <ShieldIcon size={24} />
          <span className="text-lg font-semibold text-fg">Watchdog</span>
        </Link>

        <div className="flex flex-col gap-1">
          <h1 className="text-xl font-semibold text-fg">{title}</h1>
          <p className="text-[13px] text-fg-muted">{subtitle}</p>
        </div>

        {children}

        <p className="text-center text-xs text-fg-muted">{footer}</p>
      </div>
    </main>
  );
}
