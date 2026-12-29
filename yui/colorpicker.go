package yui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

type colorHSVA struct {
	h, s, v, a float64
}

func colorToHSVA(c s.Color) colorHSVA {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi := math.Max(r, math.Max(g, b))
	lo := math.Min(r, math.Min(g, b))
	d := hi - lo
	var h float64
	switch {
	case d == 0:
	case hi == r:
		h = 60 * math.Mod((g-b)/d, 6)
	case hi == g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	sat := 0.0
	if hi > 0 {
		sat = d / hi
	}
	return colorHSVA{h: h, s: sat, v: hi, a: float64(c.A) / 255}
}

func (x colorHSVA) toColor() s.Color {
	c := x.v * x.s
	h := math.Mod(x.h, 360) / 60
	if h < 0 {
		h += 6
	}
	y := c * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch {
	case h < 1:
		r, g = c, y
	case h < 2:
		r, g = y, c
	case h < 3:
		g, b = c, y
	case h < 4:
		g, b = y, c
	case h < 5:
		r, b = y, c
	default:
		r, b = c, y
	}
	m := x.v - c
	clampByte := func(v float64) uint8 {
		v = math.Round(math.Max(0, math.Min(1, v)) * 255)
		return uint8(v)
	}
	return s.RGBA(clampByte(r+m), clampByte(g+m), clampByte(b+m), float32(math.Max(0, math.Min(1, x.a))))
}

func (x colorHSVA) clamp() colorHSVA {
	x.h = math.Max(0, math.Min(360, x.h))
	x.s = math.Max(0, math.Min(1, x.s))
	x.v = math.Max(0, math.Min(1, x.v))
	x.a = math.Max(0, math.Min(1, x.a))
	return x
}

func formatColorHex(c s.Color, includeAlpha bool) string {
	if !includeAlpha || c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

func parseColorHex(raw string, allowAlpha bool) (s.Color, bool) {
	str := strings.TrimSpace(raw)
	str = strings.TrimPrefix(str, "#")
	switch len(str) {
	case 3:
		r, err1 := strconv.ParseUint(str[0:1]+str[0:1], 16, 8)
		g, err2 := strconv.ParseUint(str[1:2]+str[1:2], 16, 8)
		b, err3 := strconv.ParseUint(str[2:3]+str[2:3], 16, 8)
		if err1 != nil || err2 != nil || err3 != nil {
			return s.Color{}, false
		}
		return s.RGB(uint8(r), uint8(g), uint8(b)), true
	case 6:
		r, err1 := strconv.ParseUint(str[0:2], 16, 8)
		g, err2 := strconv.ParseUint(str[2:4], 16, 8)
		b, err3 := strconv.ParseUint(str[4:6], 16, 8)
		if err1 != nil || err2 != nil || err3 != nil {
			return s.Color{}, false
		}
		return s.RGB(uint8(r), uint8(g), uint8(b)), true
	case 8:
		r, err1 := strconv.ParseUint(str[0:2], 16, 8)
		g, err2 := strconv.ParseUint(str[2:4], 16, 8)
		b, err3 := strconv.ParseUint(str[4:6], 16, 8)
		a, err4 := strconv.ParseUint(str[6:8], 16, 8)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			return s.Color{}, false
		}
		if !allowAlpha {
			a = 255
		}
		return s.RGBA(uint8(r), uint8(g), uint8(b), float32(a)/255), true
	default:
		return s.Color{}, false
	}
}

func paintCheckerboard(p *ui.Painter, r ui.Rect, cell float32) {
	p.Fill(r, s.RGB(255, 255, 255), 0)
	for y, row := r.Y, 0; y < r.Y+r.H; y, row = y+cell, row+1 {
		for x, col := r.X, 0; x < r.X+r.W; x, col = x+cell, col+1 {
			if (row+col)%2 == 0 {
				w := min(cell, r.X+r.W-x)
				h := min(cell, r.Y+r.H-y)
				p.Fill(ui.Rect{X: x, Y: y, W: w, H: h}, s.RGB(208, 208, 208), 0)
			}
		}
	}
}

var defaultColorPresets = []s.Color{
	s.Hex("#7C6AF2"), s.Hex("#EC6C9B"), s.Hex("#EF4444"), s.Hex("#F97316"),
	s.Hex("#EAB308"), s.Hex("#22C55E"), s.Hex("#14B8A6"), s.Hex("#3B82F6"),
	s.Hex("#6366F1"), s.Hex("#A855F7"), s.Hex("#71717A"), s.Hex("#18181B"),
}

// ColorSwatchEl renders a compact rounded swatch displaying a color over a
// transparency checkerboard.
type ColorSwatchEl struct {
	el      ui.Element
	size    *ui.Signal[float32]
	radius  *ui.Signal[float32]
	hasRad  *ui.Signal[bool]
	onClick func()
}

// ColorSwatch creates a color chip bound to color.
func ColorSwatch(color *ui.Signal[s.Color]) *ColorSwatchEl {
	tokSig := theme.Signal()
	sw := &ColorSwatchEl{
		size:   ui.NewSignal(float32(24)).OwnedWrite(),
		radius: ui.NewSignal(float32(0)).OwnedWrite(),
		hasRad: ui.NewSignal(false).OwnedWrite(),
	}

	sw.el = ui.Box().
		Style(
			s.NoShrink(true),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				dim := sw.size.Get()
				if dim <= 0 {
					dim = 24
				}
				rad := tok.Radius.Control
				if sw.hasRad.Get() {
					rad = sw.radius.Get()
				}
				return s.Of(
					s.Width(dim),
					s.Height(dim),
					s.Radius(rad),
					s.BorderColor(tok.BorderStrong),
				)
			}),
		).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			tok := tokSig.Peek()
			rad := tok.Radius.Control
			if sw.hasRad.Peek() {
				rad = sw.radius.Peek()
			}
			col := s.Color{}
			if color != nil {
				col = color.Peek()
			}
			p.Clip(r, rad, func() {
				if col.A < 255 {
					paintCheckerboard(p, r, 5)
				}
				p.Fill(r, col, 0)
			})
		})

	ui.Effect(func() {
		tokSig.Get()
		sw.size.Get()
		sw.radius.Get()
		sw.hasRad.Get()
		if color != nil {
			color.Get()
		}
		sw.el.Repaint()
	})

	return sw
}

