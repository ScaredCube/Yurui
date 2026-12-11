package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// KbdEl renders a subtle desktop keycap badge for keyboard shortcut hints.
type KbdEl struct {
	el ui.Element
}

// Kbd creates a compact keycap hint (e.g. "Ctrl+Enter").
func Kbd(c *ui.Context, keys string) *KbdEl {
	tok := theme.Current(c)
	el := ui.Row(c).
		Shrink(0).
		Center().
		Height(20).
		Padding(0, 6).
		Radius(4).
		Background(tok.BgMuted).
		BorderWidth(1, 1, 2, 1).
		BorderColor(tok.BorderSubtle).
		Children(func() {
			ui.Text(c, keys).
				SingleLine().
				Font("monospace").
				FontSize(11).
				FontWeight(500).
				TextColor(tok.TextSecondary)
		})
	return &KbdEl{el: el}
}

// Element returns the underlying ui.Element.
func (k *KbdEl) Element() ui.Element {
	return k.el
}
