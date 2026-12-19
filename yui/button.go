package yui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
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

// ButtonEl is a custom fluent-builder button with spring press scaling and
// optional leading/trailing SVG icons.
type ButtonEl struct {
	el          ui.Element
	variant     *ui.Signal[ButtonVariant]
	size        *ui.Signal[ControlSize]
	disabledFn  *ui.Signal[func() bool]
	loadingFn   *ui.Signal[func() bool]
	activeFn    *ui.Signal[func() bool]
	leadIconFn  *ui.Signal[func() *ui.SVG]
	trailIconFn *ui.Signal[func() *ui.SVG]
	inactive    *ui.Memo[bool]
	clickFn     func()
}

// Button creates a secondary button with tactile 0.97 press scaling.
func Button[V ui.StringValue](label V) *ButtonEl {
	return newButton(label, VariantSecondary)
}

// PrimaryButton creates a primary accent button.
func PrimaryButton[V ui.StringValue](label V) *ButtonEl {
	return newButton(label, VariantPrimary)
}

// GhostButton creates a low-noise ghost button.
func GhostButton[V ui.StringValue](label V) *ButtonEl {
	return newButton(label, VariantGhost)
}

// DangerButton creates a destructive action button.
func DangerButton[V ui.StringValue](label V) *ButtonEl {
	return newButton(label, VariantDanger)
}

func buttonIconDim(size ControlSize) (iconDim, gap float32) {
	switch size {
	case SizeSM:
		return 14, 6
	case SizeLG:
		return 17, 8
	default:
		return 15, 7
	}
}

type buttonPalette struct {
	bg, border, fg                  s.Color
	hoverBg, hoverBorder, hoverFg   s.Color
	pressBg, pressBorder, pressFg   s.Color
	bw                              float32
}

func resolveButtonPalette(tok theme.Tokens, variant ButtonVariant, disabled bool) buttonPalette {
	return resolveButtonPaletteActive(tok, variant, false, disabled)
}

func resolveButtonPaletteActive(tok theme.Tokens, variant ButtonVariant, active, disabled bool) buttonPalette {
	var pal buttonPalette
	switch variant {
	case VariantPrimary:
		pal.bg = tok.Accent
		pal.fg = tok.AccentText
		pal.hoverBg, pal.hoverFg = tok.AccentHover, tok.AccentText
		pal.pressBg, pal.pressFg = tok.AccentPressed, tok.AccentText
	case VariantGhost:
		pal.bg = s.Transparent
		pal.fg = tok.TextSecondary
		pal.hoverBg, pal.hoverFg = tok.BgHover, tok.TextPrimary
		pal.pressBg, pal.pressFg = tok.BgPressed, tok.TextPrimary
		if active && !disabled {
			pal.bg = cachedMixOklab(tok.Accent, tok.BgSurface, 0.88)
			if tok.IsDark {
				pal.bg = cachedMixOklab(tok.Accent, tok.BgSurface, 0.82)
			}
			pal.fg = tok.Accent
			pal.hoverBg = cachedMixOklab(tok.Accent, tok.BgHover, 0.84)
			pal.hoverFg = tok.Accent
			pal.pressBg = cachedMixOklab(tok.Accent, tok.BgPressed, 0.80)
			pal.pressFg = tok.Accent
		}
	case VariantDanger:
		pal.bg = tok.Danger
		pal.fg = tok.DangerText
		if !pal.fg.IsSet() {
			pal.fg = s.Hex("#FFFFFF")
		}
		pal.hoverFg, pal.pressFg = pal.fg, pal.fg
		if pal.fg == s.Hex("#FFFFFF") {
			pal.hoverBg = cachedMixOklab(tok.Danger, s.Hex("#000000"), 0.12)
			pal.pressBg = cachedMixOklab(tok.Danger, s.Hex("#000000"), 0.22)
		} else {
			pal.hoverBg = cachedMixOklab(tok.Danger, s.Hex("#FFFFFF"), 0.12)
			pal.pressBg = cachedMixOklab(tok.Danger, pal.fg, 0.14)
		}
	default: // VariantSecondary
		pal.bg = tok.BgMuted
		pal.fg = tok.TextPrimary
		pal.bw = 1
		pal.border = tok.BorderSubtle
		pal.hoverBg, pal.hoverBorder, pal.hoverFg = tok.BgHover, tok.BorderStrong, tok.TextPrimary
		pal.pressBg, pal.pressBorder, pal.pressFg = tok.BgPressed, tok.BorderStrong, tok.TextPrimary
		if active && !disabled {
			mixRatio := float32(0.88)
			if tok.IsDark {
				mixRatio = 0.82
			}
			pal.bg = cachedMixOklab(tok.Accent, tok.BgSurface, mixRatio)
			pal.border = tok.Accent.Alpha(0.45)
			pal.fg = tok.Accent
			pal.hoverBg = cachedMixOklab(tok.Accent, tok.BgHover, mixRatio-0.03)
			pal.hoverBorder = tok.Accent.Alpha(0.62)
			pal.hoverFg = tok.Accent
			pal.pressBg = cachedMixOklab(tok.Accent, tok.BgPressed, mixRatio-0.06)
			pal.pressBorder = tok.Accent.Alpha(0.72)
			pal.pressFg = tok.Accent
		}
	}

	if disabled {
		pal.fg = tok.TextDisabled
		if variant == VariantGhost {
			pal.bg = s.Transparent
		} else {
			pal.bg = tok.BgMuted
		}
		if pal.bw > 0 {
			pal.border = tok.BorderSubtle
		}
		pal.hoverBg, pal.hoverBorder, pal.hoverFg = pal.bg, pal.border, pal.fg
		pal.pressBg, pal.pressBorder, pal.pressFg = pal.bg, pal.border, pal.fg
	}
	return pal
}

