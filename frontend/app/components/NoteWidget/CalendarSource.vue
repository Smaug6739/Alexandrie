<template>
  <li class="calendar-source">
    <Icon :name="source.kind === 'url' ? 'link' : 'file'" display="sm" />
    <div class="source-text">
      <span class="source-name">{{ source.name }}</span>
      <span class="source-detail">{{ t('markdown.widgets.calendar.ics.updated', { date: updatedLabel }) }}</span>
      <span v-if="status?.error" class="source-error">{{ t(`markdown.widgets.calendar.ics.errors.${status.error}`) }}</span>
      <span v-else-if="isUnlinked" class="source-detail">{{ t('markdown.widgets.calendar.ics.linkMissing') }}</span>
    </div>
    <AppBtnIcon
      v-if="status?.linked"
      type="button"
      icon="refresh"
      display="sm"
      :disabled="busy"
      :aria-label="t('markdown.widgets.calendar.ics.refresh')"
      :title="t('markdown.widgets.calendar.ics.refresh')"
      @click="emit('refresh')"
    />
    <template v-if="confirmingRemoval">
      <AppButton type="danger" small @click="emit('remove')">{{ t('common.actions.delete') }}</AppButton>
      <AppButton type="link" small @click="confirmingRemoval = false">{{ t('common.actions.cancel') }}</AppButton>
    </template>
    <AppBtnIcon
      v-else
      type="button"
      icon="delete"
      display="sm"
      :aria-label="t('markdown.widgets.calendar.ics.remove')"
      :title="t('markdown.widgets.calendar.ics.remove')"
      @click="confirmingRemoval = true"
    />
  </li>
</template>

<script setup lang="ts">
import type { CalendarSourceStatus } from '~/composables/useCalendarSources';
import type { CalendarSource } from '~/helpers/widgets/ics/types';

const props = defineProps<{ source: CalendarSource; status?: CalendarSourceStatus; busy: boolean }>();
const emit = defineEmits<{ (e: 'refresh' | 'remove'): void }>();

const { t, locale } = useI18nT();

const confirmingRemoval = ref(false);

const isUnlinked = computed(() => props.source.kind === 'url' && !props.status?.linked);
const updatedLabel = computed(() => {
  const updatedAt = Date.parse(props.source.updatedAt) || 0;
  const date = new Date(Math.max(updatedAt, props.status?.checkedAt ?? 0));
  return date.toLocaleString(locale.value, { dateStyle: 'medium', timeStyle: 'short' });
});
</script>

<style scoped lang="scss">
.calendar-source {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
}

.source-text {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.source-name {
  font-weight: 600;
  overflow-wrap: anywhere;
}

.source-detail {
  font-size: 0.8rem;
  color: var(--text-secondary);
}

.source-error {
  font-size: 0.8rem;
  color: var(--red);
}
</style>
