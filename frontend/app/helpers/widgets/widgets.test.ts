import assert from 'node:assert/strict';
import { describe, test } from 'node:test';

import MarkdownIt from 'markdown-it';
import { widgetPlugin } from '../markdown/widgets';
import { getMonthDays, parseCalendarData, toDateKey } from './calendar';
import { parseCounterData } from './counter';
import { applyTextChange, removeWidgetSource, serializeWidget, updateWidgetSource } from './source';
import { parseTodoData } from './todo';
import type { SourceEdit } from './types';

const md = new MarkdownIt();
md.use(widgetPlugin);

function edit(markdown: string, sourceEdit: SourceEdit): string | null {
  const change = sourceEdit(markdown);
  return change && applyTextChange(markdown, change);
}

function readWidget(markdown: string): { type: string; line: number; data: unknown } {
  const token = md.parse(markdown, {}).find(({ info }) => info.startsWith('widget:'));
  assert.ok(token);
  return { type: token.info.slice('widget:'.length), line: token.map![0], data: JSON.parse(token.content) };
}

describe('widget source', () => {
  const todo = { title: 'Courses', items: [{ text: 'Lait "bio" ``` <b>', done: false }] };

  test('round-trips data through markdown', () => {
    const markdown = `# Note\n\n${serializeWidget('todo', todo)}\n\nFin`;
    assert.deepEqual(readWidget(markdown), { type: 'todo', line: 2, data: todo });
  });

  test('updates only the targeted widget', () => {
    const first = serializeWidget('counter', { title: 'A' });
    const second = serializeWidget('counter', { title: 'B' });
    const line = first.split('\n').length + 1;
    const updated = edit(`${first}\n\n${second}\n\nFin`, updateWidgetSource(line, 'counter', { title: 'C' }));
    assert.equal(updated, `${first}\n\n${serializeWidget('counter', { title: 'C' })}\n\nFin`);
  });

  test('removes the widget and keeps the surrounding text', () => {
    const markdown = `Avant\n${serializeWidget('todo', todo)}\nAprès`;
    assert.equal(edit(markdown, removeWidgetSource(1, 'todo')), 'Avant\nAprès');
  });

  test('keeps widgets valid inside quotes and lists', () => {
    for (const prefix of ['> ', '- ', '1. ']) {
      const markdown = serializeWidget('todo', todo, prefix);
      const updated = edit(markdown, updateWidgetSource(0, 'todo', { title: 'Nouveau' }));
      assert.ok(updated);
      assert.deepEqual(readWidget(updated).data, { title: 'Nouveau' });
    }
  });

  test('refuses to edit when the widget is not at the expected line', () => {
    assert.equal(edit(serializeWidget('todo', todo), updateWidgetSource(1, 'todo', todo)), null);
    assert.equal(edit(serializeWidget('todo', todo), updateWidgetSource(0, 'calendar', todo)), null);
  });
});

describe('widget rendering', () => {
  test('renders an escaped placeholder with its source line', () => {
    const html = md.render(`Texte\n\n${serializeWidget('todo', { title: '"><script>' })}`);
    assert.match(html, /data-widget="todo"/);
    assert.match(html, /data-source-line="2"/);
    assert.ok(!html.includes('<script>'));
  });

  test('leaves regular code blocks untouched', () => {
    assert.match(md.render('```js\nconst a = 1;\n```'), /<pre><code class="language-js">/);
  });
});

describe('widget data', () => {
  test('falls back to safe values on malformed data', () => {
    assert.deepEqual(parseTodoData({ items: [{ text: 1, done: 'yes' }] }), { title: '', items: [{ text: '', done: false }] });
    assert.deepEqual(parseCalendarData({ events: [{ date: 'demain', title: 'x' }] }), { title: '', events: [] });
    assert.deepEqual(parseCounterData({ value: '3', goal: -2 }), { title: '', value: 0, goal: 0 });
  });

  test('builds month grids starting on monday', () => {
    const days = getMonthDays(2026, 11);
    assert.equal(days.length, 42);
    assert.equal(toDateKey(days[0]!), '2026-11-30');
    assert.equal(toDateKey(days[1]!), '2026-12-01');
  });
});
