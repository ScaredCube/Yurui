package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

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

// InputEl is a fluent-builder single-line text input aligned with button and
// dropdown heights, with optional leading/trailing icons and text affixes.
type InputEl struct {
	box           ui.Element
	ti            *ui.TextInputElement
	size          *ui.Signal[ControlSize]
	invalidFn     *ui.Signal[func() bool]
	disabledFn    *ui.Signal[func() bool]
	readOnlyFn    *ui.Signal[func() bool]
	password      *ui.Signal[bool]
	mono          *ui.Signal[bool]
	placeholderFn *ui.Signal[func() string]
	labelFn       *ui.Signal[func() string]
	leadIconFn    *ui.Signal[func() *ui.SVG]
	trailIconFn   *ui.Signal[func() *ui.SVG]
	prefixFn      *ui.Signal[func() string]
	suffixFn      *ui.Signal[func() string]
	invalid       *ui.Memo[bool]
	disabled      *ui.Memo[bool]
	readOnly      *ui.Memo[bool]
}

// Input creates a single-line text input bound to value.
func Input(value *ui.Signal[string]) *InputEl {
	in := &InputEl{
		size:          ui.NewSignal(SizeMD).OwnedWrite(),
		invalidFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		disabledFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		readOnlyFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		password:      ui.NewSignal(false).OwnedWrite(),
		mono:          ui.NewSignal(false).OwnedWrite(),
		placeholderFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		labelFn:       ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		leadIconFn:    ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		trailIconFn:   ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		prefixFn:      ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		suffixFn:      ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	in.invalid = ui.NewMemo(func() bool { return in.invalidFn.Get()() })
	in.disabled = ui.NewMemo(func() bool { return in.disabledFn.Get()() })
	in.readOnly = ui.NewMemo(func() bool { return in.readOnlyFn.Get()() })

	tokSig := theme.Signal()
	affixFg := ui.NewMemo(func() s.Color {
		tok := tokSig.Get()
		if in.disabled.Get() {
			return tok.TextDisabled
		}
		return tok.TextSecondary
	})

	in.box = ui.Row()
	in.box.
		Disabled(in.disabled).
		Style(
			s.Align(s.Center),
			s.BorderWidth(1),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := in.size.Get()
				h := controlHeight(tok, sz)
				px, _, _ := inputAffixMetrics(sz)
				dis := in.disabled.Get()
				inv := in.invalid.Get()
				ro := in.readOnly.Get()
				foc := in.box.FocusWithin()

				bg := tok.BgSurface
				border := tok.BorderSubtle
				cur := s.CursorText

				if dis {
					bg = tok.BgMuted
					cur = s.CursorDefault
				} else if inv {
					border = tok.Danger
				} else if foc {
					border = tok.Accent
				}
				if ro && !dis {
					bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)
				}

				base := s.Of(
					s.Height(h),
					s.PaddingX(px),
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderColor(border),
					s.Cursor(cur),
				)
				if dis || inv || foc {
					return base
				}
				return s.Of(
					base,
					s.Hover(s.BorderColor(tok.BorderStrong)),
				)
			}),
		).
		OnClick(func() {
			if !in.disabled.Peek() && in.ti != nil && !in.ti.Focused() {
				in.ti.Focus()
			}
		}).
		Children(func() {
			ui.Show(func() bool { return in.leadIconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return in.leadIconFn.Get()() }).Style(
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						_, iconDim, gap := inputAffixMetrics(in.size.Get())
						return s.Of(s.Width(iconDim), s.Height(iconDim), s.MarginRight(gap), s.TextColor(affixFg.Get()))
					}),
				)
			})

			ui.Show(func() bool { return in.prefixFn.Get()() != "" }, func() {
				ui.Text(func() string { return in.prefixFn.Get()() }).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						sz := in.size.Get()
						_, _, gap := inputAffixMetrics(sz)
						font := ""
						if in.mono.Get() {
							font = "monospace"
						}
						return s.Of(s.FontSize(controlFontSize(tok, sz)), s.TextColor(affixFg.Get()), s.Font(font), s.MarginRight(gap))
					}),
				)
			})

			in.ti = ui.TextInputBase(value).
				Placeholder(func() string { return in.placeholderFn.Get()() }).
				Password(in.password).
				ReadOnly(in.readOnly)
			in.ti.
				FocusRing(false).
				Disabled(in.disabled).
				Label(func() string { return in.labelFn.Get()() }).
				Style(
					s.Grow(1),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fs := controlFontSize(tok, in.size.Get())
						fg := tok.TextPrimary
						if in.disabled.Get() {
							fg = tok.TextDisabled
						}
						font := ""
						if in.mono.Get() {
							font = "monospace"
						}
						return s.Of(
							s.FontSize(fs),
							s.TextColor(fg),
							s.PlaceholderColor(tok.TextDisabled),
							s.Font(font),
						)
					}),
				)

			ui.Show(func() bool { return in.suffixFn.Get()() != "" }, func() {
				ui.Text(func() string { return in.suffixFn.Get()() }).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						sz := in.size.Get()
						_, _, gap := inputAffixMetrics(sz)
						font := ""
						if in.mono.Get() {
							font = "monospace"
						}
						return s.Of(s.FontSize(controlFontSize(tok, sz)), s.TextColor(affixFg.Get()), s.Font(font), s.MarginLeft(gap))
					}),
				)
			})

			ui.Show(func() bool { return in.trailIconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return in.trailIconFn.Get()() }).Style(
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						_, iconDim, gap := inputAffixMetrics(in.size.Get())
						return s.Of(s.Width(iconDim), s.Height(iconDim), s.MarginLeft(gap), s.TextColor(affixFg.Get()))
					}),
				)
			})
		})

	var lastDis, lastInv bool
	in.box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if in.ti == nil || !in.ti.FocusVisible() || lastDis {
			return
		}
		tok := tokSig.Peek()
		ring := tok.FocusRing
		if lastInv {
			ring = tok.Danger.Alpha(0.40)
		}
		ringRad := tok.Radius.Control + 2
		p.Border(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, ring, 2, ringRad)
	})

	ui.Effect(func() {
		tokSig.Get()
		lastDis = in.disabled.Get()
		lastInv = in.invalid.Get()
		if in.ti != nil {
			in.ti.FocusVisible()
		}
		in.box.Repaint()
	})

	return in
}

