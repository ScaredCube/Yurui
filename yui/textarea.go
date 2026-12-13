package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// TextAreaEl is a fluent-builder multi-line text input matching yui.Input tokens.
type TextAreaEl struct {
	ta            *ui.TextAreaElement
	invalidFn     *ui.Signal[func() bool]
	disabledFn    *ui.Signal[func() bool]
	readOnlyFn    *ui.Signal[func() bool]
	mono          *ui.Signal[bool]
	placeholderFn *ui.Signal[func() string]
	labelFn       *ui.Signal[func() string]
	invalid       *ui.Memo[bool]
	disabled      *ui.Memo[bool]
	readOnly      *ui.Memo[bool]
}

// TextArea creates a multi-line text input bound to value.
func TextArea(value *ui.Signal[string]) *TextAreaEl {
	ta := &TextAreaEl{
		invalidFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		disabledFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		readOnlyFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		mono:          ui.NewSignal(false).OwnedWrite(),
		placeholderFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		labelFn:       ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	ta.invalid = ui.NewMemo(func() bool { return ta.invalidFn.Get()() })
	ta.disabled = ui.NewMemo(func() bool { return ta.disabledFn.Get()() })
	ta.readOnly = ui.NewMemo(func() bool { return ta.readOnlyFn.Get()() })

	// Do NOT wrap TextAreaBase in ContainScroll: Element.OnScroll overwrites TextAreaBase's internal scroll handler.
	el := ui.TextAreaBase(value).
		Placeholder(func() string { return ta.placeholderFn.Get()() }).
		ReadOnly(ta.readOnly)
	ta.ta = el
	el.OnPressInside(clearActiveScrollOwner)
	tokSig := theme.Signal()

	ringColor := ui.NewMemo(func() s.Color {
		tok := tokSig.Get()
		if ta.invalid.Get() && !ta.disabled.Get() {
			return tok.Danger.Alpha(0.40)
		}
		return tok.FocusRing
	})

	el.FocusRing(true).
		FocusRingOffset(1).
		Disabled(ta.disabled).
		Label(func() string { return ta.labelFn.Get()() }).
		Style(
			s.MinHeight(88),
			s.Padding(8, 10),
			s.BorderWidth(1),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				dis := ta.disabled.Get()
				inv := ta.invalid.Get()
				ro := ta.readOnly.Get()

				bg := tok.BgSurface
				fg := tok.TextPrimary
				border := tok.BorderSubtle
				if dis {
					bg = tok.BgMuted
					fg = tok.TextDisabled
				} else if inv {
					border = tok.Danger
				}
				if ro && !dis {
					bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)
				}

				font := ""
				if ta.mono.Get() {
					font = "monospace"
				}

				base := s.Of(
					s.FontSize(tok.Type.Body),
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.TextColor(fg),
					s.PlaceholderColor(tok.TextDisabled),
					s.BorderColor(border),
					s.Font(font),
				)
				if dis || inv {
					return base
				}
				return s.Of(
					base,
					s.Hover(s.BorderColor(tok.BorderStrong)),
					s.Focused(s.BorderColor(tok.Accent)),
				)
			}),
		)

	ui.Effect(func() {
		el.FocusRingColor(ringColor.Get())
	})

	return ta
}

// Placeholder sets the placeholder text shown when empty.
// Accepts string, func() string, or ui.Reader[string].
func (ta *TextAreaEl) Placeholder(p any) *TextAreaEl {
	ta.placeholderFn.Set(anyStringGetter(p))
	return ta
}

// Label sets the accessibility label of the text area.
// Accepts string, func() string, or ui.Reader[string].
func (ta *TextAreaEl) Label(l any) *TextAreaEl {
	ta.labelFn.Set(anyStringGetter(l))
	return ta
}

// Invalid marks the text area with an error border and danger focus ring.
// Accepts bool, func() bool, or ui.Reader[bool].
func (ta *TextAreaEl) Invalid(bad any) *TextAreaEl {
	ta.invalidFn.Set(anyBoolGetter(bad))
	return ta
}

// Disabled disables editing and dims the surface.
// Accepts bool, func() bool, or ui.Reader[bool].
func (ta *TextAreaEl) Disabled(d any) *TextAreaEl {
	ta.disabledFn.Set(anyBoolGetter(d))
	return ta
}

// MinHeight sets the minimum height in DIPs.
func (ta *TextAreaEl) MinHeight(h float32) *TextAreaEl {
	ta.ta.Style(s.MinHeight(h))
	return ta
}

// Height fixes the height in DIPs.
func (ta *TextAreaEl) Height(h float32) *TextAreaEl {
	ta.ta.Style(s.Height(h))
	return ta
}

// Width fixes the width in DIPs.
func (ta *TextAreaEl) Width(w float32) *TextAreaEl {
	ta.ta.Style(s.Width(w))
	return ta
}

// FillWidth stretches the text area to fill its parent's width.
func (ta *TextAreaEl) FillWidth() *TextAreaEl {
	ta.ta.Style(s.Width(s.Fill))
	return ta
}

// Grow sets the flex grow factor of the text area.
func (ta *TextAreaEl) Grow(f float32) *TextAreaEl {
	ta.ta.Style(s.Grow(f))
	return ta
}

// Monospace switches the text area to a monospace font (ideal for JSON/code).
func (ta *TextAreaEl) Monospace() *TextAreaEl {
	ta.mono.Set(true)
	return ta
}

// ReadOnly makes the text area non-editable while preserving full contrast and copy/scroll.
// Accepts bool, func() bool, or ui.Reader[bool].
func (ta *TextAreaEl) ReadOnly(ro any) *TextAreaEl {
	ta.readOnlyFn.Set(anyBoolGetter(ro))
	return ta
}

// Fill stretches the text area to fill both width and height of its parent.
func (ta *TextAreaEl) Fill() *TextAreaEl {
	ta.ta.Style(s.Width(s.Fill), s.Height(s.Fill))
	return ta
}

// OnChange registers a callback invoked whenever the text area value changes.
func (ta *TextAreaEl) OnChange(fn func()) *TextAreaEl {
	ta.ta.OnChange(fn)
	return ta
}

// OnSubmit registers a callback invoked on Cmd/Ctrl+Enter.
func (ta *TextAreaEl) OnSubmit(fn func()) *TextAreaEl {
	ta.ta.OnSubmit(fn)
	return ta
}

// Element returns the underlying ui.Element.
func (ta *TextAreaEl) Element() ui.Element {
	return ta.ta.Element
}
