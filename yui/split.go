package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

const (
	yuiSplitMinPane float32 = 40
	yuiSplitGrip    float32 = 6
	yuiSplitStep    float32 = 10
)

// SplitEl is a fluent-builder resizable split pane container supporting pointer
// drag, arrow-key nudging, double-click reset, and spring-animated collapse.
type SplitEl struct {
	root        ui.Element
	size        *ui.Signal[float32]
	vertical    bool
	percent     bool
	second      *ui.Signal[bool]
	gap         *ui.Signal[float32]
	gapSet      *ui.Signal[bool]
	limits      *ui.Signal[ui.SplitLimits]
	limitsFn    *ui.Signal[func(room float32) ui.SplitLimits]
	resetVal    *ui.Signal[float32]
	hasReset    *ui.Signal[bool]
	collapsedFn *ui.Signal[func() bool]
	dragging    *ui.Signal[bool]
	hovered     *ui.Signal[bool]
	onChange    func()
}

// Split lays out first and second side by side, storing the primary pane's DIP
// width in size.
func Split(size *ui.Signal[float32], first, second func()) *SplitEl {
	return newSplit(size, first, second, false, false)
}

// SplitVertical lays out first above second, storing the primary pane's DIP
// height in size.
func SplitVertical(size *ui.Signal[float32], first, second func()) *SplitEl {
	return newSplit(size, first, second, true, false)
}

// SplitPercent lays out first and second side by side by percentage (0..100).
func SplitPercent(pct *ui.Signal[float32], first, second func()) *SplitEl {
	return newSplit(pct, first, second, false, true)
}

// SplitVerticalPercent lays out first above second by percentage (0..100).
func SplitVerticalPercent(pct *ui.Signal[float32], first, second func()) *SplitEl {
	return newSplit(pct, first, second, true, true)
}

func swapLimits(l ui.SplitLimits) ui.SplitLimits {
	return ui.SplitLimits{
		FirstMin:  l.SecondMin,
		FirstMax:  l.SecondMax,
		SecondMin: l.FirstMin,
		SecondMax: l.FirstMax,
	}
}

func fitSplitSize(v, total, gap float32, l ui.SplitLimits, minPane float32) float32 {
	firstMin := max(l.FirstMin, minPane)
	secondMin := max(l.SecondMin, minPane)
	if l.FirstMax > 0 {
		v = min(v, max(l.FirstMax, firstMin))
	}
	if total > 0 {
		room := total - gap
		if l.SecondMax > 0 {
			at := room - max(l.SecondMax, secondMin)
			if l.FirstMax > 0 {
				at = min(at, max(l.FirstMax, firstMin))
			}
			v = max(v, at)
		}
		v = min(v, room-secondMin)
	}
	return max(v, firstMin)
}

