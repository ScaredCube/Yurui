package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// PopconfirmEl configures an anchored lightweight confirmation popover for
// destructive or sensitive inline actions.
type PopconfirmEl struct {
	open           *ui.Signal[bool]
	descFn         *ui.Signal[func() string]
	confirmText    *ui.Signal[func() string]
	cancelText     *ui.Signal[func() string]
	tone           *ui.Signal[Tone]
	iconFn         *ui.Signal[func() *ui.SVG]
	loadingFn      *ui.Signal[func() bool]
	width          *ui.Signal[float32]
	frosted        *ui.Signal[bool]
	autoClose      *ui.Signal[bool]
	swallowOutside *ui.Signal[bool]
	onConfirm      func()
	onCancel       func()
}

// Popconfirm attaches a compact confirmation popover to anchor while open is true.
// Defaults to ToneDanger with a localized Confirm/Cancel button pair, IconAlert(),
// and SwallowOutside enabled so outside dismissal presses do not leak underneath.
func Popconfirm[T ui.StringValue](anchor ui.Element, open *ui.Signal[bool], title T, place ...ui.Placement) *PopconfirmEl {
	getTitle := stringGetter(title)
	locSig := LocaleSignal()
	tokSig := theme.Signal()

	pc := &PopconfirmEl{
		open:           open,
		descFn:         ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		confirmText:    ui.NewSignalFunc(func() string { return locSig.Get().Confirm }, nil).OwnedWrite(),
		cancelText:     ui.NewSignalFunc(func() string { return locSig.Get().Cancel }, nil).OwnedWrite(),
		tone:           ui.NewSignal(ToneDanger).OwnedWrite(),
		iconFn:         ui.NewSignalFunc(func() *ui.SVG { return IconAlert() }, nil).OwnedWrite(),
		loadingFn:      ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		width:          ui.NewSignal(float32(268)).OwnedWrite(),
		frosted:        ui.NewSignal(false).OwnedWrite(),
		autoClose:      ui.NewSignal(true).OwnedWrite(),
		swallowOutside: ui.NewSignal(true).OwnedWrite(),
	}

	basePlace := ui.Placement{Side: ui.SideTop, Align: s.Center, Offset: 6, SwallowOutside: true}
	if len(place) > 0 {
		basePlace = place[0]
	}

	ui.DynamicOn(pc.swallowOutside.Get, func(swallow bool) {
		pl := basePlace
		pl.SwallowOutside = swallow
		Popover(anchor, open, func(p *PopoverScope) {
			p.Padding(12, 14)
			p.Panel().Style(s.Dynamic(func() s.Attr {
				return s.Width(pc.width.Get())
			}))
			if pc.frosted.Peek() {
				p.Frosted()
			}

			isLoading := ui.NewMemo(func() bool { return pc.loadingFn.Get()() })
			accentCol := ui.NewMemo(func() s.Color {
				accent, _, _, fg := toneColors(tokSig.Get(), pc.tone.Get())
				if pc.tone.Get() == ToneNeutral {
					return tokSig.Get().TextSecondary
				}
				if tokSig.Get().IsDark {
					return accent
				}
				return fg
			})

			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(10)).Children(func() {
					ui.Show(func() bool { return pc.iconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return pc.iconFn.Get()() }).Style(
							s.Width(16),
							s.Height(16),
							s.MarginTop(1),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								return s.TextColor(accentCol.Get())
							}),
						)
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
						ui.Text(getTitle).Style(
							s.FontWeight(600),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
							}),
						)
						ui.Show(func() bool { return pc.descFn.Get()() != "" }, func() {
							ui.Text(func() string { return pc.descFn.Get()() }).Style(
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
								}),
							)
						})
					})
				})

				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(func() {
					Button(func() string { return pc.cancelText.Get()() }).
						Size(SizeSM).
						Disabled(isLoading).
						OnClick(func() {
							if isLoading.Peek() {
								return
							}
							if pc.onCancel != nil {
								pc.onCancel()
							}
							p.Close()
						})

					confirmBtn := Button(func() string { return pc.confirmText.Get()() }).
						Size(SizeSM).
						Loading(isLoading).
						OnClick(func() {
							if isLoading.Peek() {
								return
							}
							if pc.onConfirm != nil {
								pc.onConfirm()
							}
							if pc.autoClose.Peek() && !pc.loadingFn.Peek()() {
								p.Close()
							}
						})
					ui.Effect(func() {
						if pc.tone.Get() == ToneDanger {
							confirmBtn.Variant(VariantDanger)
						} else {
							confirmBtn.Variant(VariantPrimary)
						}
					})
				})
			})
		}, pl)
	})

	return pc
}

// Description sets optional supporting copy beneath the confirmation title.
func (pc *PopconfirmEl) Description(d any) *PopconfirmEl {
	pc.descFn.Set(anyStringGetter(d))
	return pc
}

// ConfirmText overrides the confirm button label (defaults to Locale.Confirm).
func (pc *PopconfirmEl) ConfirmText(t any) *PopconfirmEl {
	pc.confirmText.Set(anyStringGetter(t))
	return pc
}

// CancelText overrides the cancel button label (defaults to Locale.Cancel).
func (pc *PopconfirmEl) CancelText(t any) *PopconfirmEl {
	pc.cancelText.Set(anyStringGetter(t))
	return pc
}

// Tone sets the semantic tone (ToneDanger uses a danger confirm button; others use primary).
func (pc *PopconfirmEl) Tone(t Tone) *PopconfirmEl {
	pc.tone.Set(t)
	return pc
}

// Icon overrides the leading status icon (pass nil to hide it).
func (pc *PopconfirmEl) Icon(icon any) *PopconfirmEl {
	pc.iconFn.Set(svgGetter(icon))
	return pc
}

// Loading binds an async busy state to the confirm action and disables cancel.
func (pc *PopconfirmEl) Loading(l any) *PopconfirmEl {
	pc.loadingFn.Set(anyBoolGetter(l))
	return pc
}

// AutoClose controls whether clicking Confirm immediately closes the popover
// (defaults to true). Set false for async flows where OnConfirm closes open when done.
func (pc *PopconfirmEl) AutoClose(auto bool) *PopconfirmEl {
	pc.autoClose.Set(auto)
	return pc
}

// SwallowOutside controls whether a press outside the popconfirm that dismisses
// it is swallowed instead of passing through to underlying controls or dialogs
// (defaults to true).
func (pc *PopconfirmEl) SwallowOutside(swallow bool) *PopconfirmEl {
	pc.swallowOutside.Set(swallow)
	return pc
}

// Width sets the popover panel width in DIPs (defaults to 268).
func (pc *PopconfirmEl) Width(w float32) *PopconfirmEl {
	pc.width.Set(w)
	return pc
}

// Frosted enables frosted glass backdrop styling on the popover panel.
func (pc *PopconfirmEl) Frosted() *PopconfirmEl {
	pc.frosted.Set(true)
	return pc
}

// OnConfirm registers the callback invoked when the user confirms the action.
func (pc *PopconfirmEl) OnConfirm(fn func()) *PopconfirmEl {
	pc.onConfirm = fn
	return pc
}

// OnCancel registers the callback invoked when the user clicks Cancel.
func (pc *PopconfirmEl) OnCancel(fn func()) *PopconfirmEl {
	pc.onCancel = fn
	return pc
}
