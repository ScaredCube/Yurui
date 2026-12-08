package main

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"yurui/motion"
	"yurui/yui"
	"yurui/theme"
)

type labEndpoint struct {
	id       int
	method   string
	path     string
	menuOpen bool
}

type labParam struct {
	id      int
	enabled bool
	key     string
	val     string
	desc    string
}

type labApp struct {
	// Global Theme Lab controls
	viewTab      int // 0 = Core, 1 = Forms, 2 = Overlays, 3 = Workbench, 4 = Schedule, 5 = Settings
	modeTab      int // 0 = Dark, 1 = Light
	paletteIndex int // 0 = Lavender, 1 = Sakura, 2 = Monochrome Ink
	contrastTab  int // 0 = Standard, 1 = Medium, 2 = High

	// Gallery interactive state (Core)
	pressCount   int
	galleryTab   int
	fullWidthTab int
	swSmall      bool
	swMedium     bool
	swLarge      bool
	textVal      string
	passVal      string
	errVal       string
	inlineQuery  string
	inlineScope  int
	runtimeIdx   int
	densityIdx   int

	// Forms & Feedback interactive state
	cbCore        bool
	cbMotion      bool
	cbA11y        bool
	radioLayout   string
	radioChannel  string
	sliderVolume  float64
	sliderQuality float64
	sliderLocked  float64
	notesVal      string
	notesErrVal   string
	alertSyncMsg  string

	// Settings Benchmark state
	highContrast       bool
	compactBar         bool
	autoSave           bool
	showValidationHint bool
	editorFontSize     float64
	displayName        string
	projectRoot        string
	shellIdx           int
	statusMessage      string
	confirmClearOpen   bool

	// Window & system appearance sync
	win         *mygo.Window
	themeSynced bool
	lastDark    bool
	lastBgHex   string

	// Workbench showcase state
	codeJSON        string
	codePreviewLang int
	methodIdx       int
	urlInput        string
	pinActive       bool
	splitWidth      float32
	endpoints       []labEndpoint
	nextEpID        int
	selectedEp      int
	tableState      ui.ListState
	tableSelected   int
	params          []labParam
	nextParamID     int

	// Schedule & Date/Time showcase state
	schedDate        time.Time
	schedTime        time.Time
	schedFirstMonday bool
	schedEvents      []yui.ScheduleEvent
	nextEventID      int
	schedJumpSeq     int

	// Overlays & Disclosure interactive state
	progressVal   float64
	btnLoading    bool
	demoModalOpen bool
	demoModalName string
	popoverOpen   bool
	popAutoSync   bool
	popOpacity    float64
	diagOpen      bool
	accSec1       bool
	accSec2       bool
	accSec3       bool
}

