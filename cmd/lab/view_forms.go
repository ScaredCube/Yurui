package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderFormsAndFeedback(c *ui.Context, tok theme.Tokens) {
	// 1. Checkboxes & Radio Groups
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Checkboxes & Radio Groups", "Tri-state select-all checkbox and spring-popping radio indicators")

		ui.Row(c).FillWidth().Gap(tok.Space.XL).Wrap().Children(func() {
			// Checkboxes column
			ui.Column(c).Grow(1).MinWidth(240).Gap(tok.Space.SM).Children(func() {
				checkedCount := 0
				for _, b := range []bool{a.cbCore, a.cbMotion, a.cbA11y} {
					if b {
						checkedCount++
					}
				}
				allState := ui.CheckOff
				if checkedCount == 3 {
					allState = ui.CheckOn
				} else if checkedCount > 0 {
					allState = ui.CheckMixed
				}
				if yui.CheckboxState(c, &allState).Label("Select All Modules").Changed() {
					next := allState == ui.CheckOn
					a.cbCore, a.cbMotion, a.cbA11y = next, next, next
				}

				ui.Column(c).PaddingLeft(22).Gap(tok.Space.XS).Children(func() {
					yui.Checkbox(c, &a.cbCore).Label("Core Primitives")
					yui.Checkbox(c, &a.cbMotion).Label("Spring Physics")
					yui.Checkbox(c, &a.cbA11y).Label("Accessibility Roles")
				})

				ui.Row(c).Gap(tok.Space.MD).PaddingTop(4).Children(func() {
					off := false
					on := true
					yui.Checkbox(c, &off).Disabled(true).Label("Locked Off")
					yui.Checkbox(c, &on).Disabled(true).Label("Locked On")
				})
			})

			// Radio Groups column
			ui.Column(c).Grow(1).MinWidth(260).Gap(tok.Space.MD).Children(func() {
				ui.Column(c).Gap(tok.Space.XS).Children(func() {
					ui.Text(c, "Layout Density (Vertical)").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					yui.RadioGroup(c, func() {
						yui.Radio(c, &a.radioLayout, "compact").Label("Compact (28px controls)")
						yui.Radio(c, &a.radioLayout, "comfortable").Label("Comfortable (32px default)")
						yui.Radio(c, &a.radioLayout, "spacious").Label("Spacious (38px touch)")
					}).Label("Layout Density")
				})

				ui.Column(c).Gap(tok.Space.XS).Children(func() {
					ui.Text(c, "Release Channel (Horizontal)").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					yui.RadioGroup(c, func() {
						yui.Radio(c, &a.radioChannel, "stable").Label("Stable")
						yui.Radio(c, &a.radioChannel, "beta").Label("Beta")
						yui.Radio(c, &a.radioChannel, "nightly").Label("Nightly").Disabled(true)
					}).Row().Label("Release Channel")
				})
			})
		})
	})

	// 3. Sliders & TextArea
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Sliders & Multi-line TextArea", "Smooth pointer drag with thumb pop feedback and aligned form fields")

		ui.Row(c).FillWidth().Gap(tok.Space.XL).Wrap().Children(func() {
			ui.Column(c).Grow(1).MinWidth(260).Gap(tok.Space.MD).Children(func() {
				ui.Column(c).Gap(tok.Space.XS).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Master Gain").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
						ui.Text(c, fmt.Sprintf("%.0f%%", a.sliderVolume)).
							FontSize(tok.Type.Caption).
							FontWeight(500).
							TextColor(tok.TextSecondary).
							SingleLine()
					})
					yui.Slider(c, &a.sliderVolume, 0, 100).Label("Master Gain").FillWidth()
				})

				ui.Column(c).Gap(tok.Space.XS).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Render Quality (Step 20)").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
						ui.Text(c, fmt.Sprintf("%.0f", a.sliderQuality)).
							FontSize(tok.Type.Caption).
							FontWeight(500).
							TextColor(tok.TextSecondary).
							SingleLine()
					})
					yui.Slider(c, &a.sliderQuality, 0, 100).Step(20).Label("Render Quality").FillWidth()
				})

				ui.Column(c).Gap(tok.Space.XS).Children(func() {
					ui.Text(c, "Disabled Slider").FontSize(tok.Type.Caption).TextColor(tok.TextDisabled)
					yui.Slider(c, &a.sliderLocked, 0, 100).Disabled(true).Label("Disabled Slider").FillWidth()
				})
			})

			ui.Column(c).Grow(1).MinWidth(280).Gap(tok.Space.MD).Children(func() {
				yui.Field(c, "Release Notes", "Multi-line editable text area", false, func() {
					yui.TextArea(c, &a.notesVal).
						Label("Release Notes").
						Placeholder("Describe changes...").
						FillWidth()
				})
				errShort := len(strings.TrimSpace(a.notesErrVal)) < 12
				helper := "Looks good"
				if errShort {
					helper = "Must be at least 12 characters"
				}
				yui.Field(c, "Validation TextArea", helper, errShort, func() {
					yui.TextArea(c, &a.notesErrVal).
						Label("Validation TextArea").
						MinHeight(64).
						Invalid(errShort).
						FillWidth()
				})
			})
		})
	})

	// 4. Alerts & Toasts
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Alerts & Toast Notifications", "Opaque low-noise banners and corner-stacked spring toasts")

		ui.Column(c).FillWidth().Gap(tok.Space.SM).Children(func() {
			syncDesc := "Last synced just now."
			if a.alertSyncMsg != "" {
				syncDesc = a.alertSyncMsg
			}
			yui.Alert(c, "Palette Tokens Active", syncDesc).
				Tone(yui.ToneAccent).
				FillWidth().
				Action(func() {
					if yui.Button(c, "Refresh").Size(yui.SizeSM).Clicked() {
						a.alertSyncMsg = "Re-verified token contrast ratios (AA/AAA)."
						yui.ShowToast(c, "Tokens Verified", a.alertSyncMsg, yui.ToneSuccess)
					}
				})
			yui.Alert(c, "Build Succeeded", "All unit tests and Windows binaries passed cleanly.").
				Tone(yui.ToneSuccess).
				FillWidth()
			yui.Alert(c, "Experimental Motion Curve", "Reduced-motion system setting overrides non-fade transforms.").
				Tone(yui.ToneWarning).
				FillWidth()
			yui.Alert(c, "Destructive Action", "Clearing the glyph cache forces texture regeneration on next frame.").
				Tone(yui.ToneDanger).
				FillWidth()
		})

		yui.Divider(c)

		ui.Row(c).Gap(tok.Space.SM).Wrap().AlignItems(ui.Center).Children(func() {
			if yui.Button(c, "Neutral Toast").Clicked() {
				yui.ShowToast(c, "Clipboard Updated", "Copied color hex to clipboard.", yui.ToneNeutral)
			}
			if yui.Button(c, "Info Toast").Clicked() {
				yui.ShowToast(c, "Theme Switched", fmt.Sprintf("Active palette: %s", tok.Name), yui.ToneAccent)
			}
			if yui.Button(c, "Success Toast").Clicked() {
				yui.ShowToast(c, "Snapshot Saved", "Workspace layout saved.", yui.ToneSuccess)
			}
			if yui.Button(c, "Warning Toast").Clicked() {
				yui.ShowToast(c, "High Contrast Tip", "Border contrast boosted for legibility.", yui.ToneWarning)
			}
			if yui.DangerButton(c, "Toast with Undo").Clicked() {
				prev := a.pressCount
				a.pressCount = 0
				yui.ShowToastAction(c, "Counter Reset", "Press counter cleared to 0.", yui.ToneDanger, "Undo", func() {
					a.pressCount = prev
				})
			}
		})
	})
}
