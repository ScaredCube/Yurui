package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// RadioGroupEl groups Radio options with arrow-key navigation and consistent spacing.
type RadioGroupEl struct {
	el  ui.Element
	tok theme.Tokens
}

// RadioGroup creates an accessible radio group container.
func RadioGroup(c *ui.Context, fn func()) *RadioGroupEl {
	tok := theme.Current(c)
	el := ui.RadioGroup(c, fn).Gap(tok.Space.SM)
	return &RadioGroupEl{el: el, tok: tok}
}

// Row arranges the radio group horizontally.
func (g *RadioGroupEl) Row() *RadioGroupEl {
	g.el.Row().Gap(g.tok.Space.LG).AlignItems(ui.Center)
	return g
}

// Gap overrides the spacing between radio items.
func (g *RadioGroupEl) Gap(v float32) *RadioGroupEl {
	g.el.Gap(v)
	return g
}

// Label sets the accessibility label for the radio group.
func (g *RadioGroupEl) Label(s string) *RadioGroupEl {
	g.el.Label(s)
	return g
}

// Element returns the underlying ui.Element.
func (g *RadioGroupEl) Element() ui.Element {
	return g.el
}

// RadioEl is a single radio option bound to *selected == value.
type RadioEl struct {
	c        *ui.Context
	el       ui.Element
	ring     ui.Element
	labelEl  ui.Element
	isOn     bool
	tok      theme.Tokens
	size     ControlSize
	disabled bool
}

// Radio creates a spring-animated radio option selecting value into *selected.
func Radio[T comparable](c *ui.Context, selected *T, value T) *RadioEl {
	tok := theme.Current(c)
	el := ui.RadioBase(c, selected, value).
		AlignItems(ui.Center).
		Gap(tok.Space.SM).
		FocusRing(false)

	isOn := selected != nil && *selected == value
	r := &RadioEl{
		c:    c,
		el:   el,
		isOn: isOn,
		tok:  tok,
		size: SizeMD,
	}
	el.Children(func() {
		r.ring = ui.Box(c).Shrink(0)
	})
	r.sync()
	return r
}

func (r *RadioEl) sync() {
	tok := r.tok
	d := checkboxDimension(r.size)

	if r.disabled {
		r.el.Cursor(ui.CursorDefault)
	} else {
		r.el.Cursor(ui.CursorPointer)
	}

	targetBg := tok.BgSurface
	border := tok.BorderStrong
	if r.isOn {
		targetBg = tok.Accent
		border = tok.Accent
		if !r.disabled && r.el.Hovered() {
			targetBg = tok.AccentHover
			border = tok.AccentHover
		}
	} else if !r.disabled && r.el.Hovered() {
		targetBg = tok.BgHover
		border = tok.Accent
	}

	if r.disabled {
		if r.isOn {
			targetBg = tok.InactiveAccent
			border = tok.InactiveAccent
		} else {
			targetBg = tok.BgMuted
			border = tok.BorderSubtle
		}
	}

	targetDot := float32(0)
	if r.isOn {
		targetDot = 1
	}
	dotScale := r.ring.AnimateTo("dot", targetDot, motion.Pop)

	pressTarget := float32(1)
	if r.el.Pressed() && !r.disabled {
		pressTarget = 0.92
	}
	pressScale := r.ring.AnimateTo("press", pressTarget, motion.Press)
	r.ring.TransformOrigin(0.5, 0.5).Transform(ui.Scaling(pressScale, pressScale))

	focusVisible := r.el.FocusVisible()
	dotColor := tok.AccentText
	bg := targetBg

	r.ring.Size(d, d).Radius(d / 2).Draw(func(p *ui.Painter, rect ui.Rect) {
		p.Fill(rect, bg, rect.H/2)
		if !r.isOn || r.disabled {
			p.Stroke(rect, border, rect.H/2, 1.35)
		}
		if dotScale > 0.02 {
			s := dotScale
			if s < 0 {
				s = 0
			}
			innerD := rect.W * 0.40 * s
			p.Fill(ui.Rect{
				X: rect.X + (rect.W-innerD)/2,
				Y: rect.Y + (rect.H-innerD)/2,
				W: innerD,
				H: innerD,
			}, dotColor, innerD/2)
		}
		if focusVisible {
			ring := ui.Rect{X: rect.X - 2, Y: rect.Y - 2, W: rect.W + 4, H: rect.H + 4}
			p.Stroke(ring, tok.FocusRing, ring.H/2, 2)
		}
	})

	if r.labelEl != (ui.Element{}) {
		fg := tok.TextPrimary
		if r.disabled {
			fg = tok.TextDisabled
		}
		r.labelEl.FontSize(controlFontSize(tok, r.size)).TextColor(fg)
	}
}

// Label attaches a single-line text label beside the radio button.
func (r *RadioEl) Label(label string) *RadioEl {
	r.el.Label(label)
	if label != "" && r.labelEl == (ui.Element{}) {
		r.el.Children(func() {
			r.labelEl = ui.Text(r.c, label).SingleLine()
		})
	}
	r.sync()
	return r
}

// Size sets the radio circle size and label font size.
func (r *RadioEl) Size(s ControlSize) *RadioEl {
	r.size = s
	r.sync()
	return r
}

// Disabled disables pointer/keyboard selection.
func (r *RadioEl) Disabled(d bool) *RadioEl {
	r.disabled = d
	r.el.Disabled(d)
	r.sync()
	return r
}

// Changed reports whether this radio option was selected on the current frame.
func (r *RadioEl) Changed() bool {
	if r.disabled {
		return false
	}
	return r.el.Changed()
}

// Element returns the underlying ui.Element.
func (r *RadioEl) Element() ui.Element {
	return r.el
}
