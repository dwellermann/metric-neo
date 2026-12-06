<script setup>
import { ref, onMounted } from 'vue';
import { NeedsSetup, GetSystemTheme } from './api.js';
import SetupDialog from './components/SetupDialog.vue';
import MainApp from './components/MainApp.vue';
import { WMessageHost, WConfirmHost } from './components/ui';
import { applyTheme } from './composables/uiState.js';

const needsSetup = ref(true);
const isLoading = ref(true);

// Wellermann Theme: data-theme="light|dark" auf <html> (Tokens schalten um)
async function applyThemeFromSystem() {
  let theme = 'light';
  try {
    theme = await GetSystemTheme();
  } catch (error) {
    console.error('Failed to get system theme:', error);
    theme = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }
  applyTheme(theme === 'dark' ? 'dark' : 'light');
}

onMounted(async () => {
  await applyThemeFromSystem();

  try {
    needsSetup.value = await NeedsSetup();
  } catch (error) {
    console.error('Failed to check setup status:', error);
  } finally {
    isLoading.value = false;
  }
});

function onSetupComplete() {
  needsSetup.value = false;
}
</script>

<template>
  <div class="wm-app" data-density="compact">
    <!-- Ladebildschirm -->
    <div v-if="isLoading" class="loading-screen">
      <div class="wm-spinner" />
      <p>Metric Neo wird geladen...</p>
    </div>

    <!-- Setup-Dialog beim ersten Start -->
    <SetupDialog v-else-if="needsSetup" @setupComplete="onSetupComplete" />

    <!-- Haupt-Anwendung -->
    <MainApp v-else />

    <!-- Globale Hosts (Toasts + Confirm) -->
    <WMessageHost />
    <WConfirmHost />
  </div>
</template>

<style>
.loading-screen {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 16px;
  color: var(--wm-muted);
}
</style>
