package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/internal/demofonts"
)

func main() {
	_ = demofonts.Register()
	app := newLabApp()
	app.winRef = &windowRef{}
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeDark)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "Yurui — Theme Lab",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			TitleBarHeight:    36,
			BackgroundColor:   "#141218",
			Width:             1080,
			Height:            720,
			MinWidth:          780,
			MinHeight:         540,
			StateKey:          "yurui-lab",
			Content:           ui.View(app.view),
		})
		app.win = win
		app.winRef.win = win
		win.Update(func() {
			app.maximized.Set(win.IsMaximized())
			app.syncWindowTheme(ui.Untrack(app.computeTokens))
		})
		win.OnMaximize(func() {
			win.Update(func() {
				app.maximized.Set(true)
			})
		})
		win.OnUnmaximize(func() {
			win.Update(func() {
				app.maximized.Set(false)
			})
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
