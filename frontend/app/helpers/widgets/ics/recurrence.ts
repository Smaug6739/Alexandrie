import type ICAL from 'ical.js';

const MAX_ITERATIONS = 20_000;
const MAX_OCCURRENCES = 1_000;

export interface EventOccurrence {
  item: ICAL.Event;
  start: ICAL.Time;
  end: ICAL.Time;
}

export function getRecurrenceHorizon(now: Date): Date {
  return new Date(Date.UTC(now.getUTCFullYear() + 2, 0, 1));
}

export function isCancelled(component: ICAL.Component): boolean {
  return String(component.getFirstPropertyValue('status') ?? '').toUpperCase() === 'CANCELLED';
}

export function expandOccurrences(event: ICAL.Event, horizon: Date): EventOccurrence[] {
  if (!event.isRecurring()) return [{ item: event, start: event.startDate, end: event.endDate }];

  const horizonTime = horizon.getTime() / 1000;
  const occurrences: EventOccurrence[] = [];
  const iterator = event.iterator();

  for (let iteration = 0; iteration < MAX_ITERATIONS; iteration++) {
    const next = iterator.next();
    if (!next || next.toUnixTime() >= horizonTime) break;
    const { item, startDate, endDate } = event.getOccurrenceDetails(next);
    if (!isCancelled(item.component)) occurrences.push({ item, start: startDate, end: endDate });
  }
  return occurrences.slice(-MAX_OCCURRENCES);
}
