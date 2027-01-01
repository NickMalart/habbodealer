package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	g "xabbo.b7c.io/goearth"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	defer recoverAndReport("main")

	ext := g.NewExt(g.ExtInfo{
		Title:       "Packet Watcher",
		Description: "Watch incoming and outgoing packets without modifying them",
		Version:     "1.0.0",
		Author:      "Dubbo",
	})
	app := NewApp(ext)
	app.setupExt()

	err := wails.Run(&options.App{
		Title:     "G-Earth Packet Watcher",
		Width:     1280,
		Height:    800,
		MinWidth:  900,
		MinHeight: 560,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 15, G: 20, B: 28, A: 1},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
	})
	if err != nil {
		logPath := writeCrashLog("wails.Run", err, nil)
		showWindowsErrorBox("Packet Watcher Failed to Start", "Error: "+err.Error()+"\n\nLog: "+logPath)
		log.Fatal(err)
	}
}
