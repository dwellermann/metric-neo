<script setup>
// WInput — Text-Input auf Vuetify0 Input (ersetzt n-input v-model:value).
// type="textarea" rendert ein plain <textarea> mit wm-input (v0 Input ist nur <input>).
import { Input } from '@vuetify/v0';

const model = defineModel({ type: [String, Number], default: '' });
defineProps({
  placeholder: { type: String, default: '' },
  type: { type: String, default: 'text' }, // text | date | textarea | ...
  disabled: { type: Boolean, default: false },
  rows: { type: Number, default: 3 },
});
</script>

<template>
  <textarea
    v-if="type === 'textarea'"
    v-model="model"
    class="wm-input"
    :placeholder="placeholder"
    :disabled="disabled"
    :rows="rows"
    style="padding: 8px 12px; resize: vertical;"
  />
  <Input.Root v-else v-model="model">
    <Input.Control
      class="wm-input"
      :type="type"
      :placeholder="placeholder"
      :disabled="disabled"
    />
  </Input.Root>
</template>
