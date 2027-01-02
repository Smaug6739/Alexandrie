import { getCurrentInstance, h, render, type Ref } from 'vue';
import NoteWidgetHost from '~/components/NoteWidget/Host.vue';
import { removeWidgetSource, updateWidgetSource } from '~/helpers/widgets/source';
import type { SourceEdit, WidgetData } from '~/helpers/widgets/types';

interface NoteWidgetsOptions {
  root: Ref<HTMLElement | undefined>;
  nodeId: () => string | undefined;
  compiled: () => string | undefined;
  editable: () => boolean;
  editSource: (edit: SourceEdit) => boolean;
}

export function useNoteWidgets(options: NoteWidgetsOptions) {
  const appContext = getCurrentInstance()?.appContext ?? null;
  const hosts: HTMLElement[] = [];

  function unmountHosts(start = 0, count = hosts.length) {
    hosts.splice(start, count).forEach(host => {
      render(null, host);
      host.remove();
    });
  }

  function mountHost(placeholder: HTMLElement, index: number) {
    const host = (hosts[index] ??= document.createElement('div'));
    const type = placeholder.dataset.widget ?? '';
    const line = Number(placeholder.dataset.sourceLine);

    const vnode = h(NoteWidgetHost, {
      type,
      source: placeholder.dataset.widgetSource ?? '',
      readonly: !options.editable(),
      onUpdate: (data: WidgetData) => options.editSource(updateWidgetSource(line, type, data)),
      onRemove: () => {
        if (options.editSource(removeWidgetSource(line, type))) unmountHosts(index, 1);
      },
    });
    vnode.appContext = appContext;
    render(vnode, host);
    if (host.parentElement !== placeholder) placeholder.replaceChildren(host);
  }

  function mountHosts() {
    const placeholders = Array.from(options.root.value?.querySelectorAll<HTMLElement>('[data-widget]') ?? []);
    unmountHosts(placeholders.length);
    placeholders.forEach(mountHost);
  }

  onMounted(mountHosts);

  watch([options.compiled, options.editable, options.nodeId], async ([, , nodeId], [, , previousNodeId]) => {
    if (nodeId !== previousNodeId) unmountHosts();
    const focused = document.activeElement;
    await nextTick();
    mountHosts();
    if (focused instanceof HTMLElement && focused !== document.activeElement && options.root.value?.contains(focused)) {
      focused.focus({ preventScroll: true });
    }
  });

  onBeforeUnmount(() => unmountHosts());
}
