<template>
  <div>
    <NoteWidgetProgress v-if="data.goal > 0" :value="data.value" :max="data.goal" />

    <div class="counter-controls">
      <AppButton v-if="!readonly" type="secondary" class="no-print" :aria-label="t('markdown.widgets.counter.decrement')" @click="updateValue(data.value - 1)">
        −
      </AppButton>
      <span class="counter-value">{{ data.value }}</span>
      <AppButton v-if="!readonly" type="secondary" class="no-print" :aria-label="t('markdown.widgets.counter.increment')" @click="updateValue(data.value + 1)">
        +
      </AppButton>
      <AppBtnIcon v-if="!readonly" type="button" class="no-print" icon="reset" display="sm" :aria-label="t('common.actions.reset')" @click="updateValue(0)" />
      <label v-if="!readonly" class="counter-goal no-print">
        {{ t('markdown.widgets.counter.goal') }}
        <input type="number" min="0" :value="data.goal || ''" @change="updateGoal" />
      </label>
    </div>
  </div>
</template>

<script setup lang="ts">
import NoteWidgetProgress from './Progress.vue';
import type { CounterData } from '~/helpers/widgets/counter';

const props = defineProps<{ data: CounterData; readonly: boolean }>();
const emit = defineEmits<{ (e: 'update', data: CounterData): void }>();

const { t } = useI18nT();

const updateValue = (value: number) => emit('update', { ...props.data, value });

function updateGoal(event: Event) {
  const goal = Number((event.target as HTMLInputElement).value);
  emit('update', { ...props.data, goal: Number.isFinite(goal) ? Math.max(0, goal) : 0 });
}
</script>

<style scoped lang="scss">
.counter-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.counter-value {
  min-width: 48px;
  font-size: 1.5rem;
  font-weight: 700;
  color: var(--text-primary);
  text-align: center;
  font-variant-numeric: tabular-nums;
}

.counter-goal {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
  color: var(--text-secondary);

  input {
    width: 90px;
  }
}
</style>
