package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// DialogScope exposes structured header/body/footer builders inside an open Dialog.
type DialogScope struct {
	c     *ui.Context
	panel ui.Element
	tok   theme.Tokens
	open  *bool
}

// Dialog renders a centered modal dialog over a dimmed scrim while *open is true.
// Clicking outside the panel or pressing Escape closes the dialog automatically.
func Dialog(c *ui.Context, open *bool, fn func(d *DialogScope)) ui.Element {
	tok := theme.Current(c)
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		scrim := ui.RGBA(0, 0, 0, 0.34)
		if tok.IsDark {
			scrim = ui.RGBA(0, 0, 0, 0.54)
		}
		backdrop.Background(scrim).
			Padding(24).
			Transition(motion.DialogBackdropTransition())

		panel.Width(440).
			MaxWidthPercent(92).
			Background(tok.BgElevated).
			Border(1, tok.BorderSubtle).
			Radius(12).
			Padding(20).
			Gap(16).
			Shadow(0, 16, 40, 0, tok.ShadowOverlay).
			Transition(motion.DialogPanelTransition())

		if fn != nil {
			fn(&DialogScope{
				c:     c,
				panel: panel,
				tok:   tok,
				open:  open,
			})
		}
	})
}

// Width overrides the dialog panel width in DIPs.
func (d *DialogScope) Width(w float32) *DialogScope {
	d.panel.Width(w)
	return d
}

// Close closes the dialog by setting *open = false.
func (d *DialogScope) Close() {
	if d.open != nil {
		*d.open = false
	}
}

// Header renders the dialog title, optional description, and a close button.
func (d *DialogScope) Header(title, description string) {
	tok := d.tok
	c := d.c
	ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Start).Gap(tok.Space.MD).Children(func() {
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			if title != "" {
				ui.Text(c, title).
					FontSize(tok.Type.Title).
					FontWeight(600).
					TextColor(tok.TextPrimary)
			}
			if description != "" {
				ui.Text(c, description).
					FontSize(tok.Type.Caption).
					TextColor(tok.TextSecondary)
			}
		})

		if IconButton(c, "Close dialog", IconClose()).Size(SizeSM).Clicked() {
			d.Close()
		}
	})
}

// Body builds the main vertical content area of the dialog.
func (d *DialogScope) Body(fn func()) {
	if fn == nil {
		return
	}
	ui.Column(d.c).FillWidth().Gap(d.tok.Space.MD).Children(fn)
}

// Footer builds the right-aligned action button row at the bottom of the dialog.
func (d *DialogScope) Footer(fn func()) {
	if fn == nil {
		return
	}
	ui.Row(d.c).
		FillWidth().
		Justify(ui.End).
		AlignItems(ui.Center).
		Gap(d.tok.Space.SM).
		Children(fn)
}
