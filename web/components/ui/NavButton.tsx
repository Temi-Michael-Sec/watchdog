import Link from "next/link";

/** Mirrors the SDS `Navigation Button` component set, Direction=Row. */
export function NavButton({
  label,
  href,
  active = false,
}: {
  label: string;
  href: string;
  active?: boolean;
}) {
  return (
    <Link
      href={href}
      className={`block rounded-control px-3 py-2 text-[13px] transition ${
        active
          ? "bg-inset font-medium text-fg"
          : "text-fg-muted hover:bg-inset hover:text-fg"
      }`}
    >
      {label}
    </Link>
  );
}