// Icon mounts a leading SVG icon inside the input before any prefix and text.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
func (in *InputEl) Icon(icon any) *InputEl {
	in.leadIconFn.Set(svgGetter(icon))
	return in
}

// TrailingIcon mounts a trailing SVG icon inside the input after the text and any suffix.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
func (in *InputEl) TrailingIcon(icon any) *InputEl {
	in.trailIconFn.Set(svgGetter(icon))
	return in
}

// Prefix displays a muted leading text affix inside the input (such as "$" or "https://").
// Passing "" clears it.
func (in *InputEl) Prefix(text any) *InputEl {
	in.prefixFn.Set(anyStringGetter(text))
	return in
}

// Suffix displays a muted trailing text affix inside the input (such as "ms" or "px").
// Passing "" clears it.
func (in *InputEl) Suffix(text any) *InputEl {
	in.suffixFn.Set(anyStringGetter(text))
	return in
}

// Size sets the input height and typography preset.
func (in *InputEl) Size(sz ControlSize) *InputEl {
	in.size.Set(sz)
	return in
}

// Placeholder sets the placeholder text shown when empty.
// Accepts string, func() string, or ui.Reader[string].
func (in *InputEl) Placeholder(p any) *InputEl {
	in.placeholderFn.Set(anyStringGetter(p))
	return in
}

// Label sets the accessibility label of the input.
// Accepts string, func() string, or ui.Reader[string].
func (in *InputEl) Label(l any) *InputEl {
	in.labelFn.Set(anyStringGetter(l))
	return in
}

// Password masks entered characters.
func (in *InputEl) Password() *InputEl {
	in.password.Set(true)
	return in
}

// Invalid marks the input with an error border and danger focus ring.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InputEl) Invalid(bad any) *InputEl {
	in.invalidFn.Set(anyBoolGetter(bad))
	return in
}

// Disabled disables editing and dims the input surface.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InputEl) Disabled(d any) *InputEl {
	in.disabledFn.Set(anyBoolGetter(d))
	return in
}

// Focus gives keyboard focus to the underlying text input.
func (in *InputEl) Focus(options ...ui.FocusOptions) *InputEl {
	if !in.disabled.Peek() && in.ti != nil {
		in.ti.Focus(options...)
	}
	return in
}

// Focused reports whether the underlying text input currently has keyboard focus.
func (in *InputEl) Focused() bool {
	return !in.disabled.Peek() && in.ti != nil && in.ti.Focused()
}

// Width fixes the input width in DIPs.
func (in *InputEl) Width(w float32) *InputEl {
	in.box.Style(s.Width(w))
	return in
}

// FillWidth stretches the input to fill its parent's width.
func (in *InputEl) FillWidth() *InputEl {
	in.box.Style(s.Width(s.Fill))
	return in
}

// Grow sets the flex grow factor of the input.
func (in *InputEl) Grow(f float32) *InputEl {
	in.box.Style(s.Grow(f))
	return in
}

// Monospace switches the input text to a monospace font (ideal for URLs and tokens).
func (in *InputEl) Monospace() *InputEl {
	in.mono.Set(true)
	return in
}

// ReadOnly makes the input non-editable while keeping text selectable and readable.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InputEl) ReadOnly(ro any) *InputEl {
	in.readOnlyFn.Set(anyBoolGetter(ro))
	return in
}

// OnChange registers a callback invoked whenever the input text changes.
func (in *InputEl) OnChange(fn func()) *InputEl {
	if in.ti != nil {
		in.ti.OnChange(fn)
	}
	return in
}

// OnSubmit registers a callback invoked when Enter is pressed while the input has focus.
func (in *InputEl) OnSubmit(fn func()) *InputEl {
	if in.ti != nil {
		in.ti.OnSubmit(fn)
	}
	return in
}

// Element returns the underlying container ui.Element.
func (in *InputEl) Element() ui.Element {
	return in.box
}
