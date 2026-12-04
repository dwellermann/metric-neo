---
name: Wails3 Dev
description: Build, dev and debug the metric-neo desktop app on Wails v3 (wails3 CLI, v3 application/window lifecycle, binding regeneration, WebKitGTK on Linux)
---

# Wails v3 Workflow für metric-neo

## CLI
- CLI heißt **`wails3`** (nicht `wails`): `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0`
- Projekt-Wurzel: `software/`
- Dev: `cd software && wails3 dev` (Vite-Devserver + App, Hot Reload)
- Build: `cd software && wails3 build` (Output nach `build/bin/`)
- Bindings nach Go-Änderungen: `cd software && wails3 generate module` → erzeugt `frontend/wailsjs/` und npm-Paket `@wailsio/runtime` (auf v3-Version gepinnt)

## v3 Lifecycle (Unterschied zu v2!)
- Kein `wails.Run(&options.App{...})` mehr. Stattdessen explizite Objekte in `main.go`:
  - `app := wails3.NewApplication(...)` mit Services
  - `window := app.NewWindow(...)` mit WebView-Optionen
- v2 `Bind: []interface{}{app}` → v3: Services werden explizit registriert (`app.Service(...)` oder via `wails3.NewService`)
- v2 `runtime.*` (Dialoge, Logging) → v3: direkte API auf Application/Window-Objekten (z. B. `app.Window.OpenFileDialog(...)`, `app.Log.Info(...)` o.ä.) — exakte Namen siehe v2→v3 Migrationsguide (wails.io)
- `OnStartup(ctx)`-Pattern entfällt → v3 Events/Services-Lifecycle nutzen

## Typische Stolperfallen
- **Linux/WebKitGTK:** v3 braucht **GTK4 + WebKitGTK 6.0** (nicht mehr webkit2gtk-4.1!).
  - Build: `libgtk-4-dev libwebkitgtk-6.0-dev` (apt) bzw. `gtk4 webkitgtk-6.0` (pacman)
  - Runtime: Binary braucht `libwebkit2gtk-6.0.so.4` UND die Helper-Prozesse unter `/usr/lib/webkitgtk-6.0/` (WebKitNetworkProcess etc.) — sonst abort mit "Unable to spawn a new child process"
  - **Starten:** `./run.sh` — startet direkt wenn systemweit installiert, sonst mit lokal entpacktem webkitgtk-6.0 (User-Namespace + Overlay, kein root nötig; lokal: `~/.local/share/metric-neo/webkit6`)
  - Build ohne systemweites webkitgtk-6.0 (rootless): `PKG_CONFIG_PATH=~/.local/share/metric-neo/webkit6-pc wails3 build` (lokale .pc-Dateien)
- **Embed:** `//go:embed all:frontend/dist` — `frontend/dist` muss vor Go-Build existieren (`npm run build` im frontend)
- **Generics in Bindings:** v3 generiert TS-Modelle in `frontend/wailsjs/go/models.ts` — nach Port immer `wails3 generate module` laufen lassen und Frontend-Typen prüfen
- **IPC/Events:** v2 `runtime.EventsOn` → v3 `window.On(...)` / Event-API der Window-Instanz

## Test-/Build-Checks (immer alle vier)
1. `cd software && go vet ./... && go test ./...`
2. `cd software/frontend && npm run build`
3. `cd software && wails3 build`
4. CI-Workflows in `.github/workflows/` mitziehen (Go-Version, wails3 statt wails)
