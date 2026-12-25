package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/internal/demofonts"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type demoEndpoint struct {
	id     int
	method string
	path   string
}

type demoParam struct {
	id      int
	enabled *ui.Signal[bool]
	key     *ui.Signal[string]
	val     *ui.Signal[string]
	desc    *ui.Signal[string]
}

type todoItem struct {
	id      int
	title   string
	done    *ui.Signal[bool]
	today   *ui.Signal[bool]
	starred *ui.Signal[bool]
}

func newTodoItem(id int, title string, done, today, starred bool) todoItem {
	return todoItem{
		id:      id,
		title:   title,
		done:    ui.NewSignal(done),
		today:   ui.NewSignal(today),
		starred: ui.NewSignal(starred),
	}
}

type demoApp struct {
	storyID     *ui.Signal[string]
	darkMode    *ui.Signal[bool]
	preset      *ui.Signal[theme.Preset]
	contrast    *ui.Signal[theme.ContrastLevel]
	tokSig      ui.Reader[theme.Tokens]
	onThemeSync func(theme.Tokens)

	// Hero Todo List
	todoInput    *ui.Signal[string]
	todoFilter   *ui.Signal[int]
	todoList     *ui.Signal[string]
	todoSideMode *ui.Signal[yui.SidebarMode]
	todoItems    *ui.Signal[[]todoItem]
	nextTodoID   int

	// Controls & Actions
	pressCount *ui.Signal[int]
	btnLoading *ui.Signal[bool]
	pinActive  *ui.Signal[bool]
	heroSwitch *ui.Signal[bool]
	heroTab    *ui.Signal[int]
	heroSlider *ui.Signal[float64]
	heroPass   *ui.Signal[string]

	// Inputs & Selection
	textVal      *ui.Signal[string]
	passVal      *ui.Signal[string]
	errVal       *ui.Signal[string]
	amountVal    *ui.Signal[string]
	verifiedVal  *ui.Signal[string]
	inlineQuery  *ui.Signal[string]
	inlineScope  *ui.Signal[int]
	methodIdx    *ui.Signal[int]
	urlInput     *ui.Signal[string]
	notesVal     *ui.Signal[string]
	notesErrVal  *ui.Signal[string]
	totp4Val     *ui.Signal[string]
	totp6Val     *ui.Signal[string]
	totp6Masked  *ui.Signal[bool]
	totp6Invalid *ui.Signal[bool]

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
	tzIdx        *ui.Signal[int]
	comboTZ      *ui.Signal[string]

	sliderVolume  *ui.Signal[float64]
	sliderQuality *ui.Signal[float64]
	sliderLocked  *ui.Signal[float64]

	// Tabs, Disclosure, Sidebar & Layout
	galleryTab           *ui.Signal[int]
	fullWidthTab         *ui.Signal[int]
	iconTab              *ui.Signal[int]
	diagOpen             *ui.Signal[bool]
	accSec1              *ui.Signal[bool]
	accSec2              *ui.Signal[bool]
	accSec3              *ui.Signal[bool]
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
	splitWidth           *ui.Signal[float32]
	endpoints            *ui.Signal[[]demoEndpoint]
	nextEpID             int
	selectedEpID         *ui.Signal[int]

	// Overlays & Feedback
	demoModalOpen        *ui.Signal[bool]
	demoModalName        *ui.Signal[string]
	demoDrawerLeftOpen   *ui.Signal[bool]
	demoDrawerRightOpen  *ui.Signal[bool]
	demoDrawerBottomOpen *ui.Signal[bool]
	popoverOpen          *ui.Signal[bool]
	popAutoSync          *ui.Signal[bool]
	popOpacity           *ui.Signal[float64]
	progressVal          *ui.Signal[float64]
	alertSyncMsg         *ui.Signal[string]

	// Data & Code
	tableSel        *ui.Signal[string]
	params          *ui.Signal[[]demoParam]
	nextParamID     int
	codeJSON        *ui.Signal[string]
	codePreviewLang *ui.Signal[int]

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

	// Full Lab navigation & theme controls
	labPageID    *ui.Signal[string]
	labNavSearch *ui.Signal[string]
	labSideMode  *ui.Signal[yui.SidebarMode]
	labSideWidth *ui.Signal[float32]
	labThemePop  *ui.Signal[bool]
	labModeTab   *ui.Signal[int]
	labPresetIdx *ui.Signal[int]
	labContrast  *ui.Signal[int]
	labStrongBdr *ui.Signal[bool]
}

