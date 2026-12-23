package yui

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// NumberInputStyle selects the step button layout for NumberInput.
type NumberInputStyle uint8

const (
	// NumberInputStacked shows compact up/down chevron buttons on the trailing edge.
	NumberInputStacked NumberInputStyle = iota
	// NumberInputStepper shows balanced minus/plus buttons flanking the value.
	NumberInputStepper
)

// NumberInputEl is a numeric input with min/max clamping, step precision,
// keyboard ArrowUp/ArrowDown stepping, and optional inline unit suffix.
type NumberInputEl struct {
	box        ui.Element
	ti         *ui.TextInputElement
	value      *ui.Signal[float64]
	min        float64
	max        float64
	step       float64
	style      *ui.Signal[NumberInputStyle]
	size       *ui.Signal[ControlSize]
	disabledFn *ui.Signal[func() bool]
	invalidFn  *ui.Signal[func() bool]
	prefixFn   *ui.Signal[func() string]
	suffixFn   *ui.Signal[func() string]
	labelFn    *ui.Signal[func() string]
	disabled   *ui.Memo[bool]
	invalid    *ui.Memo[bool]
	onChangeFn func(float64)
}

func stepDecimals(step float64) int {
	if step <= 0 {
		return 0
	}
	s := strconv.FormatFloat(step, 'f', -1, 64)
	if idx := strings.IndexByte(s, '.'); idx >= 0 {
		return len(s) - idx - 1
	}
	return 0
}

func clampStepValue(v, lo, hi, step float64) float64 {
	if step > 0 {
		dec := stepDecimals(step)
		pow := math.Pow10(dec)
		v = math.Round(v*pow) / pow
	}
	if v < lo {
		v = lo
	}
	if v > hi {
		v = hi
	}
	return v
}

func formatStepValue(v float64, step float64) string {
	dec := stepDecimals(step)
	if dec == 0 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	return strconv.FormatFloat(v, 'f', dec, 64)
}

