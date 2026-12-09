package yui

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"yurui/motion"
	"yurui/theme"
)

// MenuScope builds and styles items inside a ContextMenu popup panel.
type MenuScope struct {
	c     *ui.Context
	parts ui.MenuParts
	panel ui.Element
	tok   theme.Tokens
}

// ContextMenu attaches a right-click / Shift+F10 context menu to target while *open is true.
func ContextMenu(c *ui.Context, target ui.Element, open *bool, fn func(m *MenuScope)) ui.Element {
	tok := theme.Current(c)
	parts := ui.ContextMenuBase(c, target, open)
	return parts.Popup(func(panel ui.Element) {
		panel.MinWidth(168).
			Padding(4).
			Gap(2).
			Radius(tok.Radius.Container).
			Background(tok.BgElevated).
			Border(1, tok.BorderSubtle).
			Shadow(0, 8, 24, 0, tok.ShadowOverlay).
			Transition(motion.OverlayTransition())

		if fn != nil {
			fn(&MenuScope{
				c:     c,
				parts: parts,
				panel: panel,
				tok:   tok,
			})
		}
	})
}

// Item adds a standard clickable menu item.
func (m *MenuScope) Item(label string, onClick func()) ui.Element {
	return m.ItemShortcut(label, "", onClick)
}

// ItemShortcut adds a menu item with an optional right-aligned shortcut hint.
func (m *MenuScope) ItemShortcut(label, shortcut string, onClick func()) ui.Element {
	tok := m.tok
	c := m.c
	item := m.parts.Item()
	item.Height(28).
		PaddingX(8).
		Radius(tok.Radius.Control).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Gap(16).
		Cursor(ui.CursorPointer)

	if item.Highlighted() {
		item.Background(tok.BgHover)
	}

	item.Children(func() {
		ui.Text(c, label).
			SingleLine().
			FontSize(tok.Type.Body).
			TextColor(tok.TextPrimary)
		if shortcut != "" {
			ui.Text(c, shortcut).
				SingleLine().
				Font("monospace").
				FontSize(tok.Type.Caption).
				TextColor(tok.TextSecondary)
		}
	})

	if item.Clicked() && onClick != nil {
		onClick()
	}
	return item
}

// DangerItem adds a destructive menu action highlighted with semantic danger color.
func (m *MenuScope) DangerItem(label string, onClick func()) ui.Element {
	tok := m.tok
	c := m.c
	item := m.parts.Item()
	item.Height(28).
		PaddingX(8).
		Radius(tok.Radius.Control).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Gap(16).
		Cursor(ui.CursorPointer)

	if item.Highlighted() {
		item.Background(cachedMixOklab(tok.Danger, tok.BgElevated, 0.86))
	}

	item.Children(func() {
		ui.Text(c, label).
			SingleLine().
			FontSize(tok.Type.Body).
			TextColor(tok.Danger)
	})

	if item.Clicked() && onClick != nil {
		onClick()
	}
	return item
}

// DisabledItem adds a non-interactive dimmed menu item.
func (m *MenuScope) DisabledItem(label string) ui.Element {
	tok := m.tok
	c := m.c
	item := m.parts.Item()
	item.Disabled(true).
		Height(28).
		PaddingX(8).
		Radius(tok.Radius.Control).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Cursor(ui.CursorDefault).
		Children(func() {
			ui.Text(c, label).
				SingleLine().
				FontSize(tok.Type.Body).
				TextColor(tok.TextDisabled)
		})
	return item
}

// Separator inserts a 1px horizontal divider between menu groups.
func (m *MenuScope) Separator() {
	ui.Box(m.c).
		FillWidth().
		Height(1).
		Margin(4, 6).
		Background(m.tok.BorderSubtle)
}

// MinWidth sets the minimum width of the context menu panel in DIPs.
func (m *MenuScope) MinWidth(w float32) *MenuScope {
	m.panel.MinWidth(w)
	return m
}

// Frosted switches the menu surface to subtle translucent frosted glass.
func (m *MenuScope) Frosted() *MenuScope {
	tok := m.tok
	tint := tok.BgSurface.Alpha(0.84)
	rim := tok.BorderSubtle
	if tok.IsDark {
		tint = tok.BgElevated.Alpha(0.78)
		rim = ui.RGBA(255, 255, 255, 0.10)
	}
	m.panel.Background(ui.Transparent).
		Material(glass.Blur{Radius: 14}).
		Border(1, rim).
		Shadow(0, 8, 24, 0, tok.ShadowSubtle).
		Draw(func(painter *ui.Painter, r ui.Rect) {
			painter.Fill(r, tint, tok.Radius.Container)
		})
	return m
}

// Panel returns the underlying menu popup panel ui.Element.
func (m *MenuScope) Panel() ui.Element {
	return m.panel
}
