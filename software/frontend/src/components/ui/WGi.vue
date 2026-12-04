<script setup>
// WGi — Grid-Item (ersetzt n-gi), span = Anzahl Spalten
defineProps({
  span: { type: [Number, String], default: 24 },
});
</script>

<template>
  <div :style="{ gridColumn: `span ${span} / span ${span}` }">
    <slot />
  </div>
</template>