func newDemoParam(id int, enabled bool, key, val, desc string) demoParam {
	return demoParam{
		id:      id,
		enabled: ui.NewSignal(enabled),
		key:     ui.NewSignal(key),
		val:     ui.NewSignal(val),
		desc:    ui.NewSignal(desc),
	}
}

func parsePreset(v string) theme.Preset {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "sakura":
		return theme.PresetSakura
	case "ink", "monochrome", "monochrome-ink":
		return theme.PresetInk
	default:
		return theme.PresetLavender
	}
}

func parseContrast(v string) theme.ContrastLevel {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "medium", "med":
		return theme.ContrastMedium
	case "high":
		return theme.ContrastHigh
	default:
		return theme.ContrastStandard
	}
}

func parseDarkMode(v string) bool {
	return strings.ToLower(strings.TrimSpace(v)) != "light"
}

func allStoryIDs() []string {
	return []string{
		// Homepage feature stages
		"home-hero",
		"home-controls",
		"home-inputs",
		"home-layout",
		"home-data",
		"home-schedule",

		// Chapter 1: Actions & Badges
		"button",
		"icon-button",
		"split-copy-hold",
		"toggle",
		"badge",
		"tags",
		"kbd",

		// Chapter 2: Inputs & Selection
		"input",
		"search-number",
		"password-totp",
		"textarea",
		"dropzone",
		"switch-checkbox",
		"radio-dropdown",
		"combobox",
		"color-picker",
		"slider",
		"rating",

		// Chapter 3: Navigation & Layout
		"tabs",
		"pagination-stepper",
		"collapsible-accordion",
		"sidebar",
		"app-shell",
		"split",
		"card-chrome",

		// Chapter 4: Overlays & Feedback
		"dialog",
		"command-palette",
		"drawer",
		"popover-tooltip",
		"popconfirm",
		"context-menu",
		"alert-toast",
		"progress-spinner-empty",
		"skeleton-ring",

		// Chapter 5: Data, Code & Time
		"avatar",
		"table",
		"edit-table",
		"tree-breadcrumb",
		"code-editor",
		"calendar-pickers",
		"schedule",

		// Fullscreen Lab
		"full-lab",
	}
}

