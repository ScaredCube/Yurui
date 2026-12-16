package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// CheckboxEl is a custom fluent-builder checkbox supporting binary and mixed states.
type CheckboxEl struct {
	el          ui.Element
	size        *ui.Signal[ControlSize]
	disabledFn  *ui.Signal[func() bool]
	textFn      *ui.Signal[func() string]
	a11yLabelFn *ui.Signal[func() string]
	disabled    *ui.Memo[bool]
}

func checkboxDimension(size ControlSize) float32 {
	switch size {
	case SizeSM:
		return 16
	case SizeLG:
		return 20
	default:
		return 18
	}
}

// Checkbox creates a spring-animated checkbox bound to checked.
func Checkbox[V ui.StringValue](checked *ui.Signal[bool], label V) *CheckboxEl {
	el := ui.CheckboxBase(checked)
	return newCheckbox(el, func() ui.CheckState {
		if checked != nil && checked.Get() {
			return ui.CheckOn
		}
		return ui.CheckOff
	}, stringGetter(label))
}

// CheckboxState creates a tri-state checkbox (Off / On / Mixed) bound to state.
func CheckboxState[V ui.StringValue](state *ui.Signal[ui.CheckState], label V) *CheckboxEl {
	el := ui.CheckboxStateBase(state)
	return newCheckbox(el, func() ui.CheckState {
		if state != nil {
			return state.Get()
		}
		return ui.CheckOff
	}, stringGetter(label))
}

func newCheckbox(el ui.Element, readState func() ui.CheckState, initialText func() string) *CheckboxEl {
	tokSig := theme.Signal()
	cb := &CheckboxEl{
		el:          el,
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		textFn:      ui.NewSignalFunc(initialText, nil).OwnedWrite(),
		a11yLabelFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	cb.disabled = ui.NewMemo(func() bool { return cb.disabledFn.Get()() })
	hovered := ui.NewSignal(false)
	stateMemo := ui.NewMemo(readState)
	markAnim := ui.AnimateTo(func() float32 {
		if stateMemo.Get() != ui.CheckOff {
			return 1
		}
		return 0
	}, motion.Pop)

	el.Group().
		FocusRing(false).
		Disabled(cb.disabled).
		Label(func() string {
			if a := cb.a11yLabelFn.Get()(); a != "" {
				return a
			}
			return cb.textFn.Get()()
		}).
		OnHover(func(h bool) { hovered.Set(h) }).
		Style(s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			cur := s.CursorPointer
			if cb.disabled.Get() {
				cur = s.CursorDefault
			}
			return s.Of(s.Align(s.Center), s.Gap(tok.Space.SM), s.Cursor(cur))
		})).
		Children(func() {
			var lastState ui.CheckState
			var lastDis bool
			box := ui.Box().
				Style(
					s.NoShrink(true),
					s.Radius(5),
					s.Origin(0.5, 0.5),
					ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true}),
					s.Dynamic(func() s.Attr {
						d := checkboxDimension(cb.size.Get())
						if cb.disabled.Get() {
							return s.Of(s.Width(d), s.Height(d), s.Scale(1))
						}
						return s.Of(s.Width(d), s.Height(d), s.GroupPressed(s.Scale(0.92)))
					}),
				).
				Draw(func(p *ui.Painter, r ui.Rect) {
					tok := tokSig.Peek()
					st := lastState
					active := st != ui.CheckOff
					dis := lastDis
					hov := hovered.Peek()

					targetBg := tok.BgSurface
					border := tok.BorderStrong
					if active {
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
						if active {
							targetBg = tok.InactiveAccent
							border = tok.InactiveAccent
						} else {
							targetBg = tok.BgMuted
							border = tok.BorderSubtle
						}
					}

					p.Fill(r, targetBg, 5)
					if !active || dis {
						p.Border(r, border, 1.25, 5)
					}

					mark := markAnim.Peek()
					if mark > 0.02 {
						sc := mark
						if sc < 0 {
							sc = 0
						}
						cx := r.X + r.W/2
						cy := r.Y + r.H/2
						markColor := tok.AccentText
						if st == ui.CheckMixed {
							dashW := r.W * 0.52 * sc
							dashH := float32(2)
							p.Fill(ui.Rect{
								X: cx - dashW/2,
								Y: cy - dashH/2,
								W: dashW,
								H: dashH,
							}, markColor, 1)
						} else {
							var path ui.Path
							p0x := cx + (-0.25*r.W)*sc
							p0y := cy + (0.01*r.H)*sc
							p1x := cx + (-0.06*r.W)*sc
							p1y := cy + (0.20*r.H)*sc
							p2x := cx + (0.27*r.W)*sc
							p2y := cy + (-0.20*r.H)*sc
							path.MoveTo(p0x, p0y).LineTo(p1x, p1y).LineTo(p2x, p2y)
							p.StrokePath(&path, 2.0, markColor)
						}
					}

					if el.FocusVisible() {
						ring := ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}
						p.Border(ring, tok.FocusRing, 2, 7)
					}
				})

			ui.Effect(func() {
				tokSig.Get()
				lastState = stateMemo.Get()
				markAnim.Get()
				lastDis = cb.disabled.Get()
				hovered.Get()
				el.FocusVisible()
				box.Repaint()
			})

			ui.Show(func() bool { return cb.textFn.Get()() != "" }, func() {
				ui.Text(func() string { return cb.textFn.Get()() }).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fg := tok.TextPrimary
						if cb.disabled.Get() {
							fg = tok.TextDisabled
						}
						return s.Of(s.FontSize(controlFontSize(tok, cb.size.Get())), s.TextColor(fg))
					}),
				)
			})
		})

	return cb
}

// Text updates the visible single-line text displayed beside the checkbox.
// Accepts string, func() string, or ui.Reader[string].
func (cb *CheckboxEl) Text(text any) *CheckboxEl {
	cb.textFn.Set(anyStringGetter(text))
	return cb
}

// Label sets the accessibility label for the checkbox without changing its visible text.
// Accepts string, func() string, or ui.Reader[string].
func (cb *CheckboxEl) Label(label any) *CheckboxEl {
	cb.a11yLabelFn.Set(anyStringGetter(label))
	return cb
}

// Size sets the checkbox indicator size and label font size.
func (cb *CheckboxEl) Size(sz ControlSize) *CheckboxEl {
	cb.size.Set(sz)
	return cb
}

// Disabled disables pointer/keyboard toggling.
// Accepts bool, func() bool, or ui.Reader[bool].
func (cb *CheckboxEl) Disabled(d any) *CheckboxEl {
	cb.disabledFn.Set(anyBoolGetter(d))
	return cb
}

// OnChange registers a callback invoked when the user toggles the checkbox.
func (cb *CheckboxEl) OnChange(fn func()) *CheckboxEl {
	cb.el.OnChange(fn)
	return cb
}

// Element returns the underlying ui.Element.
func (cb *CheckboxEl) Element() ui.Element {
	return cb.el
}
