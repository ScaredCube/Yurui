package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type labEndpoint struct {
	id     int
	method string
	path   string
}

type labParam struct {
	id      int
	enabled *ui.Signal[bool]
	key     *ui.Signal[string]
	val     *ui.Signal[string]
	desc    *ui.Signal[string]
}

type labApp struct {
	// Global Theme Lab controls
	viewTab      *ui.Signal[int] // 0 = Core, 1 = Forms, 2 = Overlays, 3 = Workbench, 4 = Schedule, 5 = Settings
	modeTab      *ui.Signal[int] // 0 = Dark, 1 = Light
	paletteIndex *ui.Signal[int] // 0 = Lavender, 1 = Sakura, 2 = Monochrome Ink
	contrastTab  *ui.Signal[int] // 0 = Standard, 1 = Medium, 2 = High

	// Gallery interactive state (Core)
	pressCount   *ui.Signal[int]
	galleryTab   *ui.Signal[int]
	fullWidthTab *ui.Signal[int]
	iconTab      *ui.Signal[int]
	swSmall      *ui.Signal[bool]
	swMedium     *ui.Signal[bool]
	swLarge      *ui.Signal[bool]
	textVal      *ui.Signal[string]
	passVal      *ui.Signal[string]
	errVal       *ui.Signal[string]
	amountVal    *ui.Signal[string]
	verifiedVal  *ui.Signal[string]
	inlineQuery  *ui.Signal[string]
	inlineScope  *ui.Signal[int]
	runtimeIdx   *ui.Signal[int]
	densityIdx   *ui.Signal[int]

	// Forms & Feedback interactive state
	cbCore        *ui.Signal[bool]
	cbMotion      *ui.Signal[bool]
	cbA11y        *ui.Signal[bool]
	radioLayout   *ui.Signal[string]
	radioChannel  *ui.Signal[string]
	sliderVolume  *ui.Signal[float64]
	sliderQuality *ui.Signal[float64]
	sliderLocked  *ui.Signal[float64]
	notesVal      *ui.Signal[string]
	notesErrVal   *ui.Signal[string]
	alertSyncMsg  *ui.Signal[string]

	// Settings Benchmark state
	highContrast       *ui.Signal[bool]
	compactBar         *ui.Signal[bool]
	autoSave           *ui.Signal[bool]
	showValidationHint *ui.Signal[bool]
	editorFontSize     *ui.Signal[float64]
	displayName        *ui.Signal[string]
	projectRoot        *ui.Signal[string]
	shellIdx           *ui.Signal[int]
	statusMessage      *ui.Signal[string]
	confirmClearOpen   *ui.Signal[bool]

	// Window & system appearance sync
	win         *mygo.Window
	winRef      *windowRef
	maximized   *ui.Signal[bool]
	themeSynced bool
	lastDark    bool
	lastBgHex   string

	// Workbench showcase state
	codeJSON        *ui.Signal[string]
	codePreviewLang *ui.Signal[int]
	methodIdx       *ui.Signal[int]
	urlInput        *ui.Signal[string]
	pinActive       *ui.Signal[bool]
	splitWidth      *ui.Signal[float32]
	endpoints       *ui.Signal[[]labEndpoint]
	nextEpID        int
	selectedEpID    *ui.Signal[int]
	tableSel        *ui.Signal[string]
	params          *ui.Signal[[]labParam]
	nextParamID     int

	// Schedule & Date/Time showcase state
	schedDate        *ui.Signal[time.Time]
	schedTime        *ui.Signal[time.Time]
	schedFirstMonday *ui.Signal[bool]
	schedEvents      *ui.Signal[[]yui.ScheduleEvent]
	nextEventID      int
	editEventOpen    *ui.Signal[bool]
	editEventID      string
	editEventTitle   *ui.Signal[string]
	editEventLoc     *ui.Signal[string]
	editEventTime    *ui.Signal[time.Time]

	// Overlays & Disclosure interactive state
	progressVal   *ui.Signal[float64]
	btnLoading    *ui.Signal[bool]
	demoModalOpen *ui.Signal[bool]
	demoModalName *ui.Signal[string]
	popoverOpen   *ui.Signal[bool]
	popAutoSync   *ui.Signal[bool]
	popOpacity    *ui.Signal[float64]
	diagOpen      *ui.Signal[bool]
	accSec1       *ui.Signal[bool]
	accSec2       *ui.Signal[bool]
	accSec3       *ui.Signal[bool]
}

type windowRef struct {
	win *mygo.Window
}

func (w *windowRef) Minimize() {
	if w != nil && w.win != nil {
		w.win.Minimize()
	}
}

func (w *windowRef) ToggleMaximize() {
	if w != nil && w.win != nil {
		w.win.ToggleMaximize()
	}
}

func (w *windowRef) IsMaximized() bool {
	if w != nil && w.win != nil {
		return w.win.IsMaximized()
	}
	return false
}

func (w *windowRef) Close() {
	if w != nil && w.win != nil {
		w.win.Close()
	}
}

func newLabParam(id int, enabled bool, key, val, desc string) labParam {
	return labParam{
		id:      id,
		enabled: ui.NewSignal(enabled),
		key:     ui.NewSignal(key),
		val:     ui.NewSignal(val),
		desc:    ui.NewSignal(desc),
	}
}

