package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/yui"
)

func (a *demoApp) storyButton() {
	a.sectionBlock("Variants", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.PrimaryButton(func() string {
				return fmt.Sprintf("Primary (%d)", a.pressCount.Get())
			}).OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.Button("Secondary").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.GhostButton("Ghost").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.DangerButton("Danger").OnClick(func() { a.pressCount.Set(0) })
			yui.Button("Disabled").Disabled(true)
			yui.PrimaryButton("Primary Disabled").Disabled(true)
		})
	})

	a.sectionBlock("Sizes", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.PrimaryButton("Small").Size(yui.SizeSM)
			yui.PrimaryButton("Medium").Size(yui.SizeMD)
			yui.PrimaryButton("Large").Size(yui.SizeLG)
		})
	})

	a.sectionBlock("Icons & Loading", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.Button("New Item").Icon(yui.IconPlus())
			yui.Button("Continue").TrailingIcon(yui.IconChevronRight())
			yui.PrimaryButton("Save Project").Loading(a.btnLoading).OnClick(func() {
				yui.ShowToast("Saved", "Project saved cleanly.", yui.ToneSuccess)
			})
			yui.Button(func() string {
				if a.btnLoading.Get() {
					return "Stop Loading"
				}
				return "Toggle Loading"
			}).OnClick(func() {
				a.btnLoading.Set(!a.btnLoading.Peek())
			})
		})
	})
}

func (a *demoApp) storyIconButton() {
	a.sectionBlock("Icon Buttons & Active Toggle", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.IconButton("Add item", yui.IconPlus()).Variant(yui.VariantSecondary).OnClick(func() {
				yui.ShowToast("IconButton", "Added item.", yui.ToneAccent)
			})
			pin := yui.IconButton("Pin panel", func() *ui.SVG {
				if a.pinActive.Get() {
					return yui.IconStarFilled()
				}
				return yui.IconStar()
			}).Active(a.pinActive).OnClick(func() {
				a.pinActive.Set(!a.pinActive.Peek())
			})
			yui.Tooltip(pin.Element(), "Pin item")
			yui.IconButton("Run", yui.IconPlay()).Variant(yui.VariantPrimary)
			yui.IconButton("Copy", yui.IconCopy())
			yui.IconButton("Edit", yui.IconEdit())
			yui.IconButton("Delete", yui.IconTrash()).Variant(yui.VariantDanger)
		})
	})

	a.sectionBlock("Sizes", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.IconButton("Small", yui.IconSettings()).Size(yui.SizeSM)
			yui.IconButton("Medium", yui.IconSettings()).Size(yui.SizeMD)
			yui.IconButton("Large", yui.IconSettings()).Size(yui.SizeLG)
		})
	})
}

func (a *demoApp) storyBadge() {
	a.sectionBlock("Semantic Tones & Variants", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
			yui.Badge("GET").Tone(yui.ToneSuccess).Size(yui.SizeSM).Mono()
			yui.Badge("POST").Tone(yui.ToneWarning).Size(yui.SizeSM).Mono()
			yui.Badge("PUT").Tone(yui.ToneAccent).Size(yui.SizeSM).Mono()
			yui.Badge("DELETE").Tone(yui.ToneDanger).Size(yui.SizeSM).Mono()
			yui.Badge("Neutral").Tone(yui.ToneNeutral)
		})
	})

	a.sectionBlock("Outline, Solid & Pill", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
			yui.Badge("200 OK").Tone(yui.ToneSuccess).Variant(yui.BadgeOutline).Mono()
			yui.Badge("404 Not Found").Tone(yui.ToneWarning).Variant(yui.BadgeOutline).Mono()
			yui.Badge("500 Error").Tone(yui.ToneDanger).Variant(yui.BadgeSolid).Mono()
			yui.Badge("Verified").Icon(yui.IconSuccess()).Tone(yui.ToneAccent).Pill()
			yui.Badge("18 ms").Tone(yui.ToneNeutral).Pill().Mono()
		})
	})
}

func (a *demoApp) storyKbd() {
	a.sectionBlock("Keyboard Shortcut Keycaps", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.Kbd("Ctrl+B")
			yui.Kbd("Ctrl+Enter")
			yui.Kbd("Tab")
			yui.Kbd("Shift+Tab")
			yui.Kbd("Esc")
			yui.Kbd("Cmd+K")
		})
	})
}

func (a *demoApp) storyInput() {
	a.sectionBlock("Text Inputs, Icons & Affixes", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Field("Workspace", "", false, func() {
				yui.Input(a.textVal).Label("Workspace").Placeholder("Studio Core").Width(220)
			})
			yui.Field("Amount", "", false, func() {
				yui.Input(a.amountVal).Prefix("$").Suffix("USD").Label("Amount").Width(200)
			})
			yui.Field("Host", "", false, func() {
				yui.Input(a.verifiedVal).Icon(yui.IconInfo()).TrailingIcon(yui.IconSuccess()).Label("Host").Width(220)
			})
			yui.Field("Validation", "Invalid format", true, func() {
				yui.Input(a.errVal).Label("Validation").Invalid(true).Width(220)
			})
			locked := ui.NewSignal("Read-only")
			yui.Field("Disabled", "", false, func() {
				yui.Input(locked).Label("Disabled").Disabled(true).Width(200)
			})
		})
	})

	a.sectionBlock("Inline Composition", func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			yui.Input(a.inlineQuery).Icon(yui.IconSearch()).Placeholder("Filter...").Grow(1)
			yui.Dropdown(a.inlineScope, []string{"All", "Theme", "Motion", "Widgets"}).Width(140)
			yui.PrimaryButton("Apply").OnClick(func() {
				yui.ShowToast("Applied", "Filter: "+a.inlineQuery.Peek(), yui.ToneAccent)
			})
		})
	})
}

