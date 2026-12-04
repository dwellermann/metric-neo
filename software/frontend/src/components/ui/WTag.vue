<script setup>
// WTag — Badge (ersetzt n-tag). type: default|success|warning|error → wm-badge--*
defineProps({
  type: { type: String, default: 'default' },
  size: { type: String, default: 'default' },
});
</script>

<template>
  <span
    class="wm-badge"
    :class="{
      'wm-badge--ok': type === 'success',
      'wm-badge--warn': type === 'warning',
      'wm-badge--error': type === 'error',
    }"
  >
    <slot />
  </span>
</template>
