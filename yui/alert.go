package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// AlertEl is a 100% opaque inline feedback banner with a semantic accent bar
// and optional leading icon.
type AlertEl struct {
	c         *ui.Context
	el        ui.Element
	bar       ui.Element
	iconSlot  ui.Element
	iconEl    ui.Element
	titleEl   ui.Element
	descEl    ui.Element
	actionBox ui.Element
	tok       theme.Tokens
	tone      Tone
	icon      *ui.SVG
}

// Alert creates an opaque inline alert banner with title and optional description.
func Alert(c *ui.Context, title, description string) *AlertEl {
	tok := theme.Current(c)
	el := ui.Row(c).
		Padding(12, 14).
		Gap(12).
		Radius(8).
		AlignItems(ui.Center)

	a := &AlertEl{
		c:    c,
		el:   el,
		tok:  tok,
		tone: ToneAccent,
	}

	el.Children(func() {
		a.bar = ui.Box(c).Width(3).AlignSelf(ui.Stretch).Radius(1.5).Shrink(0)
		ui.Row(c).Grow(1).AlignItems(ui.Center).Children(func() {
			a.iconSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				if title != "" {
					a.titleEl = ui.Text(c, title).FontSize(tok.Type.Body).FontWeight(600)
				}
				if description != "" {
					a.descEl = ui.Text(c, description).FontSize(tok.Type.Caption)
				}
			})
		})
	})

	a.sync()
	return a
}

func (a *AlertEl) sync() {
	tok := a.tok
	accent, tintBg, border, fg := toneColors(tok, a.tone)

	a.el.Background(tintBg).Border(1, border)
	a.bar.Background(accent)

	if a.icon != nil && a.iconEl != (ui.Element{}) {
		a.iconEl.Size(16, 16).TextColor(fg)
		if a.iconSlot != (ui.Element{}) {
			a.iconSlot.Size(16, 16).MarginRight(10)
		}
	} else if a.iconSlot != (ui.Element{}) {
		a.iconSlot.Size(0, 0).MarginRight(0)
	}

	if a.titleEl != (ui.Element{}) {
		a.titleEl.TextColor(tok.TextPrimary)
	}
	if a.descEl != (ui.Element{}) {
		a.descEl.TextColor(tok.TextSecondary)
	}
}

// Icon mounts a leading SVG icon tinted with the alert's semantic tone.
// Passing nil clears it.
func (a *AlertEl) Icon(icon *ui.SVG) *AlertEl {
	if a.iconEl != (ui.Element{}) {
		a.iconEl.Size(0, 0).Opacity(0)
		a.iconEl = ui.Element{}
	}
	a.icon = icon
	if icon != nil && a.iconSlot != (ui.Element{}) {
		a.iconSlot.Children(func() {
			a.iconEl = ui.Icon(a.c, icon).Shrink(0)
		})
	}
	a.sync()
	return a
}

// Tone sets the semantic tone of the alert banner.
func (a *AlertEl) Tone(t Tone) *AlertEl {
	a.tone = t
	a.sync()
	return a
}

// FillWidth stretches the alert banner across its parent's width.
func (a *AlertEl) FillWidth() *AlertEl {
	a.el.FillWidth()
	return a
}

// Action appends trailing action content (such as a compact Button) to the alert.
func (a *AlertEl) Action(fn func()) *AlertEl {
	if fn == nil {
		return a
	}
	if a.actionBox == (ui.Element{}) {
		a.el.Children(func() {
			a.actionBox = ui.Row(a.c).Shrink(0).AlignItems(ui.Center).Gap(a.tok.Space.SM)
			a.actionBox.Children(fn)
		})
	} else {
		a.actionBox.Children(fn)
	}
	return a
}

// Element returns the underlying ui.Element.
func (a *AlertEl) Element() ui.Element {
	return a.el
}
