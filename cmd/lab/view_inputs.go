package main

import (
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderInputsPage() {
	a.labSection("Text Input", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Field("Workspace", "", false, func() {
				yui.Input(a.textVal).
					Label("Workspace").
					Placeholder("Studio Core").
					Width(220)
			})
			yui.Field("Password", "", false, func() {
				yui.PasswordInput(a.passVal).
					Label("Password").
					Placeholder("Enter password").
					Width(240)
			})
			yui.Field("Amount", "", false, func() {
				yui.Input(a.amountVal).
					Prefix("$").
					Suffix("USD").
					Label("Amount").
					Width(200)
			})
			yui.Field("Host", "", false, func() {
				yui.Input(a.verifiedVal).
					Icon(yui.IconInfo()).
					TrailingIcon(yui.IconSuccess()).
					Label("Host").
					Width(220)
			})
			yui.Field("Validation", "Invalid format", true, func() {
				yui.Input(a.errVal).
					Label("Validation").
					Invalid(true).
					Width(220)
			})
			locked := ui.NewSignal("Read-only")
			yui.Field("Disabled", "", false, func() {
				yui.Input(locked).
					Label("Disabled").
					Disabled(true).
					Width(200)
			})
		})
	})

	a.labSection("Search Input & Number Input", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.End), s.Gap(16)).Children(func() {
				yui.Field("Search (Esc to clear)", "", false, func() {
					yui.SearchInput(a.searchDemo).
						Loading(a.searchBusy).
						Shortcut("Ctrl+K").
						Label("Demo search").
						Width(280)
				})
				ui.Row().Style(s.Height(32), s.Align(s.Center)).Children(func() {
					yui.Switch(a.searchBusy, "Loading").Size(yui.SizeSM)
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
				yui.Field("Port", "", false, func() {
					yui.NumberInput(a.numPort, 1, 65535, 1).Label("Port").Width(150)
				})
				yui.Field("Retries (Stepper)", "", false, func() {
					yui.NumberInput(a.numRetries, 0, 10, 1).Stepper().Label("Retries").Width(150)
				})
				yui.Field("Scale", "", false, func() {
					yui.NumberInput(a.numScale, 0.5, 4.0, 0.5).Suffix("x").Label("Scale").Width(150)
				})
			})
		})
	})

	a.labSection("Rating & TagInput", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(32)).Children(func() {
				yui.Field("Integer Rating", "", false, func() {
					yui.Rating(a.ratingInt, 5).ShowValue(true).Label("Integer Rating")
				})
				yui.Field("Half-Star Rating", "", false, func() {
					yui.HalfRating(a.ratingHalf, 5).ShowValue(true).Size(yui.SizeLG).Label("Half-Star Rating")
				})
				yui.Field("Read-only", "", false, func() {
					yui.Rating(a.ratingInt, 5).ReadOnly(true).Size(yui.SizeSM).Label("Read-only Rating")
				})
			})

			yui.Field("Tags (Enter / comma / Backspace)", "", false, func() {
				yui.TagInput(a.inputTags).
					Suggestions([]string{"design-system", "v0.5", "desktop", "gpu", "wasm", "accessibility", "motion", "theme"}).
					Tone(yui.ToneAccent).
					Label("Project Tags").
					Width(460)
			})
		})
	})

	a.labSection("Verification Code (TOTP)", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(28)).Children(func() {
				yui.TOTP6(a.totp6Val).
					Label("6-Digit TOTP").
					Masked(a.totp6Masked).
					Invalid(a.totp6Invalid).
					OnChange(func() {
						a.totp6Invalid.Set(false)
					}).
					OnComplete(func(code string) {
						if code == "000000" {
							a.totp6Invalid.Set(true)
							yui.ShowToast("Invalid Code", "000000 was rejected", yui.ToneDanger)
							return
						}
						a.totp6Invalid.Set(false)
						yui.ShowToast("Verified", fmt.Sprintf("6-digit code %s accepted", code), yui.ToneSuccess)
					})

				yui.TOTP4(a.totp4Val).
					Label("4-Digit PIN").
					OnComplete(func(code string) {
						yui.ShowToast("PIN Entered", fmt.Sprintf("4-digit code %s", code), yui.ToneAccent)
					})
			})

			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12)).Children(func() {
				yui.Switch(a.totp6Masked, "Masked").Size(yui.SizeSM)
				yui.Button("Fill 482916").Size(yui.SizeSM).OnClick(func() {
					a.totp6Invalid.Set(false)
					a.totp6Val.Set("482916")
				})
				yui.Button("Error").Size(yui.SizeSM).OnClick(func() {
					a.totp6Invalid.Set(true)
				})
				yui.GhostButton("Clear").Size(yui.SizeSM).OnClick(func() {
					a.totp6Invalid.Set(false)
					a.totp6Val.Set("")
					a.totp4Val.Set("")
				})
			})
		})
	})

	a.labSection("Inline Composition", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				yui.Input(a.inlineQuery).
					Icon(yui.IconSearch()).
					Label("Search filter").
					Placeholder("Filter...").
					Grow(1)
				yui.Dropdown(a.inlineScope, []string{"All", "Theme", "Motion", "Widgets"}).
					Icon(yui.IconPanelTop()).
					Width(148)
				yui.PrimaryButton("Apply").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			})

			methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE"}
			methodColor := func(idx int) s.Color {
				tok := theme.Current()
				switch idx {
				case 0:
					return tok.Success
				case 1:
					return tok.Warning
				case 2, 3:
					return tok.Accent
				case 4:
					return tok.Danger
				default:
					return tok.TextPrimary
				}
			}
			sendRequest := func() {
				idx := a.methodIdx.Peek()
				m := "GET"
				if idx >= 0 && idx < len(methods) {
					m = methods[idx]
				}
				yui.ShowToast(fmt.Sprintf("%s Request", m), a.urlInput.Peek(), yui.ToneAccent)
			}

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				yui.Dropdown(a.methodIdx, methods).
					Mono().
					OptionColor(methodColor).
					Width(112)
				yui.Input(a.urlInput).
					Label("Request URL").
					Placeholder("https://...").
					Monospace().
					Grow(1).
					OnSubmit(sendRequest)
				yui.PrimaryButton("Send").Icon(yui.IconSend()).OnClick(sendRequest)
			})
		})
	})

	a.labSection("Text Area", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(20)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(280)).Children(func() {
				yui.Field("Notes", "", false, func() {
					yui.TextArea(a.notesVal).
						Label("Notes").
						Placeholder("Describe changes...").
						Height(104).
						FillWidth()
				})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(280)).Children(func() {
				errShort := ui.NewMemo(func() bool {
					return len(strings.TrimSpace(a.notesErrVal.Get())) < 12
				})
				helper := ui.NewMemo(func() string {
					if errShort.Get() {
						return "Minimum 12 characters"
					}
					return "Looks good"
				})
				yui.Field("Validated", helper, errShort, func() {
					yui.TextArea(a.notesErrVal).
						Label("Validated").
						Height(104).
						Invalid(errShort).
						FillWidth()
				})
			})
		})
	})

	a.labSection("DropZone", func() {
		fileSummary := ui.NewMemo(func() string {
			list := a.droppedFiles.Get()
			if len(list) == 0 {
				return ""
			}
			base := filepath.Base(list[0])
			if len(list) == 1 {
				return base
			}
			return fmt.Sprintf("%s (+%d)", base, len(list)-1)
		})
		yui.DropZone().
			Description("Drop .png, .svg, or .json files here, or click to choose from disk").
			Accept(".png", ".svg", ".json").
			FileName(fileSummary).
			OnDrop(func(files []string) {
				a.droppedFiles.Set(files)
				yui.ShowToast("Selected", fmt.Sprintf("Loaded %d file(s).", len(files)), yui.ToneSuccess)
			}).
			OnReject(func(rejected []string) {
				yui.ShowToast("Unsupported", fmt.Sprintf("Rejected %d file(s).", len(rejected)), yui.ToneWarning)
			})
	})
}

