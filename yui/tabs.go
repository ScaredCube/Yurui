package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// TabItem defines a segmented tab entry with a label and optional leading SVG icon.
type TabItem struct {
	Label     string
	LabelFunc func() string
	Icon      *ui.SVG
}

// TabsEl is a segmented control with a spring-animated sliding active pill.
type TabsEl struct {
	track ui.Element
	size  *ui.Signal[ControlSize]
	full  *ui.Signal[bool]
}

// Tabs creates a segmented control bound to active with spring sliding indicator.
func Tabs(active *ui.Signal[int], items ...string) *TabsEl {
	tabItems := make([]TabItem, len(items))
	for i, lbl := range items {
		tabItems[i] = TabItem{Label: lbl}
	}
	return TabsWithIcons(active, tabItems...)
}

// TabsWithIcons creates a segmented control supporting optional per-tab SVG icons.
func TabsWithIcons(active *ui.Signal[int], items ...TabItem) *TabsEl {
	t := &TabsEl{
		size: ui.NewSignal(SizeMD).OwnedWrite(),
		full: ui.NewSignal(false).OwnedWrite(),
	}

	parts := ui.SegmentedBase(active)
	tokSig := theme.Signal()
	track := parts.Group
	t.track = track

	segments := make([]ui.Element, len(items))
	indX := ui.NewAnimated(0, motion.TabSlide)
	indW := ui.NewAnimated(0, motion.TabSlide)
	initialized := false

	tabMetrics := func(sz ControlSize) (h, fs, iconDim float32) {
		tok := tokSig.Get()
		h = controlHeight(tok, sz)
		fs = controlFontSize(tok, sz)
		iconDim = 14
		if sz == SizeSM {
			iconDim = 13
		} else if sz == SizeLG {
			iconDim = 15
		}
		return h, fs, iconDim
	}

	track.Style(
		s.Align(s.Stretch),
		s.BorderWidth(1),
		s.Radius(8),
		s.Padding(3),
		s.Gap(2),
		s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			h, _, _ := tabMetrics(t.size.Get())
			if t.full.Get() {
				return s.Of(
					s.Height(h),
					s.Width(s.Fill),
					s.Background(tok.BgMuted),
					s.BorderColor(tok.BorderSubtle),
				)
			}
			return s.Of(
				s.Height(h),
				s.Background(tok.BgMuted),
				s.BorderColor(tok.BorderSubtle),
			)
		}),
	)

	track.Children(func() {
		for i, item := range items {
			idx := i
			it := item
			lbl := func() string {
				if it.LabelFunc != nil {
					return it.LabelFunc()
				}
				return it.Label
			}
			seg := parts.Segment().
				Group().
				Label(lbl).
				FocusRing(true).
				FocusRingOffset(0)
			segments[idx] = seg

			isSel := ui.NewMemo(func() bool {
				return active != nil && active.Get() == idx
			})

			seg.Style(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Gap(6),
				s.PaddingX(12),
				s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					if t.full.Get() {
						return s.Of(s.Radius(tok.Radius.Control), s.Width(0), s.Grow(1))
					}
					return s.Radius(tok.Radius.Control)
				}),
			).Children(func() {
				if item.Icon != nil {
					ui.Icon(item.Icon).Style(
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							_, _, iconDim := tabMetrics(t.size.Get())
							if isSel.Get() {
								return s.Of(s.Width(iconDim), s.Height(iconDim), s.TextColor(tok.TextPrimary))
							}
							return s.Of(
								s.Width(iconDim),
								s.Height(iconDim),
								s.TextColor(tok.TextSecondary),
								s.GroupHover(s.TextColor(tok.TextPrimary)),
							)
						}),
					)
				}
				ui.Text(lbl).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						_, fs, _ := tabMetrics(t.size.Get())
						if isSel.Get() {
							return s.Of(s.FontSize(fs), s.FontWeight(600), s.TextColor(tok.TextPrimary))
						}
						return s.Of(
							s.FontSize(fs),
							s.FontWeight(500),
							s.TextColor(tok.TextSecondary),
							s.GroupHover(s.TextColor(tok.TextPrimary)),
						)
					}),
				)
			})
		}
	})

	n := len(items)
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		if n == 0 {
			return
		}
		tok := tokSig.Peek()
		sel := 0
		if active != nil {
			sel = active.Peek()
		}
		if sel < 0 {
			sel = 0
		} else if sel >= n {
			sel = n - 1
		}

		tb := track.Bounds()
		sb := segments[sel].Bounds()
		if tb.W > 0 && sb.W > 0 {
			targetX := sb.X - tb.X
			targetW := sb.W
			if !initialized {
				indX.Jump(targetX)
				indW.Jump(targetW)
				initialized = true
			} else if targetX != indX.Target() || targetW != indW.Target() {
				indX.Animate(targetX, motion.TabSlide)
				indW.Animate(targetW, motion.TabSlide)
			}
		}

		x, w := indX.Peek(), indW.Peek()
		if w <= 0 {
			innerW := r.W - 6 - float32(max(0, n-1))*2
			if innerW <= 0 {
				return
			}
			w = innerW / float32(n)
			x = 3 + float32(sel)*(w+2)
		}
		pill := ui.Rect{
			X: r.X + x,
			Y: r.Y + 3,
			W: w,
			H: r.H - 6,
		}
		p.Fill(pill, tok.BgSurface, tok.Radius.Control)
		p.Border(pill, tok.BorderSubtle, 1, tok.Radius.Control)
	})

	ui.Effect(func() {
		tokSig.Get()
		if active != nil {
			active.Get()
		}
		track.Size().Get()
		t.size.Get()
		t.full.Get()
		indX.Get()
		indW.Get()
		track.Repaint()
	})

	return t
}

// Size sets the height and typography preset of the segmented tabs.
func (t *TabsEl) Size(sz ControlSize) *TabsEl {
	t.size.Set(sz)
	return t
}

// FullWidth stretches the tab track across its parent and shares width equally.
func (t *TabsEl) FullWidth() *TabsEl {
	t.full.Set(true)
	return t
}

// OnChange registers a callback invoked when the active tab index changes.
func (t *TabsEl) OnChange(fn func()) *TabsEl {
	t.track.OnChange(fn)
	return t
}

// Element returns the underlying track ui.Element.
func (t *TabsEl) Element() ui.Element {
	return t.track
}
