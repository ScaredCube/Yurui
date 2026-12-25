package yui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// SkeletonEl is a calm animated loading placeholder shape.
type SkeletonEl struct {
	el         ui.Element
	width      *ui.Signal[float32]
	height     *ui.Signal[float32]
	fillWidth  *ui.Signal[bool]
	radius     *ui.Signal[float32]
	hasRadius  *ui.Signal[bool]
	animatedFn *ui.Signal[func() bool]
	animated   *ui.Memo[bool]
}

// Skeleton creates a warm loading placeholder box.
func Skeleton() *SkeletonEl {
	tokSig := theme.Signal()
	sk := &SkeletonEl{
		width:      ui.NewSignal(float32(120)).OwnedWrite(),
		height:     ui.NewSignal(float32(14)).OwnedWrite(),
		fillWidth:  ui.NewSignal(false).OwnedWrite(),
		radius:     ui.NewSignal(float32(0)).OwnedWrite(),
		hasRadius:  ui.NewSignal(false).OwnedWrite(),
		animatedFn: ui.NewSignalFunc(func() bool { return true }, nil).OwnedWrite(),
	}
	sk.animated = ui.NewMemo(func() bool { return sk.animatedFn.Get()() })

	var start time.Time
	sk.el = ui.Box().
		Style(
			s.NoShrink(true),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				h := sk.height.Get()
				if h <= 0 {
					h = 14
				}
				rad := tok.Radius.Control
				if sk.hasRadius.Get() {
					rad = sk.radius.Get()
				}
				wAttr := s.Width(sk.width.Get())
				if sk.fillWidth.Get() {
					wAttr = s.Width(s.Fill)
				}
				return s.Of(wAttr, s.Height(h), s.Radius(rad))
			}),
		).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			tok := tokSig.Peek()
			rad := tok.Radius.Control
			if sk.hasRadius.Peek() {
				rad = sk.radius.Peek()
			}
			maxRad := min(r.W, r.H) / 2
			if rad > maxRad {
				rad = maxRad
			}

			base := tok.BgMuted
			p.Fill(r, base, rad)

			if !sk.animated.Peek() {
				return
			}

			now := p.Now()
			if start.IsZero() {
				start = now
			}
			// Gentle 1.6s breathing shimmer sweep tailored to Warm & Quiet surfaces.
			t := float32(now.Sub(start).Seconds() / 1.6)
			t -= float32(int(t))
			hi := tok.BgHover
			if tok.IsDark {
				hi = cachedMixOklab(tok.BgMuted, tok.BgElevated, 0.72)
			} else {
				hi = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.65)
			}

			// Soft travelling band with smooth cosine envelope so loop wrap is seamless.
			bandW := max(r.W*0.42, 48)
			cx := r.X - bandW*0.6 + (r.W+bandW*1.2)*t
			env := float32(math.Sin(float64(t) * math.Pi))
			peak := hi.Alpha(0.75 * env)
			p.Clip(r, rad, func() {
				left := ui.Rect{X: cx - bandW/2, Y: r.Y, W: bandW / 2, H: r.H}
				right := ui.Rect{X: cx, Y: r.Y, W: bandW / 2, H: r.H}
				p.FillGradient(left, ui.LinearGradient{From: peak.Alpha(0), To: peak, Angle: 90}, 0)
				p.FillGradient(right, ui.LinearGradient{From: peak, To: peak.Alpha(0), Angle: 90}, 0)
			})
			p.AnimationFrame()
		})

	ui.Effect(func() {
		tokSig.Get()
		sk.width.Get()
		sk.height.Get()
		sk.fillWidth.Get()
		sk.radius.Get()
		sk.hasRadius.Get()
		sk.animated.Get()
		sk.el.Repaint()
	})

	return sk
}

// Width fixes the skeleton width in DIPs.
func (sk *SkeletonEl) Width(w float32) *SkeletonEl {
	sk.fillWidth.Set(false)
	sk.width.Set(w)
	return sk
}

