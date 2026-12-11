package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

const colDividerWidth = float32(9)

type colSpec struct {
	weight   float32
	minWidth float32
}

func initColFracs(specs []colSpec) []float32 {
	n := len(specs)
	if n == 0 {
		return nil
	}
	fracs := make([]float32, n)
	var sum float32
	for i, s := range specs {
		w := s.weight
		if w <= 0 {
			w = s.minWidth
			if w < 160 {
				w = 160
			}
		}
		fracs[i] = w
		sum += w
	}
	if sum <= 0 {
		even := float32(1) / float32(n)
		for i := range fracs {
			fracs[i] = even
		}
		return fracs
	}
	for i := range fracs {
		fracs[i] /= sum
	}
	return fracs
}

func resolveColWidths(availW float32, fracs, minWidths []float32) []float32 {
	n := len(fracs)
	if n == 0 || availW <= 1 || len(minWidths) != n {
		return nil
	}

	effMin := make([]float32, n)
	var minSum float32
	for i := range effMin {
		m := minWidths[i]
		if m < 0 {
			m = 0
		}
		effMin[i] = m
		minSum += m
	}
	if minSum > availW && minSum > 0 {
		scale := availW / minSum
		for i := range effMin {
			effMin[i] *= scale
		}
	}

	locked := make([]bool, n)
	px := make([]float32, n)
	for pass := 0; pass < n; pass++ {
		var lockedW, unlockedFrac float32
		for i := 0; i < n; i++ {
			if locked[i] {
				lockedW += px[i]
			} else {
				unlockedFrac += fracs[i]
			}
		}
		rem := availW - lockedW
		if rem < 0 {
			rem = 0
		}
		changed := false
		for i := 0; i < n; i++ {
			if locked[i] {
				continue
			}
			var share float32
			if unlockedFrac > 0 {
				share = rem * (fracs[i] / unlockedFrac)
			} else {
				share = rem / float32(n-pass)
			}
			if share < effMin[i] {
				px[i] = effMin[i]
				locked[i] = true
				changed = true
			} else {
				px[i] = share
			}
		}
		if !changed {
			break
		}
	}

	if n > 0 {
		var prevSum float32
		for i := 0; i < n-1; i++ {
			prevSum += px[i]
		}
		last := availW - prevSum
		if last < 0 {
			last = 0
		}
		px[n-1] = last
	}
	return px
}

func dragColDivider(availW float32, fracs, minWidths []float32, dividerIdx int, dx float32) {
	n := len(fracs)
	if availW <= 1 || dividerIdx < 0 || dividerIdx+1 >= n || dx == 0 {
		return
	}
	px := resolveColWidths(availW, fracs, minWidths)
	if len(px) != n {
		return
	}

	pairSum := px[dividerIdx] + px[dividerIdx+1]
	minL, minR := minWidths[dividerIdx], minWidths[dividerIdx+1]
	if minL+minR > pairSum && (minL+minR) > 0 {
		scale := pairSum / (minL + minR)
		minL *= scale
		minR = pairSum - minL
	}

	newL := px[dividerIdx] + dx
	if newL < minL {
		newL = minL
	}
	if maxL := pairSum - minR; newL > maxL {
		newL = maxL
	}
	px[dividerIdx] = newL
	px[dividerIdx+1] = pairSum - newL

	for i := 0; i < n; i++ {
		fracs[i] = px[i] / availW
	}
}

func applyResolvedColSize(el ui.Element, px, fracs []float32, idx int) {
	if len(px) == len(fracs) && idx >= 0 && idx < len(px) {
		el.Width(px[idx]).Shrink(0)
		return
	}
	var g float32 = 1
	if idx >= 0 && idx < len(fracs) && fracs[idx] > 0 {
		g = fracs[idx]
	}
	el.Grow(g).Shrink(1).MinWidth(0)
}

type tableStateKey struct{}

type tableInternalState struct {
	list        ui.ListState
	selIdx      int
	selInit     bool
	lastAutoSel ui.Color
	wasFocused  bool
	fracs       []float32
	colCount    int
	rowMenu     func(m *MenuScope, row int)
	cfgPulse    float32
}

type tableRowMenuKey struct{}

type tableRowMenuState struct {
	open bool
}

