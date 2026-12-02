/**
 * Explains why the page is empty.
 *
 * There is no sample data any more, so an empty dashboard is either a
 * misconfiguration or an unreachable API. Both are worth saying out loud;
 * neither should be papered over with figures that look current.
 */
export function ApiNotice({ error }: { error?: string }) {
  if (!error) return null;

  return (
    <div className="rounded-card border border-danger/30 bg-danger-tint px-5 py-3">
      <p className="text-[13px] font-medium text-danger">
        Could not reach the scanner API
      </p>
      <p className="mt-0.5 text-xs text-danger/80">{error}</p>
    </div>
  );
}