func newSplit(size *ui.Signal[float32], first, second func(), vertical, percent bool) *SplitEl {
	if size == nil {
		if percent {
			size = ui.NewSignal(float32(50)).OwnedWrite()
		} else {
			size = ui.NewSignal(float32(220)).OwnedWrite()
		}
	}

	tokSig := theme.Signal()
	sp := &SplitEl{
		size:        size,
		vertical:    vertical,
		percent:     percent,
		second:      ui.NewSignal(false).OwnedWrite(),
		gap:         ui.NewSignal(float32(1)).OwnedWrite(),
		gapSet:      ui.NewSignal(false).OwnedWrite(),
		limits:      ui.NewSignal(ui.SplitLimits{}).OwnedWrite(),
		limitsFn:    ui.NewSignalFunc[func(room float32) ui.SplitLimits](nil, nil).OwnedWrite(),
		resetVal:    ui.NewSignal(float32(0)).OwnedWrite(),
		hasReset:    ui.NewSignal(false).OwnedWrite(),
		collapsedFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		dragging:    ui.NewSignal(false).OwnedWrite(),
		hovered:     ui.NewSignal(false).OwnedWrite(),
	}

	collapsed := ui.NewMemo(func() bool {
		return sp.collapsedFn.Get()()
	})
	ui.Watch(collapsed.Get, func(c, _ bool) {
		if c && sp.dragging.Peek() {
			sp.dragging.Set(false)
		}
	})
	effLimitsFor := func(total float32, peek bool) ui.SplitLimits {
		var fn func(room float32) ui.SplitLimits
		var l ui.SplitLimits
		var isSecond bool
		if peek {
			fn = sp.limitsFn.Peek()
			isSecond = sp.second.Peek()
		} else {
			fn = sp.limitsFn.Get()
			isSecond = sp.second.Get()
		}
		if fn != nil {
			l = fn(total)
			l.FirstMin, l.FirstMax = max(l.FirstMin, 0), max(l.FirstMax, 0)
			l.SecondMin, l.SecondMax = max(l.SecondMin, 0), max(l.SecondMax, 0)
		} else if peek {
			l = sp.limits.Peek()
		} else {
			l = sp.limits.Get()
		}
		if isSecond {
			return swapLimits(l)
		}
		return l
	}

	dirAttr := s.Direction(s.Horizontal)
	if vertical {
		dirAttr = s.Direction(s.Vertical)
	}
	sp.root = ui.Box().Style(
		dirAttr,
		s.Align(s.Stretch),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Overflow(s.Clip),
	)

	rootTotal := func() float32 {
		sz := sp.root.Size().Peek()
		if vertical {
			return sz.Height
		}
		return sz.Width
	}
	rootTotalReactive := func() float32 {
		sz := sp.root.Size().Get()
		if vertical {
			return sz.Height
		}
		return sz.Width
	}
	trackedDIPs := func(total float32, peek bool) (float32, bool) {
		var raw float32
		if peek {
			raw = sp.size.Peek()
		} else {
			raw = sp.size.Get()
		}
		var gapVal float32
		if peek {
			gapVal = sp.gap.Peek()
		} else {
			gapVal = sp.gap.Get()
		}
		lim := effLimitsFor(total, peek)
		if sp.percent {
			pct := min(max(raw, 0), 100)
			if total <= gapVal {
				return pct, false
			}
			v := pct / 100 * (total - gapVal)
			return fitSplitSize(v, total, gapVal, lim, yuiSplitMinPane), true
		}
		return fitSplitSize(raw, total, gapVal, lim, yuiSplitMinPane), true
	}
	toward := func() float32 {
		if sp.second.Peek() {
			return -1
		}
		return 1
	}
	setSplitDIPs := func(v float32) {
		total := rootTotal()
		gapVal := sp.gap.Peek()
		v = fitSplitSize(v, total, gapVal, effLimitsFor(total, true), yuiSplitMinPane)
		if sp.percent {
			if total <= gapVal {
				return
			}
			v = v * 100 / (total - gapVal)
		}
		sp.size.Set(v)
		if sp.onChange != nil {
			sp.onChange()
		}
	}

	paneStyle := func(forSecond bool) s.Attr {
		return s.Of(
			s.Overflow(s.Clip),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				if sp.second.Get() != forSecond || sp.dragging.Get() {
					return ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: -1}})
				}
				return ui.Animate(&ui.Transition{
					Animation: motion.PanelSlide,
					Width:     !vertical,
					Height:    vertical,
				})
			}),
			s.Dynamic(func() s.Attr {
				isTracked := sp.second.Get() == forSecond
				if !isTracked {
					if vertical {
						return s.Of(s.Grow(1), s.Shrink(1), s.Width(s.Fill), s.Height(s.Auto))
					}
					return s.Of(s.Grow(1), s.Shrink(1), s.Height(s.Fill), s.Width(s.Auto))
				}

				var along s.Length
				if collapsed.Get() {
					along = s.Px(0)
				} else {
					total := rootTotalReactive()
					v, isPx := trackedDIPs(total, false)
					if isPx {
						along = s.Px(v)
					} else {
						along = s.Percent(v)
					}
				}
				if vertical {
					return s.Of(s.Grow(0), s.NoShrink(true), s.Width(s.Fill), s.Height(along))
				}
				return s.Of(s.Grow(0), s.NoShrink(true), s.Height(s.Fill), s.Width(along))
			}),
		)
	}

	paneInnerStyle := func(forSecond bool) s.Attr {
		return s.Dynamic(func() s.Attr {
			if sp.second.Get() != forSecond {
				return s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
			}
			total := rootTotalReactive()
			v, isPx := trackedDIPs(total, false)
			along := s.Percent(v)
			if isPx {
				along = s.Px(v)
			}
			if vertical {
				return s.Of(s.Width(s.Fill), s.Height(along), s.NoShrink(true), s.MinWidth(0))
			}
			return s.Of(s.Width(along), s.Height(s.Fill), s.NoShrink(true), s.MinHeight(0))
		})
	}

	sp.root.Children(func() {
		paneA := ui.Box().
			Disabled(func() bool { return !sp.second.Get() && collapsed.Get() }).
			Style(paneStyle(false))
		paneA.Children(func() {
			if first != nil {
				ui.Box().Style(paneInnerStyle(false)).Children(first)
			}
		})

		locSig := LocaleSignal()
		div := ui.Box().
			Focusable().
			Role(ui.RoleSplitter).
			Label(func() string { return locSig.Get().Divider }).
			Disabled(collapsed).
			Style(
				s.Position(s.Relative),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if sp.dragging.Get() {
						return ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: -1}})
					}
					return ui.Animate(&ui.Transition{
						Animation: motion.PanelSlide,
						Width:     !vertical,
						Height:    vertical,
					})
				}),
				s.Dynamic(func() s.Attr {
					g := sp.gap.Get()
					if collapsed.Get() {
						g = 0
					}
					if vertical {
						return s.Of(s.Width(s.Fill), s.Height(s.Px(g)))
					}
					return s.Of(s.Height(s.Fill), s.Width(s.Px(g)))
				}),
			).
			OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 || collapsed.Peek() {
					return false
				}
				cur, ok := trackedDIPs(rootTotal(), true)
				if !ok {
					return false
				}
				back, forth := ui.KeyLeft, ui.KeyRight
				if vertical {
					back, forth = ui.KeyUp, ui.KeyDown
				}
				switch k.Key {
				case back:
					setSplitDIPs(cur - toward()*yuiSplitStep)
					return true
				case forth:
					setSplitDIPs(cur + toward()*yuiSplitStep)
					return true
				default:
					return false
				}
			}).
			Draw(func(p *ui.Painter, r ui.Rect) {
				if collapsed.Peek() || r.W <= 0 || r.H <= 0 {
					return
				}
				tok := tokSig.Peek()
				active := sp.dragging.Peek() || sp.hovered.Peek()
				if sp.gapSet.Peek() {
					if !active {
						return
					}
					line := ui.Rect{X: r.X + (r.W-1)/2, Y: r.Y, W: 1, H: r.H}
					if vertical {
						line = ui.Rect{X: r.X, Y: r.Y + (r.H-1)/2, W: r.W, H: 1}
					}
					p.Fill(line, tok.Accent, 0)
					return
				}
				col := tok.BorderSubtle
				if active {
					col = tok.Accent
				}
				p.Fill(r, col, 0)
			})

		div.Children(func() {
			var dragFrom, dragPtr float32
			dragAxis := s.Horizontal
			if vertical {
				dragAxis = s.Vertical
			}
			ui.Show(func() bool { return !collapsed.Get() }, func() {
				grip := ui.Box().
					DragAxis(dragAxis).
					Style(s.Dynamic(func() s.Attr {
						g := sp.gap.Get()
						gripSz := max(yuiSplitGrip, g)
						offset := (g - gripSz) / 2
						if vertical {
							return s.Of(
								s.Position(s.Absolute),
								s.Top(0),
								s.Left(0),
								s.Right(0),
								s.Height(gripSz),
								s.Y(offset),
								s.HitSlop(3, 0),
								s.Cursor(s.CursorResizeNS),
							)
						}
						return s.Of(
							s.Position(s.Absolute),
							s.Left(0),
							s.Top(0),
							s.Bottom(0),
							s.Width(gripSz),
							s.X(offset),
							s.HitSlop(0, 3),
							s.Cursor(s.CursorResizeEW),
						)
					})).
					OnHover(func(in bool) { sp.hovered.Set(in) }).
					OnPointer(func(ev ui.PointerEvent) {
						if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
							return
						}
						along := ev.Window.X
						if vertical {
							along = ev.Window.Y
						}
						switch ev.Kind {
						case ui.PointerPress:
							if ev.Clicks == 2 && sp.hasReset.Peek() {
								v := sp.resetVal.Peek()
								if sp.percent {
									v = min(max(v, 0), 100)
								} else {
									total := rootTotal()
									v = fitSplitSize(v, total, sp.gap.Peek(), effLimitsFor(total, true), yuiSplitMinPane)
								}
								sp.size.Set(v)
								if sp.onChange != nil {
									sp.onChange()
								}
								return
							}
							cur, _ := trackedDIPs(rootTotal(), true)
							dragFrom = cur
							dragPtr = along
							sp.dragging.Set(true)
						case ui.PointerMove:
							if !sp.dragging.Peek() {
								return
							}
							d := along - dragPtr
							setSplitDIPs(dragFrom + d*toward())
						case ui.PointerRelease, ui.PointerCancel:
							sp.dragging.Set(false)
						}
					})
				_ = grip
			})
		})

		ui.Effect(func() {
			tokSig.Get()
			sp.hovered.Get()
			sp.dragging.Get()
			sp.gapSet.Get()
			collapsed.Get()
			div.Repaint()
		})

		paneB := ui.Box().
			Disabled(func() bool { return sp.second.Get() && collapsed.Get() }).
			Style(paneStyle(true))
		paneB.Children(func() {
			if second != nil {
				ui.Box().Style(paneInnerStyle(true)).Children(second)
			}
		})
	})

	return sp
}

