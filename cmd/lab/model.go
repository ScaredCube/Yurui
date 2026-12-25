package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/internal/demofonts"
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
	// Navigation & Appearance
	activePageID *ui.Signal[string]
	navSearch    *ui.Signal[string]
	sidebarMode  *ui.Signal[yui.SidebarMode]
	sidebarWidth *ui.Signal[float32]
	modeTab      *ui.Signal[int] // 0 = Dark, 1 = Light
	paletteIndex *ui.Signal[int] // 0 = Lavender, 1 = Sakura, 2 = Monochrome Ink
	contrastTab  *ui.Signal[int] // 0 = Standard, 1 = Medium, 2 = High
	highContrast *ui.Signal[bool]
	themePopOpen *ui.Signal[bool]

	// Buttons & Tabs
	pressCount   *ui.Signal[int]
	btnActive    *ui.Signal[bool]
	togBold      *ui.Signal[bool]
	togItalic    *ui.Signal[bool]
	togUnderline *ui.Signal[bool]
	togAlign     *ui.Signal[bool]
	galleryTab   *ui.Signal[int]
	fullWidthTab *ui.Signal[int]
	iconTab      *ui.Signal[int]
	pageNum      *ui.Signal[int]
	stepIdx      *ui.Signal[int]

	// P0 New Components
	cmdPaletteOpen *ui.Signal[bool]
	pickedColor    *ui.Signal[s.Color]
	droppedFiles   *ui.Signal[[]string]
	skelAnimated   *ui.Signal[bool]

	// Inputs & Selection
	textVal     *ui.Signal[string]
	passVal     *ui.Signal[string]
	errVal      *ui.Signal[string]
	amountVal   *ui.Signal[string]
	verifiedVal *ui.Signal[string]
	inlineQuery *ui.Signal[string]
	inlineScope *ui.Signal[int]
	methodIdx   *ui.Signal[int]
	urlInput    *ui.Signal[string]
	notesVal     *ui.Signal[string]
	notesErrVal  *ui.Signal[string]
	totp4Val     *ui.Signal[string]
	totp6Val     *ui.Signal[string]
	totp6Masked  *ui.Signal[bool]
	totp6Invalid *ui.Signal[bool]
	searchDemo   *ui.Signal[string]
	searchBusy   *ui.Signal[bool]
	numPort      *ui.Signal[float64]
	numRetries   *ui.Signal[float64]
	numScale     *ui.Signal[float64]
	ratingInt    *ui.Signal[int]
	ratingHalf   *ui.Signal[float64]
	displayTags  *ui.Signal[[]string]
	inputTags    *ui.Signal[[]string]
	comboVal     *ui.Signal[string]
	comboCustom  *ui.Signal[string]
	comboTZ      *ui.Signal[string]
	tzIdx        *ui.Signal[int]

	swSmall      *ui.Signal[bool]
	swMedium     *ui.Signal[bool]
	swLarge      *ui.Signal[bool]
	cbCore       *ui.Signal[bool]
	cbMotion     *ui.Signal[bool]
	cbA11y       *ui.Signal[bool]
	radioLayout  *ui.Signal[string]
	radioChannel *ui.Signal[string]
	runtimeIdx   *ui.Signal[int]
	densityIdx   *ui.Signal[int]

	// Sliders
	sliderVolume  *ui.Signal[float64]
	sliderQuality *ui.Signal[float64]
	sliderLocked  *ui.Signal[float64]

	// Overlays, Feedback & Disclosure
	progressVal   *ui.Signal[float64]
	btnLoading    *ui.Signal[bool]
	demoModalOpen *ui.Signal[bool]
	demoModalName *ui.Signal[string]
	popoverOpen   *ui.Signal[bool]
	popAutoSync   *ui.Signal[bool]
	popOpacity    *ui.Signal[float64]
	popConfirm1   *ui.Signal[bool]
	popConfirm2   *ui.Signal[bool]
	confirmDlgOp  *ui.Signal[bool]
	diagOpen      *ui.Signal[bool]
	accSec1       *ui.Signal[bool]
	accSec2       *ui.Signal[bool]
	accSec3       *ui.Signal[bool]
	alertSyncMsg  *ui.Signal[string]

	// Layout & Containers
	demoSidebarMode      *ui.Signal[yui.SidebarMode]
	demoSidebarModeTab   *ui.Signal[int]
	demoSidebarSideTab   *ui.Signal[int]
	demoSidebarResizable *ui.Signal[bool]
	demoSidebarWidth     *ui.Signal[float32]
	demoSidebarSelected  *ui.Signal[string]
	demoSecMain          *ui.Signal[bool]
	demoSecTools         *ui.Signal[bool]
	demoSplitCollapsed   *ui.Signal[bool]
	demoSplitWidth       *ui.Signal[float32]
	demoShellNavOpen     *ui.Signal[bool]
	demoInspectorOpen    *ui.Signal[bool]
	demoDrawerLeftOpen   *ui.Signal[bool]
	demoDrawerRightOpen  *ui.Signal[bool]
	demoDrawerBottomOpen *ui.Signal[bool]

	// Split, ContextMenu, Tables & Code
	pinActive       *ui.Signal[bool]
	splitWidth      *ui.Signal[float32]
	endpoints       *ui.Signal[[]labEndpoint]
	nextEpID        int
	selectedEpID    *ui.Signal[int]
	tableSel        *ui.Signal[string]
	params          *ui.Signal[[]labParam]
	nextParamID     int
	codeJSON        *ui.Signal[string]
	codePreviewLang *ui.Signal[int]
	treeExpanded    *ui.Set[string]
	treeSelected    *ui.Signal[string]
	treeShowLines   *ui.Signal[bool]

	// Schedule & Date/Time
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

	// Window & system appearance sync
	win         *mygo.Window
	winRef      *windowRef
	maximized   *ui.Signal[bool]
	themeSynced bool
	lastDark    bool
	lastBgHex   string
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
		activePageID: ui.NewSignal("overview"),
		navSearch:    ui.NewSignal(""),
		sidebarMode:  ui.NewSignal(yui.SidebarExpanded),
		sidebarWidth: ui.NewSignal(float32(224)),
		modeTab:      ui.NewSignal(0),
		paletteIndex: ui.NewSignal(0),
		contrastTab:  ui.NewSignal(0),
		highContrast: ui.NewSignal(false),
		themePopOpen: ui.NewSignal(false),

		pressCount:   ui.NewSignal(0),
		btnActive:    ui.NewSignal(true),
		togBold:      ui.NewSignal(true),
		togItalic:    ui.NewSignal(false),
		togUnderline: ui.NewSignal(false),
		togAlign:     ui.NewSignal(false),
		galleryTab:   ui.NewSignal(0),
		fullWidthTab: ui.NewSignal(0),
		iconTab:      ui.NewSignal(0),
		pageNum:      ui.NewSignal(3),
		stepIdx:      ui.NewSignal(1),

		cmdPaletteOpen: ui.NewSignal(false),
		pickedColor:    ui.NewSignal(s.Hex("#7C6AF2")),
		droppedFiles:   ui.NewSignalFunc([]string{"design-tokens.json", "preview.png"}, nil),
		skelAnimated:   ui.NewSignal(true),

		textVal:      ui.NewSignal(""),
		passVal:      ui.NewSignal("yurui-secret-99"),
		errVal:       ui.NewSignal("invalid-token"),
		amountVal:    ui.NewSignal("0.00"),
		verifiedVal:  ui.NewSignal("scc.moe"),
		inlineQuery:  ui.NewSignal(""),
		inlineScope:  ui.NewSignal(0),
		methodIdx:    ui.NewSignal(0),
		urlInput:     ui.NewSignal("https://api.mygo.dev/v1/workspaces"),
		notesVal:     ui.NewSignal("Smooth spring physics with 100% opaque surfaces."),
		notesErrVal:  ui.NewSignal("Too short"),
		totp4Val:     ui.NewSignal(""),
		totp6Val:     ui.NewSignal(""),
		totp6Masked:  ui.NewSignal(false),
		totp6Invalid: ui.NewSignal(false),
		searchDemo:   ui.NewSignal(""),
		searchBusy:   ui.NewSignal(false),
		numPort:      ui.NewSignal(8080.0),
		numRetries:   ui.NewSignal(3.0),
		numScale:     ui.NewSignal(1.5),
		ratingInt:    ui.NewSignal(4),
		ratingHalf:   ui.NewSignal(3.5),
		displayTags:  ui.NewSignalFunc([]string{"Go", "MyGo", "Yurui", "GPU", "Spring", "Opaque", "Desktop"}, nil),
		inputTags:    ui.NewSignalFunc([]string{"design-system", "v0.5"}, nil),
		comboVal:     ui.NewSignal("Lavender"),
		comboCustom:  ui.NewSignal("Direct3D 11"),
		comboTZ:      ui.NewSignal("Asia/Shanghai"),
		tzIdx:        ui.NewSignal(17),

		swSmall:      ui.NewSignal(false),
		swMedium:     ui.NewSignal(true),
		swLarge:      ui.NewSignal(false),
		cbCore:       ui.NewSignal(true),
		cbMotion:     ui.NewSignal(true),
		cbA11y:       ui.NewSignal(false),
		radioLayout:  ui.NewSignal("comfortable"),
		radioChannel: ui.NewSignal("stable"),
		runtimeIdx:   ui.NewSignal(0),
		densityIdx:   ui.NewSignal(1),

		sliderVolume:  ui.NewSignal(64.0),
		sliderQuality: ui.NewSignal(60.0),
		sliderLocked:  ui.NewSignal(35.0),

		progressVal:   ui.NewSignal(0.55),
		btnLoading:    ui.NewSignal(false),
		demoModalOpen: ui.NewSignal(false),
		demoModalName: ui.NewSignal("Studio Preset"),
		popoverOpen:   ui.NewSignal(false),
		popAutoSync:   ui.NewSignal(true),
		popOpacity:    ui.NewSignal(80.0),
		popConfirm1:   ui.NewSignal(false),
		popConfirm2:   ui.NewSignal(false),
		confirmDlgOp:  ui.NewSignal(false),
		diagOpen:      ui.NewSignal(false),
		accSec1:       ui.NewSignal(true),
		accSec2:       ui.NewSignal(false),
		accSec3:       ui.NewSignal(false),
		alertSyncMsg:  ui.NewSignal(""),

		demoSidebarMode:      ui.NewSignal(yui.SidebarExpanded),
		demoSidebarModeTab:   ui.NewSignal(0),
		demoSidebarSideTab:   ui.NewSignal(0),
		demoSidebarResizable: ui.NewSignal(true),
		demoSidebarWidth:     ui.NewSignal(float32(216)),
		demoSidebarSelected:  ui.NewSignal("overview"),
		demoSecMain:          ui.NewSignal(true),
		demoSecTools:         ui.NewSignal(true),
		demoSplitCollapsed:   ui.NewSignal(false),
		demoSplitWidth:       ui.NewSignal(float32(200)),
		demoShellNavOpen:     ui.NewSignal(true),
		demoInspectorOpen:    ui.NewSignal(true),
		demoDrawerLeftOpen:   ui.NewSignal(false),
		demoDrawerRightOpen:  ui.NewSignal(false),
		demoDrawerBottomOpen: ui.NewSignal(false),

		pinActive:  ui.NewSignal(false),
		splitWidth: ui.NewSignal(float32(220)),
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
		treeExpanded:    ui.NewSet("yurui", "yui", "cmd"),
		treeSelected:    ui.NewSignal("tree.go"),
		treeShowLines:   ui.NewSignal(true),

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

		maximized: ui.NewSignal(false),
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

	tok := theme.Build(preset, dark, contrast).WithFonts(theme.FontScale{
		Display: demofonts.DisplayFamily,
	})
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
