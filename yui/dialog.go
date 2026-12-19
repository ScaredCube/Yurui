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

// ConfirmDialogEl configures a centered modal confirmation dialog for high-impact
// or destructive actions.
type ConfirmDialogEl struct {
	open        *ui.Signal[bool]
	confirmText *ui.Signal[func() string]
	cancelText  *ui.Signal[func() string]
	tone        *ui.Signal[Tone]
	iconFn      *ui.Signal[func() *ui.SVG]
	loadingFn   *ui.Signal[func() bool]
	autoClose   *ui.Signal[bool]
	width       *ui.Signal[float32]
	onConfirm   func()
	onCancel    func()
}

// ConfirmDialog renders a centered confirmation modal with an icon, title,
// description, and Cancel/Confirm actions while open is true.
func ConfirmDialog[T, D ui.StringValue](open *ui.Signal[bool], title T, description D, onConfirm func()) *ConfirmDialogEl {
	getTitle := stringGetter(title)
	getDesc := stringGetter(description)
	locSig := LocaleSignal()
	tokSig := theme.Signal()

	cd := &ConfirmDialogEl{
		open:        open,
		confirmText: ui.NewSignalFunc(func() string { return locSig.Get().Confirm }, nil).OwnedWrite(),
		cancelText:  ui.NewSignalFunc(func() string { return locSig.Get().Cancel }, nil).OwnedWrite(),
		tone:        ui.NewSignal(ToneDanger).OwnedWrite(),
		iconFn:      ui.NewSignalFunc(func() *ui.SVG { return IconAlert() }, nil).OwnedWrite(),
		loadingFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		autoClose:   ui.NewSignal(true).OwnedWrite(),
		width:       ui.NewSignal(float32(400)).OwnedWrite(),
		onConfirm:   onConfirm,
	}

	Dialog(open, func(d *DialogScope) {
		d.panel.Style(s.Dynamic(func() s.Attr { return s.Width(cd.width.Get()) }))
		isLoading := ui.NewMemo(func() bool { return cd.loadingFn.Get()() })
		accentCol := ui.NewMemo(func() s.Color {
			accent, tintBg, _, fg := toneColors(tokSig.Get(), cd.tone.Get())
			_ = tintBg
			if cd.tone.Get() == ToneNeutral {
				return tokSig.Get().TextSecondary
			}
			if tokSig.Get().IsDark {
				return accent
			}
			return fg
		})
		badgeBg := ui.NewMemo(func() s.Color {
			_, tintBg, _, _ := toneColors(tokSig.Get(), cd.tone.Get())
			return tintBg
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
			ui.Show(func() bool { return cd.iconFn.Get()() != nil }, func() {
				ui.Row().
					Style(
						s.Width(36),
						s.Height(36),
						s.Radius(18),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Dynamic(func() s.Attr {
							return s.Background(badgeBg.Get())
						}),
					).
					Children(func() {
						ui.Icon(func() *ui.SVG { return cd.iconFn.Get()() }).Style(
							s.Width(18),
							s.Height(18),
							s.Dynamic(func() s.Attr {
								return s.TextColor(accentCol.Get())
							}),
						)
					})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Text(getTitle).Style(
					s.FontWeight(600),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Title), s.TextColor(tok.TextPrimary), displayFontAttr(tok))
					}),
				)
				ui.Show(func() bool { return getDesc() != "" }, func() {
					ui.Text(getDesc).Style(
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
						}),
					)
				})
			})
		})

		d.Footer(func() {
			Button(func() string { return cd.cancelText.Get()() }).
				Disabled(isLoading).
				OnClick(func() {
					if isLoading.Peek() {
						return
					}
					if cd.onCancel != nil {
						cd.onCancel()
					}
					d.Close()
				})
			confirmBtn := Button(func() string { return cd.confirmText.Get()() }).
				Loading(isLoading).
				OnClick(func() {
					if isLoading.Peek() {
						return
					}
					if cd.onConfirm != nil {
						cd.onConfirm()
					}
					if cd.autoClose.Peek() && !cd.loadingFn.Peek()() {
						d.Close()
					}
				})
			ui.Effect(func() {
				if cd.tone.Get() == ToneDanger {
					confirmBtn.Variant(VariantDanger)
				} else {
					confirmBtn.Variant(VariantPrimary)
				}
			})
		})
	})

	return cd
}

// ConfirmText overrides the confirm button label (defaults to Locale.Confirm).
func (cd *ConfirmDialogEl) ConfirmText(t any) *ConfirmDialogEl {
	cd.confirmText.Set(anyStringGetter(t))
	return cd
}

// CancelText overrides the cancel button label (defaults to Locale.Cancel).
func (cd *ConfirmDialogEl) CancelText(t any) *ConfirmDialogEl {
	cd.cancelText.Set(anyStringGetter(t))
	return cd
}

// Tone sets the semantic tone (ToneDanger uses a danger confirm button; others use primary).
func (cd *ConfirmDialogEl) Tone(t Tone) *ConfirmDialogEl {
	cd.tone.Set(t)
	return cd
}

// Icon overrides the leading status icon (pass nil to hide it).
func (cd *ConfirmDialogEl) Icon(icon any) *ConfirmDialogEl {
	cd.iconFn.Set(svgGetter(icon))
	return cd
}

// Loading binds an async busy state to the confirm action and disables cancel.
func (cd *ConfirmDialogEl) Loading(l any) *ConfirmDialogEl {
	cd.loadingFn.Set(anyBoolGetter(l))
	return cd
}

// AutoClose controls whether clicking Confirm automatically closes the dialog.
func (cd *ConfirmDialogEl) AutoClose(auto bool) *ConfirmDialogEl {
	cd.autoClose.Set(auto)
	return cd
}

// Width overrides the dialog panel width in DIPs (defaults to 400).
func (cd *ConfirmDialogEl) Width(w float32) *ConfirmDialogEl {
	cd.width.Set(w)
	return cd
}

// OnCancel registers the callback invoked when Cancel is clicked.
func (cd *ConfirmDialogEl) OnCancel(fn func()) *ConfirmDialogEl {
	cd.onCancel = fn
	return cd
}
