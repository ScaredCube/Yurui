package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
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
	iconTab      int
	swSmall      bool
	swMedium     bool
	swLarge      bool
	textVal      string
	passVal      string
	errVal       string
	amountVal    string
	verifiedVal  string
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
	tokValid    bool
	tokPalIdx   int
	tokModeTab  int
	tokContrast int
	tokHighCon  bool
	cachedTok   theme.Tokens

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
	schedPrevDateKey int
	schedDayDir      float32
	editEventOpen    bool
	editEventID      string
	editEventTitle   string
	editEventLoc     string
	editEventTime    time.Time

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
		amountVal:          "0.00",
		verifiedVal:        "scc.moe",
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
	if a.tokValid &&
		a.tokPalIdx == a.paletteIndex &&
		a.tokModeTab == a.modeTab &&
		a.tokContrast == a.contrastTab &&
		a.tokHighCon == a.highContrast {
		return a.cachedTok
	}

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
	a.cachedTok = tok
	a.tokPalIdx = a.paletteIndex
	a.tokModeTab = a.modeTab
	a.tokContrast = a.contrastTab
	a.tokHighCon = a.highContrast
	a.tokValid = true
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
