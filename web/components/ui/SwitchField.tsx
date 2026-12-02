/** Mirrors the SDS `Switch Field` component set. */
export function SwitchField({
  label,
  description,
  checked,
  onChange,
  defaultChecked,
}: {
  label: string;
  description?: string;
  /** Supply with onChange for a controlled switch; otherwise use defaultChecked. */
  checked?: boolean;
  onChange?: (checked: boolean) => void;
  defaultChecked?: boolean;
}) {
  return (
    <label className="flex items-start gap-3">
      <input
        type="checkbox"
        checked={checked}
        defaultChecked={defaultChecked}
        onChange={onChange ? (e) => onChange(e.target.checked) : undefined}
        className="peer sr-only"
      />
      <span
        aria-hidden
        className="mt-0.5 h-5 w-9 shrink-0 rounded-full bg-line transition peer-checked:bg-brand after:block after:h-4 after:w-4 after:translate-x-0.5 after:translate-y-0.5 after:rounded-full after:bg-white after:transition peer-checked:after:translate-x-4.5"
      />
      <span className="flex flex-col gap-0.5">
        <span className="text-[13px] font-medium text-fg">{label}</span>
        {description ? (
          <span className="text-xs text-fg-muted">{description}</span>
        ) : null}
      </span>
    </label>
  );
}
