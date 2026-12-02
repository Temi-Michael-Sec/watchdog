"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { addDomain } from "@/lib/actions";
import { Button } from "./ui/Button";
import { InputField } from "./ui/InputField";
import { Modal } from "./ui/Modal";
import { SwitchField } from "./ui/SwitchField";
import { useToast } from "./ui/Toast";

export function AddDomainForm() {
  const notify = useToast();
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [host, setHost] = useState("gtbank.com");
  const [emailAlerts, setEmailAlerts] = useState(true);
  const [gradeHeaders, setGradeHeaders] = useState(true);
  const [confirming, setConfirming] = useState(false);

  const canSubmit = host.trim().length > 0;

  function confirm() {
    setConfirming(false);
    startTransition(async () => {
      const result = await addDomain(host.trim());
      if (!result.ok) {
        notify({
          scheme: "danger",
          title: "Could not add that domain",
          body: result.message,
        });
        return;
      }
      // The API normalises the host and scans before responding, so by the
      // time this runs there is already a result to look at.
      notify({
        scheme: "positive",
        title: `Added ${result.domain}`,
        body: "Scanned already — the result is on the dashboard.",
      });
      router.push("/domains");
    });
  }

  return (
    <>
      <section className="flex w-[620px] flex-col gap-5 rounded-card border border-line bg-surface p-6">
        <InputField
          label="Domain"
          value={host}
          onChange={setHost}
          description="Paste a full URL if it is easier — the scheme, path and port are stripped."
        />

        <div className="flex flex-col gap-4">
          <SwitchField
            label="Email me before anything expires"
            description="Alerts at 30, 14, 7 and 1 days before the deadline."
            checked={emailAlerts}
            onChange={setEmailAlerts}
          />
          <SwitchField
            label="Grade security headers"
            description="Adds an A–F rubric across six response headers."
            checked={gradeHeaders}
            onChange={setGradeHeaders}
          />
        </div>

        <div className="flex justify-end gap-3">
          <Button variant="subtle">Cancel</Button>
          <Button onClick={() => setConfirming(true)} disabled={!canSubmit || pending}>
            {pending ? "Scanning…" : "Add and scan now"}
          </Button>
        </div>
      </section>

      <Modal
        open={confirming}
        onClose={() => setConfirming(false)}
        title="Confirm the details"
        description="Watchdog will connect to this host immediately and record the result."
        footer={
          <>
            <Button variant="subtle" onClick={() => setConfirming(false)}>
              Back
            </Button>
            <Button onClick={confirm}>Add and scan</Button>
          </>
        }
      >
        <dl className="flex flex-col gap-2 rounded-card bg-canvas px-4 py-3 text-[13px]">
          <Detail term="Domain" value={host.trim()} />
          <Detail term="Checks" value="Certificate · Registration · Headers" />
          <Detail
            term="Email alerts"
            value={emailAlerts ? "30, 14, 7 and 1 days out" : "off"}
          />
          <Detail term="Header grading" value={gradeHeaders ? "on" : "off"} />
          <Detail term="First scan" value="immediately" />
        </dl>
      </Modal>
    </>
  );
}

function Detail({ term, value }: { term: string; value: string }) {
  return (
    <div className="flex justify-between gap-4">
      <dt className="text-fg-muted">{term}</dt>
      <dd className="truncate text-right text-fg">{value}</dd>
    </div>
  );
}
