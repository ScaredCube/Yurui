package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// SwitchEl is a pill toggle switch with spring thumb travel and velocity stretch.
type SwitchEl struct {
	el          ui.Element
	size        *ui.Signal[ControlSize]
	disabledFn  *ui.Signal[func() bool]
	textFn      *ui.Signal[func() string]
	a11yLabelFn *ui.Signal[func() string]
	disabled    *ui.Memo[bool]
}

func switchDimensions(size ControlSize) (w, h, pad float32) {
	switch size {
	case SizeSM:
		return 34, 18, 2
	case SizeLG:
		return 46, 26, 3
	default:
		return 40, 22, 2.5
	}
}

// Switch creates a spring-animated switch bound to on.
func Switch[V ui.StringValue](on *ui.Signal[bool], label V) *SwitchEl {
	sw := &SwitchEl{
		el:          ui.SwitchBase(on),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		textFn:      ui.NewSignalFunc(stringGetter(label), nil).OwnedWrite(),
		a11yLabelFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	tokSig := theme.Signal()
	sw.disabled = ui.NewMemo(func() bool { return sw.disabledFn.Get()() })
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)

	posAnim := ui.AnimateTo(func() float32 {
		if on != nil && on.Get() {
			return 1
		}
		return 0
	}, motion.SwitchThumb)
	stretchAnim := ui.AnimateTo(func() float32 {
		posAnim.Get()
		_, h, pad := switchDimensions(sw.size.Get())
		thumbD := h - pad*2
		return motion.SwitchStretchExtra(posAnim.Velocity(), pressed.Get(), sw.disabled.Get(), thumbD*0.26)
	}, motion.SwitchStretch)

	sw.el.
		FocusRing(false).
		Disabled(sw.disabled).
		Label(func() string {
			if a := sw.a11yLabelFn.Get()(); a != "" {
				return a
			}
			return sw.textFn.Get()()
		}).
		OnHover(func(h bool) { hovered.Set(h) }).
		OnPress(func(p bool) { pressed.Set(p) }).
		Style(s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			cur := s.CursorPointer
			if sw.disabled.Get() {
				cur = s.CursorDefault
			}
			return s.Of(s.Align(s.Center), s.Gap(tok.Space.SM), s.Cursor(cur))
		})).
		Children(func() {
			var lastDis bool
			track := ui.Box().
				Style(
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						w, h, _ := switchDimensions(sw.size.Get())
						return s.Of(s.Width(w), s.Height(h), s.Radius(h/2))
					}),
				).
				Draw(func(p *ui.Painter, r ui.Rect) {
					tok := tokSig.Peek()
					_, h, pad := switchDimensions(sw.size.Peek())
					thumbD := h - pad*2
					isOn := on != nil && on.Peek()
					dis := lastDis
					hov := hovered.Peek()

					trackBg := tok.BgMuted
					if isOn {
						trackBg = tok.Accent
						if !dis && hov {
							trackBg = tok.AccentHover
						}
					} else if !dis && hov {
						trackBg = tok.BgHover
					}
					if dis {
						if isOn {
							trackBg = tok.InactiveAccent
						} else {
							trackBg = tok.BgMuted
						}
					}

					p.Fill(r, trackBg, r.H/2)
					if !isOn {
						bc := tok.BorderStrong
						if dis {
							bc = tok.BorderSubtle
						}
						p.Border(r, bc, 1, r.H/2)
					}

					pos := posAnim.Peek()
					extra := stretchAnim.Peek()

					travel := r.W - pad*2 - thumbD
					centerX := r.X + pad + thumbD/2 + travel*pos
					thumbW := thumbD + extra

					left := centerX - thumbW/2
					minLeft := r.X + pad*0.5
					maxLeft := r.X + r.W - pad*0.5 - thumbW
					if left < minLeft {
						left = minLeft
					}
					if left > maxLeft {
						left = maxLeft
					}

					thumbRect := ui.Rect{
						X: left,
						Y: r.Y + pad,
						W: thumbW,
						H: thumbD,
					}

					thumbColor := s.Hex("#FFFFFF")
					if isOn {
						thumbColor = tok.AccentText
					} else if tok.IsDark {
						thumbColor = tok.TextPrimary
					}

					p.Fill(thumbRect, thumbColor, thumbD/2)
					if !tok.IsDark && !isOn {
						p.Border(thumbRect, s.RGBA(28, 25, 23, 0.14), 0.75, thumbD/2)
					}

					if sw.el.FocusVisible() {
						ringRect := ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}
						p.Border(ringRect, tok.FocusRing, 2, (r.H+4)/2)
					}
				})

			ui.Effect(func() {
				tokSig.Get()
				if on != nil {
					on.Get()
				}
				posAnim.Get()
				stretchAnim.Get()
				lastDis = sw.disabled.Get()
				hovered.Get()
				sw.el.FocusVisible()
				track.Repaint()
			})

			ui.Show(func() bool { return sw.textFn.Get()() != "" }, func() {
				ui.Text(func() string { return sw.textFn.Get()() }).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fg := tok.TextPrimary
						if sw.disabled.Get() {
							fg = tok.TextDisabled
						}
						return s.Of(s.FontSize(controlFontSize(tok, sw.size.Get())), s.TextColor(fg))
					}),
				)
			})
		})

	return sw
}

// Text updates the visible single-line text displayed beside the switch.
// Accepts string, func() string, or ui.Reader[string].
func (sw *SwitchEl) Text(text any) *SwitchEl {
	sw.textFn.Set(anyStringGetter(text))
	return sw
}

// Label sets the accessibility label for the switch without changing its visible text.
// Accepts string, func() string, or ui.Reader[string].
func (sw *SwitchEl) Label(label any) *SwitchEl {
	sw.a11yLabelFn.Set(anyStringGetter(label))
	return sw
}

// Size sets the switch dimensions and label font size.
func (sw *SwitchEl) Size(sz ControlSize) *SwitchEl {
	sw.size.Set(sz)
	return sw
}

// Disabled disables pointer/keyboard toggling.
// Accepts bool, func() bool, or ui.Reader[bool].
func (sw *SwitchEl) Disabled(d any) *SwitchEl {
	sw.disabledFn.Set(anyBoolGetter(d))
	return sw
}

// OnChange registers a callback invoked when the user toggles the switch.
func (sw *SwitchEl) OnChange(fn func()) *SwitchEl {
	sw.el.OnChange(fn)
	return sw
}

// Element returns the underlying ui.Element.
func (sw *SwitchEl) Element() ui.Element {
	return sw.el
}
