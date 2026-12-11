package yui

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// PopoverScope lets callers configure and close an open Popover panel.
type PopoverScope struct {
	c     *ui.Context
	panel ui.Element
	tok   theme.Tokens
	open  *bool
}

// Popover renders a floating panel anchored to anchor while *open is true.
// Clicking outside or pressing Escape closes the popover automatically.
func Popover(c *ui.Context, anchor ui.Element, open *bool, fn func(p *PopoverScope)) ui.Element {
	tok := theme.Current(c)
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		panel.MinWidth(220).
			Padding(14).
			Gap(10).
			Radius(tok.Radius.Container).
			Background(tok.BgElevated).
			Border(1, tok.BorderSubtle).
			MarginTop(6).
			Shadow(0, 8, 24, 0, tok.ShadowOverlay).
			Transition(motion.OverlayTransition())

		if fn != nil {
			fn(&PopoverScope{
				c:     c,
				panel: panel,
				tok:   tok,
				open:  open,
			})
		}
	})
}

// Width fixes the popover panel width in DIPs.
func (p *PopoverScope) Width(w float32) *PopoverScope {
	p.panel.Width(w)
	return p
}

// Padding overrides the popover inner padding.
func (p *PopoverScope) Padding(v ...float32) *PopoverScope {
	p.panel.Padding(v...)
	return p
}

// Frosted switches the popover surface to translucent frosted glass.
func (p *PopoverScope) Frosted() *PopoverScope {
	tok := p.tok
	tint := tok.BgSurface.Alpha(0.82)
	rim := tok.BorderSubtle
	if tok.IsDark {
		tint = tok.BgElevated.Alpha(0.76)
		rim = ui.RGBA(255, 255, 255, 0.10)
	}
	p.panel.Background(ui.Transparent).
		Material(glass.Blur{Radius: 14}).
		Border(1, rim).
		Shadow(0, 8, 24, 0, tok.ShadowSubtle).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			painter.Fill(r, tint, tok.Radius.Container)
		})
	return p
}

// Close closes the popover by setting *open = false.
func (p *PopoverScope) Close() {
	if p.open != nil {
		*p.open = false
	}
}

// Panel returns the underlying popover panel ui.Element.
func (p *PopoverScope) Panel() ui.Element {
	return p.panel
}
