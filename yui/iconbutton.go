package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// IconButtonEl is a compact square button for toolbar and row actions with
// unscaled anchor stability and inner spring press scaling.
type IconButtonEl struct {
	el         ui.Element
	variant    *ui.Signal[ButtonVariant]
	size       *ui.Signal[ControlSize]
	disabledFn *ui.Signal[func() bool]
	activeFn   *ui.Signal[func() bool]
	iconFn     *ui.Signal[func() *ui.SVG]
	disabled   *ui.Memo[bool]
	clickFn    func()
}

func iconButtonDim(size ControlSize) (dim, iconDim float32) {
	switch size {
	case SizeSM:
		return 26, 14
	case SizeLG:
		return 38, 18
	default:
		return 32, 16
	}
}

func resolveIconButtonPalette(tok theme.Tokens, variant ButtonVariant, active, disabled bool) buttonPalette {
	if variant == VariantPrimary || variant == VariantDanger || disabled {
		return resolveButtonPalette(tok, variant, disabled)
	}
	var pal buttonPalette
	switch variant {
	case VariantSecondary:
		pal.bg = tok.BgMuted
		pal.fg = tok.TextPrimary
		pal.bw = 1
		pal.border = tok.BorderSubtle
		if active {
			pal.fg = tok.Accent
			pal.border = tok.Accent.Alpha(0.45)
		}
		pal.hoverBg, pal.hoverBorder, pal.hoverFg = tok.BgHover, tok.BorderStrong, pal.fg
		pal.pressBg, pal.pressBorder, pal.pressFg = tok.BgPressed, tok.BorderStrong, pal.fg
	default: // VariantGhost
		pal.bg = s.Transparent
		pal.fg = tok.TextSecondary
		pal.hoverFg, pal.pressFg = tok.TextPrimary, tok.TextPrimary
		if active {
			pal.bg = tok.BgMuted
			pal.fg = tok.Accent
			pal.hoverFg, pal.pressFg = tok.Accent, tok.Accent
		}
		pal.hoverBg = tok.BgHover
		pal.pressBg = tok.BgPressed
	}
	return pal
}

// IconButton creates a square SVG icon button (defaults to VariantGhost).
// Passing icon == nil renders an empty button safely without panicking.
func IconButton[L ui.StringValue](label L, icon any) *IconButtonEl {
	ib := &IconButtonEl{
		variant:    ui.NewSignal(VariantGhost).OwnedWrite(),
		size:       ui.NewSignal(SizeMD).OwnedWrite(),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		activeFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		iconFn:     ui.NewSignalFunc(svgGetter(icon), nil).OwnedWrite(),
	}
	tokSig := theme.Signal()
	ib.disabled = ui.NewMemo(func() bool { return ib.disabledFn.Get()() })
	palette := ui.NewMemo(func() buttonPalette {
		return resolveIconButtonPalette(tokSig.Get(), ib.variant.Get(), ib.activeFn.Get()(), ib.disabled.Get())
	})

	ib.el = ui.ButtonBase().
		Group().
		Label(label).
		FocusRing(true).
		FocusRingOffset(1).
		Disabled(ib.disabled).
		Style(s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			dim, _ := iconButtonDim(ib.size.Get())
			cur := s.CursorPointer
			if ib.disabled.Get() {
				cur = s.CursorDefault
			}
			return s.Of(s.NoShrink(true), s.Width(dim), s.Height(dim), s.Radius(tok.Radius.Control), s.Cursor(cur))
		})).
		OnClick(func() {
			if ib.clickFn != nil && !ib.disabled.Peek() {
				ib.clickFn()
			}
		}).
		Children(func() {
			ui.Row().
				Style(
					s.Grow(1),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Origin(0.5, 0.5),
					ui.Animate(&ui.Transition{
						Animation: motion.Press,
						Pose:      true,
						Colors:    true,
					}),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						dim, _ := iconButtonDim(ib.size.Get())
						pal := palette.Get()
						bc, hoverBC, pressBC := pal.border, pal.hoverBorder, pal.pressBorder
						if pal.bw == 0 {
							bc, hoverBC, pressBC = s.Transparent, s.Transparent, s.Transparent
						}
						base := s.Of(
							s.Width(dim),
							s.Height(dim),
							s.Radius(tok.Radius.Control),
							s.Background(pal.bg),
							s.BorderWidth(pal.bw),
							s.BorderColor(bc),
							s.Scale(1),
						)
						if ib.disabled.Get() {
							return base
						}
						return s.Of(
							base,
							s.GroupHover(s.Background(pal.hoverBg), s.BorderColor(hoverBC)),
							s.GroupPressed(s.Background(pal.pressBg), s.BorderColor(pressBC), s.Scale(0.97)),
						)
					}),
				).
				Children(func() {
					ui.Show(func() bool { return ib.iconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return ib.iconFn.Get()() }).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								_, iconDim := iconButtonDim(ib.size.Get())
								pal := palette.Get()
								fgAttr := s.TextColor(pal.fg)
								if ib.disabled.Get() {
									return s.Of(s.Width(iconDim), s.Height(iconDim), fgAttr)
								}
								return s.Of(
									s.Width(iconDim),
									s.Height(iconDim),
									fgAttr,
									s.GroupHover(s.TextColor(pal.hoverFg)),
									s.GroupPressed(s.TextColor(pal.pressFg)),
								)
							}),
						)
					})
				})
		})

	return ib
}

// Variant changes the icon button visual hierarchy.
func (ib *IconButtonEl) Variant(v ButtonVariant) *IconButtonEl {
	ib.variant.Set(v)
	return ib
}

// Size sets the square button size preset (26 / 32 / 38 DIPs).
func (ib *IconButtonEl) Size(sz ControlSize) *IconButtonEl {
	ib.size.Set(sz)
	return ib
}

// Disabled disables pointer/keyboard activation and dims the icon.
// Accepts bool, func() bool, or ui.Reader[bool].
func (ib *IconButtonEl) Disabled(d any) *IconButtonEl {
	ib.disabledFn.Set(anyBoolGetter(d))
	return ib
}

// Active marks the icon button as toggled on (highlighted with accent tint).
// Accepts bool, func() bool, or ui.Reader[bool].
func (ib *IconButtonEl) Active(a any) *IconButtonEl {
	ib.activeFn.Set(anyBoolGetter(a))
	return ib
}

// OnClick registers the activation callback invoked on click, Enter, or Space.
func (ib *IconButtonEl) OnClick(fn func()) *IconButtonEl {
	ib.clickFn = fn
	return ib
}

// Element returns the underlying unscaled anchor ui.Element.
func (ib *IconButtonEl) Element() ui.Element {
	return ib.el
}
