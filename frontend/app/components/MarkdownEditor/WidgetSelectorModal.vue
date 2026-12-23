<template>
  <div>
    <EditorAppHeader icon="widgets" :title="t('markdown.widgets.title')" :subtitle="t('markdown.widgets.subtitle')" />

    <div class="widget-list">
      <button v-for="widget in noteWidgets" :key="widget.type" type="button" class="widget-option" @click="selectWidget(widget)">
        <Icon :name="widget.icon" display="xl" fill="var(--primary)" />
        <span class="widget-text">
          <span class="widget-name">{{ t(widget.nameKey) }}</span>
          <span class="widget-description">{{ t(widget.descriptionKey) }}</span>
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import EditorAppHeader from './EditorAppHeader.vue';
import { noteWidgets } from '~/helpers/widgets/registry';
import { serializeWidget } from '~/helpers/widgets/source';
import type { WidgetDefinition } from '~/helpers/widgets/types';

const { t } = useI18nT();
const props = defineProps<{ onWidgetSelect: (source: string) => void }>();
const emit = defineEmits<{ (e: 'close'): void }>();

function selectWidget(widget: WidgetDefinition) {
  props.onWidgetSelect(serializeWidget(widget.type, widget.parseData({})));
  emit('close');
}
</script>

<style scoped lang="scss">
.widget-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 16px;
}

.widget-option {
  display: flex;
  align-items: center;
  gap: 14px;
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  text-align: left;
  transition:
    border-color $transition-base ease,
    background-color $transition-base ease;

  &:hover {
    border-color: var(--primary);
    background: var(--surface-raised);
  }
}

.widget-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.widget-name {
  font-weight: 600;
  color: var(--text-primary);
}

.widget-description {
  font-size: 0.85rem;
  color: var(--text-secondary);
}
</style>
