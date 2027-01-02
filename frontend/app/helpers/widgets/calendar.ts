import { parseSources } from './ics/sources';
import type { CalendarSource } from './ics/types';
import { toRecord, toRecords, toText } from './parsing';
import type { WidgetData } from './types';

const DATE_KEY_RE = /^\d{4}-\d{2}-\d{2}$/;
const DAYS_IN_GRID = 42;

export interface CalendarEvent {
  date: string;
  time: string;
  title: string;
}

export interface CalendarData extends WidgetData {
  events: CalendarEvent[];
  sources?: CalendarSource[];
}

export function parseCalendarData(raw: unknown): CalendarData {
  const data = toRecord(raw);
  const sources = parseSources(data.sources);
  return {
    title: toText(data.title),
    events: toRecords(data.events)
      .map(event => ({ date: toText(event.date), time: toText(event.time), title: toText(event.title) }))
      .filter(event => DATE_KEY_RE.test(event.date)),
    ...(sources.length && { sources }),
  };
}

export function toDateKey(date: Date): string {
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${date.getFullYear()}-${month}-${day}`;
}

export function getMonthDays(year: number, month: number): Date[] {
  const mondayOffset = (new Date(year, month, 1).getDay() + 6) % 7;
  return Array.from({ length: DAYS_IN_GRID }, (_, index) => new Date(year, month, index + 1 - mondayOffset));
}

export function sortEvents(events: CalendarEvent[]): CalendarEvent[] {
  return [...events].sort((a, b) => `${a.date} ${a.time}`.localeCompare(`${b.date} ${b.time}`));
}
