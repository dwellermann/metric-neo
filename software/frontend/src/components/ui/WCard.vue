<script setup>
// WCard — Panel mit Header (ersetzt n-card :title)
defineProps({
  title: { type: String, default: '' },
});
</script>

<template>
  <section class="wm-panel">
    <header v-if="title || $slots.header || $slots['header-extra']" class="wm-panel__header wm-toolbar" style="border-bottom: 1px solid var(--wm-rule); padding: 12px 19px;">
      <div class="wm-row">
        <h2 v-if="title" class="wm-panel__title">{{ title }}</h2>
        <slot name="header" />
      </div>
      <slot name="header-extra" />
    </header>
    <div class="wm-panel__body">
      <slot />
    </div>
    <footer v-if="$slots.footer" class="wm-table-footer">
      <slot name="footer" />
    </footer>
  </section>
</template>
