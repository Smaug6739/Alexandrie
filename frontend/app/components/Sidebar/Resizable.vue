<template>
  <nav :class="{ open: isOpened }">
    <div class="sidebar no-select">
      <div :style="{ width: panewidthCSS, display: 'flex' }">
        <slot />
      </div>
      <div class="separator" @mousedown="startResize" />
    </div>
  </nav>
</template>

<script setup lang="ts">
const { isOpened, paneWidth, isResizing } = useSidebar();

const startX = ref(0);
const startWidth = ref(0);
const panewidthCSS = computed(() => `${paneWidth.value}px`);

// Open and close sidebar from parent component
function startResize(event: MouseEvent) {
  if (event.button !== 0 || event.buttons > 1) return; // only main (left) mouse button is allowed
  isResizing.value = true;
  startX.value = event.pageX;
  startWidth.value = paneWidth.value;

  document.addEventListener('mousemove', resize);
  document.addEventListener('mouseup', stopResize);
}

const minWidth = 200;
const maxWidth = 700;

function resize(event: MouseEvent) {
  if (event.buttons === 0 || !isResizing.value) return stopResize();
  const direction = document.documentElement.dir === 'rtl' ? -1 : 1;
  const deltaX = (event.pageX - startX.value) * direction;
  let newWidth = startWidth.value + deltaX;
  if (newWidth < minWidth) newWidth = minWidth;
  else if (newWidth > maxWidth) newWidth = maxWidth;
  paneWidth.value = newWidth;
}

function stopResize() {
  isResizing.value = false;
  document.removeEventListener('mousemove', resize);
  document.removeEventListener('mouseup', stopResize);
}
</script>

<style scoped lang="scss">
nav {
  position: fixed;
  top: 0;
  z-index: 100;
  height: 100%;
  transition: transform $transition-medium;
  transform: translate(-100%);
  inset-inline-start: 0;
}

[dir='rtl'] nav:not(.open) {
  transform: translate(100%);
}

.sidebar {
  display: flex;
  height: 100%;
  overflow-x: hidden;

  &:hover {
    .separator {
      background-color: var(--surface-raised);
    }
  }
}

.open {
  transform: translate(0);
  border-inline-end: 1px solid var(--border);
}

.separator {
  width: 3px;
  height: 96%;
  margin: auto 0;
  cursor: col-resize;
}

/* Disable text selection while resizing 
Selection can cause problems with selection
PREVENT SELECTION DURING MOUSE EVENTS */
.no-select {
  user-select: none;
}
</style>
