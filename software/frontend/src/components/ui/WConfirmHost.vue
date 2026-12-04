<script setup>
import { Dialog, Portal, Scrim } from '@vuetify/v0';
import { confirmState, confirmResolve } from '../../composables/confirm.js';
</script>

<template>
  <Dialog.Root v-model="confirmState.open">
    <Portal>
      <Scrim class="v0-scrim" />
      <Dialog.Content>
        <div class="wm-dialog__head">
          <Dialog.Title class="wm-panel__title">{{ confirmState.title }}</Dialog.Title>
        </div>
        <div class="wm-dialog__body">
          <Dialog.Description class="wm-muted">{{ confirmState.content }}</Dialog.Description>
        </div>
        <div class="wm-dialog__foot">
          <button class="wm-btn wm-btn--quiet" @click="confirmResolve(false)">
            {{ confirmState.negativeText }}
          </button>
          <button class="wm-btn wm-btn--primary" autofocus @click="confirmResolve(true)">
            {{ confirmState.positiveText }}
          </button>
        </div>
      </Dialog.Content>
    </Portal>
  </Dialog.Root>
</template>

<style scoped>
.wm-dialog__head {
  border-bottom: 1px solid var(--wm-rule);
  padding: 20px;
}
.wm-dialog__body { padding: 20px; }
.wm-dialog__foot {
  border-top: 1px solid var(--wm-rule);
  padding: 15px 20px;
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
