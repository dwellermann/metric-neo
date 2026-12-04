<script setup>
// WSpace — Flex-Abstand-Container (ersetzt n-space)
defineProps({
  vertical: { type: Boolean, default: false },
  size: { type: [Number, String], default: 12 },
  justify: { type: String, default: undefined },
  align: { type: String, default: 'center' },
  wrap: { type: Boolean, default: true },
});
</script>

<template>
  <div
    class="wm-row"
    :style="{
      flexDirection: vertical ? 'column' : 'row',
      alignItems: vertical ? 'stretch' : align,
      gap: typeof size === 'number' ? size + 'px' : size,
      justifyContent: justify,
      flexWrap: wrap ? 'wrap' : 'nowrap',
    }"
  >
    <slot />
  </div>
</template>
