package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/src
var assets embed.FS

func main() {
	startHidden := false
	for _, a := range os.Args[1:] {
		if a == "--tray" || a == "--hidden" {
			startHidden = true
		}
	}

	app := NewApp(startHidden)

	err := wails.Run(&options.App{
		Title:             "AltShift",
		Width:             480,
		Height:            660,
		MinWidth:          420,
		MinHeight:         560,
		StartHidden:       startHidden,
		HideWindowOnClose: true,
		BackgroundColour:  &options.RGBA{R: 17, G: 24, B: 39, A: 1},
		AssetServer:       &assetserver.Options{Assets: assets},
		OnStartup:         app.startup,
		OnDomReady:        app.domReady,
		OnBeforeClose:     app.beforeClose,
		OnShutdown:        app.shutdown,
		Bind:              []interface{}{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "AltShift-1f5b7c0e-6b2a-4f0e-9d3c-7a1b2c3d4e5f",
			OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
				app.ShowWindow()
			},
		},
		Windows: &windows.Options{
			Theme: windows.Dark,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
