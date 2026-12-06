<template>
  <div class="page">
    <div class="view-head">
      <h1 class="view-title"><span class="mdi mdi-chart-bell-curve-cumulative"></span>{{ t('ballistics.title') }}</h1>
      <div class="view-actions">
        <WButton variant="primary" :disabled="calculating" @click="calculate">
          {{ calculating ? '…' : t('ballistics.calculate') }}
        </WButton>
      </div>
    </div>

    <WCard>
      <WForm :model="form">
        <div class="form-grid">
          <WFormItem :label="t('ballistics.projectile')">
            <WSelect v-model="form.projectileId" :options="projectileOptions" />
          </WFormItem>
          <WFormItem :label="t('ballistics.profile')">
            <WSelect v-model="form.profileId" :options="profileOptions" />
          </WFormItem>
          <WFormItem :label="t('ballistics.optic')">
            <WSelect v-model="form.opticProfileId" :options="opticOptions" />
          </WFormItem>
          <WFormItem :label="t('ballistics.reticle')">
            <WSelect v-model="form.reticleId" :options="reticleOptions" />
          </WFormItem>
          <WFormItem :label="t('ballistics.velocity') + ' — ' + t('ballistics.velocityHint')">
            <WNumberField v-model="form.velocityMPS" :min="0" :step="1" />
          </WFormItem>
          <WFormItem :label="t('ballistics.session')">
            <WSelect v-model="form.sessionId" :options="sessionOptions" />
          </WFormItem>
          <WFormItem :label="t('ballistics.zero')">
            <WNumberField v-model="form.zeroDistanceM" :min="1" :step="10" />
          </WFormItem>
          <WFormItem :label="t('ballistics.windSpeed')">
            <WNumberField v-model="form.windSpeedMPS" :min="0" :step="0.5" />
          </WFormItem>
          <WFormItem :label="t('ballistics.windDir')">
            <WNumberField v-model="form.windDirectionDeg" :min="-180" :max="180" :step="15" />
          </WFormItem>
          <WFormItem :label="t('ballistics.zoom')" v-if="selectedOptic && selectedOptic.focalPlane === 'SFP'">
            <WNumberField v-model="form.zoom" :min="selectedOptic.minZoom || 1" :max="selectedOptic.maxZoom || 25" :step="1" />
          </WFormItem>
          <WFormItem :label="t('ballistics.maxDist')">
            <WNumberField v-model="form.maxDistanceM" :min="50" :step="50" />
          </WFormItem>
          <WFormItem :label="t('ballistics.temp')">
            <WNumberField v-model="form.temperatureC" :step="1" />
          </WFormItem>
        </div>
      </WForm>
    </WCard>

    <div v-if="result" class="result-grid">
      <!-- Trajektorie-Tabelle -->
      <WCard :title="t('ballistics.title')">
        <WTable :columns="columns" :data="result.samples" :pagination="{ pageSize: 15 }" />
      </WCard>

      <!-- Klicks -->
      <WCard v-if="result.clicks && result.clicks.length" :title="t('ballistics.clicks') + ' (' + result.clickUnit + ')'">
        <WTable :columns="clickColumns" :data="result.clicks" :pagination="false" />
      </WCard>

      <!-- Reticle-SVG mit Trajektorie-Overlay -->
      <WCard v-if="reticle" :title="t('ballistics.reticleView') + ' — ' + reticle.name + ' (' + reticle.unit + ')'">
        <svg
          class="reticle-svg"
          :viewBox="`-7 -7 14 14`"
          role="img"
          :aria-label="reticle.name"
        >
          <!-- Absehen-Primitives -->
          <template v-for="(p, i) in reticle.primitives" :key="i">
            <line v-if="p.type === 'line'" :x1="p.x1" :y1="-p.y1" :x2="p.x2" :y2="-p.y2" class="ret-line" :stroke-width="p.strokeWidth || 0.05" />
            <circle v-else-if="p.type === 'dot'" :cx="p.x" :cy="-p.y" :r="p.r" class="ret-dot" />
            <circle v-else-if="p.type === 'circle'" :cx="p.x" :cy="-p.y" :r="p.r" class="ret-line" fill="none" :stroke-width="p.strokeWidth || 0.05" />
            <text v-else-if="p.type === 'text'" :x="p.x" :y="-p.y" class="ret-text" :font-size="p.size || 0.5">{{ p.text }}</text>
            <path v-else-if="p.type === 'chevron'" :d="chevronPath(p)" class="ret-line" fill="none" :stroke-width="p.strokeWidth || 0.05" />
            <template v-else-if="p.type === 'hashLadder'">
              <line v-for="n in p.count" :key="n" :x1="p.x - p.step * 0.3" :y1="-(p.y + n * p.step)" :x2="p.x + p.step * 0.3" :y2="-(p.y + n * p.step)" class="ret-line" :stroke-width="p.strokeWidth || 0.05" />
            </template>
          </template>
          <!-- Trajektorie-Overlay (MRAD/MOA-Koordinaten, y invertiert fürs SVG) -->
          <polyline
            v-if="result.reticle && result.reticle.points.length"
            :points="overlayPoints"
            class="traj-line"
            fill="none"
          />
          <circle
            v-if="result.reticle && result.reticle.points.length"
            :cx="overlayPointsLast.x"
            :cy="overlayPointsLast.y"
            r="0.15"
            class="traj-hit"
          />
        </svg>
        <p class="wm-meta" v-if="result.reticle">
          SFP-Skalierung: {{ result.reticle.scaleFactor.toFixed(3) }} · Einheit: {{ result.reticle.unit }}
        </p>
      </WCard>
    </div>

    <WEmpty v-else :description="t('ballistics.title')" />
  </div>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue';