// Size sets the width and height of the swatch in DIPs (default 24).
func (c *ColorSwatchEl) Size(px float32) *ColorSwatchEl {
	c.size.Set(px)
	return c
}

// Radius overrides the swatch corner radius in DIPs.
func (c *ColorSwatchEl) Radius(px float32) *ColorSwatchEl {
	c.radius.Set(px)
	c.hasRad.Set(true)
	return c
}

// OnClick makes the swatch interactive and registers a click callback.
func (c *ColorSwatchEl) OnClick(fn func()) *ColorSwatchEl {
	c.onClick = fn
	c.el.Focusable().Role(ui.RoleButton).FocusRing(true).Style(s.Cursor(s.CursorPointer)).OnClick(func() {
		if c.onClick != nil {
			c.onClick()
		}
	})
	return c
}

// Element returns the underlying ui.Element.
func (c *ColorSwatchEl) Element() ui.Element {
	return c.el
}

// ColorPanelEl is an inline HSVA color editor with SV square, hue/opacity
// sliders, hex input, copy trigger, and preset swatches.
type ColorPanelEl struct {
	el       ui.Element
	alpha    *ui.Signal[bool]
	showHex  *ui.Signal[bool]
	showCopy *ui.Signal[bool]
	presets  *ui.Signal[[]s.Color]
	onChange func(s.Color)
}

