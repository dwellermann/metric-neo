<script setup>
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const collapsed = ref(false);

const mainNav = [
  { to: '/', label: () => t('dashboard.quickActions'), icon: 'mdi-view-dashboard' },
  { to: '/profiles', label: () => t('profiles.title'), icon: 'mdi-pistol' },
  { to: '/projectiles', label: () => t('projectiles.title'), icon: 'mdi-ammunition' },
  { to: '/sights', label: () => t('sights.title'), icon: 'mdi-crosshairs-gps' },
  { to: '/sessions', label: () => t('sessions.title'), icon: 'mdi-chart-line' },
];
</script>

<template>
  <div class="wm-shell" :class="{ 'wm-shell--collapsed': collapsed }">
    <aside class="wm-sidebar">
      <div class="wm-nav-brand">
        <img src="../assets/logo.svg" alt="" class="wm-brand-logo" />
        <span v-if="!collapsed" class="wm-brand-text">Metric<span>Neo</span></span>
        <button
          type="button"
          class="wm-burger"
          :aria-label="collapsed ? 'Menü ausklappen' : 'Menü einklappen'"
          :aria-expanded="!collapsed"
          @click="collapsed = !collapsed"
        >
          <span class="mdi" :class="collapsed ? 'mdi-menu-open' : 'mdi-menu'" />
        </button>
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
        <ul class="wm-nav-list">
          <li>
            <RouterLink to="/settings" class="wm-nav-link" :title="collapsed ? t('settings.title') : undefined">
              <span class="mdi mdi-cog wm-nav-icon" />
              <span v-if="!collapsed" class="wm-nav-label">{{ t('settings.title') }}</span>
            </RouterLink>
          </li>
        </ul>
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
.wm-brand-logo {
  width: 22px;
  height: 22px;
  flex-shrink: 0;
}
.wm-brand-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.wm-burger {
  margin-left: auto;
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