func newButton[V ui.StringValue](label V, variant ButtonVariant) *ButtonEl {
	b := &ButtonEl{
		variant:     ui.NewSignal(variant).OwnedWrite(),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		loadingFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		activeFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		leadIconFn:  ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		trailIconFn: ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
	}
	b.inactive = ui.NewMemo(func() bool {
		return b.disabledFn.Get()() || b.loadingFn.Get()()
	})
	showSpin := ui.NewMemo(func() bool {
		return b.loadingFn.Get()() && !b.disabledFn.Get()()
	})
	tokSig := theme.Signal()
	palette := ui.NewMemo(func() buttonPalette {
		return resolveButtonPaletteActive(tokSig.Get(), b.variant.Get(), b.activeFn.Get()(), b.disabledFn.Get()())
	})

	b.el = ui.ButtonBase().
		Group().
		FocusRing(true).
		FocusRingOffset(1).
		Disabled(b.inactive).
		Style(s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			h := controlHeight(tok, b.size.Get())
			cur := s.CursorPointer
			if b.inactive.Get() {
				cur = s.CursorDefault
			}
			return s.Of(s.Height(h), s.Radius(tok.Radius.Control), s.Cursor(cur))
		})).
		OnClick(func() {
			if b.clickFn != nil && !b.inactive.Peek() {
				b.clickFn()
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
						sz := b.size.Get()
						h := controlHeight(tok, sz)
						px := controlPaddingX(sz)
						pal := palette.Get()
						bc := pal.border
						hoverBC := pal.hoverBorder
						pressBC := pal.pressBorder
						if pal.bw == 0 {
							bc = s.Transparent
							hoverBC = s.Transparent
							pressBC = s.Transparent
						}
						base := s.Of(
							s.Height(h),
							s.PaddingX(px),
							s.Radius(tok.Radius.Control),
							s.Background(pal.bg),
							s.BorderWidth(pal.bw),
							s.BorderColor(bc),
							s.Scale(1),
						)
						if b.inactive.Get() {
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
					ui.Show(showSpin, func() {
						var spinStart time.Time
						var lastFg s.Color
						spin := ui.Box().
							Style(
								s.NoShrink(true),
								s.MarginRight(8),
								s.Dynamic(func() s.Attr {
									spinD := float32(14)
									if b.size.Get() == SizeSM {
										spinD = 12
									}
									return s.Of(s.Width(spinD), s.Height(spinD))
								}),
							).
							Draw(func(p *ui.Painter, r ui.Rect) {
								now := p.Now()
								if spinStart.IsZero() {
									spinStart = now
								}
								t := float32(now.Sub(spinStart).Seconds() / 1.4)
								t -= float32(int(t))
								startDeg, spanDeg := motion.SpinnerArc(t)
								paintSpinnerArc(p, r, startDeg, spanDeg, 1.8, lastFg)
								p.AnimationFrame()
							})
						ui.Effect(func() {
							lastFg = palette.Get().fg
							spin.Repaint()
						})
					})

					ui.Show(func() bool { return !showSpin.Get() && b.leadIconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return b.leadIconFn.Get()() }).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								iconDim, iconGap := buttonIconDim(b.size.Get())
								pal := palette.Get()
								fgAttr := s.TextColor(pal.fg)
								if b.inactive.Get() {
									return s.Of(s.Width(iconDim), s.Height(iconDim), s.MarginRight(iconGap), fgAttr)
								}
								return s.Of(
									s.Width(iconDim),
									s.Height(iconDim),
									s.MarginRight(iconGap),
									fgAttr,
									s.GroupHover(s.TextColor(pal.hoverFg)),
									s.GroupPressed(s.TextColor(pal.pressFg)),
								)
							}),
						)
					})

					ui.Text(label).Style(
						s.SingleLine(true),
						s.FontWeight(500),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							fs := controlFontSize(tok, b.size.Get())
							pal := palette.Get()
							attrs := s.Of(s.FontSize(fs), s.TextColor(pal.fg))
							if b.inactive.Get() {
								return attrs
							}
							return s.Of(
								attrs,
								s.GroupHover(s.TextColor(pal.hoverFg)),
								s.GroupPressed(s.TextColor(pal.pressFg)),
							)
						}),
					)

					ui.Show(func() bool { return b.trailIconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return b.trailIconFn.Get()() }).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								iconDim, iconGap := buttonIconDim(b.size.Get())
								pal := palette.Get()
								fgAttr := s.TextColor(pal.fg)
								if b.inactive.Get() {
									return s.Of(s.Width(iconDim), s.Height(iconDim), s.MarginLeft(iconGap), fgAttr)
								}
								return s.Of(
									s.Width(iconDim),
									s.Height(iconDim),
									s.MarginLeft(iconGap),
									fgAttr,
									s.GroupHover(s.TextColor(pal.hoverFg)),
									s.GroupPressed(s.TextColor(pal.pressFg)),
								)
							}),
						)
					})
				})
		})

	return b
}

