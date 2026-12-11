package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// TextAreaEl is a fluent-builder multi-line text input matching yui.Input tokens.
type TextAreaEl struct {
	el       ui.Element
	tok      theme.Tokens
	invalid  bool
	disabled bool
	readOnly bool
	mono     bool
}

// TextArea creates a multi-line text input bound to *value.
func TextArea(c *ui.Context, value *string) *TextAreaEl {
	tok := theme.Current(c)
	el := ContainScroll(ui.TextAreaBase(c, value).
		MinHeight(88).
		Padding(8, 10).
		FontSize(tok.Type.Body).
		Radius(tok.Radius.Control).
		FocusRing(true).
		FocusRingOffset(1).
		Transition(motion.ColorTransition()))

	ta := &TextAreaEl{
		el:  el,
		tok: tok,
	}
	ta.sync()
	return ta
}

func (ta *TextAreaEl) sync() {
	tok := ta.tok
	bg := tok.BgSurface
	fg := tok.TextPrimary
	border := tok.BorderSubtle
	ring := tok.FocusRing

	if ta.disabled {
		bg = tok.BgMuted
		fg = tok.TextDisabled
	} else if ta.invalid {
		border = tok.Danger
		ring = tok.Danger.Alpha(0.40)
	} else if ta.el.Focused() {
		border = tok.Accent
	} else if ta.el.Hovered() {
		border = tok.BorderStrong
	}

	if ta.readOnly && !ta.disabled {
		bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)
	}

	ta.el.Background(bg).
		TextColor(fg).
		PlaceholderColor(tok.TextDisabled).
		Border(1, border).
		FocusRingColor(ring)
	if ta.mono {
		ta.el.Font("monospace")
	}
}

// Placeholder sets the placeholder text shown when empty.
func (ta *TextAreaEl) Placeholder(s string) *TextAreaEl {
	ta.el.Placeholder(s)
	return ta
}

// Label sets the accessibility label of the text area.
func (ta *TextAreaEl) Label(s string) *TextAreaEl {
	ta.el.Label(s)
	return ta
}

// Invalid marks the text area with an error border and danger focus ring.
func (ta *TextAreaEl) Invalid(bad bool) *TextAreaEl {
	ta.invalid = bad
	ta.sync()
	return ta
}

// Disabled disables editing and dims the surface.
func (ta *TextAreaEl) Disabled(d bool) *TextAreaEl {
	ta.disabled = d
	ta.el.Disabled(d)
	ta.sync()
	return ta
}

// MinHeight sets the minimum height in DIPs.
func (ta *TextAreaEl) MinHeight(h float32) *TextAreaEl {
	ta.el.MinHeight(h)
	return ta
}

// Height fixes the height in DIPs.
func (ta *TextAreaEl) Height(h float32) *TextAreaEl {
	ta.el.Height(h)
	return ta
}

// Width fixes the width in DIPs.
func (ta *TextAreaEl) Width(w float32) *TextAreaEl {
	ta.el.Width(w)
	return ta
}

// FillWidth stretches the text area to fill its parent's width.
func (ta *TextAreaEl) FillWidth() *TextAreaEl {
	ta.el.FillWidth()
	return ta
}

// Grow sets the flex grow factor of the text area.
func (ta *TextAreaEl) Grow(f float32) *TextAreaEl {
	ta.el.Grow(f)
	return ta
}

// Monospace switches the text area to a monospace font (ideal for JSON/code).
func (ta *TextAreaEl) Monospace() *TextAreaEl {
	ta.mono = true
	ta.sync()
	return ta
}

// ReadOnly makes the text area non-editable while preserving full contrast and copy/scroll.
func (ta *TextAreaEl) ReadOnly(ro bool) *TextAreaEl {
	ta.readOnly = ro
	ta.el.ReadOnly(ro)
	ta.sync()
	return ta
}

// Fill stretches the text area to fill both width and height of its parent.
func (ta *TextAreaEl) Fill() *TextAreaEl {
	ta.el.Fill()
	return ta
}

// Changed reports whether the value changed on the current frame.
func (ta *TextAreaEl) Changed() bool {
	return ta.el.Changed()
}

// Element returns the underlying ui.Element.
func (ta *TextAreaEl) Element() ui.Element {
	return ta.el
}
