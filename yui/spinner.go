package yui

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

func paintSpinnerArc(p *ui.Painter, r ui.Rect, startDeg, spanDeg, strokeW float32, color s.Color) {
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
	p.Border(ring, color.Alpha(0.18), strokeW, ring.H/2)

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

func spinnerMetrics(size ControlSize) (dim, stroke float32) {
	switch size {
	case SizeSM:
		return 14, 1.8
	case SizeLG:
		return 24, 2.4
	default:
		return 18, 2.0
	}
}

// SpinnerEl is a smooth GPU vector activity spinner.
type SpinnerEl struct {
	el       ui.Element
	size     *ui.Signal[ControlSize]
	color    *ui.Signal[s.Color]
	hasColor *ui.Signal[bool]
}

// Spinner creates a rotating vector arc spinner.
func Spinner() *SpinnerEl {
	sp := &SpinnerEl{
		size:     ui.NewSignal(SizeMD).OwnedWrite(),
		color:    ui.NewSignal(s.Color{}).OwnedWrite(),
		hasColor: ui.NewSignal(false).OwnedWrite(),
	}
	tokSig := theme.Signal()

	var start time.Time
	sp.el = ui.Box().
		Role(ui.RoleProgress).
		Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				dim, _ := spinnerMetrics(sp.size.Get())
				return s.Of(s.Width(dim), s.Height(dim))
			}),
		).
		Draw(func(p *ui.Painter, r ui.Rect) {
			tok := tokSig.Peek()
			_, stroke := spinnerMetrics(sp.size.Peek())
			col := tok.Accent
			if sp.hasColor.Peek() {
				col = sp.color.Peek()
			}
			now := p.Now()
			if start.IsZero() {
				start = now
			}
			t := float32(now.Sub(start).Seconds() / 1.4)
			t -= float32(int(t))
			startDeg, spanDeg := motion.SpinnerArc(t)
			paintSpinnerArc(p, r, startDeg, spanDeg, stroke, col)
			p.AnimationFrame()
		})

	ui.Effect(func() {
		tokSig.Get()
		sp.size.Get()
		sp.color.Get()
		sp.hasColor.Get()
		sp.el.Repaint()
	})

	return sp
}

// Size sets the spinner diameter preset.
func (sp *SpinnerEl) Size(sz ControlSize) *SpinnerEl {
	sp.size.Set(sz)
	return sp
}

// Color overrides the spinner stroke color.
func (sp *SpinnerEl) Color(c s.Color) *SpinnerEl {
	sp.color.Set(c)
	sp.hasColor.Set(c.IsSet())
	return sp
}

// Label sets the accessibility label for the spinner.
func (sp *SpinnerEl) Label(label string) *SpinnerEl {
	sp.el.Label(label)
	return sp
}

// Element returns the underlying ui.Element.
func (sp *SpinnerEl) Element() ui.Element {
	return sp.el
}

// ProgressEl is a horizontal determinate or indeterminate progress indicator.
type ProgressEl struct {
	el   ui.Element
	tone *ui.Signal[Tone]
	size *ui.Signal[ControlSize]
}

