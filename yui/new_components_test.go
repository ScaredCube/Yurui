package yui_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type testTreeNode struct {
	ID       string
	Name     string
	IsDir    bool
	Children []testTreeNode
}

func TestNewIconsParse(t *testing.T) {
	icons := []*ui.SVG{
		yui.IconFile(),
		yui.IconFolderOpen(),
		yui.IconTag(),
		yui.IconMinus(),
		yui.IconChevronUp(),
	}
	for i, ic := range icons {
		if ic == nil {
			t.Fatalf("new icon %d parsed as nil", i)
		}
	}
}

func TestButtonActiveAndToggleGroup(t *testing.T) {
	active := ui.NewSignal(false)
	bold := ui.NewSignal(false)
	italic := ui.NewSignal(true)
	var changes int

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Gap(10), s.Padding(12)).Children(func() {
			yui.Button("Pin").Active(active).OnClick(func() {
				active.Set(!active.Peek())
			})
			yui.ToggleButton(bold, "Standalone Bold").OnChange(func(bool) { changes++ })
			yui.ToggleGroup(func() {
				yui.ToggleButton(bold, "B").Label("Bold")
				yui.ToggleButton(italic, "I").Label("Italic")
			}).Label("Formatting").Size(yui.SizeSM)
		})
	}, 600, 400)
	defer tt.Close()

	if err := tt.Click("Pin"); err != nil {
		t.Fatalf("click Pin failed: %v", err)
	}
	if !active.Peek() {
		t.Fatalf("expected active signal true after clicking Pin")
	}
	if err := tt.Click("Standalone Bold"); err != nil {
		t.Fatalf("click Standalone Bold failed: %v", err)
	}
	if !bold.Peek() || changes != 1 {
		t.Fatalf("expected bold=true changes=1, got bold=%v changes=%d", bold.Peek(), changes)
	}
	if err := tt.Click("Italic"); err != nil {
		t.Fatalf("click Italic failed: %v", err)
	}
	if italic.Peek() {
		t.Fatalf("expected italic=false after toggle")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestSearchInputClearEscapeAndLoading(t *testing.T) {
	query := ui.NewSignal("hello")
	loading := ui.NewSignal(false)
	dark := ui.NewSignal(false)
	cleared := 0

	tt := ui.NewTester(func() {
		theme.Apply(theme.Light(theme.PresetLavender))
		ui.Watch(dark.Get, func(isDark, _ bool) {
			if isDark {
				theme.Apply(theme.Dark(theme.PresetSakura))
			} else {
				theme.Apply(theme.Light(theme.PresetLavender))
			}
		})
		ui.Column().Style(s.Gap(8), s.Padding(12)).Children(func() {
			yui.SearchInput(query).Loading(loading).Shortcut("Ctrl+K").Label("Global Search").OnClear(func() {
				cleared++
			}).Width(260)
		})
	}, 500, 300)
	defer tt.Close()

	if err := tt.Click("Clear search"); err != nil {
		t.Fatalf("click clear button failed: %v", err)
	}
	if query.Peek() != "" || cleared != 1 {
		t.Fatalf("expected empty query & cleared=1, got %q & %d", query.Peek(), cleared)
	}

	// Escape on non-empty clears and increments cleared.
	query.Set("abc")
	tt.Frame()
	if err := tt.Click("Global Search"); err != nil {
		t.Fatalf("focus search input failed: %v", err)
	}
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "" || cleared != 2 {
		t.Fatalf("expected Escape to clear non-empty query, got %q & %d", query.Peek(), cleared)
	}

	// Toggle loading & switch theme live.
	loading.Set(true)
	dark.Set(true)
	tt.Frame()

	assertCleanReactiveGraph(t, tt)
}

func TestRatingAndHalfRating(t *testing.T) {
	score := ui.NewSignal(3)
	halfScore := ui.NewSignal(2.5)
	readOnly := ui.NewSignal(false)
	var intChanged, f64Changed int

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Gap(12), s.Padding(12)).Children(func() {
			yui.Rating(score, 5).ShowValue(true).Label("Integer Rating").ReadOnly(readOnly).OnChange(func(int) {
				intChanged++
			})
			yui.HalfRating(halfScore, 5).ShowValue(true).Label("Half Rating").Size(yui.SizeLG).OnChangeFloat(func(float64) {
				f64Changed++
			})
		})
	}, 500, 300)
	defer tt.Close()

	info, ok := tt.AccessByRole(ui.RoleSlider, "Integer Rating")
	if !ok || info.Name != "Integer Rating" {
		t.Fatalf("expected slider role for Integer Rating, got ok=%v info=%+v", ok, info)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + 10, Y: info.Bounds.Y + info.Bounds.H/2})
	if score.Peek() != 1 || intChanged != 1 {
		t.Fatalf("expected score=1 after clicking first star, got %d (changes=%d)", score.Peek(), intChanged)
	}
	tt.Key(0, ui.KeyRight)
	if score.Peek() != 2 || intChanged != 2 {
		t.Fatalf("expected score=2 after KeyRight, got %d (changes=%d)", score.Peek(), intChanged)
	}
	tt.Key(0, ui.KeyHome)
	if score.Peek() != 0 {
		t.Fatalf("expected score=0 after KeyHome, got %d", score.Peek())
	}

	hInfo, ok := tt.AccessByRole(ui.RoleSlider, "Half Rating")
	if !ok {
		t.Fatalf("expected slider role for Half Rating")
	}
	tt.ClickAt(ui.Point{X: hInfo.Bounds.X + 6, Y: hInfo.Bounds.Y + hInfo.Bounds.H/2})
	if halfScore.Peek() != 0.5 || f64Changed != 1 {
		t.Fatalf("expected halfScore=0.5 after clicking left half of first star, got %v (changes=%d)", halfScore.Peek(), f64Changed)
	}
	tt.Key(0, ui.KeyRight)
	if halfScore.Peek() != 1.0 || f64Changed != 2 {
		t.Fatalf("expected halfScore=1.0 after KeyRight, got %v (changes=%d)", halfScore.Peek(), f64Changed)
	}

	// ReadOnly blocks pointer and key updates.
	readOnly.Set(true)
	tt.Frame()
	tt.ClickAt(ui.Point{X: info.Bounds.X + 10, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Key(0, ui.KeyEnd)
	if score.Peek() != 0 {
		t.Fatalf("expected readonly rating to stay 0, got %d", score.Peek())
	}

	assertCleanReactiveGraph(t, tt)
}

func TestTagGroupOverflowAndTagInput(t *testing.T) {
	displayTags := ui.NewSignalFunc([]string{"Go", "MyGo", "Yurui", "GPU", "Spring"}, nil)
	tags := ui.NewSignalFunc([]string{"alpha"}, nil)
	suggestions := []string{"alpha", "beta", "gamma", "delta"}

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Gap(12), s.Padding(12)).Children(func() {
			yui.Tag("Pinned").Tone(yui.ToneAccent).Icon(yui.IconTag()).Pill()
			yui.TagGroup(displayTags).MaxVisible(3).Bordered(true).OnRemove(func(tag string) {
				cur := displayTags.Peek()
				i := slices.Index(cur, tag)
				if i >= 0 {
					displayTags.Set(append(slices.Clone(cur[:i]), cur[i+1:]...))
				}
			})
			yui.TagInput(tags).Suggestions(suggestions).Label("Labels").Width(320)
		})
	}, 600, 400)
	defer tt.Close()

	// Expanding "+2 more" shows the hidden tags.
	if err := tt.Click("+2 more"); err != nil {
		t.Fatalf("click +2 more failed: %v", err)
	}
	if _, ok := tt.AccessNamed("Spring"); !ok {
		t.Fatalf("expected hidden tag Spring to appear after expanding TagGroup")
	}

	// Add via Enter and remove last via Backspace on empty.
	if err := tt.Click("Labels"); err != nil {
		t.Fatalf("focus TagInput failed: %v", err)
	}
	tt.Type("be")
	tt.Key(0, ui.KeyEnter)
	// Without navigating suggestions, Enter commits typed text ("be"), not "beta".
	if got := tags.Peek(); !slices.Equal(got, []string{"alpha", "be"}) {
		t.Fatalf("expected typed text [alpha be], got %v", got)
	}
	tt.Key(0, ui.KeyBackspace)
	if got := tags.Peek(); !slices.Equal(got, []string{"alpha"}) {
		t.Fatalf("expected [alpha] after Backspace, got %v", got)
	}
	// Clicking a suggestion adds it without losing focus prematurely.
	tt.Type("ga")
	tt.Frame()
	if err := tt.Click("gamma"); err != nil {
		t.Fatalf("click suggestion gamma failed: %v", err)
	}
	if got := tags.Peek(); !slices.Equal(got, []string{"alpha", "gamma"}) {
		t.Fatalf("expected [alpha gamma] after clicking suggestion, got %v", got)
	}
	// Navigating with ArrowDown then Enter picks the highlighted suggestion.
	tt.Type("del")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if got := tags.Peek(); !slices.Equal(got, []string{"alpha", "gamma", "delta"}) {
		t.Fatalf("expected [alpha gamma delta] after ArrowDown+Enter, got %v", got)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestPopconfirmAndConfirmDialog(t *testing.T) {
	popOpen := ui.NewSignal(false)
	dlgOpen := ui.NewSignal(false)
	confirmedPop := 0
	confirmedDlg := 0

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Row().Style(s.Gap(12), s.Padding(40)).Children(func() {
			delBtn := yui.DangerButton("Delete Item").OnClick(func() {
				popOpen.Set(true)
			})
			yui.Popconfirm(delBtn.Element(), popOpen, "Delete this item?").
				Description("This cannot be undone.").
				ConfirmText("Delete").
				OnConfirm(func() { confirmedPop++ })

			yui.Button("Open Confirm Dialog").OnClick(func() {
				dlgOpen.Set(true)
			})
			yui.ConfirmDialog(dlgOpen, "Reset Workspace", "All unsaved changes will be lost.", func() {
				confirmedDlg++
			}).ConfirmText("Reset")
		})
	}, 640, 480)
	defer tt.Close()

	if err := tt.Click("Delete Item"); err != nil {
		t.Fatalf("open popconfirm failed: %v", err)
	}
	if !popOpen.Peek() {
		t.Fatalf("expected popOpen=true")
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatalf("click Delete inside popconfirm failed: %v", err)
	}
	if confirmedPop != 1 || popOpen.Peek() {
		t.Fatalf("expected confirmedPop=1 and closed popover, got %d open=%v", confirmedPop, popOpen.Peek())
	}

	if err := tt.Click("Open Confirm Dialog"); err != nil {
		t.Fatalf("open confirm dialog failed: %v", err)
	}
	if err := tt.Click("Reset"); err != nil {
		t.Fatalf("click Reset inside ConfirmDialog failed: %v", err)
	}
	if confirmedDlg != 1 || dlgOpen.Peek() {
		t.Fatalf("expected confirmedDlg=1 and closed dialog, got %d open=%v", confirmedDlg, dlgOpen.Peek())
	}

	assertCleanReactiveGraph(t, tt)
}

