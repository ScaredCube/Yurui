package yui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"yurui/theme"
)

func paintChevron(p *ui.Painter, r ui.Rect, deg float32, color ui.Color) {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	d := r.W * 0.16
	rad := float64(deg) * math.Pi / 180.0
	sin, cos := float32(math.Sin(rad)), float32(math.Cos(rad))
	rot := func(x, y float32) (float32, float32) {
		return cx + x*cos - y*sin, cy + x*sin + y*cos
	}
	var path ui.Path
	x0, y0 := rot(-d*0.7, -d*1.4)
	x1, y1 := rot(d*0.9, 0)
	x2, y2 := rot(-d*0.7, d*1.4)
	path.MoveTo(x0, y0).LineTo(x1, y1).LineTo(x2, y2)
	p.StrokePath(&path, 1.6, color)
}

// CollapsibleEl is a single disclosure trigger + smooth expanding content panel.
type CollapsibleEl struct {
	root    ui.Element
	trigger ui.Element
}

// Collapsible creates an expandable disclosure block bound to *open.
func Collapsible(c *ui.Context, title string, open *bool, content func()) *CollapsibleEl {
	tok := theme.Current(c)
	root := ui.Column(c).FillWidth().Shrink(0)
	var tr ui.Element

	root.Children(func() {
		parts := ui.CollapsibleBase(c, open)
		tr = parts.Trigger
		bg := ui.Transparent
		if tr.Pressed() {
			bg = tok.BgPressed
		} else if tr.Hovered() {
			bg = tok.BgHover
		}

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
				ui.Text(c, title).
					SingleLine().
					FontSize(tok.Type.Body).
					FontWeight(500).
					TextColor(tok.TextPrimary)
				ui.Box(c).Size(16, 16).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
					paintChevron(p, r, deg, tok.TextSecondary)
				})
			})

		if panel := parts.Panel(content); panel != (ui.Element{}) {
			panel.FillWidth().
				Padding(8, 10, 12, 10).
				Gap(tok.Space.SM).
				Opacity(parts.Progress())
		}
	})

	return &CollapsibleEl{
		root:    root,
		trigger: tr,
	}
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
				ui.Box(c).Size(16, 16).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
					paintChevron(p, r, deg, tok.TextSecondary)
				})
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
