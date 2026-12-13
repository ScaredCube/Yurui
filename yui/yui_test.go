package yui_test

import (
	"fmt"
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
	if dm := tt.DisposedMemos(); len(dm) > 0 {
		t.Fatalf("expected 0 DisposedMemos peeks, got: %v", dm)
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

func TestTabPanelsExitDisposedMemosClean(t *testing.T) {
	tab := ui.NewSignal(0)
	sw := ui.NewSignal(true)
	cb := ui.NewSignal(true)
	rad := ui.NewSignal("a")
	sl := ui.NewSignal(0.4)
	inVal := ui.NewSignal("abc")
	codeVal := ui.NewSignal(`{"a":1}`)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			yui.Tabs(tab, "Controls", "Empty")
			yui.TabPanels(tab, func(idx int) {
				if idx == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						yui.Switch(sw, "Toggle")
						yui.Checkbox(cb, "Check")
						yui.RadioGroup(func() {
							yui.Radio(rad, "a", "Opt A")
							yui.Radio(rad, "b", "Opt B")
						})
						yui.Slider(sl, 0, 1).Width(180)
						yui.Progress(-1.0).Width(180)
						yui.Input(inVal).Label("Field").Width(180)
						yui.CodeView(codeVal, yui.LangJSON).Height(100).FillWidth()
					})
				} else {
					ui.Text("Switched Away")
				}
			}).Fill()
		})
	}, 640, 480)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("Empty"); err != nil {
		t.Fatalf("click Empty tab: %v", err)
	}
	// Step mid-exit frames so Draw callbacks paint while outgoing TabPanel controls are exiting.
	for _, dt := range []time.Duration{25 * time.Millisecond, 40 * time.Millisecond, 60 * time.Millisecond, 100 * time.Millisecond, 200 * time.Millisecond} {
		tt.Advance(dt)
		tt.Frame()
	}
	if !tt.HasText("Switched Away") {
		t.Fatalf("expected Switched Away tab content")
	}
	assertCleanReactiveGraph(t, tt)
}

func TestStackedToastsEnterExitClean(t *testing.T) {
	count := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			yui.PrimaryButton("Queue Toast").OnClick(func() {
				n := count.Peek() + 1
				count.Set(n)
				yui.ShowToast(fmt.Sprintf("Toast %d", n), "Stacked update", yui.ToneAccent)
			})
			yui.ToastViewport()
		})
	}, 640, 480)
	defer tt.Close()

	tt.Frame()
	for i := 0; i < 4; i++ {
		if err := tt.Click("Queue Toast"); err != nil {
			t.Fatalf("click Queue Toast (%d): %v", i, err)
		}
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
	}
	// MyGo displays the newest 3 toasts.
	if tt.HasText("Toast 1") || !tt.HasText("Toast 2") || !tt.HasText("Toast 4") {
		t.Fatalf("expected newest 3 toasts (2..4), got texts: %v", tt.Texts())
	}

	for range 14 {
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
	}
	if tt.HasText("Toast 4") {
		t.Fatalf("expected stacked toasts to dismiss cleanly")
	}
	assertCleanReactiveGraph(t, tt)
}

