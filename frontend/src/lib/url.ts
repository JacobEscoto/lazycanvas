import { Browser } from "@wailsio/runtime";

export function openExternalURL(rawURL: string) {
  try {
    const parsed = new URL(rawURL);
    if (parsed.protocol === "https:" || parsed.protocol === "http:") {
      Browser.OpenURL(parsed.toString());
    }
  } catch {
    // URL inválida, ignorar
  }
}
