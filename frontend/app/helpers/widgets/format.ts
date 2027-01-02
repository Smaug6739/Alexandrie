const INLINE_DEPTH = 4;
const INDENT = '  ';

export function formatWidgetData(value: unknown, depth = 0): string {
  const inline = JSON.stringify(value);
  if (depth >= INLINE_DEPTH || typeof value !== 'object' || value === null) return inline;

  const isArray = Array.isArray(value);
  const lines = isArray
    ? value.map(item => formatWidgetData(item, depth + 1))
    : Object.entries(value)
        .filter(([, item]) => item !== undefined)
        .map(([key, item]) => `${JSON.stringify(key)}: ${formatWidgetData(item, depth + 1)}`);
  if (!lines.length) return inline;

  const indent = INDENT.repeat(depth);
  const body = lines.map(line => `${indent}${INDENT}${line}`).join(',\n');
  return isArray ? `[\n${body}\n${indent}]` : `{\n${body}\n${indent}}`;
}
