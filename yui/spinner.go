package yui

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

func paintSpinnerArc(p *ui.Painter, r ui.Rect, startDeg, spanDeg, strokeW float32, color ui.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	inset := strokeW * 0.6
	ring := ui.Rect{
		X: r.X + inset,
		Y: r.Y + inset,
		W: r.W - inset*2,
		H: r.H - inset*2,
	}
	if ring.W <= 0 || ring.H <= 0 {
		return
	}
	p.Stroke(ring, color.Alpha(0.18), ring.H/2, strokeW)

	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	rad := ring.W / 2
	const segments = 24

	var arc ui.Path
	for i := 0; i <= segments; i++ {
		angle := (float64(startDeg) - 90.0 + float64(spanDeg)*float64(i)/segments) * math.Pi / 180.0
		x := cx + rad*float32(math.Cos(angle))
		y := cy + rad*float32(math.Sin(angle))
		if i == 0 {
			arc.MoveTo(x, y)
		} else {
			arc.LineTo(x, y)
		}
	}
	p.StrokePath(&arc, strokeW, color)
}

// SpinnerEl is a smooth GPU vector activity spinner.
type SpinnerEl struct {
	el       ui.Element
	tok      theme.Tokens
	size     ControlSize
	color    ui.Color
	hasColor bool
}

// Spinner creates a rotating vector arc spinner.
func Spinner(c *ui.Context) *SpinnerEl {
	tok := theme.Current(c)
	el := ui.Box(c).Shrink(0).Role(ui.RoleProgress)
	s := &SpinnerEl{
		el:   el,
		tok:  tok,
		size: SizeMD,
	}
	s.sync()
	return s
}

func (s *SpinnerEl) sync() {
	var dim, stroke float32
	switch s.size {
	case SizeSM:
		dim, stroke = 14, 1.8
	case SizeLG:
		dim, stroke = 24, 2.4
	default:
		dim, stroke = 18, 2.0
	}

	col := s.tok.Accent
	if s.hasColor {
		col = s.color
	}

	t := s.el.Loop("spin", 1400*time.Millisecond, ui.Linear)
	startDeg, spanDeg := motion.SpinnerArc(t)
	s.el.Size(dim, dim).Draw(func(p *ui.Painter, r ui.Rect) {
		paintSpinnerArc(p, r, startDeg, spanDeg, stroke, col)
	})
}

// Size sets the spinner diameter preset.
func (s *SpinnerEl) Size(sz ControlSize) *SpinnerEl {
	s.size = sz
	s.sync()
	return s
}

// Color overrides the spinner stroke color.
func (s *SpinnerEl) Color(c ui.Color) *SpinnerEl {
	s.color = c
	s.hasColor = true
	s.sync()
	return s
}

// Label sets the accessibility label for the spinner.
func (s *SpinnerEl) Label(label string) *SpinnerEl {
	s.el.Label(label)
	return s
}

// Element returns the underlying ui.Element.
func (s *SpinnerEl) Element() ui.Element {
	return s.el
}

type progressStateKey struct{}

type progressState struct {
	initialized bool
}

// ProgressEl is a horizontal determinate or indeterminate progress indicator.
type ProgressEl struct {
	el    ui.Element
	state *progressState
	value float64
	tok   theme.Tokens
	tone  Tone
	size  ControlSize
}

// Progress creates a progress bar. Pass value in [0, 1] for determinate progress
// or a negative value (e.g. -1) for an indeterminate loading bar.
func Progress(c *ui.Context, value float64) *ProgressEl {
	tok := theme.Current(c)
	el := ui.Box(c).
		MinWidth(120).
		Clip().
		Role(ui.RoleProgress)

	st := ui.Local(el, progressStateKey{}, func() progressState {
		return progressState{}
	})

	p := &ProgressEl{
		el:    el,
		state: st,
		value: value,
		tok:   tok,
		tone:  ToneAccent,
		size:  SizeMD,
	}
	p.sync()
	return p
}

func (p *ProgressEl) sync() {
	tok := p.tok
	var h float32
	switch p.size {
	case SizeSM:
		h = 4
	case SizeLG:
		h = 8
	default:
		h = 6
	}

	fillColor, _, _, _ := toneColors(tok, p.tone)
	if p.tone == ToneNeutral {
		fillColor = tok.TextSecondary
	}

	indeterminate := p.value < 0
	var frac, indetT float32
	if indeterminate {
		indetT = p.el.Loop("indet", 1400*time.Millisecond, ui.Linear)
	} else {
		target := float32(p.value)
		if target < 0 {
			target = 0
		} else if target > 1 {
			target = 1
		}
		if p.state != nil && !p.state.initialized {
			frac = p.el.Jump("val", target)
			p.state.initialized = true
		} else {
			frac = p.el.AnimateTo("val", target, motion.SliderTrack)
		}
	}

	p.el.Height(h).Radius(h / 2).Draw(func(painter *ui.Painter, r ui.Rect) {
		painter.Fill(r, tok.BgMuted, r.H/2)
		painter.Stroke(r, tok.BorderSubtle, r.H/2, 1)

		if indeterminate {
			leftFrac, rightFrac := motion.IndeterminateBar(indetT)
			left := r.X + r.W*leftFrac
			right := r.X + r.W*rightFrac
			if left < r.X {
				left = r.X
			} else if left > r.X+r.W {
				left = r.X + r.W
			}
			if right < left {
				right = left
			} else if right > r.X+r.W {
				right = r.X + r.W
			}
			w := right - left
			if w > 0.5 {
				rad := r.H / 2
				if w/2 < rad {
					rad = w / 2
				}
				painter.Fill(ui.Rect{
					X: left,
					Y: r.Y,
					W: w,
					H: r.H,
				}, fillColor, rad)
			}
			return
		}

		f := frac
		if f < 0 {
			f = 0
		} else if f > 1 {
			f = 1
		}
		if f > 0 {
			painter.Fill(ui.Rect{
				X: r.X,
				Y: r.Y,
				W: r.W * f,
				H: r.H,
			}, fillColor, r.H/2)
		}
	})
}

// Tone sets the fill color tone of the progress bar.
func (p *ProgressEl) Tone(t Tone) *ProgressEl {
	p.tone = t
	p.sync()
	return p
}

// Size sets the bar height preset.
func (p *ProgressEl) Size(s ControlSize) *ProgressEl {
	p.size = s
	p.sync()
	return p
}

// Width fixes the progress bar width in DIPs.
func (p *ProgressEl) Width(w float32) *ProgressEl {
	p.el.Width(w)
	return p
}

// FillWidth stretches the progress bar to fill its parent's width.
func (p *ProgressEl) FillWidth() *ProgressEl {
	p.el.FillWidth()
	return p
}

// Label sets the accessibility label of the progress bar.
func (p *ProgressEl) Label(label string) *ProgressEl {
	p.el.Label(label)
	return p
}

// Element returns the underlying ui.Element.
func (p *ProgressEl) Element() ui.Element {
	return p.el
}