// FillWidth stretches the skeleton to fill its parent's width.
func (sk *SkeletonEl) FillWidth() *SkeletonEl {
	sk.fillWidth.Set(true)
	return sk
}

// Height fixes the skeleton height in DIPs.
func (sk *SkeletonEl) Height(h float32) *SkeletonEl {
	sk.height.Set(h)
	return sk
}

// Radius overrides the corner radius in DIPs.
func (sk *SkeletonEl) Radius(r float32) *SkeletonEl {
	sk.radius.Set(r)
	sk.hasRadius.Set(true)
	return sk
}

// Circle configures the skeleton as a dim×dim circular placeholder.
func (sk *SkeletonEl) Circle(dim float32) *SkeletonEl {
	sk.fillWidth.Set(false)
	sk.width.Set(dim)
	sk.height.Set(dim)
	sk.radius.Set(dim / 2)
	sk.hasRadius.Set(true)
	return sk
}

// Animated toggles the shimmer loading animation (defaults to true).
// Accepts bool, func() bool, or ui.Reader[bool].
func (sk *SkeletonEl) Animated(on any) *SkeletonEl {
	sk.animatedFn.Set(anyBoolGetter(on))
	return sk
}

// Style merges additional style attributes onto the skeleton element.
func (sk *SkeletonEl) Style(attrs ...s.Attr) *SkeletonEl {
	sk.el.Style(attrs...)
	return sk
}

// Element returns the underlying ui.Element.
func (sk *SkeletonEl) Element() ui.Element {
	return sk.el
}

// SkeletonTextEl renders a vertical stack of skeleton text lines.
type SkeletonTextEl struct {
	el         ui.Element
	lineHeight *ui.Signal[float32]
	animatedFn *ui.Signal[func() bool]
}

// SkeletonText creates a multi-line text loading placeholder.
// When lines > 1, the trailing line automatically shortens to 65% width.
func SkeletonText(lines int) *SkeletonTextEl {
	if lines <= 0 {
		lines = 3
	}
	st := &SkeletonTextEl{
		lineHeight: ui.NewSignal(float32(12)).OwnedWrite(),
		animatedFn: ui.NewSignalFunc(func() bool { return true }, nil).OwnedWrite(),
	}
	anim := ui.NewMemo(func() bool { return st.animatedFn.Get()() })

	st.el = ui.Column().
		Style(s.Width(s.Fill), s.Gap(8)).
		Children(func() {
			for i := 0; i < lines; i++ {
				isLast := lines > 1 && i == lines-1
				bar := Skeleton().Animated(anim)
				if isLast {
					bar.FillWidth().Style(s.Width(s.Percent(65)))
				} else {
					bar.FillWidth()
				}
				bar.Style(s.Dynamic(func() s.Attr {
					h := st.lineHeight.Get()
					if h <= 0 {
						h = 12
					}
					return s.Of(s.Height(h), s.Radius(h/2))
				}))
			}
		})

	return st
}

// LineHeight overrides the height of each placeholder line in DIPs.
func (st *SkeletonTextEl) LineHeight(h float32) *SkeletonTextEl {
	st.lineHeight.Set(h)
	return st
}

// Gap overrides the vertical spacing between placeholder lines in DIPs.
func (st *SkeletonTextEl) Gap(g float32) *SkeletonTextEl {
	st.el.Style(s.Gap(g))
	return st
}

// Width fixes the text block width in DIPs.
func (st *SkeletonTextEl) Width(w float32) *SkeletonTextEl {
	st.el.Style(s.Width(w))
	return st
}

// FillWidth stretches the text block to fill its parent's width.
func (st *SkeletonTextEl) FillWidth() *SkeletonTextEl {
	st.el.Style(s.Width(s.Fill))
	return st
}

// Animated toggles the shimmer animation for all lines.
func (st *SkeletonTextEl) Animated(on any) *SkeletonTextEl {
	st.animatedFn.Set(anyBoolGetter(on))
	return st
}

// Element returns the underlying ui.Element.
func (st *SkeletonTextEl) Element() ui.Element {
	return st.el
}
