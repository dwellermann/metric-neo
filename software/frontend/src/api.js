// Zentrale Wails-v3-Bindings.
// Generiert via `wails3 generate bindings` nach `frontend/bindings/` (v2: `wailsjs/go/...` + window.go).
// In v3 sind Bindings ES-Module — kein window.go mehr, kein Warten auf Injektion nötig.
import * as App from '../bindings/metric-neo/app.js';

// Kompatibilität für Views: getBinding('ProfileListProfiles') → App.ProfileListProfiles
export const getBinding = (method) => App[method];

export { App };
export * from '../bindings/metric-neo/app.js';
