---
name: Wellermann UI
description: UI-Regeln für metric-neo: Vuetify0 (@vuetify/v0) headless Primitives + Wellermann Design System Tokens, Light/Dark-Theme, i18n (de/en Pflicht), Naive-UI ist raus
---

# Wellermann UI-Regeln (metric-neo)

## Stack
- **Vue 3 + vue-router (hash) + vue-i18n** bleiben
- **@vuetify/v0** (`npm i @vuetify/v0`) für logiklastige, headless Komponenten: DataTable/DataGrid, Dialog, Select/Combobox, Form + createValidation, NumberField, Menu/Popover, Tabs
- **Naive-UI ist deprecated** — keine `n-*` Komponenten mehr, Paket entfernen
- Einfache presentational Komponenten (Button, Card, Tag, Layout, Alert) selbst in `frontend/src/components/ui/` als Vue+CSS

## Design Tokens
- Quelle: `../KLUB/wellermann-design-system/tokens.json` / `tokens.css` (v0.1) → nach `frontend/src/assets/wellermann/` kopieren
- Farben/Typo/Spacing **nur** über CSS-Variablen aus den Tokens (`var(--...)`), keine harten Hex-Werte in Komponenten
- Light/Dark: Tokens liefern beide Paletten (`colors.light` / `colors.dark`) → Umschaltung über bestehenden Theme-Service (Backend `GetSystemTheme`) per `data-theme` Attribut auf `<html>`
- Akzentfarbe: `#F35815` (brand.accent)

## Vuetify0 MCP
- MCP-Server `vuetify` ist verbunden: `get_vuetify0_component_list`, `get_vuetify0_component_guide`, `get_vuetify0_composable_list`, `get_vuetify0_composable_guide` nutzen, BEVOR v0-Komponenten verwendet werden
- v0-Komponenten sind ungestylt: Logik/A11y von v0, Styling kommt von unseren `ui/`-Komponenten + Tokens
- v0 exposes State als `data-*` Attribute — CSS gegen diese Attribute stylen

## i18n (Pflicht)
- Alle UI-Texte über vue-i18n, **immer** `de.json` UND `en.json` pflegen
- Neue Views bekommen Route in `src/router/index.js` + Menü-Eintrag in `MainApp.vue`

## Komponenten-Schicht
- `frontend/src/components/ui/` — wiederverwendbare, token-gestylte Wrapper (WButton, WCard, WTag, WDialog …)
- Views in `frontend/src/views/` nutzen nur `ui/`-Komponenten + v0-Primitives, nie rohe v0-Komponenten direkt im Template ohne Styling
