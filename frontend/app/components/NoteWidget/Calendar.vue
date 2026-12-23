<template>
  <div class="calendar-widget">
    <div class="calendar-nav">
      <AppBtnIcon
        type="button"
        class="no-print"
        icon="left_arrow"
        display="sm"
        :aria-label="t('markdown.widgets.calendar.previousMonth')"
        @click="moveMonth(-1)"
      />
      <span class="calendar-month">{{ monthLabel }}</span>
      <AppBtnIcon type="button" class="no-print" icon="right_arrow" display="sm" :aria-label="t('markdown.widgets.calendar.nextMonth')" @click="moveMonth(1)" />
      <AppButton type="link" small class="no-print" @click="goToToday">{{ t('time.today') }}</AppButton>
    </div>

    <div class="calendar-grid">
      <span v-for="weekday in weekdays" :key="weekday" class="calendar-weekday">{{ weekday }}</span>
      <button
        v-for="day in days"
        :key="day.key"
        type="button"
        class="calendar-day"
        :class="{ outside: day.outside, today: day.key === todayKey, selected: day.key === selectedKey }"
        :aria-label="day.label"
        :aria-pressed="day.key === selectedKey"
        @click="selectedKey = day.key"
      >
        {{ day.number }}
        <span v-if="datesWithEvents.has(day.key)" class="calendar-dot" />
      </button>
    </div>

    <div class="calendar-events">
      <span class="calendar-selected">{{ selectedLabel }}</span>
      <span v-if="!selectedEvents.length" class="calendar-empty">{{ t('markdown.widgets.calendar.noEvents') }}</span>
      <div v-for="(event, index) in selectedEvents" :key="index" class="calendar-event">
        <span v-if="event.time" class="calendar-time">{{ event.time }}</span>
        <span v-if="readonly" class="calendar-title">{{ event.title }}</span>
        <input
          v-else
          class="calendar-title"
          :value="event.title"
          :aria-label="t('markdown.widgets.calendar.event')"
          @change="inputEvent => renameEvent(event, inputEvent)"
          @keydown.enter="keyEvent => (keyEvent.target as HTMLElement).blur()"
        />
        <AppBtnIcon
          v-if="!readonly"
          type="button"
          class="no-print"
          icon="close"
          display="sm"
          :aria-label="t('common.actions.delete')"
          @click="removeEvent(event)"
        />
      </div>

      <form v-if="!readonly" class="calendar-form no-print" @submit.prevent="addEvent">
        <input v-model="draftTime" type="time" class="calendar-time-input" :aria-label="t('markdown.widgets.calendar.time')" />
        <input v-model="draftTitle" :placeholder="t('markdown.widgets.calendar.add')" :aria-label="t('markdown.widgets.calendar.add')" />
        <AppBtnIcon type="submit" icon="plus" display="md" :aria-label="t('markdown.widgets.calendar.add')" />
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { getMonthDays, sortEvents, toDateKey, type CalendarData, type CalendarEvent } from '~/helpers/widgets/calendar';

const props = defineProps<{ data: CalendarData; readonly: boolean }>();
const emit = defineEmits<{ (e: 'update', data: CalendarData): void }>();

const { t, locale } = useI18nT();

const today = new Date();
const todayKey = toDateKey(today);
const visibleMonth = ref(new Date(today.getFullYear(), today.getMonth(), 1));
const selectedKey = ref(todayKey);
const draftTitle = ref('');
const draftTime = ref('');

const monthDays = computed(() => getMonthDays(visibleMonth.value.getFullYear(), visibleMonth.value.getMonth()));
const monthLabel = computed(() => visibleMonth.value.toLocaleDateString(locale.value, { month: 'long', year: 'numeric' }));
const weekdays = computed(() => monthDays.value.slice(0, 7).map(day => day.toLocaleDateString(locale.value, { weekday: 'short' })));
const selectedLabel = computed(() => formatLongDate(new Date(`${selectedKey.value}T00:00:00`)));
const datesWithEvents = computed(() => new Set(props.data.events.map(event => event.date)));
const selectedEvents = computed(() => sortEvents(props.data.events.filter(event => event.date === selectedKey.value)));

const days = computed(() =>
  monthDays.value.map(day => ({
    key: toDateKey(day),
    number: day.getDate(),
    label: formatLongDate(day),
    outside: day.getMonth() !== visibleMonth.value.getMonth(),
  })),
);

function formatLongDate(date: Date): string {
  return date.toLocaleDateString(locale.value, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
}

function moveMonth(offset: number) {
  visibleMonth.value = new Date(visibleMonth.value.getFullYear(), visibleMonth.value.getMonth() + offset, 1);
}

function goToToday() {
  visibleMonth.value = new Date(today.getFullYear(), today.getMonth(), 1);
  selectedKey.value = todayKey;
}

const updateEvents = (events: CalendarEvent[]) => emit('update', { ...props.data, events: sortEvents(events) });

function addEvent() {
  const title = draftTitle.value.trim();
  if (!title) return;
  const event = { date: selectedKey.value, time: draftTime.value, title };
  draftTitle.value = '';
  draftTime.value = '';
  updateEvents([...props.data.events, event]);
}

function removeEvent(target: CalendarEvent) {
  updateEvents(props.data.events.filter(event => event !== target));
}

function renameEvent(target: CalendarEvent, inputEvent: Event) {
  const title = (inputEvent.target as HTMLInputElement).value.trim();
  if (title) updateEvents(props.data.events.map(event => (event === target ? { ...event, title } : event)));
  else removeEvent(target);
}
</script>

<style scoped lang="scss">
.calendar-nav {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
}

.calendar-month {
  min-width: 130px;
  font-weight: 600;
  text-align: center;
  text-transform: capitalize;
}

.calendar-grid {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 2px;
}

.calendar-weekday {
  padding: 4px 0;
  font-size: 0.75rem;
  color: var(--text-secondary);
  text-align: center;
}

.calendar-day {
  position: relative;
  height: 36px;
  padding: 0;
  border: 1px solid transparent;
  font-size: 0.85rem;

  &:hover {
    background: var(--surface-raised);
  }

  &.outside {
    opacity: 0.4;
  }

  &.today {
    font-weight: 700;
    color: var(--primary);
  }

  &.selected {
    border-color: var(--primary);
    background: var(--primary-bg);
  }
}

.calendar-dot {
  position: absolute;
  bottom: 4px;
  left: 50%;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--primary);
  transform: translateX(-50%);
}

.calendar-events {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
}

.calendar-selected {
  font-weight: 600;
}

.calendar-empty,
.calendar-time {
  color: var(--text-secondary);
}

.calendar-event,
.calendar-form {
  display: flex;
  align-items: center;
  gap: 6px;
}

.calendar-title {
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

.calendar-time-input {
  flex-shrink: 0;
  width: 120px;
}
</style>
