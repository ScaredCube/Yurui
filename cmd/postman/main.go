package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	app := newPostmanApp()
	app.winRef = &windowRef{}
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeDark)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "Postman — Yurui",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			TitleBarHeight:    36,
			BackgroundColor:   "#141318",
			Width:             1180,
			Height:            760,
			MinWidth:          840,
			MinHeight:         560,
			StateKey:          "yurui-postman",
			Content:           ui.View(app.view),
		})
		app.win = win
		app.winRef.win = win
		win.Update(func() {
			app.maximized.Set(win.IsMaximized())
			app.syncWindowTheme(ui.Untrack(app.computeTokens))
		})
		win.OnMaximize(func() {
			win.Update(func() { app.maximized.Set(true) })
		})
		win.OnUnmaximize(func() {
			win.Update(func() { app.maximized.Set(false) })
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
