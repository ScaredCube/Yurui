package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// AlertEl is a 100% opaque inline feedback banner with a semantic accent bar
// and optional leading icon.
type AlertEl struct {
	el        ui.Element
	actionBox ui.Element
	tone      *ui.Signal[Tone]
	iconFn    *ui.Signal[func() *ui.SVG]
}

// Alert creates an opaque inline alert banner with title and optional description.
func Alert[T, D ui.StringValue](title T, description D) *AlertEl {
	getTitle := stringGetter(title)
	getDesc := stringGetter(description)

	a := &AlertEl{
		tone:   ui.NewSignal(ToneAccent).OwnedWrite(),
		iconFn: ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
	}
	tokSig := theme.Signal()

	type alertPalette struct {
		accent, tintBg, border, fg s.Color
	}
	palette := ui.NewMemo(func() alertPalette {
		accent, tintBg, border, fg := toneColors(tokSig.Get(), a.tone.Get())
		return alertPalette{accent: accent, tintBg: tintBg, border: border, fg: fg}
	})

	a.el = ui.Row().
		Style(
			s.Padding(12, 14),
			s.Gap(12),
			s.Radius(8),
			s.Align(s.Center),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				pal := palette.Get()
				return s.Of(s.Background(pal.tintBg), s.BorderColor(pal.border))
			}),
		).
		Children(func() {
			ui.Box().Style(
				s.Width(3),
				s.AlignSelf(s.Stretch),
				s.Radius(1.5),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					return s.Background(palette.Get().accent)
				}),
			)
			ui.Row().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
				ui.Show(func() bool { return a.iconFn.Get()() != nil }, func() {
					ui.Icon(func() *ui.SVG { return a.iconFn.Get()() }).Style(
						s.Width(16),
						s.Height(16),
						s.MarginRight(10),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							return s.TextColor(palette.Get().fg)
						}),
					)
				})
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					ui.Show(func() bool { return getTitle() != "" }, func() {
						ui.Text(getTitle).Style(
							s.FontWeight(600),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
							}),
						)
					})
					ui.Show(func() bool { return getDesc() != "" }, func() {
						ui.Text(getDesc).Style(
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
				})
			})
			a.actionBox = ui.Row().Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					return s.Gap(tokSig.Get().Space.SM)
				}),
			)
		})

	return a
}

// Icon mounts a leading SVG icon tinted with the alert's semantic tone.
// Accepts *ui.SVG, func() *ui.SVG, or any ui.Reader[*ui.SVG] (nil clears).
func (a *AlertEl) Icon(icon any) *AlertEl {
	a.iconFn.Set(svgGetter(icon))
	return a
}

// Tone sets the semantic tone of the alert banner.
func (a *AlertEl) Tone(t Tone) *AlertEl {
	a.tone.Set(t)
	return a
}

// FillWidth stretches the alert banner across its parent's width.
func (a *AlertEl) FillWidth() *AlertEl {
	a.el.Style(s.Width(s.Fill))
	return a
}

// Action appends trailing action content (such as a compact Button) to the alert.
func (a *AlertEl) Action(fn func()) *AlertEl {
	if fn != nil && a.actionBox.Valid() {
		a.actionBox.Children(fn)
	}
	return a
}

// Element returns the underlying ui.Element.
func (a *AlertEl) Element() ui.Element {
	return a.el
}
