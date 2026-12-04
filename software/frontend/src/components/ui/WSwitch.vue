<script setup>
// WSwitch — Toggle auf Vuetify0 Switch (ersetzt n-switch v-model:value)
import { Switch } from '@vuetify/v0';

const model = defineModel({ type: Boolean, default: false });
defineProps({
  disabled: { type: Boolean, default: false },
});
</script>

<template>
  <Switch.Root v-model="model" :disabled="disabled">
    <Switch.Track>
      <Switch.Thumb />
    </Switch.Track>
    <Switch.HiddenInput />
  </Switch.Root>
</template>