func (a *demoApp) storyPasswordTOTP() {
	a.sectionBlock("Animated Password Reveal", func() {
		yui.Field("Password", "Click eye icon for 240ms curtain sweep", false, func() {
			yui.PasswordInput(a.passVal).Label("Password").Placeholder("Enter password").Width(260)
		})
	})

	a.sectionBlock("4-Digit & 6-Digit TOTP", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(24)).Children(func() {
				yui.TOTP6(a.totp6Val).
					Label("6-Digit TOTP (000000 = invalid)").
					Masked(a.totp6Masked).
					Invalid(a.totp6Invalid).
					OnChange(func() { a.totp6Invalid.Set(false) }).
					OnComplete(func(code string) {
						if code == "000000" {
							a.totp6Invalid.Set(true)
							yui.ShowToast("Invalid Code", "000000 was rejected", yui.ToneDanger)
							return
						}
						a.totp6Invalid.Set(false)
						yui.ShowToast("Verified", fmt.Sprintf("6-digit code %s accepted", code), yui.ToneSuccess)
					})
				yui.TOTP4(a.totp4Val).Label("4-Digit PIN").OnComplete(func(code string) {
					yui.ShowToast("PIN Entered", "Code: "+code, yui.ToneAccent)
				})
			})
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
				yui.Switch(a.totp6Masked, "Masked").Size(yui.SizeSM)
				yui.Button("Fill 482916").Size(yui.SizeSM).OnClick(func() {
					a.totp6Invalid.Set(false)
					a.totp6Val.Set("482916")
				})
				yui.Button("Trigger Error").Size(yui.SizeSM).OnClick(func() {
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
}

func (a *demoApp) storyTextArea() {
	a.sectionBlock("Multi-line TextArea & Validation", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(20)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(260)).Children(func() {
				yui.Field("Notes", "", false, func() {
					yui.TextArea(a.notesVal).Label("Notes").Placeholder("Describe changes...").Height(120).FillWidth()
				})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(260)).Children(func() {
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
					yui.TextArea(a.notesErrVal).Label("Validated").Height(120).Invalid(errShort).FillWidth()
				})
			})
		})
	})
}

func (a *demoApp) storySwitchCheckbox() {
	a.sectionBlock("Switch", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(20)).Children(func() {
			yui.Switch(a.swSmall, "Small").Size(yui.SizeSM)
			yui.Switch(a.swMedium, "Medium").Size(yui.SizeMD)
			yui.Switch(a.swLarge, "Large").Size(yui.SizeLG)
			yui.Switch(ui.NewSignal(false), "Disabled Off").Disabled(true)
			yui.Switch(ui.NewSignal(true), "Disabled On").Disabled(true)
		})
	})

	a.sectionBlock("Checkbox (Tri-State Parent + Children)", func() {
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
		})
	})
}

func (a *demoApp) storyRadioDropdown() {
	a.sectionBlock("Radio Group", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(36)).Children(func() {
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

	a.sectionBlock("Dropdown", func() {
		timezones := []string{
			"UTC", "America/New_York", "America/Chicago", "America/Denver",
			"America/Los_Angeles", "America/Toronto", "America/Sao_Paulo",
			"Europe/London", "Europe/Paris", "Europe/Berlin", "Europe/Amsterdam",
			"Europe/Zurich", "Europe/Stockholm", "Asia/Dubai", "Asia/Kolkata",
			"Asia/Bangkok", "Asia/Singapore", "Asia/Shanghai", "Asia/Tokyo",
			"Asia/Seoul", "Australia/Sydney", "Pacific/Auckland",
		}
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12)).Children(func() {
			yui.Dropdown(a.runtimeIdx, []string{"WebGL 2", "Direct3D 11", "Metal", "OpenGL"}).
				Icon(yui.IconPanelTop()).
				Width(180)
			yui.Dropdown(a.densityIdx, []string{"Compact (28px)", "Default (32px)", "Roomy (38px)"}).
				Width(190)
			yui.Dropdown(a.tzIdx, timezones).
				Icon(yui.IconClock()).
				Width(220)
			yui.Dropdown(a.densityIdx, []string{"Locked"}).Disabled(true).Width(120)
		})
	})
}

func (a *demoApp) storySlider() {
	a.sectionBlock("Continuous Slider", func() {
		ui.Column().Style(s.Width(380), s.MaxWidth(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Gain").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
				ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.sliderVolume.Get()) }).Style(
					s.Font("monospace"),
					s.Dynamic(func() s.Attr {
						tok := a.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
					}),
				)
			})
			yui.Slider(a.sliderVolume, 0, 100).Label("Gain").FillWidth()
		})
	})

	a.sectionBlock("Stepped Slider (Step 20)", func() {
		ui.Column().Style(s.Width(380), s.MaxWidth(s.Fill), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Quality").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
				ui.Text(func() string { return fmt.Sprintf("%.0f", a.sliderQuality.Get()) }).Style(
					s.Font("monospace"),
					s.Dynamic(func() s.Attr {
						tok := a.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
					}),
				)
			})
			yui.StepSlider(a.sliderQuality, 0, 100, 20).Label("Quality").FillWidth()
		})
	})

	a.sectionBlock("Disabled Slider", func() {
		ui.Column().Style(s.Width(380), s.MaxWidth(s.Fill)).Children(func() {
			yui.Slider(a.sliderLocked, 0, 100).Disabled(true).Label("Locked").FillWidth()
		})
	})
}