func (a *labApp) renderSelectionPage() {
	a.labSection("Switch", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(20)).Children(func() {
			yui.Switch(a.swSmall, "Small").Size(yui.SizeSM)
			yui.Switch(a.swMedium, "Medium").Size(yui.SizeMD)
			yui.Switch(a.swLarge, "Large").Size(yui.SizeLG)
			yui.Switch(ui.NewSignal(false), "Disabled Off").Disabled(true)
			yui.Switch(ui.NewSignal(true), "Disabled On").Disabled(true)
		})
	})

	a.labSection("Checkbox", func() {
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

		ui.Column().Style(s.Gap(8)).Children(func() {
			yui.CheckboxState(allState, "All Modules").OnChange(func() {
				next := allState.Peek() == ui.CheckOn
				a.cbCore.Set(next)
				a.cbMotion.Set(next)
				a.cbA11y.Set(next)
			})
			ui.Column().Style(s.PaddingLeft(22), s.Gap(6)).Children(func() {
				yui.Checkbox(a.cbCore, "Core Primitives")
				yui.Checkbox(a.cbMotion, "Spring Physics")
				yui.Checkbox(a.cbA11y, "Accessibility")
			})
			ui.Row().Style(s.PaddingTop(6), s.Gap(16)).Children(func() {
				yui.Checkbox(ui.NewSignal(false), "Disabled Off").Disabled(true)
				yui.Checkbox(ui.NewSignal(true), "Disabled On").Disabled(true)
			})
		})
	})

	a.labSection("Radio Group", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(40)).Children(func() {
			yui.RadioGroup(func() {
				yui.Radio(a.radioLayout, "compact", "Compact (28px)")
				yui.Radio(a.radioLayout, "comfortable", "Comfortable (32px)")
				yui.Radio(a.radioLayout, "spacious", "Spacious (38px)")
			}).Label("Density")

			yui.RadioGroup(func() {
				yui.Radio(a.radioChannel, "stable", "Stable")
				yui.Radio(a.radioChannel, "beta", "Beta")
				yui.Radio(a.radioChannel, "nightly", "Nightly").Disabled(true)
			}).Row().Label("Channel")
		})
	})

	a.labSection("Dropdown & Combobox", func() {
		timezones := []string{
			"UTC", "America/New_York", "America/Chicago", "America/Denver",
			"America/Los_Angeles", "America/Toronto", "America/Sao_Paulo",
			"Europe/London", "Europe/Paris", "Europe/Berlin", "Europe/Amsterdam",
			"Europe/Zurich", "Europe/Stockholm", "Asia/Dubai", "Asia/Kolkata",
			"Asia/Bangkok", "Asia/Singapore", "Asia/Shanghai", "Asia/Tokyo",
			"Asia/Seoul", "Australia/Sydney", "Pacific/Auckland",
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12)).Children(func() {
				yui.Dropdown(a.runtimeIdx, []string{"Direct3D 11", "Metal", "OpenGL"}).
					Icon(yui.IconPanelTop()).
					Width(180)
				yui.Dropdown(a.densityIdx, []string{"Compact (28px)", "Default (32px)", "Roomy (38px)"}).
					Width(190)
				yui.Combobox(a.comboVal, []string{"Lavender", "Sakura", "Monochrome Ink", "Solar", "Ocean", "Forest"}).
					Placeholder("Search preset...").
					Label("Theme Combobox").
					Width(200)
				yui.Combobox(a.comboCustom, []string{"Direct3D 11", "Metal", "Vulkan", "OpenGL"}).
					AllowCustom(true).
					Placeholder("Backend...").
					Label("Backend Combobox").
					Width(190)
			})
			ui.Row().Style(s.Align(s.End), s.Wrap(true), s.Gap(12)).Children(func() {
				yui.Field("Scrollable Dropdown (22 items)", "", false, func() {
					yui.Dropdown(a.tzIdx, timezones).
						Icon(yui.IconClock()).
						Width(220)
				})
				yui.Field("Scrollable Combobox (22 items)", "", false, func() {
					yui.Combobox(a.comboTZ, timezones).
						Placeholder("Search timezone...").
						Label("Timezone Combobox").
						Width(240)
				})
			})
		})
	})

	a.labSection("Color Picker", func() {
		ui.Row().Style(s.Align(s.Start), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Field("Accent Color", "", false, func() {
				yui.ColorPicker(a.pickedColor).Width(160)
			})
			yui.Field("Opaque Only", "", false, func() {
				yui.ColorPicker(a.pickedColor).Alpha(false).Size(yui.SizeSM).Width(148)
			})
			yui.Field("Swatch", "", false, func() {
				yui.ColorSwatch(a.pickedColor).Size(32)
			})
		})
	})
}

func (a *labApp) renderSlidersPage() {
	a.labSection("Continuous", func() {
		ui.Column().Style(s.Width(380), s.MaxWidth(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Gain").Style(s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
				ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.sliderVolume.Get()) }).Style(
					s.SingleLine(true),
					s.FontWeight(s.Medium),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
					}),
				)
			})
			yui.Slider(a.sliderVolume, 0, 100).Label("Gain").FillWidth()
		})
	})

	a.labSection("Stepped", func() {
		ui.Column().Style(s.Width(380), s.MaxWidth(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Quality (Step 20)").Style(s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
				ui.Text(func() string { return fmt.Sprintf("%.0f", a.sliderQuality.Get()) }).Style(
					s.SingleLine(true),
					s.FontWeight(s.Medium),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
					}),
				)
			})
			yui.StepSlider(a.sliderQuality, 0, 100, 20).Label("Quality").FillWidth()
		})
	})

	a.labSection("Disabled", func() {
		ui.Column().Style(s.Width(380), s.MaxWidth(s.Fill), s.Gap(6)).Children(func() {
			yui.Slider(a.sliderLocked, 0, 100).Disabled(true).Label("Locked").FillWidth()
		})
	})
}
