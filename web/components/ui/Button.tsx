import Link from "next/link";
import type { ReactNode } from "react";

/** Mirrors the SDS `Button` component set: Variant × State × Size. */
export type ButtonVariant = "primary" | "neutral" | "subtle" | "danger";

const VARIANTS: Record<ButtonVariant, string> = {
  primary: "bg-brand text-on-brand hover:brightness-95",
  neutral: "bg-surface text-fg border border-line hover:bg-inset",
  subtle: "bg-transparent text-fg-muted hover:bg-inset",
  danger: "bg-danger text-white hover:brightness-95",
};

const SIZES = {
  /** Matches the h-11 of a prominent input, so the two line up. */
  large: "h-11 px-5 text-sm",
  medium: "h-9 px-4 text-sm",
  small: "h-8 px-3 text-[13px]",
};

interface ButtonStyle {
  variant?: ButtonVariant;
  size?: keyof typeof SIZES;
  full?: boolean;
}

interface ButtonProps extends ButtonStyle {
  children: ReactNode;
  onClick?: () => void;
  disabled?: boolean;
  /** "submit" so a button inside a form actually submits it. */
  type?: "button" | "submit";
}

function classes({ variant = "primary", size = "medium", full }: ButtonStyle) {
  return `inline-flex items-center justify-center rounded-control font-medium transition ${
    VARIANTS[variant]
  } ${SIZES[size]} ${full ? "w-full" : ""}`;
}

export function Button({
  children,
  onClick,
  disabled,
  type = "button",
  ...style
}: ButtonProps) {
  return (
    <button
      type={type}
      onClick={onClick}
      disabled={disabled}
      className={`${classes(style)} disabled:cursor-not-allowed disabled:opacity-50`}
    >
      {children}
    </button>
  );
}

/** Same styling, rendered as an anchor — a button inside a link is invalid HTML. */
export function ButtonLink({
  children,
  href,
  ...style
}: ButtonStyle & { children: ReactNode; href: string }) {
  return (
    <Link href={href} className={classes(style)}>
      {children}
    </Link>
  );
}
