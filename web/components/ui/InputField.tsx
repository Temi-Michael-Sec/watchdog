/** Mirrors the SDS `Input Field` component set, including its Error state. */
export function InputField({
  label,
  name,
  value,
  onChange,
  onBlur,
  defaultValue,
  description,
  error,
  type = "text",
  placeholder,
  autoComplete,
  disabled,
}: {
  label: string;
  name?: string;
  /** Supply with onChange for a controlled field; otherwise use defaultValue. */
  value?: string;
  onChange?: (value: string) => void;
  onBlur?: () => void;
  defaultValue?: string;
  description?: string;
  error?: string;
  type?: string;
  placeholder?: string;
  autoComplete?: string;
  disabled?: boolean;
}) {
  const describedBy = error
    ? `${name}-error`
    : description
      ? `${name}-description`
      : undefined;

  return (
    <label className="flex flex-col gap-1.5">
      <span className="text-[13px] font-medium text-fg">{label}</span>
      <input
        name={name}
        type={type}
        value={value}
        defaultValue={defaultValue}
        onChange={onChange ? (e) => onChange(e.target.value) : undefined}
        onBlur={onBlur}
        placeholder={placeholder}
        autoComplete={autoComplete}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        className={`h-9 rounded-control border bg-surface px-3 text-sm text-fg outline-none transition placeholder:text-fg-subtle disabled:cursor-not-allowed disabled:opacity-60 ${
          error ? "border-danger focus:border-danger" : "border-line focus:border-brand"
        }`}
      />
      {error ? (
        <span id={`${name}-error`} className="text-xs text-danger">
          {error}
        </span>
      ) : description ? (
        <span id={`${name}-description`} className="text-xs text-fg-muted">
          {description}
        </span>
      ) : null}
    </label>
  );
}