// ColorPanel creates an inline color editor bound to color.
func ColorPanel(color *ui.Signal[s.Color]) *ColorPanelEl {
	tokSig := theme.Signal()
	locSig := LocaleSignal()
	if color == nil {
		color = ui.NewSignal(defaultColorPresets[0])
	}

	cp := &ColorPanelEl{
		alpha:    ui.NewSignal(true).OwnedWrite(),
		showHex:  ui.NewSignal(true).OwnedWrite(),
		showCopy: ui.NewSignal(true).OwnedWrite(),
		presets:  ui.NewSignalFunc(defaultColorPresets, nil).OwnedWrite(),
	}

	initCol := color.Peek()
	if initCol == (s.Color{}) {
		initCol = defaultColorPresets[0]
		color.Set(initCol)
	}
	hsv := ui.NewSignal(colorToHSVA(initCol)).OwnedWrite()
	lastSet := initCol
	var typedCol s.Color

	ui.Watch(color.Get, func(v, _ s.Color) {
		if v != lastSet {
			lastSet = v
			hsv.Set(colorToHSVA(v))
		}
	})

	choose := func(x colorHSVA) {
		x = x.clamp()
		if !cp.alpha.Peek() {
			x.a = 1
		}
		hsv.Set(x)
		next := x.toColor()
		was := lastSet
		lastSet = next
		color.Set(next)
		if next != was && cp.onChange != nil {
			cp.onChange(next)
		}
	}

	hues := [...]s.Color{
		s.RGB(255, 0, 0), s.RGB(255, 255, 0), s.RGB(0, 255, 0),
		s.RGB(0, 255, 255), s.RGB(0, 0, 255), s.RGB(255, 0, 255), s.RGB(255, 0, 0),
	}

	makeChannelSlider := func(labelFn func() string, maxVal float64, get func() float64, set func(float64), paintTrack func(p *ui.Painter, r ui.Rect)) {
		var boxW float32
		const knob = float32(13)
		dragging := false

		updateFromX := func(x float32) {
			w := boxW - knob
			if w <= 1 {
				return
			}
			f := (x - knob/2) / w
			if f < 0 {
				f = 0
			} else if f > 1 {
				f = 1
			}
			set(maxVal * float64(f))
		}

		sl := ui.Box().
			Focusable().
			Role(ui.RoleSlider).
			Label(labelFn).
			FocusRing(true).
			FocusRingOffset(1).
			DragAxis(s.Horizontal).
			Style(
				s.Width(s.Fill),
				s.Height(18),
				s.NoShrink(true),
				s.Cursor(s.CursorPointer),
			).
			OnPointer(func(ev ui.PointerEvent) {
				if ev.Button != 0 {
					return
				}
				switch ev.Kind {
				case ui.PointerPress:
					dragging = true
					updateFromX(ev.X)
				case ui.PointerMove:
					if dragging {
						updateFromX(ev.X)
					}
				case ui.PointerRelease, ui.PointerCancel:
					dragging = false
				}
			}).
			OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 {
					return false
				}
				v := get()
				step := maxVal / 100
				switch ev.Key {
				case ui.KeyRight, ui.KeyUp:
					set(min(maxVal, v+step))
					return true
				case ui.KeyLeft, ui.KeyDown:
					set(max(0, v-step))
					return true
				}
				return false
			}).
			Draw(func(p *ui.Painter, r ui.Rect) {
				boxW = r.W
				if r.W <= knob || r.H <= 4 {
					return
				}
				bar := ui.Rect{X: r.X, Y: r.Y + (r.H-10)/2, W: r.W, H: 10}
				p.Clip(bar, bar.H/2, func() {
					paintTrack(p, bar)
				})
				p.Border(bar, tokSig.Peek().BorderSubtle, 1, bar.H/2)

				frac := float32(get() / maxVal)
				if frac < 0 {
					frac = 0
				} else if frac > 1 {
					frac = 1
				}
				cx := r.X + knob/2 + (r.W-knob)*frac
				kRect := ui.Rect{X: cx - knob/2, Y: r.Y + r.H/2 - knob/2, W: knob, H: knob}
				p.Shadow(kRect, knob/2, 0, 1, 3, 0, s.RGBA(0, 0, 0, 0.32))
				p.Fill(kRect, s.RGB(255, 255, 255), knob/2)
				p.Border(kRect, s.RGBA(0, 0, 0, 0.18), 1, knob/2)
			})

		ui.Effect(func() {
			tokSig.Get()
			hsv.Get()
			sl.Repaint()
		})
	}

	cp.el = ui.Column().
		Role(ui.RoleGroup).
		Label(func() string { return locSig.Get().ColorPicker }).
		Style(
			s.Width(240),
			s.Gap(10),
			s.NoShrink(true),
		).
		Children(func() {
			// Saturation / Brightness 2D square.
			var sqW, sqH float32
			sqDragging := false
			updateSV := func(px, py float32) {
				if sqW <= 1 || sqH <= 1 {
					return
				}
				x := hsv.Peek()
				x.s = float64(px / sqW)
				x.v = 1 - float64(py/sqH)
				choose(x)
			}

			sq := ui.Box().
				Focusable().
				Role(ui.RoleSlider).
				Label(func() string { return locSig.Get().Saturation }).
				FocusRing(true).
				FocusRingOffset(1).
				DragAxis(s.Horizontal, s.Vertical).
				Style(
					s.Width(s.Fill),
					s.Height(148),
					s.NoShrink(true),
					s.Cursor(s.CursorCrosshair),
					s.Dynamic(func() s.Attr { return s.Radius(tokSig.Get().Radius.Control) }),
				).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Button != 0 {
						return
					}
					switch ev.Kind {
					case ui.PointerPress:
						sqDragging = true
						updateSV(ev.X, ev.Y)
					case ui.PointerMove:
						if sqDragging {
							updateSV(ev.X, ev.Y)
						}
					case ui.PointerRelease, ui.PointerCancel:
						sqDragging = false
					}
				}).
				OnKey(func(ev ui.KeyEvent) bool {
					if ev.Mods != 0 {
						return false
					}
					x := hsv.Peek()
					switch ev.Key {
					case ui.KeyRight:
						x.s += 0.02
					case ui.KeyLeft:
						x.s -= 0.02
					case ui.KeyUp:
						x.v += 0.02
					case ui.KeyDown:
						x.v -= 0.02
					default:
						return false
					}
					choose(x)
					return true
				}).
				Draw(func(p *ui.Painter, r ui.Rect) {
					sqW, sqH = r.W, r.H
					if r.W <= 0 || r.H <= 0 {
						return
					}
					tok := tokSig.Peek()
					x := hsv.Peek()
					rad := tok.Radius.Control
					pureHue := colorHSVA{h: x.h, s: 1, v: 1, a: 1}.toColor()
					p.FillGradient(r, ui.LinearGradient{From: s.RGB(255, 255, 255), To: pureHue, Angle: 90}, rad)
					p.FillGradient(r, ui.LinearGradient{From: s.RGBA(0, 0, 0, 0), To: s.RGB(0, 0, 0), Angle: 180}, rad)
					p.Border(r, tok.BorderSubtle, 1, rad)

					cx := r.X + r.W*float32(x.s)
					cy := r.Y + r.H*float32(1-x.v)
					const d = float32(14)
					p.Border(ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}, s.RGB(255, 255, 255), 2, d/2)
					p.Border(ui.Rect{X: cx - d/2 - 1, Y: cy - d/2 - 1, W: d + 2, H: d + 2}, s.RGBA(0, 0, 0, 0.32), 1, d/2+1)
				})

			ui.Effect(func() {
				tokSig.Get()
				hsv.Get()
				sq.Repaint()
			})

			// Hue slider.
			makeChannelSlider(
				func() string { return locSig.Get().Hue },
				360,
				func() float64 { return hsv.Peek().h },
				func(h float64) {
					x := hsv.Peek()
					x.h = h
					choose(x)
				},
				func(p *ui.Painter, r ui.Rect) {
					segW := r.W / 6
					for i := 0; i < 6; i++ {
						p.FillGradient(
							ui.Rect{X: r.X + segW*float32(i), Y: r.Y, W: segW + 0.5, H: r.H},
							ui.LinearGradient{From: hues[i], To: hues[i+1], Angle: 90},
							0,
						)
					}
				},
			)

			// Optional Opacity slider.
			ui.Show(cp.alpha.Get, func() {
				makeChannelSlider(
					func() string { return locSig.Get().Opacity },
					1,
					func() float64 { return hsv.Peek().a },
					func(a float64) {
						x := hsv.Peek()
						x.a = a
						choose(x)
					},
					func(p *ui.Painter, r ui.Rect) {
						x := hsv.Peek()
						opaque := colorHSVA{h: x.h, s: x.s, v: x.v, a: 1}.toColor()
						paintCheckerboard(p, r, 5)
						p.FillGradient(r, ui.LinearGradient{From: opaque.Alpha(0), To: opaque, Angle: 90}, 0)
					},
				)
			})

			// Hex row + CopyButton.
			ui.Show(cp.showHex.Get, func() {
				hexSig := ui.NewSignal(formatColorHex(color.Peek(), cp.alpha.Peek()))
				ui.Watch(color.Get, func(v, _ s.Color) {
					if v != typedCol {
						hexSig.Set(formatColorHex(v, cp.alpha.Peek()))
					}
				})

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
					ColorSwatch(color).Size(28)

					in := Input(hexSig).
						Size(SizeSM).
						Monospace().
						Label(func() string { return locSig.Get().HexColor }).
						Grow(1).
						OnChange(func() {
							if parsed, ok := parseColorHex(hexSig.Peek(), cp.alpha.Peek()); ok {
								typedCol = parsed
								choose(colorToHSVA(parsed))
							}
						})
					_ = in

					ui.Show(cp.showCopy.Get, func() {
						CopyButton(func() string {
							return formatColorHex(color.Get(), cp.alpha.Get())
						}).Size(SizeSM)
					})
				})
			})

			// Preset swatches grid (6 per row).
			type presetItem struct {
				idx   int
				color s.Color
			}
			presetItems := ui.NewMemoFunc(func() []presetItem {
				raw := cp.presets.Get()
				out := make([]presetItem, len(raw))
				for i, c := range raw {
					out[i] = presetItem{idx: i, color: c}
				}
				return out
			}, nil)

			ui.Show(func() bool { return len(presetItems.Get()) > 0 }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
					ui.For(presetItems, func(p presetItem) int { return p.idx }, func(p presetItem) {
						cVal := p.color
						isSelected := ui.NewMemo(func() bool { return color.Get() == cVal })
						ui.ButtonBase().
							Label(formatColorHex(cVal, true)).
							FocusRing(true).
							FocusRingOffset(1).
							OnClick(func() {
								typedCol = s.Color{}
								choose(colorToHSVA(cVal))
							}).
							Style(
								s.Width(32),
								s.Height(20),
								s.NoShrink(true),
								s.Cursor(s.CursorPointer),
								s.Background(cVal),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									bw := float32(1)
									bc := tok.BorderSubtle
									if isSelected.Get() {
										bw = 2
										bc = tok.TextPrimary
									}
									return s.Of(
										s.Radius(5),
										s.BorderWidth(bw),
										s.BorderColor(bc),
									)
								}),
							)
					})
				})
			})
		})

	return cp
}

