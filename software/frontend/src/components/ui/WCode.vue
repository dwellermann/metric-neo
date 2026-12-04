<script setup>
// WCode — Monospace-Code (ersetzt n-code)
</script>

<template>
  <code class="wm-mono wm-code"><slot /></code>
</template>

<style scoped>
.wm-code {
  background: var(--wm-tint);
  border: 1px solid var(--wm-rule);
  padding: 1px 6px;
  font-size: 12px;
  color: var(--wm-ink);
}
</style>
