package yui_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type testRow struct {
	ID   int
	Name string
}

type testEditRow struct {
	ID      uint64
	Enabled *ui.Signal[bool]
	Key     *ui.Signal[string]
}

func assertCleanReactiveGraph(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("expected 0 Untracked reads, got: %v", u)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Fatalf("expected 0 StaticEffects, got: %v", se)
	}
	if ow := tt.OwnedWrites(); len(ow) > 0 {
		t.Fatalf("expected 0 OwnedWrites, got: %v", ow)
	}
}

func TestReactiveGraphZeroDiagnostics(t *testing.T) {
	checked := ui.NewSignal(false)
	switched := ui.NewSignal(true)
	radioVal := ui.NewSignal("one")
	sliderVal := ui.NewSignal(0.5)
	stepVal := ui.NewSignal(5.0)
	inputVal := ui.NewSignal("hello")
	areaVal := ui.NewSignal("multi\nline")
	codeVal := ui.NewSignal(`{"ok":true}`)
	ddVal := ui.NewSignal(0)
	tabVal := ui.NewSignal(0)
	calDate := ui.NewSignal(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))
	popOpen := ui.NewSignal(false)
	dlgOpen := ui.NewSignal(false)
	tableSel := ui.NewSignal(1)
	tableRows := ui.NewSignalFunc([]testRow{{ID: 1, Name: "Alpha"}, {ID: 2, Name: "Beta"}}, nil)
	editRows := ui.NewSignalFunc([]testEditRow{
		{ID: 1, Enabled: ui.NewSignal(true), Key: ui.NewSignal("HOST")},
	}, nil)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			yui.TitleBar("Yurui", "Diagnostics", nil)
			yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
					btn := yui.Button("Action")
					yui.Tooltip(btn.Element(), "Button tooltip")
					yui.IconButton("Icon Action", yui.IconPlus())

					popBtn := yui.Button("Open Popover").OnClick(func() { popOpen.Set(!popOpen.Peek()) })
					yui.Popover(popBtn.Element(), popOpen, func(p *yui.PopoverScope) {
						p.Width(180)
						ui.Text("Popover body")
					})
					yui.Button("Open Dialog").OnClick(func() { dlgOpen.Set(true) })
					yui.Button("Trigger Toast").OnClick(func() {
						yui.ShowToast("Saved", "Diagnostic toast", yui.ToneSuccess)
					})

					yui.Checkbox(checked, "Accept terms")
					yui.Switch(switched, "Enable sync")
					yui.RadioGroup(func() {
						yui.Radio(radioVal, "one", "Option One")
						yui.Radio(radioVal, "two", "Option Two")
					})
					yui.Slider(sliderVal, 0, 1).Width(200)
					yui.StepSlider(stepVal, 0, 10, 1).Width(200)
					yui.Input(inputVal).Label("Search").Width(200)
					yui.TextArea(areaVal).Label("Notes").Width(240).Height(72)
					yui.Dropdown(ddVal, []string{"GET", "POST", "PUT"}).Width(140)

					yui.Tabs(tabVal, "Overview", "Details")
					yui.TabPanels(tabVal, func(idx int) {
						if idx == 0 {
							ui.Text("Panel 0")
						} else {
							ui.Text("Panel 1")
						}
					})

					yui.Table(tableRows, func(r testRow) int { return r.ID }, []ui.TableColumn{
						{Title: "Name", Width: 160},
					}, func(r testRow, _ int) {
						ui.Text(r.Name)
					}).Select(tableSel).Height(120).FillWidth()

					yui.EditTable(editRows, func(r testEditRow) uint64 { return r.ID }, []yui.EditColumn{
						{Title: "Key", Grow: 1, MinWidth: 100},
					}, func(r testEditRow) yui.EditRowMeta {
						return yui.EditRowMeta{Key: r.ID, Enabled: r.Enabled}
					}, func(r testEditRow, _ int) {
						yui.InlineInput(r.Key).Label("Row Key")
					})

					yui.CodeEditor(codeVal, yui.LangJSON).Height(100).FillWidth()
					yui.Calendar(calDate)
				})
			})

			yui.Dialog(dlgOpen, func(d *yui.DialogScope) {
				d.Header("Sample Dialog", "Verify dialog lifecycle")
				d.Body(func() { ui.Text("Inside dialog") })
				d.Footer(func() { yui.Button("Close Dialog").OnClick(d.Close) })
			})
			yui.ToastViewport()
		})
	}, 960, 800)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("Open Popover"); err != nil {
		t.Fatalf("click Open Popover: %v", err)
	}
	tt.Frame()
	tt.Advance(150 * time.Millisecond)

	if err := tt.Click("Open Dialog"); err != nil {
		t.Fatalf("click Open Dialog: %v", err)
	}
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if !tt.HasText("Inside dialog") {
		t.Fatalf("expected dialog content to be visible")
	}

	if err := tt.Click("Close Dialog"); err != nil {
		t.Fatalf("click Close Dialog: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Trigger Toast"); err != nil {
		t.Fatalf("click Trigger Toast: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()

	assertCleanReactiveGraph(t, tt)
}

func TestThemeApplyLiveSwitchClean(t *testing.T) {
	mode := ui.NewSignal(0) // 0=Lavender Dark, 1=Sakura Light, 2=Ink Dark

	tt := ui.NewTester(func() {
		tokMemo := ui.NewMemo(func() theme.Tokens {
			switch mode.Get() {
			case 1:
				return theme.Light(theme.PresetSakura)
			case 2:
				return theme.Dark(theme.PresetInk)
			default:
				return theme.Dark(theme.PresetLavender)
			}
		})
		initTok := tokMemo.Peek()
		theme.Apply(initTok)
		ui.Watch(tokMemo.Get, func(tok, _ theme.Tokens) {
			theme.Apply(tok)
		})

		ui.Column().
			Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Padding(16),
				s.Gap(8),
				s.Background(func() s.Color { return theme.Current().BgCanvas }),
			).
			Children(func() {
				yui.PrimaryButton("Switch").OnClick(func() {
					mode.Set((mode.Peek() + 1) % 3)
				})
				yui.Badge(ui.NewMemo(func() string { return theme.Current().Name }))
				ui.Text("Themed Surface").Style(
					s.TextColor(func() s.Color { return theme.Current().TextPrimary }),
				)
			})
	}, 480, 320)
	defer tt.Close()

	tt.Frame()
	if want := theme.Dark(theme.PresetLavender).Name; !tt.HasText(want) {
		t.Fatalf("expected initial theme badge %q", want)
	}

	if err := tt.Click("Switch"); err != nil {
		t.Fatalf("click Switch (1): %v", err)
	}
	tt.Frame()
	if want := theme.Light(theme.PresetSakura).Name; !tt.HasText(want) {
		t.Fatalf("expected %q after first switch", want)
	}

	if err := tt.Click("Switch"); err != nil {
		t.Fatalf("click Switch (2): %v", err)
	}
	tt.Frame()
	if want := theme.Dark(theme.PresetInk).Name; !tt.HasText(want) {
		t.Fatalf("expected %q after second switch", want)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestButtonClickAndGuards(t *testing.T) {
	clicks := ui.NewSignal(0)
	disabled := ui.NewSignal(false)
	loading := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			yui.PrimaryButton("Submit").
				Disabled(disabled).
				Loading(loading).
				OnClick(func() { clicks.Set(clicks.Peek() + 1) })
		})
	}, 400, 200)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("Submit"); err != nil {
		t.Fatalf("initial click Submit: %v", err)
	}
	tt.Frame()
	if clicks.Peek() != 1 {
		t.Fatalf("expected 1 click, got %d", clicks.Peek())
	}

	disabled.Set(true)
	tt.Frame()
	if r, ok := tt.Find("Submit"); ok {
		tt.ClickAt(r.Center())
		tt.Frame()
	}
	if clicks.Peek() != 1 {
		t.Fatalf("disabled button should not fire OnClick, got %d", clicks.Peek())
	}

	disabled.Set(false)
	loading.Set(true)
	tt.Frame()
	if r, ok := tt.Find("Submit"); ok {
		tt.ClickAt(r.Center())
		tt.Frame()
	}
	if clicks.Peek() != 1 {
		t.Fatalf("loading button should not fire OnClick, got %d", clicks.Peek())
	}

	loading.Set(false)
	tt.Frame()
	if err := tt.Click("Submit"); err != nil {
		t.Fatalf("re-enabled click Submit: %v", err)
	}
	tt.Frame()
	if clicks.Peek() != 2 {
		t.Fatalf("expected 2 clicks after re-enable, got %d", clicks.Peek())
	}

	assertCleanReactiveGraph(t, tt)
}

