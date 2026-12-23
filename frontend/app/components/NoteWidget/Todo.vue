<template>
  <div class="todo-widget">
    <NoteWidgetProgress v-if="data.items.length" :value="doneCount" :max="data.items.length" />

    <div v-for="(item, index) in data.items" :key="index" class="todo-item" :class="{ done: item.done }">
      <AppCheck :model-value="item.done" :class="{ locked: readonly }" @update:model-value="done => updateItem(index, { done })" />
      <span v-if="readonly" class="todo-text">{{ item.text }}</span>
      <input
        v-else
        class="todo-text"
        :value="item.text"
        :aria-label="t('markdown.widgets.todo.item')"
        @change="event => renameItem(index, event)"
        @keydown.enter="event => (event.target as HTMLElement).blur()"
      />
      <AppBtnIcon
        v-if="!readonly"
        type="button"
        class="no-print"
        icon="close"
        display="sm"
        :aria-label="t('common.actions.delete')"
        @click="removeItem(index)"
      />
    </div>

    <form v-if="!readonly" class="todo-form no-print" @submit.prevent="addItem">
      <input v-model="draft" :placeholder="t('markdown.widgets.todo.add')" :aria-label="t('markdown.widgets.todo.add')" />
      <AppBtnIcon type="submit" icon="plus" display="md" :aria-label="t('markdown.widgets.todo.add')" />
    </form>
  </div>
</template>

<script setup lang="ts">
import NoteWidgetProgress from './Progress.vue';
import type { TodoData, TodoItem } from '~/helpers/widgets/todo';

const props = defineProps<{ data: TodoData; readonly: boolean }>();
const emit = defineEmits<{ (e: 'update', data: TodoData): void }>();

const { t } = useI18nT();

const draft = ref('');
const doneCount = computed(() => props.data.items.filter(item => item.done).length);

const updateItems = (items: TodoItem[]) => emit('update', { ...props.data, items });

function updateItem(index: number, changes: Partial<TodoItem>) {
  if (props.readonly) return;
  updateItems(props.data.items.map((item, position) => (position === index ? { ...item, ...changes } : item)));
}

function removeItem(index: number) {
  updateItems(props.data.items.filter((_, position) => position !== index));
}

function renameItem(index: number, event: Event) {
  const text = (event.target as HTMLInputElement).value.trim();
  if (text) updateItem(index, { text });
  else removeItem(index);
}

function addItem() {
  const text = draft.value.trim();
  if (!text) return;
  draft.value = '';
  updateItems([...props.data.items, { text, done: false }]);
}
</script>

<style scoped lang="scss">
.todo-widget {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.todo-item {
  display: flex;
  align-items: center;
  gap: 6px;

  &.done .todo-text {
    color: var(--text-secondary);
    text-decoration: line-through;
  }
}

.todo-text {
  flex: 1;
  min-width: 0;
  padding: 4px 6px;
  border: 1px solid transparent;
  background: transparent;
  overflow-wrap: anywhere;

  &:is(input):hover,
  &:is(input):focus {
    border-color: var(--border);
  }
}

.locked {
  pointer-events: none;
}

.todo-form {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 6px;
}
</style>
