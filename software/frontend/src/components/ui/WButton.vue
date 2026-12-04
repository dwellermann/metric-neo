<script setup>
// WButton — Wellermann-Button (wm-btn). Props kompatibel zu n-button:
// type="primary" | "error" → variant, size="small" → small, attr-type für submit.
const props = defineProps({
  variant: { type: String, default: 'default' }, // default | primary | danger | quiet
  size: { type: String, default: 'default' },    // default | small
  type: { type: String, default: undefined },    // HTML type (submit/reset/button)
  disabled: { type: Boolean, default: false },
  block: { type: Boolean, default: false },
});

const variantClass = {
  default: '',
  primary: 'wm-btn--primary',
  danger: 'wm-btn--primary', // danger nutzt eigene Klasse unten
  quiet: 'wm-btn--quiet',
}[props.variant] || '';
</script>

<template>
  <button
    class="wm-btn"
    :class="[variantClass, { 'wm-btn--small': size === 'small', 'wm-btn--danger': variant === 'danger' }, { 'wm-btn--block': block }]"
    :type="type || 'button'"
    :disabled="disabled"
  >
    <slot />
  </button>
</template>

<style scoped>
.wm-btn--block { width: 100%; }
.wm-btn--danger {
  background: var(--wm-danger);
  border-color: var(--wm-danger);
  color: #fff;
}
.wm-btn--danger:hover:not(:disabled) {
  background: var(--wm-danger);
  transform: translate(-2px, -2px);
  box-shadow: 2px 2px 0 var(--wm-ink);
}
</style>
