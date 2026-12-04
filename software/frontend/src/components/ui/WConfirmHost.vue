<script setup>
import { Dialog } from '@vuetify/v0';
import { confirmState, confirmResolve } from '../../composables/confirm.js';
</script>

<template>
  <Dialog.Root v-model:open="confirmState.open">
    <Dialog.Portal>
      <Dialog.Scrim class="v0-scrim" />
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
    </Dialog.Portal>
  </Dialog.Root>
</template>
