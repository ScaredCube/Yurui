package yui

import (
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

var eyeContourPath = ui.MustParsePath("M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0")

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func passwordEyeButtonMetrics(size ControlSize) (btnDim, iconDim, rad float32) {
	switch size {
	case SizeSM:
		return 20, 14, 4
	case SizeLG:
		return 26, 16, 6
	default:
		return 24, 15, 5
	}
}

func inputAffixMetrics(size ControlSize) (px, iconDim, gap float32) {
	switch size {
	case SizeSM:
		return 8, 13, 6
	case SizeLG:
		return 12, 16, 8
	default:
		return 10, 14, 6
	}
}

// InputEl is a fluent-builder single-line text input aligned with button and
// dropdown heights, with optional leading/trailing icons and text affixes.
type InputEl struct {
	box           ui.Element
	ti            *ui.TextInputElement
	size          *ui.Signal[ControlSize]
	invalidFn     *ui.Signal[func() bool]
	disabledFn    *ui.Signal[func() bool]
	readOnlyFn    *ui.Signal[func() bool]
	password      *ui.Signal[bool]
	revealToggle  *ui.Signal[bool]
	revealed      *ui.Signal[bool]
	clearable     *ui.Signal[bool]
	loadingFn     *ui.Signal[func() bool]
	shortcutFn    *ui.Signal[func() string]
	onClearFn     func()
	mono          *ui.Signal[bool]
	placeholderFn *ui.Signal[func() string]
	labelFn       *ui.Signal[func() string]
	leadIconFn    *ui.Signal[func() *ui.SVG]
	trailIconFn   *ui.Signal[func() *ui.SVG]
	prefixFn      *ui.Signal[func() string]
	suffixFn      *ui.Signal[func() string]
	invalid       *ui.Memo[bool]
	disabled      *ui.Memo[bool]
	readOnly      *ui.Memo[bool]
	masked        *ui.Memo[bool]
	showEyeBtn    *ui.Memo[bool]
	showClearBtn  *ui.Memo[bool]
	showShortcut  *ui.Memo[bool]
	isLoading     *ui.Memo[bool]
}

// Input creates a single-line text input bound to value.
func Input(value *ui.Signal[string]) *InputEl {
	in := &InputEl{
		size:          ui.NewSignal(SizeMD).OwnedWrite(),
		invalidFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		disabledFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		readOnlyFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		password:      ui.NewSignal(false).OwnedWrite(),
		revealToggle:  ui.NewSignal(true).OwnedWrite(),
		revealed:      ui.NewSignal(false).OwnedWrite(),
		clearable:     ui.NewSignal(false).OwnedWrite(),
		loadingFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		shortcutFn:    ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		mono:          ui.NewSignal(false).OwnedWrite(),
		placeholderFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		labelFn:       ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		leadIconFn:    ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		trailIconFn:   ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		prefixFn:      ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		suffixFn:      ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	in.invalid = ui.NewMemo(func() bool { return in.invalidFn.Get()() })
	in.disabled = ui.NewMemo(func() bool { return in.disabledFn.Get()() })
	in.readOnly = ui.NewMemo(func() bool { return in.readOnlyFn.Get()() })
	in.masked = ui.NewMemo(func() bool { return in.password.Get() && !in.revealed.Get() })
	in.showEyeBtn = ui.NewMemo(func() bool { return in.password.Get() && in.revealToggle.Get() })
	in.isLoading = ui.NewMemo(func() bool { return in.loadingFn.Get()() })
	in.showClearBtn = ui.NewMemo(func() bool {
		return in.clearable.Get() && !in.disabled.Get() && !in.readOnly.Get() && value != nil && value.Get() != ""
	})
	in.showShortcut = ui.NewMemo(func() bool {
		return in.shortcutFn.Get()() != "" && !in.showClearBtn.Get() && !in.showEyeBtn.Get() && (value == nil || value.Get() == "")
	})
	locSig := LocaleSignal()

	revealAnim := ui.AnimateTo(func() float32 {
		if in.revealed.Get() {
			return 1
		}
		return 0
	}, motion.PasswordReveal)

	tokSig := theme.Signal()
	affixFg := ui.NewMemo(func() s.Color {
		tok := tokSig.Get()
		if in.disabled.Get() {
			return tok.TextDisabled
		}
		return tok.TextSecondary
	})

	in.box = ui.Row()
	in.box.
		Disabled(in.disabled).
		Style(
			s.Align(s.Center),
			s.BorderWidth(1),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := in.size.Get()
				h := controlHeight(tok, sz)
				px, _, _ := inputAffixMetrics(sz)
				dis := in.disabled.Get()
				inv := in.invalid.Get()
				ro := in.readOnly.Get()
				foc := in.box.FocusWithin()

				bg := tok.BgSurface
				border := tok.BorderSubtle
				cur := s.CursorText

				if dis {
					bg = tok.BgMuted
					cur = s.CursorDefault
				} else if inv {
					border = tok.Danger
				} else if foc {
					border = tok.Accent
				}
				if ro && !dis {
					bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)
				}

				padAttr := s.PaddingX(px)
				if in.showEyeBtn.Get() || in.showClearBtn.Get() || in.showShortcut.Get() {
					padAttr = s.Padding(0, max(px-4, 4), 0, px)
				}

				base := s.Of(
					s.Height(h),
					padAttr,
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderColor(border),
					s.Cursor(cur),
				)
				if dis || inv || foc {
					return base
				}
				return s.Of(
					base,
					s.Hover(s.BorderColor(tok.BorderStrong)),
				)
			}),
		).
		OnClick(func() {
			if !in.disabled.Peek() && in.ti != nil && !in.ti.Focused() {
				in.ti.Focus()
			}
		}).
		Children(func() {
			ui.Show(in.isLoading, func() {
				var spinStart time.Time
				var lastFg s.Color
				spin := ui.Box().
					Style(
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							_, iconDim, gap := inputAffixMetrics(in.size.Get())
							return s.Of(s.Width(iconDim), s.Height(iconDim), s.MarginRight(gap))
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
						paintSpinnerArc(p, r, startDeg, spanDeg, 1.7, lastFg)
						p.AnimationFrame()
					})
				ui.Effect(func() {
					lastFg = affixFg.Get()
					spin.Repaint()
				})
			})

			ui.Show(func() bool { return !in.isLoading.Get() && in.leadIconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return in.leadIconFn.Get()() }).Style(
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						_, iconDim, gap := inputAffixMetrics(in.size.Get())
						return s.Of(s.Width(iconDim), s.Height(iconDim), s.MarginRight(gap), s.TextColor(affixFg.Get()))
					}),
				)
			})

			ui.Show(func() bool { return in.prefixFn.Get()() != "" }, func() {
				ui.Text(func() string { return in.prefixFn.Get()() }).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						sz := in.size.Get()
						_, _, gap := inputAffixMetrics(sz)
						font := ""
						if in.mono.Get() {
							font = tok.MonoFont()
						}
						return s.Of(s.FontSize(controlFontSize(tok, sz)), s.TextColor(affixFg.Get()), s.Font(font), s.MarginRight(gap))
					}),
				)
			})

			var animating bool
			var lastRevealT float32
			var lastVal string
			var lastSz ControlSize
			var lastDis, lastMono bool

			fieldWrap := ui.Box()
			fieldWrap.
				Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Overflow(s.Clip)).
				Children(func() {
					in.ti = ui.TextInputBase(value).
						Placeholder(func() string { return in.placeholderFn.Get()() }).
						Password(in.masked).
						InputMethod(func() bool { return !in.password.Get() }).
						ReadOnly(in.readOnly)
					in.ti.OnTextKey(func(ev ui.TextKey) bool {
						if ev.Key == ui.KeyEscape && in.clearable.Peek() && !in.disabled.Peek() && !in.readOnly.Peek() && value != nil && value.Peek() != "" {
							value.Set("")
							if in.onClearFn != nil {
								in.onClearFn()
							}
							return true
						}
						return false
					})
					in.ti.
						FocusRing(false).
						Disabled(in.disabled).
						Label(func() string { return in.labelFn.Get()() }).
						Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.MinWidth(0),
							ui.LiveOpacity(func() float32 {
								if in.password.Get() && !revealAnim.Settled() && value != nil && value.Get() != "" {
									return 0
								}
								return 1
							}),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fs := controlFontSize(tok, in.size.Get())
								fg := tok.TextPrimary
								if in.disabled.Get() {
									fg = tok.TextDisabled
								}
								font := ""
								if in.mono.Get() {
									font = tok.MonoFont()
								}
								return s.Of(
									s.FontSize(fs),
									s.TextColor(fg),
									s.PlaceholderColor(tok.TextDisabled),
									s.Font(font),
								)
							}),
						)
				}).
				DrawOver(func(p *ui.Painter, r ui.Rect) {
					if !animating || r.W <= 0 || r.H <= 0 {
						return
					}
					tok := tokSig.Peek()
					fs := controlFontSize(tok, lastSz)
					fg := tok.TextPrimary
					if lastDis {
						fg = tok.TextDisabled
					}
					font := ""
					if lastMono {
						font = tok.MonoFont()
					}
					st := s.Of(s.FontSize(fs), s.Font(font))
					plainLayout := p.ShapeText(lastVal, st, 0)
					dots := strings.Repeat("•", utf8.RuneCountInString(lastVal))
					dotsLayout := p.ShapeText(dots, st, 0)

					t := clamp01(lastRevealT)
					spanW := min(max(plainLayout.Width, dotsLayout.Width), r.W)
					sweepX := r.X + t*(spanW+6)

					plainY := r.Y + max((r.H-plainLayout.Height)/2, 0)
					dotsY := r.Y + max((r.H-dotsLayout.Height)/2, 0)

					leftW := max(sweepX-r.X, 0)
					if leftW > 0.5 {
						p.Clip(ui.Rect{X: r.X, Y: r.Y, W: leftW, H: r.H}, 0, func() {
							p.Text(plainLayout, r.X, plainY+(1-t)*2.5, fg.Alpha(0.35+0.65*t))
						})
					}
					rightW := max(r.X+r.W-sweepX, 0)
					if rightW > 0.5 {
						p.Clip(ui.Rect{X: sweepX, Y: r.Y, W: rightW, H: r.H}, 0, func() {
							p.Text(dotsLayout, r.X, dotsY-t*2.5, fg.Alpha(0.35+0.65*(1-t)))
						})
					}

					beam := 4 * t * (1 - t)
					if beam > 0.01 && sweepX >= r.X && sweepX <= r.X+r.W {
						p.Fill(ui.Rect{X: sweepX - 5, Y: r.Y + 3, W: 10, H: max(r.H-6, 0)}, tok.Accent.Alpha(0.14*beam), 3)
						fh := min(max(r.H-10, 4), fs+4)
						p.Fill(ui.Rect{X: sweepX - 0.75, Y: r.Y + (r.H-fh)/2, W: 1.5, H: fh}, tok.Accent.Alpha(0.65*beam), 1)
					}
				})

			ui.Effect(func() {
				isPwd := in.password.Get()
				if !isPwd {
					if animating {
						animating = false
						fieldWrap.Repaint()
					}
					return
				}
				tokSig.Get()
				lastRevealT = revealAnim.Get()
				settled := revealAnim.Settled()
				if value != nil {
					lastVal = value.Get()
				} else {
					lastVal = ""
				}
				lastSz = in.size.Get()
				lastDis = in.disabled.Get()
				lastMono = in.mono.Get()
				animating = !settled && lastVal != ""
				fieldWrap.Repaint()
			})

			ui.Show(func() bool { return in.suffixFn.Get()() != "" }, func() {
				ui.Text(func() string { return in.suffixFn.Get()() }).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						sz := in.size.Get()
						_, _, gap := inputAffixMetrics(sz)
						font := ""
						if in.mono.Get() {
							font = tok.MonoFont()
						}
						return s.Of(s.FontSize(controlFontSize(tok, sz)), s.TextColor(affixFg.Get()), s.Font(font), s.MarginLeft(gap))
					}),
				)
			})

			ui.Show(in.showEyeBtn, func() {
				eyeHovered := ui.NewSignal(false)
				btn := ui.ButtonBase()
				btn.
					Disabled(in.disabled).
					Label(func() string {
						if in.revealed.Get() {
							return "Hide password"
						}
						return "Show password"
					}).
					OnHover(func(h bool) { eyeHovered.Set(h) }).
					OnClick(func() {
						if !in.disabled.Peek() {
							in.revealed.Set(!in.revealed.Peek())
						}
					}).
					Style(
						s.NoShrink(true),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.Origin(0.5, 0.5),
						motion.ColorTransition(),
						ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true}),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							sz := in.size.Get()
							_, _, gap := inputAffixMetrics(sz)
							btnDim, _, rad := passwordEyeButtonMetrics(sz)
							dis := in.disabled.Get()
							hov := eyeHovered.Get()

							bg := s.Color{}
							cur := s.CursorPointer
							if dis {
								cur = s.CursorDefault
							} else if hov {
								bg = tok.BgHover
							}

							attrs := s.Of(
								s.Width(btnDim),
								s.Height(btnDim),
								s.Radius(rad),
								s.MarginLeft(max(gap-2, 2)),
								s.Background(bg),
								s.Cursor(cur),
							)
							if dis {
								return attrs
							}
							return s.Of(attrs, s.Pressed(s.Scale(0.90)))
						}),
					).
					Children(func() {
						var eyeT float32
						var eyeDis, eyeHov, eyeRo bool

						iconBox := ui.Box()
						iconBox.
							Style(
								s.NoShrink(true),
								s.Dynamic(func() s.Attr {
									_, iconDim, _ := passwordEyeButtonMetrics(in.size.Get())
									return s.Of(s.Width(iconDim), s.Height(iconDim))
								}),
							).
							Draw(func(p *ui.Painter, r ui.Rect) {
								tok := tokSig.Peek()
								dim := min(r.W, r.H)
								if dim <= 0 {
									return
								}
								sc := dim / 24
								ox := r.X + (r.W-24*sc)/2
								oy := r.Y + (r.H-24*sc)/2

								t := clamp01(eyeT)
								slashT := 1 - t

								fg := tok.TextSecondary
								if eyeDis {
									fg = tok.TextDisabled
								} else if eyeHov {
									fg = tok.TextPrimary
								}

								bg := tok.BgSurface
								if eyeDis {
									bg = tok.BgMuted
								} else if eyeHov {
									bg = tok.BgHover
								} else if eyeRo {
									bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)
								}

								lidScaleY := float32(0.86 + 0.14*t)
								cx := r.X + r.W/2
								cy := r.Y + r.H/2
								xf := ui.Translation(-12, -12).Then(ui.Scaling(sc, sc*lidScaleY)).Then(ui.Translation(cx, cy))
								p.Transform(xf, func() {
									p.StrokePath(eyeContourPath, 2.0, fg)
								})

								pr := (2.2 + 0.8*t) * sc
								p.Border(ui.Rect{X: cx - pr, Y: cy - pr, W: pr * 2, H: pr * 2}, fg, max(2.0*sc, 1.25), pr)

								if slashT > 0.02 {
									x0 := ox + 3*sc
									y0 := oy + 3*sc
									x1 := ox + (3+18*slashT)*sc
									y1 := oy + (3+18*slashT)*sc

									var slash ui.Path
									slash.MoveTo(x0, y0).LineTo(x1, y1)
									p.StrokePath(&slash, max(3.6*sc, 2.8), bg)
									p.StrokePath(&slash, max(2.0*sc, 1.35), fg)
								}
							})

						ui.Effect(func() {
							tokSig.Get()
							eyeT = revealAnim.Get()
							eyeDis = in.disabled.Get()
							eyeHov = eyeHovered.Get()
							eyeRo = in.readOnly.Get()
							iconBox.Repaint()
						})
					})

				Tooltip(btn, func() string {
					if in.revealed.Get() {
						return "Hide password"
					}
					return "Show password"
				})
			})

			ui.Show(in.showClearBtn, func() {
				clearBtn := ui.ButtonBase()
				clearBtn.
					TabStop(false).
					Label(func() string { return locSig.Get().ClearSearch }).
					OnClick(func() {
						if value == nil || in.disabled.Peek() || in.readOnly.Peek() {
							return
						}
						value.Set("")
						if in.onClearFn != nil {
							in.onClearFn()
						}
						if in.ti != nil {
							in.ti.Focus()
						}
					}).
					Style(
						s.NoShrink(true),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.Origin(0.5, 0.5),
						motion.ColorTransition(),
						ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true}),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							sz := in.size.Get()
							_, _, gap := inputAffixMetrics(sz)
							btnDim, _, rad := passwordEyeButtonMetrics(sz)
							return s.Of(
								s.Width(btnDim),
								s.Height(btnDim),
								s.Radius(rad),
								s.MarginLeft(max(gap-2, 2)),
								s.Background(s.Transparent),
								s.Cursor(s.CursorPointer),
								s.Hover(s.Background(tok.BgHover)),
								s.Pressed(s.Scale(0.88)),
							)
						}),
					).
					Children(func() {
						ui.Icon(IconClose()).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								_, iconDim, _ := passwordEyeButtonMetrics(in.size.Get())
								d := max(iconDim-2, 11)
								return s.Of(s.Width(d), s.Height(d), s.TextColor(tokSig.Get().TextSecondary))
							}),
						)
					})
				Tooltip(clearBtn, func() string { return locSig.Get().ClearSearch })
			})

			ui.Show(in.showShortcut, func() {
				ui.Box().Style(s.NoShrink(true), s.MarginLeft(6)).Children(func() {
					Kbd(func() string { return in.shortcutFn.Get()() })
				})
			})

			ui.Show(func() bool { return in.trailIconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return in.trailIconFn.Get()() }).Style(
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						_, iconDim, gap := inputAffixMetrics(in.size.Get())
						return s.Of(s.Width(iconDim), s.Height(iconDim), s.MarginLeft(gap), s.TextColor(affixFg.Get()))
					}),
				)
			})
		})

	var lastDis, lastInv bool
	in.box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if in.ti == nil || !in.ti.FocusVisible() || lastDis {
			return
		}
		tok := tokSig.Peek()
		ring := tok.FocusRing
		if lastInv {
			ring = tok.Danger.Alpha(0.40)
		}
		ringRad := tok.Radius.Control + 2
		p.Border(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, ring, 2, ringRad)
	})

	ui.Effect(func() {
		tokSig.Get()
		lastDis = in.disabled.Get()
		lastInv = in.invalid.Get()
		if in.ti != nil {
			in.ti.FocusVisible()
		}
		in.box.Repaint()
	})

	return in
}

