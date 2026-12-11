package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// EmptyStateEl is a centered empty-view placeholder with optional icon and action slots.
type EmptyStateEl struct {
	root       ui.Element
	iconSlot   ui.Element
	actionSlot ui.Element
	tok        theme.Tokens
	hasIcon    bool
	hasAction  bool
	compact    bool
}

// EmptyState creates a centered empty-state block with title and optional description.
func EmptyState(c *ui.Context, title, description string) *EmptyStateEl {
	tok := theme.Current(c)
	root := ui.Column(c).Center().FillWidth()

	var iconSlot, actionSlot ui.Element
	root.Children(func() {
		iconSlot = ui.Column(c).Center().Shrink(0)
		if title != "" {
			ui.Text(c, title).
				SingleLine().
				FontSize(tok.Type.Body).
				FontWeight(600).
				TextColor(tok.TextPrimary)
		}
		if description != "" {
			ui.Text(c, description).
				MaxWidth(340).
				MarginTop(4).
				FontSize(tok.Type.Caption).
				TextColor(tok.TextSecondary)
		}
		actionSlot = ui.Row(c).Center().Gap(tok.Space.SM).Shrink(0)
	})

	es := &EmptyStateEl{
		root:       root,
		iconSlot:   iconSlot,
		actionSlot: actionSlot,
		tok:        tok,
	}
	es.sync()
	return es
}

func (es *EmptyStateEl) sync() {
	if es.compact {
		es.root.Padding(16)
	} else {
		es.root.Padding(28, 24)
	}
	if es.iconSlot != (ui.Element{}) {
		if es.hasIcon {
			es.iconSlot.MarginBottom(10)
		} else {
			es.iconSlot.MarginBottom(0)
		}
	}
	if es.actionSlot != (ui.Element{}) {
		if es.hasAction {
			es.actionSlot.MarginTop(12)
		} else {
			es.actionSlot.MarginTop(0)
		}
	}
}

// Icon mounts a leading icon or illustration above the title.
func (es *EmptyStateEl) Icon(fn func()) *EmptyStateEl {
	if fn == nil || es.iconSlot == (ui.Element{}) {
		return es
	}
	es.hasIcon = true
	es.iconSlot.Children(fn)
	es.sync()
	return es
}

// Action mounts primary/secondary action controls below the description.
func (es *EmptyStateEl) Action(fn func()) *EmptyStateEl {
	if fn == nil || es.actionSlot == (ui.Element{}) {
		return es
	}
	es.hasAction = true
	es.actionSlot.Children(fn)
	es.sync()
	return es
}

// Compact reduces the vertical padding for tight panes.
func (es *EmptyStateEl) Compact() *EmptyStateEl {
	es.compact = true
	es.sync()
	return es
}

// Fill stretches the empty state to fill both width and height of its parent.
func (es *EmptyStateEl) Fill() *EmptyStateEl {
	es.root.Fill()
	return es
}

// FillWidth stretches the empty state horizontally.
func (es *EmptyStateEl) FillWidth() *EmptyStateEl {
	es.root.FillWidth()
	return es
}

// Grow sets the flex grow factor of the empty state container.
func (es *EmptyStateEl) Grow(f float32) *EmptyStateEl {
	es.root.Grow(f)
	return es
}

// Element returns the underlying ui.Element.
func (es *EmptyStateEl) Element() ui.Element {
	return es.root
}
