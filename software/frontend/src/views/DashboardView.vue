<script setup>
import { useI18n } from 'vue-i18n';
import { WCard, WGrid, WGi } from '../components/ui';

const { t } = useI18n();

const actions = [
  { to: '/profiles', icon: 'mdi-account-circle', title: t('profiles.title'), desc: t('profiles.description') },
  { to: '/projectiles', icon: 'mdi-ammunition', title: t('projectiles.title'), desc: t('projectiles.description') },
  { to: '/sessions', icon: 'mdi-chart-line', title: t('sessions.title'), desc: t('sessions.description') },
];
</script>

<template>
  <div class="dashboard">
    <WCard>
      <template #header>
        <div class="wm-row">
          <span class="mdi mdi-view-dashboard" style="font-size: 1.6rem" />
          <span class="wm-ink" style="font-weight: 600">{{ t('dashboard.readyToStart') }}</span>
        </div>
      </template>
      <p>{{ t('dashboard.dataReady') }}</p>
      <p class="wm-muted">{{ t('dashboard.laterFeatures') }}</p>
    </WCard>

    <h3 class="wm-panel__title">{{ t('dashboard.quickActions') }}</h3>
    <WGrid :cols="3" :x-gap="16" :y-gap="16">
      <WGi v-for="a in actions" :key="a.to">
        <WCard class="action-card" @click="$router.push(a.to)">
          <div class="action-content">
            <span class="mdi action-icon" :class="a.icon" />
            <h4 class="wm-ink">{{ a.title }}</h4>
            <p class="wm-muted">{{ a.desc }}</p>
          </div>
        </WCard>
      </WGi>
    </WGrid>
  </div>
</template>

<style scoped>
.dashboard {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.action-card {
  cursor: pointer;
  height: 100%;
}

.action-content {
  text-align: center;
}

.action-icon {
  font-size: 3rem;
  display: block;
  margin-bottom: 8px;
  color: var(--wm-accent);
}
</style>
