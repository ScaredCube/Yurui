package yui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

var collapsiblePanelTransition = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
})

var collapsibleChevronTransition = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
	Pose:      true,
})

// CollapsibleEl is a single disclosure trigger + smooth expanding content panel.
type CollapsibleEl struct {
	root   ui.Element
	tr     ui.Element
	iconFn *ui.Signal[func() *ui.SVG]
}

// Collapsible creates an expandable disclosure block bound to open.
func Collapsible[V ui.StringValue](title V, open *ui.Signal[bool], content func()) *CollapsibleEl {
	tokSig := theme.Signal()
	col := &CollapsibleEl{
		iconFn: ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
	}

	col.root = ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		parts := ui.CollapsibleBase(open)
		col.tr = parts.Trigger
		col.tr.
			FocusRing(true).
			FocusRingOffset(1).
			Label(title).
			Style(
				s.Width(s.Fill),
				s.Height(36),
				s.PaddingX(10),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.Of(
						s.Radius(tok.Radius.Control),
						s.Background(s.Transparent),
						s.Hover(s.Background(tok.BgHover)),
						s.Pressed(s.Background(tok.BgPressed)),
					)
				}),
			).
			Children(func() {
				ui.Row().Style(s.Grow(1), s.Align(s.Center), s.MinWidth(0)).Children(func() {
					ui.Show(func() bool { return col.iconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return col.iconFn.Get()() }).Style(
							s.Width(15),
							s.Height(15),
							s.NoShrink(true),
							s.MarginRight(8),
							s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
						)
					})
					ui.Text(title).Style(
						s.SingleLine(true),
						s.FontWeight(500),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
						}),
					)
				})
				ui.Icon(IconChevronRight()).Style(
					s.Width(16),
					s.Height(16),
					s.NoShrink(true),
					s.Origin(0.5, 0.5),
					s.Rotate(0),
					s.When(open, s.Rotate(90)),
					collapsibleChevronTransition,
					s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
				)
			})

		parts.Panel(func(panel ui.Element) {
			panel.Style(
				s.Width(s.Fill),
				s.Overflow(s.Clip),
				s.Padding(8, 10, 12, 10),
				collapsiblePanelTransition,
				s.Enter(s.Collapse(true), s.Opacity(0)),
				s.Exit(s.Collapse(true), s.Opacity(0)),
				s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.SM) }),
			)
			if content != nil {
				content()
			}
		})
	})

	return col
}

// Icon mounts a leading SVG icon before the collapsible header title.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
func (col *CollapsibleEl) Icon(icon any) *CollapsibleEl {
	col.iconFn.Set(svgGetter(icon))
	return col
}

// OnChange registers a callback invoked when the disclosure opens or closes.
func (col *CollapsibleEl) OnChange(fn func()) *CollapsibleEl {
	col.tr.OnChange(fn)
	return col
}

// Element returns the root container ui.Element.
func (col *CollapsibleEl) Element() ui.Element {
	return col.root
}

// AccordionEl is a bordered group of collapsible sections with arrow-key navigation.
type AccordionEl struct {
	root ui.Element
}

// AccordionScope builds individual sections inside an Accordion.
type AccordionScope struct {
	parts *ui.AccordionParts
	count int
}

// Accordion creates a grouped accordion container.
func Accordion(fn func(a *AccordionScope)) *AccordionEl {
	tokSig := theme.Signal()
	parts := ui.AccordionBase()
	root := parts.Root
	root.Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.BorderWidth(1),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			return s.Of(
				s.Background(tok.BgSurface),
				s.BorderColor(tok.BorderSubtle),
				s.Radius(tok.Radius.Container),
			)
		}),
	)

	scope := &AccordionScope{parts: parts}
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

// Item adds an accordion section bound to open.
func (a *AccordionScope) Item(title any, open *ui.Signal[bool], content func()) ui.Element {
	tokSig := theme.Signal()
	getTitle := anyStringGetter(title)
	idx := a.count
	a.count++

	var tr ui.Element
	ui.Column().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			if idx > 0 {
				return s.Of(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tokSig.Get().BorderSubtle))
			}
			return s.BorderWidth(0)
		}),
	).Children(func() {
		item := a.parts.Item(open)
		tr = item.Trigger
		tr.FocusRing(true).
			FocusRingOffset(-1).
			Label(getTitle).
			Style(
				s.Width(s.Fill),
				s.Height(40),
				s.PaddingX(14),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.Of(
						s.Background(s.Transparent),
						s.Hover(s.Background(tok.BgHover)),
						s.Pressed(s.Background(tok.BgPressed)),
					)
				}),
			).
			Children(func() {
				ui.Text(getTitle).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}),
				)
				ui.Icon(IconChevronRight()).Style(
					s.Width(16),
					s.Height(16),
					s.NoShrink(true),
					s.Origin(0.5, 0.5),
					s.Rotate(0),
					s.When(open, s.Rotate(90)),
					collapsibleChevronTransition,
					s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
				)
			})

		item.Panel(func(panel ui.Element) {
			panel.Style(
				s.Width(s.Fill),
				s.Overflow(s.Clip),
				s.Padding(4, 14, 14, 14),
				collapsiblePanelTransition,
				s.Enter(s.Collapse(true), s.Opacity(0)),
				s.Exit(s.Collapse(true), s.Opacity(0)),
				s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.SM) }),
			)
			if content != nil {
				content()
			}
		})
	})

	return tr
}