// NumberInput creates a numeric input bound to value, clamped to [lo, hi] with step.
func NumberInput(value *ui.Signal[float64], lo, hi, step float64) *NumberInputEl {
	if hi < lo {
		lo, hi = hi, lo
	}
	if step <= 0 {
		step = 1
	}
	locSig := LocaleSignal()
	tokSig := theme.Signal()

	initText := "0"
	if value != nil {
		initText = formatStepValue(clampStepValue(value.Peek(), lo, hi, step), step)
	}
	textSig := ui.NewSignal(initText)
	editing := false

	// Directional micro-roll state for step/arrow number transitions.
	var tickActive bool
	var tickStart time.Time
	var tickPrev, tickNext string
	var tickDir float32 // +1 increasing (roll up), -1 decreasing (roll down)

	ni := &NumberInputEl{
		value:      value,
		min:        lo,
		max:        hi,
		step:       step,
		style:      ui.NewSignal(NumberInputStacked).OwnedWrite(),
		size:       ui.NewSignal(SizeMD).OwnedWrite(),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		invalidFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		prefixFn:   ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		suffixFn:   ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		labelFn:    ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	ni.disabled = ui.NewMemo(func() bool { return ni.disabledFn.Get()() })
	ni.invalid = ui.NewMemo(func() bool { return ni.invalidFn.Get()() })

	// Sync external signal changes into text representation when not actively editing.
	ui.Watch(func() float64 {
		if value == nil {
			return 0
		}
		return value.Get()
	}, func(v, _ float64) {
		if value == nil || editing {
			return
		}
		formatted := formatStepValue(clampStepValue(v, ni.min, ni.max, ni.step), ni.step)
		if textSig.Peek() != formatted {
			textSig.Set(formatted)
		}
	})

	triggerTick := func(prev, next string, dir float32) {
		if prev == next || dir == 0 {
			return
		}
		tickPrev = prev
		tickNext = next
		tickDir = dir
		tickStart = time.Time{}
		tickActive = true
		if ni.ti != nil {
			ni.ti.Repaint()
		}
	}

	commitValue := func(next float64, animate bool) {
		if ni.disabled.Peek() || value == nil {
			return
		}
		prevVal := value.Peek()
		prevStr := textSig.Peek()
		c := clampStepValue(next, ni.min, ni.max, ni.step)
		nextStr := formatStepValue(c, ni.step)
		value.Set(c)
		textSig.Set(nextStr)
		if animate && math.Abs(c-prevVal) > 1e-9 {
			dir := float32(1)
			if c < prevVal {
				dir = -1
			}
			triggerTick(prevStr, nextStr, dir)
		}
		if ni.onChangeFn != nil {
			ni.onChangeFn(c)
		}
	}

	stepBy := func(delta float64) {
		if ni.disabled.Peek() || value == nil {
			return
		}
		base := value.Peek()
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(textSig.Peek()), 64); err == nil {
			base = parsed
		}
		commitValue(base+delta, true)
	}

	canDec := ui.NewMemo(func() bool {
		if ni.disabled.Get() || value == nil {
			return false
		}
		return value.Get() > ni.min+1e-9
	})
	canInc := ui.NewMemo(func() bool {
		if ni.disabled.Get() || value == nil {
			return false
		}
		return value.Get() < ni.max-1e-9
	})

	ni.box = ui.Row()
	ni.box.
		Disabled(ni.disabled).
		Style(
			s.Align(s.Center),
			s.BorderWidth(1),
			s.Overflow(s.Clip),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := ni.size.Get()
				h := controlHeight(tok, sz)
				dis := ni.disabled.Get()
				inv := ni.invalid.Get()
				foc := ni.box.FocusWithin()

				bg := tok.BgSurface
				border := tok.BorderSubtle
				if dis {
					bg = tok.BgMuted
				} else if inv {
					border = tok.Danger
				} else if foc {
					border = tok.Accent
				}
				base := s.Of(
					s.Height(h),
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderColor(border),
				)
				if dis || inv || foc {
					return base
				}
				return s.Of(base, s.Hover(s.BorderColor(tok.BorderStrong)))
			}),
		).
		Children(func() {
			// Stepper mode: leading minus button
			ui.Show(func() bool { return ni.style.Get() == NumberInputStepper }, func() {
				ui.ButtonBase().
					TabStop(false).
					Disabled(func() bool { return !canDec.Get() }).
					Label(func() string { return locSig.Get().Decrease }).
					OnClick(func() { stepBy(-ni.step) }).
					Style(
						s.NoShrink(true),
						s.Height(s.Fill),
						s.Align(s.Center),
						s.Justify(s.Center),
						motion.ColorTransition(),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							h := controlHeight(tok, ni.size.Get())
							en := canDec.Get()
							cur := s.CursorDefault
							if en {
								cur = s.CursorPointer
							}
							base := s.Of(
								s.Width(h-2),
								s.BorderWidth(0, 1, 0, 0),
								s.BorderColor(tok.BorderSubtle),
								s.Background(s.Transparent),
								s.Cursor(cur),
							)
							if !en {
								return base
							}
							return s.Of(base, s.Hover(s.Background(tok.BgHover)), s.Pressed(s.Background(tok.BgPressed)))
						}),
					).
					Children(func() {
						ui.Icon(IconMinus()).Style(s.Width(13), s.Height(13), s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							if !canDec.Get() {
								return s.TextColor(tok.TextDisabled)
							}
							return s.TextColor(tok.TextSecondary)
						}))
					})
			})

			ui.Row().
				Style(
					s.Grow(1),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						px, _, _ := inputAffixMetrics(ni.size.Get())
						if ni.style.Get() == NumberInputStepper {
							return s.Of(s.PaddingX(8), s.Justify(s.Center))
						}
						return s.Padding(0, 6, 0, px)
					}),
				).
				OnClick(func() {
					if !ni.disabled.Peek() && ni.ti != nil && !ni.ti.Focused() {
						ni.ti.Focus()
					}
				}).
				Children(func() {
					ui.Show(func() bool { return ni.prefixFn.Get()() != "" }, func() {
						ui.Text(func() string { return ni.prefixFn.Get()() }).Style(
							s.SingleLine(true),
							s.FontWeight(400),
							s.NoShrink(true),
							s.AlignSelf(s.Center),
							s.MarginRight(4),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fg := tok.TextSecondary
								if ni.disabled.Get() {
									fg = tok.TextDisabled
								}
								return s.Of(s.FontSize(controlFontSize(tok, ni.size.Get())), s.Font(tok.MonoFont()), s.TextColor(fg))
							}),
						)
					})

					ni.ti = ui.TextInputBase(textSig)
					ni.ti.
						InputMethod(false).
						FocusRing(false).
						Disabled(ni.disabled).
						Label(func() string { return ni.labelFn.Get()() })
					ni.ti.OnChange(func() {
						editing = true
						raw := strings.TrimSpace(textSig.Peek())
						if raw == "" || raw == "-" {
							return
						}
						if parsed, err := strconv.ParseFloat(raw, 64); err == nil {
							if value != nil {
								c := clampStepValue(parsed, ni.min, ni.max, ni.step)
								value.Set(c)
								if ni.onChangeFn != nil {
									ni.onChangeFn(c)
								}
							}
						}
					})
					ni.ti.OnSubmit(func() {
						editing = false
						if parsed, err := strconv.ParseFloat(strings.TrimSpace(textSig.Peek()), 64); err == nil {
							commitValue(parsed, false)
						} else if value != nil {
							textSig.Set(formatStepValue(clampStepValue(value.Peek(), ni.min, ni.max, ni.step), ni.step))
						}
					})
					ni.ti.OnTextKey(func(ev ui.TextKey) bool {
						if ni.disabled.Peek() {
							return false
						}
						switch ev.Key {
						case ui.KeyUp:
							stepBy(ni.step)
							return true
						case ui.KeyDown:
							stepBy(-ni.step)
							return true
						case ui.KeyHome:
							commitValue(ni.min, true)
							return true
						case ui.KeyEnd:
							commitValue(ni.max, true)
							return true
						}
						return false
					})
					ni.ti.OnFocus(func(foc bool) {
						if !foc {
							editing = false
							if parsed, err := strconv.ParseFloat(strings.TrimSpace(textSig.Peek()), 64); err == nil {
								commitValue(parsed, false)
							} else if value != nil {
								textSig.Set(formatStepValue(clampStepValue(value.Peek(), ni.min, ni.max, ni.step), ni.step))
							}
						}
					})
					ni.ti.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if !tickActive || r.W <= 0 || r.H <= 0 {
							return
						}
						now := p.Now()
						if tickStart.IsZero() {
							tickStart = now
						}
						const dur = 160 * time.Millisecond
						progress := float32(now.Sub(tickStart).Seconds() / dur.Seconds())
						if progress >= 1 {
							tickActive = false
							return
						}
						if progress < 0 {
							progress = 0
						}
						e := ui.EaseOut(progress)
						tok := tokSig.Peek()
						sz := ni.size.Peek()
						fs := controlFontSize(tok, sz)
						fg := tok.TextPrimary
						bg := tok.BgSurface
						if ni.disabled.Peek() {
							fg = tok.TextDisabled
							bg = tok.BgMuted
						}
						st := s.Of(s.FontSize(fs), s.Font(tok.MonoFont()))
						prevL := p.ShapeText(tickPrev, st, 0)
						nextL := p.ShapeText(tickNext, st, 0)

						hasSuffix := ni.suffixFn.Peek()() != ""
						isStepper := ni.style.Peek() == NumberInputStepper
						xFor := func(w float32) float32 {
							if isStepper && !hasSuffix {
								// Match TextInputBase caretRoom (1.5px) centering when aligned center.
								return r.X + max((r.W-1.5-w)/2, 0)
							}
							return r.X
						}

						offset := float32(8)
						baseY := r.Y + max((r.H-nextL.Height)/2, 0)
						prevRunes := []rune(tickPrev)
						nextRunes := []rune(tickNext)

						if len(prevRunes) == len(nextRunes) && len(nextRunes) > 0 {
							startX := xFor(nextL.Width)
							// Keep unchanged digits untouched (rendered natively by ni.ti at opacity 1).
							// Mask and roll only the columns whose runes actually changed.
							for i := range nextRunes {
								if prevRunes[i] == nextRunes[i] {
									continue
								}
								colX := startX
								if i > 0 {
									colX += p.ShapeText(string(nextRunes[:i]), st, 0).Width
								}
								pGl := p.ShapeText(string(prevRunes[i]), st, 0)
								nGl := p.ShapeText(string(nextRunes[i]), st, 0)
								colW := max(pGl.Width, nGl.Width)
								slot := ui.Rect{X: colX - 0.5, Y: r.Y + 1, W: colW + 1, H: max(r.H-2, 0)}
								p.Clip(slot, 0, func() {
									p.Fill(slot, bg, 0)
									p.Text(pGl, colX, baseY-tickDir*offset*e, fg.Alpha(1-e))
									p.Text(nGl, colX, baseY+tickDir*offset*(1-e), fg.Alpha(e))
								})
							}
							p.AnimationFrame()
							return
						}

						p.Clip(r, 0, func() {
							p.Fill(r, bg, 0)
							prevY := r.Y + max((r.H-prevL.Height)/2, 0) - tickDir*offset*e
							nextY := baseY + tickDir*offset*(1-e)
							p.Text(prevL, xFor(prevL.Width), prevY, fg.Alpha(1-e))
							p.Text(nextL, xFor(nextL.Width), nextY, fg.Alpha(e))
						})
						p.AnimationFrame()
					})
					ni.ti.Style(
						s.Height(s.Fill),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							fs := controlFontSize(tok, ni.size.Get())
							fg := tok.TextPrimary
							if ni.disabled.Get() {
								fg = tok.TextDisabled
							}
							hasSuffix := ni.suffixFn.Get()() != ""
							isStepper := ni.style.Get() == NumberInputStepper
							align := s.Start
							if isStepper && !hasSuffix {
								align = s.Center
							}
							base := s.Of(
								s.FontSize(fs),
								s.TextColor(fg),
								s.Font(tok.MonoFont()),
								s.TextAlign(align),
							)
							if hasSuffix {
								runes := utf8.RuneCountInString(textSig.Get())
								if runes < 1 {
									runes = 1
								}
								w := float32(runes)*fs*0.64 + 6
								if w < 18 {
									w = 18
								}
								return s.Of(base, s.NoShrink(true), s.Width(w))
							}
							return s.Of(base, s.Grow(1), s.MinWidth(0))
						}),
					)

					ui.Show(func() bool { return ni.suffixFn.Get()() != "" }, func() {
						ui.Text(func() string { return ni.suffixFn.Get()() }).Style(
							s.SingleLine(true),
							s.FontWeight(400),
							s.NoShrink(true),
							s.AlignSelf(s.Center),
							s.MarginLeft(2),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fg := tok.TextSecondary
								if ni.disabled.Get() {
									fg = tok.TextDisabled
								}
								return s.Of(s.FontSize(controlFontSize(tok, ni.size.Get())), s.Font(tok.MonoFont()), s.TextColor(fg))
							}),
						)
						ui.Box().Style(s.Grow(1), s.MinWidth(0))
					})
				})

			// Stepper mode: trailing plus button
			ui.Show(func() bool { return ni.style.Get() == NumberInputStepper }, func() {
				ui.ButtonBase().
					TabStop(false).
					Disabled(func() bool { return !canInc.Get() }).
					Label(func() string { return locSig.Get().Increase }).
					OnClick(func() { stepBy(ni.step) }).
					Style(
						s.NoShrink(true),
						s.Height(s.Fill),
						s.Align(s.Center),
						s.Justify(s.Center),
						motion.ColorTransition(),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							h := controlHeight(tok, ni.size.Get())
							en := canInc.Get()
							cur := s.CursorDefault
							if en {
								cur = s.CursorPointer
							}
							base := s.Of(
								s.Width(h-2),
								s.BorderWidth(0, 0, 0, 1),
								s.BorderColor(tok.BorderSubtle),
								s.Background(s.Transparent),
								s.Cursor(cur),
							)
							if !en {
								return base
							}
							return s.Of(base, s.Hover(s.Background(tok.BgHover)), s.Pressed(s.Background(tok.BgPressed)))
						}),
					).
					Children(func() {
						ui.Icon(IconPlus()).Style(s.Width(13), s.Height(13), s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							if !canInc.Get() {
								return s.TextColor(tok.TextDisabled)
							}
							return s.TextColor(tok.TextSecondary)
						}))
					})
			})

			// Stacked mode: compact trailing up/down chevron column
			ui.Show(func() bool { return ni.style.Get() == NumberInputStacked }, func() {
				ui.Column().
					Style(
						s.Width(22),
						s.Height(s.Fill),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							return s.Of(s.BorderWidth(0, 0, 0, 1), s.BorderColor(tokSig.Get().BorderSubtle))
						}),
					).
					Children(func() {
						ui.ButtonBase().
							TabStop(false).
							Disabled(func() bool { return !canInc.Get() }).
							Label(func() string { return locSig.Get().Increase }).
							OnClick(func() { stepBy(ni.step) }).
							Style(
								s.Grow(1),
								s.Width(s.Fill),
								s.Align(s.Center),
								s.Justify(s.Center),
								motion.ColorTransition(),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									en := canInc.Get()
									cur := s.CursorDefault
									if en {
										cur = s.CursorPointer
									}
									base := s.Of(
										s.BorderWidth(0, 0, 1, 0),
										s.BorderColor(tok.BorderSubtle),
										s.Background(s.Transparent),
										s.Cursor(cur),
									)
									if !en {
										return base
									}
									return s.Of(base, s.Hover(s.Background(tok.BgHover)), s.Pressed(s.Background(tok.BgPressed)))
								}),
							).
							Children(func() {
								ui.Icon(IconChevronUp()).Style(s.Width(11), s.Height(11), s.Dynamic(func() s.Attr {
									if !canInc.Get() {
										return s.TextColor(tokSig.Get().TextDisabled)
									}
									return s.TextColor(tokSig.Get().TextSecondary)
								}))
							})

						ui.ButtonBase().
							TabStop(false).
							Disabled(func() bool { return !canDec.Get() }).
							Label(func() string { return locSig.Get().Decrease }).
							OnClick(func() { stepBy(-ni.step) }).
							Style(
								s.Grow(1),
								s.Width(s.Fill),
								s.Align(s.Center),
								s.Justify(s.Center),
								motion.ColorTransition(),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									en := canDec.Get()
									cur := s.CursorDefault
									if en {
										cur = s.CursorPointer
									}
									base := s.Of(s.Background(s.Transparent), s.Cursor(cur))
									if !en {
										return base
									}
									return s.Of(base, s.Hover(s.Background(tok.BgHover)), s.Pressed(s.Background(tok.BgPressed)))
								}),
							).
							Children(func() {
								ui.Icon(IconChevronDown()).Style(s.Width(11), s.Height(11), s.Dynamic(func() s.Attr {
									if !canDec.Get() {
										return s.TextColor(tokSig.Get().TextDisabled)
									}
									return s.TextColor(tokSig.Get().TextSecondary)
								}))
							})
					})
			})
		})

	return ni
}

