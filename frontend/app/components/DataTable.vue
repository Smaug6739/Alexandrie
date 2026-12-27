<template>
  <div class="table">
    <header>
      <input v-model="searchInput" type="text" :placeholder="t('components.dataTable.searchPlaceholder')" />
      <slot v-if="selectedRows.length > 0" name="bulk-actions" :selected="selectedRows"> </slot>
    </header>

    <div class="wrapper">
      <table>
        <thead>
          <tr>
            <th class="selection-heading">
              <input
                type="checkbox"
                aria-label="Select all rows on this page"
                :checked="selectedRows.length === data.length && data.length > 0"
                @change="toggleSelectAll"
              />
            </th>
            <th v-for="header in headers" :key="header.key" scope="col" :class="header.align && `align-${header.align}`">
              <span>{{ header.label }}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(row, index) in data" :key="index" class="data-row">
            <td>
              <input v-model="selectedRows" type="checkbox" :aria-label="`Select row ${paginator.startIndex.value + index}`" :value="row" />
            </td>
            <td v-for="header in headers" :key="header.key" :class="header.align && `align-${header.align}`">
              <span class="cell-label" aria-hidden="true">{{ header.label }}</span>
              <!-- eslint-disable-next-line vue/no-v-html -->
              <span v-if="row[header.key]?.type === 'html'" v-html="row[header.key]?.content" />
              <span v-else-if="row[header.key]?.type === 'slot'">
                <slot :name="header.key" :cell="row[header.key]" />
              </span>
              <span v-else v-text="row[header.key]?.content" />
            </td>
          </tr>

          <!-- Footer -->
          <tr>
            <td :colspan="headers.length + 1" class="footer-cell">
              <footer>
                <p class="page-summary">
                  {{
                    t('components.dataTable.showing', { start: paginator.startIndex.value, end: paginator.endIndex.value, total: paginator.totalItems.value })
                  }}
                  <span class="summary-divider">|</span>
                  <label class="page-size">
                    <span>{{ t('components.dataTable.rowsPerPage') }}</span>
                    <!-- eslint-disable-next-line vue/no-parsing-error -->
                    <select :value="itemsPerPage" @change="(e: Event) => paginator.setMaxPerPage(parseInt((<HTMLSelectElement>e.target)?.value) || 10)">
                      <option value="10">10</option>
                      <option value="30">30</option>
                      <option value="50">50</option>
                      <option value="100">100</option>
                      <option value="250">250</option>
                    </select>
                  </label>
                </p>
                <div class="pagination" role="navigation" aria-label="Pagination">
                  <button type="button" aria-label="Previous page" :disabled="!paginator.hasPrevious()" @click="paginator.previous()">&lt;</button>
                  <button :class="{ active: paginator.currentPage.value === 1 }" @click="paginator.setPage(1)">1</button>
                  <span v-if="shouldShowEllipsisBefore" class="ellipsis">...</span>
                  <button v-for="page in visiblePages" :key="page" :class="{ active: paginator.currentPage.value === page }" @click="paginator.setPage(page)">
                    {{ page }}
                  </button>
                  <span v-if="shouldShowEllipsisAfter" class="ellipsis">...</span>
                  <button
                    v-if="paginator.totalPages.value > 1"
                    :class="{ active: paginator.currentPage.value === paginator.totalPages.value }"
                    @click="paginator.setPage(paginator.totalPages.value)"
                  >
                    {{ paginator.totalPages.value }}
                  </button>
                  <button type="button" aria-label="Next page" :disabled="!paginator.hasNext()" @click="paginator.next()">&gt;</button>
                </div>
              </footer>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { Paginator } from '../helpers/paginator';

const { t } = useI18nT();
const props = defineProps<{ headers: Header[]; rows: Field[] }>();
const itemsPerPage = usePreferencesStore().get('datatableItemsCount');
const searchInput = ref('');

