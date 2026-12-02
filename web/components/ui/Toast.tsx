"use client";

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import type { Scheme } from "@/lib/types";

interface Toast {
  id: number;
  title: string;
  body?: string;
  scheme: Scheme;
}

type Notify = (toast: Omit<Toast, "id">) => void;

const ToastContext = createContext<Notify | null>(null);

const DISMISS_AFTER = 6000;

const ACCENT: Record<Scheme, string> = {
  positive: "border-l-positive",
  warning: "border-l-warning",
  danger: "border-l-danger",
  neutral: "border-l-line",
  brand: "border-l-brand",
};

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const nextId = useRef(0);
  const timers = useRef(new Map<number, ReturnType<typeof setTimeout>>());

  const clearTimer = useCallback((id: number) => {
    const timer = timers.current.get(id);
    if (timer) clearTimeout(timer);
    timers.current.delete(id);
  }, []);

  const dismiss = useCallback(
    (id: number) => {
      clearTimer(id);
      setToasts((current) => current.filter((t) => t.id !== id));
    },
    [clearTimer]
  );

  // Restarting the clock is what makes hover-to-pause work: the countdown is
  // owned per toast rather than started once at creation.
  const scheduleDismiss = useCallback(
    (id: number, scheme: Scheme) => {
      clearTimer(id);
      // Failures stay until dismissed. A confirmation can afford to disappear
      // unread; something that went wrong cannot.
      if (scheme === "danger") return;
      timers.current.set(id, setTimeout(() => dismiss(id), DISMISS_AFTER));
    },
    [clearTimer, dismiss]
  );

  const notify = useCallback<Notify>(
    (toast) => {
      const id = nextId.current++;
      setToasts((current) => [...current, { ...toast, id }]);
      scheduleDismiss(id, toast.scheme);
    },
    [scheduleDismiss]
  );

  const value = useMemo(() => notify, [notify]);

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        // polite, not assertive: these confirm actions the user just took, so
        // they must not interrupt whatever a screen reader is already saying.
        aria-live="polite"
        className="pointer-events-none fixed bottom-6 right-6 z-50 flex w-[min(92vw,380px)] flex-col gap-2"
      >
        {toasts.map((toast) => (
          <div
            key={toast.id}
            // A toast must not disappear out from under someone who is
            // reading it, or tabbing towards its dismiss button.
            onMouseEnter={() => clearTimer(toast.id)}
            onMouseLeave={() => scheduleDismiss(toast.id, toast.scheme)}
            onFocusCapture={() => clearTimer(toast.id)}
            onBlurCapture={() => scheduleDismiss(toast.id, toast.scheme)}
            className={`pointer-events-auto flex items-start justify-between gap-3 rounded-card border border-line border-l-2 bg-surface px-4 py-3 shadow-lg ${ACCENT[toast.scheme]}`}
          >
            <div className="flex flex-col gap-0.5">
              <span className="text-[13px] font-medium text-fg">{toast.title}</span>
              {toast.body ? (
                <span className="text-xs text-fg-muted">{toast.body}</span>
              ) : null}
            </div>
            <button
              type="button"
              onClick={() => dismiss(toast.id)}
              aria-label="Dismiss notification"
              className="-mr-1 -mt-1 rounded-control px-1.5 py-0.5 text-fg-subtle transition hover:bg-inset hover:text-fg"
            >
              ×
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}

export function useToast(): Notify {
  const notify = useContext(ToastContext);
  if (!notify) {
    throw new Error("useToast must be used inside <ToastProvider>");
  }
  return notify;
}
