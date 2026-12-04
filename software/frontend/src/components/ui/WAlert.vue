<script setup>
// WAlert — Inline-Statusmeldung (ersetzt n-alert). immer mit Textlabel!
defineProps({
  type: { type: String, default: 'info' }, // info | success | warning | error
  title: { type: String, default: '' },
});
</script>

<template>
  <div
    class="wm-alert"
    :class="`wm-alert--${type}`"
    role="status"
  >
    <strong v-if="title">{{ title }}</strong>
    <slot />
  </div>
</template>

<style scoped>
.wm-alert {
  border: 1px solid var(--wm-rule);
  border-left-width: 3px;
  background: var(--wm-surface);
  padding: 10px 14px;
  font-size: var(--wm-text-sm);
}
.wm-alert--info { border-left-color: var(--wm-link); }
.wm-alert--success { border-left-color: var(--wm-success); }
.wm-alert--warning { border-left-color: var(--wm-warning); }
.wm-alert--error { border-left-color: var(--wm-danger); }
</style>
