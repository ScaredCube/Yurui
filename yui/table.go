package yui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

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
	for i, sp := range specs {
		w := sp.weight
		if w <= 0 {
			w = sp.minWidth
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

func colSizeAttr(px, fracs []float32, idx int) s.Attr {
	if len(px) == len(fracs) && idx >= 0 && idx < len(px) {
		return s.Of(s.Width(px[idx]), s.NoShrink(true))
	}
	var g float32 = 1
	if idx >= 0 && idx < len(fracs) && fracs[idx] > 0 {
		g = fracs[idx]
	}
	return s.Of(s.Grow(g), s.Shrink(1), s.MinWidth(0))
}

func colResizeHandle(
	h float32,
	availW ui.Reader[float32],
	fracs *ui.Signal[[]float32],
	specs []colSpec,
	minWidths []float32,
	idx int,
) ui.Element {
	held := ui.NewSignal(false)
	hovered := ui.NewSignal(false)
	var lastWinX float32
	tokSig := theme.Signal()

	handle := ui.Box().
		DragAxis(s.Horizontal).
		Style(
			s.Width(colDividerWidth),
			s.Height(h),
			s.NoShrink(true),
			s.Cursor(s.CursorResizeEW),
		).
		OnHover(func(hv bool) { hovered.Set(hv) }).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					if ev.Clicks == 2 {
						fracs.Set(initColFracs(specs))
						held.Set(false)
						return
					}
					held.Set(true)
					lastWinX = ev.Window.X
				}
			case ui.PointerMove:
				if held.Peek() {
					dx := ev.Window.X - lastWinX
					lastWinX = ev.Window.X
					aw := availW.Peek()
					if dx != 0 && aw > 1 {
						next := slices.Clone(fracs.Peek())
						dragColDivider(aw, next, minWidths, idx, dx)
						fracs.Set(next)
					}
				}
			case ui.PointerRelease, ui.PointerCancel:
				held.Set(false)
			}
		}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			tok := tokSig.Peek()
			lineCol := tok.BorderSubtle
			if held.Peek() || hovered.Peek() {
				lineCol = tok.Accent
			}
			p.Fill(ui.Rect{
				X: r.X + (r.W-1)/2,
				Y: r.Y + 3,
				W: 1,
				H: r.H - 6,
			}, lineCol, 0)
		})

	ui.Effect(func() {
		tokSig.Get()
		held.Get()
		hovered.Get()
		handle.Repaint()
	})
	return handle
}

// TableEl is a themed fluent-builder table where columns fill 100% of the
// table width and dragging dividers strictly redistributes width between
// adjacent columns.
type TableEl[T any, K comparable] struct {
	root         ui.Element
	list         *ui.ListElement[T, K]
	sel          *ui.Signal[K]
	customSel    *ui.Signal[s.Color]
	hasCustomSel *ui.Signal[bool]
	bordered     *ui.Signal[bool]
	rowMenu      *ui.Signal[func(m *MenuScope, item T)]
}