func TestTreeViewExpandAndSelect(t *testing.T) {
	roots := []testTreeNode{
		{
			ID:    "src",
			Name:  "src",
			IsDir: true,
			Children: []testTreeNode{
				{ID: "main", Name: "main.go"},
				{ID: "ui", Name: "ui.go"},
			},
		},
		{ID: "readme", Name: "README.md"},
	}
	expanded := ui.NewSet("src")
	selected := ui.NewSignal("main")
	activated := ""

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Padding(12), s.Width(320), s.Height(300)).Children(func() {
			yui.TreeView(
				roots,
				func(n testTreeNode) string { return n.ID },
				func(n testTreeNode) []testTreeNode { return n.Children },
				func(n testTreeNode, r yui.TreeRow) {
					yui.TreeItemRow(func() *ui.SVG {
						if n.IsDir {
							if r.Expanded() {
								return yui.IconFolderOpen()
							}
							return yui.IconFolder()
						}
						return yui.IconFile()
					}, n.Name)
				},
			).
				Expanded(expanded).
				Select(selected).
				ShowLines(true).
				Label("Project Files").
				RowLabel(func(n testTreeNode) string { return n.Name }).
				OnActivate(func(n testTreeNode) { activated = n.ID }).
				Height(220)
		})
	}, 500, 400)
	defer tt.Close()

	if _, ok := tt.AccessNamed("main.go"); !ok {
		t.Fatalf("expected expanded child main.go to be visible")
	}
	// Click the chevron button left of "src" to trigger staggered bottom-to-top collapse.
	if srcInfo, ok := tt.AccessNamed("src"); ok {
		tt.ClickAt(ui.Point{X: srcInfo.Bounds.X + 15, Y: srcInfo.Bounds.Y + srcInfo.Bounds.H/2})
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		// Still visible mid-collapse while fading out bottom-to-top.
		if _, ok := tt.AccessNamed("main.go"); !ok {
			t.Fatalf("expected main.go still fading out mid-collapse")
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if _, ok := tt.AccessNamed("main.go"); ok {
			t.Fatalf("expected main.go hidden after staggered collapse settles")
		}
	}
	// Programmatic expand & delete remain immediate and clean.
	expanded.Add("src")
	tt.Frame()
	if _, ok := tt.AccessNamed("main.go"); !ok {
		t.Fatalf("expected main.go visible after re-expanding src")
	}
	expanded.Delete("src")
	tt.Frame()
	if _, ok := tt.AccessNamed("main.go"); ok {
		t.Fatalf("expected main.go hidden after collapsing src")
	}
	_ = activated
	assertCleanReactiveGraph(t, tt)
}