func newLabApp() *labApp {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	app := &labApp{
		paletteIndex:       0, // Default to Lavender
		swMedium:           true,
		errVal:             "invalid-token",
		runtimeIdx:         0,
		densityIdx:         1,
		cbCore:             true,
		cbMotion:           true,
		radioLayout:        "comfortable",
		radioChannel:       "stable",
		sliderVolume:       64,
		sliderQuality:      60,
		sliderLocked:       35,
		notesVal:           "Smooth spring physics with 100% opaque surfaces.",
		notesErrVal:        "Too short",
		autoSave:           true,
		showValidationHint: true,
		editorFontSize:     13,
		displayName:        "Tomori Takamatsu",
		projectRoot:        `e:\VIBE\mygo_ui`,
		shellIdx:           0,
		progressVal:        0.55,
		demoModalName:      "Studio Preset",
		popAutoSync:        true,
		popOpacity:         80,
		accSec1:            true,
		codeJSON: `{
  "service": "mygo-desktop-api",
  "version": "1.2.0",
  "features": {
    "opaqueSurfaces": true,
    "springPhysics": true,
    "maxConcurrency": 8
  },
  "tags": ["native", "gpu", "postman-ready"],
  "retryDelayMs": null
}`,
		urlInput:   "https://api.mygo.dev/v1/workspaces",
		splitWidth: 220,
		endpoints: []labEndpoint{
			{id: 1, method: "GET", path: "/api/users"},
			{id: 2, method: "POST", path: "/api/echo"},
			{id: 3, method: "DELETE", path: "/api/cache"},
		},
		nextEpID:      4,
		tableSelected: -1,
		params: []labParam{
			{id: 1, enabled: true, key: "page", val: "1", desc: "Page index (1-based)"},
			{id: 2, enabled: true, key: "limit", val: "25", desc: "Max rows per response"},
			{id: 3, enabled: false, key: "include_meta", val: "true", desc: "Optional debug timing block"},
		},
		nextParamID: 4,
		schedDate:   today,
		schedTime:   today.Add(14*time.Hour + 30*time.Minute),
		schedEvents: []yui.ScheduleEvent{
			{
				ID:       "ev-1",
				Title:    "Morning Standup",
				Location: "Room A · 15m",
				Start:    today.Add(9*time.Hour + 30*time.Minute),
				End:      today.Add(10*time.Hour + 15*time.Minute),
				Tone:     yui.ToneAccent,
			},
			{
				ID:       "ev-2",
				Title:    "Design System Review",
				Location: "Figma / Studio",
				Start:    today.Add(11 * time.Hour),
				End:      today.Add(12*time.Hour + 30*time.Minute),
				Tone:     yui.ToneSuccess,
			},
			{
				ID:       "ev-3",
				Title:    "API Contract Sync",
				Location: "Overlap Demo",
				Start:    today.Add(11*time.Hour + 30*time.Minute),
				End:      today.Add(13 * time.Hour),
				Tone:     yui.ToneWarning,
			},
			{
				ID:       "ev-4",
				Title:    "Deep Work: GPU Shaders",
				Location: "Focus Block",
				Start:    today.AddDate(0, 0, 1).Add(14 * time.Hour),
				End:      today.AddDate(0, 0, 1).Add(16*time.Hour + 30*time.Minute),
				Tone:     yui.ToneAccent,
			},
			{
				ID:       "ev-5",
				Title:    "Release Gate Check",
				Location: "CI Pipeline",
				Start:    today.AddDate(0, 0, -1).Add(15 * time.Hour),
				End:      today.AddDate(0, 0, -1).Add(16 * time.Hour),
				Tone:     yui.ToneDanger,
			},
		},
		nextEventID: 6,
	}
	app.tableState.Selected = &app.tableSelected
	return app
}

func (a *labApp) paletteOptions() []string {
	presets := theme.AllPresets()
	opts := make([]string, len(presets))
	for i, p := range presets {
		opts[i] = p.String()
	}
	return opts
}

func (a *labApp) currentContrast() theme.ContrastLevel {
	switch a.contrastTab {
	case 1:
		return theme.ContrastMedium
	case 2:
		return theme.ContrastHigh
	default:
		return theme.ContrastStandard
	}
}

func (a *labApp) currentTokens() theme.Tokens {
	dark := a.modeTab == 0
	contrast := a.currentContrast()
	presets := theme.AllPresets()
	preset := theme.PresetLavender
	if a.paletteIndex >= 0 && a.paletteIndex < len(presets) {
		preset = presets[a.paletteIndex]
	}

	tok := theme.Build(preset, dark, contrast)
	if a.highContrast {
		tok.BorderSubtle = tok.BorderStrong
		if tok.IsDark {
			tok.BorderStrong = ui.RGBA(255, 255, 255, 0.28)
		} else {
			tok.BorderStrong = ui.RGBA(28, 25, 23, 0.30)
		}
	}
	return tok
}

func (a *labApp) syncWindowTheme(tok theme.Tokens) {
	if a.win == nil {
		return
	}
	if !a.themeSynced || a.lastDark != tok.IsDark {
		a.lastDark = tok.IsDark
		if tok.IsDark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
	}

	bgHex := fmt.Sprintf("#%02X%02X%02X", tok.BgCanvas.R, tok.BgCanvas.G, tok.BgCanvas.B)
	if a.win != nil && (!a.themeSynced || a.lastBgHex != bgHex) {
		a.lastBgHex = bgHex
		_ = a.win.SetBackgroundColor(bgHex)
	}
	a.themeSynced = true
}