// Alpha enables or disables opacity editing (default true).
func (c *ColorPanelEl) Alpha(on bool) *ColorPanelEl {
	c.alpha.Set(on)
	return c
}

// ShowHex toggles the hex readout/editor row (default true).
func (c *ColorPanelEl) ShowHex(on bool) *ColorPanelEl {
	c.showHex.Set(on)
	return c
}

// ShowCopy toggles the copy-hex button next to the hex input (default true).
func (c *ColorPanelEl) ShowCopy(on bool) *ColorPanelEl {
	c.showCopy.Set(on)
	return c
}

// Presets overrides the quick swatch palette (pass nil to hide presets).
func (c *ColorPanelEl) Presets(colors []s.Color) *ColorPanelEl {
	c.presets.Set(colors)
	return c
}

// Width sets the panel width in DIPs (default 240).
func (c *ColorPanelEl) Width(w float32) *ColorPanelEl {
	c.el.Style(s.Width(w))
	return c
}

// OnChange registers a callback invoked whenever the user picks a new color.
func (c *ColorPanelEl) OnChange(fn func(s.Color)) *ColorPanelEl {
	c.onChange = fn
	return c
}

// Element returns the underlying ui.Element.
func (c *ColorPanelEl) Element() ui.Element {
	return c.el
}