// TableEl is a themed fluent-builder table where columns fill 100% of the
// table width and dragging dividers strictly redistributes width between
// adjacent columns.
type TableEl struct {
	root     ui.Element
	list     ui.Element
	state    *ui.ListState
	internal *tableInternalState
	tok      theme.Tokens
	bordered bool
}

// Table creates a virtualized desktop table styled with Warm & Quiet surface
// and border tokens. Column dividers redistribute width between adjacent columns
// without pushing content outside the table bounds.
func Table(c *ui.Context, state *ui.ListState, cols []ui.TableColumn, n int, cell func(row, col int)) *TableEl {
	tok := theme.Current(c)
	root := ui.Column(c).
		FillWidth().
		Background(tok.BgSurface).
		Radius(tok.Radius.Container).
		Clip()

	ist := ui.Local(root, tableStateKey{}, func() tableInternalState {
		return tableInternalState{
			selIdx:  -1,
			selInit: true,
		}
	})
	if ist != nil && !ist.selInit {
		ist.selIdx = -1
		ist.selInit = true
	}
	if state == nil && ist != nil {
		state = &ist.list
	}
	if state != nil {
		if state.Selected == nil && state.Selection == nil && ist != nil {
			state.Selected = &ist.selIdx
		}
		// Use a subtle theme-aware accent tint with KeepAccent so row selection
		// adapts cleanly to both dark and light modes and keeps text legible.
		autoSel := cachedMixOklab(tok.Accent, tok.BgSurface, 0.85)
		if state.SelectionColor == (ui.Color{}) || (ist != nil && state.SelectionColor == ist.lastAutoSel) {
			state.SelectionColor = autoSel
			if ist != nil {
				ist.lastAutoSel = autoSel
			}
		}
		state.KeepAccent = true
	}

	specs := make([]colSpec, len(cols))
	minWidths := make([]float32, len(cols))
	for i, col := range cols {
		minW := col.MinWidth
		if minW <= 0 {
			minW = 64
			if col.Width > 0 && col.Width < minW {
				minW = col.Width
			}
		}
		specs[i] = colSpec{weight: col.Width, minWidth: minW}
		minWidths[i] = minW
	}

	if ist != nil && (ist.colCount != len(cols) || len(ist.fracs) != len(cols)) {
		ist.fracs = initColFracs(specs)
		ist.colCount = len(cols)
	}
	var fracs []float32
	if ist != nil {
		fracs = ist.fracs
	} else {
		fracs = initColFracs(specs)
	}

	var listEl ui.Element
	root.Children(func() {
		headRow := ui.Row(c).
			FillWidth().
			Height(32).
			PaddingX(4).
			Shrink(0).
			Background(cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.45)).
			BorderWidth(0, 0, 1, 0).
			BorderColor(tok.BorderSubtle).
			AlignItems(ui.Center).
			Clip()

		divCount := 0
		if len(cols) > 1 {
			divCount = len(cols) - 1
		}
		availW := headRow.Bounds().W - 8 - float32(divCount)*colDividerWidth
		px := resolveColWidths(availW, fracs, minWidths)

		headRow.Children(func() {
			for i, col := range cols {
				idx := i
				hCell := ui.Row(c).
					Height(32).
					PaddingX(8).
					AlignItems(ui.Center).
					Clip()
				switch col.Align {
				case ui.Center:
					hCell.Justify(ui.Center)
				case ui.End:
					hCell.Justify(ui.End)
				}
				applyResolvedColSize(hCell, px, fracs, idx)
				hCell.Children(func() {
					ui.Text(c, col.Title).
						SingleLine().
						FontSize(11.5).
						FontWeight(600).
						TextColor(tok.TextSecondary)
				})

				if idx < len(cols)-1 {
					handle := ui.Box(c).
						Width(colDividerWidth).
						Height(22).
						Shrink(0).
						Cursor(ui.CursorResizeEW)
					dx, _, held := handle.Dragged()
					if handle.DoubleClicked() && ist != nil {
						reset := initColFracs(specs)
						copy(ist.fracs, reset)
					} else if held && dx != 0 && availW > 1 {
						dragColDivider(availW, fracs, minWidths, idx, dx)
					}

					lineCol := tok.BorderSubtle
					if held || handle.Hovered() {
						lineCol = tok.Accent
					}
					handle.Draw(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{
							X: r.X + (r.W-1)/2,
							Y: r.Y + 3,
							W: 1,
							H: r.H - 6,
						}, lineCol, 0)
					})
				}
			}
		})

		anyRowMenuOpen := false
		listEl = ContainScroll(ui.List(c, state, n, func(row int) {
			rowIdx := row
			rowEl := ui.Row(c).
				FillWidth().
				MinHeight(34).
				PaddingX(4).
				AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).
				BorderColor(tok.BorderSubtle.Alpha(0.55)).
				Clip()

			rowEl.Children(func() {
				for colIdx, col := range cols {
					cBox := ui.Row(c).
						Padding(6, 8).
						AlignItems(ui.Center).
						Clip()
					switch col.Align {
					case ui.Center:
						cBox.Justify(ui.Center)
					case ui.End:
						cBox.Justify(ui.End)
					}
					applyResolvedColSize(cBox, px, fracs, colIdx)
					cBox.Children(func() {
						if cell != nil {
							cell(rowIdx, colIdx)
						}
					})

					if colIdx < len(cols)-1 {
						ui.Box(c).Width(colDividerWidth).Shrink(0)
					}
				}
			})

			if ist != nil && ist.rowMenu != nil {
				rm := ui.Local(rowEl, tableRowMenuKey{}, func() tableRowMenuState {
					return tableRowMenuState{}
				})
				if rm != nil {
					if rm.open {
						anyRowMenuOpen = true
						if state != nil && state.Selected != nil {
							*state.Selected = rowIdx
						}
					}
					ContextMenu(c, rowEl, &rm.open, func(m *MenuScope) {
						ist.rowMenu(m, rowIdx)
					})
				}
			}
		}).Fill())

		if state != nil && ist != nil {
			focused := state.FocusWithin(c)
			if ist.wasFocused && !focused && !anyRowMenuOpen && state.Selected != nil && *state.Selected >= 0 {
				*state.Selected = -1
			}
			ist.wasFocused = focused
		}
	})

	t := &TableEl{
		root:     root,
		list:     listEl,
		state:    state,
		internal: ist,
		tok:      tok,
		bordered: true,
	}
	t.sync()
	return t
}

