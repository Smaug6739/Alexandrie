import { CalendarError, type CalendarErrorCode } from '~/helpers/widgets/ics/errors';

const ERROR_BY_STATUS: Record<number, CalendarErrorCode> = {
  0: 'network',
  400: 'invalidUrl',
  410: 'expired',
  413: 'tooLarge',
  422: 'invalid',
};

export async function fetchCalendarFeed(url: string): Promise<string> {
  const response = await makeRequest<string>('calendars/fetch', 'POST', { url });
  if (response.status === 'success' && response.result) return response.result;
  throw new CalendarError(ERROR_BY_STATUS[response._statusCode ?? 0] ?? 'unreachable');
}
