package yui

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// PopoverScope lets callers configure and close an open Popover panel.
type PopoverScope struct {
	panel   ui.Element
	open    *ui.Signal[bool]
	frosted *ui.Signal[bool]
	tokSig  ui.Reader[theme.Tokens]
}

// Popover renders a floating panel anchored to anchor while open is true.
// Clicking outside or pressing Escape closes the popover automatically.
// Optional place configures placement and SwallowOutside (defaults to false).
func Popover(anchor ui.Element, open *ui.Signal[bool], fn func(p *PopoverScope), place ...ui.Placement) {
	if len(place) == 0 {
		place = []ui.Placement{{Side: ui.SideBottom, Align: s.Start, Offset: 6}}
	} else if place[0].Offset == 0 {
		p := place[0]
		p.Offset = 6
		place = []ui.Placement{p}
	}
	tokSig := theme.Signal()
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		frosted := ui.NewSignal(false).OwnedWrite()

		panel.Style(
			s.MinWidth(220),
			s.Padding(14),
			s.Gap(10),
			s.BorderWidth(1),
			motion.OverlayTransitionSide(place[0].Side),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if frosted.Get() {
					rim := tok.BorderSubtle
					if tok.IsDark {
						rim = s.RGBA(255, 255, 255, 0.10)
					}
					return s.Of(
						s.Radius(tok.Radius.Container),
						s.Background(s.Transparent),
						s.BorderColor(rim),
						s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowSubtle}),
					)
				}
				return s.Of(
					s.Radius(tok.Radius.Container),
					s.Background(tok.BgElevated),
					s.BorderColor(tok.BorderSubtle),
					s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowOverlay}),
				)
			}),
		)

		if fn != nil {
			fn(&PopoverScope{
				panel:   panel,
				open:    open,
				frosted: frosted,
				tokSig:  tokSig,
			})
		}
	}, place...)
}

// Width fixes the popover panel width in DIPs.
func (p *PopoverScope) Width(w float32) *PopoverScope {
	p.panel.Style(s.Width(w))
	return p
}

// Padding overrides the popover inner padding.
func (p *PopoverScope) Padding(v ...float32) *PopoverScope {
	if len(v) > 0 {
		p.panel.Style(s.Padding(v[0], v[1:]...))
	}
	return p
}

// Frosted switches the popover surface to translucent frosted glass.
func (p *PopoverScope) Frosted() *PopoverScope {
	if !p.frosted.Peek() {
		p.frosted.Set(true)
		p.panel.
			Material(glass.Blur{Radius: 14}).
			Draw(func(painter *ui.Painter, r ui.Rect) {
				tok := p.tokSig.Peek()
				tint := tok.BgSurface.Alpha(0.82)
				if tok.IsDark {
					tint = tok.BgElevated.Alpha(0.76)
				}
				painter.Fill(r, tint, tok.Radius.Container)
			})
		ui.Effect(func() {
			p.tokSig.Get()
			p.panel.Repaint()
		})
	}
	return p
}

// Close closes the popover by setting open to false.
func (p *PopoverScope) Close() {
	if p.open != nil {
		p.open.Set(false)
	}
}

// Panel returns the underlying popover panel ui.Element.
func (p *PopoverScope) Panel() ui.Element {
	return p.panel
}