// ColorPickerEl is a compact trigger displaying the current color swatch and
// hex readout that opens a frosted ColorPanel popover.
type ColorPickerEl struct {
	host           ui.Element
	open           *ui.Signal[bool]
	size           *ui.Signal[ControlSize]
	alpha          *ui.Signal[bool]
	showHex        *ui.Signal[bool]
	presets        *ui.Signal[[]s.Color]
	swallowOutside *ui.Signal[bool]
	disabledFn     *ui.Signal[func() bool]
	disabled       *ui.Memo[bool]
	width          *ui.Signal[float32]
	fillWidth      *ui.Signal[bool]
	onChange       func(s.Color)
}

// ColorPicker creates a trigger + frosted popover color picker bound to color.
func ColorPicker(color *ui.Signal[s.Color]) *ColorPickerEl {
	tokSig := theme.Signal()
	locSig := LocaleSignal()
	if color == nil {
		color = ui.NewSignal(defaultColorPresets[0])
	}

	cp := &ColorPickerEl{
		open:           ui.NewSignal(false),
		size:           ui.NewSignal(SizeMD).OwnedWrite(),
		alpha:          ui.NewSignal(true).OwnedWrite(),
		showHex:        ui.NewSignal(true).OwnedWrite(),
		presets:        ui.NewSignalFunc(defaultColorPresets, nil).OwnedWrite(),
		swallowOutside: ui.NewSignal(false).OwnedWrite(),
		disabledFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		width:          ui.NewSignal(float32(0)).OwnedWrite(),
		fillWidth:      ui.NewSignal(false).OwnedWrite(),
	}
	cp.disabled = ui.NewMemo(func() bool { return cp.disabledFn.Get()() })

	ui.Watch(cp.disabled.Get, func(dis, _ bool) {
		if dis && cp.open.Peek() {
			cp.open.Set(false)
		}
	})

	chevronDeg := ui.AnimateTo(func() float32 {
		if cp.open.Get() {
			return 180
		}
		return 0
	}, motion.TabSlide)

	cp.host = ui.Box().Style(
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			if w := cp.width.Get(); w > 0 {
				return s.Width(w)
			}
			if cp.fillWidth.Get() {
				return s.Width(s.Fill)
			}
			return s.Attr{}
		}),
	)
	cp.host.Children(func() {
		ui.ButtonBase().
			Role(ui.RoleColorWell).
			Label(func() string {
				return locSig.Get().ColorPicker + " " + formatColorHex(color.Get(), cp.alpha.Get())
			}).
			FocusRing(true).
			FocusRingOffset(1).
			Disabled(cp.disabled).
			OnClick(func() {
				if !cp.disabled.Peek() {
					cp.open.Set(!cp.open.Peek())
				}
			}).
			Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(8),
				s.BorderWidth(1),
				s.Origin(0.5, 0.5),
				ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true, Colors: true}),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					sz := cp.size.Get()
					dis := cp.disabled.Get()
					h := controlHeight(tok, sz)
					px := float32(8)
					if sz == SizeLG {
						px = 10
					}
					bg := tok.BgSurface
					border := tok.BorderSubtle
					cur := s.CursorPointer
					if dis {
						bg = tok.BgMuted
						cur = s.CursorDefault
					} else if cp.open.Get() {
						border = tok.Accent
					}
					attrs := s.Of(
						s.Height(h),
						s.Padding(0, px),
						s.Radius(tok.Radius.Control),
						s.Background(bg),
						s.BorderColor(border),
						s.Cursor(cur),
						s.Scale(1),
					)
					if dis {
						return attrs
					}
					hoverAttr := s.Hover(s.Background(tok.BgHover), s.BorderColor(tok.BorderStrong))
					if cp.open.Get() {
						hoverAttr = s.Hover(s.Background(tok.BgHover))
					}
					return s.Of(attrs, hoverAttr, s.Pressed(s.Scale(0.985)))
				}),
			).
			Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
					sw := ColorSwatch(color)
					ui.Effect(func() {
						switch cp.size.Get() {
						case SizeSM:
							sw.Size(16).Radius(4)
						case SizeLG:
							sw.Size(22).Radius(5)
						default:
							sw.Size(18).Radius(4)
						}
					})

					ui.Show(cp.showHex.Get, func() {
						ui.Text(func() string {
							return formatColorHex(color.Get(), cp.alpha.Get())
						}).Style(
							s.SingleLine(true),
							s.FontWeight(500),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fg := tok.TextPrimary
								if cp.disabled.Get() {
									fg = tok.TextDisabled
								}
								return s.Of(
									s.FontSize(controlFontSize(tok, cp.size.Get())-0.5),
									s.TextColor(fg),
									s.Font(tok.MonoFont()),
								)
							}),
						)
					})
				})

				ui.Icon(IconChevronDown()).Style(
					s.NoShrink(true),
					s.Origin(0.5, 0.5),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fg := tok.TextSecondary
						if cp.disabled.Get() {
							fg = tok.TextDisabled
						}
						return s.Of(s.Width(13), s.Height(13), s.TextColor(fg), s.Rotate(chevronDeg.Get()))
					}),
				)
			})

		ui.DynamicOn(cp.swallowOutside.Get, func(swallow bool) {
			Popover(cp.host, cp.open, func(p *PopoverScope) {
				p.Padding(12).Width(264).Frosted()
				pnl := ColorPanel(color).
					OnChange(func(c s.Color) {
						if cp.onChange != nil {
							cp.onChange(c)
						}
					})
				ui.Effect(func() {
					pnl.Alpha(cp.alpha.Get())
					pnl.Presets(cp.presets.Get())
				})
			}, ui.Placement{
				Side:           ui.SideBottom,
				Align:          s.Start,
				Offset:         6,
				SwallowOutside: swallow,
			})
		})
	})

	return cp
}

