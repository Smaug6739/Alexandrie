import { toRecord, toRecords, toText } from './parsing';
import type { WidgetData } from './types';

export interface TodoItem {
  text: string;
  done: boolean;
}

export interface TodoData extends WidgetData {
  items: TodoItem[];
}

export function parseTodoData(raw: unknown): TodoData {
  const data = toRecord(raw);
  return {
    title: toText(data.title),
    items: toRecords(data.items).map(item => ({ text: toText(item.text), done: item.done === true })),
  };
}
