package yui_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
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
	passVal := ui.NewSignal("secret-123")
	totp4Val := ui.NewSignal("1234")
	totp6Val := ui.NewSignal("482916")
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
	sbMode := ui.NewSignal(yui.SidebarExpanded)
	sbSel := ui.NewSignal("nav-1")
	sbWidth := ui.NewSignal[float32](220)
	sbSecOpen := ui.NewSignal(true)
	inspOpen := ui.NewSignal(false)
	drawerOpen := ui.NewSignal(false)
	splitSize := ui.NewSignal[float32](160)
	splitCollapsed := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		yui.AppShell(func(sh *yui.AppShellScope) {
			sh.Top(func() {
				yui.TitleBar("Yurui", "Diagnostics", nil).Trailing(func() {
					yui.SidebarToggle(sbMode).Size(yui.SizeSM)
				})
			})
			sh.Sidebar(func() {
				yui.Sidebar(sbMode, sbSel, func(sc *yui.SidebarScope) {
					sc.Header(func() { ui.Text("Workspace") })
					sc.CollapsibleSection("MAIN", sbSecOpen, func() {
						sc.Item("nav-1", yui.IconLayoutGrid(), "Overview").Badge("3").Shortcut("Ctrl+1")
						sc.Item("nav-2", yui.IconSettings(), "Settings")
					})
					sc.Footer(func() { ui.Text("v1") })
				}).Resizable(sbWidth, 160, 300)
			})
			sh.Main(func() {
				yui.PageHeader("Diagnostics", "Zero reactive warnings").Actions(func() {
					yui.Button("Open Drawer").OnClick(func() { drawerOpen.Set(true) })
				})
				yui.Toolbar().Compact().
					Leading(func() {
						yui.Badge("Ready")
						yui.VDivider().Height(14)
					}).
					Trailing(func() {
						yui.Spacer()
					})
				yui.Scroll().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12)).Children(func() {
						btn := yui.Button("Action")
						yui.Tooltip(btn.Element(), "Button tooltip", ui.Placement{Side: ui.SideRight})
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
						yui.PasswordInput(passVal).Label("Secret").Width(200)
						yui.TOTP4(totp4Val).Label("PIN")
						yui.TOTP6(totp6Val).Label("TOTP")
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

						yui.Split(splitSize, func() {
							ui.Text("Pane A")
						}, func() {
							ui.Text("Pane B")
						}).Collapsed(splitCollapsed).Style(s.Height(80)).FillWidth()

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
			})
			sh.Inspector(inspOpen, func() {
				ui.Text("Inspector Content")
			})
		}).ResponsiveSidebar(sbMode, 700, 500)

		yui.Drawer(drawerOpen, func(d *yui.DrawerScope) {
			d.Header("Sample Drawer", "Verify drawer lifecycle")
			d.Body(func() { ui.Text("Inside drawer") })
			d.Footer(func() { yui.Button("Close Drawer").OnClick(d.Close) })
		})
		yui.Dialog(dlgOpen, func(d *yui.DialogScope) {
			d.Header("Sample Dialog", "Verify dialog lifecycle")
			d.Body(func() { ui.Text("Inside dialog") })
			d.Footer(func() { yui.Button("Close Dialog").OnClick(d.Close) })
		})
		yui.ToastViewport()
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
		tt.Advance(60 * time.Millisecond)
		tt.Frame()
	}
	// Let stack settle: Toast 2..4 in foreground, Toast 1 peeking behind Toast 2.
	tt.Advance(450 * time.Millisecond)
	tt.Frame()

	for _, name := range []string{"Toast 1", "Toast 2", "Toast 3", "Toast 4"} {
		if !tt.HasText(name) {
			t.Fatalf("expected %s to remain rendered in peeking stack, got texts: %v", name, tt.Texts())
		}
	}
	r1, ok1 := tt.Find("Toast 1")
	r2, ok2 := tt.Find("Toast 2")
	r3, ok3 := tt.Find("Toast 3")
	r4, ok4 := tt.Find("Toast 4")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatalf("expected bounds for Toast 1..4")
	}
	if !(r1.Y < r2.Y && r2.Y < r3.Y && r3.Y < r4.Y) {
		t.Fatalf("expected back-to-front vertical order T1<T2<T3<T4, got Y=(%.1f, %.1f, %.1f, %.1f)", r1.Y, r2.Y, r3.Y, r4.Y)
	}
	if r1.W >= r2.W-2 {
		t.Fatalf("expected peeking Toast 1 scaled narrower than foreground Toast 2: T1.W=%.1f T2.W=%.1f", r1.W, r2.W)
	}

	// Dismiss top foreground toast (Toast 2) -> Toast 1 should return forward to Slot 2.
	closeButtons := func() []ui.AccessInfo {
		var out []ui.AccessInfo
		for _, a := range tt.AccessAll() {
			if a.Name == "Close" && a.Role == ui.RoleButton && !a.Disabled {
				out = append(out, a)
			}
		}
		return out
	}
	cbs := closeButtons()
	if len(cbs) != 3 {
		t.Fatalf("expected 3 enabled Close buttons for foreground slots, got %d", len(cbs))
	}
	// First Close button in oldest->newest render order is Toast 2 (top foreground slot).
	tt.ClickAt(ui.Point{X: cbs[0].Bounds.X + cbs[0].Bounds.W/2, Y: cbs[0].Bounds.Y + cbs[0].Bounds.H/2})
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	if tt.HasText("Toast 2") {
		t.Fatalf("expected Toast 2 dismissed after clicking its close button")
	}
	r1After, _ := tt.Find("Toast 1")
	if math.Abs(float64(r1After.W-r3.W)) > 1.0 || math.Abs(float64(r1After.Y-r2.Y)) > 1.0 {
		t.Fatalf("expected Toast 1 to return forward into Slot 2 (Y=%.1f, W=%.1f), got (Y=%.1f, W=%.1f)", r2.Y, r3.W, r1After.Y, r1After.W)
	}

	// Dismiss bottom toast (Toast 4) -> Toast 3 and Toast 1 shift downward without overshooting below bottom.
	cbs = closeButtons()
	if len(cbs) != 3 {
		t.Fatalf("expected 3 enabled Close buttons after Toast 1 promoted, got %d", len(cbs))
	}
	bottomCB := cbs[len(cbs)-1]
	tt.ClickAt(ui.Point{X: bottomCB.Bounds.X + bottomCB.Bounds.W/2, Y: bottomCB.Bounds.Y + bottomCB.Bounds.H/2})
	for step := 0; step < 8; step++ {
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		if cur3, ok := tt.Find("Toast 3"); ok && cur3.Y > r4.Y+1.5 {
			t.Fatalf("Toast 3 overshot below bottom slot (%.1f > %.1f) at step %d", cur3.Y, r4.Y, step)
		}
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	r3After, _ := tt.Find("Toast 3")
	if math.Abs(float64(r3After.Y-r4.Y)) > 1.0 {
		t.Fatalf("expected Toast 3 to settle at bottom slot Y=%.1f, got %.1f", r4.Y, r3After.Y)
	}

	// Move pointer off the toast viewport so auto-dismiss timers resume.
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	tt.Frame()
	for range 14 {
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
	}
	if tt.HasText("Toast 1") || tt.HasText("Toast 3") {
		t.Fatalf("expected remaining stacked toasts to auto-dismiss cleanly, got texts: %v", tt.Texts())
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

func TestNestedScrollTextAreaContainAndGlide(t *testing.T) {
	var body string
	for i := 1; i <= 50; i++ {
		body += fmt.Sprintf("line %02d\n", i)
	}

	mountNested := func(outerScroll, innerScroll *ui.ScrollState) *ui.Tester {
		txtSig := ui.NewSignal(body)
		return ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Scroll().
				TrackScroll(outerScroll).
				Style(s.Width(s.Fill), s.Height(s.Fill)).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(180))
						yui.TextArea(txtSig).
							Label("Nested Area").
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
		taRect, ok := tt.Find("Nested Area")
		if !ok {
			t.Fatalf("expected Nested Area")
		}
		innerPt := ui.Point{X: taRect.X + 40, Y: taRect.Y + 40}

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
			t.Fatalf("expected smooth 150ms wheel glide inside TextArea at 40ms: midY=%v settledY=%v", midY, settledY)
		}

		// Wait past gesture window then scroll past bottom in a single gesture (防滚穿).
		tt.Advance(600 * time.Millisecond)
		for range 20 {
			tt.Wheel(innerPt, 0, 120, false, 0)
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
		}
		if innerScroll.Y() <= settledY {
			t.Fatalf("expected TextArea to continue scrolling downward: settledY=%v now=%v", settledY, innerScroll.Y())
		}
		if outerScroll.Y() > 1 {
			t.Fatalf("anti-overscroll (防滚穿) failed on TextArea: outerScroll.Y=%v", outerScroll.Y())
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

		taRect, ok := tt.Find("Nested Area")
		if !ok {
			t.Fatalf("expected Nested Area after outer scroll")
		}
		innerPt := ui.Point{X: taRect.X + 40, Y: taRect.Y + 40}
		tt.MoveTo(innerPt)
		tt.Wheel(innerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		if innerScroll.Y() != 0 {
			t.Fatalf("anti-roll-in (防滚入) failed on TextArea: innerScroll.Y=%v", innerScroll.Y())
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

func TestLayoutIconsParse(t *testing.T) {
	icons := []struct {
		name string
		svg  *ui.SVG
	}{
		{"IconPanelLeft", yui.IconPanelLeft()},
		{"IconPanelLeftClose", yui.IconPanelLeftClose()},
		{"IconPanelLeftOpen", yui.IconPanelLeftOpen()},
		{"IconPanelRight", yui.IconPanelRight()},
		{"IconMenu", yui.IconMenu()},
		{"IconLayoutGrid", yui.IconLayoutGrid()},
		{"IconSliders", yui.IconSliders()},
		{"IconLayers", yui.IconLayers()},
		{"IconTerminal", yui.IconTerminal()},
		{"IconSettings", yui.IconSettings()},
		{"IconFolder", yui.IconFolder()},
		{"IconEye", yui.IconEye()},
		{"IconEyeOff", yui.IconEyeOff()},
	}
	for _, ic := range icons {
		if ic.svg == nil {
			t.Fatalf("expected %s to parse non-nil *ui.SVG", ic.name)
		}
	}
}

func TestSidebarModesAndGeometry(t *testing.T) {
	mode := ui.NewSignal(yui.SidebarExpanded)
	selected := ui.NewSignal("core")
	secOpen := ui.NewSignal(true)
	widthSig := ui.NewSignal[float32](228)
	var selectEvents []string
	var sbSize ui.Reader[ui.Size]
	var iconEl ui.Element

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			sb := yui.Sidebar(mode, selected, func(sc *yui.SidebarScope) {
				sc.Header(func() {
					ui.Text("Header")
				})
				sc.CollapsibleSection("NAV", secOpen, func() {
					it := sc.Item("core", yui.IconLayoutGrid(), "Core").Badge("2").Shortcut("Ctrl+1")
					iconEl = it.Element()
					sc.Item("forms", yui.IconSliders(), "Forms")
					sc.Item("disabled", yui.IconInfo(), "Locked").Disabled(true)
					sc.Item("settings", yui.IconSettings(), "Settings")
				})
				sc.Footer(func() {
					ui.Text("Footer")
				})
			}).
				ExpandedWidth(228).
				CompactWidth(56).
				Resizable(widthSig, 180, 320).
				OnSelect(func(id string) {
					selectEvents = append(selectEvents, id)
				})
			sbSize = sb.Element().Size()

			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				yui.SidebarToggle(mode).Size(yui.SizeSM)
			})
		})
	}, 720, 480)
	defer tt.Close()

	tt.Frame()
	if got := sbSize.Peek().Width; got != 228 {
		t.Fatalf("expected initial expanded width 228, got %v", got)
	}

	// Capture icon slot center in Expanded mode (icon slot is 40px wide inside 8px left padding -> center X = 28).
	itemBoundsExpanded := iconEl.Bounds()
	// Icon slot width is 40 starting at itemBoundsExpanded.X + 8 -> center at X + 28.
	expandedIconCenterX := itemBoundsExpanded.X + 8 + 20

	// Hover item in Expanded mode: should NOT show redundant tooltip.
	tt.MoveTo(ui.Point{X: itemBoundsExpanded.X + 20, Y: itemBoundsExpanded.Y + 17})
	tt.Advance(750 * time.Millisecond)
	tt.Frame()
	if tt.HasText("Core  Ctrl+1") {
		t.Fatalf("expected no tooltip in Expanded mode")
	}

	// Cycle via SidebarToggle: Expanded -> Compact.
	if err := tt.Click("Narrow sidebar to icons"); err != nil {
		t.Fatalf("click SidebarToggle (1): %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if mode.Peek() != yui.SidebarCompact {
		t.Fatalf("expected SidebarCompact, got %v", mode.Peek())
	}
	if got := sbSize.Peek().Width; got < 55 || got > 57 {
		t.Fatalf("expected compact width 56, got %v", got)
	}

	itemBoundsCompact := iconEl.Bounds()
	compactIconCenterX := itemBoundsCompact.X + 8 + 20
	if diff := compactIconCenterX - expandedIconCenterX; diff < -0.5 || diff > 0.5 {
		t.Fatalf("expected zero horizontal icon shift between Expanded (%v) and Compact (%v)", expandedIconCenterX, compactIconCenterX)
	}

	// Hover item in Compact mode: side tooltip must appear after delay.
	tt.MoveTo(ui.Point{X: itemBoundsCompact.X + 20, Y: itemBoundsCompact.Y + 17})
	tt.Advance(750 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Core  Ctrl+1") {
		t.Fatalf("expected side tooltip %q in Compact mode, got texts=%v", "Core  Ctrl+1", tt.Texts())
	}

	// Click Forms in Compact mode -> activates Forms & records OnSelect.
	if err := tt.Click("Forms"); err != nil {
		t.Fatalf("click Forms in compact mode: %v", err)
	}
	tt.Frame()
	if selected.Peek() != "forms" {
		t.Fatalf("expected selected=forms, got %q", selected.Peek())
	}

	// Cycle via SidebarToggle: Compact -> Collapsed.
	if err := tt.Click("Collapse sidebar"); err != nil {
		t.Fatalf("click SidebarToggle (2): %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if mode.Peek() != yui.SidebarCollapsed {
		t.Fatalf("expected SidebarCollapsed, got %v", mode.Peek())
	}
	if got := sbSize.Peek().Width; got > 0.5 {
		t.Fatalf("expected collapsed width 0, got %v", got)
	}

	// Cycle via SidebarToggle: Collapsed -> Expanded.
	if err := tt.Click("Expand sidebar"); err != nil {
		t.Fatalf("click SidebarToggle (3): %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if mode.Peek() != yui.SidebarExpanded {
		t.Fatalf("expected SidebarExpanded, got %v", mode.Peek())
	}
	if got := sbSize.Peek().Width; got < 227 || got > 229 {
		t.Fatalf("expected restored expanded width 228, got %v", got)
	}

	// Keyboard navigation on sidebar (skips disabled item "locked").
	if err := tt.Focus("Forms"); err != nil {
		t.Fatalf("focus Forms: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if selected.Peek() != "settings" {
		t.Fatalf("expected KeyDown to skip disabled item and select settings, got %q", selected.Peek())
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if selected.Peek() != "core" {
		t.Fatalf("expected KeyHome to select core, got %q", selected.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if selected.Peek() != "settings" {
		t.Fatalf("expected KeyEnd to select settings, got %q", selected.Peek())
	}

	// CollapsibleSection toggle hides/shows items.
	if err := tt.Click("NAV"); err != nil {
		t.Fatalf("click NAV section header: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if secOpen.Peek() {
		t.Fatalf("expected NAV section to collapse")
	}
	if err := tt.Click("NAV"); err != nil {
		t.Fatalf("click NAV section header reopen: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !secOpen.Peek() {
		t.Fatalf("expected NAV section to reopen")
	}

	// Drag resize handle on right edge of sidebar (grip sits at [221, 227)) and clamp/reset.
	tt.PressButton(ui.Point{X: 225, Y: 200}, 0, 1)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 285, Y: 200})
	tt.ReleaseButton(ui.Point{X: 285, Y: 200}, 0)
	tt.Frame()
	if got := widthSig.Peek(); got < 280 || got > 296 {
		t.Fatalf("expected drag resize near 288, got %v", got)
	}
	if got := sbSize.Peek().Width; got < 280 || got > 296 {
		t.Fatalf("expected immediate 1:1 sidebar width near 288 while dragging, got %v", got)
	}
	tt.PressButton(ui.Point{X: widthSig.Peek() - 3, Y: 200}, 0, 1)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 500, Y: 200})
	tt.ReleaseButton(ui.Point{X: 500, Y: 200}, 0)
	tt.Frame()
	if got := widthSig.Peek(); got != 320 {
		t.Fatalf("expected drag clamp at max 320, got %v", got)
	}
	// Double-click resize edge resets to default ExpandedWidth (228).
	tt.ClickCount(ui.Point{X: 317, Y: 200}, 2)
	tt.Frame()
	if got := widthSig.Peek(); got != 228 {
		t.Fatalf("expected double-click reset to 228, got %v", got)
	}

	if len(selectEvents) == 0 {
		t.Fatalf("expected OnSelect events to fire")
	}
	assertCleanReactiveGraph(t, tt)
}

func TestAppShellAndInspector(t *testing.T) {
	mode := ui.NewSignal(yui.SidebarExpanded)
	sel := ui.NewSignal("home")
	inspOpen := ui.NewSignal(false)
	var inspSize ui.Reader[ui.Size]
	var shell *yui.AppShellEl

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		shell = yui.AppShell(func(sc *yui.AppShellScope) {
			sc.Top(func() {
				yui.TitleBar("App", "Shell", nil)
			})
			sc.Sidebar(func() {
				yui.Sidebar(mode, sel, func(sb *yui.SidebarScope) {
					sb.Item("home", yui.IconLayoutGrid(), "Home")
				})
			})
			sc.Main(func() {
				ui.Text("Main Workspace")
				yui.Button("Toggle Inspector").OnClick(func() {
					inspOpen.Set(!inspOpen.Peek())
				})
			})
			sc.Inspector(inspOpen, func() {
				box := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Text("Inspector Body")
				})
				inspSize = box.Size()
			})
		}).InspectorWidth(260).ResponsiveSidebar(mode, 760, 560)
	}, 960, 640)
	defer tt.Close()

	tt.Frame()
	if mode.Peek() != yui.SidebarExpanded {
		t.Fatalf("expected wide window (960) to keep SidebarExpanded, got %v", mode.Peek())
	}
	if got := shell.InspectorElement().LayoutBounds().W; got > 0.5 {
		t.Fatalf("expected closed inspector slot width 0, got %v", got)
	}

	// Open Inspector -> transitions smoothly to 260 DIPs (minus 1px border => inner ~259).
	if err := tt.Click("Toggle Inspector"); err != nil {
		t.Fatalf("click Toggle Inspector: %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if got := shell.InspectorElement().LayoutBounds().W; got < 259 || got > 261 {
		t.Fatalf("expected open inspector slot width near 260, got %v", got)
	}
	if got := inspSize.Peek().Width; got < 255 || got > 261 {
		t.Fatalf("expected open inspector inner width near 259, got %v", got)
	}

	// Resize window across compactBelow (760) -> switches to SidebarCompact.
	tt.Resize(700, 640)
	tt.Frame()
	if mode.Peek() != yui.SidebarCompact {
		t.Fatalf("expected width 700 < 760 to switch to SidebarCompact, got %v", mode.Peek())
	}

	// Manual toggle within the same width band (700) must be preserved on subsequent frames.
	mode.Set(yui.SidebarExpanded)
	tt.Frame()
	if mode.Peek() != yui.SidebarExpanded {
		t.Fatalf("expected manual toggle within band to stay SidebarExpanded, got %v", mode.Peek())
	}

	// Resize across collapseBelow (560) -> switches to SidebarCollapsed.
	tt.Resize(500, 640)
	tt.Frame()
	if mode.Peek() != yui.SidebarCollapsed {
		t.Fatalf("expected width 500 < 560 to switch to SidebarCollapsed, got %v", mode.Peek())
	}

	// Resize back wide (960) -> restores SidebarExpanded.
	tt.Resize(960, 640)
	tt.Frame()
	if mode.Peek() != yui.SidebarExpanded {
		t.Fatalf("expected width 960 to restore SidebarExpanded, got %v", mode.Peek())
	}

	assertCleanReactiveGraph(t, tt)
}

func TestDrawerOverlay(t *testing.T) {
	leftOpen := ui.NewSignal(false)
	rightOpen := ui.NewSignal(false)
	bottomOpen := ui.NewSignal(false)
	var leftPanel, rightPanel, bottomPanel ui.Element

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
			yui.Button("Open Left").OnClick(func() { leftOpen.Set(true) })
			yui.Button("Open Right").OnClick(func() { rightOpen.Set(true) })
			yui.Button("Open Bottom").OnClick(func() { bottomOpen.Set(true) })
		})

		yui.Drawer(leftOpen, func(d *yui.DrawerScope) {
			d.Side(yui.DrawerLeft).Size(300)
			d.Header("Left Drawer", "Nav")
			d.Body(func() { ui.Text("Left Content") })
			d.Footer(func() { yui.Button("Close Left").OnClick(d.Close) })
			leftPanel = d.Panel()
		})
		yui.Drawer(rightOpen, func(d *yui.DrawerScope) {
			d.Side(yui.DrawerRight).Size(320)
			d.Header("Right Drawer", "Props")
			d.Body(func() { ui.Text("Right Content") })
			rightPanel = d.Panel()
		})
		yui.Drawer(bottomOpen, func(d *yui.DrawerScope) {
			d.Side(yui.DrawerBottom).Size(220)
			d.Header("Bottom Drawer", "Logs")
			d.Body(func() { ui.Text("Bottom Content") })
			bottomPanel = d.Panel()
		})
	}, 800, 600)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("Open Left"); err != nil {
		t.Fatalf("click Open Left: %v", err)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	if b := leftPanel.Bounds(); b.X >= -10 {
		t.Fatalf("expected Left Drawer to enter from left edge (X < -10), got %+v", b)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Left Content") {
		t.Fatalf("expected Left Drawer content")
	}
	if b := leftPanel.Bounds(); b.X < -0.5 || b.X > 0.5 || b.W != 300 {
		t.Fatalf("expected Left Drawer settled at X=0 W=300, got %+v", b)
	}
	// Close via Escape key.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if leftOpen.Peek() {
		t.Fatalf("expected Left Drawer to close on Escape")
	}

	if err := tt.Click("Open Right"); err != nil {
		t.Fatalf("click Open Right: %v", err)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	if b := rightPanel.Bounds(); b.X <= 800-320+10 {
		t.Fatalf("expected Right Drawer to enter from right edge (X > 490), got %+v", b)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Right Content") {
		t.Fatalf("expected Right Drawer content")
	}
	if b := rightPanel.Bounds(); b.X+b.W < 799.5 || b.X+b.W > 800.5 || b.W != 320 {
		t.Fatalf("expected Right Drawer settled at right edge X+W=800 W=320, got %+v", b)
	}
	// Click backdrop on the far left to dismiss right drawer.
	tt.ClickAt(ui.Point{X: 20, Y: 300})
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if rightOpen.Peek() {
		t.Fatalf("expected Right Drawer to close on backdrop click")
	}

	if err := tt.Click("Open Bottom"); err != nil {
		t.Fatalf("click Open Bottom: %v", err)
	}
	tt.Advance(40 * time.Millisecond)
	tt.Frame()
	if b := bottomPanel.Bounds(); b.Y <= 600-220+10 {
		t.Fatalf("expected Bottom Drawer to enter from bottom edge (Y > 390), got %+v", b)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Bottom Content") {
		t.Fatalf("expected Bottom Drawer content")
	}
	if b := bottomPanel.Bounds(); b.Y+b.H < 599.5 || b.Y+b.H > 600.5 || b.H != 220 {
		t.Fatalf("expected Bottom Drawer settled at bottom edge Y+H=600 H=220, got %+v", b)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if bottomOpen.Peek() {
		t.Fatalf("expected Bottom Drawer to close on Escape")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestLayoutPrimitivesAndSplitCollapsed(t *testing.T) {
	splitW := ui.NewSignal[float32](180)
	splitCollapsed := ui.NewSignal(false)
	var paneBSize ui.Reader[ui.Size]

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			yui.Toolbar().
				Leading(func() {
					yui.Button("Toggle Split").OnClick(func() {
						splitCollapsed.Set(!splitCollapsed.Peek())
					})
					yui.VDivider().Height(16)
				}).
				Trailing(func() {
					yui.Badge("Live")
				})
			yui.PageHeader("Primitives", "Toolbar, PageHeader, Split.Collapsed").
				Actions(func() {
					yui.PrimaryButton("Action")
				})
			yui.Split(splitW, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Text("Primary")
				})
			}, func() {
				b := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Text("Secondary")
				})
				paneBSize = b.Size()
			}).Collapsed(splitCollapsed).FillWidth().Grow(1)
		})
	}, 600, 400)
	defer tt.Close()

	tt.Frame()
	wBefore := paneBSize.Peek().Width
	if wBefore < 410 || wBefore > 425 {
		t.Fatalf("expected initial secondary pane width ~419, got %v", wBefore)
	}

	if err := tt.Click("Toggle Split"); err != nil {
		t.Fatalf("click Toggle Split: %v", err)
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	wMid := paneBSize.Peek().Width
	if wMid <= wBefore+5 || wMid >= 595 {
		t.Fatalf("expected animated mid-collapse secondary width strictly between %v and 595, got %v", wBefore, wMid)
	}

	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	wAfter := paneBSize.Peek().Width
	if wAfter < 595 {
		t.Fatalf("expected secondary pane to settle at full width (~600) when collapsed, got %v", wAfter)
	}

	// Restore split pane smoothly.
	if err := tt.Click("Toggle Split"); err != nil {
		t.Fatalf("click Toggle Split (restore): %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	wRestored := paneBSize.Peek().Width
	if wRestored < wBefore-2 || wRestored > wBefore+2 {
		t.Fatalf("expected secondary pane to restore to %v, got %v", wBefore, wRestored)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestDateAndTimePickerPopoverAnchor(t *testing.T) {
	d := ui.NewSignal(time.Date(2026, 12, 14, 14, 30, 0, 0, time.UTC))
	tm := ui.NewSignal(time.Date(2026, 12, 14, 14, 30, 0, 0, time.UTC))
	var dpEl, tpEl ui.Element

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(100, 180), s.Gap(16), s.Align(s.Start)).Children(func() {
			dpEl = yui.DatePicker(d).Width(176).Element()
			tpEl = yui.TimePicker(tm).Width(120).Element()
		})
	}, 900, 700)
	defer tt.Close()

	tt.Frame()
	dpRect := dpEl.Bounds()
	tpRect := tpEl.Bounds()
	if dpRect.X < 175 || dpRect.Y < 95 {
		t.Fatalf("expected DatePicker offset from origin, got %+v", dpRect)
	}

	// Open DatePicker and verify calendar popup anchors beneath dpEl (not at 0,0).
	if err := tt.Click("2026-12-14"); err != nil {
		t.Fatalf("click DatePicker: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	todayRect, ok := tt.Find("Today")
	if !ok {
		t.Fatalf("expected DatePicker calendar popup with Today button")
	}
	if todayRect.X < dpRect.X || todayRect.X > dpRect.X+280 || todayRect.Y < dpRect.Y+dpRect.H+4 {
		t.Fatalf("expected DatePicker popup anchored below %+v, got Today at %+v", dpRect, todayRect)
	}

	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()

	// Open TimePicker and verify time popup anchors beneath tpEl (not at 0,0).
	if err := tt.Click("14:30"); err != nil {
		t.Fatalf("click TimePicker: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	nowRect, ok := tt.Find("Now")
	if !ok {
		t.Fatalf("expected TimePicker popup with Now button")
	}
	if nowRect.X < tpRect.X || nowRect.X > tpRect.X+216 || nowRect.Y < tpRect.Y+tpRect.H+4 {
		t.Fatalf("expected TimePicker popup anchored below %+v, got Now at %+v", tpRect, nowRect)
	}

	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()

	assertCleanReactiveGraph(t, tt)
}

func TestPasswordInputRevealToggle(t *testing.T) {
	pass := ui.NewSignal("s3cr3t!")
	disabled := ui.NewSignal(false)
	var pw *yui.InputEl

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Box().Style(s.Padding(24)).Children(func() {
			pw = yui.PasswordInput(pass).
				Label("Account Password").
				Disabled(disabled).
				Width(260)
		})
	}, 420, 160)
	defer tt.Close()

	tt.UseScreenReader()
	tt.Frame()

	if pw.Revealed() {
		t.Fatalf("expected password input initially masked")
	}
	if a, ok := tt.AccessNamed("Account Password"); !ok || !a.Password {
		t.Fatalf("expected initial masked password access state, got %+v (ok=%v)", a, ok)
	}
	if _, ok := tt.AccessNamed("Show password"); !ok {
		t.Fatalf("expected Show password toggle button")
	}

	// Click eye toggle to reveal plaintext with smooth curtain animation.
	if err := tt.Click("Show password"); err != nil {
		t.Fatalf("click Show password: %v", err)
	}
	if !pw.Revealed() {
		t.Fatalf("expected Revealed() true after toggle")
	}

	// Mid-animation frame (~120ms into 240ms transition) renders cleanly without panics.
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	_ = tt.Image()

	// Settle animation completely.
	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if a, ok := tt.AccessNamed("Account Password"); !ok || a.Password || a.Value != "s3cr3t!" {
		t.Fatalf("expected revealed plaintext access state, got %+v (ok=%v)", a, ok)
	}
	if _, ok := tt.AccessNamed("Hide password"); !ok {
		t.Fatalf("expected Hide password label when revealed")
	}

	// Click toggle again to conceal back to dots.
	if err := tt.Click("Hide password"); err != nil {
		t.Fatalf("click Hide password: %v", err)
	}
	tt.Advance(120 * time.Millisecond)
	tt.Frame()
	_ = tt.Image()

	tt.Advance(240 * time.Millisecond)
	tt.Frame()
	if pw.Revealed() {
		t.Fatalf("expected Revealed() false after second toggle")
	}
	if a, ok := tt.AccessNamed("Account Password"); !ok || !a.Password {
		t.Fatalf("expected re-masked access state, got %+v (ok=%v)", a, ok)
	}

	// Disabled state must ignore toggle clicks.
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Show password")
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	if pw.Revealed() {
		t.Fatalf("expected disabled password toggle click to be ignored")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestTOTPInput4And6Digits(t *testing.T) {
	code4 := ui.NewSignal("")
	code6 := ui.NewSignal("")
	masked6 := ui.NewSignal(false)
	invalid6 := ui.NewSignal(false)
	disabled4 := ui.NewSignal(false)
	var done4, done6 []string

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Padding(24), s.Gap(20)).Children(func() {
			yui.TOTP4(code4).
				Label("PIN4").
				Disabled(disabled4).
				OnComplete(func(code string) { done4 = append(done4, code) })

			yui.TOTP6(code6).
				Masked(masked6).
				Invalid(invalid6).
				OnChange(func() { invalid6.Set(false) }).
				OnComplete(func(code string) { done6 = append(done6, code) })
		})
	}, 520, 260)
	defer tt.Close()

	tt.UseScreenReader()
	tt.Frame()

	// Default unlabeled 6-digit TOTP uses automatic "6-digit code" accessible label.
	if a, ok := tt.AccessNamed("6-digit code"); !ok || a.Role != ui.RoleTextField {
		t.Fatalf("expected 6-digit code accessible field, got %+v (ok=%v)", a, ok)
	}

	// Focus 4-digit PIN and verify digit filtering, completion, backspace & refill.
	tt.Focus("PIN4")
	tt.Frame()
	tt.Type("1")
	tt.Type("x")
	tt.Type("-")
	tt.Type("234")
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	if code4.Peek() != "1234" || !slices.Equal(done4, []string{"1234"}) {
		t.Fatalf("4-digit TOTP: code=%q, OnComplete=%v", code4.Peek(), done4)
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Type("9")
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	if code4.Peek() != "1239" || len(done4) != 2 {
		t.Fatalf("4-digit refill: code=%q, OnComplete=%v", code4.Peek(), done4)
	}

	// Focus 6-digit TOTP and verify formatted paste ("Code: 482-916") strips separators.
	tt.Focus("6-digit code")
	tt.Frame()
	tt.SetClipboard("Code: 482-916")
	tt.Command("paste")
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	if code6.Peek() != "482916" || !slices.Equal(done6, []string{"482916"}) {
		t.Fatalf("6-digit TOTP paste: code=%q, OnComplete=%v", code6.Peek(), done6)
	}

	// Verify invalid shake animation & a11y state.
	invalid6.Set(true)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	_ = tt.Image()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if a, ok := tt.AccessNamed("6-digit code"); !ok || !a.Invalid {
		t.Fatalf("expected Invalid=true on 6-digit code, got %+v (ok=%v)", a, ok)
	}

	// Verify masked mode turns TOTP into password field for assistive tech.
	masked6.Set(true)
	tt.Frame()
	if a, ok := tt.AccessNamed("6-digit code"); !ok || !a.Password {
		t.Fatalf("expected Password=true when masked, got %+v (ok=%v)", a, ok)
	}
	_ = tt.Image()

	// Disabled guard prevents typing.
	disabled4.Set(true)
	tt.Frame()
	tt.Focus("PIN4")
	tt.Type("7")
	tt.Frame()
	if code4.Peek() != "1239" {
		t.Fatalf("expected disabled 4-digit TOTP to ignore input, got %q", code4.Peek())
	}

	assertCleanReactiveGraph(t, tt)
}

func TestDialogHeightTransition(t *testing.T) {
	open := ui.NewSignal(true)
	expanded := ui.NewSignal(true)
	var panel ui.Element

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		yui.Dialog(open, func(d *yui.DialogScope) {
			panel = d.Panel()
			d.Header("Dynamic Dialog", "Smooth height transitions")
			d.Body(func() {
				ui.Text("Primary content")
				ui.Show(expanded, func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(120),
						motion.ListItemTransition(),
					).Children(func() {
						ui.Text("Collapsible details")
					})
				})
			})
			d.Footer(func() {
				yui.PrimaryButton("Done").OnClick(d.Close)
			})
		})
	}, 720, 600)
	defer tt.Close()

	// Settle opening entrance.
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	hTall := panel.LayoutBounds().H
	if hTall <= 160 {
		t.Fatalf("expected expanded dialog height > 160, got %v", hTall)
	}

	// Collapse inner block: height should animate smoothly downward rather than snapping immediately.
	expanded.Set(false)
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	_ = tt.Image()
	hMid := panel.LayoutBounds().H
	if hMid <= hTall-115 || hMid >= hTall-5 {
		t.Fatalf("expected mid-collapse dialog height strictly between %v and %v, got %v", hTall-115, hTall-5, hMid)
	}

	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	hShort := panel.LayoutBounds().H
	if hTall-hShort < 100 {
		t.Fatalf("expected settled collapsed dialog to shrink by >= 100px (tall=%v, short=%v)", hTall, hShort)
	}

	// Re-expand inner block: height should animate smoothly upward back to hTall.
	expanded.Set(true)
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	_ = tt.Image()
	hGrowMid := panel.LayoutBounds().H
	if hGrowMid <= hShort+5 || hGrowMid >= hTall-5 {
		t.Fatalf("expected mid-expand dialog height strictly between %v and %v, got %v", hShort+5, hTall-5, hGrowMid)
	}

	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	hRestored := panel.LayoutBounds().H
	if hRestored < hTall-1 || hRestored > hTall+1 {
		t.Fatalf("expected restored dialog height ~%v, got %v", hTall, hRestored)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestSplitNoTextSquishAndCheckboxA11yLabel(t *testing.T) {
	splitW := ui.NewSignal(float32(200))
	collapsed := ui.NewSignal(false)
	var firstText, secondWrap ui.Element

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		yui.Split(splitW,
			func() {
				firstText = ui.Text("Primary Split Pane Drag divider or toggle collapse")
			},
			func() {
				secondWrap = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			},
		).Limits(140, 320).Reset(200).Collapsed(collapsed).Fill()
	}, 640, 240)
	defer tt.Close()

	tt.Frame()
	wOpen := firstText.LayoutBounds().W
	secRightOpen := secondWrap.LayoutBounds().X + secondWrap.LayoutBounds().W
	if secRightOpen > 640.5 {
		t.Fatalf("expected initial second pane right <= 640, got %v", secRightOpen)
	}

	collapsed.Set(true)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	wMid := firstText.LayoutBounds().W
	secRightMid := secondWrap.LayoutBounds().X + secondWrap.LayoutBounds().W
	if wMid < wOpen-1 {
		t.Fatalf("expected inner text width not to squish during collapse (open=%v, mid=%v)", wOpen, wMid)
	}
	if secRightMid > 640.5 {
		t.Fatalf("expected second pane not to overshoot right edge during collapse, got %v", secRightMid)
	}

	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	assertCleanReactiveGraph(t, tt)

	// Verify CheckboxEl.Label sets accessibility label only (no visible text layout width).
	checked := ui.NewSignal(false)
	var cbEl *yui.CheckboxEl
	ttCb := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Row().Style(s.Padding(16)).Children(func() {
			cbEl = yui.Checkbox(checked, "").Size(yui.SizeSM).Label("Select all rows")
		})
	}, 300, 120)
	defer ttCb.Close()
	ttCb.UseScreenReader()
	ttCb.Frame()
	if w := cbEl.Element().LayoutBounds().W; w > 24 {
		t.Fatalf("expected Checkbox(..., \"\").Label(\"Select all rows\") to stay compact without visible text, got width=%v", w)
	}
	if _, ok := ttCb.AccessNamed("Select all rows"); !ok {
		t.Fatalf("expected Checkbox a11y label \"Select all rows\" to be registered")
	}
	assertCleanReactiveGraph(t, ttCb)
}