// Icon mounts a leading SVG icon inside the input before any prefix and text.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
func (in *InputEl) Icon(icon any) *InputEl {
	in.leadIconFn.Set(svgGetter(icon))
	return in
}

// TrailingIcon mounts a trailing SVG icon inside the input after the text and any suffix.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
func (in *InputEl) TrailingIcon(icon any) *InputEl {
	in.trailIconFn.Set(svgGetter(icon))
	return in
}

// Prefix displays a muted leading text affix inside the input (such as "$" or "https://").
// Passing "" clears it.
func (in *InputEl) Prefix(text any) *InputEl {
	in.prefixFn.Set(anyStringGetter(text))
	return in
}

// Suffix displays a muted trailing text affix inside the input (such as "ms" or "px").
// Passing "" clears it.
func (in *InputEl) Suffix(text any) *InputEl {
	in.suffixFn.Set(anyStringGetter(text))
	return in
}

// Size sets the input height and typography preset.
func (in *InputEl) Size(sz ControlSize) *InputEl {
	in.size.Set(sz)
	return in
}

// Placeholder sets the placeholder text shown when empty.
// Accepts string, func() string, or ui.Reader[string].
func (in *InputEl) Placeholder(p any) *InputEl {
	in.placeholderFn.Set(anyStringGetter(p))
	return in
}

