<script setup>
// WForm — Formular mit Validierung (ersetzt n-form :model :rules + ref.validate()).
// Regeln kompatibel zu naive: rules = { path: rule | rule[] },
// rule = { required: bool | (rule, value) => true | Error, message, validator?, min?, max?, type? }
import { provide, reactive } from 'vue';

const props = defineProps({
  model: { type: Object, required: true },
  rules: { type: Object, default: () => ({}) },
});

const errors = reactive({});

function evalRule(rule, value) {
  if (rule.required !== undefined) {
    if (typeof rule.required === 'function') {
      const r = rule.required(rule, value);
      if (r !== true) return r instanceof Error ? r.message : (rule.message || 'Ungültig');
    } else if (rule.required && (value === undefined || value === null || value === '')) {
      return rule.message || 'Pflichtfeld';
    }
  }
  if (rule.validator) {
    const r = rule.validator(rule, value);
    if (r !== true) return r instanceof Error ? r.message : String(r);
  }
  if (rule.type === 'number' && value !== undefined && value !== null && value !== '') {
    if (Number.isNaN(Number(value))) return rule.message || 'Keine Zahl';
    if (rule.min !== undefined && Number(value) < rule.min) return rule.message || `Mindestens ${rule.min}`;
    if (rule.max !== undefined && Number(value) > rule.max) return rule.message || `Höchstens ${rule.max}`;
  }
  return null;
}

async function validate() {
  let ok = true;
  for (const path of Object.keys(props.rules)) {
    const value = props.model[path];
    const rules = Array.isArray(props.rules[path]) ? props.rules[path] : [props.rules[path]];
    let msg = null;
    for (const rule of rules) {
      msg = evalRule(rule, value);
      if (msg) break;
    }
    if (msg) { errors[path] = msg; ok = false; } else { delete errors[path]; }
  }
  return ok;
}

function clearError(path) {
  if (path && errors[path]) delete errors[path];
}

provide('wform', { model: props.model, errors, clearError });
defineExpose({ validate, errors });
</script>

<template>
  <form class="wm-form" novalidate @submit.prevent>
    <slot />
  </form>
</template>

<style scoped>
.wm-form { display: grid; gap: var(--wm-space-4); }
</style>