func (a *labApp) view(c *ui.Context) {
	tok := a.currentTokens()
	theme.Apply(c, tok)
	a.syncWindowTheme(tok)

	ui.Column(c).Fill().Background(tok.BgCanvas).Children(func() {
		var winCtrl yui.WindowController
		if a.win != nil {
			winCtrl = a.win
		}
		tb := yui.TitleBar(c, "Yurui", fmt.Sprintf("%s · %s", tok.Name, a.currentContrast().String()), winCtrl)
		tb.Trailing(func() {
			compactBtn := yui.IconButton(c, "Compact header", yui.IconPanelTop).
				Size(yui.SizeSM).
				Active(a.compactBar)
			if compactBtn.Clicked() {
				a.compactBar = !a.compactBar
			}
			yui.Tooltip(c, compactBtn.Element(), "Toggle compact top toolbar")
		})
		a.renderHeader(c, tok)

		yui.TabPanels(c, a.viewTab, func(page int) {
			ui.Scroll(c).Fill().Children(func() {
				ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(tok.Space.XL).Children(func() {
					ui.Column(c).FillWidth().MaxWidth(880).Gap(tok.Space.LG).Children(func() {
						switch page {
						case 0:
							a.renderGallery(c, tok)
						case 1:
							a.renderFormsAndFeedback(c, tok)
						case 2:
							a.renderOverlays(c, tok)
						case 3:
							a.renderWorkbench(c, tok)
						case 4:
							a.renderSchedule(c, tok)
						default:
							a.renderBenchmark(c, tok)
						}
					})
				})
			})
		}).Fill()

		yui.Dialog(c, &a.demoModalOpen, func(d *yui.DialogScope) {
			d.Header("Create New Workspace", "Configure a clean Warm & Quiet desktop profile.")
			d.Body(func() {
				yui.Field(c, "Profile Name", "Visible in window title and status bar", false, func() {
					yui.Input(c, &a.demoModalName).Label("Profile Name").FillWidth()
				})
				yui.Alert(c, "Opaque Surface Preset", "Applies crisp 1px borders and spring transitions.").
					Tone(yui.ToneAccent).
					FillWidth()
			})
			d.Footer(func() {
				if yui.Button(c, "Cancel").Clicked() {
					d.Close()
				}
				if yui.PrimaryButton(c, "Create").Clicked() {
					d.Close()
					yui.ShowToast(c, "Profile Created", fmt.Sprintf("Created %q.", a.demoModalName), yui.ToneSuccess)
				}
			})
		})

		yui.Dialog(c, &a.confirmClearOpen, func(d *yui.DialogScope) {
			d.Width(400)
			d.Header("Clear Build & Glyph Cache?", "Temporary textures and layout caches will be regenerated on next draw.")
			d.Footer(func() {
				if yui.Button(c, "Cancel").Clicked() {
					d.Close()
				}
				if yui.DangerButton(c, "Clear Cache").Clicked() {
					d.Close()
					a.statusMessage = "Build & glyph cache cleared."
					yui.ShowToast(c, "Cache Cleared", "Temporary glyph and layout caches removed.", yui.ToneDanger)
				}
			})
		})

		yui.ToastViewport(c)
	})
}

