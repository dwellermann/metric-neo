package main

import (
	"embed"
	"log"
	"log/slog"

	wails "github.com/wailsapp/wails/v3/pkg/application"
)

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
	app.RegisterService(wails.NewService(NewApp(app)))

	// Fenster als First-Class-Objekt
	app.Window.NewWithOptions(wails.WebviewWindowOptions{
		Title:            "Metric Neo",
		Width:            1024,
		Height:           768,
		BackgroundColour: wails.NewRGB(27, 38, 54),
		DevToolsEnabled:  true,
	})

	if err := app.Run(); err != nil {
		log.Fatal("Error:", err.Error())
	}
}
