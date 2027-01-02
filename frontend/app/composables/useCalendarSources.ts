import type { CalendarData } from '~/helpers/widgets/calendar';
import { CalendarError, toCalendarErrorCode, type CalendarErrorCode } from '~/helpers/widgets/ics/errors';
import { createSource, findMatchingSource, mergeEvents, removeSource, replaceEvents, saveSource } from '~/helpers/widgets/ics/sources';
import type { CalendarSource, ParsedCalendar } from '~/helpers/widgets/ics/types';
import { normalizeCalendarUrl } from '~/helpers/widgets/ics/url';
import { fetchCalendarFeed } from '~/services/calendarFeed';

const MAX_FILE_SIZE = 5 * 1024 * 1024;
const MAX_SKIPPED_TITLES = 3;
const NOTIFICATION_TIMEOUT = 8000;

const attemptedRefreshes = new Set<string>();

interface CalendarSourcesOptions {
  data: () => CalendarData;
  editable: () => boolean;
  update: (data: CalendarData) => void;
}

export interface CalendarSourceStatus {
  linked: boolean;
  checkedAt?: number;
  error?: CalendarErrorCode;
}

async function readCalendar(content: string): Promise<ParsedCalendar> {
  const { parseCalendar } = await import('~/helpers/widgets/ics/parser');
  return parseCalendar(content);
}

export function useCalendarSources(options: CalendarSourcesOptions) {
  const { t } = useI18nT();
  const notifications = useNotifications();
  const subscriptions = useCalendarSubscriptions();

  const busy = ref(false);
  const errors = ref<Record<string, CalendarErrorCode | undefined>>({});
  const sources = computed(() => options.data().sources ?? []);
  const statuses = computed<Record<string, CalendarSourceStatus>>(() =>
    Object.fromEntries(
      sources.value.map(({ id }) => [id, { linked: Boolean(subscriptions.getUrl(id)), checkedAt: subscriptions.getCheckedAt(id), error: errors.value[id] }]),
    ),
  );

  let active = true;
  onBeforeUnmount(() => (active = false));

  async function save(source: CalendarSource): Promise<boolean> {
    if (sources.value.includes(source)) return false;
    options.update(saveSource(options.data(), source));
    await nextTick();
    return true;
  }

  function notifyError(error: unknown) {
    const message = t(`markdown.widgets.calendar.ics.errors.${toCalendarErrorCode(error)}`);
    notifications.add({ type: 'error', title: message, timeout: NOTIFICATION_TIMEOUT });
  }

  function notifyResult(changed: boolean, { events, skipped }: ParsedCalendar) {
    const title = changed ? t('markdown.widgets.calendar.ics.imported', { count: events.length }) : t('markdown.widgets.calendar.ics.upToDate');
    notifications.add({ type: 'success', title });
    if (!skipped.length) return;
    const titles = skipped.slice(0, MAX_SKIPPED_TITLES).join(', ') + (skipped.length > MAX_SKIPPED_TITLES ? '…' : '');
    const message = t('markdown.widgets.calendar.ics.skipped', { count: skipped.length });
    notifications.add({ type: 'warning', title: message, message: titles, timeout: NOTIFICATION_TIMEOUT });
  }

  async function run(action: () => Promise<void>): Promise<boolean> {
    if (busy.value) return false;
    busy.value = true;
    try {
      await action();
      return true;
    } catch (error) {
      notifyError(error);
      return false;
    } finally {
      busy.value = false;
    }
  }

  function assertNotEmpty({ events, cancelledUids, skipped }: ParsedCalendar) {
    if (events.length || cancelledUids.length) return;
    throw new CalendarError(skipped.length ? 'invalid' : 'empty');
  }

  async function importOnce(content: string, name: string) {
    const calendar = await readCalendar(content);
    assertNotEmpty(calendar);
    const files = sources.value.filter(({ kind }) => kind === 'file');
    const match = findMatchingSource(files, calendar);
    notifyResult(await save(match ? mergeEvents(match, calendar) : createSource('file', name, calendar)), calendar);
  }

  async function subscribe(content: string, url: string) {
    const calendar = await readCalendar(content);
    const remotes = sources.value.filter(({ kind }) => kind === 'url');
    const unlinked = remotes.filter(({ id }) => !subscriptions.getUrl(id));
    const match = remotes.find(({ id }) => subscriptions.getUrl(id) === url) ?? findMatchingSource(unlinked, calendar);
    if (!match) assertNotEmpty(calendar);

    const source = match ? replaceEvents(match, calendar.events) : createSource('url', new URL(url).hostname, calendar);
    const changed = await save(source);
    subscriptions.save(source.id, url);
    subscriptions.markChecked(source.id);
    errors.value = { ...errors.value, [source.id]: undefined };
    notifyResult(changed, calendar);
  }

  const importFile = (file: File) =>
    run(async () => {
      if (file.size > MAX_FILE_SIZE) throw new CalendarError('tooLarge');
      await importOnce(await file.text(), file.name.replace(/\.ics$/i, ''));
    });

  const importUrl = (input: string, keepSynced: boolean) =>
    run(async () => {
      const url = normalizeCalendarUrl(input);
      if (!url) throw new CalendarError('invalidUrl');
      const content = await fetchCalendarFeed(url);
      if (!active) return;
      await (keepSynced ? subscribe(content, url) : importOnce(content, new URL(url).hostname));
    });

  async function refreshSource(id: string): Promise<{ changed: boolean; calendar: ParsedCalendar } | null> {
    const url = subscriptions.getUrl(id);
    if (!url) return null;
    try {
      const calendar = await readCalendar(await fetchCalendarFeed(url));
      const current = sources.value.find(source => source.id === id);
      if (!active || !current) return null;
      const changed = await save(replaceEvents(current, calendar.events));
      subscriptions.markChecked(id);
      errors.value = { ...errors.value, [id]: undefined };
      return { changed, calendar };
    } catch (error) {
      errors.value = { ...errors.value, [id]: toCalendarErrorCode(error) };
      throw error;
    }
  }

  const refresh = (id: string) =>
    run(async () => {
      const result = await refreshSource(id);
      if (result) notifyResult(result.changed, result.calendar);
    });

  function remove(id: string) {
    options.update(removeSource(options.data(), id));
    subscriptions.remove(id);
  }

  async function refreshDueSources() {
    await subscriptions.untilReady();
    for (const { id } of sources.value) {
      if (!active || !navigator.onLine) return;
      if (!subscriptions.isDue(id) || attemptedRefreshes.has(id)) continue;
      attemptedRefreshes.add(id);
      await refreshSource(id).catch(() => null);
    }
  }

  watch(
    options.editable,
    editable => {
      if (editable) refreshDueSources();
    },
    { immediate: true },
  );

  return { sources, statuses, busy, importFile, importUrl, refresh, remove };
}
