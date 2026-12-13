package yui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// SliderEl is a continuous or stepped range slider with animated thumb feedback.
type SliderEl struct {
	el         ui.Element
	disabledFn *ui.Signal[func() bool]
	disabled   *ui.Memo[bool]
}

// Slider creates a continuous (or configured via SliderOptions) range slider
// bound to value between lo and hi.
func Slider(value *ui.Signal[float64], lo, hi float64, opts ...ui.SliderOptions) *SliderEl {
	var step float64
	if len(opts) > 0 {
		step = opts[0].Step
	}
	return newSlider(value, lo, hi, step, opts...)
}

// StepSlider creates a stepped range slider snapped to multiples of step from lo.
func StepSlider(value *ui.Signal[float64], lo, hi, step float64) *SliderEl {
	return newSlider(value, lo, hi, step, ui.SliderOptions{Step: step})
}

func newSlider(value *ui.Signal[float64], lo, hi, step float64, opts ...ui.SliderOptions) *SliderEl {
	sl := &SliderEl{
		el:         ui.SliderBase(value, lo, hi, opts...),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
	}
	sl.disabled = ui.NewMemo(func() bool { return sl.disabledFn.Get()() })

	hovered := ui.NewSignal(false)
	held := ui.NewSignal(false)
	dragging := ui.NewSignal(false)

	targetFrac := ui.NewMemo(func() float32 {
		if value == nil || hi <= lo {
			return 0
		}
		f := (value.Get() - lo) / (hi - lo)
		if f < 0 {
			return 0
		}
		if f > 1 {
			return 1
		}
		return float32(f)
	})

	heldAnim := ui.AnimateTo(func() float32 {
		if !sl.disabled.Get() && (held.Get() || dragging.Get()) {
			return 1
		}
		return 0
	}, motion.Pop)

	hoverAnim := ui.AnimateTo(func() float32 {
		if !sl.disabled.Get() && hovered.Get() {
			return 1
		}
		return 0
	}, motion.ColorFade)

	fracAnim := ui.NewAnimated(targetFrac.Peek(), motion.SliderTrack)
	ui.Watch(targetFrac.Get, func(f, _ float32) {
		if step > 0 {
			fracAnim.Animate(f, motion.SliderSnap)
		} else if dragging.Peek() && !sl.disabled.Peek() {
			fracAnim.Jump(f)
		} else {
			fracAnim.Animate(f, motion.SliderTrack)
		}
	})

	ticks := 0
	if step > 0 && hi > lo {
		n := int(math.Round((hi-lo)/step)) + 1
		if n >= 2 && n <= 21 {
			ticks = n
		}
	}

	sl.el.
		FocusRing(false).
		Disabled(sl.disabled).
		OnHover(func(h bool) { hovered.Set(h) }).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					held.Set(true)
				}
			case ui.PointerMove:
				if held.Peek() {
					dragging.Set(true)
				}
			case ui.PointerRelease, ui.PointerCancel:
				held.Set(false)
				dragging.Set(false)
			}
		}).
		Style(
			s.Height(24),
			s.MinWidth(120),
			s.PaddingX(10),
			s.Dynamic(func() s.Attr {
				if sl.disabled.Get() {
					return s.Cursor(s.CursorDefault)
				}
				return s.Cursor(s.CursorPointer)
			}),
		).
		Draw(func(p *ui.Painter, r ui.Rect) {
			tok := theme.Peek()
			dis := sl.disabled.Peek()
			displayFrac := fracAnim.Peek()
			heldVal := heldAnim.Peek()
			hoveredVal := hoverAnim.Peek()

			const pad = float32(10)
			trackW := r.W - pad*2
			if trackW <= 0 {
				return
			}
			trackX := r.X + pad
			trackH := float32(4)
			trackY := r.Y + (r.H-trackH)/2

			trackRect := ui.Rect{X: trackX, Y: trackY, W: trackW, H: trackH}
			p.Fill(trackRect, tok.BgMuted, trackH/2)
			p.Border(trackRect, tok.BorderSubtle, 1, trackH/2)

			fillColor := tok.Accent
			if dis {
				fillColor = tok.InactiveAccent
			}

			fillFrac := displayFrac
			if fillFrac < 0 {
				fillFrac = 0
			} else if fillFrac > 1 {
				fillFrac = 1
			}
			fillW := trackW * fillFrac
			if fillW > 0 {
				p.Fill(ui.Rect{X: trackX, Y: trackY, W: fillW, H: trackH}, fillColor, trackH/2)
			}

			if ticks > 0 {
				tickY := trackY + trackH + 3
				for i := 0; i < ticks; i++ {
					tf := float32(i) / float32(ticks-1)
					tx := trackX + trackW*tf - 1
					p.Fill(ui.Rect{X: tx, Y: tickY, W: 2, H: 3}, tok.BorderStrong, 1)
				}
			}

			thumbD := 15 + 3*heldVal + 1*hoveredVal
			cx := trackX + trackW*displayFrac
			minCX := r.X + pad*0.6
			maxCX := r.X + r.W - pad*0.6
			if cx < minCX {
				cx = minCX
			} else if cx > maxCX {
				cx = maxCX
			}
			cy := r.Y + r.H/2
			thumbRect := ui.Rect{
				X: cx - thumbD/2,
				Y: cy - thumbD/2,
				W: thumbD,
				H: thumbD,
			}

			thumbFill := tok.BgSurface
			if dis {
				thumbFill = tok.BgMuted
			}
			p.Fill(thumbRect, thumbFill, thumbD/2)
			p.Border(thumbRect, fillColor, 2.2, thumbD/2)

			if sl.el.FocusVisible() {
				ring := ui.Rect{
					X: thumbRect.X - 3,
					Y: thumbRect.Y - 3,
					W: thumbRect.W + 6,
					H: thumbRect.H + 6,
				}
				p.Border(ring, tok.FocusRing, 2, ring.H/2)
			}
		})

	ui.Effect(func() {
		theme.Current()
		sl.disabled.Get()
		heldAnim.Get()
		hoverAnim.Get()
		fracAnim.Get()
		sl.el.FocusVisible()
		sl.el.Repaint()
	})

	return sl
}

// Disabled disables pointer/keyboard adjustment.
// Accepts bool, func() bool, or ui.Reader[bool].
func (sl *SliderEl) Disabled(d any) *SliderEl {
	sl.disabledFn.Set(anyBoolGetter(d))
	return sl
}

// Width fixes the slider width in DIPs.
func (sl *SliderEl) Width(w float32) *SliderEl {
	sl.el.Style(s.Width(w))
	return sl
}

// FillWidth stretches the slider to fill its parent's width.
func (sl *SliderEl) FillWidth() *SliderEl {
	sl.el.Style(s.Width(s.Fill))
	return sl
}

// Grow sets the flex grow factor of the slider.
func (sl *SliderEl) Grow(f float32) *SliderEl {
	sl.el.Style(s.Grow(f))
	return sl
}

// Label sets the accessibility label of the slider.
func (sl *SliderEl) Label(label string) *SliderEl {
	sl.el.Label(label)
	return sl
}

// OnChange registers a callback invoked when the user changes the slider value.
func (sl *SliderEl) OnChange(fn func()) *SliderEl {
	sl.el.OnChange(fn)
	return sl
}

// Element returns the underlying ui.Element.
func (sl *SliderEl) Element() ui.Element {
	return sl.el
}