import { useI18n } from 'vue-i18n';
import { getBinding } from '../api.js';
import { useMessage } from '../composables/message.js';
import { WButton, WCard, WForm, WFormItem, WNumberField, WSelect, WTable, WEmpty } from '../components/ui';

const { t } = useI18n();
const message = useMessage();

const projectiles = ref([]);
const profiles = ref([]);
const optics = ref([]);
const reticles = ref([]);
const sessions = ref([]);

const form = ref({
  projectileId: null,
  profileId: null,
  opticProfileId: null,
  reticleId: null,
  velocityMPS: null,
  sessionId: null,
  zeroDistanceM: 100,
  windSpeedMPS: 0,
  windDirectionDeg: 0,
  zoom: null,
  maxDistanceM: 500,
  temperatureC: null,
});

const calculating = ref(false);
const result = ref(null);

const projectileOptions = computed(() => projectiles.value.map(p => ({ label: `${p.name} (${p.weightGrams} g, BC ${p.bc})`, value: p.id })));
const profileOptions = computed(() => profiles.value.map(p => ({ label: p.name, value: p.id })));
const opticOptions = computed(() => optics.value.map(o => ({ label: o.modelName, value: o.id })));
const reticleOptions = computed(() => reticles.value.map(r => ({ label: `${r.name} (${r.unit})`, value: r.id })));
const sessionOptions = computed(() => sessions.value.map(s => ({ label: `${s.profileName} · ${s.projectileName} (${s.validShotCount}/${s.shotCount})`, value: s.id })));

const selectedOptic = computed(() => optics.value.find(o => o.id === form.value.opticProfileId) || null);
const reticle = computed(() => reticles.value.find(r => r.id === form.value.reticleId) || null);

const columns = [
  { title: t('ballistics.distance'), key: 'distanceM', mono: true },
  { title: t('ballistics.drop'), key: 'dropCM', render: (r) => r.dropCM.toFixed(2), mono: true },
  { title: t('ballistics.windage'), key: 'windageCM', render: (r) => r.windageCM.toFixed(2), mono: true },
  { title: t('ballistics.velocityShort'), key: 'velocityMPS', render: (r) => r.velocityMPS.toFixed(1), mono: true },
  { title: t('ballistics.energy'), key: 'energyJ', render: (r) => r.energyJ.toFixed(1), mono: true },
  { title: t('ballistics.tof'), key: 'timeS', render: (r) => r.timeS.toFixed(3), mono: true },
];

