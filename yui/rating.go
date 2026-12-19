package yui

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// RatingEl is an interactive star (or custom icon) rating control supporting
// integer or half-star precision, hover preview, click-to-clear, keyboard
// slider navigation, and spring pop feedback.
type RatingEl struct {
	root        ui.Element
	valueInt    *ui.Signal[int]
	valueFloat  *ui.Signal[float64]
	max         int
	allowHalf   *ui.Signal[bool]
	allowClear  *ui.Signal[bool]
	readOnlyFn  *ui.Signal[func() bool]
	disabledFn  *ui.Signal[func() bool]
	size        *ui.Signal[ControlSize]
	customCol   *ui.Signal[s.Color]
	hasCustom   *ui.Signal[bool]
	emptyIcon   *ui.Signal[*ui.SVG]
	filledIcon  *ui.Signal[*ui.SVG]
	showValue   *ui.Signal[bool]
	formatFn    func(val float64, max int) string
	labelFn     *ui.Signal[func() string]
	onChangeInt func(int)
	onChangeF64 func(float64)
}

func ratingMetrics(sz ControlSize) (dim, gap, fs float32) {
	switch sz {
	case SizeSM:
		return 16, 3, 12
	case SizeLG:
		return 26, 6, 14
	default:
		return 20, 4, 13
	}
}

func formatRatingDefault(val float64, max int, half bool) string {
	if half && math.Mod(val, 1) != 0 {
		return fmt.Sprintf("%.1f / %d", val, max)
	}
	return fmt.Sprintf("%d / %d", int(math.Round(val)), max)
}

// Rating creates an integer star rating control bound to value (0..max, default max=5).
func Rating(value *ui.Signal[int], max ...int) *RatingEl {
	m := 5
	if len(max) > 0 && max[0] > 0 {
		m = max[0]
	}
	return newRating(value, nil, m, false)
}

// HalfRating creates a half-star precision rating control bound to value (0..max,
// stepping by 0.5, default max=5).
func HalfRating(value *ui.Signal[float64], max ...int) *RatingEl {
	m := 5
	if len(max) > 0 && max[0] > 0 {
		m = max[0]
	}
	return newRating(nil, value, m, true)
}

