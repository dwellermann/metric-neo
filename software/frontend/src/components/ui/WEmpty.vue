<script setup>
// WEmpty — Leer-Zustand (ersetzt n-empty)
defineProps({
  description: { type: String, default: '' },
});
</script>

<template>
  <div class="wm-empty">
    <p>{{ description }}</p>
    <slot />
  </div>
</template>