func (a *labApp) renderHeader(c *ui.Context, tok theme.Tokens) {
	padTop := float32(4)
	padBottom := tok.Space.MD
	if a.compactBar {
		padTop = 2
		padBottom = tok.Space.SM
	}

	ui.Row(c).
		FillWidth().
		Background(tok.BgSurface).
		Padding(padTop, tok.Space.LG, padBottom, tok.Space.LG).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Gap(tok.Space.MD).
		Children(func() {
			yui.Tabs(c, &a.viewTab, "Core", "Forms", "Overlays", "Workbench", "Schedule", "Settings")

			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				yui.Dropdown(c, &a.paletteIndex, a.paletteOptions()).Width(180)
				yui.Tabs(c, &a.modeTab, "Dark", "Light")
			})
		})

	yui.Divider(c)
}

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

		ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
			yui.Button(c, "Small 28px").Size(yui.SizeSM)
			yui.Button(c, "Medium 32px").Size(yui.SizeMD)
			yui.Button(c, "Large 38px").Size(yui.SizeLG)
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
		})

		yui.Divider(c)

		ui.Column(c).Gap(tok.Space.XS).Children(func() {
			ui.Text(c, "Inline Control Alignment Check (all 32px)").
				FontSize(tok.Type.Caption).
				TextColor(tok.TextSecondary)
			ui.Row(c).FillWidth().Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				yui.Input(c, &a.inlineQuery).
					Label("Search filter").
					Placeholder("Filter components...").
					Grow(1)
				yui.Dropdown(c, &a.inlineScope, []string{"All Modules", "Theme", "Motion", "Widgets"}).
					Width(160)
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
		})
	})

	// 5. Dropdowns & Card Elevation
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Dropdown Overlay & Elevation Tiers", "140ms 4px anchored entrance with Esc and arrow-key navigation")

		ui.Row(c).Gap(tok.Space.MD).AlignItems(ui.Center).Wrap().Children(func() {
			yui.Dropdown(c, &a.runtimeIdx, []string{"Direct3D 11 (Windows)", "Metal (macOS)", "OpenGL (Linux)"}).
				Width(220)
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
		})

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

