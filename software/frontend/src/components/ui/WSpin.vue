<script setup>
// WSpin — Ladeanzeige (ersetzt n-spin)
defineProps({
  size: { type: [Number, String], default: 28 },
});
</script>

<template>
  <div
    class="wm-spinner"
    :style="{ width: size + 'px', height: size + 'px' }"
    role="status"
    aria-label="Lädt"
  />
</template>