func TestInputFocusedHoverRetainsFocusBorder(t *testing.T) {
	val := ui.NewSignal("studio")
	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			yui.Input(val).Label("Workspace Label").Width(240)
		})
	}, 400, 200)
	defer tt.Close()

	tt.Frame()
	r, ok := tt.Find("Workspace Label")
	if !ok {
		t.Fatalf("could not find Workspace Label input")
	}
	// Sample top border stroke inside Input wrapper (parent row sits ~1px above TextInput inner rect).
	sampleBorder := func() [4]uint8 {
		img := tt.Image()
		bg := theme.Dark(theme.PresetLavender).BgCanvas
		pxX := int(r.X + r.W/2)
		for y := int(r.Y) - 6; y <= int(r.Y)+4; y++ {
			if y < 0 || y >= img.Bounds().Dy() {
				continue
			}
			c := img.RGBAAt(pxX, y)
			if c.R != bg.R || c.G != bg.G || c.B != bg.B {
				return [4]uint8{c.R, c.G, c.B, c.A}
			}
		}
		return [4]uint8{}
	}

	// 1. Focus the input while pointer is away.
	if err := tt.Click("Workspace Label"); err != nil {
		t.Fatalf("click Workspace Label: %v", err)
	}
	tt.MoveTo(ui.Point{X: 380, Y: 180})
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !tt.Focused("Workspace Label") {
		t.Fatalf("expected Workspace Label to be focused")
	}
	focusedAwayBorder := sampleBorder()

	// 2. Hover over the focused input: border color should stay focused Accent (not revert to BorderStrong).
	if err := tt.Hover("Workspace Label"); err != nil {
		t.Fatalf("hover Workspace Label: %v", err)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !tt.Focused("Workspace Label") {
		t.Fatalf("expected Workspace Label to remain focused while hovered")
	}
	focusedHoverBorder := sampleBorder()

	if focusedAwayBorder != focusedHoverBorder {
		t.Fatalf("expected focused border color to remain unchanged on hover: away=%v hover=%v", focusedAwayBorder, focusedHoverBorder)
	}
	assertCleanReactiveGraph(t, tt)
}