func newDemoApp(story string, dark bool, preset theme.Preset, contrast theme.ContrastLevel) *demoApp {
	if strings.TrimSpace(story) == "" {
		story = "home-hero"
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	modeTab := 0
	if !dark {
		modeTab = 1
	}

	return &demoApp{
		storyID:  ui.NewSignal(story),
		darkMode: ui.NewSignal(dark),
		preset:   ui.NewSignal(preset),
		contrast: ui.NewSignal(contrast),

		todoInput:    ui.NewSignal(""),
		todoFilter:   ui.NewSignal(0),
		todoList:     ui.NewSignal("inbox"),
		todoSideMode: ui.NewSignal(yui.SidebarExpanded),
		todoItems: ui.NewSignalFunc([]todoItem{
			newTodoItem(1, "Configure Lavender theme tokens", true, true, false),
			newTodoItem(2, "Wire spring transitions to task list", false, true, true),
			newTodoItem(3, "Add collapsible sidebar navigation", false, true, false),
			newTodoItem(4, "Ship WebGL2 interactive preview", false, false, true),
		}, nil),
		nextTodoID: 5,

		pressCount: ui.NewSignal(0),
		btnLoading: ui.NewSignal(false),
		pinActive:  ui.NewSignal(false),
		heroSwitch: ui.NewSignal(true),
		heroTab:    ui.NewSignal(0),
		heroSlider: ui.NewSignal(68.0),
		heroPass:   ui.NewSignal("yurui-token-123"),

		textVal:      ui.NewSignal(""),
		passVal:      ui.NewSignal("yurui-secret-xxx"),
		errVal:       ui.NewSignal("invalid-token"),
		amountVal:    ui.NewSignal("0.00"),
		verifiedVal:  ui.NewSignal("yurui.scc.moe"),
		inlineQuery:  ui.NewSignal(""),
		inlineScope:  ui.NewSignal(0),
		methodIdx:    ui.NewSignal(0),
		urlInput:     ui.NewSignal("https://yurui.scc.moe/llms.txt"),
		notesVal:     ui.NewSignal("Smooth spring physics with 100% opaque surfaces."),
		notesErrVal:  ui.NewSignal("Too short"),
		totp4Val:     ui.NewSignal(""),
		totp6Val:     ui.NewSignal(""),
		totp6Masked:  ui.NewSignal(false),
		totp6Invalid: ui.NewSignal(false),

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
		tzIdx:        ui.NewSignal(17),
		comboTZ:      ui.NewSignal("Asia/Shanghai"),

		sliderVolume:  ui.NewSignal(64.0),
		sliderQuality: ui.NewSignal(60.0),
		sliderLocked:  ui.NewSignal(35.0),

		galleryTab:           ui.NewSignal(0),
		fullWidthTab:         ui.NewSignal(0),
		iconTab:              ui.NewSignal(0),
		diagOpen:             ui.NewSignal(false),
		accSec1:              ui.NewSignal(true),
		accSec2:              ui.NewSignal(false),
		accSec3:              ui.NewSignal(false),
		demoSidebarMode:      ui.NewSignal(yui.SidebarExpanded),
		demoSidebarModeTab:   ui.NewSignal(0),
		demoSidebarSideTab:   ui.NewSignal(0),
		demoSidebarResizable: ui.NewSignal(true),
		demoSidebarWidth:     ui.NewSignal(float32(200)),
		demoSidebarSelected:  ui.NewSignal("overview"),
		demoSecMain:          ui.NewSignal(true),
		demoSecTools:         ui.NewSignal(true),
		demoSplitCollapsed:   ui.NewSignal(false),
		demoSplitWidth:       ui.NewSignal(float32(256)),
		demoShellNavOpen:     ui.NewSignal(true),
		demoInspectorOpen:    ui.NewSignal(true),
		splitWidth:           ui.NewSignal(float32(220)),
		endpoints: ui.NewSignalFunc([]demoEndpoint{
			{id: 1, method: "GET", path: "/api/users"},
			{id: 2, method: "POST", path: "/api/echo"},
			{id: 3, method: "DELETE", path: "/api/cache"},
		}, nil),
		nextEpID:     4,
		selectedEpID: ui.NewSignal(1),

		demoModalOpen:        ui.NewSignal(false),
		demoModalName:        ui.NewSignal("Studio Preset"),
		demoDrawerLeftOpen:   ui.NewSignal(false),
		demoDrawerRightOpen:  ui.NewSignal(false),
		demoDrawerBottomOpen: ui.NewSignal(false),
		popoverOpen:          ui.NewSignal(false),
		popAutoSync:          ui.NewSignal(true),
		popOpacity:           ui.NewSignal(80.0),
		progressVal:          ui.NewSignal(0.55),
		alertSyncMsg:         ui.NewSignal(""),

		tableSel: ui.NewSignal(""),
		params: ui.NewSignalFunc([]demoParam{
			newDemoParam(1, true, "page", "1", "Page index (1-based)"),
			newDemoParam(2, true, "limit", "25", "Max rows per response"),
			newDemoParam(3, false, "include_meta", "true", "Optional debug timing block"),
		}, nil),
		nextParamID: 4,
		codeJSON: ui.NewSignal(`{
  "service": "yurui-native-ui",
  "version": "0.4.2",
  "features": {
    "opaqueSurfaces": true,
    "springPhysics": true,
    "webgl2Canvas": true
  },
  "presets": ["Lavender", "Sakura", "Monochrome Ink"]
}`),
		codePreviewLang: ui.NewSignal(0),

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
				Location: "Studio",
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
				Title:    "GPU Shader Pass",
				Location: "WebGL2",
				Start:    today.AddDate(0, 0, 1).Add(14 * time.Hour),
				End:      today.AddDate(0, 0, 1).Add(16*time.Hour + 30*time.Minute),
				Tone:     yui.ToneAccent,
			},
		}, nil),
		nextEventID:    5,
		editEventOpen:  ui.NewSignal(false),
		editEventTitle: ui.NewSignal(""),
		editEventLoc:   ui.NewSignal(""),
		editEventTime:  ui.NewSignal(time.Time{}),

		labPageID:    ui.NewSignal("overview"),
		labNavSearch: ui.NewSignal(""),
		labSideMode:  ui.NewSignal(yui.SidebarExpanded),
		labSideWidth: ui.NewSignal(float32(220)),
		labThemePop:  ui.NewSignal(false),
		labModeTab:   ui.NewSignal(modeTab),
		labPresetIdx: ui.NewSignal(int(preset)),
		labContrast:  ui.NewSignal(int(contrast)),
		labStrongBdr: ui.NewSignal(false),
	}
}

