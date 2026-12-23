<template>
  <div class="widget-example">
    <pre>{{ markdown }}</pre>
    <NoteWidgetHost :key="resetCount" class="widget-preview" :type="type" :source="source" :readonly="false" @update="data = $event" @remove="reset" />
  </div>
</template>

<script setup lang="ts">
import NoteWidgetHost from './Host.vue';
import { serializeWidget } from '~/helpers/widgets/source';
import type { WidgetData } from '~/helpers/widgets/types';

const props = defineProps<{ type: string; example: WidgetData }>();

const data = shallowRef<WidgetData>(props.example);
const resetCount = ref(0);

const source = computed(() => JSON.stringify(data.value));
const markdown = computed(() => serializeWidget(props.type, data.value));

function reset() {
  data.value = props.example;
  resetCount.value++;
}
</script>

<style scoped lang="scss">
.widget-example {
  display: grid;
  align-items: start;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 1rem;
  margin-bottom: 1rem;

  pre {
    margin: 0;
    padding: 0.75rem;
    border-radius: var(--radius-sm);
    color: white;
    overflow-x: auto;
  }
}

.widget-preview {
  margin: 0;
}

@media screen and (width <= 800px) {
  .widget-example {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
