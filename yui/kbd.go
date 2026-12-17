package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// KbdEl renders a subtle desktop keycap badge for keyboard shortcut hints.
type KbdEl struct {
	el ui.Element
}

// Kbd creates a compact keycap hint (e.g. "Ctrl+Enter").
func Kbd[V ui.StringValue](keys V) *KbdEl {
	tokSig := theme.Signal()
	el := ui.Row().
		Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Height(20),
			s.Padding(0, 6),
			s.Radius(4),
			s.BorderWidth(1, 1, 2, 1),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				return s.Of(s.Background(tok.BgMuted), s.BorderColor(tok.BorderSubtle))
			}),
		).
		Children(func() {
			ui.Text(keys).Style(
				s.SingleLine(true),
				s.FontSize(11),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.Of(s.TextColor(tok.TextSecondary), s.Font(tok.MonoFont()))
				}),
			)
		})
	return &KbdEl{el: el}
}

// Element returns the underlying ui.Element.
func (k *KbdEl) Element() ui.Element {
	return k.el
}
