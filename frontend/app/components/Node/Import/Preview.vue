<template>
  <div class="node-item">
    <AppCheck v-if="selectable" :checked="selected" @change="toggleSelection" />
    <div class="doc-info">
      <Icon :name="resolveIcon(node)" display="xl" :class="['icon', getAppAccent(node.color, true)]" />
      <div class="doc-details">
        <span class="doc-name">{{ node.name }}</span>
        <span class="doc-meta">
          {{ getRoleName(node.role) }}
          <span v-if="node.description" class="separator">•</span>
          {{ node.description || '' }}
        </span>
      </div>
    </div>
    <div class="comparison">
      <div v-if="existingNode" class="version current">
        <span class="version-label">{{ t('import.tabs.current') }}</span>
        <span class="version-date">{{ numericDate(existingNode?.updated_timestamp) }}</span>
      </div>
      <div class="version backup">
        <span class="version-label">{{ t('import.tabs.backup') }}</span>
        <span class="version-date">{{ numericDate(node.updated_timestamp) }}</span>
      </div>
    </div>
    <div v-if="allowSingleImport" class="doc-actions">
      <AppButton type="primary" size="sm" :disabled="isImporting" @click="importSingle">
        {{ t('import.tabs.importFromBackup') }}
      </AppButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { resolveIcon, getRoleName } from '~/helpers/node';
import type { DB_Node } from '~/stores';

const props = withDefaults(defineProps<{ node: DB_Node; selectable: boolean; selected?: boolean; isImporting?: boolean; allowSingleImport?: boolean }>(), {
  allowSingleImport: true,
});

const emit = defineEmits<{
  (e: 'toggleSelection' | 'importSingle'): void;
}>();

const nodesStore = useNodesStore();

const { t } = useI18nT();
const { numericDate } = useDateFormatters();
const { getAppAccent } = useAppColors();

const existingNode = computed(() => nodesStore.getById(props.node.id));

const toggleSelection = () => emit('toggleSelection');
const importSingle = () => emit('importSingle');
</script>

<style scoped lang="scss">
.node-item {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 1rem;
  width: 100%;
  padding: 0.75rem;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
}

.doc-info {
  display: flex;
  flex: 1;
  align-items: center;
  gap: 0.75rem;
  min-width: 0;
}

.icon {
  padding: 4px;
  border-radius: var(--radius-md);
  margin-inline-end: 10px;
}

.doc-details {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.doc-name {
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
  overflow: hidden;
}

.doc-meta {
  font-size: 0.75rem;
  color: var(--text-primary);

  .separator {
    margin: 0 0.25rem;
  }
}

.comparison {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.25rem 0.5rem;
  border-radius: var(--radius-sm);
  font-size: 0.75rem;
  background: var(--surface-base);

  .version {
    display: flex;
    flex-direction: column;
    align-items: center;

    .version-label {
      font-size: 0.65rem;
      font-weight: 500;
      text-transform: uppercase;
    }

    .version-date {
      color: var(--text-primary);
    }

    &.backup .version-date {
      color: var(--primary);
    }
  }
}
</style>