// Icon mounts a leading SVG icon before the button label.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
// While Loading(true) is active, the spinner temporarily replaces the leading icon.
func (b *ButtonEl) Icon(icon any) *ButtonEl {
	b.leadIconFn.Set(svgGetter(icon))
	return b
}

// TrailingIcon mounts a trailing SVG icon after the button label.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
func (b *ButtonEl) TrailingIcon(icon any) *ButtonEl {
	b.trailIconFn.Set(svgGetter(icon))
	return b
}

// Variant changes the button visual variant.
func (b *ButtonEl) Variant(v ButtonVariant) *ButtonEl {
	b.variant.Set(v)
	return b
}

// Size sets the button height and typography preset.
func (b *ButtonEl) Size(sz ControlSize) *ButtonEl {
	b.size.Set(sz)
	return b
}

// Disabled disables pointer/keyboard activation and dims the button cleanly.
// Accepts bool, func() bool, or ui.Reader[bool].
func (b *ButtonEl) Disabled(d any) *ButtonEl {
	b.disabledFn.Set(anyBoolGetter(d))
	return b
}

// Loading displays an inline spinner and locks activation without dimming.
// Accepts bool, func() bool, or ui.Reader[bool].
func (b *ButtonEl) Loading(l any) *ButtonEl {
	b.loadingFn.Set(anyBoolGetter(l))
	return b
}

// Active marks the button as toggled on (accent tint and border highlight for
// VariantSecondary and VariantGhost). Accepts bool, func() bool, or ui.Reader[bool].
func (b *ButtonEl) Active(a any) *ButtonEl {
	b.activeFn.Set(anyBoolGetter(a))
	return b
}

// Width fixes the button width in DIPs.
func (b *ButtonEl) Width(w float32) *ButtonEl {
	b.el.Style(s.Width(w))
	return b
}

// FillWidth stretches the button to fill its parent's width.
func (b *ButtonEl) FillWidth() *ButtonEl {
	b.el.Style(s.Width(s.Fill))
	return b
}

// OnClick registers the activation callback invoked on click, Enter, or Space
// when the button is neither disabled nor loading.
func (b *ButtonEl) OnClick(fn func()) *ButtonEl {
	b.clickFn = fn
	return b
}

// Element returns the underlying ui.Element.
func (b *ButtonEl) Element() ui.Element {
	return b.el
}