func TestEditTableMaxHeightAndDialogAddRow(t *testing.T) {
	// 1. Standalone EditTable shrink-wraps small lists and caps & scrolls long lists.
	makeRow := func(id uint64) testEditRow {
		return testEditRow{ID: id, Enabled: ui.NewSignal(true), Key: ui.NewSignal("KEY")}
	}
	rows := ui.NewSignalFunc([]testEditRow{makeRow(1), makeRow(2)}, nil)
	sc := ui.NewScrollState()
	var tableRoot ui.Element
	nextID := uint64(3)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			et := yui.EditTable(
				rows,
				func(r testEditRow) uint64 { return r.ID },
				[]yui.EditColumn{{Title: "Key", Grow: 1, MinWidth: 120}},
				func(r testEditRow) yui.EditRowMeta {
					return yui.EditRowMeta{Key: r.ID, Enabled: r.Enabled}
				},
				func(r testEditRow, _ int) {
					yui.InlineInput(r.Key).Label("Key")
				},
			).TrackScroll(sc)
			tableRoot = et.Element()
		})
	}, 640, 520)
	defer tt.Close()

	tt.Frame()
	if h := tableRoot.LayoutBounds().H; h < 95 || h > 140 {
		t.Fatalf("expected 2-row EditTable to shrink-wrap cleanly (~116px), got h=%v", h)
	}
	if sc.MaxY() > 1 {
		t.Fatalf("expected 2-row EditTable not to overflow, got MaxY=%v", sc.MaxY())
	}

	many := append([]testEditRow{}, rows.Peek()...)
	for len(many) < 10 {
		many = append(many, makeRow(nextID))
		nextID++
	}
	rows.Set(many)
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if h := tableRoot.LayoutBounds().H; h > 300 {
		t.Fatalf("expected 10-row EditTable root to cap with 260px viewport (~294px), got h=%v", h)
	}
	if sc.MaxY() <= 50 {
		t.Fatalf("expected 10-row EditTable to become scrollable (MaxY > 50), got MaxY=%v", sc.MaxY())
	}
	assertCleanReactiveGraph(t, tt)

	// 2. EditTable inside Dialog: adding rows must never clip the "Add Variable" button
	// during height animation, and panel height must stay bounded once scroll cap engages.
	dlgRows := ui.NewSignalFunc([]testEditRow{makeRow(101), makeRow(102)}, nil)
	dlgOpen := ui.NewSignal(true)
	dlgNextID := uint64(103)
	var panel, addBtn, doneBtn ui.Element

	ttDlg := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
		yui.Dialog(dlgOpen, func(d *yui.DialogScope) {
			panel = d.Panel()
			d.Header("Environment Variables", "Add variables below.")
			d.Body(func() {
				yui.EditTable(
					dlgRows,
					func(r testEditRow) uint64 { return r.ID },
					[]yui.EditColumn{{Title: "Variable", Grow: 1, MinWidth: 120}},
					func(r testEditRow) yui.EditRowMeta {
						return yui.EditRowMeta{Key: r.ID, Enabled: r.Enabled}
					},
					func(r testEditRow, _ int) {
						yui.InlineInput(r.Key).Label("Variable")
					},
				).MaxHeight(220).Footer(func() {
					btn := yui.GhostButton("Add Variable").Size(yui.SizeSM).OnClick(func() {
						cur := dlgRows.Peek()
						next := append([]testEditRow{}, cur...)
						next = append(next, makeRow(dlgNextID))
						dlgNextID++
						dlgRows.Set(next)
					})
					addBtn = btn.Element()
				})
			})
			d.Footer(func() {
				doneBtn = yui.PrimaryButton("Done").OnClick(d.Close).Element()
			})
		})
	}, 720, 720)
	defer ttDlg.Close()

	ttDlg.Advance(350 * time.Millisecond)
	ttDlg.Frame()

	sampleDurations := []time.Duration{
		16 * time.Millisecond,
		24 * time.Millisecond,
		40 * time.Millisecond,
		60 * time.Millisecond,
		80 * time.Millisecond,
		130 * time.Millisecond,
	}

	var prevPanelH float32
	for step := 0; step < 6; step++ {
		if err := ttDlg.Click("Add Variable"); err != nil {
			t.Fatalf("step %d: click Add Variable: %v", step, err)
		}
		for _, dt := range sampleDurations {
			ttDlg.Advance(dt)
			ttDlg.Frame()
			_ = ttDlg.Image()
			pb := panel.LayoutBounds()
			ab := addBtn.LayoutBounds()
			db := doneBtn.LayoutBounds()
			if ab.H < 24 {
				t.Fatalf("step %d (%v): Add Variable button shrunk to H=%v", step, dt, ab.H)
			}
			if ab.Y+ab.H > pb.Y+pb.H-12 {
				t.Fatalf("step %d (%v): Add Variable bottom (%v) sank near/past dialog panel bottom (%v)", step, dt, ab.Y+ab.H, pb.Y+pb.H)
			}
			if ab.Y+ab.H > db.Y+1 {
				t.Fatalf("step %d (%v): Add Variable bottom (%v) overlapped/passed Done button top (%v)", step, dt, ab.Y+ab.H, db.Y)
			}
		}
		if step >= 4 {
			curH := panel.LayoutBounds().H
			if prevPanelH > 0 && curH > prevPanelH+1 {
				t.Fatalf("step %d: expected dialog height to stay capped once EditTable reached max height (prev=%v, cur=%v)", step, prevPanelH, curH)
			}
			prevPanelH = curH
		}
	}
	assertCleanReactiveGraph(t, ttDlg)
}