func TestComboboxNumberInputAndBreadcrumb(t *testing.T) {
	selectedOpt := ui.NewSignal("Lavender")
	opts := []string{"Lavender", "Sakura", "Monochrome Ink"}
	numVal := ui.NewSignal(10.0)
	path := ui.NewSignalFunc([]string{"Root", "src", "components", "TreeView.go"}, nil)
	chosenIdx := -1

	tt := ui.NewTester(func() {
		theme.Apply(theme.Light(theme.PresetLavender))
		ui.Column().Style(s.Gap(12), s.Padding(16)).Children(func() {
			yui.Breadcrumb(path, func(i int) { chosenIdx = i }).HomeIcon(yui.IconFolder()).MaxItems(3)
			yui.Combobox(selectedOpt, opts).Label("Theme Preset").Width(240)
			yui.NumberInput(numVal, 0, 20, 2).Suffix("px").Label("Gap").Width(140)
			yui.NumberInput(numVal, 0, 20, 2).Stepper().Label("Gap Stepper").Width(140)
		})
	}, 600, 420)
	defer tt.Close()

	if err := tt.Click("Root"); err != nil {
		t.Fatalf("click breadcrumb Root failed: %v", err)
	}
	if chosenIdx != 0 {
		t.Fatalf("expected chosenIdx=0, got %d", chosenIdx)
	}

	if err := tt.Click("Increase"); err != nil {
		t.Fatalf("click Increase on NumberInput failed: %v", err)
	}
	if numVal.Peek() != 12 {
		t.Fatalf("expected numVal=12 after Increase, got %v", numVal.Peek())
	}
	// Advance past NumberInput's 160ms roll tick animation cleanly.
	tt.Advance(220 * time.Millisecond)
	tt.Frame()

	cbInfo, ok := tt.AccessNamed("Theme Preset")
	if !ok {
		t.Fatalf("expected Combobox access node Theme Preset")
	}
	if cbInfo.Bounds.W < 150 {
		t.Fatalf("expected Combobox input mounted inside bordered container (W>=150), got W=%v", cbInfo.Bounds.W)
	}
	if err := tt.Click("Theme Preset"); err != nil {
		t.Fatalf("focus Combobox failed: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	if err := tt.Click("Sakura"); err != nil {
		t.Fatalf("click Sakura in Combobox popup failed: %v", err)
	}
	if selectedOpt.Peek() != "Sakura" {
		t.Fatalf("expected selectedOpt=Sakura, got %q", selectedOpt.Peek())
	}

	assertCleanReactiveGraph(t, tt)
}

func TestNewComponentsLocaleZHSwitch(t *testing.T) {
	q := ui.NewSignal("abc")
	tags := ui.NewSignalFunc([]string{"a", "b", "c", "d"}, nil)
	popOpen := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		yui.SetLocale(yui.LocaleEN())
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Gap(10), s.Padding(16)).Children(func() {
			yui.SearchInput(q).Width(200)
			yui.TagGroup(tags).MaxVisible(2)
			btn := yui.DangerButton("Action").OnClick(func() { popOpen.Set(true) })
			yui.Popconfirm(btn.Element(), popOpen, "Sure?")
		})
	}, 500, 360)
	defer tt.Close()

	if _, ok := tt.AccessNamed("+2 more"); !ok {
		t.Fatalf("expected EN overflow tag '+2 more'")
	}
	tt.Frame()
	// Verify ZH preset strings exist cleanly.
	zh := yui.LocaleZH()
	if zh.ClearSearch == "" || zh.SearchPlaceholder == "" || zh.FormatMoreTags(3) == "" {
		t.Fatalf("expected non-empty ZH locale strings, got %+v", zh)
	}
	assertCleanReactiveGraph(t, tt)
}
