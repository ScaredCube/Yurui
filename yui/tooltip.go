package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// Tooltip attaches an accessible hover/focus tooltip to anchor.
// Optional place overrides the default top-centered placement.
func Tooltip[V ui.StringValue](anchor ui.Element, text V, place ...ui.Placement) {
	if !anchor.Valid() {
		return
	}
	if str, ok := any(text).(string); ok && str == "" {
		return
	}
	hasPlace := len(place) > 0
	if hasPlace {
		p := place[0]
		if p.Offset == 0 {
			p.Offset = 6
		}
		anchor.TooltipPlacement(p)
	}
	tokSig := theme.Signal()
	getText := stringGetter(text)
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		if ui.Untrack(getText) == "" {
			return
		}
		marginAttr := s.Attr{}
		if !hasPlace {
			marginAttr = s.MarginBottom(6)
		}
		tipSide := ui.SideTop
		if hasPlace && place[0].Side != 0 {
			tipSide = place[0].Side
		}
		applyFrostedPanel(tip, tokSig, 12, 0.84, 0.78, func(tok theme.Tokens) float32 {
			return tok.Radius.Control
		})
		tip.Style(
			s.Padding(5, 9),
			marginAttr,
			motion.TooltipTransitionSide(tipSide),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				border := tok.BorderStrong
				if tok.IsDark {
					border = s.RGBA(255, 255, 255, 0.12)
				}
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Background(s.Transparent),
					s.BorderWidth(1),
					s.BorderColor(border),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: tok.ShadowSubtle}),
				)
			}),
		)
		ui.Text(text).Style(
			s.SingleLine(true),
			s.FontWeight(500),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
			}),
		)
	})
}