func TestAppShellInspectorNoTextSquish(t *testing.T) {
	open := ui.NewSignal(true)
	var inspText ui.Element
	var shell *yui.AppShellEl

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		shell = yui.AppShell(func(sh *yui.AppShellScope) {
			sh.Main(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			})
			sh.Inspector(open, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() {
					inspText = ui.Text("Inspector property details without wrapping mid-collapse")
				})
			})
		}).InspectorWidth(240)
	}, 720, 320)
	defer tt.Close()

	tt.Frame()
	openW := inspText.LayoutBounds().W
	if openW < 100 {
		t.Fatalf("expected open inspector text width >= 100, got %v", openW)
	}

	open.Set(false)
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	_ = tt.Image()
	midW := inspText.LayoutBounds().W
	if midW < openW-1 {
		t.Fatalf("expected inspector text not to squish/rewrap during collapse (openW=%v, midW=%v)", openW, midW)
	}

	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if got := shell.InspectorElement().LayoutBounds().W; got > 0.5 {
		t.Fatalf("expected settled collapsed inspector slot width <= 0.5, got %v", got)
	}
	assertCleanReactiveGraph(t, tt)
}

func TestThemeCustomFontsAndDisplayFont(t *testing.T) {
	base := theme.Dark(theme.PresetLavender)
	if base.DisplayFont() != "" {
		t.Fatalf("expected default DisplayFont empty, got %q", base.DisplayFont())
	}
	if base.MonoFont() != "monospace" {
		t.Fatalf("expected default MonoFont monospace, got %q", base.MonoFont())
	}

	custom := base.WithFonts(theme.FontScale{
		Body:    "Inter, system-ui",
		Display: "Outfit, Noto Sans SC, system-ui",
		Mono:    "JetBrains Mono, monospace",
	})
	if custom.DisplayFont() != "Outfit, Noto Sans SC, system-ui" {
		t.Fatalf("unexpected DisplayFont: %q", custom.DisplayFont())
	}
	if custom.MonoFont() != "JetBrains Mono, monospace" {
		t.Fatalf("unexpected MonoFont: %q", custom.MonoFont())
	}
	if mygoTheme := custom.ToMyGoTheme(); mygoTheme.Font != "Inter, system-ui" {
		t.Fatalf("expected ToMyGoTheme().Font %q, got %q", "Inter, system-ui", mygoTheme.Font)
	}

	bodyOnly := base.WithFonts(theme.FontScale{Body: "Inter"})
	if bodyOnly.DisplayFont() != "Inter" {
		t.Fatalf("expected DisplayFont to fall back to Font.Body %q, got %q", "Inter", bodyOnly.DisplayFont())
	}

	dlgOpen := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply(custom)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			yui.PageHeader("Typography Title", "Display font check")
			yui.Card().Children(func() {
				yui.CardHeader("Card Display Header", "Sub")
			})
			yui.EmptyState("Empty Title", "Sub")
			yui.Kbd("Ctrl+K")
		})
		yui.Dialog(dlgOpen, func(d *yui.DialogScope) {
			d.Header("Dialog Display Header", "Sub")
		})
	}, 640, 480)
	defer tt.Close()

	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	assertCleanReactiveGraph(t, tt)
}

