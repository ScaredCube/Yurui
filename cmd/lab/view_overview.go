package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderOverviewPage() {
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
		a.renderThemeControls()
	})

	// Airy centered hero inspired by calm desktop catalogs, in Yurui's Warm & Quiet look.
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(36, 0, 28, 0),
		s.Align(s.Center),
		s.Gap(14),
	).Children(func() {
		ui.Text("Yurui").Style(
			s.SingleLine(true),
			s.FontSize(44),
			s.FontWeight(s.Bold),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
			}),
		)

		ui.Text("Warm & Quiet native components for MyGo.").Style(
			s.FontSize(14),
			s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextSecondary) }),
		)

		ui.Row().Style(s.PaddingTop(6), s.Gap(10), s.Align(s.Center)).Children(func() {
			yui.PrimaryButton("Buttons & Badges").Icon(yui.IconPlay()).OnClick(func() {
				a.activePageID.Set("buttons")
			})
			yui.Button("Sidebar & Shell").Icon(yui.IconPanelLeft()).OnClick(func() {
				a.activePageID.Set("sidebar")
			})
		})

		ui.Row().Style(s.PaddingTop(6), s.Gap(8), s.Align(s.Center)).Children(func() {
			yui.Badge("MyGo v1.0").Size(yui.SizeSM).Variant(yui.BadgeOutline)
			yui.Badge("Pure Go").Size(yui.SizeSM).Variant(yui.BadgeOutline)
			yui.Badge("Opaque Surfaces").Size(yui.SizeSM).Variant(yui.BadgeOutline)
		})
	})

	yui.Divider()

	a.labSection("Appearance", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(16)).Children(func() {
			yui.Tabs(a.modeTab, "Dark", "Light")
			yui.Dropdown(a.paletteIndex, a.paletteOptions()).Width(180)
			yui.Tabs(a.contrastTab, "Standard", "Medium", "High")
			yui.Switch(a.highContrast, "Strong borders")
		})
	})

	a.labSection("Surface & Semantic Tokens", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(10)).Children(func() {
			a.renderSwatch("BgCanvas", func(tok theme.Tokens) s.Color { return tok.BgCanvas }, true)
			a.renderSwatch("BgSurface", func(tok theme.Tokens) s.Color { return tok.BgSurface }, true)
			a.renderSwatch("BgElevated", func(tok theme.Tokens) s.Color { return tok.BgElevated }, true)
			a.renderSwatch("BgMuted", func(tok theme.Tokens) s.Color { return tok.BgMuted }, true)
			a.renderSwatch("Accent", func(tok theme.Tokens) s.Color { return tok.Accent }, false)
			a.renderSwatch("Success", func(tok theme.Tokens) s.Color { return tok.Success }, false)
			a.renderSwatch("Warning", func(tok theme.Tokens) s.Color { return tok.Warning }, false)
			a.renderSwatch("Danger", func(tok theme.Tokens) s.Color { return tok.Danger }, false)
		})
	})
}

func (a *labApp) renderSwatch(name string, pickColor func(theme.Tokens) s.Color, bordered bool) {
	ui.Column().
		Style(
			s.Width(108),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(
					s.Padding(tok.Space.SM),
					s.Gap(tok.Space.XS),
					s.Radius(tok.Radius.Control),
					s.Background(tok.BgSurface),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).
		Children(func() {
			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(28),
				s.Radius(4),
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					col := pickColor(tok)
					if bordered {
						return s.Of(s.Background(col), s.BorderWidth(1), s.BorderColor(tok.BorderStrong))
					}
					return s.Background(col)
				}),
			)
			ui.Text(name).Style(
				s.SingleLine(true),
				s.FontWeight(s.Medium),
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
				}),
			)
			ui.Text(func() string {
				col := pickColor(theme.Current())
				return fmt.Sprintf("#%02X%02X%02X", col.R, col.G, col.B)
			}).Style(
				s.SingleLine(true),
				s.FontSize(11),
				s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextSecondary) }),
			)
		})
}
