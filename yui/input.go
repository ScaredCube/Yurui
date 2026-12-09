package yui

import (
	"github.com/egoist/mygo/ui"

	"yurui/motion"
	"yurui/theme"
)

// InputEl is a fluent-builder single-line text input aligned with button and
// dropdown heights.
type InputEl struct {
	el       ui.Element
	tok      theme.Tokens
	size     ControlSize
	invalid  bool
	disabled bool
	readOnly bool
	mono     bool
}

// Input creates a single-line text input bound to *value.
func Input(c *ui.Context, value *string) *InputEl {
	tok := theme.Current(c)
	el := ui.TextInputBase(c, value).
		Radius(tok.Radius.Control).
		FocusRing(true).
		FocusRingOffset(1).
		Transition(motion.ColorTransition())

	in := &InputEl{
		el:   el,
		tok:  tok,
		size: SizeMD,
	}
	in.sync()
	return in
}

func (in *InputEl) sync() {
	tok := in.tok
	h := controlHeight(tok, in.size)
	fs := controlFontSize(tok, in.size)

	var py, px float32
	switch in.size {
	case SizeSM:
		py, px = 4, 8
	case SizeLG:
		py, px = 8, 12
	default:
		py, px = 6, 10
	}

	bg := tok.BgSurface
	fg := tok.TextPrimary
	border := tok.BorderSubtle
	ring := tok.FocusRing

	if in.disabled {
		bg = tok.BgMuted
		fg = tok.TextDisabled
	} else if in.invalid {
		border = tok.Danger
		ring = tok.Danger.Alpha(0.40)
	} else if in.el.Focused() {
		border = tok.Accent
	} else if in.el.Hovered() {
		border = tok.BorderStrong
	}

	if in.readOnly && !in.disabled {
		bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)
	}

	in.el.Height(h).
		Padding(py, px).
		FontSize(fs).
		Radius(tok.Radius.Control).
		Background(bg).
		TextColor(fg).
		PlaceholderColor(tok.TextDisabled).
		Border(1, border).
		FocusRingColor(ring)
	if in.mono {
		in.el.Font("monospace")
	}
}

// Size sets the input height and typography preset.
func (in *InputEl) Size(s ControlSize) *InputEl {
	in.size = s
	in.sync()
	return in
}

// Placeholder sets the placeholder text shown when empty.
func (in *InputEl) Placeholder(s string) *InputEl {
	in.el.Placeholder(s)
	return in
}

// Label sets the accessibility label of the input.
func (in *InputEl) Label(s string) *InputEl {
	in.el.Label(s)
	return in
}

// Password masks entered characters.
func (in *InputEl) Password() *InputEl {
	in.el.Password()
	return in
}

// Invalid marks the input with an error border and danger focus ring.
func (in *InputEl) Invalid(bad bool) *InputEl {
	in.invalid = bad
	in.sync()
	return in
}

// Disabled disables editing and dims the input surface.
func (in *InputEl) Disabled(d bool) *InputEl {
	in.disabled = d
	in.el.Disabled(d)
	in.sync()
	return in
}

// Width fixes the input width in DIPs.
func (in *InputEl) Width(w float32) *InputEl {
	in.el.Width(w)
	return in
}

// FillWidth stretches the input to fill its parent's width.
func (in *InputEl) FillWidth() *InputEl {
	in.el.FillWidth()
	return in
}

// Grow sets the flex grow factor of the input.
func (in *InputEl) Grow(f float32) *InputEl {
	in.el.Grow(f)
	return in
}

// Monospace switches the input text to a monospace font (ideal for URLs and tokens).
func (in *InputEl) Monospace() *InputEl {
	in.mono = true
	in.sync()
	return in
}

// ReadOnly makes the input non-editable while keeping text selectable and readable.
func (in *InputEl) ReadOnly(ro bool) *InputEl {
	in.readOnly = ro
	in.el.ReadOnly(ro)
	in.sync()
	return in
}

// Changed reports whether the input value changed on the current frame.
func (in *InputEl) Changed() bool {
	return in.el.Changed()
}

// Submitted reports whether Enter was pressed while the input had focus.
func (in *InputEl) Submitted() bool {
	return in.el.Submitted()
}

// Element returns the underlying ui.Element.
func (in *InputEl) Element() ui.Element {
	return in.el
}
