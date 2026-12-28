package main

import (
	"embed"
	"os"

	"RuneBuilder/internal/singleinstance"
	"RuneBuilder/internal/updater"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

// appVersion is overridden at build time in CI via -ldflags "-X main.appVersion=X.Y.Z"
var appVersion = "1.0.0"

func main() {
	go updater.CleanupOldExecutable()

	justUpdated := false
	for _, arg := range os.Args[1:] {
		if arg == "--updated" {
			justUpdated = true
			break
		}
	}

	app := NewApp(appVersion, justUpdated)

	guard, ok := singleinstance.AcquireOrPrompt(app.preferredLanguage())
	if !ok {
		return
	}
	defer guard.Close()
	app.setInstanceGuard(guard)

	err := wails.Run(&options.App{
		Title:         "RuneBuilder",
		Width:         1340,
		Height:        840,
		MinWidth:      1080,
		MinHeight:     700,
		Frameless:     true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 9, G: 12, B: 17, A: 255},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableWindowIcon:                 false,
			DisableFramelessWindowDecorations: false,
			Theme:                             windows.Dark,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
