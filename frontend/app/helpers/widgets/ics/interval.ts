import type ICAL from 'ical.js';
import { isKnownTimeZone, zonedTimeToUtc } from './timezone';

const ZONED_LENGTH = 'YYYY-MM-DDTHH:mm'.length;
const INTERVAL_RE = /^(\d{4}-\d{2}-\d{2})(T\d{2}:\d{2}Z?)?\/(\d{4}-\d{2}-\d{2})(T\d{2}:\d{2}Z?)?$/;

export interface Interval {
  start: Date;
  end: Date;
  allDay: boolean;
}

function formatTime(time: ICAL.Time, timeZone: string): string {
  const wallTime = time.toString().slice(0, ZONED_LENGTH);
  if (time.zone && time.zone.tzid !== 'floating') return `${new Date(time.toUnixTime() * 1000).toISOString().slice(0, ZONED_LENGTH)}Z`;
  if (!timeZone || !isKnownTimeZone(timeZone)) return wallTime;
  return `${zonedTimeToUtc(Date.parse(`${wallTime}Z`), timeZone)
    .toISOString()
    .slice(0, ZONED_LENGTH)}Z`;
}

export function formatInterval(start: ICAL.Time, end: ICAL.Time, timeZone: string): string {
  const lastTime = end.compare(start) < 0 ? start.clone() : end.clone();
  if (!start.isDate) return `${formatTime(start, timeZone)}/${formatTime(lastTime, timeZone)}`;
  lastTime.isDate = true;
  if (lastTime.compare(start) <= 0) lastTime.adjust(1, 0, 0, 0);
  return `${start.toString()}/${lastTime.toString()}`;
}

export function parseInterval(value: string): Interval | null {
  const match = value.match(INTERVAL_RE);
  if (!match) return null;
  const allDay = !match[2];
  const start = new Date(`${match[1]}${match[2] ?? 'T00:00'}`);
  const end = new Date(`${match[3]}${match[4] ?? 'T00:00'}`);
  return Number.isNaN(start.getTime()) || Number.isNaN(end.getTime()) ? null : { start, end, allDay };
}