// Size sets the trigger height preset.
func (c *ColorPickerEl) Size(sz ControlSize) *ColorPickerEl {
	c.size.Set(sz)
	return c
}

// Alpha toggles opacity editing in the picker panel (default true).
func (c *ColorPickerEl) Alpha(on bool) *ColorPickerEl {
	c.alpha.Set(on)
	return c
}

// ShowHex toggles the monospace hex label inside the trigger (default true).
func (c *ColorPickerEl) ShowHex(on bool) *ColorPickerEl {
	c.showHex.Set(on)
	return c
}

// Presets overrides the quick swatch colors shown inside the popover.
func (c *ColorPickerEl) Presets(colors []s.Color) *ColorPickerEl {
	c.presets.Set(colors)
	return c
}

// SwallowOutside controls whether clicking outside consumes the click event.
func (c *ColorPickerEl) SwallowOutside(swallow bool) *ColorPickerEl {
	c.swallowOutside.Set(swallow)
	return c
}

// Disabled disables the color picker trigger.
func (c *ColorPickerEl) Disabled(d any) *ColorPickerEl {
	c.disabledFn.Set(anyBoolGetter(d))
	return c
}

// Width fixes the trigger width in DIPs.
func (c *ColorPickerEl) Width(w float32) *ColorPickerEl {
	c.width.Set(w)
	return c
}

// FillWidth stretches the trigger to fill its parent's width.
func (c *ColorPickerEl) FillWidth() *ColorPickerEl {
	c.fillWidth.Set(true)
	return c
}

// OnChange registers a callback invoked when the user changes the color.
func (c *ColorPickerEl) OnChange(fn func(s.Color)) *ColorPickerEl {
	c.onChange = fn
	return c
}

// Element returns the underlying ui.Element.
func (c *ColorPickerEl) Element() ui.Element {
	return c.host
}
