<template>
  <!-- eslint-disable vue/no-v-html -->
  <article
    ref="rootElement"
    :class="['markdown-preview', `${theme}-theme`, `document-content`, { numbering: documentTitlesNumbering }]"
    :style="{ fontSize: documentFontSize + 'px', fontFamily: documentFontFamily, lineHeight: documentLineHeight }"
    @change="handleCheckboxChange"
    @click="handleClick"
    v-html="node?.content_compiled"
  />
</template>

<script setup lang="ts">
import compile from '~/helpers/markdown';
import { rerenderImages } from '~/helpers/DOM';
import { renderMermaidDiagrams } from '~/helpers/mermaid-render';
import { applyTextChange } from '~/helpers/widgets/source';
import type { SourceEdit } from '~/helpers/widgets/types';
import type { Node } from '~/stores';

const props = defineProps<{ node?: Partial<Node>; readonly?: boolean; editSource?: (edit: SourceEdit) => boolean }>();

const preferences = usePreferencesStore();
const nodesStore = useNodesStore();
const permissionsStore = useNodesPermissionsStore();
const router = useRouter();
const colorMode = useColorMode();

const theme = computed(() => {
  if (props.node?.theme) return props.node.theme;
  return preferences.get('theme').value;
});
const documentFontSize = preferences.get('documentFontSize');
const documentFontFamily = preferences.get('documentFontFamily');
const documentLineHeight = preferences.get('documentLineHeight');
const documentTitlesNumbering = preferences.get('documentTitlesNumbering');

const rootElement = ref<HTMLElement>();

defineExpose({ rootElement });

let editedNodeId = '';

const updateDocumentContent = debounce(() => {
  const editedNode = nodesStore.nodes.get(editedNodeId);
  if (editedNode) nodesStore.update(editedNode);
}, 1000);

const updateMarkdownCheckbox = (markdown: string, indexToTarget: number, shouldCheck: boolean): string => {
  let currentIndex = 0;

  return markdown.replace(/^([ \t]*[-*+]\s+\[)([ xX]?)(\].*)/gm, (match, before, status, after) => {
    if (currentIndex === indexToTarget) {
      currentIndex++;
      const newStatus = shouldCheck ? 'x' : ' ';
      return `${before}${newStatus}${after}`;
    }
    currentIndex++;
    return match;
  });
};

// Handle the "Copy code" button click event
const handleCodeCopyClick = async (e: MouseEvent) => {
  const btn = (e.target as HTMLElement)?.closest('.code-copy-btn') as HTMLButtonElement | null;
  if (!btn || btn.classList.contains('copied')) return;

  const wrapper = btn.closest('.code-block-wrapper');
  const codeEl = wrapper?.querySelector('pre code');
  if (!codeEl) return;

  const codeToCopy = codeEl.textContent || '';

  let success = false;

  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(codeToCopy);
      success = true;
    } catch (err) {
      console.warn('Cannot copy text to clipboard', err);
    }
  }

  if (success) {
    btn.classList.add('copied');
    setTimeout(() => {
      btn.classList.remove('copied');
    }, 1500);
  }
};

// Navigate internal document links (#<id>) through the router, without a full page reload
const handleInternalLinkClick = (event: MouseEvent) => {
  if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  const link = (event.target as HTMLElement).closest<HTMLAnchorElement>('a[data-internal-link]');
  if (!link) return;
  const id = link.dataset.internalLink;
  if (!id) return;
  event.preventDefault();
  router.push(`/dashboard/docs/${id}`);
};

const handleClick = (event: MouseEvent) => {
  handleCodeCopyClick(event);
  handleInternalLinkClick(event);
};

const handleCheckboxChange = (event: Event) => {
  const target = event.target as HTMLInputElement;
  if (!target || target.type !== 'checkbox' || !target.hasAttribute('data-checkbox-index')) return;
  if (!props.node?.content) return;

  const checkboxIndex = parseInt(target.getAttribute('data-checkbox-index') || '0', 10);
  const updatedMarkdown = updateMarkdownCheckbox(props.node.content, checkboxIndex, target.checked);

  persistMarkdown(updatedMarkdown);
};

const persistMarkdown = (markdown: string) => {
  if (!props.node?.id) return;
  // Recompile from the updated source rather than snapshotting the rendered DOM, so the
  // persisted HTML stays reusable (fresh diagram placeholders, resolved internal links).
  nodesStore.nodes.set(
    props.node.id,
    {
      ...props.node,
      content: markdown,
      content_compiled: compile(markdown, id => nodesStore.getById(id)?.name),
    } as Node,
    true,
  );
  editedNodeId = props.node.id;
  updateDocumentContent();
};

const canEditWidgets = computed(() => {
  if (props.readonly || !props.node) return false;
  if (props.editSource) return true;
  return permissionsStore.hasPermissions({ ...props.node, permissions: props.node.permissions ?? [] } as Node, 2);
});

const editNodeSource = (edit: SourceEdit): boolean => {
  if (props.editSource) return props.editSource(edit);
  const markdown = props.node?.content ?? '';
  const change = edit(markdown);
  if (!change) return false;
  persistMarkdown(applyTextChange(markdown, change));
  return true;
};

useNoteWidgets({
  root: rootElement,
  nodeId: () => props.node?.id,
  compiled: () => props.node?.content_compiled,
  editable: () => canEditWidgets.value,
  editSource: editNodeSource,
});

function runMermaidRender() {
  if (!rootElement.value) return;
  renderMermaidDiagrams(rootElement.value, { dark: colorMode.value === 'dark' });
}

onMounted(() => {
  runMermaidRender();
  const unsub = subscribeDrawioCacheInvalidated(() => {
    rerenderImages(rootElement.value!);
  });
  onUnmounted(() => {
    unsub();
  });
});

watch(
  () => props.node?.content_compiled,
  async () => {
    await nextTick();
    runMermaidRender();
  },
);

watch(
  () => colorMode.value,
  async () => {
    await nextTick();
    runMermaidRender();
  },
);
</script>

<style lang="scss" scoped>
article {
  max-width: 100%;
}
</style>
