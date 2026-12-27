<template>
  <div class="toolbar">
    <!-- Text Formatting Group -->
    <Teleport to="#navbar-actions" :disabled="public">
      <div v-if="displayStats" class="stats-badge no-tablet">
        <div class="stat-item">
          <span class="stat-value">{{ stats.words }}</span>
          <span class="stat-label">{{ t('markdown.stats.words', stats.words) }}</span>
        </div>
        <div class="stat-divider" />
        <div class="stat-item">
          <span class="stat-value">{{ stats.characters }}</span>
          <span class="stat-label">{{ t('markdown.stats.chars', stats.characters) }}</span>
        </div>
        <div class="stat-divider" />
        <div class="stat-item">
          <span class="stat-value">{{ stats.lines }}</span>
          <span class="stat-label">{{ t('markdown.stats.lines', stats.lines) }}</span>
        </div>
      </div>
      <AppBtnIcon nav icon="save" :tooltip="t('common.actions.save')" @click="emitAction('save')" />
      <AppBtnIcon nav icon="file_shortcut" :tooltip="t('markdown.toolbar.goToDocument')" @click="emitAction('goto')" />
      <AppBtnIcon nav icon="settings" :tooltip="t('markdown.toolbar.editorSettings')" @click="openSettings" />
      <AppBtnIcon nav icon="help" :tooltip="t('markdown.toolbar.markdownSyntax')" @click="openHelp" />
    </Teleport>
    <div :class="['toolbar-group', { 'no-mobile': mobileSimplifiedView }]">
      <div class="group-buttons">
        <button v-for="item in formattingTools" :key="item.name" class="toolbar-btn" :aria-label="item.name" @click="emitAction(item.action)">
          <Icon :name="item.icon" />
          <span class="tooltip"
            >{{ item.name }}<kbd v-if="item.shortcut">{{ item.shortcut }}</kbd></span
          >
        </button>
      </div>
    </div>

    <div :class="['toolbar-divider', { 'no-mobile': mobileSimplifiedView }]" />

    <!-- Extended Formatting Group -->
    <div :class="['toolbar-group', { 'no-mobile': mobileSimplifiedView }]">
      <div class="group-buttons">
        <button v-for="item in extendedFormattingTools" :key="item.name" class="toolbar-btn" :aria-label="item.name" @click="emitAction(item.action)">
          <Icon :name="item.icon" />
          <span class="tooltip"
            >{{ item.name }}<kbd v-if="item.shortcut">{{ item.shortcut }}</kbd></span
          >
        </button>
      </div>
    </div>

    <div :class="['toolbar-divider', { 'no-mobile': mobileSimplifiedView }]" />

    <!-- Insert Group -->
    <div :class="['toolbar-group', { 'no-mobile': mobileSimplifiedView }]">
      <div class="group-buttons">
        <button v-for="item in insertTools" :key="item.name" class="toolbar-btn" :aria-label="item.name" @click="emitAction(item.action)">
          <Icon :name="item.icon" />
          <span class="tooltip"
            >{{ item.name }}<kbd v-if="item.shortcut">{{ item.shortcut }}</kbd></span
          >
        </button>
      </div>
    </div>

    <div :class="['toolbar-divider', { 'no-mobile': mobileSimplifiedView }]" />

    <!-- Structure Group -->
    <div :class="['toolbar-group', { 'no-mobile': mobileSimplifiedView }]">
      <div class="group-buttons">
        <button v-for="item in structureTools" :key="item.name" class="toolbar-btn" :aria-label="item.name" @click="emitAction(item.action)">
          <Icon :name="item.icon" />
          <span class="tooltip"
            >{{ item.name }}<kbd v-if="item.shortcut">{{ item.shortcut }}</kbd></span
          >
        </button>
      </div>
    </div>

    <div :class="['toolbar-divider', { 'no-mobile': mobileSimplifiedView }]" />

    <!-- Voice & Category -->
    <div class="toolbar-group" style=" flex: 1; flex-direction: row;align-items: center; gap: 4px">
      <div class="group-buttons">
        <VoiceRecognition :class="{ 'no-mobile': mobileSimplifiedView }" @transcription="handleTranscription" />
      </div>
      <AppSelect v-model="localValue.parent_id" :items="categories" nullable :placeholder="t('markdown.toolbar.category')" class="category-select" />
    </div>

    <!-- Right Section -->
    <div class="toolbar-right">
      <!-- Stats Badge -->

      <!-- Actions & Settings Group -->
      <div class="action-buttons">
        <button class="toolbar-btn btn-ghost" :aria-label="t('markdown.toolbar.clearFormatting')" @click="emitAction('clearFormatting')">
          <Icon name="format/clear-formatting" />
          <span class="tooltip">{{ t('markdown.toolbar.clearFormatting') }}<kbd>Ctrl+Shift+X</kbd></span>
        </button>
        <button
          v-for="item in actionTools"
          :key="item.name"
          class="toolbar-btn"
          :class="{ 'btn-primary': item.action === 'save', 'btn-accent': item.action === 'preview' }"
          :aria-label="item.name"
          @click="emitAction(item.action)"
        >
          <Icon :name="item.icon" />
          <span class="tooltip"
            >{{ item.name }}<kbd v-if="item.shortcut">{{ item.shortcut }}</kbd></span
          >
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import ModalSyntax from './ModalSyntax.vue';
import VoiceRecognition from './VoiceRecognition.vue';
import EditorPreferences from './EditorPreferences.vue';
import type { Node } from '~/stores';

