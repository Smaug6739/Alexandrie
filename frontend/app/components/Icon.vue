<template>
  <svg v-if="isSpriteIcon" class="icon" :class="[display, { 'icon-mirror-rtl': mirrorInRtl }]" :style="{ color: fill || 'currentColor', width: size, height: size }" aria-hidden="true">
    <use :xlink:href="`#icon-${name}`" />
  </svg>

  <!-- eslint-disable-next-line vue/no-v-html | OK Because not a user entry-->
  <i v-else class="icon c-icon" :style="{ fill: fill || 'currentColor' }" :class="display" v-html="name" />
</template>

<script setup lang="ts">
const props = withDefaults(defineProps<{ name: string; fill?: string; display?: 'xsm' | 'sm' | 'md' | 'lg' | 'xl' | 'xxl'; size?: number | string }>(), {
  display: 'md',
  fill: 'var(--text-body)',
  size: undefined,
});

const isUnicode = (str: string) => Array.from(str).some(char => char.charCodeAt(0) > 255);

// Icons that point left or right: flipped when the page is right-to-left.
const DIRECTIONAL_ICONS = new Set(['left_arrow', 'right_arrow', 'chevron_right', 'arrow_close']);
const mirrorInRtl = computed(() => DIRECTIONAL_ICONS.has(props.name));

const isSpriteIcon = computed(() => {
  return typeof props.name === 'string' && props.name.length < 50 && !isUnicode(props.name);
});
</script>

<style scoped lang="scss">
.icon {
  display: flex;
  justify-content: center;
  align-items: center;
  pointer-events: none;
  user-select: none;

  use {
    fill: currentcolor;
  }

  /* Custom sizes */
  &.xsm {
    width: 15px;
    height: 15px;
  }

  &.sm {
    width: 18px;
    height: 18px;
  }

  &.md {
    width: 22px;
    height: 22px;
  }

  &.lg {
    width: 25px;
    height: 25px;
  }

  &.xl {
    width: 28px;
    height: 28px;
  }

  &.xxl {
    width: 32px;
    height: 32px;
  }
}

.c-icon:deep(svg),
.c-icon:deep(svg > * > path) {
  height: min-content;
  fill: inherit !important;
}

[dir='rtl'] .icon-mirror-rtl {
  transform: scaleX(-1);
}
</style>