// Progress creates a progress bar. Pass value in [0, 1] for determinate progress
// or a negative value (e.g. -1) for an indeterminate loading bar.
func Progress[V ui.FloatValue](value V) *ProgressEl {
	getVal := floatGetter(value)
	pr := &ProgressEl{
		tone: ui.NewSignal(ToneAccent).OwnedWrite(),
		size: ui.NewSignal(SizeMD).OwnedWrite(),
	}
	tokSig := theme.Signal()

	isIndet := ui.NewMemo(func() bool { return getVal() < 0 })
	fracTarget := ui.NewMemo(func() float32 {
		v := getVal()
		if v <= 0 {
			return 0
		}
		if v >= 1 {
			return 1
		}
		return float32(v)
	})

	fracAnim := ui.NewAnimated(fracTarget.Peek(), motion.SliderTrack)
	ui.Watch(fracTarget.Get, func(v, _ float32) {
		fracAnim.Animate(v, motion.SliderTrack)
	})

	progressHeight := func(sz ControlSize) float32 {
		switch sz {
		case SizeSM:
			return 4
		case SizeLG:
			return 8
		default:
			return 6
		}
	}

	var indetStart time.Time
	var lastIndet bool
	pr.el = ui.Box().
		Role(ui.RoleProgress).
		Style(
			s.MinWidth(120),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				h := progressHeight(pr.size.Get())
				return s.Of(s.Height(h), s.Radius(h/2))
			}),
		).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			tok := tokSig.Peek()
			t := pr.tone.Peek()
			fillColor, _, _, _ := toneColors(tok, t)
			if t == ToneNeutral {
				fillColor = tok.TextSecondary
			}

			painter.Fill(r, tok.BgMuted, r.H/2)
			painter.Border(r, tok.BorderSubtle, 1, r.H/2)

			if lastIndet {
				now := painter.Now()
				if indetStart.IsZero() {
					indetStart = now
				}
				indetT := float32(now.Sub(indetStart).Seconds() / 1.4)
				indetT -= float32(int(indetT))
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
				painter.AnimationFrame()
				return
			}

			f := fracAnim.Peek()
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

	ui.Effect(func() {
		tokSig.Get()
		pr.tone.Get()
		pr.size.Get()
		lastIndet = isIndet.Get()
		fracAnim.Get()
		pr.el.Repaint()
	})

	return pr
}

// Tone sets the fill color tone of the progress bar.
func (p *ProgressEl) Tone(t Tone) *ProgressEl {
	p.tone.Set(t)
	return p
}

// Size sets the bar height preset.
func (p *ProgressEl) Size(sz ControlSize) *ProgressEl {
	p.size.Set(sz)
	return p
}

// Width fixes the progress bar width in DIPs.
func (p *ProgressEl) Width(w float32) *ProgressEl {
	p.el.Style(s.Width(w))
	return p
}

