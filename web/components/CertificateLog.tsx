import { Tag } from "./ui/Tag";
import { groupIssuances, relativeTime } from "@/lib/present";
import { CertificateGroups } from "./CertificateGroups";
import { HostnameList } from "./HostnameList";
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
          <HostnameList hostnames={undiscovered} />
        </div>
      ) : (
        <p className="text-xs text-fg-muted">
          No other hostnames appeared in the logs for this domain.
        </p>
      )}

      {log.certificates.length > 0 ? (
        <CertificateGroups groups={groupIssuances(log.certificates)} />
      ) : (
        <p className="text-[13px] text-fg-muted">
          The logs held no certificates for this domain when they were last
          read.
        </p>
      )}
    </div>
  );
}
