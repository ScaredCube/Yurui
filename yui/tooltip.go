package yui

import (
	"github.com/egoist/mygo/ui"

	"yurui/motion"
	"yurui/theme"
)

// Tooltip attaches an accessible hover/focus tooltip to anchor.
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element {
	if anchor == (ui.Element{}) || text == "" {
		return ui.Element{}
	}
	tok := theme.Current(c)
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		bg := ui.Hex("#1C1B20")
		fg := ui.Hex("#F7F6F3")
		border := ui.RGBA(255, 255, 255, 0.08)
		if tok.IsDark {
			bg = tok.BgElevated
			fg = tok.TextPrimary
			border = ui.RGBA(255, 255, 255, 0.12)
		}

		tip.Padding(5, 9).
			Radius(tok.Radius.Control).
			Background(bg).
			Border(1, border).
			MarginBottom(6).
			Shadow(0, 4, 12, 0, tok.ShadowSubtle).
			Transition(motion.TooltipTransition()).
			Children(func() {
				ui.Text(c, text).
					SingleLine().
					FontSize(tok.Type.Caption).
					FontWeight(500).
					TextColor(fg)
			})
	})
}
