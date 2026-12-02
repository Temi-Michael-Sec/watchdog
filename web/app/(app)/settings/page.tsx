import { ApiNotice } from "@/components/ApiNotice";
import { PlanLimits } from "@/components/PlanLimits";
import { Button } from "@/components/ui/Button";
import { InputField } from "@/components/ui/InputField";
import { SwitchField } from "@/components/ui/SwitchField";
import { getLimits } from "@/lib/data";

export const dynamic = "force-dynamic";

export default async function SettingsPage() {
  const { data: limits, error } = await getLimits();

  return (
    <>
      <header className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold text-fg">Settings</h1>
        <p className="text-[13px] text-fg-muted">
          Where alerts go, and when they fire.
        </p>
      </header>

      <ApiNotice error={error} />
      {limits ? <PlanLimits data={limits} /> : null}

      <section className="flex w-[720px] flex-col gap-5 rounded-card border border-line bg-surface p-[22px]">
        <h2 className="text-sm font-semibold text-fg">Alerts</h2>
        <InputField
          label="Alert email"
          type="email"
          defaultValue="you@example.com"
          description="Delivered via Resend."
        />
        <InputField
          label="Webhook URL (optional)"
          defaultValue="https://hooks.example.com/watchdog"
        />
        <div className="flex flex-col gap-3.5">
          <SwitchField
            label="30 and 14 days out"
            description="Early warning, while renewal is still routine."
            defaultChecked
          />
          <SwitchField
            label="7 days out"
            description="Escalation — someone needs to own it by now."
            defaultChecked
          />
          <SwitchField
            label="1 day out"
            description="Last call before the browser starts showing a warning."
            defaultChecked
          />
        </div>
      </section>

      <section className="flex w-[720px] flex-col gap-5 rounded-card border border-line bg-surface p-[22px]">
        <h2 className="text-sm font-semibold text-fg">Scanning</h2>
        <InputField
          label="Daily scan time"
          defaultValue="02:00 UTC"
          description="One full pass across every domain."
        />
        <SwitchField
          label="Retry domains with no RDAP coverage"
          description="Some ccTLDs, .ng among them, often return nothing. Expiry stays “unknown” rather than guessed."
        />
      </section>

      <section className="flex w-[720px] flex-col gap-4 rounded-card border border-line bg-surface p-[22px]">
        <h2 className="text-sm font-semibold text-fg">Danger zone</h2>
        <p className="text-xs text-fg-muted">
          Removes every domain and its scan history. This cannot be undone.
        </p>
        <div>
          <Button variant="danger">Delete all domains</Button>
        </div>
      </section>
    </>
  );
}
