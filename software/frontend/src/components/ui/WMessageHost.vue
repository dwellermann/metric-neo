<script setup>
import { messageQueue, dismiss } from '../../composables/message.js';
</script>

<template>
  <div class="wm-toast-host" aria-live="polite">
    <div
      v-for="m in messageQueue"
      :key="m.id"
      class="wm-toast"
      :class="`wm-toast--${m.type}`"
      role="status"
    >
      <span>{{ m.text }}</span>
      <button class="wm-btn wm-btn--quiet wm-btn--small" @click="dismiss(m.id)">×</button>
    </div>
  </div>
</template>
