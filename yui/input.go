package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// InputEl is a fluent-builder single-line text input aligned with button and
// dropdown heights, with optional leading/trailing icons and text affixes.
type InputEl struct {
	c             *ui.Context
	box           ui.Element
	leadIconSlot  ui.Element
	leadIconEl    ui.Element
	prefixSlot    ui.Element
	prefixEl      ui.Element
	inputEl       ui.Element
	suffixSlot    ui.Element
	suffixEl      ui.Element
	trailIconSlot ui.Element
	trailIconEl   ui.Element
	tok           theme.Tokens
	size          ControlSize
	invalid       bool
	disabled      bool
	readOnly      bool
	mono          bool
	leadIcon      *ui.SVG
	trailIcon     *ui.SVG
	prefix        string
	suffix        string
	hasPrefix     bool
	hasSuffix     bool
}

// Input creates a single-line text input bound to *value.
func Input(c *ui.Context, value *string) *InputEl {
	tok := theme.Current(c)

	box := ui.Row(c).
		AlignItems(ui.Center).
		Radius(tok.Radius.Control).
		Cursor(ui.CursorText).
		Transition(motion.ColorTransition())

	var leadIconSlot, prefixSlot, inputEl, suffixSlot, trailIconSlot ui.Element
	box.Children(func() {
		leadIconSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
		prefixSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
		inputEl = ui.TextInputBase(c, value).
			Grow(1).
			FillHeight().
			MinWidth(0).
			FocusRing(false)
		suffixSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
		trailIconSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
	})

	in := &InputEl{
		c:             c,
		box:           box,
		leadIconSlot:  leadIconSlot,
		prefixSlot:    prefixSlot,
		inputEl:       inputEl,
		suffixSlot:    suffixSlot,
		trailIconSlot: trailIconSlot,
		tok:           tok,
		size:          SizeMD,
	}

	if box.Clicked() && !in.disabled {
		inputEl.Focus()
	}

	in.sync()
	return in
}

func inputAffixMetrics(size ControlSize) (px, iconDim, gap float32) {
	switch size {
	case SizeSM:
		return 8, 13, 6
	case SizeLG:
		return 12, 16, 8
	default:
		return 10, 14, 6
	}
}

func (in *InputEl) sync() {
	tok := in.tok
	h := controlHeight(tok, in.size)
	fs := controlFontSize(tok, in.size)
	px, iconDim, gap := inputAffixMetrics(in.size)

	in.box.Disabled(in.disabled)
	in.inputEl.Disabled(in.disabled)

	bg := tok.BgSurface
	fg := tok.TextPrimary
	affixFg := tok.TextSecondary
	border := tok.BorderSubtle
	ring := tok.FocusRing

	focused := !in.disabled && in.inputEl.Focused()
	hovered := !in.disabled && (in.box.Hovered() || in.inputEl.Hovered())

	if in.disabled {
		bg = tok.BgMuted
		fg = tok.TextDisabled
		affixFg = tok.TextDisabled
		in.box.Cursor(ui.CursorDefault)
	} else {
		in.box.Cursor(ui.CursorText)
		if in.invalid {
			border = tok.Danger
			ring = tok.Danger.Alpha(0.40)
		} else if focused {
			border = tok.Accent
		} else if hovered {
			border = tok.BorderStrong
		}
	}

	if in.readOnly && !in.disabled {
		bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)
	}

	in.box.Height(h).
		Padding(0, px).
		Radius(tok.Radius.Control).
		Background(bg).
		Border(1, border)

	focusVisible := in.inputEl.FocusVisible() && !in.disabled
	ringRad := tok.Radius.Control + 2
	if focusVisible {
		// Note: mygo v0.11 Stroke takes (rect, color, radius, width); update to Border/FocusRing when migrating to 1.0.
		in.box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, ring, ringRad, 2)
		})
	} else {
		in.box.DrawOver(nil)
	}

	in.inputEl.
		FontSize(fs).
		TextColor(fg).
		PlaceholderColor(tok.TextDisabled)
	if in.mono {
		in.inputEl.Font("monospace")
	}

	if in.leadIcon != nil && in.leadIconEl != (ui.Element{}) {
		in.leadIconEl.Size(iconDim, iconDim).Opacity(1).TextColor(affixFg)
		in.leadIconSlot.Size(iconDim, iconDim).MarginRight(gap)
	} else if in.leadIconSlot != (ui.Element{}) {
		in.leadIconSlot.Size(0, 0).MarginRight(0)
	}

	if in.hasPrefix && in.prefixEl != (ui.Element{}) {
		in.prefixEl.Opacity(1).FontSize(fs).TextColor(affixFg)
		if in.mono {
			in.prefixEl.Font("monospace")
		}
		in.prefixSlot.MarginRight(gap)
	} else if in.prefixSlot != (ui.Element{}) {
		in.prefixSlot.MarginRight(0)
	}

	if in.hasSuffix && in.suffixEl != (ui.Element{}) {
		in.suffixEl.Opacity(1).FontSize(fs).TextColor(affixFg)
		if in.mono {
			in.suffixEl.Font("monospace")
		}
		in.suffixSlot.MarginLeft(gap)
	} else if in.suffixSlot != (ui.Element{}) {
		in.suffixSlot.MarginLeft(0)
	}

	if in.trailIcon != nil && in.trailIconEl != (ui.Element{}) {
		in.trailIconEl.Size(iconDim, iconDim).Opacity(1).TextColor(affixFg)
		in.trailIconSlot.Size(iconDim, iconDim).MarginLeft(gap)
	} else if in.trailIconSlot != (ui.Element{}) {
		in.trailIconSlot.Size(0, 0).MarginLeft(0)
	}
}

