"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { deleteDomain, rescanDomain } from "@/lib/actions";
import { Button } from "./ui/Button";
import { Modal } from "./ui/Modal";
import { useToast } from "./ui/Toast";

export function DomainActions({ host }: { host: string }) {
  const notify = useToast();
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [deleting, setDeleting] = useState(false);

  function rescan() {
    startTransition(async () => {
      const result = await rescanDomain(host);
      notify({
        scheme: result.ok ? "positive" : "danger",
        title: result.ok ? `${host} rescanned` : "Rescan failed",
        body: result.ok
          ? "Certificate, registration and headers are current."
          : result.message,
      });
    });
  }

  function remove() {
    setDeleting(false);
    startTransition(async () => {
      const result = await deleteDomain(host);
      if (!result.ok) {
        notify({ scheme: "danger", title: "Delete failed", body: result.message });
        return;
      }
      notify({
        scheme: "danger",
        title: `${host} removed`,
        body: "Its scan history has been deleted too.",
      });
      router.push("/domains");
    });
  }

  return (
    <>
      <div className="flex gap-3">
        <Button variant="neutral" onClick={rescan} disabled={pending}>
          {pending ? "Working…" : "Rescan"}
        </Button>
        <Button variant="subtle" onClick={() => setDeleting(true)} disabled={pending}>
          Delete
        </Button>
      </div>

      <Modal
        open={deleting}
        onClose={() => setDeleting(false)}
        title={`Delete ${host}?`}
        description="This removes the domain and its entire scan history. It cannot be undone, and any alerts configured for it stop immediately."
        footer={
          <>
            <Button variant="subtle" onClick={() => setDeleting(false)}>
              Keep it
            </Button>
            <Button variant="danger" onClick={remove}>
              Delete domain
            </Button>
          </>
        }
      />
    </>
  );
}