// Label sets the accessibility label of the input.
// Accepts string, func() string, or ui.Reader[string].
func (in *InputEl) Label(l any) *InputEl {
	in.labelFn.Set(anyStringGetter(l))
	return in
}

// PasswordInput creates a single-line password input with an animated
// dot-to-plaintext reveal toggle bound to value.
func PasswordInput(value *ui.Signal[string]) *InputEl {
	return Input(value).Password()
}

// SearchInput creates a single-line search field with a leading search icon,
// one-click clear button, Escape-to-clear behavior (bubbling Escape when empty),
// search accessibility role, and localized default placeholder.
func SearchInput(query *ui.Signal[string]) *InputEl {
	locSig := LocaleSignal()
	return Input(query).
		Icon(IconSearch()).
		Clearable(true).
		SearchRole().
		Placeholder(func() string { return locSig.Get().SearchPlaceholder })
}

// Clearable enables a trailing clear (×) button and Escape-to-clear behavior
// whenever the input contains non-empty text.
func (in *InputEl) Clearable(on bool) *InputEl {
	in.clearable.Set(on)
	return in
}

// SearchRole marks the underlying text input with search semantics for assistive technology.
func (in *InputEl) SearchRole() *InputEl {
	if in.ti != nil {
		in.ti.Search()
	}
	return in
}

