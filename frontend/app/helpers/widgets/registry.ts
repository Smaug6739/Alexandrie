import CalendarWidget from '~/components/NoteWidget/Calendar.vue';
import CounterWidget from '~/components/NoteWidget/Counter.vue';
import TodoWidget from '~/components/NoteWidget/Todo.vue';
import { parseCalendarData } from './calendar';
import { parseCounterData } from './counter';
import { parseTodoData } from './todo';
import type { WidgetDefinition } from './types';

export const noteWidgets: WidgetDefinition[] = [
  {
    type: 'todo',
    icon: 'format/task-list',
    nameKey: 'markdown.widgets.todo.name',
    descriptionKey: 'markdown.widgets.todo.description',
    component: TodoWidget,
    parseData: parseTodoData,
  },
  {
    type: 'calendar',
    icon: 'calendar',
    nameKey: 'markdown.widgets.calendar.name',
    descriptionKey: 'markdown.widgets.calendar.description',
    component: CalendarWidget,
    parseData: parseCalendarData,
  },
  {
    type: 'counter',
    icon: 'insights',
    nameKey: 'markdown.widgets.counter.name',
    descriptionKey: 'markdown.widgets.counter.description',
    component: CounterWidget,
    parseData: parseCounterData,
  },
];

export function getWidgetDefinition(type: string): WidgetDefinition | undefined {
  return noteWidgets.find(widget => widget.type === type);
}
