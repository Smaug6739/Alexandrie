<template>
  <div class="calendar-import">
    <input ref="fileInput" type="file" accept=".ics,.ical,text/calendar" hidden @change="selectFile" />
    <AppButton type="secondary" small :disabled="busy" @click="fileInput?.click()">
      <Icon name="import" display="sm" />
      {{ t('markdown.widgets.calendar.ics.addFile') }}
    </AppButton>

    <form class="import-form" @submit.prevent="submitUrl">
      <input
        v-model="url"
        type="text"
        inputmode="url"
        autocomplete="off"
        placeholder="https://…/calendar.ics"
        :aria-label="t('markdown.widgets.calendar.ics.url')"
        :disabled="busy"
      />
      <AppButton type="primary" small :disabled="busy || !url.trim()">{{ t('markdown.widgets.calendar.ics.addUrl') }}</AppButton>
    </form>

    <template v-if="url.trim()">
      <AppCheck v-model="keepSynced">{{ t('markdown.widgets.calendar.ics.keepSynced') }}</AppCheck>
      <p class="import-hint">{{ t('markdown.widgets.calendar.ics.privacy') }}</p>
    </template>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  busy: boolean;
  importFile: (file: File) => Promise<boolean>;
  importUrl: (url: string, keepSynced: boolean) => Promise<boolean>;
}>();

const { t } = useI18nT();

const fileInput = ref<HTMLInputElement>();
const url = ref('');
const keepSynced = ref(true);

function selectFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (file) props.importFile(file);
  input.value = '';
}

async function submitUrl() {
  if (await props.importUrl(url.value, keepSynced.value)) url.value = '';
}
</script>

<style scoped lang="scss">
.calendar-import {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.import-form {
  display: flex;
  align-items: center;
  gap: 6px;

  input {
    flex: 1;
    min-width: 0;
  }
}

.import-hint {
  margin: 0;
  font-size: 0.8rem;
  color: var(--text-secondary);
}
</style>
