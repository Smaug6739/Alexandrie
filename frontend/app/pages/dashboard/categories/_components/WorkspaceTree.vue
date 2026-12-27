<template>
  <div v-if="node.data.role === 2" class="tree-node">
    <div class="tree-content" @click="$emit('edit', node)">
      <div class="tree-label">
        <Icon class="icon item" name="folder" fill="var(--orange)" />
        <span>{{ node.label }}</span>
      </div>
      <div class="tree-actions">
        <span style="padding: 2px" @click.stop="$emit('edit', node)"><Icon class="icon" name="edit" style="display: inline" /></span>
        <span style="padding: 2px" @click.stop="$emit('delete', node)"><Icon class="icon" name="delete" style="display: inline" /></span>
      </div>
    </div>

    <div v-if="node.children && node.children.length" class="tree-children">
      <WorkspaceTree v-for="child in node.children" :key="child.id" :node="child" @edit="$emit('edit', $event)" @delete="$emit('delete', $event)" />
    </div>
  </div>
</template>

<script lang="ts" setup>
import type { TreeItem } from '~/helpers/TreeBuilder';
import type { Node } from '~/stores';

defineProps<{ node: TreeItem<Node> }>();
defineEmits(['edit', 'delete']);
</script>

<style scoped lang="scss">
.tree-node {
  position: relative;
  border-inline-start: 1px solid var(--border);
  margin-inline-start: 20px;
  padding-inline-start: 12px;
}

.tree-content {
  position: relative;
  display: flex;
  justify-content: space-between;
  align-items: center;
  cursor:pointer;
}

.tree-content::before {
  position: absolute;
  top: 50%;
  width: 12px;
  height: 1px;
  background-color: var(--border);
  content: '';
  inset-inline-start: -12px;
}

.tree-label {
  display: flex;
  align-items: center;
  padding: 4px 0;
  font-size: 14px;

  span {
    margin-inline-start: 4px;
  }
}

.tree-actions {
  display: flex;
}

.tree-actions span {
  margin: 0 2.5px;
  border-radius: var(--radius-xs);
  cursor: pointer;
}

.icon {
  margin-inline-end: 2px;

  &:deep(svg) {
    width: 20px;
    height: 20px;
  }
}

.item {
  display: inline;
  width: 18px;
}
</style>