func TestNestedScrollContainScroll(t *testing.T) {
	rows := make([]testRow, 30)
	for i := range rows {
		rows[i] = testRow{ID: i + 1, Name: fmt.Sprintf("Row %02d", i+1)}
	}
	rowSig := ui.NewSignalFunc(rows, nil)

	mountNested := func(outerScroll, innerScroll *ui.ScrollState) *ui.Tester {
		return ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Scroll().
				TrackScroll(outerScroll).
				Style(s.Width(s.Fill), s.Height(s.Fill)).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(180))
						yui.Table(rowSig, func(r testRow) int { return r.ID }, []ui.TableColumn{
							{Title: "Item", Width: 200},
						}, func(r testRow, _ int) {
							ui.Text(r.Name)
						}).TrackScroll(innerScroll).Height(180).FillWidth()
						ui.Box().Style(s.Width(s.Fill), s.Height(800))
					})
				})
		}, 500, 420)
	}

	t.Run("anti-overscroll", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		innerScroll := ui.NewScrollState()
		tt := mountNested(outerScroll, innerScroll)
		defer tt.Close()

		tt.Frame()
		tblRect, ok := tt.Find("Row 01")
		if !ok {
			t.Fatalf("expected Row 01 in inner table")
		}
		innerPt := ui.Point{X: tblRect.X + tblRect.W/2, Y: tblRect.Y + 40}

		// Scroll inner table downward past its bottom in one gesture (防滚穿): outer must stay at 0.
		tt.MoveTo(innerPt)
		tt.Frame()
		for range 16 {
			tt.Wheel(innerPt, 0, 120, false, 0)
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
		}
		if innerScroll.Y() <= 1 {
			t.Fatalf("expected inner Table to scroll downward, got innerScroll.Y=%v", innerScroll.Y())
		}
		if outerScroll.Y() > 1 {
			t.Fatalf("anti-overscroll (防滚穿) failed: outer ScrollView moved to Y=%v while scrolling inner Table", outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("anti-roll-in", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		innerScroll := ui.NewScrollState()
		tt := mountNested(outerScroll, innerScroll)
		defer tt.Close()

		tt.Frame()
		outerPt := ui.Point{X: 250, Y: 60}

		// Trigger outer scroll from top, wait 200ms + Frame so its 150ms glide settles
		// while still staying within the 460ms gesture window.
		tt.MoveTo(outerPt)
		tt.Frame()
		tt.Wheel(outerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		yBeforeRollIn := outerScroll.Y()
		if yBeforeRollIn <= 1 {
			t.Fatalf("expected outer ScrollView to scroll initially, got Y=%v", yBeforeRollIn)
		}
		if innerScroll.Y() != 0 {
			t.Fatalf("expected inner Table to start at top (Y=0), got Y=%v", innerScroll.Y())
		}

		// Drift pointer onto inner Table at its scrolled position and keep scrolling down
		// within the active gesture window -> inner must stay at 0 and outer must keep moving.
		tblRect, ok := tt.Find("Row 01")
		if !ok {
			t.Fatalf("expected Row 01 in inner table after initial outer scroll")
		}
		innerPt := ui.Point{X: tblRect.X + tblRect.W/2, Y: tblRect.Y + 40}
		tt.MoveTo(innerPt)
		tt.Wheel(innerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		if innerScroll.Y() != 0 {
			t.Fatalf("anti-roll-in (防滚入) failed: inner Table stole scroll to Y=%v", innerScroll.Y())
		}
		if outerScroll.Y() <= yBeforeRollIn+20 {
			t.Fatalf("anti-roll-in (防滚入) failed: outer Y stayed %v -> %v", yBeforeRollIn, outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})
}

func TestExternalSignalSetAndLiveThemeNonButton(t *testing.T) {
	darkMode := ui.NewSignal(false)
	disSig := ui.NewSignal(false)
	cbSig := ui.NewSignal(false)
	swSig := ui.NewSignal(true)
	txtSig := ui.NewSignal("initial")
	badgeSig := ui.NewSignal("v1")
	sliderSig := ui.NewSignal(0.25)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Watch(darkMode.Get, func(light, _ bool) {
			if light {
				theme.Apply(theme.Light(theme.PresetSakura))
			} else {
				theme.Apply(theme.Dark(theme.PresetLavender))
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			yui.Badge(badgeSig)
			yui.Checkbox(cbSig, "Enable option").Disabled(disSig)
			yui.Switch(swSig, "Live toggle").Disabled(disSig)
			yui.Input(txtSig).Label("External text").Disabled(disSig).Width(220)
			yui.Slider(sliderSig, 0, 1).Disabled(disSig).Width(220)
			yui.Alert("Status", txtSig)
		})
	}, 480, 420)
	defer tt.Close()

	tt.Frame()

	// Mutate signals outside any component/view scope, then re-frame.
	disSig.Set(true)
	cbSig.Set(true)
	swSig.Set(false)
	txtSig.Set("updated-externally")
	badgeSig.Set("v2")
	sliderSig.Set(0.75)
	tt.Frame()

	if !tt.HasText("v2") || !tt.HasText("updated-externally") {
		t.Fatalf("expected external signal updates on non-button widgets to render")
	}

	// Switch theme live via external signal write and re-enable Checkbox.
	darkMode.Set(true)
	tt.Frame()

	disSig.Set(false)
	tt.Frame()
	if err := tt.Click("Enable option"); err != nil {
		t.Fatalf("click Checkbox after re-enabling externally: %v", err)
	}
	tt.Frame()
	if cbSig.Peek() {
		t.Fatalf("expected Checkbox click after re-enabling to toggle cbSig to false")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestStaticCodeViewAndEditTableZeroStaticEffects(t *testing.T) {
	staticRows := []testEditRow{
		{ID: 1, Enabled: ui.NewSignal(true), Key: ui.NewSignal("ENV")},
		{ID: 2, Enabled: ui.NewSignal(false), Key: ui.NewSignal("PORT")},
	}

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(10)).Children(func() {
			yui.CodeView("hello\nworld", yui.LangPlain).Title("Static").Height(100)
			yui.EditTable(
				staticRows,
				func(r testEditRow) uint64 { return r.ID },
				[]yui.EditColumn{{Title: "Key", Grow: 1, MinWidth: 120}},
				func(r testEditRow) yui.EditRowMeta {
					return yui.EditRowMeta{Key: r.ID, Enabled: r.Enabled}
				},
				func(r testEditRow, _ int) {
					yui.InlineInput(r.Key).Label("Key")
				},
			)
		})
	}, 640, 420)
	defer tt.Close()

	tt.Frame()
	assertCleanReactiveGraph(t, tt)
}

func TestTableRowMenuConditional(t *testing.T) {
	rows := ui.NewSignalFunc([]testRow{
		{ID: 1, Name: "Row 01"},
		{ID: 2, Name: "Row 02"},
	}, nil)

	t.Run("without RowMenu", func(t *testing.T) {
		sel := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			ui.Column().Style(s.Width(s.Fill), s.Height(200), s.Padding(8)).Children(func() {
				yui.Table(
					rows,
					func(r testRow) int { return r.ID },
					[]ui.TableColumn{{Title: "Name", Width: 200}},
					func(r testRow, _ int) { ui.Text(r.Name) },
				).Select(sel)
			})
		}, 400, 260)
		defer tt.Close()

		tt.Frame()
		if err := tt.RightClick("Row 01"); err != nil {
			t.Fatalf("right click Row 01: %v", err)
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		if got := sel.Peek(); got != 0 {
			t.Fatalf("expected right click without RowMenu not to select row, got sel=%d", got)
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("with RowMenu", func(t *testing.T) {
		sel := ui.NewSignal(0)
		clicked := 0
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			ui.Column().Style(s.Width(s.Fill), s.Height(200), s.Padding(8)).Children(func() {
				yui.Table(
					rows,
					func(r testRow) int { return r.ID },
					[]ui.TableColumn{{Title: "Name", Width: 200}},
					func(r testRow, _ int) { ui.Text(r.Name) },
				).Select(sel).RowMenu(func(m *yui.MenuScope, item testRow) {
					m.Item("Inspect "+item.Name, func() { clicked = item.ID })
				})
			})
		}, 400, 260)
		defer tt.Close()

		tt.Frame()
		if err := tt.RightClick("Row 01"); err != nil {
			t.Fatalf("right click Row 01: %v", err)
		}
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if got := sel.Peek(); got != 1 {
			t.Fatalf("expected right click with RowMenu to select row 1, got %d", got)
		}
		if err := tt.Click("Inspect Row 01"); err != nil {
			t.Fatalf("click RowMenu item: %v", err)
		}
		tt.Advance(120 * time.Millisecond)
		tt.Frame()
		if clicked != 1 {
			t.Fatalf("expected RowMenu item click to set clicked=1, got %d", clicked)
		}
		assertCleanReactiveGraph(t, tt)
	})
}

func TestTypedNilGetterSafety(t *testing.T) {
	var nilStrSig *ui.Signal[string]
	var nilBoolSig *ui.Signal[bool]
	var nilFloatSig *ui.Signal[float64]
	var nilIconSig *ui.Signal[*ui.SVG]
	var nilStrFn func() string
	var nilRowsSig *ui.Signal[[]yui.ScheduleEvent]
	txt := ui.NewSignal("ok")
	selDate := ui.NewSignal(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			yui.Button("Btn").Icon(nilIconSig).Disabled(nilBoolSig)
			yui.Badge("Tag").Icon(nilIconSig)
			yui.Input(txt).Placeholder(nilStrSig).Prefix(nilStrFn).Disabled(nilBoolSig).Width(200)
			yui.Progress(nilFloatSig)
			yui.CodeView(nilStrSig, yui.LangPlain).Height(64)
			yui.Field(nilStrSig, nilStrFn, nilBoolSig, func() {
				ui.Text("Inside field")
			})
			yui.Schedule(selDate, nilRowsSig)
		})
	}, 640, 520)
	defer tt.Close()

	tt.Frame()
	if !tt.HasText("Inside field") {
		t.Fatalf("expected Field child to render safely with typed-nil getters")
	}
	assertCleanReactiveGraph(t, tt)
}

