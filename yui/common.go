// Package yui implements the Warm & Quiet opaque native UI components on top
// of github.com/egoist/mygo/ui headless primitives.
package yui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

type mixOklabKey struct {
	a, b  ui.Color
	tBits uint32
}

type mixOklabEntry struct {
	key mixOklabKey
	val ui.Color
	set bool
}

var mixOklabCache [256]mixOklabEntry

// cachedMixOklab memoizes expensive Oklab color mixing (which uses transcendental
// math.Pow/Cbrt) across repeated per-frame widget builds.
func cachedMixOklab(a, b ui.Color, t float32) ui.Color {
	tBits := math.Float32bits(t)
	k := mixOklabKey{a: a, b: b, tBits: tBits}
	h := (uint32(a.R)*31 ^ uint32(a.G)*17 ^ uint32(a.B)*13 ^ uint32(a.A)*7) ^
		(uint32(b.R)*37 ^ uint32(b.G)*23 ^ uint32(b.B)*19 ^ uint32(b.A)*11) ^
		(tBits >> 16) ^ tBits
	slot := &mixOklabCache[h&255]
	if slot.set && slot.key == k {
		return slot.val
	}
	v := a.MixOklab(b, t)
	slot.key = k
	slot.val = v
	slot.set = true
	return v
}

// ControlSize selects one of the three aligned desktop control height presets.
type ControlSize uint8

const (
	// SizeMD is the default 32px desktop control height.
	SizeMD ControlSize = iota
	// SizeSM is the compact 28px control height.
	SizeSM
	// SizeLG is the roomy 38px control height.
	SizeLG
)

// Tone selects a semantic visual tone for Alerts and Toasts.
type Tone uint8

const (
	ToneNeutral Tone = iota
	ToneAccent
	ToneSuccess
	ToneWarning
	ToneDanger
)

func controlHeight(tok theme.Tokens, size ControlSize) float32 {
	switch size {
	case SizeSM:
		return tok.Height.SM
	case SizeLG:
		return tok.Height.LG
	default:
		return tok.Height.MD
	}
}

func controlFontSize(tok theme.Tokens, size ControlSize) float32 {
	switch size {
	case SizeSM:
		return tok.Type.Caption
	case SizeLG:
		return tok.Type.Body + 1
	default:
		return tok.Type.Body
	}
}

func controlPaddingX(size ControlSize) float32 {
	switch size {
	case SizeSM:
		return 10
	case SizeLG:
		return 18
	default:
		return 14
	}
}

func toneColors(tok theme.Tokens, tone Tone) (accent, tintBg, border, fg ui.Color) {
	switch tone {
	case ToneAccent:
		accent = tok.Accent
	case ToneSuccess:
		accent = tok.Success
	case ToneWarning:
		accent = tok.Warning
	case ToneDanger:
		accent = tok.Danger
	default: // ToneNeutral
		return tok.TextSecondary, tok.BgMuted, tok.BorderSubtle, tok.TextPrimary
	}

	mixRatio := float32(0.90)
	borderAlpha := float32(0.14)
	if tok.IsDark {
		mixRatio = 0.86
		borderAlpha = 0.18
	}
	tintBg = cachedMixOklab(accent, tok.BgSurface, mixRatio)
	border = accent.Alpha(borderAlpha)
	fg = accent
	if !tok.IsDark && (tone == ToneWarning || tone == ToneSuccess) {
		fg = cachedMixOklab(accent, tok.TextPrimary, 0.25)
	}
	return accent, tintBg, border, fg
}

// Field wraps a form control with an optional caption label above and helper
// or validation error message below.
func Field(c *ui.Context, label, helper string, isError bool, content func()) ui.Element {
	tok := theme.Current(c)
	return ui.Column(c).Gap(tok.Space.XS).Children(func() {
		if label != "" {
			ui.Text(c, label).
				FontSize(tok.Type.Caption).
				FontWeight(500).
				TextColor(tok.TextSecondary).
				SingleLine()
		}
		if content != nil {
			content()
		}
		if helper != "" {
			fg := tok.TextSecondary
			if isError {
				fg = tok.Danger
			}
			ui.Text(c, helper).
				FontSize(tok.Type.Caption).
				TextColor(fg)
		}
	})
}