const { t } = useI18nT();
const modals = useModal();

const props = defineProps<{
  modelValue: Partial<Node>;
  public?: boolean;
}>();

const preferences = usePreferencesStore();

const mobileSimplifiedView = preferences.get('editorSimplifiedViewOnMobile');
const displayStats = preferences.get('editorDisplayStats');

const stats = computed(() => {
  const content = props.modelValue.content || '';
  const words = content
    .trim()
    .split(/\s+/)
    .filter(word => word.length > 0);
  const wordCount = words.length;
  return {
    characters: content.length,
    words: wordCount,
    lines: content.split('\n').length,
  };
});

const handleTranscription = (text: string) => {
  emit('execute-action', 'insertText', text);
};
const emit = defineEmits<{
  (e: 'update:modelValue', value: Partial<Node>): void;
  (e: 'execute-action', action: string, payload?: string): void;
}>();

const localValue = computed({
  get: () => props.modelValue,
  set: val => emit('update:modelValue', val),
});

const emitAction = (action: string) => emit('execute-action', action);

const openHelp = () => modals.add(new Modal(shallowRef(ModalSyntax), { size: 'medium' }));
const openSettings = () => modals.add(new Modal(shallowRef(EditorPreferences), { size: 'small' }));

const nodesTree = useNodesTree();
const categories = nodesTree.getTreeUpToRole(2);

// Tool type with optional shortcut
interface ToolItem {
  name: string;
  icon: string;
  action: string;
  shortcut?: string;
}

const formattingTools = computed<ToolItem[]>(() => [
  { name: t('markdown.toolbar.bold'), icon: 'format/bold', action: 'bold', shortcut: 'Ctrl+B' },
  { name: t('markdown.toolbar.italic'), icon: 'format/italic', action: 'italic', shortcut: 'Ctrl+I' },
  { name: t('markdown.toolbar.underline'), icon: 'format/underline', action: 'underline', shortcut: 'Ctrl+U' },
  { name: t('markdown.toolbar.strikethrough'), icon: 'format/strikethrough', action: 'strike', shortcut: 'Ctrl+Shift+S' },
  { name: t('markdown.toolbar.highlight'), icon: 'format/highlight', action: 'mark', shortcut: 'Ctrl+Shift+H' },
]);

const extendedFormattingTools = computed<ToolItem[]>(() => [
  { name: t('markdown.toolbar.superscript'), icon: 'format/superscript', action: 'superscript', shortcut: 'Ctrl+↑' },
  { name: t('markdown.toolbar.subscript'), icon: 'format/subscript', action: 'subscript', shortcut: 'Ctrl+↓' },
  { name: t('markdown.toolbar.math'), icon: 'maths', action: 'mathInline', shortcut: 'Ctrl+M' },
]);

const insertTools = computed<ToolItem[]>(() => [
  { name: t('markdown.toolbar.link'), icon: 'format/link', action: 'link', shortcut: 'Ctrl+K' },
  { name: t('markdown.toolbar.image'), icon: 'format/image', action: 'image', shortcut: 'Ctrl+Shift+I' },
  { name: t('markdown.toolbar.diagram'), icon: 'format/diagrams', action: 'diagram', shortcut: 'Ctrl+Shift+D' },
  { name: t('markdown.toolbar.inlineCode'), icon: 'format/code', action: 'code', shortcut: 'Ctrl+E' },
  { name: t('markdown.toolbar.codeBlock'), icon: 'format/code-block', action: 'codeBlock', shortcut: 'Ctrl+Shift+C' },
  { name: t('markdown.toolbar.color'), icon: 'format/color', action: 'openColorPicker', shortcut: 'Ctrl+Shift+O' },
  { name: t('markdown.toolbar.footnote'), icon: 'format/footnote', action: 'footnote', shortcut: 'Ctrl+Shift+F' },
]);

const structureTools = computed<ToolItem[]>(() => [
  { name: t('markdown.toolbar.heading'), icon: 'format/h1', action: 'h1', shortcut: 'Ctrl+[1-6]' },
  { name: t('markdown.toolbar.quote'), icon: 'format/quote', action: 'quote', shortcut: 'Ctrl+Shift+.' },
  { name: t('markdown.toolbar.bulletList'), icon: 'format/list-bulleted', action: 'list', shortcut: 'Ctrl+Shift+8' },
  { name: t('markdown.toolbar.numberedList'), icon: 'format/list-ordered', action: 'orderedList', shortcut: 'Ctrl+Shift+7' },
  { name: t('markdown.toolbar.taskList'), icon: 'format/task-list', action: 'taskList', shortcut: 'Ctrl+Shift+9' },
  { name: t('markdown.toolbar.table'), icon: 'format/table', action: 'gridOrganization', shortcut: 'Ctrl+Alt+T' },
  { name: t('markdown.toolbar.horizontalRule'), icon: 'format/horizontal-rule', action: 'horizontalRule', shortcut: 'Ctrl+Shift+R' },
]);