// Icon mounts a leading SVG icon inside the input before any prefix and text.
// Passing nil clears it.
func (in *InputEl) Icon(icon *ui.SVG) *InputEl {
	if in.leadIconEl != (ui.Element{}) {
		in.leadIconEl.Size(0, 0).Opacity(0)
		in.leadIconEl = ui.Element{}
	}
	in.leadIcon = icon
	if icon != nil && in.leadIconSlot != (ui.Element{}) {
		in.leadIconSlot.Children(func() {
			in.leadIconEl = ui.Icon(in.c, icon).Shrink(0)
		})
	}
	in.sync()
	return in
}

// TrailingIcon mounts a trailing SVG icon inside the input after the text and any suffix.
// Passing nil clears it.
func (in *InputEl) TrailingIcon(icon *ui.SVG) *InputEl {
	if in.trailIconEl != (ui.Element{}) {
		in.trailIconEl.Size(0, 0).Opacity(0)
		in.trailIconEl = ui.Element{}
	}
	in.trailIcon = icon
	if icon != nil && in.trailIconSlot != (ui.Element{}) {
		in.trailIconSlot.Children(func() {
			in.trailIconEl = ui.Icon(in.c, icon).Shrink(0)
		})
	}
	in.sync()
	return in
}

// Prefix displays a muted leading text affix inside the input (such as "$" or "https://").
// Passing "" clears it.
func (in *InputEl) Prefix(text string) *InputEl {
	if in.prefixEl != (ui.Element{}) {
		in.prefixEl.Size(0, 0).Opacity(0)
		in.prefixEl = ui.Element{}
	}
	in.prefix = text
	in.hasPrefix = text != ""
	if in.hasPrefix && in.prefixSlot != (ui.Element{}) {
		in.prefixSlot.Children(func() {
			in.prefixEl = ui.Text(in.c, text).SingleLine().FontWeight(500)
		})
	}
	in.sync()
	return in
}

// Suffix displays a muted trailing text affix inside the input (such as "ms" or "px").
// Passing "" clears it.
func (in *InputEl) Suffix(text string) *InputEl {
	if in.suffixEl != (ui.Element{}) {
		in.suffixEl.Size(0, 0).Opacity(0)
		in.suffixEl = ui.Element{}
	}
	in.suffix = text
	in.hasSuffix = text != ""
	if in.hasSuffix && in.suffixSlot != (ui.Element{}) {
		in.suffixSlot.Children(func() {
			in.suffixEl = ui.Text(in.c, text).SingleLine().FontWeight(500)
		})
	}
	in.sync()
	return in
}

// Size sets the input height and typography preset.
func (in *InputEl) Size(s ControlSize) *InputEl {
	in.size = s
	in.sync()
	return in
}

// Placeholder sets the placeholder text shown when empty.
func (in *InputEl) Placeholder(s string) *InputEl {
	in.inputEl.Placeholder(s)
	return in
}

// Label sets the accessibility label of the input.
func (in *InputEl) Label(s string) *InputEl {
	in.inputEl.Label(s)
	return in
}

// Password masks entered characters.
func (in *InputEl) Password() *InputEl {
	in.inputEl.Password()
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
	in.sync()
	return in
}

// Focus gives keyboard focus to the underlying text input.
func (in *InputEl) Focus(options ...ui.FocusOptions) *InputEl {
	if !in.disabled {
		in.inputEl.Focus(options...)
	}
	return in
}

// Focused reports whether the underlying text input currently has keyboard focus.
func (in *InputEl) Focused() bool {
	return !in.disabled && in.inputEl.Focused()
}

// Width fixes the input width in DIPs.
func (in *InputEl) Width(w float32) *InputEl {
	in.box.Width(w)
	return in
}

// FillWidth stretches the input to fill its parent's width.
func (in *InputEl) FillWidth() *InputEl {
	in.box.FillWidth()
	return in
}

// Grow sets the flex grow factor of the input.
func (in *InputEl) Grow(f float32) *InputEl {
	in.box.Grow(f)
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
	in.inputEl.ReadOnly(ro)
	in.sync()
	return in
}

// Changed reports whether the input value changed on the current frame.
func (in *InputEl) Changed() bool {
	return in.inputEl.Changed()
}

// Submitted reports whether Enter was pressed while the input had focus.
func (in *InputEl) Submitted() bool {
	return in.inputEl.Submitted()
}

// Element returns the underlying container ui.Element.
func (in *InputEl) Element() ui.Element {
	return in.box
}
