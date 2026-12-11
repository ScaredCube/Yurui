package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderBenchmark(c *ui.Context, tok theme.Tokens) {
	// Section 1: Appearance
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Appearance", "Tune color mode, palette, contrast tier, and desktop density")
		yui.Divider(c)

		a.settingRow(c, tok, "Color Mode", "Switch between dark and light surface palettes", func() {
			yui.Tabs(c, &a.modeTab, "Dark", "Light")
		})
		a.settingRow(c, tok, "Color Palette", "Compare built-in Warm & Quiet and Material palettes", func() {
			yui.Dropdown(c, &a.paletteIndex, a.paletteOptions()).Width(190)
		})
		a.settingRow(c, tok, "Contrast Tier", "Standard / Medium / High contrast", func() {
			yui.Tabs(c, &a.contrastTab, "Standard", "Medium", "High")
		})
		a.settingRow(c, tok, "Editor Font Size", fmt.Sprintf("%.0f px baseline typography", a.editorFontSize), func() {
			yui.Slider(c, &a.editorFontSize, 11, 18).Step(1).Label("Editor Font Size").Width(180)
		})
		a.settingRow(c, tok, "High-Contrast Borders", "Emphasize panel outlines on high-DPI displays", func() {
			yui.Switch(c, &a.highContrast).Label("Enabled")
		})
		a.settingRow(c, tok, "Compact Toolbar", "Reduce top bar padding for dense tool windows", func() {
			yui.Switch(c, &a.compactBar).Label("Compact")
		})
	})

	// Section 2: Workspace
	rootInvalid := strings.TrimSpace(a.projectRoot) == ""
	rootHelper := ""
	if a.showValidationHint {
		rootHelper = "Absolute path to your MyGo module"
	}
	if rootInvalid {
		rootHelper = "Project root cannot be empty"
	}

	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Workspace", "Verify form density, validation states, and inline alignment")
		yui.Divider(c)

		ui.Row(c).FillWidth().Gap(tok.Space.MD).Children(func() {
			ui.Column(c).Grow(1).Children(func() {
				yui.Field(c, "Author Name", "Embedded in generated component headers", false, func() {
					yui.Input(c, &a.displayName).
						Label("Author Name").
						Placeholder("Enter name").
						FillWidth()
				})
			})
			ui.Column(c).Grow(1).Children(func() {
				yui.Field(c, "Project Root", rootHelper, rootInvalid, func() {
					yui.Input(c, &a.projectRoot).
						Label("Project Root").
						Placeholder(`e:\VIBE\mygo_ui`).
						Invalid(rootInvalid).
						FillWidth()
				})
			})
		})

		a.settingRow(c, tok, "Auto Save Edits", "Persist changes automatically after 500ms idle", func() {
			yui.Switch(c, &a.autoSave).Label("On")
		})
		a.settingRow(c, tok, "Validation Hints", "Show helper descriptions under form inputs", func() {
			yui.Checkbox(c, &a.showValidationHint).Label("Show hints")
		})
		a.settingRow(c, tok, "Default Shell", "Terminal used when launching build tasks", func() {
			yui.Dropdown(c, &a.shellIdx, []string{"Windows PowerShell", "PowerShell 7", "Git Bash", "WSL"}).
				Width(200)
		})
	})

	// Section 3: Maintenance
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Maintenance", "Secondary and destructive actions with live Toast notifications")
		yui.Divider(c)

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			msg := a.statusMessage
			if msg == "" {
				msg = "All preferences are up to date."
			}
			ui.Text(c, msg).FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)

			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				if yui.GhostButton(c, "Reset Preferences").Clicked() {
					prevHC, prevCB, prevCT, prevAS, prevSH, prevFS := a.highContrast, a.compactBar, a.contrastTab, a.autoSave, a.shellIdx, a.editorFontSize
					a.highContrast = false
					a.compactBar = false
					a.contrastTab = 0
					a.autoSave = true
					a.shellIdx = 0
					a.editorFontSize = 13
					a.statusMessage = "Preferences restored to defaults."
					yui.ShowToastAction(c, "Preferences Reset", "Restored default appearance and workspace flags.", yui.ToneWarning, "Undo", func() {
						a.highContrast, a.compactBar, a.contrastTab, a.autoSave, a.shellIdx, a.editorFontSize = prevHC, prevCB, prevCT, prevAS, prevSH, prevFS
						a.statusMessage = "Restored previous preferences."
					})
				}
				if yui.DangerButton(c, "Clear Cache").Clicked() {
					a.confirmClearOpen = true
				}
				if yui.PrimaryButton(c, "Save Changes").Clicked() {
					if rootInvalid {
						a.statusMessage = "Cannot save: project root is required."
						yui.ShowToast(c, "Validation Failed", "Project root path cannot be empty.", yui.ToneDanger)
					} else {
						a.statusMessage = fmt.Sprintf("Saved workspace settings for %s.", a.displayName)
						yui.ShowToast(c, "Settings Saved", fmt.Sprintf("Saved configuration for %s.", a.displayName), yui.ToneSuccess)
					}
				}
			})
		})
	})
}

func (a *labApp) settingRow(c *ui.Context, tok theme.Tokens, title, desc string, control func()) {
	ui.Row(c).
		FillWidth().
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Gap(tok.Space.MD).
		Children(func() {
			ui.Column(c).Gap(2).Grow(1).Children(func() {
				ui.Text(c, title).
					FontSize(tok.Type.Body).
					FontWeight(500).
					TextColor(tok.TextPrimary)
				ui.Text(c, desc).
					FontSize(tok.Type.Caption).
					TextColor(tok.TextSecondary)
			})
			control()
		})
}
