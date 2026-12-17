//go:build !js

package main

import (
	"flag"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/internal/demofonts"
	"github.com/ScaredCube/Yurui/theme"
)

func main() {
	_ = demofonts.Register()
	story := flag.String("story", "home-hero", "story ID to launch")
	mode := flag.String("mode", "dark", "theme mode: dark or light")
	preset := flag.String("preset", "lavender", "theme preset: lavender, sakura, or ink")
	contrast := flag.String("contrast", "standard", "contrast: standard, medium, or high")
	flag.Parse()

	app := newDemoApp(*story, parseDarkMode(*mode), parsePreset(*preset), parseContrast(*contrast))
	var win *mygo.Window

	app.onThemeSync = func(tok theme.Tokens) {
		if win == nil {
			return
		}
		if tok.IsDark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
		_ = win.SetBackgroundColor(app.bgHex(tok))
	}

	mygo.App.WhenReady(func() {
		initTok := ui.Untrack(app.computeTokens)
		if initTok.IsDark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:           "Yurui Demo — " + *story,
			BackgroundColor: app.bgHex(initTok),
			Width:           960,
			Height:          640,
			Content:         ui.View(app.view),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
