package yui

import (
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"yurui/theme"
)

func TestExportedIconsValidAndOneToOne(t *testing.T) {
	exported := []struct {
		file string
		fn   func() *ui.SVG
	}{
		{"plus.svg", IconPlus},
		{"x.svg", IconClose},
		{"play.svg", IconPlay},
		{"star.svg", IconStar},
		{"star-filled.svg", IconStarFilled},
		{"circle-exclamation-point.svg", IconAlert},
		{"check.svg", IconCheck},
		{"copy.svg", IconCopy},
		{"trash.svg", IconTrash},
		{"panel-top.svg", IconPanelTop},
		{"chevron-left.svg", IconChevronLeft},
		{"chevron-right.svg", IconChevronRight},
		{"chevron-down.svg", IconChevronDown},
		{"calendar.svg", IconCalendar},
		{"clock.svg", IconClock},
		{"search.svg", IconSearch},
		{"send.svg", IconSend},
		{"save.svg", IconSave},
		{"download.svg", IconDownload},
		{"pencil.svg", IconEdit},
		{"circle-check.svg", IconSuccess},
		{"info.svg", IconInfo},
	}

	seenFiles := make(map[string]bool, len(exported))
	for _, tc := range exported {
		if seenFiles[tc.file] {
			t.Fatalf("duplicate exported mapping for %s", tc.file)
		}
		seenFiles[tc.file] = true

		s := tc.fn()
		if s == nil {
			t.Fatalf("%s returned nil *ui.SVG", tc.file)
		}
		if tc.fn() != s {
			t.Fatalf("%s did not return cached *ui.SVG instance", tc.file)
		}

		w, h := s.Size()
		if w <= 0 || h <= 0 {
			t.Errorf("%s has non-positive Size(): %vx%v", tc.file, w, h)
		}
		if unsup := s.Unsupported(); len(unsup) > 0 {
			t.Errorf("%s has unsupported SVG features: %v", tc.file, unsup)
		}
	}

	entries, err := fs.ReadDir(iconFS, "icons")
	if err != nil {
		t.Fatalf("read embedded icons dir: %v", err)
	}

	var svgCount int
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".svg") {
			continue
		}
		svgCount++
		if !seenFiles[entry.Name()] {
			t.Errorf("orphaned SVG file %q in yui/icons/ without an exported Icon*() accessor", entry.Name())
		}
	}

	if svgCount != len(exported) {
		t.Errorf("embedded SVG count = %d, exported count = %d", svgCount, len(exported))
	}
}

func TestIconWidgetsRenderCleanly(t *testing.T) {
	sel := 0
	open := false
	dateVal := time.Date(2026, 12, 11, 0, 0, 0, 0, time.Local)
	timeVal := time.Date(2026, 12, 11, 14, 30, 0, 0, time.Local)
	nilClicked := false
	starActive := false

	view := func(c *ui.Context) {
		tok := theme.Light(theme.PresetLavender)
		theme.Apply(c, tok)

		ui.Column(c).Fill().Padding(12).Gap(8).Background(tok.BgCanvas).Children(func() {
			if IconButton(c, "Empty icon", nil).Clicked() {
				nilClicked = true
			}

			starIcon := IconStar()
			if starActive {
				starIcon = IconStarFilled()
			}
			if IconButton(c, "Pin", starIcon).Active(starActive).Clicked() {
				starActive = !starActive
			}

			Dropdown(c, &sel, []string{"Very long option label that tests chevron shrink protection", "Short"}).Width(180)
			Collapsible(c, "A very long collapsible header title to test chevron shrink protection", &open, func() {
				ui.Text(c, "Details")
			})
			DatePicker(c, &dateVal).Clearable(true).Width(180)
			TimePicker(c, &timeVal).Width(130)
			ToastViewport(c)
		})
	}

	tester := ui.NewTester(view, 480, 420)
	tester.Frame()

	if err := tester.Click("Empty icon"); err != nil {
		t.Fatalf("click nil IconButton: %v", err)
	}
	tester.Frame()
	if !nilClicked {
		t.Fatalf("expected nil IconButton click to register without panic")
	}

	if err := tester.Click("Pin"); err != nil {
		t.Fatalf("click Pin IconButton: %v", err)
	}
	tester.Frame()
	if !starActive {
		t.Fatalf("expected Pin click to toggle starActive")
	}

	if err := tester.Click("A very long collapsible header title to test chevron shrink protection"); err != nil {
		t.Fatalf("click Collapsible: %v", err)
	}
	tester.Frame()
	tester.Advance(200 * time.Millisecond)
	tester.Frame()
	if !open {
		t.Fatalf("expected Collapsible to open")
	}
}

