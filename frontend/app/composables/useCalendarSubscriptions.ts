import localForage from 'localforage';

const CHECKS_KEY = 'calendar_checks';
const REFRESH_INTERVAL = 12 * 60 * 60 * 1000;

const checks = ref<Record<string, number>>({});
let checksLoading: Promise<void> | null = null;

async function loadChecks() {
  const stored = await localForage.getItem<Record<string, number>>(CHECKS_KEY).catch(() => null);
  checks.value = { ...stored, ...checks.value };
}

function saveChecks(next: Record<string, number>) {
  checks.value = next;
  localForage.setItem(CHECKS_KEY, { ...next }).catch(error => console.warn('[calendar] Failed to save refresh dates', error));
}

function withoutKey<T>(record: Record<string, T>, key: string): Record<string, T> {
  return Object.fromEntries(Object.entries(record).filter(([current]) => current !== key));
}

export function useCalendarSubscriptions() {
  const preferences = usePreferencesStore();
  const urls = preferences.get('calendarSubscriptions');

  async function untilReady() {
    await Promise.all([preferences.untilReady, (checksLoading ??= loadChecks())]);
  }

  const getUrl = (id: string): string | undefined => urls.value[id];
  const getCheckedAt = (id: string): number | undefined => checks.value[id];
  const isDue = (id: string): boolean => Boolean(getUrl(id)) && Date.now() - (getCheckedAt(id) ?? 0) > REFRESH_INTERVAL;

  function save(id: string, url: string) {
    if (getUrl(id) !== url) urls.value = { ...urls.value, [id]: url };
  }

  function remove(id: string) {
    if (getUrl(id)) urls.value = withoutKey(urls.value, id);
    if (getCheckedAt(id)) saveChecks(withoutKey(checks.value, id));
  }

  const markChecked = (id: string) => saveChecks({ ...checks.value, [id]: Date.now() });

  return { untilReady, getUrl, getCheckedAt, isDue, save, remove, markChecked };
}
