<script setup>
// WFormItem — Label + Slot + Fehleranzeige (ersetzt n-form-item :label :path)
import { inject } from 'vue';

const props = defineProps({
  label: { type: String, default: '' },
  path: { type: String, default: '' },
});

const form = inject('wform', null);
const error = () => (form && props.path ? form.errors[props.path] : null);
</script>

<template>
  <div class="wm-field" @input.capture="form && form.clearError(path)" @change.capture="form && form.clearError(path)">
    <label v-if="label" class="wm-label">{{ label }}</label>
    <slot />
    <span v-if="error()" class="wm-field-error" role="alert">{{ error() }}</span>
  </div>
</template>