func TestNestedScrollCodeEditorContainAndGlide(t *testing.T) {
	var codeBody string
	for i := 1; i <= 50; i++ {
		codeBody += fmt.Sprintf("line %02d\n", i)
	}

	mountNested := func(outerScroll, innerScroll *ui.ScrollState) *ui.Tester {
		codeSig := ui.NewSignal(codeBody)
		return ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Scroll().
				TrackScroll(outerScroll).
				Style(s.Width(s.Fill), s.Height(s.Fill)).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(180))
						yui.CodeEditor(codeSig, yui.LangPlain).
							Title("editor.txt").
							TrackScroll(innerScroll).
							Height(160).
							FillWidth()
						ui.Box().Style(s.Width(s.Fill), s.Height(800))
					})
				})
		}, 500, 420)
	}

	t.Run("wheel-glide-and-anti-overscroll", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		innerScroll := ui.NewScrollState()
		tt := mountNested(outerScroll, innerScroll)
		defer tt.Close()

		tt.Frame()
		hdrRect, ok := tt.Find("editor.txt")
		if !ok {
			t.Fatalf("expected editor.txt header")
		}
		innerPt := ui.Point{X: hdrRect.X + 40, Y: hdrRect.Y + 64}

		tt.MoveTo(innerPt)
		tt.Frame()
		tt.Wheel(innerPt, 0, 120, false, 0)
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		midY := innerScroll.Y()

		tt.Advance(180 * time.Millisecond)
		tt.Frame()
		settledY := innerScroll.Y()

		if midY <= 1 || midY >= settledY-5 {
			t.Fatalf("expected smooth 150ms wheel glide inside CodeEditor at 40ms: midY=%v settledY=%v", midY, settledY)
		}

		// Wait past gesture window then scroll past bottom in a single gesture (防滚穿).
		tt.Advance(600 * time.Millisecond)
		for range 20 {
			tt.Wheel(innerPt, 0, 120, false, 0)
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
		}
		if innerScroll.Y() <= settledY {
			t.Fatalf("expected CodeEditor to continue scrolling downward: settledY=%v now=%v", settledY, innerScroll.Y())
		}
		if outerScroll.Y() > 1 {
			t.Fatalf("anti-overscroll (防滚穿) failed on CodeEditor: outerScroll.Y=%v", outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("anti-roll-in", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		innerScroll := ui.NewScrollState()
		tt := mountNested(outerScroll, innerScroll)
		defer tt.Close()

		tt.Frame()
		outerPt := ui.Point{X: 250, Y: 60}
		tt.MoveTo(outerPt)
		tt.Frame()
		tt.Wheel(outerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		yBeforeRollIn := outerScroll.Y()
		if yBeforeRollIn <= 1 || innerScroll.Y() != 0 {
			t.Fatalf("expected outer scrolled and inner at top: outer=%v inner=%v", yBeforeRollIn, innerScroll.Y())
		}

		hdrRect, ok := tt.Find("editor.txt")
		if !ok {
			t.Fatalf("expected editor.txt header after outer scroll")
		}
		innerPt := ui.Point{X: hdrRect.X + 40, Y: hdrRect.Y + 64}
		tt.MoveTo(innerPt)
		tt.Wheel(innerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		if innerScroll.Y() != 0 {
			t.Fatalf("anti-roll-in (防滚入) failed on CodeEditor: innerScroll.Y=%v", innerScroll.Y())
		}
		if outerScroll.Y() <= yBeforeRollIn+20 {
			t.Fatalf("anti-roll-in (防滚入) failed: outer Y stayed %v -> %v", yBeforeRollIn, outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("short-textarea-click-below-focuses", func(t *testing.T) {
		txt := ui.NewSignal("short")
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				yui.TextArea(txt).Label("Short Area").Height(160).FillWidth()
			})
		}, 400, 240)
		defer tt.Close()

		tt.Frame()
		r, ok := tt.Find("Short Area")
		if !ok {
			t.Fatalf("expected Short Area")
		}
		tt.ClickAt(ui.Point{X: r.X + 40, Y: r.Y + r.H - 12})
		tt.Frame()
		if !tt.Focused("Short Area") {
			t.Fatalf("expected clicking whitespace below short text in TextArea to focus it")
		}
		assertCleanReactiveGraph(t, tt)
	})
}

func TestScrollWheelMidGlideReverse(t *testing.T) {
	sc := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		yui.Scroll().
			TrackScroll(sc).
			Style(s.Width(s.Fill), s.Height(s.Fill)).
			Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1600), s.NoShrink(true))
			})
	}, 400, 320)
	defer tt.Close()

	tt.Frame()
	sc.ScrollTo(0, 200)
	tt.Frame()
	tt.Advance(600 * time.Millisecond)
	if sc.Y() != 200 {
		t.Fatalf("expected initial scroll at 200, got %v", sc.Y())
	}

	pt := ui.Point{X: 200, Y: 150}
	tt.MoveTo(pt)
	tt.Wheel(pt, 0, 120, false, 0)
	tt.Advance(40 * time.Millisecond)
	tt.Frame()

	yAtReverse := sc.Y()
	if yAtReverse <= 205 || yAtReverse >= 315 {
		t.Fatalf("expected mid-glide position between 205 and 315, got %v", yAtReverse)
	}

	// Reverse direction mid-glide: old track must stop cleanly without overshooting forward.
	tt.Wheel(pt, 0, -120, false, 0)
	tt.Advance(32 * time.Millisecond)
	tt.Frame()
	if y1 := sc.Y(); y1 > yAtReverse+1 {
		t.Fatalf("expected no forward overshoot 32ms after reverse: yAtReverse=%v got=%v", yAtReverse, y1)
	}

	tt.Advance(32 * time.Millisecond)
	tt.Frame()
	if y2 := sc.Y(); y2 > yAtReverse+1 {
		t.Fatalf("expected no forward overshoot 64ms after reverse: yAtReverse=%v got=%v", yAtReverse, y2)
	}

	tt.Advance(160 * time.Millisecond)
	tt.Frame()
	if yEnd := sc.Y(); yEnd >= yAtReverse-40 {
		t.Fatalf("expected reversed glide to settle well below yAtReverse (%v), got %v", yAtReverse, yEnd)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestTextAreaDefaultHeightScrolls(t *testing.T) {
	t.Run("default-height-scrolls", func(t *testing.T) {
		var longBody string
		for i := 1; i <= 40; i++ {
			longBody += fmt.Sprintf("notes line %02d\n", i)
		}
		txt := ui.NewSignal(longBody)
		sc := ui.NewScrollState()
		var taSize ui.Reader[ui.Size]

		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
				ta := yui.TextArea(txt).Label("Default Area").TrackScroll(sc).FillWidth()
				taSize = ta.Element().Size()
			})
		}, 420, 400)
		defer tt.Close()

		tt.Frame()
		h := taSize.Peek().Height
		if h < 84 || h > 92 {
			t.Fatalf("expected default TextArea viewport height constrained near 88, got %v", h)
		}
		if sc.MaxY() <= 100 {
			t.Fatalf("expected overflowing TextArea to be scrollable (MaxY > 100), got MaxY=%v", sc.MaxY())
		}

		r, ok := tt.Find("Default Area")
		if !ok {
			t.Fatalf("expected Default Area")
		}
		pt := ui.Point{X: r.X + 40, Y: r.Y + 40}
		tt.MoveTo(pt)
		tt.Wheel(pt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		if sc.Y() <= 20 {
			t.Fatalf("expected wheel on default-height TextArea to scroll down, got Y=%v", sc.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("size-overrides", func(t *testing.T) {
		var szH, szFill, szGrow ui.Reader[ui.Size]
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				szH = yui.TextArea(ui.NewSignal("a")).Height(140).FillWidth().Element().Size()
				ui.Box().Style(s.Width(s.Fill), s.Height(200)).Children(func() {
					szFill = yui.TextArea(ui.NewSignal("b")).Fill().Element().Size()
				})
				ui.Column().Style(s.Width(s.Fill), s.Height(240)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(40), s.NoShrink(true))
					szGrow = yui.TextArea(ui.NewSignal("c")).Grow(1).FillWidth().Element().Size()
				})
			})
		}, 420, 660)
		defer tt.Close()

		tt.Frame()
		if got := szH.Peek().Height; got != 140 {
			t.Fatalf("expected .Height(140) -> H=140, got %v", got)
		}
		if got := szFill.Peek().Height; got != 200 {
			t.Fatalf("expected .Fill() -> H=200, got %v", got)
		}
		if got := szGrow.Peek().Height; got != 200 {
			t.Fatalf("expected .Grow(1) -> H=200, got %v", got)
		}
		assertCleanReactiveGraph(t, tt)
	})
}
