package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) view(c *ui.Context) {
	tok := a.currentTokens()
	theme.Apply(c, tok)
	a.syncWindowTheme(tok)

	ui.Column(c).Fill().Background(tok.BgCanvas).Children(func() {
		var winCtrl yui.WindowController
		if a.win != nil {
			winCtrl = a.win
		}
		tb := yui.TitleBar(c, "Yurui", fmt.Sprintf("%s · %s", tok.Name, a.currentContrast().String()), winCtrl)
		tb.Trailing(func() {
			compactBtn := yui.IconButton(c, "Compact header", yui.IconPanelTop()).
				Size(yui.SizeSM).
				Active(a.compactBar)
			if compactBtn.Clicked() {
				a.compactBar = !a.compactBar
			}
			yui.Tooltip(c, compactBtn.Element(), "Toggle compact top toolbar")
		})
		a.renderHeader(c, tok)

		yui.TabPanels(c, a.viewTab, func(page int) {
			yui.Scroll(c).Fill().Children(func() {
				ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(tok.Space.XL).Children(func() {
					ui.Column(c).FillWidth().MaxWidth(880).Gap(tok.Space.LG).Children(func() {
						switch page {
						case 0:
							a.renderGallery(c, tok)
						case 1:
							a.renderFormsAndFeedback(c, tok)
						case 2:
							a.renderOverlays(c, tok)
						case 3:
							a.renderWorkbench(c, tok)
						case 4:
							a.renderSchedule(c, tok)
						default:
							a.renderBenchmark(c, tok)
						}
					})
				})
			})
		}).Fill()

		yui.Dialog(c, &a.demoModalOpen, func(d *yui.DialogScope) {
			d.Header("Create New Workspace", "Configure a clean Warm & Quiet desktop profile.")
			d.Body(func() {
				yui.Field(c, "Profile Name", "Visible in window title and status bar", false, func() {
					yui.Input(c, &a.demoModalName).Label("Profile Name").FillWidth()
				})
				yui.Alert(c, "Opaque Surface Preset", "Applies crisp 1px borders and spring transitions.").
					Tone(yui.ToneAccent).
					FillWidth()
			})
			d.Footer(func() {
				if yui.Button(c, "Cancel").Clicked() {
					d.Close()
				}
				if yui.PrimaryButton(c, "Create").Clicked() {
					d.Close()
					yui.ShowToast(c, "Profile Created", fmt.Sprintf("Created %q.", a.demoModalName), yui.ToneSuccess)
				}
			})
		})

		yui.Dialog(c, &a.editEventOpen, func(d *yui.DialogScope) {
			d.Width(420)
			d.Header("Edit Event", "Update the selected event's title, location, or start time.")
			d.Body(func() {
				yui.Field(c, "Title", "", false, func() {
					yui.Input(c, &a.editEventTitle).Label("Event title").FillWidth()
				})
				yui.Field(c, "Location", "", false, func() {
					yui.Input(c, &a.editEventLoc).Label("Event location").FillWidth()
				})
				yui.Field(c, "Start Time", "", false, func() {
					yui.TimePicker(c, &a.editEventTime).StepMinutes(5).Width(140)
				})
			})
			d.Footer(func() {
				if yui.Button(c, "Cancel").Clicked() {
					d.Close()
				}
				if yui.PrimaryButton(c, "Save").Clicked() {
					for i := range a.schedEvents {
						if a.schedEvents[i].ID == a.editEventID {
							dur := a.schedEvents[i].End.Sub(a.schedEvents[i].Start)
							if dur <= 0 {
								dur = time.Hour
							}
							oldStart := a.schedEvents[i].Start
							newStart := time.Date(oldStart.Year(), oldStart.Month(), oldStart.Day(), a.editEventTime.Hour(), a.editEventTime.Minute(), 0, 0, oldStart.Location())
							a.schedEvents[i].Title = a.editEventTitle
							a.schedEvents[i].Location = a.editEventLoc
							a.schedEvents[i].Start = newStart
							a.schedEvents[i].End = newStart.Add(dur)
							break
						}
					}
					d.Close()
					yui.ShowToast(c, "Event Updated", a.editEventTitle, yui.ToneSuccess)
				}
			})
		})

		yui.Dialog(c, &a.confirmClearOpen, func(d *yui.DialogScope) {
			d.Width(400)
			d.Header("Clear Build & Glyph Cache?", "Temporary textures and layout caches will be regenerated on next draw.")
			d.Footer(func() {
				if yui.Button(c, "Cancel").Clicked() {
					d.Close()
				}
				if yui.DangerButton(c, "Clear Cache").Clicked() {
					d.Close()
					a.statusMessage = "Build & glyph cache cleared."
					yui.ShowToast(c, "Cache Cleared", "Temporary glyph and layout caches removed.", yui.ToneDanger)
				}
			})
		})

		yui.ToastViewport(c)
	})
}

func (a *labApp) renderHeader(c *ui.Context, tok theme.Tokens) {
	padTop := float32(4)
	padBottom := tok.Space.MD
	if a.compactBar {
		padTop = 2
		padBottom = tok.Space.SM
	}

	ui.Row(c).
		FillWidth().
		Background(tok.BgSurface).
		Padding(padTop, tok.Space.LG, padBottom, tok.Space.LG).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Gap(tok.Space.MD).
		Children(func() {
			yui.Tabs(c, &a.viewTab, "Core", "Forms", "Overlays", "Workbench", "Schedule", "Settings")

			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				yui.Dropdown(c, &a.paletteIndex, a.paletteOptions()).Width(180)
				yui.Tabs(c, &a.modeTab, "Dark", "Light")
			})
		})

	yui.Divider(c)
}
