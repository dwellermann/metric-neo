<script setup>
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { SelectDataDirectory, CompleteSetup } from '../api.js';
import { useMessage } from '../composables/message.js';
import { WButton, WCard, WSpace, WText, WAlert, WCode } from './ui';

const { t } = useI18n();
const message = useMessage();
const emit = defineEmits(['setupComplete']);

const isSelecting = ref(false);
const selectedDirectory = ref('');
const errorMessage = ref('');
const isCompleting = ref(false);

async function selectDirectory() {
  isSelecting.value = true;
  errorMessage.value = '';

  try {
    const result = await SelectDataDirectory();
    if (result.success) {
      selectedDirectory.value = result.data;
      message.success(t('setup.directorySelected') || 'Directory selected');
    } else {
      errorMessage.value = result.error || 'Fehler bei Verzeichnis-Auswahl';
      message.error(errorMessage.value);
    }
  } catch (error) {
    errorMessage.value = 'Unerwarteter Fehler: ' + error.message;
    message.error(errorMessage.value);
  } finally {
    isSelecting.value = false;
  }
}

async function startApp() {
  isCompleting.value = true;
  errorMessage.value = '';

  try {
    const result = await CompleteSetup(selectedDirectory.value);
    if (result.success) {
      message.success(t('setup.setupComplete') || 'Setup complete!');
      emit('setupComplete', selectedDirectory.value);
    } else {
      errorMessage.value = result.error || 'Fehler beim Setup';
      message.error(errorMessage.value);
      selectedDirectory.value = '';
    }
  } catch (error) {
    errorMessage.value = 'Unerwarteter Fehler: ' + error.message;
    message.error(errorMessage.value);
    selectedDirectory.value = '';
  } finally {
    isCompleting.value = false;
  }
}

function changeDirectory() {
  selectedDirectory.value = '';
  errorMessage.value = '';
}
</script>

<template>
  <div class="setup-overlay">
    <div class="setup-container">
      <WCard class="setup-card">
        <WSpace vertical :size="24" align="stretch">
          <!-- Logo & Header -->
          <div class="header-section">
            <img src="../assets/logo.svg" alt="Metric Neo Logo" class="logo" />
            <h1 class="wm-title" style="font-size: 28px">{{ t('setup.welcome') }}</h1>
            <p class="wm-subtitle">{{ t('setup.subtitle') }}</p>
          </div>

          <!-- Content -->
          <div class="content-section">
            <!-- Schritt 1: Verzeichnis wählen -->
            <div v-if="!selectedDirectory">
              <WAlert type="info" style="margin-bottom: 20px">
                <WSpace vertical :size="8" align="stretch">
                  <WText strong>{{ t('setup.firstSetup') }}</WText>
                  <WText>{{ t('setup.selectDirectory') }}</WText>
                  <WText type="secondary" size="0.9em">
                    💡 {{ t('setup.tipCreateFolder') }} <WCode>MetricNeo</WCode>)
                  </WText>
                  <WText type="secondary" size="0.9em">
                    {{ t('setup.dataStorage') }}
                  </WText>
                </WSpace>
              </WAlert>

              <WButton variant="primary" block :disabled="isSelecting" @click="selectDirectory">
                <span class="mdi mdi-folder-open" />
                {{ isSelecting ? '...' : t('setup.buttonSelectDir') }}
              </WButton>
            </div>

            <!-- Schritt 2: Bestätigung & Start -->
            <div v-if="selectedDirectory">
              <WAlert type="success" style="margin-bottom: 16px">
                <WSpace vertical :size="8" align="stretch">
                  <WText strong>{{ t('setup.selectedDirectory') }}</WText>
                  <WCode style="word-break: break-all; display: block">{{ selectedDirectory }}</WCode>
                </WSpace>
              </WAlert>

              <WCard style="margin-bottom: 16px; border-style: dashed">
                <WText strong style="display: block; margin-bottom: 12px">
                  {{ t('setup.foldersCreated') }}
                </WText>
                <WSpace vertical :size="4" align="stretch">
                  <WText type="secondary" v-for="d in ['profiles/', 'projectiles/', 'sessions/', 'sights/']" :key="d">
                    <span class="mdi mdi-folder" style="margin-right: 8px" />{{ d }}
                  </WText>
                </WSpace>
              </WCard>

              <WSpace justify="space-between">
                <WButton variant="quiet" :disabled="isCompleting" @click="changeDirectory">
                  <span class="mdi mdi-arrow-left" />
                  {{ t('setup.buttonChangeDir') }}
                </WButton>
                <WButton variant="primary" :disabled="isCompleting" @click="startApp">
                  <span class="mdi mdi-rocket-launch" />
                  {{ isCompleting ? '...' : t('setup.buttonStart') }}
                </WButton>
              </WSpace>
            </div>

            <!-- Error -->
            <WAlert v-if="errorMessage" type="error" style="margin-top: 16px">
              {{ errorMessage }}
            </WAlert>
          </div>

          <!-- Footer -->
          <div class="footer-section">
            <WText type="secondary" size="0.85em" style="text-align: center">
              {{ t('setup.configLocation') }} <WCode>~/.config/metric-neo/</WCode>
            </WText>
          </div>
        </WSpace>
      </WCard>
    </div>
  </div>
</template>

<style scoped>
.setup-overlay {
  position: fixed;
  inset: 0;
  z-index: 10000;
  overflow-y: auto;
  background: var(--wm-canvas);
}

.setup-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
}

.setup-card {
  max-width: 600px;
  width: 100%;
}

.header-section {
  text-align: center;
  width: 100%;
  padding-bottom: 10px;
}

.logo {
  width: 80px;
  height: 80px;
  display: block;
  margin: 0 auto 20px auto;
}

.footer-section {
  width: 100%;
  padding-top: 16px;
  margin-top: 16px;
  border-top: 1px solid var(--wm-rule);
}
</style>
