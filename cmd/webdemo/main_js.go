//go:build js && wasm

package main

import (
	"log"
	"syscall/js"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

func main() {
	global := js.Global()
	search := global.Get("location").Get("search")
	params := global.Get("URLSearchParams").New(search)

	getParam := func(key, fallback string) string {
		v := params.Call("get", key)
		if v.IsNull() || v.IsUndefined() {
			return fallback
		}
		s := v.String()
		if s == "" {
			return fallback
		}
		return s
	}

	initStory := getParam("story", "home-hero")
	initMode := getParam("mode", "dark")
	initPreset := getParam("preset", "lavender")
	initContrast := getParam("contrast", "standard")

	app := newDemoApp(
		initStory,
		parseDarkMode(initMode),
		parsePreset(initPreset),
		parseContrast(initContrast),
	)

	var win *mygo.Window
	app.onThemeSync = func(tok theme.Tokens) {
		doc := global.Get("document")
		root := doc.Get("documentElement")
		if tok.IsDark {
			root.Call("setAttribute", "data-mygo-theme", "dark")
		} else {
			root.Call("setAttribute", "data-mygo-theme", "light")
		}
		bgHex := app.bgHex(tok)
		if body := doc.Get("body"); !body.IsNull() && !body.IsUndefined() {
			body.Get("style").Set("background", bgHex)
		}
		if win != nil {
			_ = win.SetBackgroundColor(bgHex)
		}
	}

	mygo.App.WhenReady(func() {
		initTok := ui.Untrack(app.computeTokens)
		if initTok.IsDark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}

		win = mygo.NewWindow(mygo.WindowOptions{
			Title:           "Yurui Live",
			BackgroundColor: app.bgHex(initTok),
			Content:         ui.View(app.view),
		})
		win.Update(func() {
			app.onThemeSync(ui.Untrack(app.computeTokens))
		})

		msgHandler := js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) == 0 || win == nil {
				return nil
			}
			data := args[0].Get("data")
			if data.IsNull() || data.IsUndefined() || data.Type() != js.TypeObject {
				return nil
			}
			tVal := data.Get("type")
			if tVal.Type() != js.TypeString {
				return nil
			}
			switch tVal.String() {
			case "yurui:theme":
				mode := stringField(data, "mode", "")
				preset := stringField(data, "preset", "")
				contrast := stringField(data, "contrast", "")
				win.Update(func() {
					if mode == "" {
						if app.darkMode.Peek() {
							mode = "dark"
						} else {
							mode = "light"
						}
					}
					if preset == "" {
						preset = "lavender"
					}
					if contrast == "" {
						contrast = "standard"
					}
					app.applyThemeParams(mode, preset, contrast)
				})
			case "yurui:story":
				nextStory := stringField(data, "story", "")
				if nextStory != "" {
					win.Update(func() {
						app.storyID.Set(nextStory)
					})
				}
			}
			return nil
		})
		global.Call("addEventListener", "message", msgHandler)

		parent := global.Get("parent")
		if !parent.IsNull() && !parent.IsUndefined() && !parent.Equal(global) {
			parent.Call("postMessage", map[string]any{
				"type":  "yurui:ready",
				"story": initStory,
			}, "*")
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func stringField(obj js.Value, key, fallback string) string {
	v := obj.Get(key)
	if v.IsNull() || v.IsUndefined() || v.Type() != js.TypeString {
		return fallback
	}
	return v.String()
}
