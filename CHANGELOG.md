# Changelog

All notable changes to Metric Neo are documented in this file.

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).
Versioning follows [Semantic Versioning](https://semver.org/).

---

## [0.2.0] — 2026-12-07

### Added
- **Ballistik-Rechner** (ADR 004): Trajektorie, Drop/Drift, Restenergie, ToF, Click-Tabelle — Physik via `go_ballisticcalc` (LGPL-3.0, GPL-kompatibel), v0 manuell oder Ø aus Session, Wind, Zero, Temperatur
- **Optik-Mechanik & Absehen** (ADR 005): OpticProfile (Klickwert MRAD/MOA/cm@100m, FFP/SFP + referenceZoom, Verstellbereich, Bauhöhe) und Reticle (Vektor-JSON → SVG) als getrennte JSON-Objekte; Migration von Legacy-Sights; Default-Reticle „Duplex"
- `BallisticsView`: Formular + Trajektorie-Tabelle + SVG-Reticle mit Trajektorie-Overlay (MRAD/MOA, SFP-Skalierung)
- Reticle-Editor (JSON) in der Optiken-Ansicht; Kaliber + BC-Modell (G1/G7) am Projektil (Pflicht für Rechner)

## [0.1.0] — 2026-12-06

### Added
- Natives Anwendungsmenü (Datei/Ansicht/Einstellungen/Hilfe), lokalisiert de/en, mit About-Dialog und Version aus Build
- UI: Vuetify0 (`@vuetify/v0`, headless) + Wellermann Design System — volle Fensterbreite, View-Toolbar, sticky Tabellen-Header, Sidebar kollabierbar, Fokus in Akzentfarbe
- `run.sh` startet die App auch ohne systemweites WebKitGTK-6.0 (User-Namespace)

### Changed
- **Wails v2 → v3.1.0**: neuer App-/Window-Lifecycle (Services statt Bindings), Taskfile-Build (`wails3 build`), Linux braucht GTK4/WebKitGTK-6.0
- Naive-UI entfernt; alle Views auf UI-Kit umgestellt
- **Lizenz: MIT → GPL-3.0**
- CI: Go 1.26, Node 22, wails3, Quality-Gates (go vet/test, frontend build) als Pflicht für Releases

### Fixed
- `Velocity` = 0 m/s ist gültige Fehlmessung (vorher Test-Fehler/Panic) — alle Go-Tests grün
- Session-Detail/Sights-View crashten durch fehlende Imports nach der UI-Migration

### Planned
- Ballistik-Rechner (Trajektorie, Wind, Zeroing, Clicks) — Konzept in ADR 004
- Automated download page with platform detection

---

## [0.1.1] — 2026-03-27

### Fixed
- Arch Linux: hyphens in version strings are now automatically stripped for pacman packages (`0.1.0-alpha` → `0.1.0alpha`) — pacman does not allow hyphens in version numbers
- Ubuntu: package dependency corrected from `libwebkit2gtk-4.0-37` to `libwebkit2gtk-4.1-0` — Ubuntu 24.04 no longer ships WebKit 4.0

### Changed
- All Linux builds now uniformly use WebKit 4.1 (`webkit2_41`)
- Ubuntu build runner upgraded to `ubuntu-24.04` (was `ubuntu-22.04`)
- CI/CD: Actions prepared for Node.js 24 (`FORCE_JAVASCRIPT_ACTIONS_TO_NODE24`)
- Artifacts are now delivered with OS and architecture in the filename:
  `metric-neo_VERSION_ubuntu24_amd64.deb` etc.
- GitHub Release is now created automatically on tag push (`softprops/action-gh-release`)
- Go module and npm caching enabled in all build jobs

---

## [0.1.0] — 2026-02-19 — "Absolut Alpha"

First public alpha release.

### Added
- **Domain model:** core entities and value objects (Shot, Session, Projectile, Profile, Sight)
- **Ballistic calculations:** velocity (m/s), kinetic energy (J), standard deviation, extreme spread
- **Persistence:** local JSON files with snapshot pattern (immutable historical records)
- **RS232 integration:** auto-discovery and ingestion of LMBR chronograph data
- **UI:** session management, shot visualisation, profile and projectile management (Vue.js + Naive UI)
- **Setup dialog:** data directory selection on first launch
- **Platforms:** Fedora 43, Windows 10/11

### Known limitations
- WebKitGTK version conflicts on other Linux distributions (Ubuntu, Arch) — only Fedora 43 officially supported
- Windows distribution is portable (no installer)
- Some USB-RS232 adapters require additional udev rules on Linux

---

[Unreleased]: https://github.com/dwellermann/metric-neo/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/dwellermann/metric-neo/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/dwellermann/metric-neo/releases/tag/v0.1.0