// FillWidth stretches the progress bar to fill its parent's width.
func (p *ProgressEl) FillWidth() *ProgressEl {
	p.el.Style(s.Width(s.Fill))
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

// ProgressRingEl is a circular determinate or indeterminate progress indicator.
type ProgressRingEl struct {
	el          ui.Element
	tone        *ui.Signal[Tone]
	size        *ui.Signal[ControlSize]
	diameter    *ui.Signal[float32]
	strokeWidth *ui.Signal[float32]
	showValue   *ui.Signal[bool]
	formatFn    *ui.Signal[func(float64) string]
}

func progressRingMetrics(sz ControlSize) (dim, stroke float32) {
	switch sz {
	case SizeSM:
		return 24, 2.5
	case SizeLG:
		return 52, 4.0
	default:
		return 36, 3.2
	}
}

// ProgressRing creates a circular progress ring. Pass value in [0, 1] for
// determinate progress or a negative value (e.g. -1) for an indeterminate ring.
func ProgressRing[V ui.FloatValue](value V) *ProgressRingEl {
	getVal := floatGetter(value)
	pr := &ProgressRingEl{
		tone:        ui.NewSignal(ToneAccent).OwnedWrite(),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		diameter:    ui.NewSignal(float32(0)).OwnedWrite(),
		strokeWidth: ui.NewSignal(float32(0)).OwnedWrite(),
		showValue:   ui.NewSignal(false).OwnedWrite(),
		formatFn:    ui.NewSignalFunc[func(float64) string](nil, nil).OwnedWrite(),
	}
	tokSig := theme.Signal()

	isIndet := ui.NewMemo(func() bool { return getVal() < 0 })
	fracTarget := ui.NewMemo(func() float32 {
		v := getVal()
		if v <= 0 {
			return 0
		}
		if v >= 1 {
			return 1
		}
		return float32(v)
	})

	fracAnim := ui.NewAnimated(fracTarget.Peek(), motion.SliderTrack)
	ui.Watch(fracTarget.Get, func(v, _ float32) {
		fracAnim.Animate(v, motion.SliderTrack)
	})

	resolvedMetrics := func(peek bool) (dim, stroke float32) {
		var sz ControlSize
		var d, sw float32
		if peek {
			sz = pr.size.Peek()
			d = pr.diameter.Peek()
			sw = pr.strokeWidth.Peek()
		} else {
			sz = pr.size.Get()
			d = pr.diameter.Get()
			sw = pr.strokeWidth.Get()
		}
		dim, stroke = progressRingMetrics(sz)
		if d > 0 {
			dim = d
		}
		if sw > 0 {
			stroke = sw
		}
		return dim, stroke
	}

	var indetStart time.Time
	var lastIndet bool

	ringBox := ui.Box().
		Role(ui.RoleProgress).
		Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				dim, _ := resolvedMetrics(false)
				return s.Of(s.Width(dim), s.Height(dim))
			}),
		).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			tok := tokSig.Peek()
			t := pr.tone.Peek()
			fillColor, _, _, _ := toneColors(tok, t)
			if t == ToneNeutral {
				fillColor = tok.TextSecondary
			}
			_, stroke := resolvedMetrics(true)

			if lastIndet {
				now := painter.Now()
				if indetStart.IsZero() {
					indetStart = now
				}
				loopT := float32(now.Sub(indetStart).Seconds() / 1.4)
				loopT -= float32(int(loopT))
				startDeg, spanDeg := motion.SpinnerArc(loopT)
				paintSpinnerArc(painter, r, startDeg, spanDeg, stroke, fillColor)
				painter.AnimationFrame()
				return
			}

			f := fracAnim.Peek()
			if f < 0 {
				f = 0
			} else if f > 1 {
				f = 1
			}
			if f <= 0.001 {
				// Draw track ring only.
				inset := stroke * 0.6
				ring := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - inset*2, H: r.H - inset*2}
				if ring.W > 0 && ring.H > 0 {
					painter.Border(ring, fillColor.Alpha(0.18), stroke, ring.H/2)
				}
				return
			}
			paintSpinnerArc(painter, r, 0, f*360, stroke, fillColor)
		}).
		Children(func() {
			ui.Show(func() bool {
				dim, _ := resolvedMetrics(false)
				return pr.showValue.Get() && !isIndet.Get() && dim >= 32
			}, func() {
				ui.Text(func() string {
					v := float64(fracTarget.Get())
					if fn := pr.formatFn.Get(); fn != nil {
						return fn(v)
					}
					return fmt.Sprintf("%d%%", int(math.Round(v*100)))
				}).Style(
					s.SingleLine(true),
					s.FontWeight(600),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						dim, _ := resolvedMetrics(false)
						fs := float32(10)
						if dim >= 48 {
							fs = 12
						} else if dim >= 40 {
							fs = 11
						}
						return s.Of(s.FontSize(fs), s.TextColor(tok.TextPrimary), s.Font(tok.MonoFont()))
					}),
				)
			})
		})

	pr.el = ringBox
	ui.Effect(func() {
		tokSig.Get()
		pr.tone.Get()
		pr.size.Get()
		pr.diameter.Get()
		pr.strokeWidth.Get()
		lastIndet = isIndet.Get()
		fracAnim.Get()
		pr.el.Repaint()
	})

	return pr
}

// Tone sets the arc stroke color tone.
func (p *ProgressRingEl) Tone(t Tone) *ProgressRingEl {
	p.tone.Set(t)
	return p
}

// Size sets the preset ring diameter and stroke width.
func (p *ProgressRingEl) Size(sz ControlSize) *ProgressRingEl {
	p.size.Set(sz)
	return p
}

// Diameter overrides the ring outer diameter in DIPs.
func (p *ProgressRingEl) Diameter(px float32) *ProgressRingEl {
	p.diameter.Set(px)
	return p
}

// StrokeWidth overrides the ring stroke thickness in DIPs.
func (p *ProgressRingEl) StrokeWidth(px float32) *ProgressRingEl {
	p.strokeWidth.Set(px)
	return p
}

// ShowValue toggles the centered percentage readout (visible when determinate
// and diameter >= 32px).
func (p *ProgressRingEl) ShowValue(show bool) *ProgressRingEl {
	p.showValue.Set(show)
	return p
}

// FormatValue customizes the centered value label when ShowValue is true.
func (p *ProgressRingEl) FormatValue(fn func(float64) string) *ProgressRingEl {
	p.formatFn.Set(fn)
	return p
}

// Label sets the accessibility label of the progress ring.
func (p *ProgressRingEl) Label(label string) *ProgressRingEl {
	p.el.Label(label)
	return p
}

// Element returns the underlying ui.Element.
func (p *ProgressRingEl) Element() ui.Element {
	return p.el
}