func TestComponentIconExtensions(t *testing.T) {
	query := ""
	amount := "0.00"
	dropIdx := 0
	tabIdx := 0
	colOpen := false
	menuOpen := false
	btnClicked := false
	menuClicked := false

	view := func(c *ui.Context) {
		tok := theme.Light(theme.PresetLavender)
		theme.Apply(c, tok)

		ui.Column(c).Fill().Padding(12).Gap(8).Background(tok.BgCanvas).Children(func() {
			if PrimaryButton(c, "New Item").Icon(IconPlus()).TrailingIcon(IconChevronRight()).Clicked() {
				btnClicked = true
			}
			Button(c, "Saving").Icon(IconSave()).Loading(true)

			Input(c, &query).
				Icon(IconSearch()).
				TrailingIcon(IconInfo()).
				Label("Search field").
				Placeholder("Search").
				Width(220)
			Input(c, &amount).
				Prefix("$").
				Suffix("USD").
				Label("Amount field").
				Width(180)

			Badge(c, "200 OK").Icon(IconSuccess()).Tone(ToneSuccess)
			Alert(c, "Synced", "All tokens active.").Icon(IconInfo()).Tone(ToneAccent).FillWidth()
			Dropdown(c, &dropIdx, []string{"Alpha", "Beta"}).Icon(IconCalendar()).Width(160)
			TabsWithIcons(c, &tabIdx,
				TabItem{Label: "General", Icon: IconInfo()},
				TabItem{Label: "Files", Icon: IconCopy()},
			)
			Collapsible(c, "More options", &colOpen, func() {
				ui.Text(c, "Inside collapsible")
			}).Icon(IconEdit())

			menuBtn := Button(c, "Menu Target").Icon(IconPanelTop())
			if menuBtn.Clicked() {
				menuOpen = true
			}
			ContextMenu(c, menuBtn.Element(), &menuOpen, func(m *MenuScope) {
				m.Section("Actions")
				m.ItemIcon(IconCopy(), "Duplicate", func() { menuClicked = true })
				m.ItemIconShortcut(IconEdit(), "Rename", "F2", func() {})
				m.DisabledItemIcon(IconSave(), "Locked")
				m.Separator()
				m.DangerItemIcon(IconTrash(), "Delete", func() {})
			})
		})
	}

	tester := ui.NewTester(view, 640, 560)
	tester.Frame()

	if err := tester.Click("New Item"); err != nil {
		t.Fatalf("click New Item button: %v", err)
	}
	tester.Frame()
	if !btnClicked {
		t.Fatalf("expected New Item click to register")
	}

	if err := tester.Click("Search field"); err != nil {
		t.Fatalf("click Search field: %v", err)
	}
	tester.Type("lucide")
	tester.Frame()
	if query != "lucide" {
		t.Fatalf("expected query to equal %q after typing, got %q", "lucide", query)
	}

	if err := tester.Click("Files"); err != nil {
		t.Fatalf("click Files tab: %v", err)
	}
	tester.Frame()
	if tabIdx != 1 {
		t.Fatalf("expected tabIdx = 1, got %d", tabIdx)
	}

	if err := tester.Click("Menu Target"); err != nil {
		t.Fatalf("click Menu Target: %v", err)
	}
	tester.Frame()
	if !menuOpen {
		t.Fatalf("expected ContextMenu to open")
	}
	if err := tester.Click("Duplicate"); err != nil {
		t.Fatalf("click Duplicate menu item: %v", err)
	}
	tester.Frame()
	if !menuClicked {
		t.Fatalf("expected Duplicate menu item click to register")
	}
}
