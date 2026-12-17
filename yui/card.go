package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// CardEl is a 100% opaque surface container with a 1px subtle border and
// container corner radius.
type CardEl struct {
	el       ui.Element
	elevated *ui.Signal[bool]
}

// Card creates a Warm & Quiet surface card container.
func Card() *CardEl {
	tokSig := theme.Signal()
	elevated := ui.NewSignal(false).OwnedWrite()
	el := ui.Column().Style(
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			bg := tok.BgSurface
			border := tok.BorderSubtle
			sh := s.BoxShadow{}
			if elevated.Get() {
				bg = tok.BgElevated
				border = tok.BorderStrong
				sh = s.BoxShadow{Y: 4, Blur: 12, Color: tok.ShadowSubtle}
			}
			return s.Of(
				s.Background(bg),
				s.BorderColor(border),
				s.Radius(tok.Radius.Container),
				s.Padding(tok.Space.LG),
				s.Gap(tok.Space.MD),
				s.Shadow(sh),
			)
		}),
	)
	return &CardEl{el: el, elevated: elevated}
}

// Elevated promotes the card to the elevated surface tier with a subtle shadow.
func (c *CardEl) Elevated() *CardEl {
	c.elevated.Set(true)
	return c
}

// Padding overrides the card's inner padding.
func (c *CardEl) Padding(v ...float32) *CardEl {
	if len(v) > 0 {
		c.el.Style(s.Padding(v[0], v[1:]...))
	}
	return c
}

// Gap overrides the spacing between direct children inside the card.
func (c *CardEl) Gap(v float32) *CardEl {
	c.el.Style(s.Gap(v))
	return c
}

// Width fixes the card width in DIPs.
func (c *CardEl) Width(w float32) *CardEl {
	c.el.Style(s.Width(w))
	return c
}

// MinWidth sets the minimum width of the card.
func (c *CardEl) MinWidth(w float32) *CardEl {
	c.el.Style(s.MinWidth(w))
	return c
}

// MaxWidth sets the maximum width of the card.
func (c *CardEl) MaxWidth(w float32) *CardEl {
	c.el.Style(s.MaxWidth(w))
	return c
}

// FillWidth stretches the card to fill its parent's width.
func (c *CardEl) FillWidth() *CardEl {
	c.el.Style(s.Width(s.Fill))
	return c
}

// Grow sets the flex grow factor of the card.
func (c *CardEl) Grow(f float32) *CardEl {
	c.el.Style(s.Grow(f))
	return c
}

// Style merges additional style attributes onto the card container.
func (c *CardEl) Style(attrs ...s.Attr) *CardEl {
	c.el.Style(attrs...)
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
func CardHeader[T, S ui.StringValue](title T, subtitle S) ui.Element {
	tokSig := theme.Signal()
	getTitle := stringGetter(title)
	getSub := stringGetter(subtitle)
	return ui.Column().Style(s.Gap(2)).Children(func() {
		ui.Show(func() bool { return getTitle() != "" }, func() {
			ui.Text(getTitle).Style(
				s.FontWeight(600),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Title), s.TextColor(tok.TextPrimary), displayFontAttr(tok))
				}),
			)
		})
		ui.Show(func() bool { return getSub() != "" }, func() {
			ui.Text(getSub).Style(
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}),
			)
		})
	})
}

// Divider renders a crisp 1px horizontal divider using BorderSubtle.
func Divider() ui.Element {
	tokSig := theme.Signal()
	return ui.Box().Style(
		s.Height(1),
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			return s.Background(tokSig.Get().BorderSubtle)
		}),
	)
}
