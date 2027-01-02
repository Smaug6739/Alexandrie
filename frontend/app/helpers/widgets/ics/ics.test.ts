import assert from 'node:assert/strict';
import { describe, test } from 'node:test';

import { parseCalendarData, type CalendarData } from '../calendar';
import { formatWidgetData } from '../format';
import { getEntries, groupEntriesByDay } from './entries';
import { CalendarError } from './errors';
import { parseCalendar } from './parser';
import { createSource, findMatchingSource, mergeEvents, removeSource, replaceEvents, saveSource } from './sources';
import type { ParsedCalendar } from './types';
import { normalizeCalendarUrl } from './url';

const NOW = new Date('2027-01-02T12:00:00Z');

const PARIS = `BEGIN:VTIMEZONE
TZID:Romance Standard Time
BEGIN:STANDARD
DTSTART:16011028T030000
RRULE:FREQ=YEARLY;BYDAY=-1SU;BYMONTH=10
TZOFFSETFROM:+0200
TZOFFSETTO:+0100
END:STANDARD
BEGIN:DAYLIGHT
DTSTART:16010325T020000
RRULE:FREQ=YEARLY;BYDAY=-1SU;BYMONTH=3
TZOFFSETFROM:+0100
TZOFFSETTO:+0200
END:DAYLIGHT
END:VTIMEZONE`;

function event(...lines: string[]): string {
  return ['BEGIN:VEVENT', ...lines, 'END:VEVENT'].join('\n');
}

function calendar(...blocks: string[]): string {
  return ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//Test//FR', ...blocks, 'END:VCALENDAR'].join('\n').replaceAll('\n', '\r\n');
}

function parse(...blocks: string[]): ParsedCalendar {
  return parseCalendar(calendar(...blocks), NOW);
}

function occurrences(...blocks: string[]): string[] {
  return parse(...blocks).events.flatMap(({ occurrences }) => occurrences);
}

const maths = event('UID:maths', 'SUMMARY:Maths', 'DTSTART:20270104T080000Z', 'DTEND:20270104T100000Z');
const physics = event('UID:physics', 'SUMMARY:Physique', 'DTSTART:20270105T080000Z', 'DTEND:20270105T100000Z');

describe('ics parsing', () => {
  test('reads a simple event', () => {
    const details = ['LOCATION:Amphi A\\, bât. 2', 'DESCRIPTION:Prof : Mme Durand\\nGroupe 1'];
    const result = parse('X-WR-CALNAME:EDT L2', event('UID:1', 'SUMMARY:Algèbre', 'DTSTART:20270104T080000Z', 'DTEND:20270104T100000Z', ...details));
    assert.equal(result.name, 'EDT L2');
    assert.deepEqual(result.events, [
      {
        uid: '1',
        title: 'Algèbre',
        location: 'Amphi A, bât. 2',
        description: 'Prof : Mme Durand\nGroupe 1',
        occurrences: ['2027-01-04T08:00Z/2027-01-04T10:00Z'],
      },
    ]);
  });

  test('reads several events in chronological order', () => {
    assert.deepEqual(
      parse(physics, maths).events.map(({ uid }) => uid),
      ['maths', 'physics'],
    );
  });

  test('accepts a duration or a missing end', () => {
    assert.deepEqual(occurrences(event('UID:1', 'DTSTART:20270104T080000Z', 'DURATION:PT1H30M')), ['2027-01-04T08:00Z/2027-01-04T09:30Z']);
    assert.deepEqual(occurrences(event('UID:1', 'DTSTART;VALUE=DATE:20270104')), ['2027-01-04/2027-01-05']);
  });

  test('rejects invalid files', () => {
    for (const content of ['', 'hello', '<html></html>', 'BEGIN:VCALENDAR\nBEGIN:VEVENT', 'BEGIN:VCARD\nVERSION:3.0\nEND:VCARD']) {
      assert.throws(() => parseCalendar(content), new CalendarError('invalid'));
    }
  });

  test('reports unreadable events and keeps the others', () => {
    const result = parse(event('UID:bad', 'SUMMARY:Sans date'), event('UID:worse', 'SUMMARY:Illisible', 'DTSTART:demain'), maths);
    assert.deepEqual(result.skipped, ['Sans date', 'Illisible']);
    assert.deepEqual(
      result.events.map(({ uid }) => uid),
      ['maths'],
    );
  });
});