// Pagination + filter
const paginator = new Paginator<Field>(
  computed(() => props.rows),
  itemsPerPage.value || 10,
);
paginator.filter(row => {
  return Object.values(row).some(value => value.content?.toLowerCase().includes(searchInput.value.toLowerCase()));
});
const data = paginator.currentPageItems;

const selectedRows = ref<Field[]>([]);

const toggleSelectAll = () => {
  if (selectedRows.value.length) selectedRows.value = [];
  else selectedRows.value = [...data.value];
};

// Parents can read the selection (e.g. to wire a Delete-key bulk action).
defineExpose({ selectedRows });

// Pagination (visible pages logic)
const maxVisiblePages = 3;
const visiblePages = computed(() => {
  const totalPages = paginator.totalPages.value;
  const currentPage = paginator.currentPage.value;
  const startPage = Math.max(2, currentPage - Math.floor(maxVisiblePages / 2));
  const endPage = Math.min(totalPages - 1, currentPage + Math.floor(maxVisiblePages / 2));
  const pages = Int16Array.from({ length: endPage - startPage + 1 }, (_, index) => startPage + index);
  return pages;
});

const shouldShowEllipsisAfter = computed(() => {
  const lastVisiblePage = visiblePages.value[visiblePages.value.length - 1];
  return lastVisiblePage !== undefined && lastVisiblePage < paginator.totalPages.value - 1;
});
const shouldShowEllipsisBefore = computed(() => {
  const firstVisiblePage = visiblePages.value[0];
  return firstVisiblePage !== undefined && firstVisiblePage > 2;
});

// Types
interface Header {
  key: string;
  label: string;
  align?: 'left' | 'center' | 'right' | 'space-around' | 'space-between';
}
export interface Field<V = unknown> {
  [key: string]: {
    content?: string;
    type: 'html' | 'text' | 'slot' | undefined;
    data?: V;
  };
}
</script>

<style lang="scss" scoped>
.table {
  width: 100%;
  border: 1.5px solid var(--border);
  border-radius: var(--radius-md);
}

header {
  display: flex;
  align-items: center;
  padding: 0 10px;
}

.wrapper {
  width: 100%;
  border-top: 1px solid var(--border);
  overflow-x: auto;
}

table {
  display: table;
  min-width: 100%;
  margin: 0;
  border-color: inherit;
  border-radius: 0;
  border-collapse: collapse;
  table-layout: auto;
}

th,
td {
  > span {
    display: inline-flex;
    align-items: center;
    width: 100%;
  }

  &.align-right > span {
    justify-content: flex-end;
  }

  &.align-center > span {
    justify-content: center;
  }

  &.align-space-around > span {
    justify-content: space-around;
  }

  &.align-space-between > span {
    justify-content: space-between;
  }
}

/* --- ADAPTATIONS SPÉCIFIQUES --- */
th {
  font-size: 13px;
  color: var(--text-primary);
  text-align: start;
  text-transform: uppercase;
  background: var(--surface-transparent);

  &.align-right {
    padding-inline-end: 30px;
  }
}

td {
  color: var(--text-secondary);
  text-align: start; /* Reset */

  &.align-right {
    padding-inline-end: 10px;
  }

  &:has(footer) {
    border-radius: 0 0 var(--radius-md) var(--radius-md);
  }
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
}

