package yui

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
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
	return m.ItemIconShortcut(nil, label, "", onClick)
}

// ItemIcon adds a clickable menu item with a leading SVG icon.
func (m *MenuScope) ItemIcon(icon *ui.SVG, label string, onClick func()) ui.Element {
	return m.ItemIconShortcut(icon, label, "", onClick)
}

// ItemShortcut adds a menu item with an optional right-aligned shortcut hint.
func (m *MenuScope) ItemShortcut(label, shortcut string, onClick func()) ui.Element {
	return m.ItemIconShortcut(nil, label, shortcut, onClick)
}

// ItemIconShortcut adds a menu item with a leading SVG icon and optional shortcut hint.
func (m *MenuScope) ItemIconShortcut(icon *ui.SVG, label, shortcut string, onClick func()) ui.Element {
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

	iconFg := tok.TextSecondary
	if item.Highlighted() {
		item.Background(tok.BgHover)
		iconFg = tok.TextPrimary
	}

	item.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(14, 14).Shrink(0).TextColor(iconFg)
			}
			ui.Text(c, label).
				SingleLine().
				FontSize(tok.Type.Body).
				TextColor(tok.TextPrimary)
		})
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
	return m.DangerItemIcon(nil, label, onClick)
}

// DangerItemIcon adds a destructive menu action with a leading SVG icon.
func (m *MenuScope) DangerItemIcon(icon *ui.SVG, label string, onClick func()) ui.Element {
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
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(14, 14).Shrink(0).TextColor(tok.Danger)
			}
			ui.Text(c, label).
				SingleLine().
				FontSize(tok.Type.Body).
				TextColor(tok.Danger)
		})
	})

	if item.Clicked() && onClick != nil {
		onClick()
	}
	return item
}

// DisabledItem adds a non-interactive dimmed menu item.
func (m *MenuScope) DisabledItem(label string) ui.Element {
	return m.DisabledItemIcon(nil, label)
}

// DisabledItemIcon adds a non-interactive dimmed menu item with a leading SVG icon.
func (m *MenuScope) DisabledItemIcon(icon *ui.SVG, label string) ui.Element {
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
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				if icon != nil {
					ui.Icon(c, icon).Size(14, 14).Shrink(0).TextColor(tok.TextDisabled)
				}
				ui.Text(c, label).
					SingleLine().
					FontSize(tok.Type.Body).
					TextColor(tok.TextDisabled)
			})
		})
	return item
}

// Section inserts a quiet section heading inside a menu group.
func (m *MenuScope) Section(title string) {
	ui.Text(m.c, title).
		SingleLine().
		Padding(4, 8, 2, 8).
		FontSize(11).
		FontWeight(600).
		TextColor(m.tok.TextSecondary)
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
