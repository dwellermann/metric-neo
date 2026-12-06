import { chromium } from 'playwright';
import { readFileSync } from 'fs';
const appjs = readFileSync('bindings/metric-neo/app.js', 'utf8');
const id2name = {};
for (const m of appjs.matchAll(/export function (\w+)\([^)]*\) \{\s*return \$Call\.ByID\((\d+)/g)) id2name[m[2]] = m[1];
const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
const errors = [];
page.on('pageerror', (e) => errors.push('PAGEERROR: ' + e.message));
const ballResult = {
  samples: [
    { distanceM: 0, timeS: 0, velocityMPS: 800, energyJ: 3486, dropCM: 0, windageCM: 0, dropAdjustmentMRAD: 0, windageAdjustmentMRAD: 0 },
    { distanceM: 100, timeS: 0.13, velocityMPS: 720, energyJ: 2825, dropCM: 0.1, windageCM: 0.2, dropAdjustmentMRAD: 0.001, windageAdjustmentMRAD: 0.002 },
    { distanceM: 300, timeS: 0.45, velocityMPS: 550, energyJ: 1647, dropCM: -38.5, windageCM: 6.3, dropAdjustmentMRAD: 1.283, windageAdjustmentMRAD: 0.21 },
  ],
  clicks: [
    { distanceM: 100, clicks: 0.0, unit: 'MRAD' },
    { distanceM: 300, clicks: 12.8, unit: 'MRAD' },
  ],
  clickUnit: 'MRAD',
  sightAngleMRAD: 0.05,
  zeroDistanceM: 100,
  velocityMPS: 800,
  reticle: { unit: 'MRAD', scaleFactor: 1, points: [{ x: 0, y: 0, distanceM: 0 }, { x: 0.002, y: -0.001, distanceM: 100 }, { x: 0.21, y: -1.283, distanceM: 300 }] },
};
await page.route('**/wails/runtime', async (route) => {
  const body = JSON.parse(route.request().postData());
  const name = id2name[String(body?.args?.methodID)] || '?';
  let data = null;
  if (name === 'NeedsSetup') data = false;
  else if (name === 'GetSystemTheme') data = 'light';
  else if (name === 'GetChronoConfig') data = { enabled: false, port: '', baudRate: 9600, autoRecord: true };
  else if (name === 'ProjectileListProjectiles') data = [{ id: 'j1', name: 'JSB Exact', weightGrams: 0.659, bc: 0.5, diameterMM: 4.52, bcDragModel: 'G1' }];
  else if (name === 'ProfileListProfiles') data = [{ id: 'p1', name: 'HW 77', sightHeightMM: 45 }];
  else if (name === 'OpticListOptics') data = [{ id: 'o1', modelName: 'Scope X', type: 'scope', clickValue: 0.1, clickUnit: 'MRAD', focalPlane: 'FFP', minZoom: 4, maxZoom: 16, referenceZoom: 16 }];
  else if (name === 'ReticleListReticles') data = [{ id: 'r1', name: 'Duplex', unit: 'MRAD', primitives: [{ type: 'line', x1: -6, y1: 0, x2: 6, y2: 0, strokeWidth: 0.05 }, { type: 'dot', x: 1, y: 0, r: 0.1 }] }];
  else if (name === 'SessionListSessions') data = [{ id: 's1', profileName: 'HW 77', projectileName: 'JSB', shotCount: 5, validShotCount: 5 }];
  else if (name === 'BallisticsCalculate') data = ballResult;
  else if (/List/.test(name)) data = [];
  const plain = ['NeedsSetup', 'GetSystemTheme', 'Greet'];
  await route.fulfill({ contentType: 'application/json', body: JSON.stringify(plain.includes(name) ? data : { success: true, data, error: '' }) });
});
await page.goto('http://localhost:4789/#/ballistics', { waitUntil: 'networkidle' });
await page.waitForTimeout(900);
console.log('nav has ballistics:', await page.locator('.wm-nav-link', { hasText: 'Ballistik' }).count());
console.log('form fields:', await page.locator('.wm-field').count());
await page.locator('button', { hasText: 'Berechnen' }).first().click();
await page.waitForTimeout(600);
console.log('sample rows:', await page.locator('.wm-table tbody tr').count());
console.log('svg reticle present:', await page.locator('svg.reticle-svg').count());
console.log('reticle primitives rendered:', await page.locator('svg.reticle-svg line, svg.reticle-svg circle').count());
console.log('trajectory polyline:', await page.locator('svg.reticle-svg polyline.traj-line').count());
console.log('traj points:', await page.locator('polyline.traj-line').getAttribute('points'));
console.log('ERRORS:', errors.slice(0, 4));
await browser.close();