// Loading replaces the leading icon with an inline breathing spinner while async
// search or validation is running. Accepts bool, func() bool, or ui.Reader[bool].
func (in *InputEl) Loading(l any) *InputEl {
	in.loadingFn.Set(anyBoolGetter(l))
	return in
}

// Shortcut displays a compact Kbd hint on the right side while the input is empty
// (automatically hidden once the user types or the clear button is shown).
func (in *InputEl) Shortcut(text any) *InputEl {
	in.shortcutFn.Set(anyStringGetter(text))
	return in
}

// OnClear registers a callback invoked when the input is cleared via the clear
// button or the Escape key.
func (in *InputEl) OnClear(fn func()) *InputEl {
	in.onClearFn = fn
	return in
}

// Password masks entered characters and enables the animated reveal toggle.
func (in *InputEl) Password() *InputEl {
	in.password.Set(true)
	return in
}

// RevealToggle shows or hides the animated eye toggle button on password inputs.
func (in *InputEl) RevealToggle(show bool) *InputEl {
	in.revealToggle.Set(show)
	return in
}

// Revealed reports whether a password input is currently displaying plaintext.
func (in *InputEl) Revealed() bool {
	return in.revealed.Get()
}

// SetRevealed smoothly animates a password input between masked dots and plaintext.
func (in *InputEl) SetRevealed(show bool) *InputEl {
	in.revealed.Set(show)
	return in
}