func (a *demoApp) applyThemeParams(mode, preset, contrast string) {
	dark := parseDarkMode(mode)
	p := parsePreset(preset)
	c := parseContrast(contrast)

	a.darkMode.Set(dark)
	a.preset.Set(p)
	a.contrast.Set(c)

	if dark {
		a.labModeTab.Set(0)
	} else {
		a.labModeTab.Set(1)
	}
	a.labPresetIdx.Set(int(p))
	a.labContrast.Set(int(c))
}

func (a *demoApp) computeTokens() theme.Tokens {
	tok := theme.Build(a.preset.Get(), a.darkMode.Get(), a.contrast.Get()).WithFonts(theme.FontScale{
		Display: demofonts.DisplayFamily,
	})
	if a.labStrongBdr.Get() {
		tok.BorderSubtle = tok.BorderStrong
		if tok.IsDark {
			tok.BorderStrong = s.RGBA(255, 255, 255, 0.28)
		} else {
			tok.BorderStrong = s.RGBA(28, 25, 23, 0.30)
		}
	}
	return tok
}

func (a *demoApp) bgHex(tok theme.Tokens) string {
	return fmt.Sprintf("#%02X%02X%02X", tok.BgCanvas.R, tok.BgCanvas.G, tok.BgCanvas.B)
}

func (a *demoApp) view() {
	tokensMemo := ui.NewMemo(func() theme.Tokens { return a.computeTokens() })
	initTok := tokensMemo.Peek()
	theme.Apply(initTok)
	a.tokSig = theme.Signal()
	if a.onThemeSync != nil {
		a.onThemeSync(initTok)
	}
	ui.Watch(tokensMemo.Get, func(tok, _ theme.Tokens) {
		theme.Apply(tok)
		if a.onThemeSync != nil {
			a.onThemeSync(tok)
		}
	})

	ui.Box().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			return s.Background(a.tokSig.Get().BgCanvas)
		}),
	).Children(func() {
		ui.DynamicOn(a.storyID.Get, func(id string) {
			a.renderStory(id)
		})
	})

	a.renderSharedModals()
	yui.ToastViewport()
}

