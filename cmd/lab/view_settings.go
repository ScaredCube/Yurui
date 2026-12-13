package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderBenchmark() {
	// Section 1: Appearance
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Appearance", "Tune color mode, palette, contrast tier, and desktop density")
		yui.Divider()

		a.settingRow("Color Mode", "Switch between dark and light surface palettes", func() {
			yui.Tabs(a.modeTab, "Dark", "Light")
		})
		a.settingRow("Color Palette", "Compare built-in Warm & Quiet and Material palettes", func() {
			yui.Dropdown(a.paletteIndex, a.paletteOptions()).Width(190)
		})
		a.settingRow("Contrast Tier", "Standard / Medium / High contrast", func() {
			yui.Tabs(a.contrastTab, "Standard", "Medium", "High")
		})
		a.settingRow("Editor Font Size", func() string {
			return fmt.Sprintf("%.0f px baseline typography", a.editorFontSize.Get())
		}, func() {
			yui.StepSlider(a.editorFontSize, 11, 18, 1).Label("Editor Font Size").Width(180)
		})
		a.settingRow("High-Contrast Borders", "Emphasize panel outlines on high-DPI displays", func() {
			yui.Switch(a.highContrast, "Enabled")
		})
		a.settingRow("Compact Toolbar", "Reduce top bar padding for dense tool windows", func() {
			yui.Switch(a.compactBar, "Compact")
		})
	})

	// Section 2: Workspace
	rootInvalid := ui.NewMemo(func() bool {
		return strings.TrimSpace(a.projectRoot.Get()) == ""
	})
	rootHelper := ui.NewMemo(func() string {
		if rootInvalid.Get() {
			return "Project root cannot be empty"
		}
		if a.showValidationHint.Get() {
			return "Absolute path to your MyGo module"
		}
		return ""
	})

	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Workspace", "Verify form density, validation states, and inline alignment")
		yui.Divider()

		ui.Row().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			ui.Column().Style(s.Grow(1)).Children(func() {
				yui.Field("Author Name", "Embedded in generated component headers", false, func() {
					yui.Input(a.displayName).
						Label("Author Name").
						Placeholder("Enter name").
						FillWidth()
				})
			})
			ui.Column().Style(s.Grow(1)).Children(func() {
				yui.Field("Project Root", rootHelper, rootInvalid, func() {
					yui.Input(a.projectRoot).
						Label("Project Root").
						Placeholder(`e:\VIBE\mygo_ui`).
						Invalid(rootInvalid).
						FillWidth()
				})
			})
		})

		a.settingRow("Auto Save Edits", "Persist changes automatically after 500ms idle", func() {
			yui.Switch(a.autoSave, "On")
		})
		a.settingRow("Validation Hints", "Show helper descriptions under form inputs", func() {
			yui.Checkbox(a.showValidationHint, "Show hints")
		})
		a.settingRow("Default Shell", "Terminal used when launching build tasks", func() {
			yui.Dropdown(a.shellIdx, []string{"Windows PowerShell", "PowerShell 7", "Git Bash", "WSL"}).
				Width(200)
		})
	})

	// Section 3: Maintenance
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Maintenance", "Secondary and destructive actions with live Toast notifications")
		yui.Divider()

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if msg := a.statusMessage.Get(); msg != "" {
					return msg
				}
				return "All preferences are up to date."
			}).Style(
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}),
			)

			ui.Row().Style(
				s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				yui.GhostButton("Reset Preferences").OnClick(func() {
					prevHC, prevCB, prevCT, prevAS, prevSH, prevFS := a.highContrast.Peek(), a.compactBar.Peek(), a.contrastTab.Peek(), a.autoSave.Peek(), a.shellIdx.Peek(), a.editorFontSize.Peek()
					a.highContrast.Set(false)
					a.compactBar.Set(false)
					a.contrastTab.Set(0)
					a.autoSave.Set(true)
					a.shellIdx.Set(0)
					a.editorFontSize.Set(13)
					a.statusMessage.Set("Preferences restored to defaults.")
					yui.ShowToastAction("Preferences Reset", "Restored default appearance and workspace flags.", yui.ToneWarning, "Undo", func() {
						a.highContrast.Set(prevHC)
						a.compactBar.Set(prevCB)
						a.contrastTab.Set(prevCT)
						a.autoSave.Set(prevAS)
						a.shellIdx.Set(prevSH)
						a.editorFontSize.Set(prevFS)
						a.statusMessage.Set("Restored previous preferences.")
					})
				})
				yui.DangerButton("Clear Cache").OnClick(func() {
					a.confirmClearOpen.Set(true)
				})
				yui.PrimaryButton("Save Changes").OnClick(func() {
					if rootInvalid.Peek() {
						a.statusMessage.Set("Cannot save: project root is required.")
						yui.ShowToast("Validation Failed", "Project root path cannot be empty.", yui.ToneDanger)
					} else {
						name := a.displayName.Peek()
						a.statusMessage.Set(fmt.Sprintf("Saved workspace settings for %s.", name))
						yui.ShowToast("Settings Saved", fmt.Sprintf("Saved configuration for %s.", name), yui.ToneSuccess)
					}
				})
			})
		})
	})
}

func (a *labApp) settingRow(title string, desc any, control func()) {
	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).
		Children(func() {
			ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
				ui.Text(title).Style(
					s.FontWeight(s.Medium),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}),
				)
				switch d := desc.(type) {
				case string:
					ui.Text(d).Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
				case func() string:
					ui.Text(d).Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
				}
			})
			control()
		})
}