func TestToggleControls(t *testing.T) {
	cb := ui.NewSignal(false)
	sw := ui.NewSignal(false)
	rad := ui.NewSignal("a")

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			yui.Checkbox(cb, "Remember")
			yui.Switch(sw, "Telemetry")
			yui.RadioGroup(func() {
				yui.Radio(rad, "a", "Choice A")
				yui.Radio(rad, "b", "Choice B")
			})
		})
	}, 400, 300)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("Remember"); err != nil {
		t.Fatalf("click Checkbox: %v", err)
	}
	if err := tt.Click("Telemetry"); err != nil {
		t.Fatalf("click Switch: %v", err)
	}
	if err := tt.Click("Choice B"); err != nil {
		t.Fatalf("click Radio: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	if !cb.Peek() {
		t.Fatalf("expected checkbox to become true")
	}
	if !sw.Peek() {
		t.Fatalf("expected switch to become true")
	}
	if rad.Peek() != "b" {
		t.Fatalf("expected radio to select 'b', got %q", rad.Peek())
	}

	assertCleanReactiveGraph(t, tt)
}

func TestTabsSlidingPillSettlesAndTabPanels(t *testing.T) {
	active := ui.NewSignal(0)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			yui.Tabs(active, "First", "Second", "Third")
			yui.TabPanels(active, func(idx int) {
				switch idx {
				case 0:
					ui.Text("First Panel Content")
				case 1:
					ui.Text("Second Panel Content")
				default:
					ui.Text("Third Panel Content")
				}
			}).Fill()
		})
	}, 600, 360)
	defer tt.Close()

	tt.Frame()
	if !tt.HasText("First Panel Content") {
		t.Fatalf("expected initial first panel content")
	}

	if err := tt.Click("Second"); err != nil {
		t.Fatalf("click Second tab: %v", err)
	}
	tt.Frame()
	for range 8 {
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
	}

	if active.Peek() != 1 {
		t.Fatalf("expected active tab 1, got %d", active.Peek())
	}
	if !tt.HasText("Second Panel Content") {
		t.Fatalf("expected Second Panel Content")
	}
	if tt.Animating() {
		t.Fatalf("expected Tabs/TabPanels springs to settle after 800ms")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestToastViewportRenderAndDismiss(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			yui.PrimaryButton("Notify").OnClick(func() {
				yui.ShowToast("Sync Complete", "All workspace changes saved.", yui.ToneSuccess)
			})
			yui.ToastViewport()
		})
	}, 640, 420)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("Notify"); err != nil {
		t.Fatalf("click Notify: %v", err)
	}
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()

	if !tt.HasText("Sync Complete") || !tt.HasText("All workspace changes saved.") {
		t.Fatalf("expected toast title and description to be rendered")
	}

	// Default toast duration is ~4s; advance past auto-dismiss + exit animation.
	for range 12 {
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
	}
	if tt.HasText("Sync Complete") {
		t.Fatalf("expected toast to auto-dismiss after timeout")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestEditTableGenericRows(t *testing.T) {
	rows := ui.NewSignalFunc([]testEditRow{
		{ID: 1, Enabled: ui.NewSignal(true), Key: ui.NewSignal("API_KEY")},
		{ID: 2, Enabled: ui.NewSignal(false), Key: ui.NewSignal("DEBUG")},
	}, nil)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			yui.EditTable(
				rows,
				func(r testEditRow) uint64 { return r.ID },
				[]yui.EditColumn{{Title: "Key", Grow: 1, MinWidth: 120}},
				func(r testEditRow) yui.EditRowMeta {
					return yui.EditRowMeta{
						Key:     r.ID,
						Enabled: r.Enabled,
						OnDelete: func() {
							cur := rows.Peek()
							next := make([]testEditRow, 0, len(cur))
							for _, item := range cur {
								if item.ID != r.ID {
									next = append(next, item)
								}
							}
							rows.Set(next)
						},
					}
				},
				func(r testEditRow, _ int) {
					yui.InlineInput(r.Key).Label("Variable Key")
				},
			)
		})
	}, 640, 360)
	defer tt.Close()

	tt.Frame()
	if got := len(rows.Peek()); got != 2 {
		t.Fatalf("expected 2 initial rows, got %d", got)
	}

	if err := tt.Click("Select all rows"); err != nil {
		t.Fatalf("click Select all rows: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !rows.Peek()[1].Enabled.Peek() {
		t.Fatalf("expected second row Enabled to become true")
	}

	if err := tt.Click("Delete row"); err != nil {
		t.Fatalf("click Delete row: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if got := len(rows.Peek()); got != 1 {
		t.Fatalf("expected 1 row after Delete row, got %d", got)
	}

	assertCleanReactiveGraph(t, tt)
}
