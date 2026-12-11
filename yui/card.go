package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// CardEl is a 100% opaque surface container with a 1px subtle border and
// container corner radius.
type CardEl struct {
	el  ui.Element
	tok theme.Tokens
}

// Card creates a Warm & Quiet surface card container.
func Card(c *ui.Context) *CardEl {
	tok := theme.Current(c)
	el := ui.Column(c).
		Background(tok.BgSurface).
		Border(1, tok.BorderSubtle).
		Radius(tok.Radius.Container).
		Padding(tok.Space.LG).
		Gap(tok.Space.MD)
	return &CardEl{el: el, tok: tok}
}

// Elevated promotes the card to the elevated surface tier with a subtle shadow.
func (c *CardEl) Elevated() *CardEl {
	c.el.Background(c.tok.BgElevated).
		Border(1, c.tok.BorderStrong).
		Shadow(0, 4, 12, 0, c.tok.ShadowSubtle)
	return c
}

// Padding overrides the card's inner padding.
func (c *CardEl) Padding(v ...float32) *CardEl {
	c.el.Padding(v...)
	return c
}

// Gap overrides the spacing between direct children inside the card.
func (c *CardEl) Gap(v float32) *CardEl {
	c.el.Gap(v)
	return c
}

// Width fixes the card width in DIPs.
func (c *CardEl) Width(w float32) *CardEl {
	c.el.Width(w)
	return c
}

// MinWidth sets the minimum width of the card.
func (c *CardEl) MinWidth(w float32) *CardEl {
	c.el.MinWidth(w)
	return c
}

// MaxWidth sets the maximum width of the card.
func (c *CardEl) MaxWidth(w float32) *CardEl {
	c.el.MaxWidth(w)
	return c
}

// FillWidth stretches the card to fill its parent's width.
func (c *CardEl) FillWidth() *CardEl {
	c.el.FillWidth()
	return c
}

// Grow sets the flex grow factor of the card.
func (c *CardEl) Grow(f float32) *CardEl {
	c.el.Grow(f)
	return c
}

// Children populates the card contents.
func (c *CardEl) Children(fn func()) *CardEl {
	c.el.Children(fn)
	return c
}

// Element returns the underlying ui.Element.
func (c *CardEl) Element() ui.Element {
	return c.el
}

// CardHeader renders a compact title and optional muted subtitle block for a card.
func CardHeader(c *ui.Context, title, subtitle string) ui.Element {
	tok := theme.Current(c)
	return ui.Column(c).Gap(2).Children(func() {
		if title != "" {
			ui.Text(c, title).
				FontSize(tok.Type.Title).
				FontWeight(600).
				TextColor(tok.TextPrimary)
		}
		if subtitle != "" {
			ui.Text(c, subtitle).
				FontSize(tok.Type.Caption).
				TextColor(tok.TextSecondary)
		}
	})
}

// Divider renders a crisp 1px horizontal divider using BorderSubtle.
func Divider(c *ui.Context) ui.Element {
	tok := theme.Current(c)
	return ui.Box(c).Height(1).FillWidth().Background(tok.BorderSubtle).Shrink(0)
}
