package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// RadioGroupEl groups Radio options with arrow-key navigation and consistent spacing.
type RadioGroupEl struct {
	el     ui.Element
	row    *ui.Signal[bool]
	gap    *ui.Signal[float32]
	hasGap *ui.Signal[bool]
}

// RadioGroup creates an accessible radio group container.
func RadioGroup(fn func()) *RadioGroupEl {
	tokSig := theme.Signal()
	g := &RadioGroupEl{
		row:    ui.NewSignal(false).OwnedWrite(),
		gap:    ui.NewSignal(float32(0)).OwnedWrite(),
		hasGap: ui.NewSignal(false).OwnedWrite(),
	}
	g.el = ui.RadioGroup(fn).Style(s.Dynamic(func() s.Attr {
		tok := tokSig.Get()
		if g.row.Get() {
			gap := tok.Space.LG
			if g.hasGap.Get() {
				gap = g.gap.Get()
			}
			return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(gap))
		}
		gap := tok.Space.SM
		if g.hasGap.Get() {
			gap = g.gap.Get()
		}
		return s.Gap(gap)
	}))
	return g
}

// Row arranges the radio group horizontally.
func (g *RadioGroupEl) Row() *RadioGroupEl {
	g.row.Set(true)
	return g
}

// Gap overrides the spacing between radio items.
func (g *RadioGroupEl) Gap(v float32) *RadioGroupEl {
	g.gap.Set(v)
	g.hasGap.Set(true)
	return g
}

// Label sets the accessibility label for the radio group.
func (g *RadioGroupEl) Label(label string) *RadioGroupEl {
	g.el.Label(label)
	return g
}

// Element returns the underlying ui.Element.
func (g *RadioGroupEl) Element() ui.Element {
	return g.el
}

// RadioEl is a single radio option bound to selected == value.
type RadioEl struct {
	el          ui.Element
	size        *ui.Signal[ControlSize]
	disabledFn  *ui.Signal[func() bool]
	textFn      *ui.Signal[func() string]
	a11yLabelFn *ui.Signal[func() string]
	disabled    *ui.Memo[bool]
}

// Radio creates a spring-animated radio option selecting value into selected.
func Radio[T comparable, V ui.StringValue](selected *ui.Signal[T], value T, label V) *RadioEl {
	tokSig := theme.Signal()
	r := &RadioEl{
		el:          ui.RadioBase(selected, value),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		textFn:      ui.NewSignalFunc(stringGetter(label), nil).OwnedWrite(),
		a11yLabelFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	r.disabled = ui.NewMemo(func() bool { return r.disabledFn.Get()() })
	hovered := ui.NewSignal(false)
	isOn := ui.NewMemo(func() bool {
		return selected != nil && selected.Get() == value
	})
	dotAnim := ui.AnimateTo(func() float32 {
		if isOn.Get() {
			return 1
		}
		return 0
	}, motion.Pop)

	r.el.Group().
		FocusRing(false).
		Disabled(r.disabled).
		Label(func() string {
			if a := r.a11yLabelFn.Get()(); a != "" {
				return a
			}
			return r.textFn.Get()()
		}).
		OnHover(func(h bool) { hovered.Set(h) }).
		Style(s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			cur := s.CursorPointer
			if r.disabled.Get() {
				cur = s.CursorDefault
			}
			return s.Of(s.Align(s.Center), s.Gap(tok.Space.SM), s.Cursor(cur))
		})).
		Children(func() {
			var lastOn, lastDis bool
			ring := ui.Box().
				Style(
					s.NoShrink(true),
					s.Origin(0.5, 0.5),
					ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true}),
					s.Dynamic(func() s.Attr {
						d := checkboxDimension(r.size.Get())
						base := s.Of(s.Width(d), s.Height(d), s.Radius(d/2))
						if r.disabled.Get() {
							return s.Of(base, s.Scale(1))
						}
						return s.Of(base, s.GroupPressed(s.Scale(0.92)))
					}),
				).
				Draw(func(p *ui.Painter, rect ui.Rect) {
					tok := tokSig.Peek()
					on := lastOn
					dis := lastDis
					hov := hovered.Peek()

					targetBg := tok.BgSurface
					border := tok.BorderStrong
					if on {
						targetBg = tok.Accent
						border = tok.Accent
						if !dis && hov {
							targetBg = tok.AccentHover
							border = tok.AccentHover
						}
					} else if !dis && hov {
						targetBg = tok.BgHover
						border = tok.Accent
					}

					if dis {
						if on {
							targetBg = tok.InactiveAccent
							border = tok.InactiveAccent
						} else {
							targetBg = tok.BgMuted
							border = tok.BorderSubtle
						}
					}

					p.Fill(rect, targetBg, rect.H/2)
					if !on || dis {
						p.Border(rect, border, 1.35, rect.H/2)
					}

					dotScale := dotAnim.Peek()
					if dotScale > 0.02 {
						sc := dotScale
						if sc < 0 {
							sc = 0
						}
						innerD := rect.W * 0.40 * sc
						p.Fill(ui.Rect{
							X: rect.X + (rect.W-innerD)/2,
							Y: rect.Y + (rect.H-innerD)/2,
							W: innerD,
							H: innerD,
						}, tok.AccentText, innerD/2)
					}

					if r.el.FocusVisible() {
						ringRect := ui.Rect{X: rect.X - 2, Y: rect.Y - 2, W: rect.W + 4, H: rect.H + 4}
						p.Border(ringRect, tok.FocusRing, 2, ringRect.H/2)
					}
				})

			ui.Effect(func() {
				tokSig.Get()
				lastOn = isOn.Get()
				dotAnim.Get()
				lastDis = r.disabled.Get()
				hovered.Get()
				r.el.FocusVisible()
				ring.Repaint()
			})

			ui.Show(func() bool { return r.textFn.Get()() != "" }, func() {
				ui.Text(func() string { return r.textFn.Get()() }).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fg := tok.TextPrimary
						if r.disabled.Get() {
							fg = tok.TextDisabled
						}
						return s.Of(s.FontSize(controlFontSize(tok, r.size.Get())), s.TextColor(fg))
					}),
				)
			})
		})

	return r
}

// Text updates the visible single-line text displayed beside the radio button.
// Accepts string, func() string, or ui.Reader[string].
func (r *RadioEl) Text(text any) *RadioEl {
	r.textFn.Set(anyStringGetter(text))
	return r
}

// Label sets the accessibility label for the radio button without changing its visible text.
// Accepts string, func() string, or ui.Reader[string].
func (r *RadioEl) Label(label any) *RadioEl {
	r.a11yLabelFn.Set(anyStringGetter(label))
	return r
}

// Size sets the radio circle size and label font size.
func (r *RadioEl) Size(sz ControlSize) *RadioEl {
	r.size.Set(sz)
	return r
}

// Disabled disables pointer/keyboard selection.
// Accepts bool, func() bool, or ui.Reader[bool].
func (r *RadioEl) Disabled(d any) *RadioEl {
	r.disabledFn.Set(anyBoolGetter(d))
	return r
}

// OnChange registers a callback invoked when this radio option becomes selected.
func (r *RadioEl) OnChange(fn func()) *RadioEl {
	r.el.OnChange(fn)
	return r
}

// Element returns the underlying ui.Element.
func (r *RadioEl) Element() ui.Element {
	return r.el
}
