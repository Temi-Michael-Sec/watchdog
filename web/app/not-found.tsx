import Link from "next/link";
import { ShieldIcon } from "@/components/ShieldIcon";

export const metadata = { title: "Not found — Watchdog" };

export default function NotFound() {
  return (
    <main className="flex min-h-screen items-center justify-center bg-canvas p-6">
      <div className="flex w-full max-w-[440px] flex-col gap-5 rounded-panel border border-line bg-surface p-7">
        <Link href="/" className="flex items-center gap-2">
          <ShieldIcon size={24} />
          <span className="text-lg font-semibold text-fg">Watchdog</span>
        </Link>

        <div className="flex flex-col gap-1.5">
          <h1 className="text-xl font-semibold text-fg">Nothing here</h1>
          <p className="text-[13px] text-fg-muted">
            That page does not exist. If you followed a link to a domain, it may
            have been removed from the watch list — deleting a domain deletes its
            scan history with it.
          </p>
        </div>

        <div className="flex flex-col gap-1.5 rounded-card bg-canvas px-4 py-3 text-[13px]">
          <Link href="/domains" className="text-brand">
            All domains
          </Link>
          <Link href="/alerts" className="text-brand">
            Alerts
          </Link>
          <Link href="/settings" className="text-brand">
            Settings
          </Link>
        </div>
      </div>
    </main>
  );
}
