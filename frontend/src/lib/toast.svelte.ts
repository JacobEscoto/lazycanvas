import { toast as sonnerToast, type ExternalToast } from "svelte-sonner";

export type ToastKind = "success" | "error" | "info";

export interface ToastAction {
  label: string;
  onClick: () => void;
}

function toOptions(durationMs: number, action?: ToastAction): ExternalToast {
  return {
    duration: durationMs === 0 ? Number.POSITIVE_INFINITY : durationMs,
    ...(action ? { action: { label: action.label, onClick: action.onClick } } : {}),
  };
}

export const toast = {
  success: (message: string, durationMs = 3500, action?: ToastAction) =>
    sonnerToast.success(message, toOptions(durationMs, action)),
  error: (message: string, durationMs = 5500, action?: ToastAction) =>
    sonnerToast.error(message, toOptions(durationMs, action)),
  info: (message: string, durationMs = 3500, action?: ToastAction) =>
    sonnerToast.info(message, toOptions(durationMs, action)),
};
