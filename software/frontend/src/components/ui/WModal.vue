<script setup>
// WModal — Dialog auf Vuetify0 Dialog (ersetzt n-modal v-model:show :title)
import { Dialog } from '@vuetify/v0';

const open = defineModel('show', { type: Boolean, default: false });
defineProps({
  title: { type: String, default: '' },
  width: { type: [Number, String], default: 560 },
});
</script>

<template>
  <Dialog.Root v-model="open">
    <Dialog.Portal>
      <Dialog.Scrim class="v0-scrim" />
      <Dialog.Content :style="{ width: typeof width === 'number' ? width + 'px' : width }">
        <div class="wm-dialog__head">
          <Dialog.Title class="wm-panel__title">{{ title }}</Dialog.Title>
          <Dialog.Close class="wm-btn wm-btn--quiet wm-btn--small wm-dialog-close">×</Dialog.Close>
        </div>
        <div class="wm-dialog__body">
          <slot />
        </div>
        <div v-if="$slots.footer" class="wm-dialog__foot">
          <slot name="footer" />
        </div>
      </Dialog.Content>
    </Dialog.Portal>
  </Dialog.Root>
</template>

<style scoped>
.wm-dialog__head {
  border-bottom: 1px solid var(--wm-rule);
  padding: 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
</style>
