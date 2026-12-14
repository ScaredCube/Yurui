package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderTabsPage() {
	a.labSection("Segmented Tabs & Panels", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			yui.Tabs(a.galleryTab, "Overview", "Tokens", "Physics", "Accessibility")
			yui.TabPanels(a.galleryTab, func(idx int) {
				titles := []string{
					"Opaque Surfaces",
					"4px Spacing Grid",
					"Spring Page Slide",
					"Keyboard Navigation",
				}
				if idx < 0 || idx >= len(titles) {
					idx = 0
				}
				ui.Box().Style(
					s.Width(s.Fill),
					s.BorderWidth(1),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(
							s.Padding(tok.Space.LG),
							s.Background(tok.BgSurface),
							s.BorderColor(tok.BorderSubtle),
							s.Radius(tok.Radius.Control),
						)
					}),
				).Children(func() {
					ui.Text(titles[idx]).Style(
						s.FontWeight(s.Medium),
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
						}),
					)
				})
			})
		})
	})

	a.labSection("Full Width & Icons", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			yui.Tabs(a.fullWidthTab, "Day", "Week", "Month").FullWidth()
			yui.TabsWithIcons(a.iconTab,
				yui.TabItem{Label: "Info", Icon: yui.IconInfo()},
				yui.TabItem{Label: "Edit", Icon: yui.IconEdit()},
				yui.TabItem{Label: "Run", Icon: yui.IconPlay()},
				yui.TabItem{Label: "Checks", Icon: yui.IconSuccess()},
			)
		})
	})

	a.labSection("Collapsible", func() {
		yui.Collapsible("GPU Render Pipeline", a.diagOpen, func() {
			yui.Alert("Hardware Accelerated", "Transitions run off cached GPU layers.").
				Tone(yui.ToneAccent).
				FillWidth()
		}).Icon(yui.IconInfo())
	})

	a.labSection("Accordion", func() {
		yui.Accordion(func(acc *yui.AccordionScope) {
			acc.Item("Backends", a.accSec1, func() {
				ui.Text("Pure Go without cgo across Windows Direct3D 11, macOS Metal, and Linux OpenGL.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			acc.Item("Keyboard", a.accSec2, func() {
				ui.Text("Up/Down, Home, and End navigate headers; Enter or Space toggles.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			acc.Item("Motion", a.accSec3, func() {
				ui.Text("Respects OS reduced-motion preferences.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
		})
	})
}