describe('ics recurrence', () => {
  test('keeps local hours across daylight saving changes', () => {
    const zone = 'TZID=Romance Standard Time';
    const course = event('UID:1', `DTSTART;${zone}:20270325T090000`, `DTEND;${zone}:20270325T100000`, 'RRULE:FREQ=WEEKLY;COUNT=2');
    assert.deepEqual(occurrences(PARIS, course), ['2027-03-25T08:00Z/2027-03-25T09:00Z', '2027-04-01T07:00Z/2027-04-01T08:00Z']);
  });

  test('applies exclusions, moved and cancelled occurrences', () => {
    const master = event('UID:1', 'SUMMARY:TD', 'DTSTART:20270104T080000Z', 'DTEND:20270104T090000Z', 'RRULE:FREQ=DAILY;COUNT=4', 'EXDATE:20270105T080000Z');
    const moved = event('UID:1', 'SUMMARY:TD', 'RECURRENCE-ID:20270106T080000Z', 'DTSTART:20270106T140000Z', 'DTEND:20270106T150000Z');
    const cancelled = event('UID:1', 'SUMMARY:TD', 'RECURRENCE-ID:20270107T080000Z', 'DTSTART:20270107T080000Z', 'STATUS:CANCELLED');
    assert.deepEqual(occurrences(master, moved, cancelled), ['2027-01-04T08:00Z/2027-01-04T09:00Z', '2027-01-06T14:00Z/2027-01-06T15:00Z']);
  });

  test('bounds endless and impossible rules', () => {
    const endless = occurrences(event('UID:1', 'DTSTART:20200101T080000Z', 'RRULE:FREQ=DAILY'));
    assert.equal(endless.length, 1000);
    assert.match(endless.at(-1)!, /^2028-12-31/);
    assert.ok(endless.some(value => value.startsWith('2027-01-02')));
    assert.ok(occurrences(event('UID:1', 'DTSTART:20270101T080000Z', 'RRULE:FREQ=SECONDLY')).length <= 1000);
    assert.ok(occurrences(event('UID:1', 'DTSTART:20270101T080000Z', 'RRULE:FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=30')).length <= 1000);
  });
});

describe('ics time zones', () => {
  test('uses the IANA database when the zone is not described', () => {
    const inZone = (zone: string, date: string) => occurrences(event('UID:1', `DTSTART;TZID=${zone}:${date}`, 'DURATION:PT1H'))[0]!.split('/')[0];
    assert.equal(inZone('Europe/Paris', '20270704T090000'), '2027-07-04T07:00Z');
    assert.equal(inZone('America/New_York', '20270104T090000'), '2027-01-04T14:00Z');
  });

  test('keeps floating times untouched', () => {
    assert.deepEqual(occurrences(event('UID:1', 'DTSTART:20270104T090000', 'DTEND:20270104T100000')), ['2027-01-04T09:00/2027-01-04T10:00']);
  });
});

