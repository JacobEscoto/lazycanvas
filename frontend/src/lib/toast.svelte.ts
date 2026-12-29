export type ToastKind = "success" | "error" | "info";

export interface ToastAction {
  label: string;
  onClick: () => void;
}

export interface ToastItem {
  id: number;
  kind: ToastKind;
  message: string;
  action?: ToastAction;
}

const MAX_TOASTS = 4;
let nextId = 1;

export const toasts = $state<ToastItem[]>([]);

export function dismissToast(id: number) {
  const idx = toasts.findIndex((t) => t.id === id);
  if (idx !== -1) toasts.splice(idx, 1);
}

function push(
  kind: ToastKind,
  message: string,
  durationMs: number,
  action?: ToastAction,
) {
  const id = nextId++;
  if (toasts.length >= MAX_TOASTS) toasts.shift();
  toasts.push({ id, kind, message, action });

  if (durationMs > 0) {
    setTimeout(() => dismissToast(id), durationMs);
  }
}

export const toast = {
  success: (message: string, durationMs = 3500, action?: ToastAction) =>
    push("success", message, durationMs, action),
  error: (message: string, durationMs = 5500, action?: ToastAction) =>
    push("error", message, durationMs, action),
  info: (message: string, durationMs = 3500, action?: ToastAction) =>
    push("info", message, durationMs, action),
};
