<template>
  <div>
    <h2 class="page-title">{{ t('settings.exports.title') }}</h2>
    <p class="page-subtitle">{{ t('settings.exports.subtitle') }}</p>

    <div class="main">
      <!-- Export Options -->
      <div class="options-section">
        <h3>{{ t('settings.exports.options') }}</h3>
        <div class="options-grid">
          <AppCheck v-model="options.includeFrontMatter">
            <span class="option-label">
              <Icon name="layers" display="sm" />
              {{ t('settings.exports.includeFrontMatter') }}
            </span>
          </AppCheck>
          <p class="option-hint">{{ t('settings.exports.includeFrontMatterHint') }}</p>
          <AppCheck v-model="options.includeAttachments">
            <span class="option-label">
              <Icon name="image" display="sm" />
              {{ t('settings.exports.includeAttachments') }}
            </span>
          </AppCheck>
          <p class="option-hint">{{ t('settings.exports.includeAttachmentsHint') }}</p>
        </div>
      </div>

      <!-- Start Export Button -->
      <AppButton type="primary" :disabled="isProcessing" @click="startExport">
        <Icon v-if="!isProcessing" name="markdown" display="sm" />
        {{ isProcessing ? t('settings.exports.creatingExport') : t('settings.exports.createExport') }}
      </AppButton>
      <LoaderSpinner v-if="isProcessing" />

      <!-- Progress Section -->
      <div v-if="currentJob" class="progress-section">
        <div class="progress-header">
          <span class="status-badge" :class="currentJob.status">{{ statusLabel }}</span>
          <span v-if="currentJob.status === 'processing'" class="progress-percent"> {{ currentJob.progress }}% </span>
        </div>

        <div v-if="currentJob.status === 'processing'" class="progress-bar-container">
          <div class="progress-bar" :style="{ width: currentJob.progress + '%' }"></div>
        </div>

        <p class="progress-message">{{ currentJob.message }}</p>

        <AppButton v-if="isProcessing" type="secondary" @click="cancelExport">
          <Icon name="close" display="sm" />
          {{ t('common.actions.cancel') }}
        </AppButton>

        <div v-if="currentJob.status === 'failed' && currentJob.error" class="error-message">
          {{ currentJob.error }}
        </div>
      </div>

      <!-- Download Section -->
      <div v-if="currentJob?.status === 'completed' && currentJob.download_url" class="link-section">
        <p v-if="currentJob.stats" class="stats">
          {{
            t('settings.exports.summary', {
              documents: currentJob.stats.total_documents,
              folders: currentJob.stats.total_folders,
              attachments: currentJob.stats.total_attachments,
            })
          }}
        </p>
        <p v-if="currentJob.stats?.skipped_files?.length" class="skipped">
          <Icon name="warning" :size="14" />
          {{ t('settings.exports.skipped', { count: currentJob.stats.skipped_files.length }) }}
        </p>
        <p class="expiry-notice">
          <Icon name="clock" :size="14" />
          {{ t('settings.exports.expiryNotice', { date: numericDate(currentJob.expires_at || '') }) }}
        </p>
        <div class="actions-row">
          <a :href="currentJob.download_url" download>
            <AppButton type="primary">
              <Icon name="download" display="sm" />
              {{ t('settings.exports.downloadExport') }}
            </AppButton>
          </a>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
type JobStatus = 'pending' | 'processing' | 'completed' | 'failed';

interface ExportJob {
  id: string;
  status: JobStatus;
  progress: number;
  message: string;
  stats?: {
    total_folders: number;
    total_documents: number;
    total_attachments: number;
    total_size_bytes: number;
    skipped_files?: { id: string; name: string; reason: string }[];
  };
  download_url?: string;
  error?: string;
  expires_at?: string;
}

const options = reactive({
  includeFrontMatter: true,
  includeAttachments: true,
});

const { t } = useI18nT();
const { numericDate } = useDateFormatters();
const notifications = useNotifications();

const currentJob = ref<ExportJob | null>(null);
const pollingInterval = ref<ReturnType<typeof setInterval> | null>(null);
const isStarting = ref(false);
let pollGeneration = 0;

const isProcessing = computed(() => isStarting.value || currentJob.value?.status === 'pending' || currentJob.value?.status === 'processing');

const statusLabel = computed(() => {
  const status = currentJob.value?.status;
  return status ? t(`common.status.${status}`) : '';
});

async function startExport() {
  if (isProcessing.value) return;

  const generation = ++pollGeneration;
  stopPolling();
  currentJob.value = null;
  isStarting.value = true;

  try {
    const result = await makeRequest<{ job_id: string }>('export', 'POST', {
      format: 'markdown',
      include_front_matter: options.includeFrontMatter,
      include_attachments: options.includeAttachments,
    });

    if (generation !== pollGeneration) return;

    if (result.status !== 'success' || !result.result?.job_id) {
      fail(result.message);
      return;
    }

    notifications.add({ type: 'success', title: t('settings.exports.notifications.startedTitle'), message: t('settings.exports.notifications.started') });
    startPolling(result.result.job_id, generation);
  } finally {
    isStarting.value = false;
  }
}

