package main

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) view() {
	tokensMemo := ui.NewMemo(func() theme.Tokens { return a.computeTokens() })
	initTok := tokensMemo.Peek()
	// Root-scoped theme registration so cleanup belongs strictly to the window lifecycle.
	theme.Apply(initTok)
	a.syncWindowTheme(initTok)
	ui.Watch(tokensMemo.Get, func(tok, _ theme.Tokens) {
		theme.Apply(tok)
		a.syncWindowTheme(tok)
	})

	subtitle := ui.NewMemo(func() string {
		tok := theme.Current()
		return fmt.Sprintf("%s · %s", tok.Name, a.currentContrast().String())
	})

	ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(theme.Current().BgCanvas) }),
		).
		Children(func() {
			var winCtrl yui.WindowController
			if a.winRef != nil {
				winCtrl = a.winRef
			}
			yui.TitleBar("Yurui", subtitle, winCtrl).
				Maximized(a.maximized).
				Trailing(func() {
					compactBtn := yui.IconButton("Compact header", yui.IconPanelTop()).
						Size(yui.SizeSM).
						Active(a.compactBar).
						OnClick(func() { a.compactBar.Set(!a.compactBar.Peek()) })
					yui.Tooltip(compactBtn.Element(), "Toggle compact top toolbar")
				})

			a.renderHeader()

			yui.TabPanels(a.viewTab, func(page int) {
				yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr { return s.Padding(theme.Current().Space.XL) }),
					).Children(func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.MaxWidth(880),
							s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.LG) }),
						).Children(func() {
							switch page {
							case 0:
								a.renderGallery()
							case 1:
								a.renderFormsAndFeedback()
							case 2:
								a.renderOverlays()
							case 3:
								a.renderWorkbench()
							case 4:
								a.renderSchedule()
							default:
								a.renderBenchmark()
							}
						})
					})
				})
			}).Fill()

			yui.Dialog(a.demoModalOpen, func(d *yui.DialogScope) {
				d.Header("Create New Workspace", "Configure a clean Warm & Quiet desktop profile.")
				d.Body(func() {
					yui.Field("Profile Name", "Visible in window title and status bar", false, func() {
						yui.Input(a.demoModalName).Label("Profile Name").FillWidth()
					})
					yui.Alert("Opaque Surface Preset", "Applies crisp 1px borders and spring transitions.").
						Tone(yui.ToneAccent).
						FillWidth()
				})
				d.Footer(func() {
					yui.Button("Cancel").OnClick(d.Close)
					yui.PrimaryButton("Create").OnClick(func() {
						d.Close()
						yui.ShowToast("Profile Created", fmt.Sprintf("Created %q.", a.demoModalName.Peek()), yui.ToneSuccess)
					})
				})
			})

			yui.Dialog(a.editEventOpen, func(d *yui.DialogScope) {
				d.Width(420)
				d.Header("Edit Event", "Update the selected event's title, location, or start time.")
				d.Body(func() {
					yui.Field("Title", "", false, func() {
						yui.Input(a.editEventTitle).Label("Event title").FillWidth()
					})
					yui.Field("Location", "", false, func() {
						yui.Input(a.editEventLoc).Label("Event location").FillWidth()
					})
					yui.Field("Start Time", "", false, func() {
						yui.TimePicker(a.editEventTime).StepMinutes(5).Width(140)
					})
				})
				d.Footer(func() {
					yui.Button("Cancel").OnClick(d.Close)
					yui.PrimaryButton("Save").OnClick(func() {
						evs := slices.Clone(a.schedEvents.Peek())
						t := a.editEventTime.Peek()
						newTitle := a.editEventTitle.Peek()
						newLoc := a.editEventLoc.Peek()
						for i := range evs {
							if evs[i].ID == a.editEventID {
								dur := evs[i].End.Sub(evs[i].Start)
								if dur <= 0 {
									dur = time.Hour
								}
								oldStart := evs[i].Start
								newStart := time.Date(oldStart.Year(), oldStart.Month(), oldStart.Day(), t.Hour(), t.Minute(), 0, 0, oldStart.Location())
								evs[i].Title = newTitle
								evs[i].Location = newLoc
								evs[i].Start = newStart
								evs[i].End = newStart.Add(dur)
								break
							}
						}
						a.schedEvents.Set(evs)
						d.Close()
						yui.ShowToast("Event Updated", newTitle, yui.ToneSuccess)
					})
				})
			})

			yui.Dialog(a.confirmClearOpen, func(d *yui.DialogScope) {
				d.Width(400)
				d.Header("Clear Build & Glyph Cache?", "Temporary textures and layout caches will be regenerated on next draw.")
				d.Footer(func() {
					yui.Button("Cancel").OnClick(d.Close)
					yui.DangerButton("Clear Cache").OnClick(func() {
						d.Close()
						a.statusMessage.Set("Build & glyph cache cleared.")
						yui.ShowToast("Cache Cleared", "Temporary glyph and layout caches removed.", yui.ToneDanger)
					})
				})
			})

			yui.ToastViewport()
		})
}

func (a *labApp) renderHeader() {
	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				padTop := float32(4)
				padBottom := tok.Space.MD
				if a.compactBar.Get() {
					padTop = 2
					padBottom = tok.Space.SM
				}
				return s.Of(
					s.Background(tok.BgSurface),
					s.Padding(padTop, tok.Space.LG, padBottom, tok.Space.LG),
					s.Gap(tok.Space.MD),
				)
			}),
		).
		Children(func() {
			yui.Tabs(a.viewTab, "Core", "Forms", "Overlays", "Workbench", "Schedule", "Settings")

			ui.Row().Style(
				s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				yui.Dropdown(a.paletteIndex, a.paletteOptions()).Width(180)
				yui.Tabs(a.modeTab, "Dark", "Light")
			})
		})

	yui.Divider()
}
