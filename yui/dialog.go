package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// DialogScope exposes structured header/body/footer builders inside an open Dialog.
type DialogScope struct {
	panel  ui.Element
	open   *ui.Signal[bool]
	tokSig ui.Reader[theme.Tokens]
}

// Dialog renders a centered modal dialog over a dimmed scrim while open is true.
// Clicking outside the panel or pressing Escape closes the dialog automatically.
func Dialog(open *ui.Signal[bool], fn func(d *DialogScope)) {
	tokSig := theme.Signal()
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Padding(24),
			motion.DialogBackdropTransition(),
			s.Dynamic(func() s.Attr {
				scrim := s.RGBA(0, 0, 0, 0.34)
				if tokSig.Get().IsDark {
					scrim = s.RGBA(0, 0, 0, 0.54)
				}
				return s.Background(scrim)
			}),
		)

		panel.Style(
			s.Width(440),
			s.MaxWidth(s.Percent(92)),
			s.Radius(12),
			s.Padding(20),
			s.Gap(16),
			s.BorderWidth(1),
			s.Overflow(s.Clip),
			motion.DialogPanelTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				return s.Of(
					s.Background(tok.BgElevated),
					s.BorderColor(tok.BorderSubtle),
					s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: tok.ShadowOverlay}),
				)
			}),
		)

		if fn != nil {
			fn(&DialogScope{
				panel:  panel,
				open:   open,
				tokSig: tokSig,
			})
		}
	})
}

// Width overrides the dialog panel width in DIPs.
func (d *DialogScope) Width(w float32) *DialogScope {
	d.panel.Style(s.Width(w))
	return d
}

// Panel returns the underlying dialog panel ui.Element.
func (d *DialogScope) Panel() ui.Element {
	return d.panel
}

// Close closes the dialog by setting open to false.
func (d *DialogScope) Close() {
	if d.open != nil {
		d.open.Set(false)
	}
}

// Header renders the dialog title, optional description, and a close button.
func (d *DialogScope) Header(title, description string) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Justify(s.SpaceBetween),
		s.Align(s.Start),
		s.Dynamic(func() s.Attr { return s.Gap(d.tokSig.Get().Space.MD) }),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
			if title != "" {
				ui.Text(title).Style(
					s.FontWeight(600),
					s.Dynamic(func() s.Attr {
						tok := d.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Title), s.TextColor(tok.TextPrimary), displayFontAttr(tok))
					}),
				)
			}
			if description != "" {
				ui.Text(description).Style(
					s.Dynamic(func() s.Attr {
						tok := d.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			}
		})

		locSig := LocaleSignal()
		IconButton(func() string { return locSig.Get().CloseDialog }, IconClose()).Size(SizeSM).OnClick(d.Close)
	})
}

// Body builds the main vertical content area of the dialog.
func (d *DialogScope) Body(fn func()) {
	if fn == nil {
		return
	}
	ui.Column().Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(2, 0),
		s.Overflow(s.ClipY),
		s.Dynamic(func() s.Attr { return s.Gap(d.tokSig.Get().Space.MD) }),
	).Children(fn)
}

// Footer builds the right-aligned action button row at the bottom of the dialog.
func (d *DialogScope) Footer(fn func()) {
	if fn == nil {
		return
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Justify(s.End),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr { return s.Gap(d.tokSig.Get().Space.SM) }),
	).Children(fn)
}
