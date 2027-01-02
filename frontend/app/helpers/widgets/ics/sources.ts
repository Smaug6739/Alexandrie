import { toRecord, toRecords, toText } from '../parsing';
import type { CalendarSource, CalendarSourceKind, ImportedEvent, ParsedCalendar } from './types';

interface SourceHolder {
  sources?: CalendarSource[];
}

function parseImportedEvent(raw: Record<string, unknown>): ImportedEvent {
  return {
    uid: toText(raw.uid),
    title: toText(raw.title),
    location: toText(raw.location),
    description: toText(raw.description),
    occurrences: Array.isArray(raw.occurrences) ? raw.occurrences.map(toText).filter(Boolean) : [],
  };
}

export function parseSources(raw: unknown): CalendarSource[] {
  return toRecords(raw)
    .map(toRecord)
    .filter(source => toText(source.id))
    .map(source => ({
      id: toText(source.id),
      kind: source.kind === 'url' ? 'url' : 'file',
      name: toText(source.name),
      updatedAt: toText(source.updatedAt),
      events: toRecords(source.events).map(parseImportedEvent),
    }));
}

export function createSource(kind: CalendarSourceKind, name: string, calendar: ParsedCalendar): CalendarSource {
  return {
    id: `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`,
    kind,
    name: calendar.name || name,
    updatedAt: new Date().toISOString(),
    events: calendar.events,
  };
}

export function findMatchingSource(sources: CalendarSource[], calendar: ParsedCalendar): CalendarSource | undefined {
  const uids = new Set([...calendar.events.map(event => event.uid), ...calendar.cancelledUids]);
  return sources.find(source => source.events.some(event => uids.has(event.uid)));
}

export function replaceEvents(source: CalendarSource, events: ImportedEvent[]): CalendarSource {
  if (JSON.stringify(source.events) === JSON.stringify(events)) return source;
  return { ...source, events, updatedAt: new Date().toISOString() };
}

export function mergeEvents(source: CalendarSource, calendar: ParsedCalendar): CalendarSource {
  const replacedUids = new Set([...calendar.events.map(event => event.uid), ...calendar.cancelledUids]);
  const events = [...source.events.filter(event => !replacedUids.has(event.uid)), ...calendar.events];
  return replaceEvents(
    source,
    events.sort((a, b) => (a.occurrences[0] ?? '').localeCompare(b.occurrences[0] ?? '')),
  );
}

export function saveSource<T extends SourceHolder>(data: T, source: CalendarSource): T {
  const sources = data.sources ?? [];
  const exists = sources.some(({ id }) => id === source.id);
  return { ...data, sources: exists ? sources.map(current => (current.id === source.id ? source : current)) : [...sources, source] };
}

export function removeSource<T extends SourceHolder>(data: T, id: string): T {
  const sources = (data.sources ?? []).filter(source => source.id !== id);
  return { ...data, sources: sources.length ? sources : undefined };
}
