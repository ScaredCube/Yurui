package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// BadgeVariant selects the visual weight of a Badge.
type BadgeVariant uint8

const (
	// BadgeSoft uses a clean tinted surface without a heavy border.
	BadgeSoft BadgeVariant = iota
	// BadgeSolid uses a saturated accent fill with contrasting foreground text.
	BadgeSolid
	// BadgeOutline uses a transparent surface with a subtle semantic border.
	BadgeOutline
)

// BadgeEl is a compact status, method, or metric tag aligned with Warm & Quiet tokens.
type BadgeEl struct {
	c           *ui.Context
	el          ui.Element
	iconSlot    ui.Element
	iconEl      ui.Element
	textEl      ui.Element
	tok         theme.Tokens
	tone        Tone
	variant     BadgeVariant
	size        ControlSize
	mono        bool
	pill        bool
	customFg    ui.Color
	hasCustomFg bool
	icon        *ui.SVG
}

// Badge creates a compact rounded-rectangle status or metric tag.
func Badge(c *ui.Context, text string) *BadgeEl {
	tok := theme.Current(c)
	el := ui.Row(c).Shrink(0).Center()
	var iconSlot, textEl ui.Element
	el.Children(func() {
		iconSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
		textEl = ui.Text(c, text).SingleLine().FontWeight(600)
	})

	b := &BadgeEl{
		c:        c,
		el:       el,
		iconSlot: iconSlot,
		textEl:   textEl,
		tok:      tok,
		tone:     ToneNeutral,
		variant:  BadgeSoft,
		size:     SizeMD,
	}
	b.sync()
	return b
}

func (b *BadgeEl) sync() {
	tok := b.tok
	var h, px, fs, iconDim, iconGap float32
	switch b.size {
	case SizeSM:
		h, px, fs, iconDim, iconGap = 20, 6, 10.5, 11, 3.5
	case SizeLG:
		h, px, fs, iconDim, iconGap = 26, 9, 12.5, 13, 5
	default:
		h, px, fs, iconDim, iconGap = 22, 7, 11.5, 12, 4
	}

	rad := float32(5)
	if b.pill {
		rad = h / 2
	}

	accent, _, _, fg := toneColors(tok, b.tone)
	if b.hasCustomFg {
		accent = b.customFg
		fg = b.customFg
	}

	var bg, border, textCol ui.Color
	var bw float32

	switch b.variant {
	case BadgeSolid:
		bg = accent
		switch {
		case !b.hasCustomFg && b.tone == ToneNeutral:
			bg = tok.TextPrimary
			textCol = tok.BgCanvas
		case !b.hasCustomFg && b.tone == ToneAccent:
			textCol = tok.AccentText
		case !b.hasCustomFg && b.tone == ToneDanger:
			textCol = tok.DangerText
		case !b.hasCustomFg && b.tone == ToneWarning:
			textCol = ui.Hex("#1C1917")
		default:
			textCol = ui.Hex("#FFFFFF")
		}
	case BadgeOutline:
		bg = ui.Transparent
		bw = 1
		if !b.hasCustomFg && b.tone == ToneNeutral {
			border = tok.BorderSubtle
			textCol = tok.TextSecondary
		} else {
			border = accent.Alpha(0.32)
			textCol = fg
		}
	default: // BadgeSoft
		if !b.hasCustomFg && b.tone == ToneNeutral {
			bg = tok.BgMuted
			textCol = tok.TextSecondary
		} else {
			mixRatio := float32(0.88)
			if tok.IsDark {
				mixRatio = 0.82
			}
			bg = cachedMixOklab(accent, tok.BgSurface, mixRatio)
			textCol = fg
		}
	}

	b.el.Height(h).PaddingX(px).Radius(rad).Background(bg)
	if bw > 0 {
		b.el.Border(bw, border)
	} else {
		b.el.Border(0, ui.Transparent)
	}

	if b.icon != nil && b.iconEl != (ui.Element{}) {
		b.iconEl.Size(iconDim, iconDim).TextColor(textCol)
		if b.iconSlot != (ui.Element{}) {
			b.iconSlot.Size(iconDim, iconDim).MarginRight(iconGap)
		}
	} else if b.iconSlot != (ui.Element{}) {
		b.iconSlot.Size(0, 0).MarginRight(0)
	}

	if b.textEl != (ui.Element{}) {
		b.textEl.FontSize(fs).TextColor(textCol)
		if b.mono {
			b.textEl.Font("monospace")
		}
	}
}

// Icon mounts a leading SVG icon before the badge text. Passing nil clears it.
func (b *BadgeEl) Icon(icon *ui.SVG) *BadgeEl {
	if b.iconEl != (ui.Element{}) {
		b.iconEl.Size(0, 0).Opacity(0)
		b.iconEl = ui.Element{}
	}
	b.icon = icon
	if icon != nil && b.iconSlot != (ui.Element{}) {
		b.iconSlot.Children(func() {
			b.iconEl = ui.Icon(b.c, icon).Shrink(0)
		})
	}
	b.sync()
	return b
}

// Tone sets the semantic color tone of the badge.
func (b *BadgeEl) Tone(t Tone) *BadgeEl {
	b.tone = t
	b.sync()
	return b
}

// Variant selects soft, solid, or outline styling.
func (b *BadgeEl) Variant(v BadgeVariant) *BadgeEl {
	b.variant = v
	b.sync()
	return b
}

// Size sets the badge height and typography preset.
func (b *BadgeEl) Size(s ControlSize) *BadgeEl {
	b.size = s
	b.sync()
	return b
}

// Mono renders the badge text in a monospace font (ideal for status codes and timings).
func (b *BadgeEl) Mono() *BadgeEl {
	b.mono = true
	b.sync()
	return b
}

// Pill switches the badge corner radius to a full pill shape.
func (b *BadgeEl) Pill() *BadgeEl {
	b.pill = true
	b.sync()
	return b
}

// Color overrides the semantic accent and text color with a custom color.
func (b *BadgeEl) Color(c ui.Color) *BadgeEl {
	b.customFg = c
	b.hasCustomFg = true
	b.sync()
	return b
}

// Element returns the underlying ui.Element.
func (b *BadgeEl) Element() ui.Element {
	return b.el
}
