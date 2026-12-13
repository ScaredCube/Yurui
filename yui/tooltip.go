package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// Tooltip attaches an accessible hover/focus tooltip to anchor.
func Tooltip[V ui.StringValue](anchor ui.Element, text V) {
	if !anchor.Valid() {
		return
	}
	if str, ok := any(text).(string); ok && str == "" {
		return
	}
	tokSig := theme.Signal()
	getText := stringGetter(text)
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		if getText() == "" {
			return
		}
		tip.Style(
			s.Padding(5, 9),
			s.MarginBottom(6),
			motion.TooltipTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				border := tok.BorderStrong
				if tok.IsDark {
					border = s.RGBA(255, 255, 255, 0.12)
				}
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Background(tok.BgElevated),
					s.BorderWidth(1),
					s.BorderColor(border),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: tok.ShadowOverlay}),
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
