package yui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

type sliderStateKey struct{}

type sliderState struct {
	initialized bool
	step        float64
}

// SliderEl is a continuous or stepped range slider with animated thumb feedback.
type SliderEl struct {
	el       ui.Element
	state    *sliderState
	value    *float64
	lo, hi   float64
	step     float64
	tok      theme.Tokens
	disabled bool
}

// Slider creates a range slider bound to *value between lo and hi.
func Slider(c *ui.Context, value *float64, lo, hi float64) *SliderEl {
	tok := theme.Current(c)
	el := ui.SliderBase(c, value, lo, hi).
		Height(24).
		MinWidth(120).
		PaddingX(10).
		FocusRing(false)

	st := ui.Local(el, sliderStateKey{}, func() sliderState {
		return sliderState{}
	})

	var initialStep float64
	if st != nil {
		initialStep = st.step
	}

	s := &SliderEl{
		el:    el,
		state: st,
		value: value,
		lo:    lo,
		hi:    hi,
		step:  initialStep,
		tok:   tok,
	}
	s.sync()
	return s
}

func (s *SliderEl) fraction() float32 {
	if s.value == nil || s.hi <= s.lo {
		return 0
	}
	f := (*s.value - s.lo) / (s.hi - s.lo)
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return float32(f)
}

func (s *SliderEl) sync() {
	tok := s.tok
	if s.disabled {
		s.el.Cursor(ui.CursorDefault)
	} else {
		s.el.Cursor(ui.CursorPointer)
	}

	heldTarget := float32(0)
	hoverTarget := float32(0)
	if !s.disabled {
		if s.el.Pressed() || s.el.Dragging() {
			heldTarget = 1
		}
		if s.el.Hovered() {
			hoverTarget = 1
		}
	}

	held := s.el.AnimateTo("held", heldTarget, motion.Pop)
	hovered := s.el.AnimateTo("hover", hoverTarget, motion.ColorFade)
	targetFrac := s.fraction()

	var displayFrac float32
	if s.state != nil && !s.state.initialized {
		displayFrac = s.el.Jump("val", targetFrac)
		s.state.initialized = true
	} else if s.step > 0 {
		// Spring-snap between discrete ticks with lively bounce.
		displayFrac = s.el.AnimateTo("val", targetFrac, motion.SliderSnap)
	} else if s.el.Dragging() && !s.disabled {
		// 1:1 responsive tracking while continuously dragging.
		displayFrac = s.el.Jump("val", targetFrac)
	} else {
		displayFrac = s.el.AnimateTo("val", targetFrac, motion.SliderTrack)
	}

	focusVisible := s.el.FocusVisible()

	ticks := 0
	if s.step > 0 && s.hi > s.lo {
		n := int(math.Round((s.hi-s.lo)/s.step)) + 1
		if n >= 2 && n <= 21 {
			ticks = n
		}
	}

	s.el.Draw(func(p *ui.Painter, r ui.Rect) {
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
		p.Stroke(trackRect, tok.BorderSubtle, trackH/2, 1)

		fillColor := tok.Accent
		if s.disabled {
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

		thumbD := 15 + 3*held + 1*hovered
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
		if s.disabled {
			thumbFill = tok.BgMuted
		}
		p.Fill(thumbRect, thumbFill, thumbD/2)
		p.Stroke(thumbRect, fillColor, thumbD/2, 2.2)

		if focusVisible {
			ring := ui.Rect{
				X: thumbRect.X - 3,
				Y: thumbRect.Y - 3,
				W: thumbRect.W + 6,
				H: thumbRect.H + 6,
			}
			p.Stroke(ring, tok.FocusRing, ring.H/2, 2)
		}
	})
}

// Step constrains slider values to multiples of step from lo.
func (s *SliderEl) Step(step float64) *SliderEl {
	s.step = step
	if s.state != nil {
		s.state.step = step
	}
	s.el.Step(step)
	s.sync()
	return s
}

// Disabled disables pointer/keyboard adjustment.
func (s *SliderEl) Disabled(d bool) *SliderEl {
	s.disabled = d
	s.el.Disabled(d)
	s.sync()
	return s
}

// Width fixes the slider width in DIPs.
func (s *SliderEl) Width(w float32) *SliderEl {
	s.el.Width(w)
	return s
}

// FillWidth stretches the slider to fill its parent's width.
func (s *SliderEl) FillWidth() *SliderEl {
	s.el.FillWidth()
	return s
}

// Grow sets the flex grow factor of the slider.
func (s *SliderEl) Grow(f float32) *SliderEl {
	s.el.Grow(f)
	return s
}

// Label sets the accessibility label of the slider.
func (s *SliderEl) Label(label string) *SliderEl {
	s.el.Label(label)
	return s
}

// Changed reports whether the slider value changed on the current frame.
func (s *SliderEl) Changed() bool {
	if s.disabled {
		return false
	}
	return s.el.Changed()
}

// Element returns the underlying ui.Element.
func (s *SliderEl) Element() ui.Element {
	return s.el
}