// Table creates a virtualized desktop table styled with Warm & Quiet surface
// and border tokens. Column dividers redistribute width between adjacent columns
// without pushing content outside the table bounds.
func Table[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, cols []ui.TableColumn, cell func(item T, col int)) *TableEl[T, K] {
	var zero K
	t := &TableEl[T, K]{
		sel:          ui.NewSignal(zero).OwnedWrite(),
		customSel:    ui.NewSignal(s.Color{}).OwnedWrite(),
		hasCustomSel: ui.NewSignal(false).OwnedWrite(),
		bordered:     ui.NewSignal(true).OwnedWrite(),
		rowMenu:      ui.NewSignalFunc[func(*MenuScope, T)](nil, nil).OwnedWrite(),
	}
	tokSig := theme.Signal()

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
	fracs := ui.NewSignalFunc(initColFracs(specs), nil)

	divCount := 0
	if len(cols) > 1 {
		divCount = len(cols) - 1
	}

	t.root = ui.Column().
		Style(
			s.Width(s.Fill),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				bw := float32(0)
				bc := s.Transparent
				if t.bordered.Get() {
					bw = 1
					bc = tok.BorderSubtle
				}
				return s.Of(
					s.Background(tok.BgSurface),
					s.Radius(tok.Radius.Container),
					s.BorderWidth(bw),
					s.BorderColor(bc),
				)
			}),
		).
		Children(func() {
			var availW *ui.Memo[float32]
			var pxMemo *ui.Memo[[]float32]

			headRow := ui.Row().
				Style(
					s.Width(s.Fill),
					s.Height(32),
					s.PaddingX(4),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Overflow(s.Clip),
					s.BorderWidth(0, 0, 1, 0),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(
							s.Background(cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.45)),
							s.BorderColor(tok.BorderSubtle),
						)
					}),
				)

			availW = ui.NewMemo(func() float32 {
				return headRow.Size().Get().Width - 8 - float32(divCount)*colDividerWidth
			})
			pxMemo = ui.NewMemoFunc(func() []float32 {
				return resolveColWidths(availW.Get(), fracs.Get(), minWidths)
			}, nil)

			headRow.Children(func() {
				for i, col := range cols {
					idx := i
					justify := s.Start
					switch col.Align {
					case s.Center:
						justify = s.Center
					case s.End:
						justify = s.End
					}
					ui.Row().
						Style(
							s.Height(32),
							s.PaddingX(8),
							s.Align(s.Center),
							s.Justify(justify),
							s.Overflow(s.Clip),
							s.Dynamic(func() s.Attr {
								return colSizeAttr(pxMemo.Get(), fracs.Get(), idx)
							}),
						).
						Children(func() {
							ui.Text(col.Title).Style(
								s.SingleLine(true),
								s.FontSize(11.5),
								s.FontWeight(600),
								s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
							)
						})

					if idx < len(cols)-1 {
						colResizeHandle(22, availW, fracs, specs, minWidths, idx)
					}
				}
			})

			// Do NOT wrap ui.List in ContainScroll: Element.OnScroll overwrites List's internal wheel handler.
			t.list = ui.List(items, key, func(item T, r ui.ListRow) {
				ui.Row().
					Style(
						s.Width(s.Fill),
						s.MinHeight(34),
						s.PaddingX(4),
						s.Align(s.Center),
						s.Overflow(s.Clip),
						s.BorderWidth(0, 0, 1, 0),
						s.Dynamic(func() s.Attr {
							return s.BorderColor(tokSig.Get().BorderSubtle.Alpha(0.55))
						}),
					).
					Children(func() {
						for colIdx, col := range cols {
							cIdx := colIdx
							justify := s.Start
							switch col.Align {
							case s.Center:
								justify = s.Center
							case s.End:
								justify = s.End
							}
							ui.Row().
								Style(
									s.Padding(6, 8),
									s.Align(s.Center),
									s.Justify(justify),
									s.Overflow(s.Clip),
									s.Dynamic(func() s.Attr {
										return colSizeAttr(pxMemo.Get(), fracs.Get(), cIdx)
									}),
								).
								Children(func() {
									if cell != nil {
										cell(item, cIdx)
									}
								})

							if cIdx < len(cols)-1 {
								ui.Box().Style(s.Width(colDividerWidth), s.NoShrink(true))
							}
						}
					})

				ui.Show(func() bool { return t.rowMenu.Get() != nil }, func() {
					rmOpen := ui.NewSignal(false)
					ui.Watch(rmOpen.Get, func(open, _ bool) {
						if open && t.rowMenu.Peek() != nil {
							t.sel.Set(key(item))
						}
					})
					ContextMenu(r.Element(), rmOpen, func(m *MenuScope) {
						if fn := t.rowMenu.Peek(); fn != nil {
							fn(m, item)
						}
					})
				})
			}).
				Select(t.sel).
				KeepAccent().
				RowStyle(s.Of(s.Radius(0), s.Padding(0))).
				Style(s.Width(s.Fill), s.Grow(1))

			ui.Effect(func() {
				tok := tokSig.Get()
				selBg := cachedMixOklab(tok.Accent, tok.BgSurface, 0.85)
				if t.hasCustomSel.Get() {
					selBg = t.customSel.Get()
				}
				t.list.SelectionColor(selBg)
			})
		})

	containScrollGuard(t.root, t.list.Element)
	return t
}

// Select binds row selection to an external key signal.
func (t *TableEl[T, K]) Select(sig *ui.Signal[K]) *TableEl[T, K] {
	if sig != nil {
		t.sel = sig
		if t.list != nil {
			t.list.Select(sig)
		}
	}
	return t
}

// SelectionColor overrides the selected row highlight background color.
func (t *TableEl[T, K]) SelectionColor(c s.Color) *TableEl[T, K] {
	t.customSel.Set(c)
	t.hasCustomSel.Set(c.IsSet())
	return t
}

// Fill stretches the table container to fill both width and height of its parent.
func (t *TableEl[T, K]) Fill() *TableEl[T, K] {
	t.root.Style(s.Width(s.Fill), s.Height(s.Fill))
	return t
}

// FillWidth stretches the table container horizontally.
func (t *TableEl[T, K]) FillWidth() *TableEl[T, K] {
	t.root.Style(s.Width(s.Fill))
	return t
}

// Height fixes the table height in DIPs.
func (t *TableEl[T, K]) Height(h float32) *TableEl[T, K] {
	t.root.Style(s.Height(h))
	return t
}

// MinHeight sets the minimum table height in DIPs.
func (t *TableEl[T, K]) MinHeight(h float32) *TableEl[T, K] {
	t.root.Style(s.MinHeight(h))
	return t
}

// Grow sets the flex grow factor of the table container.
func (t *TableEl[T, K]) Grow(f float32) *TableEl[T, K] {
	t.root.Style(s.Grow(f))
	return t
}

// Borderless removes the outer 1px border (useful when embedded inside a Card or Split).
func (t *TableEl[T, K]) Borderless() *TableEl[T, K] {
	t.bordered.Set(false)
	return t
}

// OnChange registers a callback invoked when row selection changes.
func (t *TableEl[T, K]) OnChange(fn func()) *TableEl[T, K] {
	if t.list != nil {
		t.list.OnChange(fn)
	}
	return t
}

// OnActivate registers a callback invoked when a row is double-clicked or activated with Enter.
func (t *TableEl[T, K]) OnActivate(fn func(item T)) *TableEl[T, K] {
	if t.list != nil {
		t.list.OnActivate(fn)
	}
	return t
}

// RowMenu attaches a right-click context menu to every table row.
func (t *TableEl[T, K]) RowMenu(fn func(m *MenuScope, item T)) *TableEl[T, K] {
	t.rowMenu.Set(fn)
	return t
}

// TrackScroll binds a ScrollState to the table's internal list scroller.
func (t *TableEl[T, K]) TrackScroll(sc *ui.ScrollState) *TableEl[T, K] {
	if sc != nil && t.list != nil {
		t.list.TrackScroll(sc)
	}
	return t
}

// Element returns the underlying table container ui.Element.
func (t *TableEl[T, K]) Element() ui.Element {
	return t.root
}
