package main

import (
	"embed"
	"log"
	"log/slog"
	"runtime"

	mnapp "metric-neo/internal/application"

	wails "github.com/wailsapp/wails/v3/pkg/application"
)

// AppVersion wird zur Build-Zeit per -ldflags -X main.AppVersion=... gesetzt
// (Version aus build/config.yml, siehe build/linux/Taskfile.yml).
var AppVersion = "dev"

// currentLocale steuert die Menü-Sprache (de/en). Wird vom Frontend via Event gesetzt.
var currentLocale = "de"

func init() {
	// Typ für das Sprachwechsel-Event registrieren (für typisierte Bindings)
	wails.RegisterEvent[string]("app:set-locale")
}

// menuLabels enthält alle Menütexte pro Sprache — natives Menü folgt der UI-Sprache.
var menuLabels = map[string]map[string]string{
	"de": {
		"file": "Datei", "quit": "Beenden",
		"view": "Ansicht", "sidebar": "Sidebar anzeigen", "dark": "Dunkelmodus", "fullscreen": "Vollbild",
		"settings": "Einstellungen", "vault": "Datenverzeichnis (Vault) wechseln…", "prefs": "Einstellungen…",
		"help": "Hilfe", "about": "Über Metric Neo", "repo": "GitHub-Repository öffnen",
	},
	"en": {
		"file": "File", "quit": "Quit",
		"view": "View", "sidebar": "Show Sidebar", "dark": "Dark Mode", "fullscreen": "Fullscreen",
		"settings": "Settings", "vault": "Change data directory (vault)…", "prefs": "Preferences…",
		"help": "Help", "about": "About Metric Neo", "repo": "Open GitHub repository",
	},
}

func tr(key string) string {
	if l, ok := menuLabels[currentLocale]; ok {
		if v, ok := l[key]; ok {
			return v
		}
	}
	return menuLabels["de"][key]
}

//go:embed all:frontend/dist
var assets embed.FS

//go:embed appicon.png
var icon []byte

func loadIcon() []byte {
	return icon
}

func main() {
	// Wails v3: explizites Application-Objekt statt wails.Run(&options.App{...})
	app := wails.New(wails.Options{
		Name:        "metric-neo",
		Description: "Ballistische Messdaten & Inventar-Verwaltung",
		LogLevel:    slog.LevelDebug,
		Assets: wails.AssetOptions{
			Handler: wails.AssetFileServerFS(assets),
		},
	})

	// Service registrieren (v3: Services statt Bind, mit explizitem App-Reference via DI)
	appService := NewApp(app)
	app.RegisterService(wails.NewService(appService))

	// Natives Anwendungsmenü (de/en, wird bei Sprachwechsel neu aufgebaut)
	createMenu(app, appService)
	app.Event.On("app:set-locale", func(e *wails.CustomEvent) {
		if loc, ok := e.Data.(string); ok && (loc == "de" || loc == "en") {
			currentLocale = loc
			createMenu(app, appService) // Menü mit neuer Sprache ersetzen
		}
	})

	// Fenster als First-Class-Objekt
	app.Window.NewWithOptions(wails.WebviewWindowOptions{
		Title:               "Metric Neo",
		Width:               1024,
		Height:              768,
		BackgroundColour:    wails.NewRGB(27, 38, 54),
		DevToolsEnabled:     true,
		UseApplicationMenu:  true, // Windows/Linux: Fenster-Menüleiste; macOS: global oben
	})

	if err := app.Run(); err != nil {
		log.Fatal("Error:", err.Error())
	}
}

// createMenu baut das native Menü — komplett deutsch, ohne Wails-/System-Standardtexte.
// Menüaktionen, die UI-State betreffen, werden als Events ans Frontend emittet ("menu:*").
func createMenu(app *wails.App, appService *App) {
	menu := app.NewMenu()

	// macOS: App-Menü (Über/Einstellungen/Beenden) automatisch oben in der Menüleiste
	if runtime.GOOS == "darwin" {
		menu.AddRole(wails.AppMenu)
	}

	// ── Datei ── (eigenes Submenü statt FileMenu-Rolle, damit kein doppeltes "Quit" kommt)
	fileMenu := menu.AddSubmenu(tr("file"))
	fileMenu.Add(tr("quit")).SetAccelerator("CmdOrCtrl+Q").OnClick(func(ctx *wails.Context) {
		app.Quit()
	})

	// Kein "Bearbeiten"-Menü: Die EditMenu-Rolle würde Undo/Copy/Paste erzeugen, die auf
	// Linux/GTK nicht zuverlässig ans WebView durchgereicht werden. Copy/Paste läuft über
	// das Webview-Kontextmenü (Rechtsklick) und Tastatur-Shortcuts im Webview selbst.

	// ── Ansicht ──
	viewMenu := menu.AddSubmenu(tr("view"))
	viewMenu.AddCheckbox(tr("sidebar"), true).SetAccelerator("CmdOrCtrl+B").OnClick(func(ctx *wails.Context) {
		app.Event.Emit("menu:toggle-sidebar", nil)
	})
	// Dunkelmodus-Checkbox initial mit System-Theme synchronisieren (sonst invertiert)
	darkMode := mnapp.GetSystemTheme() == "dark"
	viewMenu.AddCheckbox(tr("dark"), darkMode).SetAccelerator("CmdOrCtrl+Shift+D").OnClick(func(ctx *wails.Context) {
		app.Event.Emit("menu:toggle-theme", nil)
	})
	viewMenu.AddSeparator()
	viewMenu.Add(tr("fullscreen")).SetAccelerator("F11").OnClick(func(ctx *wails.Context) {
		app.Window.Current().ToggleFullscreen()
	})

	// ── Einstellungen ── (auf Linux/Windows eigenes Menü; macOS: landet via AppMenu oben)
	settingsMenu := menu.AddSubmenu(tr("settings"))
	settingsMenu.Add(tr("vault")).SetAccelerator("CmdOrCtrl+Shift+O").OnClick(func(ctx *wails.Context) {
		app.Event.Emit("menu:change-datadir", nil)
	})
	settingsMenu.Add(tr("prefs")).SetAccelerator("CmdOrCtrl+,").OnClick(func(ctx *wails.Context) {
		app.Event.Emit("menu:open-settings", nil)
	})

	// ── Hilfe ── (eigenes Submenü statt HelpMenu-Rolle, damit kein "Learn More on Wails" kommt)
	helpMenu := menu.AddSubmenu(tr("help"))
	helpMenu.Add(tr("about")).OnClick(func(ctx *wails.Context) {
		appService.ShowAbout()
	})
	helpMenu.Add(tr("repo")).OnClick(func(ctx *wails.Context) {
		app.Browser.OpenURL("https://github.com/dwellermann/metric-neo")
	})

	app.Menu.Set(menu)
}
