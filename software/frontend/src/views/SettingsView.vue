<script setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { getBinding } from '../api.js';
import { useMessage } from '../composables/message.js';
import { WButton, WCard, WSpace, WText, WForm, WFormItem, WInput, WNumberField, WSelect, WSwitch } from '../components/ui';

const { t, locale } = useI18n();
const message = useMessage();

const languageOptions = computed(() => [
  { label: 'Deutsch', value: 'de' },
  { label: 'English', value: 'en' },
]);

const currentLanguage = computed({
  get: () => locale.value,
  set: (val) => { locale.value = val; },
});

const chronoForm = ref({
  enabled: false,
  port: '',
  baudRate: 9600,
  autoRecord: true,
});

const loadingChrono = ref(false);

// Helper to parse Wails Result data (handles double-stringification)
const parseWailsResult = (result) => {
  if (!result?.data) return result;

  if (Array.isArray(result.data)) {
    return {
      ...result,
      data: result.data.map((item) => {
        if (typeof item === 'string') {
          try { return JSON.parse(item); } catch (e) { return item; }
        }
        return item;
      }),
    };
  } else if (typeof result.data === 'string') {
    try {
      return { ...result, data: JSON.parse(result.data) };
    } catch (e) {
      return result;
    }
  }
  return result;
};

const loadChronoConfig = async () => {
  const fn = getBinding('GetChronoConfig');
  if (!fn) return;
  const result = await fn();
  const parsed = parseWailsResult(result);
  if (parsed?.success && parsed.data) {
    chronoForm.value = {
      enabled: !!parsed.data.enabled,
      port: parsed.data.port || '',
      baudRate: parsed.data.baudRate || 9600,
      autoRecord: parsed.data.autoRecord !== false,
    };
  }
};

const saveChronoConfig = async () => {
  const fn = getBinding('UpdateChronoConfig');
  if (!fn) {
    message.error('Backend not ready');
    return;
  }
  try {
    loadingChrono.value = true;
    const result = await fn(
      chronoForm.value.enabled,
      chronoForm.value.port,
      chronoForm.value.baudRate,
      chronoForm.value.autoRecord
    );
    const parsed = parseWailsResult(result);
    if (parsed?.success) {
      message.success(t('common.saved') || 'Saved');
    } else {
      message.error(parsed?.error || t('common.error') || 'Error');
    }
  } catch (err) {
    message.error(err.message || 'Error');
  } finally {
    loadingChrono.value = false;
  }
};

onMounted(async () => {
  await loadChronoConfig();
});
</script>

<template>
  <div class="settings-page">
        <div class="view-head">
      <h1 class="view-title"><span class="mdi mdi-cog"></span>t('settings.title')</h1>
    </div>
    <WCard>
      <WSpace vertical :size="24" align="stretch">
        <div class="setting-item">
          <WText strong>{{ t('settings.language') }}</WText>
          <WSelect v-model="currentLanguage" :options="languageOptions" style="width: 200px" />
        </div>

        <div>
          <WText strong>{{ t('settings.chronoTitle') || 'Chronograph (RS232)' }}</WText>
          <WForm :model="chronoForm" style="margin-top: 12px">
            <WFormItem :label="t('settings.chronoEnabled') || 'Enabled'">
              <WSwitch v-model="chronoForm.enabled" />
            </WFormItem>
            <WFormItem :label="t('settings.chronoPort') || 'Port'">
              <WInput v-model="chronoForm.port" placeholder="/dev/ttyUSB0" />
            </WFormItem>
            <WFormItem :label="t('settings.chronoBaud') || 'Baud Rate'">
              <WNumberField v-model="chronoForm.baudRate" :min="1200" :step="1200" />
            </WFormItem>
            <WFormItem :label="t('settings.chronoAutoRecord') || 'Auto Record'">
              <WSwitch v-model="chronoForm.autoRecord" />
            </WFormItem>
            <WButton variant="primary" :disabled="loadingChrono" @click="saveChronoConfig">
              {{ loadingChrono ? '...' : (t('common.save') || 'Save') }}
            </WButton>
          </WForm>
        </div>
      </WSpace>
    </WCard>
  </div>
</template>

<style scoped>
.settings-page { }

.setting-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 12px 0;
}
</style>
