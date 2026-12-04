<script setup>
import { useI18n } from 'vue-i18n';

const { t } = useI18n();

const mainNav = [
  { to: '/', label: () => t('dashboard.quickActions'), icon: 'mdi-view-dashboard' },
  { to: '/profiles', label: () => t('profiles.title'), icon: 'mdi-pistol' },
  { to: '/projectiles', label: () => t('projectiles.title'), icon: 'mdi-ammunition' },
  { to: '/sights', label: () => t('sights.title'), icon: 'mdi-crosshairs-gps' },
  { to: '/sessions', label: () => t('sessions.title'), icon: 'mdi-chart-line' },
];
</script>

<template>
  <div class="wm-shell">
    <aside class="wm-sidebar">
      <div class="wm-nav-brand">
        <img src="../assets/logo.svg" alt="" style="width: 22px; height: 22px; vertical-align: -4px; margin-right: 8px" />
        Metric<span>Neo</span>
      </div>
      <div class="wm-side-section">
        <ul class="wm-nav-list">
          <li v-for="item in mainNav" :key="item.to">
            <RouterLink :to="item.to" class="wm-nav-link">
              <span class="mdi" :class="item.icon" />
              <span>{{ item.label() }}</span>
            </RouterLink>
          </li>
        </ul>
      </div>
      <div class="wm-side-footer">
        <ul class="wm-nav-list">
          <li>
            <RouterLink to="/settings" class="wm-nav-link">
              <span class="mdi mdi-cog" />
              <span>{{ t('settings.title') }}</span>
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
