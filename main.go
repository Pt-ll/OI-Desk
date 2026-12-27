package main

import (
	"embed"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed phase0/*.html
var probeAssets embed.FS

func main() {
	// Create an instance of the app structure
	app := NewApp()
	probeFiles, err := fs.Sub(probeAssets, "phase0")
	if err != nil {
		panic(err)
	}
	probeHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/phase0/") { http.StripPrefix("/phase0/", http.FileServer(http.FS(probeFiles))).ServeHTTP(w, r); return }
		if strings.HasPrefix(r.URL.Path, "/plugins/") && app.foundation != nil && app.foundation.Plugins != nil {
			parts := strings.SplitN(strings.TrimPrefix(r.URL.Path, "/plugins/"), "/", 2)
			if len(parts) == 2 { if file, err := app.foundation.Plugins.AssetPath(r.Context(), parts[0], parts[1]); err == nil { http.ServeFile(w, r, filepath.Clean(file)); return } }
		}
		if _, err := os.Stat(r.URL.Path); err != nil { http.NotFound(w, r); return }
		http.NotFound(w, r)
	})

	// Create application with options
	err = wails.Run(&options.App{
		Title:  "OI-Desk",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: probeHandler,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