func (a *labApp) renderWorkbench(c *ui.Context, tok theme.Tokens) {
	// 1. Code Editor & Syntax Highlighting
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "CodeEditor & CodeView", "Rune-accurate syntax highlighting, auto-closing {} [] () \"\", Enter auto-indent, Tab/Shift+Tab, JSON Format & Copy")

		yui.CodeEditor(c, &a.codeJSON, yui.LangJSON).
			Title("request.json").
			Height(210)

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(tok.Space.SM).Children(func() {
			ui.Text(c, "Read-only CodeView language modes:").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
			yui.Tabs(c, &a.codePreviewLang, "JSON", "HTTP", "Go").Size(yui.SizeSM)
		})

		var previewText, previewTitle string
		var previewLang yui.CodeLang
		switch a.codePreviewLang {
		case 1:
			previewLang = yui.LangHTTP
			previewTitle = "response.http"
			previewText = "HTTP/1.1 200 OK\nContent-Type: application/json; charset=utf-8\nCache-Control: no-store\nX-Trace-Id: 8f31c0a2\n\n{\n  \"ok\": true,\n  \"latencyMs\": 18\n}"
		case 2:
			previewLang = yui.LangCode
			previewTitle = "handler.go"
			previewText = "// StreamJSON responds with formatted JSON.\nfunc handleEcho(w http.ResponseWriter, r *http.Request) {\n  if r.Method != \"POST\" {\n    return\n  }\n  w.WriteHeader(200)\n}"
		default:
			previewLang = yui.LangJSON
			previewTitle = "response.json"
			previewText = a.codeJSON
		}
		yui.CodeView(c, previewText, previewLang).
			Title(previewTitle).
			Height(148)
	})

	// 2. Badges, IconButtons, Kbd & Colored Method Bar
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Badges, IconButtons, Kbd & Method Bar", "Compact rounded badges, square icon buttons, keycaps, and semantic colored Dropdown/Input")

		ui.Row(c).Gap(tok.Space.SM).Wrap().AlignItems(ui.Center).Children(func() {
			yui.Badge(c, "GET").Tone(yui.ToneSuccess).Size(yui.SizeSM).Mono()
			yui.Badge(c, "POST").Tone(yui.ToneWarning).Size(yui.SizeSM).Mono()
			yui.Badge(c, "PUT").Tone(yui.ToneAccent).Size(yui.SizeSM).Mono()
			yui.Badge(c, "DELETE").Tone(yui.ToneDanger).Size(yui.SizeSM).Mono()
			yui.Badge(c, "200 OK").Tone(yui.ToneSuccess).Variant(yui.BadgeOutline).Mono()
			yui.Badge(c, "404 Not Found").Tone(yui.ToneWarning).Variant(yui.BadgeOutline).Mono()
			yui.Badge(c, "500 Error").Tone(yui.ToneDanger).Variant(yui.BadgeSolid).Mono()
			yui.Badge(c, "18 ms").Tone(yui.ToneNeutral).Mono()
		})

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(tok.Space.MD).Children(func() {
			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				if yui.IconButton(c, "Add row", yui.IconPlus).Variant(yui.VariantSecondary).Clicked() {
					yui.ShowToast(c, "IconButton", "Clicked Add vector button.", yui.ToneAccent)
				}
				pin := yui.IconButton(c, "Pin panel", yui.IconStar).Active(a.pinActive)
				if pin.Clicked() {
					a.pinActive = !a.pinActive
				}
				yui.Tooltip(c, pin.Element(), "Toggle pinned state")
				yui.IconButton(c, "Run request", yui.IconPlay).Variant(yui.VariantPrimary)
				yui.IconButton(c, "Copy payload", yui.IconCopy)
				yui.IconButton(c, "Delete item", yui.IconTrash)
				yui.IconButton(c, "Warning action", yui.IconAlert).Variant(yui.VariantDanger)
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				yui.Kbd(c, "Ctrl+Enter")
				yui.Kbd(c, "Tab")
				yui.Kbd(c, "Shift+Tab")
				yui.Kbd(c, "Esc")
			})
		})

		yui.Divider(c)

		methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE"}
		methodColor := func(idx int) ui.Color {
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

		ui.Row(c).FillWidth().Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
			yui.Dropdown(c, &a.methodIdx, methods).
				Mono().
				OptionColor(methodColor).
				Width(112)
			urlField := yui.Input(c, &a.urlInput).
				Label("Request URL").
				Placeholder("https://...").
				Monospace().
				Grow(1)
			send := urlField.Submitted()
			if yui.PrimaryButton(c, "Send").Clicked() {
				send = true
			}
			if send {
				yui.ShowToast(c, fmt.Sprintf("%s Request", methods[a.methodIdx]), a.urlInput, yui.ToneAccent)
			}
		})
	})

	// 3. Resizable Split & Right-Click ContextMenu
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Resizable Split & ContextMenu", "Drag the divider or press arrows/double-click to reset; right-click any endpoint row")

		splitFrame := ui.Box(c).
			FillWidth().
			Height(220).
			Radius(tok.Radius.Container).
			Background(tok.BgCanvas).
			Border(1, tok.BorderSubtle).
			Clip()

		splitFrame.Children(func() {
			yui.Split(c, &a.splitWidth,
				func() {
					ui.Column(c).Fill().Background(tok.BgSurface).Padding(8).Gap(6).Children(func() {
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).PaddingX(4).Shrink(0).Children(func() {
							ui.Text(c, "ENDPOINTS").FontSize(11).FontWeight(600).TextColor(tok.TextSecondary)
							if yui.IconButton(c, "Add endpoint", yui.IconPlus).Size(yui.SizeSM).Clicked() {
								a.endpoints = append(a.endpoints, labEndpoint{
									id:     a.nextEpID,
									method: "GET",
									path:   fmt.Sprintf("/api/v1/item/%d", a.nextEpID),
								})
								a.nextEpID++
								a.selectedEp = len(a.endpoints) - 1
							}
						})
						if len(a.endpoints) == 0 {
							yui.EmptyState(c, "No Endpoints", "Restore defaults or click +.").Compact().Action(func() {
								if yui.Button(c, "Restore").Size(yui.SizeSM).Clicked() {
									a.endpoints = []labEndpoint{
										{id: a.nextEpID, method: "GET", path: "/api/users"},
										{id: a.nextEpID + 1, method: "POST", path: "/api/echo"},
										{id: a.nextEpID + 2, method: "DELETE", path: "/api/cache"},
									}
									a.nextEpID += 3
									a.selectedEp = 0
								}
							})
						} else {
							dupIdx, delIdx := -1, -1
							yui.Scroll(c).FillWidth().Grow(1).Children(func() {
								ui.Column(c).FillWidth().Gap(3).Children(func() {
									for i := range a.endpoints {
										idx := i
										ep := &a.endpoints[i]
										selected := idx == a.selectedEp

										row := ui.Row(c.Key(ep.id)).
											FillWidth().
											Height(32).
											Padding(0, 8, 0, 6).
											Gap(7).
											Radius(tok.Radius.Control).
											AlignItems(ui.Center).
											Cursor(ui.CursorPointer).
											Transition(motion.ListItemTransition())

										targetBg := ui.Transparent
										if selected {
											targetBg = tok.BgMuted
										} else if row.Hovered() {
											targetBg = tok.BgHover
										}
										rowBg := row.AnimateColor("bg", targetBg, motion.ColorFade)
										row.Background(rowBg)

										selTarget := float32(0)
										if selected {
											selTarget = 1
										}
										selP := row.AnimateTo("sel", selTarget, motion.TabSlide)
										if selP < 0 {
											selP = 0
										}

										row.Children(func() {
											barH := 14 * selP
											ui.Box(c).
												Width(3).
												Height(barH).
												Radius(1.5).
												Shrink(0).
												Background(tok.Accent.Alpha(min(1, selP)))

											tone := yui.ToneAccent
											switch ep.method {
											case "GET":
												tone = yui.ToneSuccess
											case "POST":
												tone = yui.ToneWarning
											case "DELETE":
												tone = yui.ToneDanger
											}
											yui.Badge(c, ep.method).Tone(tone).Size(yui.SizeSM).Mono()
											ui.Text(c, ep.path).SingleLine().Font("monospace").FontSize(12).TextColor(tok.TextPrimary)
										})
										if row.Clicked() {
											a.selectedEp = idx
										}
										yui.ContextMenu(c, row, &ep.menuOpen, func(m *yui.MenuScope) {
											m.ItemShortcut("Duplicate", "Ctrl+D", func() { dupIdx = idx })
											m.ItemShortcut("Copy Path", "Ctrl+C", func() {
												c.WriteClipboard(ep.path)
												yui.ShowToast(c, "Path Copied", ep.path, yui.ToneNeutral)
											})
											m.Separator()
											m.DangerItem("Delete", func() { delIdx = idx })
										})
									}
								})
							})
							if dupIdx >= 0 && dupIdx < len(a.endpoints) {
								src := a.endpoints[dupIdx]
								a.endpoints = append(a.endpoints, labEndpoint{
									id:     a.nextEpID,
									method: src.method,
									path:   src.path + "/copy",
								})
								a.nextEpID++
								a.selectedEp = len(a.endpoints) - 1
							}
							if delIdx >= 0 && delIdx < len(a.endpoints) {
								a.endpoints = append(a.endpoints[:delIdx], a.endpoints[delIdx+1:]...)
								if a.selectedEp >= len(a.endpoints) {
									a.selectedEp = len(a.endpoints) - 1
								}
							}
						}
					})
				},
				func() {
					ui.Column(c).Fill().Padding(16).Justify(ui.Center).Children(func() {
						if a.selectedEp >= 0 && a.selectedEp < len(a.endpoints) {
							ep := a.endpoints[a.selectedEp]
							yui.EmptyState(c, fmt.Sprintf("%s %s", ep.method, ep.path), "Right-click the row on the left to test ContextMenu, or drag the divider between panes.").
								Compact().
								Icon(func() {
									yui.Badge(c, ep.method).Tone(yui.ToneAccent).Mono()
								})
						} else {
							yui.EmptyState(c, "No Endpoint Selected", "Select or create an endpoint on the left pane.").Compact()
						}
					})
				},
			).Limits(160, 360).Reset(220).Fill()
		})
	})

	// 4. Virtualized Table & EmptyState
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Virtualized Table & EmptyState", "Resizable header columns with keyboard/mouse row selection")

		type headerRow struct {
			name, val, bytes string
		}
		rows := []headerRow{
			{"Content-Type", "application/json; charset=utf-8", "31 B"},
			{"Cache-Control", "no-store, max-age=0", "19 B"},
			{"X-RateLimit-Remaining", "98", "2 B"},
			{"X-Request-Id", "req_01hf8z9q2k4m", "16 B"},
			{"Vary", "Origin, Accept-Encoding", "23 B"},
		}
		cols := []ui.TableColumn{
			{Title: "Header", Width: 210},
			{Title: "Value", MinWidth: 260},
			{Title: "Size", Width: 84, Align: ui.End},
		}

		yui.Table(c, &a.tableState, cols, len(rows), func(row, col int) {
			r := rows[row]
			switch col {
			case 0:
				ui.Text(c, r.name).SingleLine().Font("monospace").FontSize(12).TextColor(tok.Accent)
			case 1:
				ui.Text(c, r.val).SingleLine().Font("monospace").FontSize(12).TextColor(tok.TextPrimary)
			default:
				ui.Text(c, r.bytes).SingleLine().Font("monospace").FontSize(12).TextColor(tok.TextSecondary)
			}
		}).Height(192)
	})

	// 5. Editable Card-Row Table (Postman Params / Headers)
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Editable Card-Row Table (EditTable)", "Checkable rounded cards with unified resizable column dividers and inline inputs")

		paramCols := []yui.EditColumn{
			{Title: "Key", Width: 170, MinWidth: 100},
			{Title: "Value", Width: 210, MinWidth: 120},
			{Title: "Description", Grow: 1, MinWidth: 120},
		}

		yui.EditTable(c, paramCols, len(a.params),
			func(row int) yui.EditRowMeta {
				idx := row
				return yui.EditRowMeta{
					Key:     a.params[idx].id,
					Enabled: &a.params[idx].enabled,
					OnDelete: func() {
						a.params = append(a.params[:idx], a.params[idx+1:]...)
					},
				}
			},
			func(row, col int) {
				p := &a.params[row]
				switch col {
				case 0:
					yui.InlineInput(c, &p.key).
						Label("Parameter key").
						Placeholder("Key").
						Monospace()
				case 1:
					yui.InlineInput(c, &p.val).
						Label("Parameter value").
						Placeholder("Value").
						Monospace()
				default:
					yui.InlineInput(c, &p.desc).
						Label("Parameter description").
						Placeholder("Description")
				}
			},
		).AddAction("+ Add Parameter", func() {
			a.params = append(a.params, labParam{
				id:      a.nextParamID,
				enabled: true,
			})
			a.nextParamID++
		})
	})
}