const actionTools = computed<ToolItem[]>(() => [{ name: t('markdown.toolbar.preview'), icon: 'preview', action: 'preview', shortcut: 'Ctrl+P' }]);
</script>
<style scoped lang="scss">
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 6px;
  width: 100%;
  margin-top: 8px;
  padding: 6px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  background: var(--surface-base);
  box-shadow: var(--shadow-sm);
  transition: box-shadow $transition-base ease;
  user-select: none;

  &:hover {
    box-shadow: var(--shadow-md);
  }
}

.toolbar-group {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.group-buttons {
  display: flex;
  gap: 1px;
  padding: 3px;
  border-radius: var(--radius-sm);
  background: var(--surface-transparent);
}

.toolbar-btn {
  position: relative;
  display: flex;
  justify-content: center;
  align-items: center;
  width: 28px;
  height: 28px;
  margin: 0;
  padding: 0;
  border: none;
  border-radius: 5px;
  background: transparent;
  cursor: pointer;
  transition: background-color 0.15s ease;

  &:hover {
    background: var(--surface-overlay);

    .tooltip {
      opacity: 1;
      visibility: visible;
      transform: translateX(-50%) translateY(0);
    }
  }

  /* Fix clipping for the very first button (Bold) */
  .toolbar-group:first-of-type .group-buttons &:first-child {
    .tooltip {
      transform: translateY(-4px);
      inset-inline-start: 0;

      &::before {
        transform: none;
        inset-inline-start: 9px;
      }
    }

    &:hover .tooltip {
      transform: translateY(0);
    }
  }
}

.btn-primary {
  border: 1px solid var(--border);
  background: var(--primary-bg);

  &:hover {
    border-color: var(--primary);
    background: var(--primary-bg);
  }
}

.btn-accent {
  border: 1px solid var(--border);
  background: var(--surface-raised);

  &:hover {
    border-color: var(--primary);
    background: var(--primary-bg);
  }
}

.btn-ghost {
  opacity: 0.9;

  &:hover {
    background: var(--surface-transparent);
    opacity: 1;
  }
}

.tooltip {
  position: absolute;
  top: calc(100% + 8px);
  left: 50%;
  z-index: 1000;
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border-radius: var(--radius-sm);
  font-size: 11px;
  font-weight: 500;
  color: var(--surface-base);
  white-space: nowrap;
  background: var(--text-inverse);
  box-shadow: var(--shadow-md);
  opacity: 0;
  visibility: hidden;
  transition:
    opacity $transition-base ease,
    transform $transition-base ease,
    visibility $transition-base ease;
  transform: translateX(-50%) translateY(-4px);
  pointer-events: none;

  &::before {
    position: absolute;
    top: -4px;
    left: 50%;
    border-bottom: 5px solid var(--text-inverse);
    transform: translateX(-50%);
    border-inline-end: 5px solid transparent;
    border-inline-start: 5px solid transparent;
    content: '';
  }

  kbd {
    padding: 2px 5px;
    border-radius: 3px;
    font-size: 10px;
  }
}

.toolbar-divider {
  width: 1px;
  height: 24px;
  margin: 0 2px;
  background: var(--border);
  opacity: 0.4;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-inline-start: auto;
}

.stats-badge {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 3px 10px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: linear-gradient(135deg, var(--surface-raised) 0%, var(--surface-overlay) 100%);
}

.stat-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0;
  line-height: 1.1;
}

.stat-value {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
}

.stat-label {
  font-size: 9px;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 0.3px;
}

.stat-divider {
  width: 1px;
  height: 20px;
  background: var(--border);
}

.action-buttons {
  display: flex;
  gap: 3px;
  padding: 3px;
  border-radius: var(--radius-sm);
  background: var(--surface-transparent);

  /* Fix clipping for right-aligned buttons */
  .toolbar-btn {
    .tooltip {
      transform: translateY(-4px);
      inset-inline: auto 0;

      &::before {
        transform: none;
        inset-inline: auto 9px;
      }
    }

    &:hover .tooltip {
      transform: translateY(0);
    }
  }
}

.action-divider {
  align-self: center;
  width: 1px;
  height: 18px;
  margin: 0 2px;
  background: var(--border);
  opacity: 0.5;
}

.category-select {
  min-width: 110px;
  border-radius: var(--radius-sm);
  background: var(--surface-base);
}

@media (width <= 900px) {
  .toolbar {
    gap: 4px;
    padding: 6px 8px;
  }

  .toolbar-btn {
    width: 28px;
    height: 28px;
  }

  .stats-badge {
    padding: 4px 8px;
  }

  .stat-value {
    font-size: 11px;
  }

  .stat-label {
    font-size: 8px;
  }
}

@media (width <= 700px) {
  .toolbar-divider {
    display: none;
  }

  .toolbar-group {
    flex-direction: row;
  }

  .stats-badge {
    display: none;
  }
}
</style>
