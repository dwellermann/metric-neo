# TODO — Wails v3 + Vuetify0/Wellermann + Balistik (Dez 2026)

Finaler Plan vom 04.12.2026. Reihenfolge: Phase 0 → 1 → 2 → 3 → 4.
Entscheidungen: Wails **v3.0.0** direkt (kein v2.17-Zwischenschritt), UI auf **@vuetify/v0 + Wellermann Design System**, Balistik-Rechner **erweitert** (Wind + Zeroing + Clicks), Stack-Notiz nur in ROADMAP (kein ADR für Rust/GIO).

## Phase 0 — MCPs & Skills für OpenCode
- [x] `opencode.json` im Repo: MCPs eingerichtet (vuetify-mcp, context7, github)
- [x] Skill `.opencode/skills/wails3-dev/SKILL.md`
- [x] Skill `.opencode/skills/wellermann-ui/SKILL.md`
- [x] Skill `.opencode/skills/domain-rules/SKILL.md`

## Phase 1 — Build reparieren + Port auf Wails v3 (erledigt: v3.1.0)
- [x] Velocity-Test-Fix: 0 m/s als gültige Fehlmessung erlauben → `go test ./...` grün
- [x] `go.mod`: `github.com/wailsapp/wails/v3` v3.0.0, Go-Directive anheben, `go mod tidy`
- [x] `main.go` auf v3-Modell portieren (explizites Application/Window statt `wails.Run`)
- [x] `app.go` portieren (v2 `Bind`/`runtime.*` → v3 Services/APIs; Fachlogik bleibt)
- [x] `wails3` CLI installieren, `wailsjs/`-Bindings neu generieren, `@wailsio/runtime` auf v3 pinnen
- [x] Frontend: `npm install` (vite fix), `npm run build` grün
- [x] `wails.json` auf v3-Format anpassen, `build.sh` wieder +x
- [x] `wails3 build` (Linux) erfolgreich

## Phase 2 — UI: Naive-UI raus, Vuetify0 + Wellermann Design
- [x] Wellermann `tokens.css`/`tokens.json` aus `KLUB/wellermann-design-system` übernehmen, Light/Dark-Theme
- [x] `@vuetify/v0` installieren, Komponenten-Schicht `src/components/ui/` bauen
- [x] Views migrieren: Dashboard, Profiles, Projectiles, Sessions, SessionDetail, Sights, Settings + MainApp
- [x] Naive-UI komplett entfernen, i18n de/en erhalten

## Phase 3 — Build testen / CI
- [x] `go vet ./...`, `go test ./...`, `npm run build`, `wails3 build` alle grün
- [x] CI-Workflows auf Go-Version + wails3 umstellen, Quality Gates (vet/tests) aktivieren

## Phase 4 — Balistik-Konzept in ADR + Doku
- [x] ADR 004 `docs/adr/004-ballistics-calculator.md` (Punkt-Masse-Modell, BC G1/G7, Wind, Zeroing, Clicks, Grenzen)
- [x] `docs/specs/domain-model.md` ergänzen, Roadmap-Update
- [x] Stack-Notiz (Wails v3 bleibt) kurz in `docs/ROADMAP.md`
