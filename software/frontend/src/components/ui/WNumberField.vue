<script setup>
// WNumberField — Zahleneingabe auf Vuetify0 NumberField (ersetzt n-input-number v-model:value)
import { NumberField } from '@vuetify/v0';

const model = defineModel({ type: Number, default: null });
defineProps({
  min: { type: Number, default: undefined },
  max: { type: Number, default: undefined },
  step: { type: Number, default: 1 },
  placeholder: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
});
</script>

<template>
  <NumberField.Root v-model="model" :min="min" :max="max" :step="step" :disabled="disabled">
    <div class="wm-num-wrap">
      <NumberField.Decrement class="wm-num-btn" aria-label="Verringern">−</NumberField.Decrement>
      <NumberField.Control class="wm-input wm-num-control" :placeholder="placeholder" />
      <NumberField.Increment class="wm-num-btn" aria-label="Erhöhen">+</NumberField.Increment>
    </div>
  </NumberField.Root>
</template>

<style scoped>
.wm-num-wrap { display: flex; }
.wm-num-control { border-radius: 0; border-left: none; border-right: none; text-align: center; }
.wm-num-btn:first-child { border-radius: var(--wm-radius) 0 0 var(--wm-radius); }
.wm-num-btn:last-child { border-radius: 0 var(--wm-radius) var(--wm-radius) 0; }
</style>