// Layout switches between stacked trailing arrows and flanking minus/plus stepper buttons.
func (ni *NumberInputEl) Layout(st NumberInputStyle) *NumberInputEl {
	ni.style.Set(st)
	return ni
}

// Stepper is a convenience shorthand for Layout(NumberInputStepper).
func (ni *NumberInputEl) Stepper() *NumberInputEl {
	ni.style.Set(NumberInputStepper)
	return ni
}

// Size sets the input height and typography preset.
func (ni *NumberInputEl) Size(sz ControlSize) *NumberInputEl {
	ni.size.Set(sz)
	return ni
}

// Prefix displays a muted leading affix (for example "$").
func (ni *NumberInputEl) Prefix(p any) *NumberInputEl {
	ni.prefixFn.Set(anyStringGetter(p))
	return ni
}

// Suffix displays a muted trailing unit affix (for example "px", "ms", "%").
func (ni *NumberInputEl) Suffix(sf any) *NumberInputEl {
	ni.suffixFn.Set(anyStringGetter(sf))
	return ni
}

// Label sets the accessibility label for the input.
func (ni *NumberInputEl) Label(l any) *NumberInputEl {
	ni.labelFn.Set(anyStringGetter(l))
	return ni
}

// Disabled disables editing and dims the control.
func (ni *NumberInputEl) Disabled(d any) *NumberInputEl {
	ni.disabledFn.Set(anyBoolGetter(d))
	return ni
}

// Invalid marks the control with an error border.
func (ni *NumberInputEl) Invalid(inv any) *NumberInputEl {
	ni.invalidFn.Set(anyBoolGetter(inv))
	return ni
}

// Width fixes the control width in DIPs.
func (ni *NumberInputEl) Width(w float32) *NumberInputEl {
	ni.box.Style(s.Width(w))
	return ni
}

// FillWidth stretches the control to fill its parent width.
func (ni *NumberInputEl) FillWidth() *NumberInputEl {
	ni.box.Style(s.Width(s.Fill))
	return ni
}

// OnChange registers a callback invoked whenever the numeric value changes.
func (ni *NumberInputEl) OnChange(fn func(float64)) *NumberInputEl {
	ni.onChangeFn = fn
	return ni
}

// Element returns the underlying ui.Element.
func (ni *NumberInputEl) Element() ui.Element {
	return ni.box
}
