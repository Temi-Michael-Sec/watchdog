"use client";

import { useState, useTransition } from "react";
import { rescanAll } from "@/lib/actions";
import { Button } from "./ui/Button";
import { Modal } from "./ui/Modal";
import { useToast } from "./ui/Toast";

export function RescanAllButton({ count }: { count: number }) {
  const notify = useToast();
  const [pending, startTransition] = useTransition();
  const [confirming, setConfirming] = useState(false);

  function run() {
    setConfirming(false);
    startTransition(async () => {
      const result = await rescanAll();
      notify({
        scheme: result.ok ? "positive" : "danger",
        title: result.ok ? "Rescan finished" : "Rescan failed",
        body: result.message,
      });
    });
  }

  return (
    <>
      <Button
        variant="neutral"
        onClick={() => setConfirming(true)}
        disabled={pending || count === 0}
      >
        {pending ? "Rescanning…" : "Rescan all"}
      </Button>

      <Modal
        open={confirming}
        onClose={() => setConfirming(false)}
        title={`Rescan ${count} domains?`}
        description="Each one is contacted immediately. This bypasses the six-hour floor that normally spaces scans out, so use it when you need an answer now rather than as a habit."
        footer={
          <>
            <Button variant="subtle" onClick={() => setConfirming(false)}>
              Cancel
            </Button>
            <Button onClick={run}>Rescan all</Button>
          </>
        }
      />
    </>
  );
}
