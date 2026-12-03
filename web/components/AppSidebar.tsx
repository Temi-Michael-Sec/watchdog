"use client";

import type { ReactNode } from "react";
import { usePathname } from "next/navigation";
import { NavButton } from "./ui/NavButton";
import { ShieldIcon } from "./ShieldIcon";

const NAV = [
  { label: "Domains", href: "/domains" },
  { label: "Alerts", href: "/alerts" },
  { label: "Settings", href: "/settings" },
];

export function AppSidebar({
  user = { name: "Signed-in user", email: "you@example.com" },
  account,
}: {
  user?: { name: string; email: string };
  /** The account menu (avatar, manage account, sign out), when auth is on. */
  account?: ReactNode;
}) {
  const pathname = usePathname();

  return (
    <aside className="sticky top-0 flex h-screen w-60 shrink-0 flex-col justify-between self-start overflow-y-auto border-r border-line bg-surface px-4 py-6">
      <div className="flex flex-col gap-6">
        <div className="flex items-center gap-2 px-2 pb-3 pt-1">
          <ShieldIcon />
          <span className="text-[17px] font-semibold text-fg">Watchdog</span>
        </div>
        <nav className="flex flex-col gap-0.5">
          {NAV.map((item) => (
            <NavButton
              key={item.href}
              label={item.label}
              href={item.href}
              active={pathname.startsWith(item.href)}
            />
          ))}
        </nav>
      </div>

      <div className="flex items-center gap-2.5 px-2 pt-3">
        {account}
        <div className="flex min-w-0 flex-col gap-0.5">
          <span className="truncate text-[13px] font-medium text-fg-muted">
            {user.name}
          </span>
          {/* With no name on the account, the name falls back to the email;
              printing it twice reads as a rendering bug. */}
          {user.email !== user.name && (
            <span className="truncate text-[11px] text-fg-subtle">{user.email}</span>
          )}
        </div>
      </div>
    </aside>
  );
}
