package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// CollapsibleEl is a single disclosure trigger + smooth expanding content panel.
type CollapsibleEl struct {
	c        *ui.Context
	root     ui.Element
	trigger  ui.Element
	iconSlot ui.Element
	iconEl   ui.Element
	tok      theme.Tokens
	icon     *ui.SVG
}

// Collapsible creates an expandable disclosure block bound to *open.
func Collapsible(c *ui.Context, title string, open *bool, content func()) *CollapsibleEl {
	tok := theme.Current(c)
	root := ui.Column(c).FillWidth().Shrink(0)
	var tr, iconSlot ui.Element

	root.Children(func() {
		parts := ui.CollapsibleBase(c, open)
		tr = parts.Trigger
		bg := ui.Transparent
		if tr.Pressed() {
			bg = tok.BgPressed
		} else if tr.Hovered() {
			bg = tok.BgHover
		}

		// Note: parts.Progress() is a mygo v0.11 API; update when migrating to 1.0.
		deg := 90 * parts.Progress()
		tr.FillWidth().
			Height(36).
			PaddingX(10).
			Radius(tok.Radius.Control).
			Background(bg).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Cursor(ui.CursorPointer).
			FocusRing(true).
			FocusRingColor(tok.FocusRing).
			FocusRingOffset(1).
			Children(func() {
				ui.Row(c).Grow(1).AlignItems(ui.Center).MinWidth(0).Children(func() {
					iconSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
					ui.Text(c, title).
						SingleLine().
						FontSize(tok.Type.Body).
						FontWeight(500).
						TextColor(tok.TextPrimary)
				})
				ui.Icon(c, IconChevronRight()).
					Size(16, 16).
					Shrink(0).
					TextColor(tok.TextSecondary).
					Rotate(deg)
			})

		if panel := parts.Panel(content); panel != (ui.Element{}) {
			panel.FillWidth().
				Padding(8, 10, 12, 10).
				Gap(tok.Space.SM).
				Opacity(parts.Progress())
		}
	})

	return &CollapsibleEl{
		c:        c,
		root:     root,
		trigger:  tr,
		iconSlot: iconSlot,
		tok:      tok,
	}
}

// Icon mounts a leading SVG icon before the collapsible header title.
// Passing nil clears it.
func (col *CollapsibleEl) Icon(icon *ui.SVG) *CollapsibleEl {
	if col.iconEl != (ui.Element{}) {
		col.iconEl.Size(0, 0).Opacity(0)
		col.iconEl = ui.Element{}
	}
	col.icon = icon
	if icon != nil && col.iconSlot != (ui.Element{}) {
		col.iconSlot.Size(15, 15).MarginRight(8).Children(func() {
			col.iconEl = ui.Icon(col.c, icon).Size(15, 15).Shrink(0).TextColor(col.tok.TextSecondary)
		})
	} else if col.iconSlot != (ui.Element{}) {
		col.iconSlot.Size(0, 0).MarginRight(0)
	}
	return col
}

// Changed reports whether the collapsible toggled on the current frame.
func (c *CollapsibleEl) Changed() bool {
	return c.trigger.Changed()
}

// Element returns the root container ui.Element.
func (c *CollapsibleEl) Element() ui.Element {
	return c.root
}

// AccordionEl is a bordered group of collapsible sections with arrow-key navigation.
type AccordionEl struct {
	root ui.Element
}

// AccordionScope builds individual sections inside an Accordion.
type AccordionScope struct {
	c     *ui.Context
	parts ui.AccordionParts
	tok   theme.Tokens
	count int
}

// Accordion creates a grouped accordion container.
func Accordion(c *ui.Context, fn func(a *AccordionScope)) *AccordionEl {
	tok := theme.Current(c)
	parts := ui.AccordionBase(c)
	root := parts.Root
	root.FillWidth().
		Shrink(0).
		Background(tok.BgSurface).
		Border(1, tok.BorderSubtle).
		Radius(tok.Radius.Container).
		Clip()

	scope := &AccordionScope{
		c:     c,
		parts: parts,
		tok:   tok,
	}
	root.Children(func() {
		if fn != nil {
			fn(scope)
		}
	})

	return &AccordionEl{root: root}
}

// Element returns the accordion root ui.Element.
func (a *AccordionEl) Element() ui.Element {
	return a.root
}

// Item adds an accordion section bound to *open.
func (a *AccordionScope) Item(title string, open *bool, content func()) ui.Element {
	tok := a.tok
	c := a.c
	section := ui.Column(c).FillWidth().Shrink(0)
	if a.count > 0 {
		section.BorderWidth(1, 0, 0, 0).BorderColor(tok.BorderSubtle)
	}
	a.count++

	var tr ui.Element
	section.Children(func() {
		item := a.parts.Item(open)
		tr = item.Trigger
		bg := ui.Transparent
		if tr.Pressed() {
			bg = tok.BgPressed
		} else if tr.Hovered() {
			bg = tok.BgHover
		}

		// Note: item.Progress() is a mygo v0.11 API; update when migrating to 1.0.
		deg := 90 * item.Progress()
		tr.FillWidth().
			Height(40).
			PaddingX(14).
			Background(bg).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Cursor(ui.CursorPointer).
			FocusRing(true).
			FocusRingColor(tok.FocusRing).
			FocusRingOffset(-1).
			Children(func() {
				ui.Text(c, title).
					SingleLine().
					FontSize(tok.Type.Body).
					FontWeight(500).
					TextColor(tok.TextPrimary)
				ui.Icon(c, IconChevronRight()).
					Size(16, 16).
					Shrink(0).
					TextColor(tok.TextSecondary).
					Rotate(deg)
			})

		if panel := item.Panel(content); panel != (ui.Element{}) {
			panel.FillWidth().
				Padding(4, 14, 14, 14).
				Gap(tok.Space.SM).
				Opacity(item.Progress())
		}
	})
	return tr
}