button {
  margin: 0 5px;
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  font-size: 1rem;

  &:hover {
    border-color: var(--primary);
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  &.active {
    color: white;
    background-color: var(--primary);
  }
}

footer {
  display: flex;
  justify-content: space-between;
  width: 100%;
}

select {
  max-width: 100px;
  margin: 0;
  padding: 4px 8px;
  margin-inline-start: 10px;
}

input {
  max-width: 300px;
  margin: 8px 5px;
  padding: 0.5rem;
  border: 1px solid var(--border);
  border-radius: 5px;
}

.ellipsis {
  margin: 0 5px;
  color: var(--text-primary);
}

td > .cell-label {
  display: none;
}

.page-size {
  display: inline;
  margin: 0;
  font: inherit;
  color: inherit;
}

@media screen and (width <= 768px) {
  .table {
    min-width: 0;
    max-width: 100%;
    border: 0;
    border-radius: 0;
  }

  .wrapper {
    min-width: 0;
    max-width: 100%;
    border-top: 0;
    overflow: visible;
  }

  header {
    display: grid;
    align-items: center;
    grid-template-columns: 1fr auto;
    gap: 8px;
    margin-bottom: 12px;
    padding: 8px 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }

  input[type='text'] {
    width: 100%;
    max-width: 100%;
    margin: 0;

    &:only-child {
      grid-column: 1 / -1;
    }
  }

  input[type='checkbox'] {
    flex-shrink: 0;
    min-height: 24px;
  }

  thead {
    display: none;
  }

  table,
  tbody,
  tr,
  td {
    display: block;
    width: 100%;
    min-width: 0;
  }

  table {
    overflow: visible;
  }

  .data-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    row-gap: 6px;
    box-sizing: border-box;
    width: 100%;
    margin: 0 0 12px;
    padding: 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }

  /* Checkbox cell: compact inline header on the left */
  .data-row > td:first-child {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    width: auto;
    margin-bottom: 8px;
    padding: 0;
    border: 0;
    margin-inline-end: 8px;

    input[type='checkbox'] {
      margin: 0;
    }
  }

  /* Name cell: fills remaining header width right beside checkbox */
  .data-row > td:nth-child(2) {
    display: flex;
    flex: 1 1 calc(100% - 36px);
    align-items: center;
    min-width: 0;
    margin-bottom: 8px;
    padding: 0;
    border: 0;

    > .cell-label {
      display: none;
    }

    > span {
      display: flex;
      align-items: center;
      min-width: 0;
      max-width: 100%;
      overflow-wrap: anywhere;
    }

    :deep(.node-name) {
      display: flex;
      align-items: center;
      gap: 8px;
      min-width: 0;
      max-width: 100%;
      font-weight: 600;

      > a {
        min-width: 0;
        overflow-wrap: anywhere;
      }
    }
  }

  /* All metadata content cells: stack as full-width rows below header */
  .data-row > td:nth-child(n + 3) {
    display: grid;
    align-items: center;
    grid-template-columns: 70px 1fr;
    gap: 8px;
    width: 100%;
    padding: 2px 0;
    border: 0;

    > .cell-label {
      display: inline-flex;
      align-items: center;
      font-size: 0.8rem;
      font-weight: 600;
      color: var(--text-primary);
      text-align: start;
    }

    > span:not(.cell-label) {
      display: flex;
      flex-wrap: wrap;
      justify-content: flex-start;
      align-items: center;
      width: 100%;
      min-width: 0;
      font-size: 0.85rem;
      text-align: start;
      word-break: normal;
      overflow-wrap: normal;
    }

    &.align-center > span:not(.cell-label),
    &.align-right > span:not(.cell-label) {
      justify-content: flex-start;
      text-align: start;
    }

    :deep(tag) {
      display: inline-block;
      width: auto;
      max-width: 100%;
      white-space: nowrap;
      overflow-wrap: normal;
    }
  }

  .footer-cell {
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }

  footer {
    display: flex;
    flex-direction: row;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-width: 0;
  }

  .page-summary {
    display: flex;
    align-items: center;
    min-width: 0;
    margin: 0;
    font-size: 0.85rem;
    color: var(--text-secondary);
  }

  .summary-divider,
  .page-size {
    display: none;
  }

  .pagination {
    display: flex;
    flex-shrink: 0;
    justify-content: flex-end;
    align-items: center;
    gap: 4px;

    button {
      display: inline-flex;
      justify-content: center;
      align-items: center;
      min-width: 36px;
      min-height: 36px;
      margin: 0;
      padding: 6px 8px;
      font-size: 0.875rem;
    }
  }
}
</style>
