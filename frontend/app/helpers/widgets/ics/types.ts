export type CalendarSourceKind = 'file' | 'url';

export interface ImportedEvent {
  uid: string;
  title: string;
  location: string;
  description: string;
  occurrences: string[];
}

export interface CalendarSource {
  id: string;
  kind: CalendarSourceKind;
  name: string;
  updatedAt: string;
  events: ImportedEvent[];
}

export interface ParsedCalendar {
  name: string;
  events: ImportedEvent[];
  cancelledUids: string[];
  skipped: string[];
}
