<template>
  <div class="syntax-widgets">
    <p>
      Add interactive components to your notes with the <strong>{{ t('markdown.toolbar.widget') }}</strong> button of the editor toolbar, or by writing a
      <code>```widget:type</code> block containing JSON.
    </p>
    <ul>
      <li><strong>Edit:</strong> use the widget directly in the note or in the editor preview. Changes are written to the Markdown of the note.</li>
      <li><strong>Rename:</strong> click the title of the widget.</li>
      <li><strong>Delete:</strong> use the trash button, or remove the block from the text.</li>
      <li><strong>Public pages:</strong> widgets are displayed in read-only mode.</li>
    </ul>
    <p>Try the examples below: the Markdown is updated as you use the widget. Nothing is saved here, and deleting an example resets it.</p>

    <section v-for="widget in noteWidgets" :key="widget.type">
      <h3><Icon :name="widget.icon" fill="var(--primary)" /> {{ t(widget.nameKey) }}</h3>
      <p>
        {{ t(widget.descriptionKey) }} — <code>```widget:{{ widget.type }}</code>
      </p>
      <ul v-if="guides[widget.type]">
        <li v-for="field in guides[widget.type]?.fields" :key="field.name">
          <code>{{ field.name }}</code> : {{ field.description }}
        </li>
      </ul>
      <NoteWidgetExample :type="widget.type" :example="widget.parseData(guides[widget.type]?.example ?? {})" />
    </section>
  </div>
</template>

<script setup lang="ts">
import NoteWidgetExample from './NoteWidget/Example.vue';
import { toDateKey } from '~/helpers/widgets/calendar';
import { noteWidgets } from '~/helpers/widgets/registry';

interface WidgetGuide {
  fields: { name: string; description: string }[];
  example: Record<string, unknown>;
}

const { t } = useI18nT();

const today = toDateKey(new Date());

const guides: Record<string, WidgetGuide> = {
  todo: {
    fields: [
      { name: 'title', description: 'name displayed at the top of the widget' },
      { name: 'items', description: 'list of tasks, each with a "text" and a "done" state (true or false)' },
    ],
    example: {
      title: 'Project launch',
      items: [
        { text: 'Write the specifications', done: true },
        { text: 'Prepare the presentation', done: false },
      ],
    },
  },
  calendar: {
    fields: [
      { name: 'title', description: 'name displayed at the top of the widget' },
      { name: 'events', description: 'list of events, each with a "date" (YYYY-MM-DD), an optional "time" (HH:MM) and a "title"' },
      { name: 'sources', description: 'calendars imported from an iCalendar file or link (.ics), managed with the import button of the calendar' },
    ],
    example: {
      title: 'Team schedule',
      events: [
        { date: today, time: '09:30', title: 'Weekly meeting' },
        { date: today, time: '14:00', title: 'Design review' },
      ],
    },
  },
  counter: {
    fields: [
      { name: 'title', description: 'name displayed at the top of the widget' },
      { name: 'value', description: 'current value' },
      { name: 'goal', description: 'target used by the progress bar, 0 to hide it' },
    ],
    example: { title: 'Books read', value: 7, goal: 12 },
  },
};
</script>

<style scoped lang="scss">
h3 {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-top: 1.5rem;
  font-size: 1.1rem;
}

code {
  padding: 0.2rem 0.4rem;
  border-radius: var(--radius-xs);
  font-family: $font-mono;
  font-size: 0.8rem;
}
</style>
