<script setup>
// WSelect — Dropdown auf Vuetify0 Select (ersetzt n-select v-model:value :options)
// options: [{ label, value }] — value kann string|number sein.
import { computed } from 'vue';
import { Select } from '@vuetify/v0';

const model = defineModel({ default: undefined });
const props = defineProps({
  options: { type: Array, default: () => [] }, // [{ label, value }]
  placeholder: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
});

const labelFor = (value) => {
  const opt = props.options.find((o) => o.value === value);
  return opt ? opt.label : '';
};
const itemId = (opt) => String(opt.value);
</script>

<template>
  <Select.Root v-model="model" :disabled="disabled">
    <Select.Activator class="v0-select-activator">
      <Select.Value v-slot="{ selectedValue }">{{ labelFor(selectedValue) }}</Select.Value>
      <Select.Placeholder>{{ placeholder }}</Select.Placeholder>
      <Select.Cue>▾</Select.Cue>
    </Select.Activator>
    <Select.Content>
      <Select.Item
        v-for="opt in options"
        :key="itemId(opt)"
        :id="itemId(opt)"
        :value="opt.value"
      >
        {{ opt.label }}
      </Select.Item>
    </Select.Content>
  </Select.Root>
</template>