async function checkStatus(jobId: string, generation: number) {
  const result = await makeRequest<ExportJob>(`export/${jobId}`, 'GET', {});
  if (generation !== pollGeneration) return;

  if (result.status !== 'success' || !result.result) {
    stopPolling();
    fail(result.message);
    return;
  }
  currentJob.value = result.result;

  if (result.result.status === 'completed') {
    stopPolling();
    notifications.add({ type: 'success', title: t('settings.exports.notifications.completedTitle'), message: t('settings.exports.notifications.completed') });
  } else if (result.result.status === 'failed') {
    stopPolling();
    notifications.add({ type: 'error', title: t('common.errors.generic'), message: result.result.error || result.result.message });
  }
}

function startPolling(jobId: string, generation: number) {
  stopPolling();
  checkStatus(jobId, generation);
  pollingInterval.value = setInterval(() => checkStatus(jobId, generation), 1500);
}

function stopPolling() {
  if (pollingInterval.value) {
    clearInterval(pollingInterval.value);
    pollingInterval.value = null;
  }
}

async function cancelExport() {
  const jobId = currentJob.value?.id;
  if (!jobId) return;

  const generation = ++pollGeneration;
  stopPolling();

  const result = await makeRequest(`export/${jobId}`, 'DELETE', {});
  if (generation !== pollGeneration) return;

  if (result.status !== 'success') {
    notifications.add({
      type: 'error',
      title: t('common.errors.generic'),
      message: result.message || t('settings.exports.notifications.failedToCancel'),
    });
    if (currentJob.value && (currentJob.value.status === 'pending' || currentJob.value.status === 'processing')) {
      startPolling(jobId, ++pollGeneration);
    }
    return;
  }

  notifications.add({ type: 'info', title: t('settings.exports.notifications.canceled') });
  currentJob.value = null;
}

function fail(message?: string) {
  notifications.add({ type: 'error', title: t('common.errors.generic'), message: message || t('common.errors.unknown') });
  currentJob.value = {
    id: '',
    status: 'failed',
    progress: 0,
    message: t('settings.exports.notifications.errorFetching'),
    error: message,
  };
}

onUnmounted(() => {
  pollGeneration++;
  stopPolling();
});
</script>

<style scoped lang="scss">
.main {
  max-width: 600px;
  margin: auto;
  text-align: center;
}

.options-section {
  padding: 1rem;
  text-align: left;

  h3 {
    margin-bottom: 1rem;
    font-size: 1rem;
    color: var(--text-body);
  }
}

.options-grid {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.option-label {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
}

.option-hint {
  margin: -0.5rem 0 0 1.75rem;
  font-size: 0.8rem;
  color: var(--text-secondary);
}

.progress-section {
  padding: 1rem;
  border-radius: var(--radius-sm);
}

.progress-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.75rem;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: var(--radius-sm);
  font-size: 0.875rem;
  font-weight: 500;

  &.pending {
    color: var(--orange);
    background: var(--orange-bg);
  }

  &.processing {
    color: var(--primary);
    background: var(--primary-bg);
  }

  &.completed {
    color: var(--green);
    background: var(--green-bg);
  }

  &.failed {
    color: var(--red);
    background: var(--red-bg);
  }
}

.progress-percent {
  font-weight: 600;
  color: var(--primary);
}

.progress-bar-container {
  width: 100%;
  height: 8px;
  margin-bottom: 0.75rem;
  border-radius: var(--radius-xs);
  background: var(--border);
  overflow: hidden;
}

.progress-bar {
  height: 100%;
  border-radius: var(--radius-xs);
  background: var(--primary);
  transition: width $transition-medium ease;
}

.progress-message {
  margin-bottom: 0.75rem;
  font-size: 1rem;
  font-weight: bold;
  color: var(--text-primary);
}

.error-message {
  margin-top: 0.75rem;
  padding: 0.75rem;
  border-radius: var(--radius-sm);
  color: var(--red);
  text-align: left;
  background: var(--red-bg);
}

.link-section {
  padding: 1rem;
}

.stats {
  margin-bottom: 0.5rem;
  font-size: 0.9rem;
  color: var(--text-body);
}

.skipped,
.expiry-notice {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 0.25rem;
  margin-bottom: 1rem;
  font-size: 0.75rem;
  color: var(--text-primary);
}

.skipped {
  color: var(--orange);
}

.actions-row {
  justify-content: center;
  margin-top: 0.75rem;

  a {
    text-decoration: none;
  }
}
</style>
