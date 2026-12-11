package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderGallery(c *ui.Context, tok theme.Tokens) {
	// 1. Opaque Surface & Color Ramp
	yui.Card(c).FillWidth().Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(tok.Space.MD).Children(func() {
			yui.CardHeader(c, "Surface & Accent Ramp", "100% opaque tonal elevation + 1px borders, zero blur")
			yui.Tabs(c, &a.contrastTab, "Standard", "Medium", "High").Size(yui.SizeSM)
		})

		ui.Row(c).Gap(tok.Space.SM).Wrap().Children(func() {
			a.renderSwatch(c, tok, "BgCanvas", tok.BgCanvas, true)
			a.renderSwatch(c, tok, "BgSurface", tok.BgSurface, true)
			a.renderSwatch(c, tok, "BgElevated", tok.BgElevated, true)
			a.renderSwatch(c, tok, "BgMuted", tok.BgMuted, true)
			a.renderSwatch(c, tok, "Accent", tok.Accent, false)
			a.renderSwatch(c, tok, "Danger", tok.Danger, false)
			a.renderSwatch(c, tok, "Success", tok.Success, false)
		})
	})

	// 2. Buttons
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Buttons", "0.97 spring press scaling, 4 variants, and 3 desktop height presets")

		ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
			if yui.PrimaryButton(c, fmt.Sprintf("Primary (%d)", a.pressCount)).Clicked() {
				a.pressCount++
			}
			if yui.Button(c, "Secondary").Clicked() {
				a.pressCount++
			}
			if yui.GhostButton(c, "Ghost").Clicked() {
				a.pressCount++
			}
			if yui.DangerButton(c, "Danger").Clicked() {
				a.pressCount = 0
			}
			yui.Button(c, "Disabled").Disabled(true)
			yui.PrimaryButton(c, "Primary Disabled").Disabled(true)
		})

		yui.Divider(c)

		ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
			yui.Button(c, "Small 28px").Size(yui.SizeSM).Icon(yui.IconPlus())
			yui.Button(c, "Medium 32px").Size(yui.SizeMD).Icon(yui.IconDownload())
			yui.Button(c, "Large 38px").Size(yui.SizeLG).Icon(yui.IconSave())
			yui.GhostButton(c, "Edit").Icon(yui.IconEdit())
			yui.Button(c, "Next").TrailingIcon(yui.IconChevronRight())
		})
	})

	// 3. Inputs & Inline Baseline Alignment
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Inputs & Baseline Alignment", "Shared 32px height across Input, Dropdown, and Button")

		ui.Row(c).FillWidth().Gap(tok.Space.MD).Wrap().Children(func() {
			yui.Field(c, "Workspace Label", "Standard 32px text field", false, func() {
				yui.Input(c, &a.textVal).
					Label("Workspace Label").
					Placeholder("e.g. Studio Core").
					Width(220)
			})
			yui.Field(c, "API Token", "Masked password mode", false, func() {
				yui.Input(c, &a.passVal).
					Label("API Token").
					Placeholder("sk-••••••••").
					Password().
					Width(200)
			})
			yui.Field(c, "Validation Error", "Must not be empty or contain spaces", true, func() {
				yui.Input(c, &a.errVal).
					Label("Validation Error").
					Invalid(true).
					Width(200)
			})
			locked := "Read-only preset"
			yui.Field(c, "Disabled", "Locked field", false, func() {
				yui.Input(c, &locked).
					Label("Disabled").
					Disabled(true).
					Width(180)
			})
			yui.Field(c, "Billing Amount", "Prefix & suffix affixes", false, func() {
				yui.Input(c, &a.amountVal).
					Prefix("$").
					Suffix("USD").
					Label("Billing Amount").
					Width(190)
			})
			yui.Field(c, "Verified Host", "Leading & trailing icons", false, func() {
				yui.Input(c, &a.verifiedVal).
					Icon(yui.IconInfo()).
					TrailingIcon(yui.IconSuccess()).
					Label("Verified Host").
					Width(210)
			})
		})

		yui.Divider(c)

		ui.Column(c).Gap(tok.Space.XS).Children(func() {
			ui.Text(c, "Inline Control Alignment Check (all 32px)").
				FontSize(tok.Type.Caption).
				TextColor(tok.TextSecondary)
			ui.Row(c).FillWidth().Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				yui.Input(c, &a.inlineQuery).
					Icon(yui.IconSearch()).
					Label("Search filter").
					Placeholder("Filter components...").
					Grow(1)
				yui.Dropdown(c, &a.inlineScope, []string{"All Modules", "Theme", "Motion", "Widgets"}).
					Icon(yui.IconPanelTop()).
					Width(176)
				if yui.PrimaryButton(c, "Apply").Clicked() {
					a.pressCount++
				}
			})
		})
	})

	// 4. Switches & Segmented Tabs
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Switches & Segmented Tabs", "Velocity-driven thumb stretch and spring-gliding tab indicator")

		ui.Row(c).Gap(tok.Space.LG).AlignItems(ui.Center).Wrap().Children(func() {
			yui.Switch(c, &a.swSmall).Size(yui.SizeSM).Label("Compact (SM)")
			yui.Switch(c, &a.swMedium).Size(yui.SizeMD).Label("Default (MD)")
			yui.Switch(c, &a.swLarge).Size(yui.SizeLG).Label("Roomy (LG)")
			off := false
			on := true
			yui.Switch(c, &off).Disabled(true).Label("Disabled Off")
			yui.Switch(c, &on).Disabled(true).Label("Disabled On")
		})

		yui.Divider(c)

		ui.Column(c).FillWidth().Gap(tok.Space.SM).Children(func() {
			yui.Tabs(c, &a.galleryTab, "Overview", "Tokens", "Physics", "Accessibility")
			yui.TabPanels(c, a.galleryTab, func(idx int) {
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
					"All 6 components wrap MyGo headless *Base primitives for keyboard focus groups, ARIA roles, and Esc dismissal.",
				}
				if idx < 0 || idx >= len(titles) {
					idx = 0
				}
				ui.Column(c).
					FillWidth().
					Padding(tok.Space.MD).
					Gap(tok.Space.XS).
					Background(tok.BgCanvas).
					Border(1, tok.BorderSubtle).
					Radius(tok.Radius.Control).
					Children(func() {
						ui.Text(c, titles[idx]).
							FontSize(tok.Type.Body).
							FontWeight(600).
							TextColor(tok.TextPrimary)
						ui.Text(c, descs[idx]).
							FontSize(tok.Type.Caption).
							TextColor(tok.TextSecondary)
					})
			})
			yui.Tabs(c, &a.fullWidthTab, "Day", "Week", "Month").FullWidth()
			yui.TabsWithIcons(c, &a.iconTab,
				yui.TabItem{Label: "Info", Icon: yui.IconInfo()},
				yui.TabItem{Label: "Edit", Icon: yui.IconEdit()},
				yui.TabItem{Label: "Run", Icon: yui.IconPlay()},
				yui.TabItem{Label: "Checks", Icon: yui.IconSuccess()},
			)
		})
	})

	// 5. Dropdowns & Card Elevation
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Dropdown Overlay & Elevation Tiers", "140ms 4px anchored entrance with Esc and arrow-key navigation")

		ui.Row(c).Gap(tok.Space.MD).AlignItems(ui.Center).Wrap().Children(func() {
			yui.Dropdown(c, &a.runtimeIdx, []string{"Direct3D 11 (Windows)", "Metal (macOS)", "OpenGL (Linux)"}).
				Icon(yui.IconPanelTop()).
				Width(232)
			yui.Dropdown(c, &a.densityIdx, []string{"Compact (28px)", "Default (32px)", "Comfortable (38px)"}).
				Width(200)
			yui.Dropdown(c, &a.densityIdx, []string{"Locked"}).
				Disabled(true).
				Width(140)
		})

		ui.Row(c).FillWidth().Gap(tok.Space.MD).Children(func() {
			yui.Card(c).Grow(1).Children(func() {
				yui.CardHeader(c, "Surface Card", "BgSurface + 1px BorderSubtle")
				ui.Text(c, "Default flat container for forms and grouped settings.").
					FontSize(tok.Type.Body).
					TextColor(tok.TextSecondary)
			})
			yui.Card(c).Elevated().Grow(1).Children(func() {
				yui.CardHeader(c, "Elevated Card", "BgElevated + BorderStrong + ShadowSubtle")
				ui.Text(c, "Reserved for emphasized callouts or floating summary panels.").
					FontSize(tok.Type.Body).
					TextColor(tok.TextSecondary)
			})
		})
	})
}

func (a *labApp) renderSwatch(c *ui.Context, tok theme.Tokens, name string, color ui.Color, bordered bool) {
	box := ui.Column(c).
		Width(108).
		Padding(tok.Space.SM).
		Gap(tok.Space.XS).
		Radius(tok.Radius.Control).
		Background(tok.BgCanvas).
		Border(1, tok.BorderSubtle)

	box.Children(func() {
		chip := ui.Box(c).FillWidth().Height(28).Radius(4).Background(color)
		if bordered {
			chip.Border(1, tok.BorderStrong)
		}
		ui.Text(c, name).FontSize(tok.Type.Caption).FontWeight(500).TextColor(tok.TextPrimary).SingleLine()
		ui.Text(c, fmt.Sprintf("#%02X%02X%02X", color.R, color.G, color.B)).
			FontSize(11).
			TextColor(tok.TextSecondary).
			SingleLine()
	})
}
