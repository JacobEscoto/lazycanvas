export type ToastKind = "success" | "error" | "info";

export interface ToastItem {
  id: number;
  kind: ToastKind;
  message: string;
}

const MAX_TOASTS = 4;
let nextId = 1;

export const toasts = $state<ToastItem[]>([]);

export function dismissToast(id: number) {
  const idx = toasts.findIndex((t) => t.id === id);
  if (idx !== -1) toasts.splice(idx, 1);
}

function push(kind: ToastKind, message: string, durationMs: number) {
  const id = nextId++;
  if (toasts.length >= MAX_TOASTS) toasts.shift();
  toasts.push({ id, kind, message });

  if (durationMs > 0) {
    setTimeout(() => dismissToast(id), durationMs);
  }
}

export const toast = {
  success: (message: string, durationMs = 3500) =>
    push("success", message, durationMs),
  error: (message: string, durationMs = 5500) =>
    push("error", message, durationMs),
  info: (message: string, durationMs = 3500) =>
    push("info", message, durationMs),
};
