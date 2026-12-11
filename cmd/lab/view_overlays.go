package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderOverlays(c *ui.Context, tok theme.Tokens) {
	// 1. Progress, Spinners & Button Loading
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Progress, Spinners & Loading Buttons", "Smooth determinate progress, indeterminate bars, and inline button spinners")

		ui.Column(c).FillWidth().Gap(tok.Space.SM).Children(func() {
			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Bundle Transfer").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
				ui.Text(c, fmt.Sprintf("%.0f%%", a.progressVal*100)).
					FontSize(tok.Type.Caption).
					FontWeight(500).
					TextColor(tok.TextSecondary).
					SingleLine()
			})
			yui.Progress(c, a.progressVal).Label("Bundle Transfer").FillWidth()

			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
				if yui.Button(c, "-15%").Size(yui.SizeSM).Clicked() {
					a.progressVal = max(0, a.progressVal-0.15)
				}
				if yui.Button(c, "+15%").Size(yui.SizeSM).Clicked() {
					a.progressVal = min(1, a.progressVal+0.15)
				}
				if yui.Button(c, "Complete").Size(yui.SizeSM).Clicked() {
					a.progressVal = 1
				}
				if yui.GhostButton(c, "Reset").Size(yui.SizeSM).Clicked() {
					a.progressVal = 0.25
				}
			})

			ui.Row(c).FillWidth().Gap(tok.Space.MD).Children(func() {
				ui.Column(c).Grow(1).Gap(4).Children(func() {
					ui.Text(c, "Success Tone").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					yui.Progress(c, 0.85).Tone(yui.ToneSuccess).Size(yui.SizeSM).FillWidth()
				})
				ui.Column(c).Grow(1).Gap(4).Children(func() {
					ui.Text(c, "Indeterminate Sync").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					yui.Progress(c, -1).Tone(yui.ToneAccent).Size(yui.SizeSM).FillWidth()
				})
			})
		})

		yui.Divider(c)

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(tok.Space.MD).Children(func() {
			ui.Row(c).Gap(tok.Space.MD).AlignItems(ui.Center).Children(func() {
				yui.Spinner(c).Size(yui.SizeSM).Label("Small spinner")
				yui.Spinner(c).Size(yui.SizeMD).Label("Medium spinner")
				yui.Spinner(c).Size(yui.SizeLG).Label("Large spinner")
				yui.Spinner(c).Size(yui.SizeMD).Color(tok.TextSecondary).Label("Muted spinner")
			})

			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				if yui.PrimaryButton(c, "Save Project").Loading(a.btnLoading).Clicked() {
					yui.ShowToast(c, "Saved", "Project saved cleanly.", yui.ToneSuccess)
				}
				lbl := "Enable Loading"
				if a.btnLoading {
					lbl = "Stop Loading"
				}
				if yui.Button(c, lbl).Clicked() {
					a.btnLoading = !a.btnLoading
				}
			})
		})
	})

	// 2. Dialog, Popover & Tooltips
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Dialog, Popover & Tooltips", "Modal scrim dialogs, frosted anchored popovers, and hover tooltips")

		ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
			if yui.PrimaryButton(c, "Open Modal Dialog").Clicked() {
				a.demoModalOpen = true
			}

			popTrigger := yui.Button(c, "Quick Popover")
			if popTrigger.Clicked() {
				a.popoverOpen = !a.popoverOpen
			}
			yui.Popover(c, popTrigger.Element(), &a.popoverOpen, func(p *yui.PopoverScope) {
				p.Width(260).Frosted()
				ui.Text(c, "Display Overlay").FontSize(tok.Type.Body).FontWeight(600).TextColor(tok.TextPrimary)
				yui.Switch(c, &a.popAutoSync).Label("Auto-sync tokens")
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "Backdrop Tint").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
						ui.Text(c, fmt.Sprintf("%.0f%%", a.popOpacity)).FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					})
					yui.Slider(c, &a.popOpacity, 20, 100).FillWidth().Label("Backdrop Tint")
				})
				ui.Row(c).FillWidth().Justify(ui.End).Children(func() {
					if yui.Button(c, "Done").Size(yui.SizeSM).Clicked() {
						p.Close()
					}
				})
			})

			tip1 := yui.Button(c, "Hover for Tooltip")
			yui.Tooltip(c, tip1.Element(), "Appears after 0.6s hover or keyboard focus")

			tip2 := yui.GhostButton(c, "Toolbar Action")
			yui.Tooltip(c, tip2.Element(), "Warm-follows immediately between nearby tooltips")

			tip3 := yui.Button(c, "Disabled with Tip").Disabled(true)
			yui.Tooltip(c, tip3.Element(), "Explains why this action is currently unavailable")
		})
	})

	// 3. Collapsible & Accordion
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Collapsible & Accordion", "Smooth animated height disclosures with Up/Down arrow navigation")

		yui.Collapsible(c, "Advanced GPU Diagnostics", &a.diagOpen, func() {
			yui.Alert(c, "Direct3D 11 Hardware Acceleration", "All transitions run off cached GPU layers at display refresh rate.").
				Tone(yui.ToneAccent).
				FillWidth()
		}).Icon(yui.IconInfo())

		yui.Accordion(c, func(acc *yui.AccordionScope) {
			acc.Item("Rendering Pipeline", &a.accSec1, func() {
				ui.Text(c, "100% pure Go without cgo. Windows uses Direct3D 11, macOS uses Metal, and Linux uses OpenGL.").
					FontSize(tok.Type.Caption).
					TextColor(tok.TextSecondary)
			})
			acc.Item("Keyboard Accessibility", &a.accSec2, func() {
				ui.Text(c, "Use Up/Down, Home, and End across accordion headers; Enter or Space toggles sections.").
					FontSize(tok.Type.Caption).
					TextColor(tok.TextSecondary)
			})
			acc.Item("Motion & Reduced Motion", &a.accSec3, func() {
				ui.Text(c, "When the OS prefers reduced motion, translations snap while opacity fades stay gentle.").
					FontSize(tok.Type.Caption).
					TextColor(tok.TextSecondary)
			})
		})
	})
}
