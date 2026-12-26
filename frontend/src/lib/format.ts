const LOCALE = 'en';

export function count(value: number, singular: string, plural = `${singular}s`): string {
  return `${value.toLocaleString(LOCALE)} ${value === 1 ? singular : plural}`;
}

export function dateTime(iso: string): string {
  return new Date(iso).toLocaleString(LOCALE, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' });
}

export function time(iso: string): string {
  return new Date(iso).toLocaleTimeString(LOCALE, { hour: 'numeric', minute: '2-digit' });
}

/** Names a day the way a person would: today, yesterday, or the date. */
export function day(iso: string, now = new Date()): string {
  const date = new Date(iso);
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (date.toDateString() === now.toDateString()) return 'Today';
  if (date.toDateString() === yesterday.toDateString()) return 'Yesterday';
  const year = date.getFullYear() === now.getFullYear() ? undefined : 'numeric';
  return date.toLocaleDateString(LOCALE, { month: 'long', day: 'numeric', year });
}

export function duration(startISO: string, endISO: string): string {
  const seconds = Math.round((Date.parse(endISO) - Date.parse(startISO)) / 1000);
  if (seconds < 1) return 'under 1 s';
  if (seconds < 60) return `${seconds} s`;
  const minutes = Math.floor(seconds / 60);
  return `${minutes} min ${seconds % 60} s`;
}

/**
 * Wails rejects with a string, JavaScript with an Error. The engine starts
 * some messages with a category that repeats what follows.
 */
export function errorText(error: unknown): string {
  const text = (error instanceof Error ? error.message : String(error)).replace(/^invalid input: /, '');
  return text.charAt(0).toUpperCase() + text.slice(1);
}