describe('calendar entries', () => {
  const daysOf = (...blocks: string[]) => {
    const entries = getEntries([createSource('file', 'EDT', parse(...blocks))]);
    return [...groupEntriesByDay(entries, new Date(2027, 0, 1), new Date(2027, 0, 31)).keys()];
  };

  test('shows events on each day they cover', () => {
    assert.deepEqual(daysOf(event('UID:1', 'DTSTART;VALUE=DATE:20270104', 'DTEND;VALUE=DATE:20270107')), ['2027-01-04', '2027-01-05', '2027-01-06']);
    assert.deepEqual(daysOf(event('UID:1', 'DTSTART:20270104T220000', 'DTEND:20270105T020000')), ['2027-01-04', '2027-01-05']);
    assert.deepEqual(daysOf(event('UID:1', 'DTSTART:20270104T220000', 'DTEND:20270105T000000')), ['2027-01-04']);
  });

  test('limits long events to the requested days', () => {
    assert.equal(daysOf(event('UID:1', 'DTSTART;VALUE=DATE:19000101', 'DTEND;VALUE=DATE:29990101')).length, 31);
  });

  test('shows an event shared by two sources once', () => {
    assert.equal(getEntries([createSource('file', 'A', parse(maths)), createSource('url', 'B', parse(maths))]).length, 1);
  });
});

describe('calendar sources', () => {
  const manual: CalendarData = { title: 'Perso', events: [{ date: '2027-01-04', time: '18:00', title: 'Sport' }] };

  test('merges a file imported again without duplicates', () => {
    const source = createSource('file', 'EDT', parse(maths, physics));
    assert.equal(findMatchingSource([source], parse(maths)), source);
    assert.equal(mergeEvents(source, parse(maths, physics)), source);

    const moved = event('UID:maths', 'SUMMARY:Maths', 'DTSTART:20270106T080000Z', 'DTEND:20270106T100000Z');
    const merged = mergeEvents(source, parse(moved));
    assert.deepEqual(
      merged.events.map(({ uid, occurrences }) => [uid, occurrences[0]!.slice(0, 10)]),
      [
        ['physics', '2027-01-05'],
        ['maths', '2027-01-06'],
      ],
    );
  });

  test('removes cancelled events', () => {
    const source = createSource('file', 'EDT', parse(maths, physics));
    const cancelled = event('UID:maths', 'STATUS:CANCELLED', 'DTSTART:20270104T080000Z');
    assert.deepEqual(
      mergeEvents(source, parse(cancelled)).events.map(({ uid }) => uid),
      ['physics'],
    );
  });

  test('recognises events without identifier', () => {
    const anonymous = event('SUMMARY:Réunion', 'DTSTART:20270104T080000Z');
    const source = createSource('file', 'EDT', parse(anonymous));
    assert.equal(mergeEvents(source, parse(anonymous)), source);
  });

  test('replaces the events of a refreshed source only when they changed', () => {
    const source = createSource('url', 'EDT', parse(maths, physics));
    assert.equal(replaceEvents(source, parse(maths, physics).events), source);
    assert.deepEqual(replaceEvents(source, parse(maths).events).events, parse(maths).events);
  });

  test('isolates sources from each other and from manual events', () => {
    const first = createSource('file', 'A', parse(maths));
    const second = createSource('url', 'B', parse(physics));
    const data = saveSource(saveSource(manual, first), second);
    assert.deepEqual(removeSource(data, first.id), { ...manual, sources: [second] });
    assert.equal(JSON.stringify(removeSource(saveSource(manual, first), first.id)), JSON.stringify(manual));
  });

  test('survives saving and loading, and keeps older notes unchanged', () => {
    const data = saveSource(manual, createSource('file', 'A', parse(maths)));
    assert.deepEqual(parseCalendarData(JSON.parse(formatWidgetData(data))), data);
    assert.deepEqual(parseCalendarData(manual), manual);
    assert.equal(formatWidgetData(manual), JSON.stringify(manual, null, 2));
  });
});

describe('calendar urls', () => {
  test('normalises subscription links', () => {
    assert.equal(normalizeCalendarUrl(' webcal://ent.test/edt.ics?token=a '), 'https://ent.test/edt.ics?token=a');
    assert.equal(normalizeCalendarUrl('javascript:alert(1)'), null);
    assert.equal(normalizeCalendarUrl('edt.ics'), null);
  });
});
