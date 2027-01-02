import type { MarkdownIt } from 'markdown-it';
import { parseWidgetInfo } from '../widgets/source';

export function widgetPlugin(md: MarkdownIt) {
  const defaultFence = md.renderer.rules.fence;

  md.renderer.rules.fence = (tokens, idx, options, env, self) => {
    const token = tokens[idx];
    const type = parseWidgetInfo(token?.info ?? '');
    if (!token || !type) {
      return defaultFence ? defaultFence(tokens, idx, options, env, self) : self.renderToken(tokens, idx, options);
    }
    const source = md.utils.escapeHtml(token.content);
    return `<div class="note-widget" data-widget="${type}" data-widget-source="${source}" data-source-line="${token.map?.[0] ?? -1}"></div>\n`;
  };
}