// Invalid marks the input with an error border and danger focus ring.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InputEl) Invalid(bad any) *InputEl {
	in.invalidFn.Set(anyBoolGetter(bad))
	return in
}

// Disabled disables editing and dims the input surface.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InputEl) Disabled(d any) *InputEl {
	in.disabledFn.Set(anyBoolGetter(d))
	return in
}

// Focus gives keyboard focus to the underlying text input.
func (in *InputEl) Focus(options ...ui.FocusOptions) *InputEl {
	if !in.disabled.Peek() && in.ti != nil {
		in.ti.Focus(options...)
	}
	return in
}

// Focused reports whether the underlying text input currently has keyboard focus.
func (in *InputEl) Focused() bool {
	return !in.disabled.Peek() && in.ti != nil && in.ti.Focused()
}

// Width fixes the input width in DIPs.
func (in *InputEl) Width(w float32) *InputEl {
	in.box.Style(s.Width(w))
	return in
}

// FillWidth stretches the input to fill its parent's width.
func (in *InputEl) FillWidth() *InputEl {
	in.box.Style(s.Width(s.Fill))
	return in
}

// Grow sets the flex grow factor of the input.
func (in *InputEl) Grow(f float32) *InputEl {
	in.box.Style(s.Grow(f))
	return in
}

// Monospace switches the input text to a monospace font (ideal for URLs and tokens).
func (in *InputEl) Monospace() *InputEl {
	in.mono.Set(true)
	return in
}

// ReadOnly makes the input non-editable while keeping text selectable and readable.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InputEl) ReadOnly(ro any) *InputEl {
	in.readOnlyFn.Set(anyBoolGetter(ro))
	return in
}

// OnChange registers a callback invoked whenever the input text changes.
func (in *InputEl) OnChange(fn func()) *InputEl {
	if in.ti != nil {
		in.ti.OnChange(fn)
	}
	return in
}

// OnSubmit registers a callback invoked when Enter is pressed while the input has focus.
func (in *InputEl) OnSubmit(fn func()) *InputEl {
	if in.ti != nil {
		in.ti.OnSubmit(fn)
	}
	return in
}

// Element returns the underlying container ui.Element.
func (in *InputEl) Element() ui.Element {
	return in.box
}
