package yui

import (
	s "github.com/egoist/mygo/style"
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
	el          ui.Element
	tone        *ui.Signal[Tone]
	variant     *ui.Signal[BadgeVariant]
	size        *ui.Signal[ControlSize]
	mono        *ui.Signal[bool]
	pill        *ui.Signal[bool]
	customFg    *ui.Signal[s.Color]
	hasCustomFg *ui.Signal[bool]
	iconFn      *ui.Signal[func() *ui.SVG]
}

type tagBadgePalette struct {
	bg, border, fg s.Color
	bw             float32
}

func resolveTagBadgePalette(tok theme.Tokens, t Tone, v BadgeVariant, custom s.Color, hasCustom bool) tagBadgePalette {
	accent, _, _, fg := toneColors(tok, t)
	if hasCustom {
		accent = custom
		fg = custom
	}

	var bg, border, textCol s.Color
	var bw float32
	switch v {
	case BadgeSolid:
		bg = accent
		switch {
		case !hasCustom && t == ToneNeutral:
			bg = tok.TextPrimary
			textCol = tok.BgCanvas
		case !hasCustom && t == ToneAccent:
			textCol = tok.AccentText
		case !hasCustom && t == ToneDanger:
			textCol = tok.DangerText
		case !hasCustom && t == ToneWarning:
			textCol = s.Hex("#1C1917")
		default:
			textCol = s.Hex("#FFFFFF")
		}
	case BadgeOutline:
		bg = s.Transparent
		bw = 1
		if !hasCustom && t == ToneNeutral {
			border = tok.BorderSubtle
			textCol = tok.TextSecondary
		} else {
			border = accent.Alpha(0.32)
			textCol = fg
		}
	default: // BadgeSoft
		if !hasCustom && t == ToneNeutral {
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
	return tagBadgePalette{bg: bg, border: border, fg: textCol, bw: bw}
}

// Badge creates a compact rounded-rectangle status or metric tag.
func Badge[V ui.StringValue](text V) *BadgeEl {
	b := &BadgeEl{
		tone:        ui.NewSignal(ToneNeutral).OwnedWrite(),
		variant:     ui.NewSignal(BadgeSoft).OwnedWrite(),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		mono:        ui.NewSignal(false).OwnedWrite(),
		pill:        ui.NewSignal(false).OwnedWrite(),
		customFg:    ui.NewSignal(s.Color{}).OwnedWrite(),
		hasCustomFg: ui.NewSignal(false).OwnedWrite(),
		iconFn:      ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
	}
	tokSig := theme.Signal()

	palette := ui.NewMemo(func() tagBadgePalette {
		return resolveTagBadgePalette(tokSig.Get(), b.tone.Get(), b.variant.Get(), b.customFg.Get(), b.hasCustomFg.Get())
	})

	badgeMetrics := func(sz ControlSize) (h, px, fs, iconDim, iconGap float32) {
		switch sz {
		case SizeSM:
			return 20, 6, 10.5, 11, 3.5
		case SizeLG:
			return 26, 9, 12.5, 13, 5
		default:
			return 22, 7, 11.5, 12, 4
		}
	}

	b.el = ui.Row().
		Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				h, px, _, _, _ := badgeMetrics(b.size.Get())
				rad := float32(5)
				if b.pill.Get() {
					rad = h / 2
				}
				pal := palette.Get()
				bc := pal.border
				if pal.bw == 0 {
					bc = s.Transparent
				}
				return s.Of(
					s.Height(h),
					s.PaddingX(px),
					s.Radius(rad),
					s.Background(pal.bg),
					s.BorderWidth(pal.bw),
					s.BorderColor(bc),
				)
			}),
		).
		Children(func() {
			ui.Show(func() bool { return b.iconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return b.iconFn.Get()() }).Style(
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						_, _, _, iconDim, iconGap := badgeMetrics(b.size.Get())
						pal := palette.Get()
						return s.Of(
							s.Width(iconDim),
							s.Height(iconDim),
							s.MarginRight(iconGap),
							s.TextColor(pal.fg),
						)
					}),
				)
			})
			ui.Text(text).Style(
				s.SingleLine(true),
				s.FontWeight(600),
				s.Dynamic(func() s.Attr {
					_, _, fs, _, _ := badgeMetrics(b.size.Get())
					pal := palette.Get()
					tok := tokSig.Get()
					font := ""
					if b.mono.Get() {
						font = tok.MonoFont()
					}
					return s.Of(s.FontSize(fs), s.TextColor(pal.fg), s.Font(font))
				}),
			)
		})

	return b
}

// Icon mounts a leading SVG icon before the badge text.
// Accepts *ui.SVG, func() *ui.SVG, or any ui.Reader[*ui.SVG] (nil clears).
func (b *BadgeEl) Icon(icon any) *BadgeEl {
	b.iconFn.Set(svgGetter(icon))
	return b
}

// Tone sets the semantic color tone of the badge.
func (b *BadgeEl) Tone(t Tone) *BadgeEl {
	b.tone.Set(t)
	return b
}

// Variant selects soft, solid, or outline styling.
func (b *BadgeEl) Variant(v BadgeVariant) *BadgeEl {
	b.variant.Set(v)
	return b
}

// Size sets the badge height and typography preset.
func (b *BadgeEl) Size(sz ControlSize) *BadgeEl {
	b.size.Set(sz)
	return b
}

// Mono renders the badge text in a monospace font (ideal for status codes and timings).
func (b *BadgeEl) Mono() *BadgeEl {
	b.mono.Set(true)
	return b
}

// Pill switches the badge corner radius to a full pill shape.
func (b *BadgeEl) Pill() *BadgeEl {
	b.pill.Set(true)
	return b
}

// Color overrides the semantic accent and text color with a custom color.
func (b *BadgeEl) Color(c s.Color) *BadgeEl {
	b.customFg.Set(c)
	b.hasCustomFg.Set(c.IsSet())
	return b
}

// Element returns the underlying ui.Element.
func (b *BadgeEl) Element() ui.Element {
	return b.el
}