func newRating(valInt *ui.Signal[int], valF64 *ui.Signal[float64], max int, half bool) *RatingEl {
	locSig := LocaleSignal()
	tokSig := theme.Signal()

	rt := &RatingEl{
		valueInt:   valInt,
		valueFloat: valF64,
		max:        max,
		allowHalf:  ui.NewSignal(half).OwnedWrite(),
		allowClear: ui.NewSignal(true).OwnedWrite(),
		readOnlyFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		size:       ui.NewSignal(SizeMD).OwnedWrite(),
		customCol:  ui.NewSignal(s.Color{}).OwnedWrite(),
		hasCustom:  ui.NewSignal(false).OwnedWrite(),
		emptyIcon:  ui.NewSignal(IconStar()).OwnedWrite(),
		filledIcon: ui.NewSignal(IconStarFilled()).OwnedWrite(),
		showValue:  ui.NewSignal(false).OwnedWrite(),
		labelFn:    ui.NewSignalFunc(func() string { return locSig.Get().RatingLabel }, nil).OwnedWrite(),
	}

	readOnly := ui.NewMemo(func() bool { return rt.readOnlyFn.Get()() })
	disabled := ui.NewMemo(func() bool { return rt.disabledFn.Get()() })
	interactive := ui.NewMemo(func() bool { return !readOnly.Get() && !disabled.Get() })

	currentVal := func() float64 {
		if rt.valueFloat != nil {
			return rt.valueFloat.Get()
		}
		if rt.valueInt != nil {
			return float64(rt.valueInt.Get())
		}
		return 0
	}
	peekVal := func() float64 {
		if rt.valueFloat != nil {
			return rt.valueFloat.Peek()
		}
		if rt.valueInt != nil {
			return float64(rt.valueInt.Peek())
		}
		return 0
	}
	clampVal := func(v float64) float64 {
		if v < 0 {
			v = 0
		}
		if v > float64(rt.max) {
			v = float64(rt.max)
		}
		if rt.allowHalf.Peek() {
			return math.Round(v*2) / 2
		}
		return math.Round(v)
	}
	commitVal := func(next float64, toggleClear bool) {
		if readOnly.Peek() || disabled.Peek() {
			return
		}
		next = clampVal(next)
		if toggleClear && rt.allowClear.Peek() && math.Abs(next-peekVal()) < 1e-6 {
			next = 0
		}
		if rt.valueFloat != nil {
			rt.valueFloat.Set(next)
			if rt.onChangeF64 != nil {
				rt.onChangeF64(next)
			}
		}
		if rt.valueInt != nil {
			iv := int(math.Round(next))
			rt.valueInt.Set(iv)
			if rt.onChangeInt != nil {
				rt.onChangeInt(iv)
			}
		}
	}

	hoverVal := ui.NewSignal(-1.0)
	pulseIdx := ui.NewSignal(-1)

	activeColor := ui.NewMemo(func() s.Color {
		tok := tokSig.Get()
		if disabled.Get() {
			return tok.TextDisabled
		}
		if rt.hasCustom.Get() {
			return rt.customCol.Get()
		}
		if tok.IsDark {
			return cachedMixOklab(tok.Warning, s.Hex("#FBBF24"), 0.45)
		}
		return cachedMixOklab(tok.Warning, s.Hex("#D97706"), 0.35)
	})
	emptyColor := ui.NewMemo(func() s.Color {
		tok := tokSig.Get()
		if disabled.Get() {
			return tok.TextDisabled.Alpha(0.35)
		}
		return tok.BorderStrong
	})

	displayedVal := ui.NewMemo(func() float64 {
		hv := hoverVal.Get()
		if interactive.Get() && hv >= 0 {
			return hv
		}
		return currentVal()
	})

	rt.root = ui.Row().
		Style(s.Align(s.Center), s.NoShrink(true), s.Dynamic(func() s.Attr {
			_, gap, _ := ratingMetrics(rt.size.Get())
			return s.Gap(gap + 4)
		})).
		Children(func() {
			starWrap := ui.Row()
			starWrap.
				Role(ui.RoleSlider).
				Label(func() string { return rt.labelFn.Get()() }).
				Focusable().
				FocusRing(true).
				FocusRingOffset(2).
				Disabled(disabled).
				OnKey(func(ev ui.KeyEvent) bool {
					if !interactive.Peek() {
						return false
					}
					step := 1.0
					if rt.allowHalf.Peek() {
						step = 0.5
					}
					cur := peekVal()
					switch ev.Key {
					case ui.KeyRight, ui.KeyUp:
						commitVal(cur+step, false)
						return true
					case ui.KeyLeft, ui.KeyDown:
						commitVal(cur-step, false)
						return true
					case ui.KeyHome:
						commitVal(0, false)
						return true
					case ui.KeyEnd:
						commitVal(float64(rt.max), false)
						return true
					case ui.KeySpace, ui.KeyEnter:
						if cur <= 0 {
							commitVal(step, false)
						} else if rt.allowClear.Peek() {
							commitVal(0, false)
						}
						return true
					}
					return false
				}).
				OnHover(func(h bool) {
					if !h {
						hoverVal.Set(-1)
					}
				}).
				Style(
					s.Align(s.Center),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						_, gap, _ := ratingMetrics(rt.size.Get())
						cur := s.CursorDefault
						if interactive.Get() {
							cur = s.CursorPointer
						}
						return s.Of(s.Gap(gap), s.Radius(4), s.Cursor(cur))
					}),
				).
				Children(func() {
					for i := 1; i <= max; i++ {
						idx := i
						starFill := ui.NewMemo(func() float32 {
							v := displayedVal.Get() - float64(idx-1)
							if v >= 1 {
								return 1
							}
							if v >= 0.5 {
								return 0.5
							}
							return 0
						})
						targetScale := ui.NewMemo(func() float32 {
							if pulseIdx.Get() == idx {
								return 1.18
							}
							hv := hoverVal.Get()
							if interactive.Get() && hv >= float64(idx)-0.5 {
								return 1.08
							}
							return 1.0
						})

						pickForX := func(x, w float32) float64 {
							if rt.allowHalf.Peek() && w > 0 && x < w/2 {
								return float64(idx) - 0.5
							}
							return float64(idx)
						}

						cell := ui.Box()
						cell.
							Style(
								s.NoShrink(true),
								s.Origin(0.5, 0.5),
								ui.Animate(&ui.Transition{Animation: motion.Pop, Pose: true}),
								s.Dynamic(func() s.Attr {
									dim, _, _ := ratingMetrics(rt.size.Get())
									return s.Of(s.Width(dim), s.Height(dim), s.Scale(targetScale.Get()))
								}),
							).
							OnPointer(func(ev ui.PointerEvent) {
								if !interactive.Peek() {
									return
								}
								dim, _, _ := ratingMetrics(rt.size.Get())
								switch ev.Kind {
								case ui.PointerMove:
									hoverVal.Set(pickForX(ev.X, dim))
								case ui.PointerPress:
									starWrap.Focus()
									pulseIdx.Set(idx)
									next := pickForX(ev.X, dim)
									commitVal(next, true)
								case ui.PointerRelease, ui.PointerCancel:
									if pulseIdx.Peek() == idx {
										pulseIdx.Set(-1)
									}
								}
							}).
							OnHover(func(h bool) {
								if !h && pulseIdx.Peek() == idx {
									pulseIdx.Set(-1)
								}
							}).
							Children(func() {
								ui.Icon(func() *ui.SVG { return rt.emptyIcon.Get() }).Style(
									s.Position(s.Absolute),
									s.Top(0),
									s.Left(0),
									s.Dynamic(func() s.Attr {
										dim, _, _ := ratingMetrics(rt.size.Get())
										return s.Of(s.Width(dim), s.Height(dim), s.TextColor(emptyColor.Get()))
									}),
								)
								ui.Show(func() bool { return starFill.Get() > 0 }, func() {
									ui.Box().
										Style(
											s.Position(s.Absolute),
											s.Top(0),
											s.Left(0),
											s.Align(s.Start),
											s.Justify(s.Start),
											s.Overflow(s.Clip),
											s.Dynamic(func() s.Attr {
												dim, _, _ := ratingMetrics(rt.size.Get())
												w := dim * starFill.Get()
												return s.Of(s.Width(w), s.Height(dim))
											}),
										).
										Children(func() {
											ui.Icon(func() *ui.SVG { return rt.filledIcon.Get() }).Style(
												s.Position(s.Absolute),
												s.Top(0),
												s.Left(0),
												s.NoShrink(true),
												s.Dynamic(func() s.Attr {
													dim, _, _ := ratingMetrics(rt.size.Get())
													return s.Of(s.Width(dim), s.Height(dim), s.TextColor(activeColor.Get()))
												}),
											)
										})
								})
							})
					}
				})

			ui.Show(rt.showValue, func() {
				ui.Text(func() string {
					v := displayedVal.Get()
					if rt.formatFn != nil {
						return rt.formatFn(v, rt.max)
					}
					return formatRatingDefault(v, rt.max, rt.allowHalf.Get())
				}).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						_, _, fs := ratingMetrics(rt.size.Get())
						fg := tok.TextSecondary
						if disabled.Get() {
							fg = tok.TextDisabled
						}
						return s.Of(s.FontSize(fs), s.TextColor(fg), s.Font(tok.MonoFont()))
					}),
				)
			})
		})

	return rt
}

