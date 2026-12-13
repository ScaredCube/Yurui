package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderFormsAndFeedback() {
	// 1. Checkboxes & Radio Groups
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Checkboxes & Radio Groups", "Tri-state select-all checkbox and spring-popping radio indicators")

		ui.Row().Style(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XL) }),
		).Children(func() {
			// Checkboxes column
			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(240),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				computeAll := func() ui.CheckState {
					count := 0
					for _, b := range []bool{a.cbCore.Get(), a.cbMotion.Get(), a.cbA11y.Get()} {
						if b {
							count++
						}
					}
					switch count {
					case 3:
						return ui.CheckOn
					case 0:
						return ui.CheckOff
					default:
						return ui.CheckMixed
					}
				}
				allState := ui.NewSignal(ui.Untrack(computeAll))
				ui.Watch(computeAll, func(next, _ ui.CheckState) {
					allState.Set(next)
				})

				yui.CheckboxState(allState, "Select All Modules").OnChange(func() {
					next := allState.Peek() == ui.CheckOn
					a.cbCore.Set(next)
					a.cbMotion.Set(next)
					a.cbA11y.Set(next)
				})

				ui.Column().Style(
					s.PaddingLeft(22),
					s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) }),
				).Children(func() {
					yui.Checkbox(a.cbCore, "Core Primitives")
					yui.Checkbox(a.cbMotion, "Spring Physics")
					yui.Checkbox(a.cbA11y, "Accessibility Roles")
				})

				ui.Row().Style(
					s.PaddingTop(4),
					s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
				).Children(func() {
					yui.Checkbox(ui.NewSignal(false), "Locked Off").Disabled(true)
					yui.Checkbox(ui.NewSignal(true), "Locked On").Disabled(true)
				})
			})

			// Radio Groups column
			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(260),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
			).Children(func() {
				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) })).Children(func() {
					ui.Text("Layout Density (Vertical)").Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
					yui.RadioGroup(func() {
						yui.Radio(a.radioLayout, "compact", "Compact (28px controls)")
						yui.Radio(a.radioLayout, "comfortable", "Comfortable (32px default)")
						yui.Radio(a.radioLayout, "spacious", "Spacious (38px touch)")
					}).Label("Layout Density")
				})

				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) })).Children(func() {
					ui.Text("Release Channel (Horizontal)").Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
					yui.RadioGroup(func() {
						yui.Radio(a.radioChannel, "stable", "Stable")
						yui.Radio(a.radioChannel, "beta", "Beta")
						yui.Radio(a.radioChannel, "nightly", "Nightly").Disabled(true)
					}).Row().Label("Release Channel")
				})
			})
		})
	})

	// 3. Sliders & TextArea
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Sliders & Multi-line TextArea", "Smooth pointer drag with thumb pop feedback and aligned form fields")

		ui.Row().Style(
			s.Width(s.Fill),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XL) }),
		).Children(func() {
			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(260),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
			).Children(func() {
				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) })).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.Text("Master Gain").Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
						ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.sliderVolume.Get()) }).Style(
							s.SingleLine(true),
							s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
					yui.Slider(a.sliderVolume, 0, 100).Label("Master Gain").FillWidth()
				})

				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) })).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.Text("Render Quality (Step 20)").Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
						ui.Text(func() string { return fmt.Sprintf("%.0f", a.sliderQuality.Get()) }).Style(
							s.SingleLine(true),
							s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
					yui.StepSlider(a.sliderQuality, 0, 100, 20).Label("Render Quality").FillWidth()
				})

				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) })).Children(func() {
					ui.Text("Disabled Slider").Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextDisabled))
						}),
					)
					yui.Slider(a.sliderLocked, 0, 100).Disabled(true).Label("Disabled Slider").FillWidth()
				})
			})

			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(280),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
			).Children(func() {
				yui.Field("Release Notes", "Multi-line editable text area", false, func() {
					yui.TextArea(a.notesVal).
						Label("Release Notes").
						Placeholder("Describe changes...").
						Height(104).
						FillWidth()
				})

				errShort := ui.NewMemo(func() bool {
					return len(strings.TrimSpace(a.notesErrVal.Get())) < 12
				})
				helper := ui.NewMemo(func() string {
					if errShort.Get() {
						return "Must be at least 12 characters"
					}
					return "Looks good"
				})
				yui.Field("Validation TextArea", helper, errShort, func() {
					yui.TextArea(a.notesErrVal).
						Label("Validation TextArea").
						Height(64).
						Invalid(errShort).
						FillWidth()
				})
			})
		})
	})

	// 4. Alerts & Toasts
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Alerts & Toast Notifications", "Opaque low-noise banners and corner-stacked spring toasts")

		ui.Column().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			syncDesc := ui.NewMemo(func() string {
				if msg := a.alertSyncMsg.Get(); msg != "" {
					return msg
				}
				return "Last synced just now."
			})
			yui.Alert("Palette Tokens Active", syncDesc).
				Tone(yui.ToneAccent).
				FillWidth().
				Action(func() {
					yui.Button("Refresh").Size(yui.SizeSM).OnClick(func() {
						msg := "Re-verified token contrast ratios (AA/AAA)."
						a.alertSyncMsg.Set(msg)
						yui.ShowToast("Tokens Verified", msg, yui.ToneSuccess)
					})
				})
			yui.Alert("Build Succeeded", "All unit tests and Windows binaries passed cleanly.").
				Tone(yui.ToneSuccess).
				FillWidth()
			yui.Alert("Experimental Motion Curve", "Reduced-motion system setting overrides non-fade transforms.").
				Tone(yui.ToneWarning).
				FillWidth()
			yui.Alert("Destructive Action", "Clearing the glyph cache forces texture regeneration on next frame.").
				Tone(yui.ToneDanger).
				FillWidth()
		})

		yui.Divider()

		ui.Row().Style(
			s.Wrap(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			yui.Button("Neutral Toast").OnClick(func() {
				yui.ShowToast("Clipboard Updated", "Copied color hex to clipboard.", yui.ToneNeutral)
			})
			yui.Button("Info Toast").OnClick(func() {
				yui.ShowToast("Theme Switched", fmt.Sprintf("Active palette: %s", theme.Peek().Name), yui.ToneAccent)
			})
			yui.Button("Success Toast").OnClick(func() {
				yui.ShowToast("Snapshot Saved", "Workspace layout saved.", yui.ToneSuccess)
			})
			yui.Button("Warning Toast").OnClick(func() {
				yui.ShowToast("High Contrast Tip", "Border contrast boosted for legibility.", yui.ToneWarning)
			})
			yui.DangerButton("Toast with Undo").OnClick(func() {
				prev := a.pressCount.Peek()
				a.pressCount.Set(0)
				yui.ShowToastAction("Counter Reset", "Press counter cleared to 0.", yui.ToneDanger, "Undo", func() {
					a.pressCount.Set(prev)
				})
			})
		})
	})
}
