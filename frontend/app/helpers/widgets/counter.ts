import { toNumber, toRecord, toText } from './parsing';
import type { WidgetData } from './types';

export interface CounterData extends WidgetData {
  value: number;
  goal: number;
}

export function parseCounterData(raw: unknown): CounterData {
  const data = toRecord(raw);
  return {
    title: toText(data.title),
    value: toNumber(data.value),
    goal: Math.max(0, toNumber(data.goal)),
  };
}
