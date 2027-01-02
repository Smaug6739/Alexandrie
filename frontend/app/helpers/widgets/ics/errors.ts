export type CalendarErrorCode = 'empty' | 'expired' | 'invalid' | 'invalidUrl' | 'network' | 'tooLarge' | 'unreachable';

export class CalendarError extends Error {
  constructor(public readonly code: CalendarErrorCode) {
    super(code);
    this.name = 'CalendarError';
  }
}

export function toCalendarErrorCode(error: unknown): CalendarErrorCode {
  return error instanceof CalendarError ? error.code : 'invalid';
}