func (t *TableEl) sync() {
	if t.bordered {
		t.root.Border(1, t.tok.BorderSubtle)
	} else {
		t.root.Border(0, ui.Transparent)
	}
}

// SelectionColor overrides the selected row highlight background color.
func (t *TableEl) SelectionColor(c ui.Color) *TableEl {
	if t.state != nil {
		t.state.SelectionColor = c
	}
	return t
}

// Fill stretches the table container to fill both width and height of its parent.
func (t *TableEl) Fill() *TableEl {
	t.root.Fill()
	return t
}

// FillWidth stretches the table container horizontally.
func (t *TableEl) FillWidth() *TableEl {
	t.root.FillWidth()
	return t
}

// Height fixes the table height in DIPs.
func (t *TableEl) Height(h float32) *TableEl {
	t.root.Height(h)
	return t
}

// MinHeight sets the minimum table height in DIPs.
func (t *TableEl) MinHeight(h float32) *TableEl {
	t.root.MinHeight(h)
	return t
}

// Grow sets the flex grow factor of the table container.
func (t *TableEl) Grow(f float32) *TableEl {
	t.root.Grow(f)
	return t
}

// Borderless removes the outer 1px border (useful when embedded inside a Card or Split).
func (t *TableEl) Borderless() *TableEl {
	t.bordered = false
	t.sync()
	return t
}

// Changed reports whether row selection changed on the current frame.
func (t *TableEl) Changed() bool {
	return t.list.Changed()
}

// Submitted reports whether a row was double-clicked or activated with Enter.
func (t *TableEl) Submitted() bool {
	return t.list.Submitted()
}

// RowMenu attaches a right-click context menu to every table row.
func (t *TableEl) RowMenu(fn func(m *MenuScope, row int)) *TableEl {
	if t.internal != nil {
		needRefresh := t.internal.rowMenu == nil && fn != nil
		t.internal.rowMenu = fn
		if needRefresh {
			t.internal.cfgPulse = 1 - t.internal.cfgPulse
			t.root.AnimateTo("cfg", t.internal.cfgPulse, motion.ColorFade)
		}
	}
	return t
}

// Element returns the underlying table container ui.Element.
func (t *TableEl) Element() ui.Element {
	return t.root
}
