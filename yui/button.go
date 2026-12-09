package yui

import (
	"time"

	"github.com/egoist/mygo/ui"

	"yurui/motion"
	"yurui/theme"
)

// ButtonVariant selects the visual hierarchy of a button.
type ButtonVariant uint8

const (
	// VariantSecondary is the default bordered neutral button.
	VariantSecondary ButtonVariant = iota
	// VariantPrimary is the high-emphasis accent button.
	VariantPrimary
	// VariantGhost is a borderless subtle action button.
	VariantGhost
	// VariantDanger is a destructive action button.
	VariantDanger
)

// ButtonEl is a custom fluent-builder button with spring press scaling.
type ButtonEl struct {
	el       ui.Element
	face     ui.Element
	spinEl   ui.Element
	textEl   ui.Element
	tok      theme.Tokens
	variant  ButtonVariant
	size     ControlSize
	disabled bool
	loading  bool
}

// Button creates a secondary button with tactile 0.97 press scaling.
func Button(c *ui.Context, label string) *ButtonEl {
	return newButton(c, label, VariantSecondary)
}

// PrimaryButton creates a primary accent button.
func PrimaryButton(c *ui.Context, label string) *ButtonEl {
	return newButton(c, label, VariantPrimary)
}

// GhostButton creates a low-noise ghost button.
func GhostButton(c *ui.Context, label string) *ButtonEl {
	return newButton(c, label, VariantGhost)
}

// DangerButton creates a destructive action button.
func DangerButton(c *ui.Context, label string) *ButtonEl {
	return newButton(c, label, VariantDanger)
}

func newButton(c *ui.Context, label string, variant ButtonVariant) *ButtonEl {
	tok := theme.Current(c)
	el := ui.ButtonBase(c).
		Radius(tok.Radius.Control).
		FocusRing(true).
		FocusRingColor(tok.FocusRing).
		FocusRingOffset(1)

	var face, spinEl, textEl ui.Element
	el.Children(func() {
		face = ui.Row(c).
			Grow(1).
			Center().
			Radius(tok.Radius.Control).
			Transition(motion.ColorTransition())
		face.Children(func() {
			spinEl = ui.Box(c).Shrink(0)
			textEl = ui.Text(c, label).SingleLine().FontWeight(500)
		})
	})

	b := &ButtonEl{
		el:      el,
		face:    face,
		spinEl:  spinEl,
		textEl:  textEl,
		tok:     tok,
		variant: variant,
		size:    SizeMD,
	}
	b.sync()
	return b
}

func (b *ButtonEl) sync() {
	tok := b.tok
	h := controlHeight(tok, b.size)
	px := controlPaddingX(b.size)
	fs := controlFontSize(tok, b.size)

	b.el.Height(h).Radius(tok.Radius.Control)
	b.face.Height(h).PaddingX(px).Radius(tok.Radius.Control)
	if b.textEl != (ui.Element{}) {
		b.textEl.FontSize(fs)
	}

	inactive := b.disabled || b.loading
	if inactive {
		b.el.Cursor(ui.CursorDefault)
	} else {
		b.el.Cursor(ui.CursorPointer)
	}

	var bg, border, fg ui.Color
	var bw float32

	hovered := !inactive && b.el.Hovered()
	pressed := !inactive && b.el.Pressed()

	switch b.variant {
	case VariantPrimary:
		bg = tok.Accent
		fg = tok.AccentText
		if pressed {
			bg = tok.AccentPressed
		} else if hovered {
			bg = tok.AccentHover
		}
	case VariantGhost:
		bg = ui.Transparent
		fg = tok.TextSecondary
		if pressed {
			bg = tok.BgPressed
			fg = tok.TextPrimary
		} else if hovered {
			bg = tok.BgHover
			fg = tok.TextPrimary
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
	default: // VariantSecondary
		bg = tok.BgMuted
		fg = tok.TextPrimary
		bw = 1
		border = tok.BorderSubtle
		if pressed {
			bg = tok.BgPressed
			border = tok.BorderStrong
		} else if hovered {
			bg = tok.BgHover
			border = tok.BorderStrong
		}
	}

	if b.disabled {
		fg = tok.TextDisabled
		switch b.variant {
		case VariantGhost:
			bg = ui.Transparent
		default:
			bg = tok.BgMuted
		}
		if bw > 0 {
			border = tok.BorderSubtle
		}
	}

	b.face.Background(bg)
	if bw > 0 {
		b.face.Border(bw, border)
	} else {
		b.face.Border(0, ui.Transparent)
	}
	if b.textEl != (ui.Element{}) {
		b.textEl.TextColor(fg)
	}

	if b.loading && !b.disabled && b.spinEl != (ui.Element{}) {
		b.face.Gap(8)
		spinD := float32(14)
		if b.size == SizeSM {
			spinD = 12
		}
		t := b.spinEl.Loop("spin", 1400*time.Millisecond, ui.Linear)
		startDeg, spanDeg := motion.SpinnerArc(t)
		spinColor := fg
		b.spinEl.Size(spinD, spinD).Opacity(1).Draw(func(p *ui.Painter, r ui.Rect) {
			paintSpinnerArc(p, r, startDeg, spanDeg, 1.8, spinColor)
		})
	} else {
		b.face.Gap(0)
		if b.spinEl != (ui.Element{}) {
			b.spinEl.Size(0, 0).Opacity(0).Draw(nil)
		}
	}

	scale := b.el.AnimateTo("press", motion.PressScale(b.el.Pressed(), inactive), motion.Press)
	b.face.TransformOrigin(0.5, 0.5).Scale(scale, scale)
}

// Variant changes the button visual variant.
func (b *ButtonEl) Variant(v ButtonVariant) *ButtonEl {
	b.variant = v
	b.sync()
	return b
}

// Size sets the button height and typography preset.
func (b *ButtonEl) Size(s ControlSize) *ButtonEl {
	b.size = s
	b.sync()
	return b
}

// Disabled disables pointer/keyboard activation and dims the button cleanly.
func (b *ButtonEl) Disabled(d bool) *ButtonEl {
	b.disabled = d
	b.el.Disabled(b.disabled || b.loading)
	b.sync()
	return b
}

// Loading displays an inline spinner and locks activation without dimming.
func (b *ButtonEl) Loading(l bool) *ButtonEl {
	b.loading = l
	b.el.Disabled(b.disabled || b.loading)
	b.sync()
	return b
}

// Width fixes the button width in DIPs.
func (b *ButtonEl) Width(w float32) *ButtonEl {
	b.el.Width(w)
	return b
}

// FillWidth stretches the button to fill its parent's width.
func (b *ButtonEl) FillWidth() *ButtonEl {
	b.el.FillWidth()
	return b
}

// Clicked reports whether the button was clicked or activated with Enter/Space.
func (b *ButtonEl) Clicked() bool {
	if b.disabled || b.loading {
		return false
	}
	return b.el.Clicked()
}

// Element returns the underlying ui.Element.
func (b *ButtonEl) Element() ui.Element {
	return b.el
}
