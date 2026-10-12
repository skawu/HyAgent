package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// Frontend assets are built locally before wails build. No server or cloud UI.
//
//go:embed all:frontend/dist
var frontend embed.FS

func main() {
	bridge := &Bridge{}
	if err := wails.Run(&options.App{
		Title:       "HyAgent · 工程工作台",
		Width:       1440,
		Height:      900,
		MinWidth:    1120,
		MinHeight:   740,
		AssetServer: &assetserver.Options{Assets: frontend},
		OnStartup:   bridge.startup,
		OnShutdown:  bridge.shutdown,
		Bind:        []interface{}{bridge},
		// P0A-08 R3-D: measured per-PID, the embedded Chromium GPU process was the largest single idle consumer
		// (98.8 MB and 0.42% of one core while the page was completely static). Compositing this text-only UI on the
		// GPU buys nothing and costs a process, so it runs on the software renderer. Nothing the workbench does is
		// removed, and the per-PID numbers after the change are in the R3-D report.
		Windows: &windows.Options{WebviewGpuIsDisabled: true},
	}); err != nil {
		log.Fatal(err)
	}
}
