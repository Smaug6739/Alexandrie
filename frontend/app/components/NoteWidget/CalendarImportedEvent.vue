<template>
  <div class="imported-event">
    <button type="button" class="imported-summary" :aria-expanded="expanded" @click="expanded = !expanded">
      <span class="imported-time">{{ timeLabel }}</span>
      <span class="imported-title">{{ entry.event.title || t('markdown.widgets.calendar.event') }}</span>
      <span v-if="entry.event.location" class="imported-location">{{ entry.event.location }}</span>
    </button>

    <div v-if="expanded" class="imported-details">
      <span class="detail"><Icon name="clock" display="sm" />{{ periodLabel }}</span>
      <span v-if="entry.event.location" class="detail"><Icon name="location" display="sm" />{{ entry.event.location }}</span>
      <span class="detail"><Icon name="calendar" display="sm" />{{ entry.sourceName }}</span>
      <p v-if="entry.event.description" class="imported-description">{{ entry.event.description }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { getDayPosition, type CalendarEntry } from '~/helpers/widgets/ics/entries';

const props = defineProps<{ entry: CalendarEntry; dayKey: string }>();

const { t, locale } = useI18nT();

const expanded = ref(false);

const timeLabel = computed(() => {
  const { startsToday, endsToday } = getDayPosition(props.entry, props.dayKey);
  const start = formatTime(props.entry.start);
  const end = formatTime(props.entry.end);
  if (startsToday && endsToday) return start === end ? start : `${start} – ${end}`;
  if (startsToday) return `${start} →`;
  return endsToday ? `→ ${end}` : t('markdown.widgets.calendar.ics.allDay');
});

const periodLabel = computed(() => {
  const { start, end, allDay } = props.entry;
  const format = new Intl.DateTimeFormat(locale.value, allDay ? { dateStyle: 'long' } : { dateStyle: 'long', timeStyle: 'short' });
  return format.formatRange(start, allDay ? new Date(end.getTime() - 1) : end);
});

function formatTime(date: Date): string {
  return date.toLocaleTimeString(locale.value, { hour: '2-digit', minute: '2-digit' });
}
</script>

<style scoped lang="scss">
.imported-event {
  border-left: 3px solid var(--green);
  border-radius: var(--radius-sm);
  background: var(--green-bg);
}

.imported-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 2px 8px;
  width: 100%;
  padding: 5px 8px;
  text-align: left;
}

.imported-time,
.imported-location {
  font-size: 0.85rem;
  color: var(--text-secondary);
}

.imported-title {
  flex: 1;
  min-width: 120px;
  overflow-wrap: anywhere;
}

.imported-details {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 4px 8px 8px;
  font-size: 0.85rem;
}

.detail {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow-wrap: anywhere;
}

.imported-description {
  margin: 0;
  white-space: pre-line;
  overflow-wrap: anywhere;
}
</style>
