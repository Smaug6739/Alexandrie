<template>
  <section class="note-widget-host" @keydown="handleKeydown" @contextmenu.stop>
    <div class="widget-header">
      <Icon :name="definition?.icon ?? 'warning'" display="sm" fill="var(--primary)" />
      <input
        v-if="data && !readonly"
        class="widget-title"
        :value="data.title"
        :placeholder="widgetName"
        :aria-label="t('markdown.widgets.titleLabel')"
        @change="updateTitle"
        @keydown.enter="blurTarget"
      />
      <span v-else class="widget-title">{{ data?.title || widgetName }}</span>

      <div v-if="!readonly" class="widget-actions no-print">
        <template v-if="confirmingRemoval">
          <AppButton type="danger" small @click="emit('remove')">{{ t('common.actions.delete') }}</AppButton>
          <AppButton type="link" small @click="confirmingRemoval = false">{{ t('common.actions.cancel') }}</AppButton>
        </template>
        <AppBtnIcon v-else type="button" icon="delete" display="sm" :aria-label="t('markdown.widgets.remove')" @click="confirmingRemoval = true" />
      </div>
    </div>

    <component :is="definition.component" v-if="definition && data" :data="data" :readonly="readonly" @update="update" />
    <p v-else class="widget-error">{{ definition ? t('markdown.widgets.invalidData') : t('markdown.widgets.unknownType', { type }) }}</p>
  </section>
</template>

<script setup lang="ts">
import { getWidgetDefinition } from '~/helpers/widgets/registry';
import type { WidgetData } from '~/helpers/widgets/types';

const props = defineProps<{ type: string; source: string; readonly: boolean }>();
const emit = defineEmits<{
  (e: 'update', data: WidgetData): void;
  (e: 'remove'): void;
}>();

const { t } = useI18nT();

const definition = computed(() => getWidgetDefinition(props.type));
const widgetName = computed(() => (definition.value ? t(definition.value.nameKey) : props.type));
const data = shallowRef<WidgetData | null>(null);
const confirmingRemoval = ref(false);

let pointerPressed = false;
let hasPendingUpdate = false;

function parseSource(): WidgetData | null {
  if (!definition.value) return null;
  try {
    return definition.value.parseData(JSON.parse(props.source.trim() || '{}'));
  } catch {
    return null;
  }
}

function flushUpdate() {
  if (!hasPendingUpdate || !data.value) return;
  hasPendingUpdate = false;
  emit('update', data.value);
}

function update(next: WidgetData) {
  data.value = next;
  hasPendingUpdate = true;
  if (!pointerPressed) flushUpdate();
}

function updateTitle(event: Event) {
  if (!data.value) return;
  update({ ...data.value, title: (event.target as HTMLInputElement).value.trim() });
}

function blurTarget(event: KeyboardEvent) {
  (event.target as HTMLElement).blur();
}

function handleKeydown(event: KeyboardEvent) {
  if (event.ctrlKey || event.metaKey) return;
  event.stopPropagation();
  if (event.key === 'Escape') blurTarget(event);
}

function handlePointerDown() {
  pointerPressed = true;
}

function handlePointerRelease() {
  pointerPressed = false;
  setTimeout(flushUpdate);
}

watch(
  () => [props.type, props.source],
  () => {
    if (!hasPendingUpdate) data.value = parseSource();
  },
  { immediate: true },
);

onMounted(() => {
  window.addEventListener('pointerdown', handlePointerDown, true);
  window.addEventListener('pointerup', handlePointerRelease, true);
  window.addEventListener('pointercancel', handlePointerRelease, true);
});

onBeforeUnmount(() => {
  window.removeEventListener('pointerdown', handlePointerDown, true);
  window.removeEventListener('pointerup', handlePointerRelease, true);
  window.removeEventListener('pointercancel', handlePointerRelease, true);
});
</script>

<style scoped lang="scss">
.note-widget-host {
  margin: 1rem 0;
  padding: 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-lg);
  font-size: 0.9rem;
  line-height: 1.5;
  color: var(--text-body);
  background: var(--surface-base);
  box-shadow: var(--shadow-sm);
  break-inside: avoid;
}

.widget-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}

.widget-title {
  flex: 1;
  min-width: 0;
  padding: 4px 6px;
  border: 1px solid transparent;
  font-weight: 600;
  color: var(--text-primary);
  background: transparent;

  &:is(input):hover,
  &:is(input):focus {
    border-color: var(--border);
  }
}

.widget-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.widget-error {
  margin: 0;
  color: var(--red);
}
</style>
