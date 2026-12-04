<script setup>
// WText — Text mit Typo-Rolle (ersetzt n-text type="...")
defineProps({
  type: { type: String, default: 'default' }, // default | secondary(muted) | error | success | warning
  size: { type: String, default: undefined },
  strong: { type: Boolean, default: false },
  mono: { type: Boolean, default: false },
});
</script>

<template>
  <span
    :class="[
      { 'wm-muted': type === 'secondary', 'wm-ink': strong },
      { 'wm-mono': mono },
      { 'wm-field-error': type === 'error' },
    ]"
    :style="size ? { fontSize: size } : undefined"
  >
    <slot />
  </span>
</template>
