package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// CheckboxEl is a custom fluent-builder checkbox supporting binary and mixed states.
type CheckboxEl struct {
	c        *ui.Context
	el       ui.Element
	box      ui.Element
	labelEl  ui.Element
	checked  *bool
	state    *ui.CheckState
	tok      theme.Tokens
	size     ControlSize
	disabled bool
}

// Checkbox creates a spring-animated checkbox bound to *checked.
func Checkbox(c *ui.Context, checked *bool) *CheckboxEl {
	tok := theme.Current(c)
	el := ui.CheckboxBase(c, checked).
		AlignItems(ui.Center).
		Gap(tok.Space.SM).
		FocusRing(false)

	cb := &CheckboxEl{
		c:       c,
		el:      el,
		checked: checked,
		tok:     tok,
		size:    SizeMD,
	}
	el.Children(func() {
		cb.box = ui.Box(c).Shrink(0)
	})
	cb.sync()
	return cb
}

// CheckboxState creates a tri-state checkbox (Off / On / Mixed) bound to *state.
func CheckboxState(c *ui.Context, state *ui.CheckState) *CheckboxEl {
	tok := theme.Current(c)
	el := ui.CheckboxStateBase(c, state).
		AlignItems(ui.Center).
		Gap(tok.Space.SM).
		FocusRing(false)

	cb := &CheckboxEl{
		c:     c,
		el:    el,
		state: state,
		tok:   tok,
		size:  SizeMD,
	}
	el.Children(func() {
		cb.box = ui.Box(c).Shrink(0)
	})
	cb.sync()
	return cb
}

func (cb *CheckboxEl) currentState() ui.CheckState {
	if cb.state != nil {
		return *cb.state
	}
	if cb.checked != nil && *cb.checked {
		return ui.CheckOn
	}
	return ui.CheckOff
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

func (cb *CheckboxEl) sync() {
	tok := cb.tok
	d := checkboxDimension(cb.size)
	st := cb.currentState()
	active := st != ui.CheckOff

	if cb.disabled {
		cb.el.Cursor(ui.CursorDefault)
	} else {
		cb.el.Cursor(ui.CursorPointer)
	}

	targetBg := tok.BgSurface
	border := tok.BorderStrong
	if active {
		targetBg = tok.Accent
		border = tok.Accent
		if !cb.disabled && cb.el.Hovered() {
			targetBg = tok.AccentHover
			border = tok.AccentHover
		}
	} else if !cb.disabled && cb.el.Hovered() {
		targetBg = tok.BgHover
		border = tok.Accent
	}

	if cb.disabled {
		if active {
			targetBg = tok.InactiveAccent
			border = tok.InactiveAccent
		} else {
			targetBg = tok.BgMuted
			border = tok.BorderSubtle
		}
	}

	targetMark := float32(0)
	if active {
		targetMark = 1
	}
	mark := cb.box.AnimateTo("mark", targetMark, motion.Pop)

	pressTarget := float32(1)
	if cb.el.Pressed() && !cb.disabled {
		pressTarget = 0.92
	}
	pressScale := cb.box.AnimateTo("press", pressTarget, motion.Press)
	cb.box.TransformOrigin(0.5, 0.5).Transform(ui.Scaling(pressScale, pressScale))

	focusVisible := cb.el.FocusVisible()
	markColor := tok.AccentText
	bg := targetBg

	cb.box.Size(d, d).Radius(5).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, bg, 5)
		if !active || cb.disabled {
			p.Stroke(r, border, 5, 1.25)
		}

		if mark > 0.02 {
			s := mark
			if s < 0 {
				s = 0
			}
			cx := r.X + r.W/2
			cy := r.Y + r.H/2
			if st == ui.CheckMixed {
				dashW := r.W * 0.52 * s
				dashH := float32(2)
				p.Fill(ui.Rect{
					X: cx - dashW/2,
					Y: cy - dashH/2,
					W: dashW,
					H: dashH,
				}, markColor, 1)
			} else {
				// Crisp vector checkmark scaled around box center.
				var path ui.Path
				p0x := cx + (-0.25*r.W)*s
				p0y := cy + (0.01*r.H)*s
				p1x := cx + (-0.06*r.W)*s
				p1y := cy + (0.20*r.H)*s
				p2x := cx + (0.27*r.W)*s
				p2y := cy + (-0.20*r.H)*s
				path.MoveTo(p0x, p0y).LineTo(p1x, p1y).LineTo(p2x, p2y)
				p.StrokePath(&path, 2.0, markColor)
			}
		}

		if focusVisible {
			ring := ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}
			p.Stroke(ring, tok.FocusRing, 7, 2)
		}
	})

	if cb.labelEl != (ui.Element{}) {
		fg := tok.TextPrimary
		if cb.disabled {
			fg = tok.TextDisabled
		}
		cb.labelEl.FontSize(controlFontSize(tok, cb.size)).TextColor(fg)
	}
}

// Label attaches a single-line text label beside the checkbox and sets its a11y label.
func (cb *CheckboxEl) Label(label string) *CheckboxEl {
	cb.el.Label(label)
	if label != "" && cb.labelEl == (ui.Element{}) {
		cb.el.Children(func() {
			cb.labelEl = ui.Text(cb.c, label).SingleLine()
		})
	}
	cb.sync()
	return cb
}

// Size sets the checkbox indicator size and label font size.
func (cb *CheckboxEl) Size(s ControlSize) *CheckboxEl {
	cb.size = s
	cb.sync()
	return cb
}

// Disabled disables pointer/keyboard toggling.
func (cb *CheckboxEl) Disabled(d bool) *CheckboxEl {
	cb.disabled = d
	cb.el.Disabled(d)
	cb.sync()
	return cb
}

// Changed reports whether the checkbox changed on the current frame.
func (cb *CheckboxEl) Changed() bool {
	if cb.disabled {
		return false
	}
	return cb.el.Changed()
}

// Element returns the underlying ui.Element.
func (cb *CheckboxEl) Element() ui.Element {
	return cb.el
}