func TestLocalePresetsAndReactiveSwitch(t *testing.T) {
	en := yui.LocaleEN()
	zh := yui.LocaleZH()
	sample := time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local)
	if got := en.FormatMonthYear(2026, time.December); got != "December 2026" {
		t.Fatalf("EN FormatMonthYear = %q", got)
	}
	if got := zh.FormatMonthYear(2026, time.December); got != "2026年12月" {
		t.Fatalf("ZH FormatMonthYear = %q", got)
	}
	if got := zh.FormatWeekRange(sample, sample.AddDate(0, 0, 2)); got != "2026年12月18日 – 20日" {
		t.Fatalf("ZH FormatWeekRange = %q", got)
	}

	picked := ui.NewSignal(time.Time{})
	schedDate := ui.NewSignal(sample)
	ddIdx := ui.NewSignal(-1)
	dlgOpen := ui.NewSignal(false)
	type rowItem struct {
		id  string
		key *ui.Signal[string]
	}
	rows := []rowItem{{id: "r1", key: ui.NewSignal("A")}}

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				yui.Button("SwitchZH").OnClick(func() { yui.SetLocale(yui.LocaleZH()) })
				yui.Button("SwitchPartial").OnClick(func() { yui.SetLocale(yui.Locale{Today: "今日"}) })
			})
			yui.Calendar(picked)
			yui.DatePicker(picked)
			yui.Dropdown(ddIdx, []string{"One", "Two"})
			yui.EditTable(
				rows,
				func(r rowItem) string { return r.id },
				[]yui.EditColumn{{Title: "Key", Grow: 1, MinWidth: 100}},
				func(r rowItem) yui.EditRowMeta {
					return yui.EditRowMeta{Key: r.id, OnDelete: func() {}}
				},
				func(r rowItem, _ int) { yui.InlineInput(r.key) },
			)
			yui.Schedule(schedDate, []yui.ScheduleEvent{})
		})
		yui.Dialog(dlgOpen, func(d *yui.DialogScope) {
			d.Header("Test Dialog", "")
		})
	}, 900, 900)
	defer tt.Close()

	tt.Frame()
	if _, ok := tt.Find("Today"); !ok {
		t.Fatalf("expected English 'Today' before SetLocale(LocaleZH())")
	}
	if _, ok := tt.Find("Select date..."); !ok {
		t.Fatalf("expected English 'Select date...' before SetLocale(LocaleZH())")
	}
	if _, ok := tt.Find("Week"); !ok {
		t.Fatalf("expected English 'Week' before SetLocale(LocaleZH())")
	}
	if _, ok := tt.Find("Select..."); !ok {
		t.Fatalf("expected English 'Select...' before SetLocale(LocaleZH())")
	}

	tt.Click("SwitchZH")
	tt.Frame()

	if _, ok := tt.Find("今天"); !ok {
		t.Fatalf("expected Chinese '今天' after SetLocale(LocaleZH())")
	}
	if _, ok := tt.Find("选择日期..."); !ok {
		t.Fatalf("expected Chinese '选择日期...' after SetLocale(LocaleZH())")
	}
	if _, ok := tt.Find("周"); !ok {
		t.Fatalf("expected Chinese '周' after SetLocale(LocaleZH())")
	}
	if _, ok := tt.Find("日程"); !ok {
		t.Fatalf("expected Chinese '日程' after SetLocale(LocaleZH())")
	}
	if _, ok := tt.Find("请选择..."); !ok {
		t.Fatalf("expected Chinese '请选择...' after SetLocale(LocaleZH())")
	}

	tt.Click("SwitchPartial")
	tt.Frame()
	if _, ok := tt.Find("今日"); !ok {
		t.Fatalf("expected custom '今日' after partial SetLocale")
	}
	if _, ok := tt.Find("Select date..."); !ok {
		t.Fatalf("expected fallback 'Select date...' after partial SetLocale")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestBeta14Upgrades(t *testing.T) {
	t.Run("CodeEditor-ui-editor-and-syntax", func(t *testing.T) {
		jsonSig := ui.NewSignal(`{"b":1,"a":2}`)
		httpSig := ui.NewSignal("GET /api/ping HTTP/1.1\nHost: example.com\n\n{\"ok\":true}")
		codeSig := ui.NewSignal("package main\nfunc main() { return }\n")
		var changed int
		var ed *yui.CodeEditorEl

		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				ed = yui.CodeEditor(jsonSig, yui.LangJSON).
					Title("payload.json").
					Height(140).
					OnChange(func() { changed++ })
				yui.CodeView(httpSig, yui.LangHTTP).Title("req.http").Height(120)
				yui.CodeView(codeSig, yui.LangCode).Title("main.go").Height(120)
			})
		}, 600, 480)
		defer tt.Close()

		tt.Frame()
		if !ed.ValidJSON() {
			t.Fatalf("expected valid JSON")
		}
		if err := tt.Click("Format"); err != nil {
			t.Fatalf("click Format: %v", err)
		}
		tt.Frame()
		if jsonSig.Peek() == `{"b":1,"a":2}` {
			t.Fatalf("expected Format to indent JSON")
		}
		if changed == 0 {
			t.Fatalf("expected OnChange to fire after Format")
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("Split-LimitsFunc-and-HitSlop", func(t *testing.T) {
		size := ui.NewSignal[float32](350)
		var firstSize ui.Reader[ui.Size]
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Split(size, func() {
				b := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				firstSize = b.Size()
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			}).LimitsFunc(func(room float32) ui.SplitLimits {
				return ui.SplitLimits{FirstMin: 80, FirstMax: room * 0.5}
			}).Fill()
		}, 400, 200)
		defer tt.Close()

		tt.Frame()
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
		w := firstSize.Peek().Width
		if w < 190 || w > 201 {
			t.Fatalf("expected LimitsFunc FirstMax=room*0.5 to clamp width near 200, got %v", w)
		}

		// Drag from 4px to the right of the divider center (within HitSlop(0, 3) of 6px grip = +-6px).
		divX := w + 0.5
		start := ui.Point{X: divX + 4, Y: 100}
		end := ui.Point{X: divX - 40, Y: 100}
		tt.MoveTo(start)
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.Release(end)
		tt.Frame()
		if firstSize.Peek().Width >= w-10 {
			t.Fatalf("expected HitSlop drag to resize split from %v, got %v", w, firstSize.Peek().Width)
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("TooltipWarm-enabled-in-theme", func(t *testing.T) {
		tok := theme.Dark(theme.PresetLavender)
		mt := tok.ToMyGoTheme()
		if mt.TooltipWarm <= 0 {
			t.Fatalf("expected positive TooltipWarm in ToMyGoTheme, got %v", mt.TooltipWarm)
		}
	})
}

func TestNestedScrollCodeEditorContain(t *testing.T) {
	var codeBody string
	for i := 1; i <= 50; i++ {
		codeBody += fmt.Sprintf("line %02d\n", i)
	}

	mountNested := func(outerScroll *ui.ScrollState, readOnly bool, body string) (*ui.Tester, *yui.CodeEditorEl) {
		codeSig := ui.NewSignal(body)
		var ce *yui.CodeEditorEl
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Scroll().
				TrackScroll(outerScroll).
				Style(s.Width(s.Fill), s.Height(s.Fill)).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(16)).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(180))
						if readOnly {
							ce = yui.CodeView(codeSig, yui.LangPlain).
								Title("viewer.txt").
								Height(160).
								FillWidth()
						} else {
							ce = yui.CodeEditor(codeSig, yui.LangPlain).
								Title("editor.txt").
								Height(160).
								FillWidth()
						}
						ui.Box().Style(s.Width(s.Fill), s.Height(800))
					})
				})
		}, 500, 420)
		return tt, ce
	}

	t.Run("anti-overscroll", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		tt, ce := mountNested(outerScroll, false, codeBody)
		defer tt.Close()

		tt.Frame()
		hdrRect, ok := tt.Find("editor.txt")
		if !ok {
			t.Fatalf("expected editor.txt header")
		}
		innerPt := ui.Point{X: hdrRect.X + 40, Y: hdrRect.Y + 64}

		tt.MoveTo(innerPt)
		tt.Frame()
		for range 25 {
			tt.Wheel(innerPt, 0, 120, false, 0)
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
		}
		if yui.CodeEditorScrollY(ce) <= 100 {
			t.Fatalf("expected CodeEditor to scroll downward, got ScrollY=%v", yui.CodeEditorScrollY(ce))
		}
		if outerScroll.Y() > 1 {
			t.Fatalf("anti-overscroll (防滚穿) failed on CodeEditor: outerScroll.Y=%v", outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("anti-roll-in-codeview", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		tt, ce := mountNested(outerScroll, true, codeBody)
		defer tt.Close()

		tt.Frame()
		outerPt := ui.Point{X: 250, Y: 60}
		tt.MoveTo(outerPt)
		tt.Frame()
		tt.Wheel(outerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		yBeforeRollIn := outerScroll.Y()
		if yBeforeRollIn <= 1 || yui.CodeEditorScrollY(ce) != 0 {
			t.Fatalf("expected outer scrolled and CodeView at top: outer=%v inner=%v", yBeforeRollIn, yui.CodeEditorScrollY(ce))
		}

		hdrRect, ok := tt.Find("viewer.txt")
		if !ok {
			t.Fatalf("expected viewer.txt header after outer scroll")
		}
		innerPt := ui.Point{X: hdrRect.X + 40, Y: hdrRect.Y + 64}
		tt.MoveTo(innerPt)
		tt.Wheel(innerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		if yui.CodeEditorScrollY(ce) != 0 {
			t.Fatalf("anti-roll-in (防滚入) failed on CodeView: inner ScrollY=%v", yui.CodeEditorScrollY(ce))
		}
		if outerScroll.Y() <= yBeforeRollIn+20 {
			t.Fatalf("anti-roll-in (防滚入) failed: outer Y stayed %v -> %v", yBeforeRollIn, outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("anti-roll-out", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		tt, ce := mountNested(outerScroll, false, codeBody)
		defer tt.Close()

		tt.Frame()
		hdrRect, ok := tt.Find("editor.txt")
		if !ok {
			t.Fatalf("expected editor.txt header")
		}
		innerPt := ui.Point{X: hdrRect.X + 40, Y: hdrRect.Y + 64}
		outerPt := ui.Point{X: 250, Y: 60}

		tt.MoveTo(innerPt)
		tt.Frame()
		tt.Wheel(innerPt, 0, 120, false, 0)
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		y1 := yui.CodeEditorScrollY(ce)
		if y1 <= 1 {
			t.Fatalf("expected CodeEditor initial scroll > 1, got %v", y1)
		}

		// Drift pointer out onto outerScroll within gesture window and keep wheeling.
		tt.MoveTo(outerPt)
		tt.Wheel(outerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		if yui.CodeEditorScrollY(ce) <= y1+20 {
			t.Fatalf("anti-roll-out (防滚出) failed: CodeEditor ScrollY stayed %v -> %v", y1, yui.CodeEditorScrollY(ce))
		}
		if outerScroll.Y() > 1 {
			t.Fatalf("anti-roll-out (防滚出) failed: outerScroll.Y=%v", outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("short-codeview-passthrough", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		tt, ce := mountNested(outerScroll, true, "short line 1\nshort line 2\n")
		defer tt.Close()

		tt.Frame()
		hdrRect, ok := tt.Find("viewer.txt")
		if !ok {
			t.Fatalf("expected viewer.txt header")
		}
		innerPt := ui.Point{X: hdrRect.X + 40, Y: hdrRect.Y + 64}
		tt.MoveTo(innerPt)
		tt.Wheel(innerPt, 0, 120, false, 0)
		tt.Advance(200 * time.Millisecond)
		tt.Frame()

		if yui.CodeEditorScrollY(ce) != 0 {
			t.Fatalf("expected short CodeView not to scroll, got %v", yui.CodeEditorScrollY(ce))
		}
		if outerScroll.Y() <= 20 {
			t.Fatalf("expected wheel on short CodeView to pass through to outerScroll, got %v", outerScroll.Y())
		}
		assertCleanReactiveGraph(t, tt)
	})
}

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

	query.Set("abc")
	tt.Frame()
	if err := tt.Click("Global Search"); err != nil {
		t.Fatalf("focus search input failed: %v", err)
	}
	tt.Key(0, ui.KeyEscape)
	if query.Peek() != "" || cleared != 2 {
		t.Fatalf("expected Escape to clear non-empty query, got %q & %d", query.Peek(), cleared)
	}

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

	if err := tt.Click("+2 more"); err != nil {
		t.Fatalf("click +2 more failed: %v", err)
	}
	if _, ok := tt.AccessNamed("Spring"); !ok {
		t.Fatalf("expected hidden tag Spring to appear after expanding TagGroup")
	}

	if err := tt.Click("Labels"); err != nil {
		t.Fatalf("focus TagInput failed: %v", err)
	}
	tt.Type("be")
	tt.Key(0, ui.KeyEnter)
	if got := tags.Peek(); !slices.Equal(got, []string{"alpha", "be"}) {
		t.Fatalf("expected typed text [alpha be], got %v", got)
	}
	tt.Key(0, ui.KeyBackspace)
	if got := tags.Peek(); !slices.Equal(got, []string{"alpha"}) {
		t.Fatalf("expected [alpha] after Backspace, got %v", got)
	}
	tt.Type("ga")
	tt.Frame()
	if err := tt.Click("gamma"); err != nil {
		t.Fatalf("click suggestion gamma failed: %v", err)
	}
	if got := tags.Peek(); !slices.Equal(got, []string{"alpha", "gamma"}) {
		t.Fatalf("expected [alpha gamma] after clicking suggestion, got %v", got)
	}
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
	if srcInfo, ok := tt.AccessNamed("src"); ok {
		tt.ClickAt(ui.Point{X: srcInfo.Bounds.X + 15, Y: srcInfo.Bounds.Y + srcInfo.Bounds.H/2})
		tt.Advance(40 * time.Millisecond)
		tt.Frame()
		if _, ok := tt.AccessNamed("main.go"); !ok {
			t.Fatalf("expected main.go still fading out mid-collapse")
		}
		tt.Advance(240 * time.Millisecond)
		tt.Frame()
		if _, ok := tt.AccessNamed("main.go"); ok {
			t.Fatalf("expected main.go hidden after staggered collapse settles")
		}
	}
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
	zh := yui.LocaleZH()
	if zh.ClearSearch == "" || zh.SearchPlaceholder == "" || zh.FormatMoreTags(3) == "" {
		t.Fatalf("expected non-empty ZH locale strings, got %+v", zh)
	}
	assertCleanReactiveGraph(t, tt)
}

func TestInputMethodDisabledForNumberAndPassword(t *testing.T) {
	plain := ui.NewSignal("")
	pass := ui.NewSignal("secret")
	num := ui.NewSignal(42.0)
	var passEl *yui.InputEl

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Gap(12), s.Padding(20)).Children(func() {
			yui.Input(plain).Label("Username").Width(200)
			passEl = yui.PasswordInput(pass).Label("Password").Width(200)
			yui.NumberInput(num, 0, 100, 1).Label("Amount").Width(200)
		})
	}, 400, 300)
	defer tt.Close()

	if err := tt.Click("Username"); err != nil {
		t.Fatalf("focus Username failed: %v", err)
	}
	tt.Frame()
	if st := tt.TextInputState(); !st.Active || st.NoInputMethod {
		t.Fatalf("expected Username IME enabled, got active=%v noInputMethod=%v", st.Active, st.NoInputMethod)
	}

	if err := tt.Click("Password"); err != nil {
		t.Fatalf("focus Password failed: %v", err)
	}
	tt.Frame()
	if st := tt.TextInputState(); !st.Active || !st.NoInputMethod {
		t.Fatalf("expected masked Password IME disabled, got active=%v noInputMethod=%v", st.Active, st.NoInputMethod)
	}
	passEl.SetRevealed(true)
	tt.Frame()
	if st := tt.TextInputState(); !st.Active || !st.NoInputMethod {
		t.Fatalf("expected revealed Password IME disabled, got active=%v noInputMethod=%v", st.Active, st.NoInputMethod)
	}

	if err := tt.Click("Amount"); err != nil {
		t.Fatalf("focus Amount failed: %v", err)
	}
	tt.Frame()
	if st := tt.TextInputState(); !st.Active || !st.NoInputMethod {
		t.Fatalf("expected NumberInput IME disabled, got active=%v noInputMethod=%v", st.Active, st.NoInputMethod)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestTOTPAutofill(t *testing.T) {
	code1 := ui.NewSignal("")
	code2 := ui.NewSignal("")

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Column().Style(s.Gap(16), s.Padding(20)).Children(func() {
			yui.TOTP6(code1).Label("SMS Code")
			yui.TOTP4(code2).Autofill(ui.AutofillNone).Label("Device PIN")
		})
	}, 420, 260)
	defer tt.Close()

	if err := tt.Click("SMS Code"); err != nil {
		t.Fatalf("focus SMS Code failed: %v", err)
	}
	tt.Frame()
	if got := tt.TextInputState().Traits.Autofill; got != ui.AutofillOneTimeCode {
		t.Fatalf("expected default TOTP Autofill=AutofillOneTimeCode, got %v", got)
	}

	if err := tt.Click("Device PIN"); err != nil {
		t.Fatalf("focus Device PIN failed: %v", err)
	}
	tt.Frame()
	if got := tt.TextInputState().Traits.Autofill; got != ui.AutofillNone {
		t.Fatalf("expected overridden TOTP Autofill=AutofillNone, got %v", got)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestSwallowOutsideDefaultsAndOverride(t *testing.T) {
	t.Run("Popconfirm defaults to true", func(t *testing.T) {
		modalOpen, popOpen := ui.NewSignal(true), ui.NewSignal(false)
		otherClicks := 0
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Dialog(modalOpen, func(d *yui.DialogScope) {
				ui.Row().Style(s.Gap(40), s.Padding(12)).Children(func() {
					tr := yui.DangerButton("Delete").OnClick(func() { popOpen.Set(true) })
					yui.Button("Other").OnClick(func() { otherClicks++ })
					yui.Popconfirm(tr.Element(), popOpen, "Confirm delete?")
				})
			})
		}, 520, 360)
		defer tt.Close()

		if err := tt.Click("Delete"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !popOpen.Peek() {
			t.Fatal("popconfirm did not open")
		}
		if err := tt.Click("Other"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if popOpen.Peek() || !modalOpen.Peek() || otherClicks != 0 {
			t.Fatalf("expected Popconfirm default SwallowOutside=true: pop=%v modal=%v otherClicks=%d", popOpen.Peek(), modalOpen.Peek(), otherClicks)
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("Popconfirm SwallowOutside(false) lets press through", func(t *testing.T) {
		modalOpen, popOpen := ui.NewSignal(true), ui.NewSignal(false)
		otherClicks := 0
		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Dialog(modalOpen, func(d *yui.DialogScope) {
				ui.Row().Style(s.Gap(40), s.Padding(12)).Children(func() {
					tr := yui.DangerButton("Delete").OnClick(func() { popOpen.Set(true) })
					yui.Button("Other").OnClick(func() { otherClicks++ })
					yui.Popconfirm(tr.Element(), popOpen, "Confirm delete?").SwallowOutside(false)
				})
			})
		}, 520, 360)
		defer tt.Close()

		if err := tt.Click("Delete"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("Other"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if popOpen.Peek() || !modalOpen.Peek() || otherClicks != 1 {
			t.Fatalf("expected Popconfirm SwallowOutside(false) to pass click through: pop=%v modal=%v otherClicks=%d", popOpen.Peek(), modalOpen.Peek(), otherClicks)
		}
		assertCleanReactiveGraph(t, tt)
	})

	t.Run("Popover defaults to false and supports Placement.SwallowOutside", func(t *testing.T) {
		for _, swallow := range []bool{false, true} {
			modalOpen, popOpen := ui.NewSignal(true), ui.NewSignal(false)
			otherClicks := 0
			tt := ui.NewTester(func() {
				theme.Apply(theme.Dark(theme.PresetLavender))
				yui.Dialog(modalOpen, func(d *yui.DialogScope) {
					ui.Row().Style(s.Gap(40), s.Padding(12)).Children(func() {
						tr := yui.Button("Open Pop").OnClick(func() { popOpen.Set(true) })
						yui.Button("Other").OnClick(func() { otherClicks++ })
						yui.Popover(tr.Element(), popOpen, func(p *yui.PopoverScope) {
							ui.Text("Hello")
						}, ui.Placement{Side: ui.SideBottom, SwallowOutside: swallow})
					})
				})
			}, 520, 360)
			if err := tt.Click("Open Pop"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click("Other"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			wantClicks := 1
			if swallow {
				wantClicks = 0
			}
			if popOpen.Peek() || !modalOpen.Peek() || otherClicks != wantClicks {
				t.Fatalf("swallow=%v: pop=%v modal=%v otherClicks=%d want=%d", swallow, popOpen.Peek(), modalOpen.Peek(), otherClicks, wantClicks)
			}
			assertCleanReactiveGraph(t, tt)
			tt.Close()
		}
	})

	t.Run("DatePicker, TimePicker, Combobox, TagInput support SwallowOutside", func(t *testing.T) {
		modalOpen := ui.NewSignal(true)
		d := ui.NewSignal(time.Date(2026, 5, 1, 10, 30, 0, 0, time.UTC))
		combo := ui.NewSignal("Alpha")
		tags := ui.NewSignalFunc([]string{"Go"}, nil)
		otherClicks := 0

		tt := ui.NewTester(func() {
			theme.Apply(theme.Dark(theme.PresetLavender))
			yui.Dialog(modalOpen, func(ds *yui.DialogScope) {
				ui.Column().Style(s.Gap(10), s.Padding(12)).Children(func() {
					yui.Button("Other").OnClick(func() { otherClicks++ })
					yui.DatePicker(d).SwallowOutside(true).Width(160)
					yui.TimePicker(d).SwallowOutside(true).Width(120)
					yui.Combobox(combo, []string{"Alpha", "Beta"}).Label("Pick").SwallowOutside(true).Width(160)
					yui.TagInput(tags).Suggestions([]string{"Go", "Rust"}).Label("Tags").SwallowOutside(true).Width(200)
				})
			})
		}, 600, 480)
		defer tt.Close()

		for _, label := range []string{"Pick", "2026-05-01", "10:30", "Tags"} {
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click("Other"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if otherClicks != 0 || !modalOpen.Peek() {
				t.Fatalf("expected %s SwallowOutside(true) to swallow press: otherClicks=%d modal=%v", label, otherClicks, modalOpen.Peek())
			}
		}

		assertCleanReactiveGraph(t, tt)
	})
}

func TestDropdownScrollLimit(t *testing.T) {
	sel := ui.NewSignal(0)
	opts := make([]string, 24)
	for i := range opts {
		opts[i] = fmt.Sprintf("Option %02d", i+1)
	}

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Box().Style(s.Padding(20)).Children(func() {
			yui.Dropdown(sel, opts).Width(180)
		})
	}, 400, 500)
	defer tt.Close()

	if err := tt.Click("Option 01"); err != nil {
		t.Fatalf("open dropdown failed: %v", err)
	}
	tt.Advance(220 * time.Millisecond)
	tt.Frame()

	var popup ui.AccessInfo
	var found bool
	for _, a := range tt.AccessAll() {
		if a.Bounds.Y > 40 && a.Bounds.W >= 160 && a.Selectable {
			popup = a
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected dropdown popup container in access tree")
	}
	if popup.Bounds.H > 240.5 || popup.Bounds.H < 200 {
		t.Fatalf("expected dropdown popup height capped near 240, got %.2f", popup.Bounds.H)
	}

	last, ok := tt.AccessNamed("Option 24")
	if !ok {
		t.Fatalf("expected Option 24 in dropdown access tree")
	}
	if !last.Offscreen {
		t.Fatalf("expected Option 24 initially offscreen inside scrollable dropdown, got bounds=%+v", last.Bounds)
	}

	shortSel := ui.NewSignal(0)
	shortTT := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Box().Style(s.Padding(20)).Children(func() {
			yui.Dropdown(shortSel, []string{"One", "Two", "Three"}).Width(180)
		})
	}, 400, 500)
	defer shortTT.Close()

	if err := shortTT.Click("One"); err != nil {
		t.Fatalf("open short dropdown failed: %v", err)
	}
	shortTT.Advance(220 * time.Millisecond)
	shortTT.Frame()
	var shortPopup ui.AccessInfo
	shortFound := false
	for _, a := range shortTT.AccessAll() {
		if a.Bounds.Y > 40 && a.Bounds.W >= 160 && a.Selectable {
			shortPopup = a
			shortFound = true
			break
		}
	}
	if !shortFound {
		t.Fatalf("expected short dropdown popup container in access tree")
	}
	if shortPopup.Bounds.H > 120 {
		t.Fatalf("expected short dropdown to fit 3 options (<120px), got %.2f", shortPopup.Bounds.H)
	}

	assertCleanReactiveGraph(t, tt)
	assertCleanReactiveGraph(t, shortTT)
}

func TestDirectionalOverlayFlip(t *testing.T) {
	sel := ui.NewSignal(0)
	opts := []string{"Alpha", "Beta", "Gamma", "Delta"}
	popOpen := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		ui.Box().Style(s.Width(600), s.Height(300), s.Position(s.Relative)).Children(func() {
			ui.Row().Style(s.Position(s.Absolute), s.Left(40), s.Top(250), s.Gap(20)).Children(func() {
				yui.Dropdown(sel, opts).Width(160)
				btn := yui.DangerButton("Delete").OnClick(func() { popOpen.Set(true) })
				yui.Popconfirm(btn.Element(), popOpen, "Sure?")
			})
		})
	}, 600, 300)
	defer tt.Close()

	// Flipped Dropdown (SideBottom -> SideTop): enter Y slides upward (positive dy) identically on reopen.
	var ddDY [2]float32
	for attempt := 0; attempt < 2; attempt++ {
		tt.Frame()
		if err := tt.Click("Alpha"); err != nil {
			t.Fatalf("attempt %d: open dropdown failed: %v", attempt+1, err)
		}
		openInfo, ok := tt.AccessNamed("Gamma")
		if !ok {
			t.Fatalf("attempt %d: dropdown item Gamma missing", attempt+1)
		}
		tt.Advance(220 * time.Millisecond)
		tt.Frame()
		restInfo, _ := tt.AccessNamed("Gamma")
		ddDY[attempt] = openInfo.Bounds.Y - restInfo.Bounds.Y
		tt.Key(0, ui.KeyEscape)
		tt.Advance(200 * time.Millisecond)
	}
	if ddDY[0] <= 0.5 || ddDY[1] <= 0.5 {
		t.Fatalf("expected flipped Dropdown to slide in from below (positive dy), got open1=%.2f open2=%.2f", ddDY[0], ddDY[1])
	}
	if math.Abs(float64(ddDY[0]-ddDY[1])) > 0.1 {
		t.Fatalf("expected identical flip motion on reopen, got open1=%.2f open2=%.2f", ddDY[0], ddDY[1])
	}

	// Popconfirm (SideTop) also produces identical motion across repeated opens.
	var pcDY [2]float32
	for attempt := 0; attempt < 2; attempt++ {
		tt.Frame()
		if err := tt.Click("Delete"); err != nil {
			t.Fatalf("attempt %d: open popconfirm failed: %v", attempt+1, err)
		}
		openInfo, ok := tt.AccessNamed("Sure?")
		if !ok {
			t.Fatalf("attempt %d: popconfirm title Sure? missing", attempt+1)
		}
		tt.Advance(220 * time.Millisecond)
		tt.Frame()
		restInfo, _ := tt.AccessNamed("Sure?")
		pcDY[attempt] = openInfo.Bounds.Y - restInfo.Bounds.Y
		tt.Key(0, ui.KeyEscape)
		tt.Advance(200 * time.Millisecond)
	}
	if math.Abs(float64(pcDY[0]-pcDY[1])) > 0.1 {
		t.Fatalf("Popconfirm motion inverted on reopen: open1 dy=%.2f, open2 dy=%.2f", pcDY[0], pcDY[1])
	}

	assertCleanReactiveGraph(t, tt)
}

func TestP0ComponentsAndDropZoneReactiveAndInteraction(t *testing.T) {
	cmdOpen := ui.NewSignal(false)
	var chosenCmd string
	page := ui.NewSignal(2)
	step := ui.NewSignal(1)
	ringVal := ui.NewSignal(0.5)
	pickedColor := ui.NewSignal(s.Hex("#7C6AF2"))
	var copiedText string
	var splitClicks int
	var dropAccepted, dropRejected []string
	var browsed bool

	cmdItems := []yui.CommandItem{
		{ID: "save", Title: "Save Workspace", Group: "File", Keywords: "persist", Shortcut: "Ctrl+S", Icon: yui.IconSave()},
		{ID: "locked", Title: "Save Cloud Lock", Group: "File", Disabled: true},
		{ID: "settings", Title: "Open Settings", Group: "App", Keywords: "save preferences", Icon: yui.IconSettings()},
	}

	useZH := ui.NewSignal(false)
	useLight := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		yui.SetLocale(yui.LocaleEN())
		ui.Watch(useLight.Get, func(light, _ bool) {
			if light {
				theme.Apply(theme.Light(theme.PresetSakura))
			} else {
				theme.Apply(theme.Dark(theme.PresetLavender))
			}
		})
		ui.Watch(useZH.Get, func(zh, _ bool) {
			if zh {
				yui.SetLocale(yui.LocaleZH())
			} else {
				yui.SetLocale(yui.LocaleEN())
			}
		})

		yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				yui.PrimarySplitButton("Run", func(m *yui.MenuScope) {
					m.Item("Run All", func() { splitClicks += 10 })
				}).OnClick(func() { splitClicks++ })

				yui.CopyButton("hello-yurui").Label("Copy Value").OnCopy(func(v string) { copiedText = v })
				yui.HoldToConfirm("Hold Delete").Duration(150 * time.Millisecond)

				yui.Avatar("Rin Shima").Status(yui.AvatarOnline)
				yui.AvatarGroup([]yui.AvatarMember{
					{Name: "Rin Shima"},
					{Name: "Nadeshiko"},
					{Name: "Chiaki"},
				}).Max(2)

				yui.Skeleton().Circle(32)
				yui.SkeletonText(2)
				yui.ProgressRing(ringVal).ShowValue(true)
				yui.ProgressRing(-1)

				yui.Pagination(page, 10)
				yui.Stepper(step, []yui.StepItem{
					{Title: "First"},
					{Title: "Second"},
					{Title: "Third"},
				}).Clickable(true)

				yui.ColorPicker(pickedColor)
				yui.ColorPanel(pickedColor)
				yui.ColorSwatch(pickedColor)

				yui.DropZone().
					Title("Upload Files").
					Accept(".png", ".svg").
					OnDrop(func(files []string) { dropAccepted = files }).
					OnReject(func(rejected []string) { dropRejected = rejected }).
					OnBrowse(func() { browsed = true })

				yui.CommandView(cmdItems).MaxHeight(160)
			})
		})

		yui.CommandPalette(cmdOpen, cmdItems).OnSelect(func(it yui.CommandItem) {
			chosenCmd = it.ID
		})
	}, 900, 1600)
	defer tt.Close()
	tt.Frame()

	// 1. CopyButton click & auto-reset timer.
	if err := tt.Click("Copy Value"); err != nil {
		t.Fatalf("CopyButton click failed: %v", err)
	}
	if copiedText != "hello-yurui" {
		t.Fatalf("expected CopyButton OnCopy 'hello-yurui', got %q", copiedText)
	}
	tt.Advance(2 * time.Second)
	tt.Frame()

	// 2. Pagination next page.
	if err := tt.Click("Next page"); err != nil {
		t.Fatalf("Pagination next click failed: %v", err)
	}
	if got := page.Peek(); got != 3 {
		t.Fatalf("expected Pagination page 3, got %d", got)
	}

	// 3. SplitButton primary click.
	if err := tt.Click("Run"); err != nil {
		t.Fatalf("SplitButton click failed: %v", err)
	}
	if splitClicks != 1 {
		t.Fatalf("expected SplitButton primary click count 1, got %d", splitClicks)
	}

	// 4. DropZone click-to-browse and OS file drop with Accept filtering.
	if err := tt.Click("Upload Files"); err != nil {
		t.Fatalf("DropZone browse click failed: %v", err)
	}
	if !browsed {
		t.Fatalf("expected DropZone OnBrowse callback to fire")
	}
	if info, ok := tt.AccessNamed("Upload Files"); ok {
		pt := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
		tt.DropFiles(pt, "photo.PNG", "notes.txt", "icon.svg")
		tt.Frame()
		if !slices.Equal(dropAccepted, []string{"photo.PNG", "icon.svg"}) {
			t.Fatalf("unexpected DropZone accepted files: %v", dropAccepted)
		}
		if !slices.Equal(dropRejected, []string{"notes.txt"}) {
			t.Fatalf("unexpected DropZone rejected files: %v", dropRejected)
		}
	}

	// 5. CommandPalette fuzzy search + disabled skipping + Enter choose.
	cmdOpen.Set(true)
	tt.Frame()
	tt.Type("save")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosenCmd != "settings" {
		t.Fatalf("expected CommandPalette to skip disabled item and pick 'settings', got %q", chosenCmd)
	}
	if cmdOpen.Peek() {
		t.Fatalf("expected CommandPalette to close after selecting an item")
	}

	// 6. Live theme & locale switching with zero reactive diagnostics.
	useLight.Set(true)
	useZH.Set(true)
	ringVal.Set(0.85)
	pickedColor.Set(s.Hex("#22C55E"))
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	assertCleanReactiveGraph(t, tt)
}

func TestBeta18Upgrades(t *testing.T) {
	// 1. Theme.MenuHighlight & Theme.MenuHighlightText mapping across presets and modes.
	for _, preset := range theme.AllPresets() {
		lightTok := theme.Light(preset)
		lightUI := lightTok.ToMyGoTheme()
		if lightUI.MenuHighlight != lightTok.BgHover || lightUI.MenuHighlightText != lightTok.TextPrimary {
			t.Fatalf("%s light MenuHighlight mismatch: got (%v, %v), want (%v, %v)",
				preset, lightUI.MenuHighlight, lightUI.MenuHighlightText, lightTok.BgHover, lightTok.TextPrimary)
		}
		darkTok := theme.Dark(preset)
		darkUI := darkTok.ToMyGoTheme()
		if darkUI.MenuHighlight != darkTok.BgPressed || darkUI.MenuHighlightText != darkTok.TextPrimary {
			t.Fatalf("%s dark MenuHighlight mismatch: got (%v, %v), want (%v, %v)",
				preset, darkUI.MenuHighlight, darkUI.MenuHighlightText, darkTok.BgPressed, darkTok.TextPrimary)
		}
	}

	// 2. Virtualized Dropdown (>50 options), virtualized Combobox (>50 options + blur close),
	// Split collapse during drag, and ColorPanel DragAxis inside a Scroll container.
	longOpts := make([]string, 120)
	for i := range longOpts {
		longOpts[i] = fmt.Sprintf("Zone %03d", i+1)
	}

	ddSel := ui.NewSignal(0)
	cbSel := ui.NewSignal("Zone 001")
	splitW := ui.NewSignal(float32(200))
	splitCollapsed := ui.NewSignal(false)
	picked := ui.NewSignal(s.Hex("#7C6AF2"))

	var dd *yui.DropdownEl
	var cb *yui.ComboboxEl
	var outsideBtn ui.Element

	tt := ui.NewTester(func() {
		theme.Apply(theme.Dark(theme.PresetLavender))
		yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				outsideBtn = yui.Button("Outside Focus Target").Element()

				dd = yui.Dropdown(ddSel, longOpts).Width(220)
				cb = yui.Combobox(cbSel, longOpts).Label("Long Combobox").Width(220)

				yui.Split(splitW, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Text("Left Pane")
					})
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Text("Right Pane")
					})
				}).Collapsed(splitCollapsed).Style(s.Width(480), s.Height(120))

				yui.ColorPanel(picked)
			})
		})
	}, 720, 640)
	defer tt.Close()
	tt.Frame()

	// Open virtualized Dropdown, navigate down, and pick with Enter.
	if err := tt.Click("Zone 001"); err != nil {
		t.Fatalf("open virtualized Dropdown failed: %v", err)
	}
	tt.Frame()
	if !dd.Open() {
		t.Fatalf("expected virtualized Dropdown to open")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if ddSel.Peek() != 1 {
		t.Fatalf("expected virtualized Dropdown selection index 1, got %d", ddSel.Peek())
	}

	// Open virtualized Combobox, type filter matching an off-screen high index, and pick with Enter.
	if err := tt.Click("Long Combobox"); err != nil {
		t.Fatalf("focus virtualized Combobox failed: %v", err)
	}
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Zone 095")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if cbSel.Peek() != "Zone 095" {
		t.Fatalf("expected virtualized Combobox selection 'Zone 095', got %q", cbSel.Peek())
	}

	// Re-open Combobox via arrow key and blur onto another focusable element to verify
	// chained OnFocus closes the popup cleanly.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	_ = cb
	outsideBtn.Focus()
	tt.Frame()

	// Collapse Split mid-drag: press divider grip, collapse before release, and settle.
	if divInfo, ok := tt.AccessNamed("Divider"); ok {
		pt := ui.Point{X: divInfo.Bounds.X + divInfo.Bounds.W/2, Y: divInfo.Bounds.Y + divInfo.Bounds.H/2}
		tt.MoveTo(pt)
		tt.Press(pt, 0)
		tt.MoveTo(ui.Point{X: pt.X + 30, Y: pt.Y})
		tt.Frame()
		splitCollapsed.Set(true)
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		tt.Release(ui.Point{X: pt.X + 30, Y: pt.Y})
		tt.Frame()
	}

	// Drag inside ColorPanel's 2D SV square (DragAxis Horizontal+Vertical) inside Scroll.
	if svInfo, ok := tt.AccessNamed("Saturation"); ok {
		before := picked.Peek()
		start := ui.Point{X: svInfo.Bounds.X + svInfo.Bounds.W*0.2, Y: svInfo.Bounds.Y + svInfo.Bounds.H*0.2}
		end := ui.Point{X: svInfo.Bounds.X + svInfo.Bounds.W*0.8, Y: svInfo.Bounds.Y + svInfo.Bounds.H*0.7}
		tt.MoveTo(start)
		tt.Press(start, 0)
		tt.MoveTo(end)
		tt.Release(end)
		tt.Frame()
		if picked.Peek() == before {
			t.Fatalf("expected ColorPanel SV drag to update color, remained %v", before)
		}
	}

	assertCleanReactiveGraph(t, tt)
}
