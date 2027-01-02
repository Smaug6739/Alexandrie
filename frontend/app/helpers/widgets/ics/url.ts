export function normalizeCalendarUrl(input: string): string | null {
  try {
    const url = new URL(input.trim().replace(/^webcals?:\/\//i, 'https://'));
    return url.protocol === 'https:' || url.protocol === 'http:' ? url.href : null;
  } catch {
    return null;
  }
}
