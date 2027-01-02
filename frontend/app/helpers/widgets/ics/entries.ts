import { toDateKey } from '../calendar';
import { parseInterval, type Interval } from './interval';
import type { CalendarSource, ImportedEvent } from './types';

export interface CalendarEntry extends Interval {
  key: string;
  event: ImportedEvent;
  sourceName: string;
}

export interface DayPosition {
  startsToday: boolean;
  endsToday: boolean;
}

function startOfDay(date: Date, offset = 0): Date {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate() + offset);
}

function getLastDay({ start, end }: Interval): Date {
  return startOfDay(end > start ? new Date(end.getTime() - 1) : start);
}

export function getEntries(sources: CalendarSource[]): CalendarEntry[] {
  const entries = new Map<string, CalendarEntry>();
  for (const source of sources) {
    for (const event of source.events) {
      for (const occurrence of event.occurrences) {
        const interval = parseInterval(occurrence);
        const key = JSON.stringify([event.uid, event.title, event.location, occurrence]);
        if (interval && !entries.has(key)) entries.set(key, { ...interval, key, event, sourceName: source.name });
      }
    }
  }
  return [...entries.values()].sort((a, b) => a.start.getTime() - b.start.getTime());
}

export function groupEntriesByDay(entries: CalendarEntry[], firstDay: Date, lastDay: Date): Map<string, CalendarEntry[]> {
  const days = new Map<string, CalendarEntry[]>();
  for (const entry of entries) {
    const entryEnd = getLastDay(entry);
    const limit = entryEnd < lastDay ? entryEnd : lastDay;
    for (let day = startOfDay(entry.start < firstDay ? firstDay : entry.start); day <= limit; day = startOfDay(day, 1)) {
      const key = toDateKey(day);
      days.set(key, [...(days.get(key) ?? []), entry]);
    }
  }
  return days;
}

export function getStartTime(entry: CalendarEntry, dayKey: string): string {
  if (!getDayPosition(entry, dayKey).startsToday) return '';
  return [entry.start.getHours(), entry.start.getMinutes()].map(value => String(value).padStart(2, '0')).join(':');
}

export function getDayPosition(entry: CalendarEntry, dayKey: string): DayPosition {
  return {
    startsToday: !entry.allDay && toDateKey(entry.start) === dayKey,
    endsToday: !entry.allDay && toDateKey(getLastDay(entry)) === dayKey,
  };
}
