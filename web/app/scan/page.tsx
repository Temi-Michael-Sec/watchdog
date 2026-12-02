import { PublicChrome } from "@/components/public/PublicChrome";
import { PublicScanForm } from "@/components/public/PublicScanForm";
import { getLimits } from "@/lib/data";

export const metadata = {
  title: "Scan a domain — Watchdog",
  description:
    "Check any domain's certificate expiry, registration expiry and security headers. No account needed.",
};

export const dynamic = "force-dynamic";

export default async function ScanPage({
  searchParams,
}: PageProps<"/scan">) {
  const params = await searchParams;
  const initial = typeof params.domain === "string" ? params.domain : "";

  // Quoted from the API so the page cannot advertise a limit that is not the
  // one applied.
  const { data } = await getLimits();
  const rate = data
    ? `${data.limits.public_scans_per_window} scans per ${data.limits.public_scan_window}`
    : "a small number of scans per minute";

  return (
    <PublicChrome>
      <div className="flex flex-col gap-8">
        <div className="flex flex-col gap-2">
          <h1 className="text-2xl font-semibold text-fg">Scan a domain</h1>
          <p className="max-w-[64ch] text-[13px] text-fg-muted">
            Three things expire on every website, on different clocks, usually
            owned by different people. This reads all three at once.
          </p>
        </div>

        <PublicScanForm initialHost={initial} />

        <section className="flex flex-col gap-3 rounded-card border border-line bg-surface p-6">
          <h2 className="text-sm font-semibold text-fg">
            What this does, and what it does not
          </h2>
          <ul className="flex flex-col gap-2 text-xs text-fg-muted">
            <li>
              <span className="font-medium text-fg">Only public information.</span>{" "}
              A TLS handshake, one HTTP <code className="text-fg">HEAD</code>{" "}
              request, and a public registry lookup — the same three things your
              browser does when you visit a site. Nothing is logged in, nothing
              is guessed at, and no vulnerability is probed.
            </li>
            <li>
              <span className="font-medium text-fg">Nothing is stored.</span> The
              result lives in your browser for as long as this tab does. We keep
              no record of which domains were scanned, by whom, or when.
            </li>
            <li>
              <span className="font-medium text-fg">
                You may scan domains you do not own.
              </span>{" "}
              That is deliberate — checking a vendor or a client before you rely
              on them is a legitimate reason to look, and everything reported
              here is already published to anyone who visits.
            </li>
            <li>
              <span className="font-medium text-fg">Rate limited</span> to {rate}{" "}
              per IP address. One scan is lighter than a single visitor, but an
              unlimited endpoint would be a way to point traffic at somebody
              else&rsquo;s server, so it is bounded.
            </li>
            <li>
              <span className="font-medium text-fg">
                Private addresses are refused.
              </span>{" "}
              Names that resolve to loopback, private or link-local addresses are
              rejected at the socket, so this cannot be turned inward.
            </li>
          </ul>
        </section>
      </div>
    </PublicChrome>
  );
}
