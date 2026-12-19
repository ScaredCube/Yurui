package yui_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func TestPopupReopenNoReverseMotion(t *testing.T) {
	sel := ui.NewSignal(0)
	opts := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon"}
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

	// Verify Dropdown (flipped above) produces identical motion on 1st and 2nd open (no Flip inversion).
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
	if math.Abs(float64(ddDY[0]-ddDY[1])) > 0.1 {
		t.Fatalf("Dropdown motion inverted on reopen: open1 dy=%.2f, open2 dy=%.2f", ddDY[0], ddDY[1])
	}

	// Verify Popconfirm (SideTop) also produces identical motion across repeated opens.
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