const clickColumns = [
  { title: t('ballistics.distance'), key: 'distanceM', mono: true },
  { title: t('ballistics.clicks'), key: 'clicks', render: (r) => r.clicks.toFixed(1), mono: true },
];

// SVG: y-Achse ist invertiert (SVG y nach unten) → wir negieren beim Rendern
const overlayPoints = computed(() => {
  if (!result.value?.reticle) return '';
  return result.value.reticle.points.map(p => `${p.x},${-p.y}`).join(' ');
});
const overlayPointsLast = computed(() => {
  const pts = result.value?.reticle?.points || [];
  const last = pts[pts.length - 1] || { x: 0, y: 0 };
  return { x: last.x, y: -last.y };
});

function chevronPath(p) {
  const s = p.size || 0.4;
  return `M ${p.x - s} ${-(p.y + s)} L ${p.x} ${-p.y} L ${p.x + s} ${-(p.y + s)}`;
}

async function calculate() {
  if (!form.value.projectileId) {
    message.error(t('ballistics.projectile'));
    return;
  }
  calculating.value = true;
  try {
    const fn = getBinding('BallisticsCalculate');
    const res = await fn({
      projectileId: form.value.projectileId,
      profileId: form.value.profileId || '',
      opticProfileId: form.value.opticProfileId || '',
      reticleId: form.value.reticleId || '',
      velocityMPS: form.value.velocityMPS ?? null,
      sessionId: form.value.sessionId || '',
      zeroDistanceM: form.value.zeroDistanceM || 100,
      windSpeedMPS: form.value.windSpeedMPS || 0,
      windDirectionDeg: form.value.windDirectionDeg || 0,
      maxDistanceM: form.value.maxDistanceM || 500,
      stepM: 10,
      zoom: form.value.zoom ?? null,
      temperatureC: form.value.temperatureC ?? null,
    });
    if (res?.success) {
      result.value = res.data;
    } else {
      message.error(res?.error || 'Error');
    }
  } catch (err) {
    message.error(err.message);
  } finally {
    calculating.value = false;
  }
}

onMounted(async () => {
  const [pr, pf, op, rt, se] = await Promise.all([
    getBinding('ProjectileListProjectiles')(),
    getBinding('ProfileListProfiles')(),
    getBinding('OpticListOptics')(),
    getBinding('ReticleListReticles')(),
    getBinding('SessionListSessions')(),
  ]);
  if (pr?.success) projectiles.value = pr.data || [];
  if (pf?.success) profiles.value = pf.data || [];
  if (op?.success) optics.value = op.data || [];
  if (rt?.success) reticles.value = rt.data || [];
  if (se?.success) sessions.value = se.data || [];
  if (projectiles.value.length) form.value.projectileId = projectiles.value[0].id;
  if (profiles.value.length) form.value.profileId = profiles.value[0].id;
  if (optics.value.length) form.value.opticProfileId = optics.value[0].id;
  if (reticles.value.length) form.value.reticleId = reticles.value[0].id;
});
</script>

<style scoped>
.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
}
.result-grid {
  display: grid;
  gap: 16px;
  margin-top: 16px;
}
.reticle-svg {
  width: 100%;
  max-width: 480px;
  aspect-ratio: 1;
  background: var(--wm-tint);
  border: 1px solid var(--wm-rule);
  display: block;
  margin: 0 auto;
}
.ret-line { stroke: var(--wm-ink); }
.ret-dot { fill: var(--wm-ink); }
.ret-text { fill: var(--wm-muted); font-family: var(--wm-font-tech); }
.traj-line { stroke: var(--wm-accent); stroke-width: 0.08; stroke-dasharray: 0.25 0.15; }
.traj-hit { fill: var(--wm-accent); }
</style>