// AllowHalf enables or disables half-star precision (useful when using HalfRating
// or switching dynamically).
func (r *RatingEl) AllowHalf(allow bool) *RatingEl {
	r.allowHalf.Set(allow)
	return r
}

// AllowClear controls whether clicking the active star resets the rating to 0.
func (r *RatingEl) AllowClear(allow bool) *RatingEl {
	r.allowClear.Set(allow)
	return r
}

// ReadOnly disables interactive changes without dimming the stars.
func (r *RatingEl) ReadOnly(ro any) *RatingEl {
	r.readOnlyFn.Set(anyBoolGetter(ro))
	return r
}

// Disabled disables interactive changes and dims the stars.
func (r *RatingEl) Disabled(d any) *RatingEl {
	r.disabledFn.Set(anyBoolGetter(d))
	return r
}

// Size sets the star icon size preset (SizeSM=16, SizeMD=20, SizeLG=26).
func (r *RatingEl) Size(sz ControlSize) *RatingEl {
	r.size.Set(sz)
	return r
}

// Color overrides the filled star color.
func (r *RatingEl) Color(c s.Color) *RatingEl {
	r.customCol.Set(c)
	r.hasCustom.Set(c.IsSet())
	return r
}

// Icons replaces the empty and filled SVGs (for example hearts or thumbs).
func (r *RatingEl) Icons(empty, filled *ui.SVG) *RatingEl {
	if empty != nil {
		r.emptyIcon.Set(empty)
	}
	if filled != nil {
		r.filledIcon.Set(filled)
	}
	return r
}

// ShowValue displays a numeric caption beside the stars (e.g. "4 / 5").
func (r *RatingEl) ShowValue(show bool) *RatingEl {
	r.showValue.Set(show)
	return r
}

// FormatValue customizes the caption displayed when ShowValue(true) is set.
func (r *RatingEl) FormatValue(fn func(val float64, max int) string) *RatingEl {
	r.formatFn = fn
	return r
}

// Label sets the accessibility label for the rating slider.
func (r *RatingEl) Label(l any) *RatingEl {
	r.labelFn.Set(anyStringGetter(l))
	return r
}

// OnChange registers a callback for integer Rating changes.
func (r *RatingEl) OnChange(fn func(int)) *RatingEl {
	r.onChangeInt = fn
	return r
}

// OnChangeFloat registers a callback for HalfRating / float64 changes.
func (r *RatingEl) OnChangeFloat(fn func(float64)) *RatingEl {
	r.onChangeF64 = fn
	return r
}

// Element returns the root ui.Element.
func (r *RatingEl) Element() ui.Element {
	return r.root
}
