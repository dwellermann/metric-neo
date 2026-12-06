import { createApp, watch } from 'vue';
import App from './App.vue';
import '@mdi/font/css/materialdesignicons.css';
import '@fontsource-variable/inter';
import '@fontsource-variable/jetbrains-mono';
import './styles/wellermann.css';
import i18n from './i18n';
import router from './router';
import { Events } from '@wailsio/runtime';
import { applyTheme, toggleSidebar, toggleTheme, uiState } from './composables/uiState.js';
import { getBinding } from './api.js';

const app = createApp(App);

app.use(i18n);
app.use(router);

app.mount('#app');

// Sprachwechsel (vue-i18n) ans native Go-Menü melden → Menü wird neu aufgebaut
watch(i18n.global.locale, (loc) => {
  Events.Emit('app:set-locale', String(loc));
}, { immediate: true });

// Natives Menü (Go) → Frontend-Events "menu:*"
Events.On('menu:toggle-sidebar', () => toggleSidebar());
Events.On('menu:toggle-theme', () => toggleTheme());
Events.On('menu:open-settings', () => router.push('/settings'));
Events.On('menu:change-datadir', async () => {
  const fn = getBinding('ChangeDataDirectory');
  if (fn) await fn(); // nativer Dialog + Services neu init im Backend; Views laden selbst neu
});
