import { formatWidgetData } from './format';
import type { SourceEdit, TextChange, WidgetData } from './types';

const WIDGET_INFO_RE = /^widget:([\w-]+)$/;
const WIDGET_OPEN_RE = /^(.*?)(`{3,}|~{3,})\s*widget:([\w-]+)\s*$/;
const DEFAULT_FENCE = '```';

interface WidgetBlock {
  from: number;
  to: number;
  prefix: string;
  fence: string;
}

export function parseWidgetInfo(info: string): string | null {
  return info.trim().match(WIDGET_INFO_RE)?.[1] ?? null;
}

export function serializeWidget(type: string, data: WidgetData, prefix = '', fence = DEFAULT_FENCE): string {
  const continuation = prefix.replace(/[^\s>]/g, ' ');
  const body = [...formatWidgetData(data).split('\n'), fence];
  return [`${prefix}${fence}widget:${type}`, ...body.map(line => `${continuation}${line}`)].join('\n');
}

function isClosingFence(line: string, fence: string): boolean {
  const text = line.replace(/^[\s>]+/, '').trimEnd();
  return text.length >= fence.length && Array.from(text).every(char => char === fence[0]);
}

function findWidgetBlock(markdown: string, line: number, type: string): WidgetBlock | null {
  const lines = markdown.split('\n');
  const match = lines[line]?.match(WIDGET_OPEN_RE);
  if (!match || match[3] !== type) return null;

  const prefix = match[1] ?? '';
  const fence = match[2] ?? DEFAULT_FENCE;
  const closingLine = lines.findIndex((text, index) => index > line && isClosingFence(text, fence));
  if (closingLine === -1) return null;

  const from = lines.slice(0, line).reduce((offset, text) => offset + text.length + 1, 0);
  const to = from + lines.slice(line, closingLine + 1).join('\n').length;
  return { from, to, prefix, fence };
}

export function updateWidgetSource(line: number, type: string, data: WidgetData): SourceEdit {
  return markdown => {
    const block = findWidgetBlock(markdown, line, type);
    if (!block) return null;
    return { from: block.from, to: block.to, insert: serializeWidget(type, data, block.prefix, block.fence) };
  };
}

export function removeWidgetSource(line: number, type: string): SourceEdit {
  return markdown => {
    const block = findWidgetBlock(markdown, line, type);
    if (!block) return null;
    return { from: block.from, to: markdown[block.to] === '\n' ? block.to + 1 : block.to, insert: '' };
  };
}

export function applyTextChange(markdown: string, change: TextChange): string {
  return markdown.slice(0, change.from) + change.insert + markdown.slice(change.to);
}
