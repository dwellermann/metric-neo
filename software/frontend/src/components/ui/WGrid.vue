<script setup>
// WGrid / WGi — CSS-Grid (ersetzt n-grid / n-gi)
defineProps({
  cols: { type: [Number, String], default: 24 },
  xGap: { type: [Number, String], default: 16 },
  yGap: { type: [Number, String], default: 16 },
});
</script>

<template>
  <div
    class="wm-grid"
    :style="{
      display: 'grid',
      gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))`,
      columnGap: typeof xGap === 'number' ? xGap + 'px' : xGap,
      rowGap: typeof yGap === 'number' ? yGap + 'px' : yGap,
    }"
  >
    <slot />
  </div>
</template>
