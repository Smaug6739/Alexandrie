import ICAL from 'ical.js';
import { CalendarError } from './errors';
import { formatInterval } from './interval';
import { expandOccurrences, getRecurrenceHorizon, isCancelled, type EventOccurrence } from './recurrence';
import type { ImportedEvent, ParsedCalendar } from './types';

const MAX_TOTAL_OCCURRENCES = 10_000;
const MAX_DESCRIPTION_LENGTH = 2_000;

interface EventGroup {
  uid: string;
  masters: ICAL.Component[];
  exceptions: ICAL.Component[];
}

function readCalendars(content: string): ICAL.Component[] {
  try {
    const parsed = ICAL.parse(content.replace(/^\uFEFF/, '').trim());
    const roots = (typeof parsed[0] === 'string' ? [parsed] : parsed) as unknown[][];
    const calendars = roots.map(root => new ICAL.Component(root)).filter(component => component.name === 'vcalendar');
    if (calendars.length) return calendars;
  } catch {
    throw new CalendarError('invalid');
  }
  throw new CalendarError('invalid');
}

function readText(component: ICAL.Component, property: string): string {
  return String(component.getFirstPropertyValue(property) ?? '').trim();
}

function readUid(component: ICAL.Component): string {
  return readText(component, 'uid') || `${readText(component, 'summary')}|${component.getFirstProperty('dtstart')?.toICALString() ?? ''}`;
}

function groupByUid(components: ICAL.Component[]): EventGroup[] {
  const groups = new Map<string, EventGroup>();
  for (const component of components) {
    const uid = readUid(component);
    const group = groups.get(uid) ?? { uid, masters: [], exceptions: [] };
    (component.hasProperty('recurrence-id') ? group.exceptions : group.masters).push(component);
    groups.set(uid, group);
  }
  return [...groups.values()];
}

function toImportedEvent(uid: string, { item, start, end }: EventOccurrence): ImportedEvent {
  if (!start || !end) throw new CalendarError('invalid');
  const timeZone = item.component.getFirstProperty('dtstart')?.getFirstParameter('tzid') ?? '';
  return {
    uid,
    title: readText(item.component, 'summary'),
    location: readText(item.component, 'location'),
    description: readText(item.component, 'description').slice(0, MAX_DESCRIPTION_LENGTH),
    occurrences: [formatInterval(start, end, timeZone)],
  };
}

function mergeOccurrences(events: ImportedEvent[]): ImportedEvent[] {
  const series = new Map<string, ImportedEvent>();
  for (const event of events) {
    const key = JSON.stringify([event.uid, event.title, event.location, event.description]);
    const existing = series.get(key);
    if (existing) existing.occurrences.push(...event.occurrences);
    else series.set(key, event);
  }
  return [...series.values()].map(event => ({ ...event, occurrences: [...new Set(event.occurrences)].sort() }));
}

export function parseCalendar(content: string, now = new Date()): ParsedCalendar {
  const calendars = readCalendars(content);
  const horizon = getRecurrenceHorizon(now);
  const events: ImportedEvent[] = [];
  const cancelledUids: string[] = [];
  const skipped: string[] = [];

  function collect(component: ICAL.Component, uid: string, exceptions: ICAL.Component[]) {
    try {
      const event = new ICAL.Event(component, { exceptions });
      events.push(...expandOccurrences(event, horizon).map(occurrence => toImportedEvent(uid, occurrence)));
    } catch {
      skipped.push(readText(component, 'summary') || uid);
    }
    if (events.length > MAX_TOTAL_OCCURRENCES) throw new CalendarError('tooLarge');
  }

  for (const calendar of calendars) {
    const cancelsEverything = readText(calendar, 'method').toUpperCase() === 'CANCEL';
    for (const { uid, masters, exceptions } of groupByUid(calendar.getAllSubcomponents('vevent'))) {
      const activeMasters = cancelsEverything ? [] : masters.filter(master => !isCancelled(master));
      activeMasters.forEach(master => collect(master, uid, exceptions));
      if (masters.length && !activeMasters.length) cancelledUids.push(uid);
      if (masters.length || cancelsEverything) continue;
      exceptions.filter(exception => !isCancelled(exception)).forEach(exception => collect(exception, `${uid}#${readText(exception, 'recurrence-id')}`, []));
    }
  }

  return {
    name: calendars.map(calendar => readText(calendar, 'x-wr-calname')).find(Boolean) ?? '',
    events: mergeOccurrences(events).sort((a, b) => (a.occurrences[0] ?? '').localeCompare(b.occurrences[0] ?? '')),
    cancelledUids,
    skipped,
  };
}
