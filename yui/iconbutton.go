package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// IconButtonEl is a compact square button for toolbar and row actions with
// unscaled anchor stability and inner spring press scaling.
type IconButtonEl struct {
	el       ui.Element
	face     ui.Element
	iconEl   ui.Element
	tok      theme.Tokens
	variant  ButtonVariant
	size     ControlSize
	disabled bool
	active   bool
}

// IconButton creates a square SVG icon button (defaults to VariantGhost).
// Passing icon == nil renders an empty button safely without panicking.
func IconButton(c *ui.Context, label string, icon *ui.SVG) *IconButtonEl {
	tok := theme.Current(c)
	el := ui.ButtonBase(c).
		Shrink(0).
		Label(label).
		Radius(tok.Radius.Control).
		FocusRing(true).
		FocusRingColor(tok.FocusRing).
		FocusRingOffset(1)

	var face, iconEl ui.Element
	el.Children(func() {
		face = ui.Row(c).
			Grow(1).
			Center().
			Radius(tok.Radius.Control).
			Transition(motion.ColorTransition())
		face.Children(func() {
			if icon != nil {
				iconEl = ui.Icon(c, icon).Shrink(0)
			}
		})
	})

	ib := &IconButtonEl{
		el:      el,
		face:    face,
		iconEl:  iconEl,
		tok:     tok,
		variant: VariantGhost,
		size:    SizeMD,
	}
	ib.sync()
	return ib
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

func (ib *IconButtonEl) sync() {
	tok := ib.tok
	dim, iconDim := iconButtonDim(ib.size)

	ib.el.Size(dim, dim).Radius(tok.Radius.Control)
	ib.face.Size(dim, dim).Radius(tok.Radius.Control)

	if ib.disabled {
		ib.el.Cursor(ui.CursorDefault)
	} else {
		ib.el.Cursor(ui.CursorPointer)
	}

	hovered := !ib.disabled && ib.el.Hovered()
	pressed := !ib.disabled && ib.el.Pressed()

	var bg, border, fg ui.Color
	var bw float32

	switch ib.variant {
	case VariantPrimary:
		bg = tok.Accent
		fg = tok.AccentText
		if pressed {
			bg = tok.AccentPressed
		} else if hovered {
			bg = tok.AccentHover
		}
	case VariantDanger:
		bg = tok.Danger
		fg = tok.DangerText
		if fg == (ui.Color{}) {
			fg = ui.Hex("#FFFFFF")
		}
		if fg == ui.Hex("#FFFFFF") {
			if pressed {
				bg = cachedMixOklab(tok.Danger, ui.Hex("#000000"), 0.22)
			} else if hovered {
				bg = cachedMixOklab(tok.Danger, ui.Hex("#000000"), 0.12)
			}
		} else {
			if pressed {
				bg = cachedMixOklab(tok.Danger, fg, 0.14)
			} else if hovered {
				bg = cachedMixOklab(tok.Danger, ui.Hex("#FFFFFF"), 0.12)
			}
		}
	case VariantSecondary:
		bg = tok.BgMuted
		fg = tok.TextPrimary
		bw = 1
		border = tok.BorderSubtle
		if ib.active {
			fg = tok.Accent
			border = tok.Accent.Alpha(0.45)
		}
		if pressed {
			bg = tok.BgPressed
			border = tok.BorderStrong
		} else if hovered {
			bg = tok.BgHover
			border = tok.BorderStrong
		}
	default: // VariantGhost
		bg = ui.Transparent
		fg = tok.TextSecondary
		if ib.active {
			bg = tok.BgMuted
			fg = tok.Accent
		}
		if pressed {
			bg = tok.BgPressed
			if !ib.active {
				fg = tok.TextPrimary
			}
		} else if hovered {
			bg = tok.BgHover
			if !ib.active {
				fg = tok.TextPrimary
			}
		}
	}

	if ib.disabled {
		fg = tok.TextDisabled
		if ib.variant == VariantGhost {
			bg = ui.Transparent
		} else {
			bg = tok.BgMuted
		}
		if bw > 0 {
			border = tok.BorderSubtle
		}
	}

	ib.face.Background(bg)
	if bw > 0 {
		ib.face.Border(bw, border)
	} else {
		ib.face.Border(0, ui.Transparent)
	}

	if ib.iconEl != (ui.Element{}) {
		ib.iconEl.Size(iconDim, iconDim).TextColor(fg)
	}

	scale := ib.el.AnimateTo("press", motion.PressScale(ib.el.Pressed(), ib.disabled), motion.Press)
	ib.face.TransformOrigin(0.5, 0.5).Transform(ui.Scaling(scale, scale))
}

// Variant changes the icon button visual hierarchy.
func (ib *IconButtonEl) Variant(v ButtonVariant) *IconButtonEl {
	ib.variant = v
	ib.sync()
	return ib
}

// Size sets the square button size preset (26 / 32 / 38 DIPs).
func (ib *IconButtonEl) Size(s ControlSize) *IconButtonEl {
	ib.size = s
	ib.sync()
	return ib
}

// Disabled disables pointer/keyboard activation and dims the icon.
func (ib *IconButtonEl) Disabled(d bool) *IconButtonEl {
	ib.disabled = d
	ib.el.Disabled(d)
	ib.sync()
	return ib
}

// Active marks the icon button as toggled on (highlighted with accent tint).
func (ib *IconButtonEl) Active(a bool) *IconButtonEl {
	ib.active = a
	ib.sync()
	return ib
}

// Clicked reports whether the button was clicked or activated with Enter/Space.
func (ib *IconButtonEl) Clicked() bool {
	if ib.disabled {
		return false
	}
	return ib.el.Clicked()
}

// Element returns the underlying unscaled anchor ui.Element.
func (ib *IconButtonEl) Element() ui.Element {
	return ib.el
}
