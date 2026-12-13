package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderGallery() {
	// 1. Opaque Surface & Color Ramp
	yui.Card().FillWidth().Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			yui.CardHeader("Surface & Accent Ramp", "100% opaque tonal elevation + 1px borders, zero blur")
			yui.Tabs(a.contrastTab, "Standard", "Medium", "High").Size(yui.SizeSM)
		})

		ui.Row().Style(
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			a.renderSwatch("BgCanvas", func(tok theme.Tokens) s.Color { return tok.BgCanvas }, true)
			a.renderSwatch("BgSurface", func(tok theme.Tokens) s.Color { return tok.BgSurface }, true)
			a.renderSwatch("BgElevated", func(tok theme.Tokens) s.Color { return tok.BgElevated }, true)
			a.renderSwatch("BgMuted", func(tok theme.Tokens) s.Color { return tok.BgMuted }, true)
			a.renderSwatch("Accent", func(tok theme.Tokens) s.Color { return tok.Accent }, false)
			a.renderSwatch("Danger", func(tok theme.Tokens) s.Color { return tok.Danger }, false)
			a.renderSwatch("Success", func(tok theme.Tokens) s.Color { return tok.Success }, false)
		})
	})

	// 2. Buttons
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Buttons", "0.97 spring press scaling, 4 variants, and 3 desktop height presets")

		ui.Row().Style(
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			yui.PrimaryButton(func() string {
				return fmt.Sprintf("Primary (%d)", a.pressCount.Get())
			}).OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.Button("Secondary").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.GhostButton("Ghost").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.DangerButton("Danger").OnClick(func() { a.pressCount.Set(0) })
			yui.Button("Disabled").Disabled(true)
			yui.PrimaryButton("Primary Disabled").Disabled(true)
		})

		yui.Divider()

		ui.Row().Style(
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			yui.Button("Small 28px").Size(yui.SizeSM).Icon(yui.IconPlus())
			yui.Button("Medium 32px").Size(yui.SizeMD).Icon(yui.IconDownload())
			yui.Button("Large 38px").Size(yui.SizeLG).Icon(yui.IconSave())
			yui.GhostButton("Edit").Icon(yui.IconEdit())
			yui.Button("Next").TrailingIcon(yui.IconChevronRight())
		})
	})

	// 3. Inputs & Inline Baseline Alignment
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Inputs & Baseline Alignment", "Shared 32px height across Input, Dropdown, and Button")

		ui.Row().Style(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			yui.Field("Workspace Label", "Standard 32px text field", false, func() {
				yui.Input(a.textVal).
					Label("Workspace Label").
					Placeholder("e.g. Studio Core").
					Width(220)
			})
			yui.Field("API Token", "Masked password mode", false, func() {
				yui.Input(a.passVal).
					Label("API Token").
					Placeholder("sk-••••••••").
					Password().
					Width(200)
			})
			yui.Field("Validation Error", "Must not be empty or contain spaces", true, func() {
				yui.Input(a.errVal).
					Label("Validation Error").
					Invalid(true).
					Width(200)
			})
			locked := ui.NewSignal("Read-only preset")
			yui.Field("Disabled", "Locked field", false, func() {
				yui.Input(locked).
					Label("Disabled").
					Disabled(true).
					Width(180)
			})
			yui.Field("Billing Amount", "Prefix & suffix affixes", false, func() {
				yui.Input(a.amountVal).
					Prefix("$").
					Suffix("USD").
					Label("Billing Amount").
					Width(190)
			})
			yui.Field("Verified Host", "Leading & trailing icons", false, func() {
				yui.Input(a.verifiedVal).
					Icon(yui.IconInfo()).
					TrailingIcon(yui.IconSuccess()).
					Label("Verified Host").
					Width(210)
			})
		})

		yui.Divider()

		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) })).Children(func() {
			ui.Text("Inline Control Alignment Check (all 32px)").Style(
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}),
			)
			ui.Row().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				yui.Input(a.inlineQuery).
					Icon(yui.IconSearch()).
					Label("Search filter").
					Placeholder("Filter components...").
					Grow(1)
				yui.Dropdown(a.inlineScope, []string{"All Modules", "Theme", "Motion", "Widgets"}).
					Icon(yui.IconPanelTop()).
					Width(176)
				yui.PrimaryButton("Apply").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			})
		})
	})

	// 4. Switches & Segmented Tabs
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Switches & Segmented Tabs", "Velocity-driven thumb stretch and spring-gliding tab indicator")

		ui.Row().Style(
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.LG) }),
		).Children(func() {
			yui.Switch(a.swSmall, "Compact (SM)").Size(yui.SizeSM)
			yui.Switch(a.swMedium, "Default (MD)").Size(yui.SizeMD)
			yui.Switch(a.swLarge, "Roomy (LG)").Size(yui.SizeLG)
			yui.Switch(ui.NewSignal(false), "Disabled Off").Disabled(true)
			yui.Switch(ui.NewSignal(true), "Disabled On").Disabled(true)
		})

		yui.Divider()

		ui.Column().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			yui.Tabs(a.galleryTab, "Overview", "Tokens", "Physics", "Accessibility")
			yui.TabPanels(a.galleryTab, func(idx int) {
				titles := []string{
					"Overview — Warm & Quiet Opaque UI",
					"Tokens — Strict 4px Grid & MD3 Surface Tiers",
					"Physics — 260ms Directional Spring Page Slide",
					"Accessibility — Focus Rings, Arrow Keys & AA/AAA Contrast",
				}
				descs := []string{
					"100% solid surfaces with crisp 1px borders. Zero blur overhead, maximum text clarity.",
					"Colors, spacing (4..32), radii (6/10/pill), and 32px inline baseline alignment live in theme.Tokens.",
					"Forward switches enter from +24px right; backward switches enter from -24px left while the previous page exits opposite.",
					"All components wrap MyGo headless *Base primitives for keyboard focus groups, ARIA roles, and Esc dismissal.",
				}
				if idx < 0 || idx >= len(titles) {
					idx = 0
				}
				ui.Column().
					Style(
						s.Width(s.Fill),
						s.BorderWidth(1),
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(
								s.Padding(tok.Space.MD),
								s.Gap(tok.Space.XS),
								s.Background(tok.BgCanvas),
								s.BorderColor(tok.BorderSubtle),
								s.Radius(tok.Radius.Control),
							)
						}),
					).
					Children(func() {
						ui.Text(titles[idx]).Style(
							s.FontWeight(s.Semibold),
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
							}),
						)
						ui.Text(descs[idx]).Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
			})
			yui.Tabs(a.fullWidthTab, "Day", "Week", "Month").FullWidth()
			yui.TabsWithIcons(a.iconTab,
				yui.TabItem{Label: "Info", Icon: yui.IconInfo()},
				yui.TabItem{Label: "Edit", Icon: yui.IconEdit()},
				yui.TabItem{Label: "Run", Icon: yui.IconPlay()},
				yui.TabItem{Label: "Checks", Icon: yui.IconSuccess()},
			)
		})
	})

	// 5. Dropdowns & Card Elevation
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Dropdown Overlay & Elevation Tiers", "140ms 4px anchored entrance with Esc and arrow-key navigation")

		ui.Row().Style(
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			yui.Dropdown(a.runtimeIdx, []string{"Direct3D 11 (Windows)", "Metal (macOS)", "OpenGL (Linux)"}).
				Icon(yui.IconPanelTop()).
				Width(232)
			yui.Dropdown(a.densityIdx, []string{"Compact (28px)", "Default (32px)", "Comfortable (38px)"}).
				Width(200)
			yui.Dropdown(a.densityIdx, []string{"Locked"}).
				Disabled(true).
				Width(140)
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			yui.Card().Grow(1).Children(func() {
				yui.CardHeader("Surface Card", "BgSurface + 1px BorderSubtle")
				ui.Text("Default flat container for forms and grouped settings.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			yui.Card().Elevated().Grow(1).Children(func() {
				yui.CardHeader("Elevated Card", "BgElevated + BorderStrong + ShadowSubtle")
				ui.Text("Reserved for emphasized callouts or floating summary panels.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
					}),
				)
			})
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
					s.Background(tok.BgCanvas),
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