func (a *demoApp) renderStory(id string) {
	switch id {
	// Homepage stages
	case "home-hero":
		a.renderHomeHero()
	case "home-controls":
		a.renderHomeControls()
	case "home-inputs":
		a.renderHomeInputs()
	case "home-layout":
		a.renderHomeLayout()
	case "home-data":
		a.renderHomeData()
	case "home-schedule":
		a.renderHomeSchedule()

	// Chapter 1: Actions & Badges
	case "button":
		a.renderStoryScroll(a.storyButton)
	case "icon-button":
		a.renderStoryScroll(a.storyIconButton)
	case "split-copy-hold":
		a.renderStoryScroll(a.storySplitCopyHold)
	case "toggle":
		a.renderStoryScroll(a.storyToggle)
	case "badge":
		a.renderStoryScroll(a.storyBadge)
	case "tags":
		a.renderStoryScroll(a.storyTags)
	case "kbd":
		a.renderStoryScroll(a.storyKbd)

	// Chapter 2: Inputs & Selection
	case "input":
		a.renderStoryScroll(a.storyInput)
	case "search-number":
		a.renderStoryScroll(a.storySearchNumber)
	case "password-totp":
		a.renderStoryScroll(a.storyPasswordTOTP)
	case "textarea":
		a.renderStoryScroll(a.storyTextArea)
	case "dropzone":
		a.renderStoryScroll(a.storyDropZone)
	case "switch-checkbox":
		a.renderStoryScroll(a.storySwitchCheckbox)
	case "radio-dropdown":
		a.renderStoryScroll(a.storyRadioDropdown)
	case "combobox":
		a.renderStoryScroll(a.storyCombobox)
	case "color-picker":
		a.renderStoryScroll(a.storyColorPicker)
	case "slider":
		a.renderStoryScroll(a.storySlider)
	case "rating":
		a.renderStoryScroll(a.storyRating)

	// Chapter 3: Navigation & Layout
	case "tabs":
		a.renderStoryScroll(a.storyTabs)
	case "pagination-stepper":
		a.renderStoryScroll(a.storyPaginationStepper)
	case "collapsible-accordion":
		a.renderStoryScroll(a.storyCollapsibleAccordion)
	case "sidebar":
		a.renderStoryScroll(a.storySidebar)
	case "app-shell":
		a.renderStoryScroll(a.storyAppShell)
	case "split":
		a.renderStoryScroll(a.storySplit)
	case "card-chrome":
		a.renderStoryScroll(a.storyCardChrome)

	// Chapter 4: Overlays & Feedback
	case "dialog":
		a.renderStoryScroll(a.storyDialog)
	case "command-palette":
		a.renderStoryScroll(a.storyCommandPalette)
	case "drawer":
		a.renderStoryScroll(a.storyDrawer)
	case "popover-tooltip":
		a.renderStoryScroll(a.storyPopoverTooltip)
	case "popconfirm":
		a.renderStoryScroll(a.storyPopconfirm)
	case "context-menu":
		a.renderStoryScroll(a.storyContextMenu)
	case "alert-toast":
		a.renderStoryScroll(a.storyAlertToast)
	case "progress-spinner-empty":
		a.renderStoryScroll(a.storyProgressSpinnerEmpty)
	case "skeleton-ring":
		a.renderStoryScroll(a.storySkeletonRing)

	// Chapter 5: Data, Code & Time
	case "avatar":
		a.renderStoryScroll(a.storyAvatar)
	case "table":
		a.renderStoryScroll(a.storyTable)
	case "edit-table":
		a.renderStoryScroll(a.storyEditTable)
	case "tree-breadcrumb":
		a.renderStoryScroll(a.storyTreeBreadcrumb)
	case "code-editor":
		a.renderStoryScroll(a.storyCodeEditor)
	case "calendar-pickers":
		a.renderStoryScroll(a.storyCalendarPickers)
	case "schedule":
		a.renderStoryScroll(a.storySchedule)

	// Fullscreen Lab
	case "full-lab":
		a.renderFullLab()

	default:
		a.renderHomeHero()
	}
}

func (a *demoApp) renderStoryScroll(fn func()) {
	yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Padding(24, 28, 32, 28),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(760),
				s.Gap(24),
			).Children(fn)
		})
	})
}

func (a *demoApp) sectionBlock(title string, fn func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		if title != "" {
			ui.Text(title).Style(
				s.SingleLine(true),
				s.FontWeight(600),
				s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(13), s.TextColor(tok.TextSecondary), s.Font(tok.DisplayFont()))
				}),
			)
		}
		if fn != nil {
			fn()
		}
	})
}
