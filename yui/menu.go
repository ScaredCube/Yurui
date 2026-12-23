package yui

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// MenuScope builds and styles items inside a ContextMenu popup panel.
type MenuScope struct {
	parts   *ui.MenuParts
	panel   ui.Element
	frosted *ui.Signal[bool]
	tokSig  ui.Reader[theme.Tokens]
}

// ContextMenu attaches a right-click / Shift+F10 context menu to target while open is true.
// Optional place configures placement and SwallowOutside (defaults to false).
func ContextMenu(target ui.Element, open *ui.Signal[bool], fn func(m *MenuScope), place ...ui.Placement) {
	tokSig := theme.Signal()
	parts := ui.ContextMenuBase(target, open)
	parts.Popup(func(panel ui.Element) {
		frosted := ui.NewSignal(false).OwnedWrite()

		panel.Style(
			s.MinWidth(168),
			s.Padding(4),
			s.Gap(2),
			s.BorderWidth(1),
			motion.OverlayTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if frosted.Get() {
					rim := tok.BorderSubtle
					if tok.IsDark {
						rim = s.RGBA(255, 255, 255, 0.10)
					}
					return s.Of(
						s.Radius(tok.Radius.Container),
						s.Background(s.Transparent),
						s.BorderColor(rim),
						s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowSubtle}),
					)
				}
				return s.Of(
					s.Radius(tok.Radius.Container),
					s.Background(tok.BgElevated),
					s.BorderColor(tok.BorderSubtle),
					s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowOverlay}),
				)
			}),
		)

		if fn != nil {
			fn(&MenuScope{
				parts:   parts,
				panel:   panel,
				frosted: frosted,
				tokSig:  tokSig,
			})
		}
	}, place...)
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
	item := m.parts.Item()
	item.Style(
		s.Height(28),
		s.PaddingX(8),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
		s.Gap(16),
		s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			tok := m.tokSig.Get()
			return s.Of(
				s.Radius(tok.Radius.Control),
				s.Focused(s.Background(overlayHoverBg(tok))),
			)
		}),
	)

	if onClick != nil {
		item.OnClick(onClick)
	}

	item.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(
					s.Width(14),
					s.Height(14),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := m.tokSig.Get()
						fg := tok.TextSecondary
						if item.Focused() {
							fg = tok.TextPrimary
						}
						return s.TextColor(fg)
					}),
				)
			}
			ui.Text(label).Style(
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := m.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
				}),
			)
		})
		if shortcut != "" {
			ui.Text(shortcut).Style(
				s.SingleLine(true),
				s.Font("monospace"),
				s.Dynamic(func() s.Attr {
					tok := m.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}),
			)
		}
	})

	return item
}

// DangerItem adds a destructive menu action highlighted with semantic danger color.
func (m *MenuScope) DangerItem(label string, onClick func()) ui.Element {
	return m.DangerItemIcon(nil, label, onClick)
}

// DangerItemIcon adds a destructive menu action with a leading SVG icon.
func (m *MenuScope) DangerItemIcon(icon *ui.SVG, label string, onClick func()) ui.Element {
	item := m.parts.Item()
	item.Style(
		s.Height(28),
		s.PaddingX(8),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
		s.Gap(16),
		s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			tok := m.tokSig.Get()
			return s.Of(
				s.Radius(tok.Radius.Control),
				s.Focused(s.Background(cachedMixOklab(tok.Danger, tok.BgElevated, 0.86))),
			)
		}),
	)

	if onClick != nil {
		item.OnClick(onClick)
	}

	item.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(
					s.Width(14),
					s.Height(14),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr { return s.TextColor(m.tokSig.Get().Danger) }),
				)
			}
			ui.Text(label).Style(
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := m.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.Danger))
				}),
			)
		})
	})

	return item
}

// DisabledItem adds a non-interactive dimmed menu item.
func (m *MenuScope) DisabledItem(label string) ui.Element {
	return m.DisabledItemIcon(nil, label)
}

// DisabledItemIcon adds a non-interactive dimmed menu item with a leading SVG icon.
func (m *MenuScope) DisabledItemIcon(icon *ui.SVG, label string) ui.Element {
	item := m.parts.Item()
	item.Disabled(true).
		Style(
			s.Height(28),
			s.PaddingX(8),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Cursor(s.CursorDefault),
			s.Dynamic(func() s.Attr { return s.Radius(m.tokSig.Get().Radius.Control) }),
		).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				if icon != nil {
					ui.Icon(icon).Style(
						s.Width(14),
						s.Height(14),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr { return s.TextColor(m.tokSig.Get().TextDisabled) }),
					)
				}
				ui.Text(label).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := m.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextDisabled))
					}),
				)
			})
		})
	return item
}

// Section inserts a quiet section heading inside a menu group.
func (m *MenuScope) Section(title string) {
	ui.Text(title).Style(
		s.SingleLine(true),
		s.Padding(4, 8, 2, 8),
		s.FontSize(11),
		s.FontWeight(600),
		s.Dynamic(func() s.Attr { return s.TextColor(m.tokSig.Get().TextSecondary) }),
	)
}

// Separator inserts a 1px horizontal divider between menu groups.
func (m *MenuScope) Separator() {
	m.parts.Separator().Style(
		s.Width(s.Fill),
		s.Height(1),
		s.Margin(4, 6),
		s.Dynamic(func() s.Attr { return s.Background(m.tokSig.Get().BorderSubtle) }),
	)
}

// MinWidth sets the minimum width of the context menu panel in DIPs.
func (m *MenuScope) MinWidth(w float32) *MenuScope {
	m.panel.Style(s.MinWidth(w))
	return m
}

// Frosted switches the menu surface to subtle translucent frosted glass.
func (m *MenuScope) Frosted() *MenuScope {
	if !m.frosted.Peek() {
		m.frosted.Set(true)
		m.panel.
			Material(glass.Blur{Radius: 14}).
			Draw(func(painter *ui.Painter, r ui.Rect) {
				tok := m.tokSig.Peek()
				tint := tok.BgSurface.Alpha(0.84)
				if tok.IsDark {
					tint = tok.BgElevated.Alpha(0.78)
				}
				painter.Fill(r, tint, tok.Radius.Container)
			})
		ui.Effect(func() {
			m.tokSig.Get()
			m.panel.Repaint()
		})
	}
	return m
}

// Panel returns the underlying menu popup panel ui.Element.
func (m *MenuScope) Panel() ui.Element {
	return m.panel
}