func newLabApp() *labApp {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return &labApp{
		viewTab:      ui.NewSignal(0),
		modeTab:      ui.NewSignal(0),
		paletteIndex: ui.NewSignal(0),
		contrastTab:  ui.NewSignal(0),

		pressCount:   ui.NewSignal(0),
		galleryTab:   ui.NewSignal(0),
		fullWidthTab: ui.NewSignal(0),
		iconTab:      ui.NewSignal(0),
		swSmall:      ui.NewSignal(false),
		swMedium:     ui.NewSignal(true),
		swLarge:      ui.NewSignal(false),
		textVal:      ui.NewSignal(""),
		passVal:      ui.NewSignal(""),
		errVal:       ui.NewSignal("invalid-token"),
		amountVal:    ui.NewSignal("0.00"),
		verifiedVal:  ui.NewSignal("scc.moe"),
		inlineQuery:  ui.NewSignal(""),
		inlineScope:  ui.NewSignal(0),
		runtimeIdx:   ui.NewSignal(0),
		densityIdx:   ui.NewSignal(1),

		cbCore:        ui.NewSignal(true),
		cbMotion:      ui.NewSignal(true),
		cbA11y:        ui.NewSignal(false),
		radioLayout:   ui.NewSignal("comfortable"),
		radioChannel:  ui.NewSignal("stable"),
		sliderVolume:  ui.NewSignal(64.0),
		sliderQuality: ui.NewSignal(60.0),
		sliderLocked:  ui.NewSignal(35.0),
		notesVal:      ui.NewSignal("Smooth spring physics with 100% opaque surfaces."),
		notesErrVal:   ui.NewSignal("Too short"),
		alertSyncMsg:  ui.NewSignal(""),

		highContrast:       ui.NewSignal(false),
		compactBar:         ui.NewSignal(false),
		autoSave:           ui.NewSignal(true),
		showValidationHint: ui.NewSignal(true),
		editorFontSize:     ui.NewSignal(13.0),
		displayName:        ui.NewSignal("Tomori Takamatsu"),
		projectRoot:        ui.NewSignal(`e:\VIBE\mygo_ui`),
		shellIdx:           ui.NewSignal(0),
		statusMessage:      ui.NewSignal(""),
		confirmClearOpen:   ui.NewSignal(false),

		maximized: ui.NewSignal(false),

		codeJSON: ui.NewSignal(`{
  "service": "mygo-desktop-api",
  "version": "1.2.0",
  "features": {
    "opaqueSurfaces": true,
    "springPhysics": true,
    "maxConcurrency": 8
  },
  "tags": ["native", "gpu", "postman-ready"],
  "retryDelayMs": null
}`),
		codePreviewLang: ui.NewSignal(0),
		methodIdx:       ui.NewSignal(0),
		urlInput:        ui.NewSignal("https://api.mygo.dev/v1/workspaces"),
		pinActive:       ui.NewSignal(false),
		splitWidth:      ui.NewSignal(float32(220)),
		endpoints: ui.NewSignalFunc([]labEndpoint{
			{id: 1, method: "GET", path: "/api/users"},
			{id: 2, method: "POST", path: "/api/echo"},
			{id: 3, method: "DELETE", path: "/api/cache"},
		}, nil),
		nextEpID:     4,
		selectedEpID: ui.NewSignal(1),
		tableSel:     ui.NewSignal(""),
		params: ui.NewSignalFunc([]labParam{
			newLabParam(1, true, "page", "1", "Page index (1-based)"),
			newLabParam(2, true, "limit", "25", "Max rows per response"),
			newLabParam(3, false, "include_meta", "true", "Optional debug timing block"),
		}, nil),
		nextParamID: 4,

		schedDate:        ui.NewSignal(today),
		schedTime:        ui.NewSignal(today.Add(14*time.Hour + 30*time.Minute)),
		schedFirstMonday: ui.NewSignal(false),
		schedEvents: ui.NewSignalFunc([]yui.ScheduleEvent{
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
		}, nil),
		nextEventID:    6,
		editEventOpen:  ui.NewSignal(false),
		editEventTitle: ui.NewSignal(""),
		editEventLoc:   ui.NewSignal(""),
		editEventTime:  ui.NewSignal(time.Time{}),

		progressVal:   ui.NewSignal(0.55),
		btnLoading:    ui.NewSignal(false),
		demoModalOpen: ui.NewSignal(false),
		demoModalName: ui.NewSignal("Studio Preset"),
		popoverOpen:   ui.NewSignal(false),
		popAutoSync:   ui.NewSignal(true),
		popOpacity:    ui.NewSignal(80.0),
		diagOpen:      ui.NewSignal(false),
		accSec1:       ui.NewSignal(true),
		accSec2:       ui.NewSignal(false),
		accSec3:       ui.NewSignal(false),
	}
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
	switch a.contrastTab.Get() {
	case 1:
		return theme.ContrastMedium
	case 2:
		return theme.ContrastHigh
	default:
		return theme.ContrastStandard
	}
}

func (a *labApp) computeTokens() theme.Tokens {
	dark := a.modeTab.Get() == 0
	contrast := a.currentContrast()
	presets := theme.AllPresets()
	preset := theme.PresetLavender
	idx := a.paletteIndex.Get()
	if idx >= 0 && idx < len(presets) {
		preset = presets[idx]
	}

	tok := theme.Build(preset, dark, contrast)
	if a.highContrast.Get() {
		tok.BorderSubtle = tok.BorderStrong
		if tok.IsDark {
			tok.BorderStrong = s.RGBA(255, 255, 255, 0.28)
		} else {
			tok.BorderStrong = s.RGBA(28, 25, 23, 0.30)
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
	if !a.themeSynced || a.lastBgHex != bgHex {
		a.lastBgHex = bgHex
		_ = a.win.SetBackgroundColor(bgHex)
	}
	a.themeSynced = true
}
