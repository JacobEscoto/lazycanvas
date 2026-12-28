export function formatError(err: unknown, prefix: string): string {
  const message = err instanceof Error ? err.message : String(err);
  const lower = message.toLowerCase();
  if (
    lower.includes("401") ||
    lower.includes("unauthorized") ||
    lower.includes("invalid token") ||
    lower.includes("access token")
  ) {
    return "Invalid or expired Canvas token. Open configuration and update your access token.";
  }
  return `${prefix}: ${message}`;
}
