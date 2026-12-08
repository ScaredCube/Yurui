package yui

import (
	"github.com/egoist/mygo/ui"

	"yurui/motion"
	"yurui/theme"
)

// SwitchEl is a pill toggle switch with spring thumb travel and velocity stretch.
type SwitchEl struct {
	c        *ui.Context
	el       ui.Element
	track    ui.Element
	labelEl  ui.Element
	on       *bool
	tok      theme.Tokens
	size     ControlSize
	disabled bool
	label    string
}

// Switch creates a spring-animated switch bound to *on.
func Switch(c *ui.Context, on *bool) *SwitchEl {
	tok := theme.Current(c)
	el := ui.SwitchBase(c, on).
		AlignItems(ui.Center).
		Gap(tok.Space.SM).
		FocusRing(false)

	s := &SwitchEl{
		c:    c,
		el:   el,
		on:   on,
		tok:  tok,
		size: SizeMD,
	}

	el.Children(func() {
		s.track = ui.Box(c).Shrink(0)
	})

	s.sync()
	return s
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

func (s *SwitchEl) sync() {
	tok := s.tok
	w, h, pad := switchDimensions(s.size)
	thumbD := h - pad*2

	if s.disabled {
		s.el.Cursor(ui.CursorDefault)
	} else {
		s.el.Cursor(ui.CursorPointer)
	}

	isOn := s.on != nil && *s.on
	targetOn := float32(0)
	targetTrackBg := tok.BgMuted
	if isOn {
		targetOn = 1
		targetTrackBg = tok.Accent
		if !s.disabled && s.el.Hovered() {
			targetTrackBg = tok.AccentHover
		}
	} else if !s.disabled && s.el.Hovered() {
		targetTrackBg = tok.BgHover
	}

	if s.disabled {
		if isOn {
			targetTrackBg = tok.InactiveAccent
		} else {
			targetTrackBg = tok.BgMuted
		}
	}

	trackBg := s.track.AnimateColor("bg", targetTrackBg, motion.ColorFade)
	pos := s.track.AnimateTo("pos", targetOn, motion.SwitchThumb)
	vel := s.track.Velocity("pos")
	extra := s.track.AnimateTo(
		"stretch",
		motion.SwitchStretchExtra(vel, s.el.Pressed(), s.disabled, thumbD*0.26),
		motion.SwitchStretch,
	)

	focusVisible := s.el.FocusVisible()

	s.track.Size(w, h).Radius(h / 2).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, trackBg, r.H/2)
		if !isOn {
			bc := tok.BorderStrong
			if s.disabled {
				bc = tok.BorderSubtle
			}
			p.Stroke(r, bc, r.H/2, 1)
		}

		// Map spring progress [0..1] (with subtle bounce) to thumb center X so
		// transient stretch expands cleanly within the pill track.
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

		thumbColor := ui.Hex("#FFFFFF")
		if isOn {
			thumbColor = tok.AccentText
		} else if tok.IsDark {
			thumbColor = tok.TextPrimary
		}

		p.Fill(thumbRect, thumbColor, thumbD/2)
		if !tok.IsDark && !isOn {
			p.Stroke(thumbRect, ui.RGBA(28, 25, 23, 0.14), thumbD/2, 0.75)
		}

		if focusVisible {
			ringRect := ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}
			p.Stroke(ringRect, tok.FocusRing, (r.H+4)/2, 2)
		}
	})

	if s.labelEl != (ui.Element{}) {
		fg := tok.TextPrimary
		if s.disabled {
			fg = tok.TextDisabled
		}
		s.labelEl.FontSize(controlFontSize(tok, s.size)).TextColor(fg)
	}
}

// Label renders a single-line text label beside the switch and updates its a11y label.
func (s *SwitchEl) Label(label string) *SwitchEl {
	s.label = label
	s.el.Label(label)
	if label != "" && s.labelEl == (ui.Element{}) {
		s.el.Children(func() {
			s.labelEl = ui.Text(s.c, label).SingleLine()
		})
	}
	s.sync()
	return s
}

// Size sets the switch dimensions and label font size.
func (s *SwitchEl) Size(sz ControlSize) *SwitchEl {
	s.size = sz
	s.sync()
	return s
}

// Disabled disables pointer/keyboard toggling.
func (s *SwitchEl) Disabled(d bool) *SwitchEl {
	s.disabled = d
	s.el.Disabled(d)
	s.sync()
	return s
}

// Changed reports whether the switch toggled on the current frame.
func (s *SwitchEl) Changed() bool {
	if s.disabled {
		return false
	}
	return s.el.Changed()
}

// Element returns the underlying ui.Element.
func (s *SwitchEl) Element() ui.Element {
	return s.el
}
