<template>
  <div class="progress">
    <div class="progress-track" role="progressbar" :aria-valuenow="value" aria-valuemin="0" :aria-valuemax="max">
      <div class="progress-bar" :style="{ width: `${percentage}%` }" />
    </div>
    <span class="progress-label">{{ value }} / {{ max }}</span>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{ value: number; max: number }>();

const percentage = computed(() => (props.max > 0 ? Math.min(100, Math.max(0, (props.value / props.max) * 100)) : 0));
</script>

<style scoped lang="scss">
.progress {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 6px;
}

.progress-track {
  flex: 1;
  height: 6px;
  border-radius: var(--radius-sm);
  background: var(--surface-overlay);
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  border-radius: inherit;
  background: var(--primary);
  transition: width $transition-base ease;
}

.progress-label {
  font-size: 0.8rem;
  color: var(--text-secondary);
  font-variant-numeric: tabular-nums;
}
</style>
