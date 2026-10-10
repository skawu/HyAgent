package main

import (
    "embed"
    "log"

    "github.com/wailsapp/wails/v2"
    "github.com/wailsapp/wails/v2/pkg/options"
    "github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// Frontend assets are built locally before wails build. No server or cloud UI.
//go:embed all:frontend/dist
var frontend embed.FS

func main() {
    bridge := &Bridge{}
    if err := wails.Run(&options.App{
        Title: "HyAgent · 工程工作台",
        Width: 1440,
        Height: 900,
        MinWidth: 1120,
        MinHeight: 740,
        AssetServer: &assetserver.Options{Assets: frontend},
        OnStartup: bridge.startup,
        OnShutdown: bridge.shutdown,
        Bind: []interface{}{bridge},
    }); err != nil {
        log.Fatal(err)
    }
}
