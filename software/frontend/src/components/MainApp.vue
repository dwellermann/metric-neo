<script setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import { uiState } from '../composables/uiState.js';

const { t } = useI18n();
// Sidebar-Zustand kommt aus dem gemeinsamen uiState (Menü "Ansicht" steuert mit)
const collapsed = computed({
  get: () => uiState.sidebarCollapsed,
  set: (v) => { uiState.sidebarCollapsed = v; },
});

const mainNav = [
  { to: '/', label: () => t('dashboard.quickActions'), icon: 'mdi-view-dashboard' },
  { to: '/profiles', label: () => t('profiles.title'), icon: 'mdi-pistol' },
  { to: '/projectiles', label: () => t('projectiles.title'), icon: 'mdi-ammunition' },
  { to: '/sights', label: () => t('sights.title'), icon: 'mdi-crosshairs-gps' },
  { to: '/sessions', label: () => t('sessions.title'), icon: 'mdi-chart-line' },
  { to: '/ballistics', label: () => t('ballistics.title'), icon: 'mdi-chart-bell-curve-cumulative' },
];
</script>

<template>
  <div class="wm-shell" :class="{ 'wm-shell--collapsed': collapsed }">
    <aside class="wm-sidebar">
      <div class="wm-nav-brand" :class="{ 'wm-nav-brand--collapsed': collapsed }">
        <!-- App-Logo: Ink-Kreis + Akzent-Puls (WDS), inline damit Theme-Variablen greifen -->
        <svg class="wm-brand-logo" viewBox="0 0 512 512" aria-hidden="true">
          <circle cx="256" cy="256" r="240" fill="var(--wm-ink)" />
          <circle cx="256" cy="256" r="200" fill="none" stroke="var(--wm-accent)" stroke-width="20" stroke-opacity="0.9" />
          <line x1="256" y1="40" x2="256" y2="80" stroke="var(--wm-accent)" stroke-width="15" stroke-linecap="round" />
          <line x1="256" y1="472" x2="256" y2="432" stroke="var(--wm-accent)" stroke-width="15" stroke-linecap="round" />
          <line x1="40" y1="256" x2="80" y2="256" stroke="var(--wm-accent)" stroke-width="15" stroke-linecap="round" />
          <line x1="472" y1="256" x2="432" y2="256" stroke="var(--wm-accent)" stroke-width="15" stroke-linecap="round" />
          <path d="M 100 256 L 180 256 L 220 160 L 290 350 L 330 256 L 412 256" fill="none" stroke="var(--wm-accent)" stroke-width="25" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
        <span v-if="!collapsed" class="wm-brand-text">Metric<span>Neo</span></span>
      </div>
      <div class="wm-side-section">
        <ul class="wm-nav-list">
          <li v-for="item in mainNav" :key="item.to">
            <RouterLink :to="item.to" class="wm-nav-link" :title="collapsed ? item.label() : undefined">
              <span class="mdi wm-nav-icon" :class="item.icon" />
              <span v-if="!collapsed" class="wm-nav-label">{{ item.label() }}</span>
            </RouterLink>
          </li>
        </ul>
      </div>
      <div class="wm-side-footer">
        <!-- Einstellungen liegen im nativen Menü (Einstellungen… Ctrl+,) — kein Footer-Link nötig -->
        <!-- Klappschalter unten, immer sichtbar (auch kollabiert) -->
        <button
          type="button"
          class="wm-burger"
          :aria-label="collapsed ? 'Menü ausklappen' : 'Menü einklappen'"
          :aria-expanded="!collapsed"
          @click="collapsed = !collapsed"
        >
          <span class="mdi" :class="collapsed ? 'mdi-chevron-double-right' : 'mdi-chevron-double-left'" />
        </button>
      </div>
    </aside>
    <main class="wm-main">
      <div class="wm-content">
        <RouterView />
      </div>
    </main>
  </div>
</template>

<style scoped>
/* Sidebar fix: sticky + eigene Scrollbar, kollabierbar via Burger */
.wm-shell {
  align-items: start;
}
.wm-sidebar {
  position: sticky;
  top: 0;
  height: 100dvh;
  overflow-y: auto;
  overflow-x: hidden;
  transition: width var(--wm-motion-normal) ease;
}
.wm-shell--collapsed .wm-sidebar {
  width: 64px;
}
.wm-shell:not(.wm-shell--collapsed) .wm-sidebar {
  width: var(--wm-sidebar);
}
.wm-nav-brand {
  display: flex;
  align-items: center;
  gap: 8px;
}
.wm-nav-brand--collapsed {
  justify-content: center;
  padding-left: 22px;
  padding-right: 22px;
}
.wm-brand-logo {
  width: 26px;
  height: 26px;
  flex-shrink: 0;
}
.wm-brand-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.wm-side-footer {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.wm-burger {
  margin: 0 12px 12px;
  border: 1px solid var(--wm-rule);
  background: transparent;
  color: var(--wm-ink);
  min-width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}
.wm-shell--collapsed .wm-burger {
  margin-left: auto;
  margin-right: auto;
}
.wm-burger:hover {
  background: var(--wm-tint);
}
.wm-nav-icon {
  font-size: 20px;
  flex-shrink: 0;
}
.wm-shell--collapsed .wm-nav-link {
  justify-content: center;
  padding: 9px 0;
}
.wm-nav-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
