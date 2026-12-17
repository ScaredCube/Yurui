package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// EmptyStateEl is a centered empty-view placeholder with optional icon and action slots.
type EmptyStateEl struct {
	root       ui.Element
	iconSlot   ui.Element
	actionSlot ui.Element
	compact    *ui.Signal[bool]
	hasIcon    *ui.Signal[bool]
	hasAction  *ui.Signal[bool]
}

// EmptyState creates a centered empty-state block with title and optional description.
func EmptyState[T, D ui.StringValue](title T, description D) *EmptyStateEl {
	tokSig := theme.Signal()
	getTitle := stringGetter(title)
	getDesc := stringGetter(description)

	es := &EmptyStateEl{
		compact:   ui.NewSignal(false).OwnedWrite(),
		hasIcon:   ui.NewSignal(false).OwnedWrite(),
		hasAction: ui.NewSignal(false).OwnedWrite(),
	}

	es.root = ui.Column().
		Style(
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				if es.compact.Get() {
					return s.Padding(16)
				}
				return s.Padding(28, 24)
			}),
		).
		Children(func() {
			es.iconSlot = ui.Column().Style(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if es.hasIcon.Get() {
						return s.MarginBottom(10)
					}
					return s.MarginBottom(0)
				}),
			)
			ui.Show(func() bool { return getTitle() != "" }, func() {
				ui.Text(getTitle).Style(
					s.SingleLine(true),
					s.FontWeight(600),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary), displayFontAttr(tok))
					}),
				)
			})
			ui.Show(func() bool { return getDesc() != "" }, func() {
				ui.Text(getDesc).Style(
					s.MaxWidth(340),
					s.MarginTop(4),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			es.actionSlot = ui.Row().Style(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					mt := float32(0)
					if es.hasAction.Get() {
						mt = 12
					}
					return s.Of(s.Gap(tokSig.Get().Space.SM), s.MarginTop(mt))
				}),
			)
		})

	return es
}

// Icon mounts a leading icon or illustration above the title.
func (es *EmptyStateEl) Icon(fn func()) *EmptyStateEl {
	if fn == nil || !es.iconSlot.Valid() {
		return es
	}
	es.hasIcon.Set(true)
	es.iconSlot.Children(fn)
	return es
}

// Action mounts primary/secondary action controls below the description.
func (es *EmptyStateEl) Action(fn func()) *EmptyStateEl {
	if fn == nil || !es.actionSlot.Valid() {
		return es
	}
	es.hasAction.Set(true)
	es.actionSlot.Children(fn)
	return es
}

// Compact reduces the vertical padding for tight panes.
func (es *EmptyStateEl) Compact() *EmptyStateEl {
	es.compact.Set(true)
	return es
}

// Fill stretches the empty state to fill both width and height of its parent.
func (es *EmptyStateEl) Fill() *EmptyStateEl {
	es.root.Style(s.Width(s.Fill), s.Height(s.Fill))
	return es
}

// FillWidth stretches the empty state horizontally.
func (es *EmptyStateEl) FillWidth() *EmptyStateEl {
	es.root.Style(s.Width(s.Fill))
	return es
}

// Grow sets the flex grow factor of the empty state container.
func (es *EmptyStateEl) Grow(f float32) *EmptyStateEl {
	es.root.Style(s.Grow(f))
	return es
}

// Element returns the underlying ui.Element.
func (es *EmptyStateEl) Element() ui.Element {
	return es.root
}