func (a *labApp) renderSchedule(c *ui.Context, tok theme.Tokens) {
	firstDay := time.Sunday
	if a.schedFirstMonday {
		firstDay = time.Monday
	}

	markers := make([]yui.CalendarMarker, len(a.schedEvents))
	for i, ev := range a.schedEvents {
		markers[i] = yui.CalendarMarker{Date: ev.Start, Tone: ev.Tone}
	}

	// 1. DatePicker, TimePicker & Month Calendar
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "DatePicker, TimePicker & Calendar", "Sunday week start by default (customizable via FirstWeekday), plus HH:MM time selector and event dot markers")

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(tok.Space.MD).Children(func() {
			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
				yui.DatePicker(c, &a.schedDate).
					FirstWeekday(firstDay).
					Markers(markers).
					Clearable(true).
					Width(176)

				yui.TimePicker(c, &a.schedTime).
					StepMinutes(5).
					Width(120)
			})

			yui.Switch(c, &a.schedFirstMonday).Label("Start week on Monday")
		})

		yui.Divider(c)

		ui.Row(c).FillWidth().Gap(tok.Space.LG).AlignItems(ui.Start).Wrap().Children(func() {
			yui.Calendar(c, &a.schedDate).
				FirstWeekday(firstDay).
				Markers(markers).
				JumpSeq(a.schedJumpSeq)

			ui.Column(c).Grow(1).MinWidth(260).Gap(tok.Space.SM).Children(func() {
				dateStr := "None"
				if !a.schedDate.IsZero() {
					dateStr = a.schedDate.Format("Mon, Jan 2, 2006")
				}
				timeStr := a.schedTime.Format("15:04")

				yui.Alert(c, "Selected Date & Time", fmt.Sprintf("%s · %s (Week starts %s)", dateStr, timeStr, firstDay.String())).
					Tone(yui.ToneAccent).
					FillWidth()

				ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
					if yui.PrimaryButton(c, "+ Add Event at Selected Time").Clicked() {
						base := a.schedDate
						if base.IsZero() {
							base = time.Now()
						}
						start := time.Date(base.Year(), base.Month(), base.Day(), a.schedTime.Hour(), a.schedTime.Minute(), 0, 0, base.Location())
						a.schedEvents = append(a.schedEvents, yui.ScheduleEvent{
							ID:       fmt.Sprintf("ev-%d", a.nextEventID),
							Title:    fmt.Sprintf("Custom Session #%d", a.nextEventID),
							Location: "Added from Lab",
							Start:    start,
							End:      start.Add(time.Hour),
							Tone:     yui.ToneSuccess,
						})
						a.nextEventID++
						yui.ShowToast(c, "Event Added", start.Format("Jan 2 · 15:04"), yui.ToneSuccess)
					}
					if yui.Button(c, "Jump to Today").Clicked() {
						now := time.Now()
						a.schedDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
						a.schedJumpSeq++
					}
				})

				// Live list of events on the selected date so adding an event is immediately visible.
				var dayEvents []yui.ScheduleEvent
				if !a.schedDate.IsZero() {
					sy, sm, sd := a.schedDate.Date()
					for _, ev := range a.schedEvents {
						ey, em, ed := ev.Start.Date()
						if ey == sy && em == sm && ed == sd {
							dayEvents = append(dayEvents, ev)
						}
					}
					sort.Slice(dayEvents, func(i, j int) bool {
						return dayEvents[i].Start.Before(dayEvents[j].Start)
					})
				}

				ui.Column(c).FillWidth().Gap(6).MarginTop(4).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Text(c, "Events on Selected Day").
							SingleLine().
							FontSize(12).
							FontWeight(600).
							TextColor(tok.TextSecondary)
						yui.Badge(c, fmt.Sprintf("%d", len(dayEvents))).Tone(yui.ToneAccent)
					})
					if len(dayEvents) == 0 {
						ui.Text(c, "No events on this date yet.").
							FontSize(12).
							TextColor(tok.TextDisabled)
					} else {
						for _, ev := range dayEvents {
							ui.Row(c).
								FillWidth().
								Padding(6, 10).
								Radius(tok.Radius.Control).
								Background(tok.BgMuted).
								Border(1, tok.BorderSubtle).
								AlignItems(ui.Center).
								Justify(ui.SpaceBetween).
								Gap(8).
								Children(func() {
									ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(1).Children(func() {
										ui.Box(c).Size(6, 6).Radius(3).Shrink(0).Background(tok.Accent)
										ui.Text(c, ev.Title).
											SingleLine().
											FontSize(12).
											FontWeight(500).
											TextColor(tok.TextPrimary)
									})
									ui.Text(c, fmt.Sprintf("%s–%s", ev.Start.Format("15:04"), ev.End.Format("15:04"))).
										SingleLine().
										Font("monospace").
										FontSize(11).
										TextColor(tok.TextSecondary).
										Shrink(0)
								})
						}
					}
				})
			})
		})
	})

	// 2. Schedule (Week Timeline & Agenda)
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Schedule (Week Timeline & Agenda)", "Continuous vertical time grid with overlap lanes, current-time indicator, and day agenda list")

		sched := yui.Schedule(c, &a.schedDate, a.schedEvents).
			FirstWeekday(firstDay).
			HourRange(8, 20).
			Height(440)

		if ev, ok := sched.ClickedEvent(); ok {
			yui.ShowToast(c, ev.Title, fmt.Sprintf("%s–%s · %s", ev.Start.Format("15:04"), ev.End.Format("15:04"), ev.Location), ev.Tone)
		}
	})
}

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

func main() {
	app := newLabApp()
	mygo.App.WhenReady(func() {
		mygo.Theme.SetSource(mygo.ThemeDark)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:             "Yurui — Theme Lab",
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			TitleBarHeight:    36,
			BackgroundColor:   "#141218",
			Width:             960,
			Height:            680,
			MinWidth:          760,
			MinHeight:         520,
			StateKey:          "yurui-lab",
			Content:           ui.View(app.view),
		})
		app.win = win
		win.OnMaximize(func() { win.Invalidate() })
		win.OnUnmaximize(func() { win.Invalidate() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
