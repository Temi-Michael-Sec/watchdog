import { Tag } from "./ui/Tag";
import { formatDate, relativeTime } from "@/lib/present";
import type { CertificateLog as Log } from "@/lib/types";

/**
 * Certificates seen in public Certificate Transparency logs.
 *
 * Two things are worth reading here. The hostname list is an inventory nobody
 * compiled — every name a certificate was ever issued for, including ones that
 * were never added to this account. And a certificate you do not recognise is
 * the earliest external sign that somebody else can obtain one for your domain.
 */
export function CertificateLog({
  log,
  watched,
}: {
  log: Log;
  watched: string;
}) {
  const undiscovered = log.hostnames.filter((h) => h !== watched);

  // Never read: every "none" below would be a claim nobody checked.
  if (log.checked_at === null) {
    return (
      <div className="flex flex-col gap-1.5">
        <Tag scheme="neutral">Not checked yet</Tag>
        <p className="text-xs text-fg-muted">
          The public certificate logs have not been read for {watched} yet, so
          its other hostnames are unknown — not absent. They are read when a
          domain is added and again with each scheduled scan; the free log
          services are sometimes down, in which case the next scan retries.
        </p>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <p className="text-[11px] text-fg-subtle">
        Logs last read {relativeTime(log.checked_at)}.
      </p>
      {undiscovered.length > 0 ? (
        <div className="flex flex-col gap-2">
          <p className="text-xs text-fg-muted">
            {undiscovered.length} other{" "}
            {undiscovered.length === 1 ? "hostname has" : "hostnames have"} had
            a certificate issued for {watched}. None of them were added here —
            the logs are public, so this is what anyone can enumerate.
          </p>
          <div className="flex flex-wrap gap-1.5">
            {undiscovered.map((host) => (
              <Tag key={host} scheme="neutral">
                {host}
              </Tag>
            ))}
          </div>
        </div>
      ) : (
        <p className="text-xs text-fg-muted">
          No other hostnames appeared in the logs for this domain.
        </p>
      )}

      {log.certificates.length > 0 ? (
        <div className="overflow-x-auto">
          <div className="flex min-w-[620px] flex-col">
            <div className="grid grid-cols-[110px_190px_minmax(0,1fr)_120px] gap-4 border-b border-divider pb-2 text-[10px] font-medium tracking-widest text-fg-subtle">
              <span>ISSUED</span>
              <span>BY</span>
              <span>FOR</span>
              <span className="text-right">FIRST SEEN</span>
            </div>
            {log.certificates.map((cert) => (
              <div
                key={cert.fingerprint}
                className="grid grid-cols-[110px_190px_minmax(0,1fr)_120px] items-start gap-4 border-b border-divider py-3 last:border-b-0"
              >
                <span className="font-mono text-xs text-fg-muted">
                  {cert.not_before ? formatDate(cert.not_before) : "—"}
                </span>
                <span className="truncate text-xs text-fg-muted">
                  {cert.issuer || "—"}
                </span>
                <span className="font-mono text-xs break-all text-fg">
                  {cert.dns_names.join(", ")}
                </span>
                <span className="text-right text-[11px] text-fg-subtle">
                  {relativeTime(cert.first_seen)}
                </span>
              </div>
            ))}
          </div>
        </div>
      ) : (
        <p className="text-[13px] text-fg-muted">
          The logs held no certificates for this domain when they were last
          read.
        </p>
      )}
    </div>
  );
}
