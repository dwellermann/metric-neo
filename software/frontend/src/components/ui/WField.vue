<script setup>
// WField — Label + Control + Fehler (ersetzt n-form-item ohne eigenes Form)
defineProps({
  label: { type: String, default: '' },
  error: { type: String, default: '' },
  hint: { type: String, default: '' },
});
</script>

<template>
  <div class="wm-field">
    <label v-if="label" class="wm-label">{{ label }}</label>
    <slot />
    <span v-if="error" class="wm-field-error" role="alert">{{ error }}</span>
    <span v-else-if="hint" class="wm-hint">{{ hint }}</span>
  </div>
</template>