// Limits constrains the primary pane's minimum and maximum size in DIPs.
func (sp *SplitEl) Limits(firstMin, firstMax float32) *SplitEl {
	sp.limitsFn.Set(nil)
	sp.limits.Set(ui.SplitLimits{
		FirstMin: max(firstMin, 0),
		FirstMax: max(firstMax, 0),
	})
	return sp
}

// FullLimits constrains both panes using ui.SplitLimits.
func (sp *SplitEl) FullLimits(l ui.SplitLimits) *SplitEl {
	sp.limitsFn.Set(nil)
	l.FirstMin, l.FirstMax = max(l.FirstMin, 0), max(l.FirstMax, 0)
	l.SecondMin, l.SecondMax = max(l.SecondMin, 0), max(l.SecondMax, 0)
	sp.limits.Set(l)
	return sp
}

// LimitsFunc constrains the panes dynamically from the split container's current room in DIPs.
// Of Limits, FullLimits, and LimitsFunc, the last called decides; a nil fn clears dynamic limits.
func (sp *SplitEl) LimitsFunc(fn func(room float32) ui.SplitLimits) *SplitEl {
	sp.limitsFn.Set(fn)
	return sp
}

// Reset restores the split size to v when the divider is double-clicked.
func (sp *SplitEl) Reset(v float32) *SplitEl {
	sp.resetVal.Set(v)
	sp.hasReset.Set(true)
	return sp
}

