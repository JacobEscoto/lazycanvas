import en from "./en.ts";
import es from "./es.ts";

export type Locale = "en" | "es";
export type Dictionary = typeof en;

export const SUPPORTED_LOCALES: Locale[] = ["en", "es"];
export const translations: Record<Locale, Dictionary> = { en, es };

const STORAGE_KEY = "lazycanvas-language";

function isLocale(value: string | null): value is Locale {
  return value === "en" || value === "es";
}

function initialLocale(): Locale {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (isLocale(stored)) return stored;
  } catch {
    // Ignore unavailable localStorage.
  }
  return navigator.language?.toLowerCase().startsWith("es") ? "es" : "en";
}

let currentLocale = $state<Locale>(initialLocale());

export function getLocale(): Locale {
  return currentLocale;
}

export function setLocale(next: Locale): void {
  if (!SUPPORTED_LOCALES.includes(next)) return;
  currentLocale = next;
  try {
    localStorage.setItem(STORAGE_KEY, next);
  } catch {
    // Ignore unavailable localStorage.
  }
  if (typeof document !== "undefined") {
    document.documentElement.lang = next;
  }
}

export function interpolate(
  template: string,
  params: Record<string, string | number> = {},
): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) =>
    params[key] != null ? String(params[key]) : match,
  );
}
