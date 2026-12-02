"use client";

import { useEffect, useRef, type ReactNode } from "react";

/**
 * Built on the native <dialog> element rather than a div with a high z-index.
 *
 * That gets focus trapping, Escape to close, inertness of the page behind, and
 * top-layer stacking from the platform instead of from us — all the parts of a
 * modal that are easy to get subtly wrong.
 */
export function Modal({
  open,
  onClose,
  title,
  description,
  children,
  footer,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  description?: string;
  children?: ReactNode;
  footer?: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) dialog.showModal();
    if (!open && dialog.open) dialog.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      // Fires on Escape and on form method="dialog" — keeps React state in
      // sync when the platform closes the dialog without us asking.
      onClose={onClose}
      onClick={(event) => {
        // The dialog element fills the viewport, so a click landing on the
        // element itself rather than its content is a backdrop click.
        if (event.target === ref.current) onClose();
      }}
      aria-labelledby="modal-title"
      // m-auto is load-bearing: a native <dialog> centres itself with
      // `margin: auto`, and Tailwind's preflight resets that to 0.
      className="m-auto w-[min(92vw,460px)] rounded-panel border border-line bg-surface p-0 text-fg backdrop:bg-black/40"
    >
      <div className="flex flex-col gap-4 p-6">
        <div className="flex flex-col gap-1.5">
          <h2 id="modal-title" className="text-base font-semibold text-fg">
            {title}
          </h2>
          {description ? (
            <p className="text-[13px] text-fg-muted">{description}</p>
          ) : null}
        </div>

        {children}

        {footer ? <div className="flex justify-end gap-3 pt-1">{footer}</div> : null}
      </div>
    </dialog>
  );
}