// Second binds the tracked size/percent signal to the second pane instead of the first.
func (sp *SplitEl) Second() *SplitEl {
	sp.second.Set(true)
	return sp
}

// Gap separates the two panes by v DIPs without drawing the 1px divider line.
func (sp *SplitEl) Gap(v float32) *SplitEl {
	sp.gap.Set(max(v, 0))
	sp.gapSet.Set(true)
	return sp
}

// Fill stretches the split container to fill both width and height of its parent.
func (sp *SplitEl) Fill() *SplitEl {
	sp.root.Style(s.Width(s.Fill), s.Height(s.Fill))
	return sp
}

// FillWidth stretches the split container horizontally.
func (sp *SplitEl) FillWidth() *SplitEl {
	sp.root.Style(s.Width(s.Fill))
	return sp
}

// Grow sets the flex grow factor of the split container.
func (sp *SplitEl) Grow(f float32) *SplitEl {
	sp.root.Style(s.Grow(f))
	return sp
}

// Collapsed smoothly collapses the tracked pane and divider to 0 while v is true,
// letting the other pane expand smoothly without losing state.
// Accepts bool, func() bool, or ui.Reader[bool].
func (sp *SplitEl) Collapsed(v any) *SplitEl {
	sp.collapsedFn.Set(anyBoolGetter(v))
	return sp
}

// Style merges additional style attributes onto the split container.
func (sp *SplitEl) Style(attrs ...s.Attr) *SplitEl {
	sp.root.Style(attrs...)
	return sp
}

// OnChange registers a callback invoked when the user moves or resets the divider.
func (sp *SplitEl) OnChange(fn func()) *SplitEl {
	sp.onChange = fn
	return sp
}

// Element returns the underlying ui.Element.
func (sp *SplitEl) Element() ui.Element {
	return sp.root
}
