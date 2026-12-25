package yui

import (
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// SplitButtonEl joins a primary action button with a trailing menu trigger
// sharing height, surface styling, and a frosted action menu.
type SplitButtonEl struct {
	el             ui.Element
	actionBtn      ui.Element
	arrowBtn       ui.Element
	open           *ui.Signal[bool]
	variant        *ui.Signal[ButtonVariant]
	size           *ui.Signal[ControlSize]
	leadIconFn     *ui.Signal[func() *ui.SVG]
	disabledFn     *ui.Signal[func() bool]
	actionDisFn    *ui.Signal[func() bool]
	loadingFn      *ui.Signal[func() bool]
	disabled       *ui.Memo[bool]
	actionDisabled *ui.Memo[bool]
	clickFn        func()
}

// SplitButton creates a secondary split button with a primary click action and
// a trailing dropdown menu built with MenuScope.
func SplitButton[V ui.StringValue](label V, menu func(m *MenuScope)) *SplitButtonEl {
	return newSplitButton(label, VariantSecondary, menu)
}

// PrimarySplitButton creates a high-emphasis accent split button.
func PrimarySplitButton[V ui.StringValue](label V, menu func(m *MenuScope)) *SplitButtonEl {
	return newSplitButton(label, VariantPrimary, menu)
}

// DangerSplitButton creates a destructive split button.
func DangerSplitButton[V ui.StringValue](label V, menu func(m *MenuScope)) *SplitButtonEl {
	return newSplitButton(label, VariantDanger, menu)
}

func newSplitButton[V ui.StringValue](label V, variant ButtonVariant, menuFn func(m *MenuScope)) *SplitButtonEl {
	tokSig := theme.Signal()
	locSig := LocaleSignal()
	sb := &SplitButtonEl{
		open:        ui.NewSignal(false),
		variant:     ui.NewSignal(variant).OwnedWrite(),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		leadIconFn:  ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		actionDisFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		loadingFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
	}
	sb.disabled = ui.NewMemo(func() bool { return sb.disabledFn.Get()() })
	sb.actionDisabled = ui.NewMemo(func() bool {
		return sb.disabled.Get() || sb.actionDisFn.Get()() || sb.loadingFn.Get()()
	})

	ui.Watch(sb.disabled.Get, func(dis, _ bool) {
		if dis && sb.open.Peek() {
			sb.open.Set(false)
		}
	})

	pressed := ui.NewSignal(false).OwnedWrite()
	scale := ui.AnimateTo(func() float32 {
		return motion.SubtlePressScale(pressed.Get(), sb.disabled.Get())
	}, motion.Press)

	chevronDeg := ui.AnimateTo(func() float32 {
		if sb.open.Get() {
			return 180
		}
		return 0
	}, motion.TabSlide)

	sb.el = ui.Row().
		Role(ui.RoleGroup).
		Style(
			s.NoShrink(true),
			s.Align(s.Stretch),
			s.Overflow(s.Clip),
			s.Origin(0.5, 0.5),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				pal := resolveButtonPalette(tok, sb.variant.Get(), sb.disabled.Get())
				h := controlHeight(tok, sb.size.Get())
				return s.Of(
					s.Height(h),
					s.Radius(tok.Radius.Control),
					s.Background(pal.bg),
					s.BorderWidth(pal.bw),
					s.BorderColor(pal.border),
					s.Scale(scale.Get()),
				)
			}),
		).
		Children(func() {
			// Leading action segment.
			sb.actionBtn = ui.ButtonBase().
				FocusRing(true).
				FocusRingOffset(-1).
				Disabled(sb.actionDisabled).
				OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 && !sb.actionDisabled.Peek() {
							pressed.Set(true)
						}
					case ui.PointerRelease, ui.PointerCancel:
						pressed.Set(false)
					}
				}).
				OnClick(func() {
					if sb.clickFn != nil && !sb.actionDisabled.Peek() {
						sb.clickFn()
					}
				}).
				OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key == ui.KeyRight && ev.Mods == 0 {
						sb.arrowBtn.Focus()
						return true
					}
					if ev.Key == ui.KeyDown && ev.Mods == ui.Alt {
						if !sb.disabled.Peek() {
							sb.open.Set(true)
						}
						return true
					}
					return false
				}).
				Style(
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
					motion.ColorTransition(),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						sz := sb.size.Get()
						dis := sb.actionDisabled.Get()
						pal := resolveButtonPalette(tok, sb.variant.Get(), dis)
						_, gap := buttonIconDim(sz)
						px := controlPaddingX(sz)
						cur := s.CursorPointer
						if dis {
							cur = s.CursorDefault
						}
						return s.Of(
							s.Padding(0, px),
							s.Gap(gap),
							s.TextColor(pal.fg),
							s.Cursor(cur),
							s.Hover(s.Background(pal.hoverBg), s.TextColor(pal.hoverFg)),
							s.Pressed(s.Background(pal.pressBg), s.TextColor(pal.pressFg)),
						)
					}),
				).
				Children(func() {
					ui.Show(func() bool { return sb.loadingFn.Get()() }, func() {
						sp := Spinner().Size(SizeSM)
						ui.Effect(func() {
							pal := resolveButtonPalette(tokSig.Get(), sb.variant.Get(), sb.actionDisabled.Get())
							sp.Color(pal.fg)
						})
					})
					ui.Show(func() bool { return !sb.loadingFn.Get()() && sb.leadIconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return sb.leadIconFn.Get()() }).Style(s.Dynamic(func() s.Attr {
							dim, _ := buttonIconDim(sb.size.Get())
							return s.Of(s.Width(dim), s.Height(dim), s.NoShrink(true))
						}))
					})

					ui.Text(label).Style(
						s.SingleLine(true),
						s.FontWeight(500),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.FontSize(controlFontSize(tok, sb.size.Get()))
						}),
					)
				})

			// Vertical separator between segments.
			ui.Box().Style(
				s.Width(1),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					v := sb.variant.Get()
					col := tok.BorderSubtle
					if (v == VariantPrimary || v == VariantDanger) && !sb.disabled.Get() {
						col = tok.AccentText.Alpha(0.28)
					}
					return s.Of(s.Background(col), s.Margin(4, 0))
				}),
			)

			// Trailing menu trigger segment.
			sb.arrowBtn = ui.ButtonBase().
				Label(func() string { return locSig.Get().MoreOptions }).
				FocusRing(true).
				FocusRingOffset(-1).
				Disabled(sb.disabled).
				OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button == 0 && !sb.disabled.Peek() {
							pressed.Set(true)
						}
					case ui.PointerRelease, ui.PointerCancel:
						pressed.Set(false)
					}
				}).
				OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key == ui.KeyLeft && ev.Mods == 0 {
						sb.actionBtn.Focus()
						return true
					}
					return false
				}).
				Style(
					s.Align(s.Center),
					s.Justify(s.Center),
					s.NoShrink(true),
					motion.ColorTransition(),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						sz := sb.size.Get()
						dis := sb.disabled.Get()
						pal := resolveButtonPalette(tok, sb.variant.Get(), dis)
						w := float32(28)
						if sz == SizeSM {
							w = 24
						} else if sz == SizeLG {
							w = 34
						}
						cur := s.CursorPointer
						if dis {
							cur = s.CursorDefault
						}
						bg := s.Transparent
						if sb.open.Get() && !dis {
							bg = pal.pressBg
						}
						return s.Of(
							s.Width(w),
							s.Background(bg),
							s.TextColor(pal.fg),
							s.Cursor(cur),
							s.Hover(s.Background(pal.hoverBg), s.TextColor(pal.hoverFg)),
							s.Pressed(s.Background(pal.pressBg), s.TextColor(pal.pressFg)),
						)
					}),
				).
				Children(func() {
					ui.Icon(IconChevronDown()).Style(
						s.Origin(0.5, 0.5),
						s.Dynamic(func() s.Attr {
							dim := float32(13)
							if sb.size.Get() == SizeLG {
								dim = 15
							}
							return s.Of(s.Width(dim), s.Height(dim), s.Rotate(chevronDeg.Get()))
						}),
					)
				})

			parts := sb.arrowBtn.MenuBase(sb.open)
			parts.Popup(func(panel ui.Element) {
				frosted := ui.NewSignal(true).OwnedWrite()
				applyFrostedPanel(panel, tokSig, 14, 0.84, 0.78, func(tok theme.Tokens) float32 {
					return tok.Radius.Container
				})

				panel.Style(
					s.MinWidth(168),
					s.Padding(4),
					s.Gap(2),
					s.BorderWidth(1),
					motion.OverlayTransition(),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(
							s.Radius(tok.Radius.Container),
							s.Background(s.Transparent),
							s.BorderColor(frostedBorderColor(tok)),
							s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowSubtle}),
						)
					}),
				)

				if menuFn != nil {
					menuFn(&MenuScope{
						parts:   parts,
						panel:   panel,
						frosted: frosted,
						tokSig:  tokSig,
					})
				}
			}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
		})

	return sb
}

// Variant changes the visual variant of the split button.
func (s *SplitButtonEl) Variant(v ButtonVariant) *SplitButtonEl {
	s.variant.Set(v)
	return s
}

// Size sets the height preset (SizeSM, SizeMD, SizeLG).
func (s *SplitButtonEl) Size(sz ControlSize) *SplitButtonEl {
	s.size.Set(sz)
	return s
}

// Icon sets a leading SVG icon on the primary action segment.
func (s *SplitButtonEl) Icon(icon any) *SplitButtonEl {
	s.leadIconFn.Set(svgGetter(icon))
	return s
}

// Disabled disables both the primary action and menu trigger.
func (s *SplitButtonEl) Disabled(d any) *SplitButtonEl {
	s.disabledFn.Set(anyBoolGetter(d))
	return s
}

// ActionDisabled disables only the primary action segment while keeping the menu openable.
func (s *SplitButtonEl) ActionDisabled(d any) *SplitButtonEl {
	s.actionDisFn.Set(anyBoolGetter(d))
	return s
}

// Loading shows a spinner in the primary action segment and disables action clicks.
func (s *SplitButtonEl) Loading(l any) *SplitButtonEl {
	s.loadingFn.Set(anyBoolGetter(l))
	return s
}

// OnClick registers the handler for the leading action segment.
func (s *SplitButtonEl) OnClick(fn func()) *SplitButtonEl {
	s.clickFn = fn
	return s
}

// Element returns the underlying group ui.Element.
func (s *SplitButtonEl) Element() ui.Element {
	return s.el
}

// CopyButtonEl is a one-click copy trigger that writes text to the clipboard
// and briefly confirms with a check icon pop transition.
type CopyButtonEl struct {
	el          ui.Element
	variant     *ui.Signal[ButtonVariant]
	size        *ui.Signal[ControlSize]
	labelFn     *ui.Signal[func() string]
	copiedLblFn *ui.Signal[func() string]
	disabledFn  *ui.Signal[func() bool]
	disabled    *ui.Memo[bool]
	copied      *ui.Signal[bool]
	duration    time.Duration
	onCopy      func(string)
}

// CopyButton creates a button that copies text to the clipboard on click.
// Without .Label(...), it renders as a compact square icon button.
func CopyButton[V ui.StringValue](text V) *CopyButtonEl {
	getText := stringGetter(text)
	tokSig := theme.Signal()
	locSig := LocaleSignal()
	var ctxWeak weak.Pointer[ui.Context]
	if c := ui.Current(); c != nil {
		ctxWeak = weak.Make(c)
	}

	cb := &CopyButtonEl{
		variant:     ui.NewSignal(VariantGhost).OwnedWrite(),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		labelFn:     ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		copiedLblFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		copied:      ui.NewSignal(false).OwnedWrite(),
		duration:    1600 * time.Millisecond,
	}
	cb.disabled = ui.NewMemo(func() bool { return cb.disabledFn.Get()() })

	pressed := ui.NewSignal(false).OwnedWrite()
	scale := ui.AnimateTo(func() float32 {
		return motion.PressScale(pressed.Get(), cb.disabled.Get())
	}, motion.Press)

	popScale := ui.AnimateTo(func() float32 {
		if cb.copied.Get() {
			return 1.08
		}
		return 1.0
	}, motion.Pop)

	var cancelReset func()
	triggerCopy := func() {
		if cb.disabled.Peek() {
			return
		}
		val := getText()
		if c := ctxWeak.Value(); c != nil {
			c.Clipboard().SetText(val)
		} else if c := ui.Current(); c != nil {
			c.Clipboard().SetText(val)
		}
		cb.copied.Set(true)
		if cancelReset != nil {
			cancelReset()
			cancelReset = nil
		}
		dur := cb.duration
		if dur <= 0 {
			dur = 1600 * time.Millisecond
		}
		if c := ctxWeak.Value(); c != nil {
			cancelReset = c.After(dur, func() {
				cancelReset = nil
				cb.copied.Set(false)
			})
		}
		if cb.onCopy != nil {
			cb.onCopy(val)
		}
	}

	hasText := ui.NewMemo(func() bool { return cb.labelFn.Get()() != "" })

	cb.el = ui.ButtonBase().
		Label(func() string {
			if cb.copied.Get() {
				if custom := cb.copiedLblFn.Get()(); custom != "" {
					return custom
				}
				return locSig.Get().Copied
			}
			if custom := cb.labelFn.Get()(); custom != "" {
				return custom
			}
			return locSig.Get().Copy
		}).
		FocusRing(true).
		FocusRingOffset(1).
		Disabled(cb.disabled).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 && !cb.disabled.Peek() {
					pressed.Set(true)
				}
			case ui.PointerRelease, ui.PointerCancel:
				pressed.Set(false)
			}
		}).
		OnClick(triggerCopy).
		Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Origin(0.5, 0.5),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := cb.size.Get()
				dis := cb.disabled.Get()
				isCopied := cb.copied.Get()
				cur := s.CursorPointer
				if dis {
					cur = s.CursorDefault
				}
				if !hasText.Get() {
					dim, _ := iconButtonDim(sz)
					pal := resolveIconButtonPalette(tok, cb.variant.Get(), false, dis)
					fg := pal.fg
					hoverFg := pal.hoverFg
					if isCopied && !dis {
						fg = tok.Success
						hoverFg = tok.Success
					}
					return s.Of(
						s.Width(dim),
						s.Height(dim),
						s.Radius(tok.Radius.Control),
						s.Background(pal.bg),
						s.BorderWidth(pal.bw),
						s.BorderColor(pal.border),
						s.TextColor(fg),
						s.Cursor(cur),
						s.Scale(scale.Get()),
						s.Hover(s.Background(pal.hoverBg), s.BorderColor(pal.hoverBorder), s.TextColor(hoverFg)),
						s.Pressed(s.Background(pal.pressBg), s.BorderColor(pal.pressBorder), s.TextColor(hoverFg)),
					)
				}

				pal := resolveButtonPalette(tok, cb.variant.Get(), dis)
				h := controlHeight(tok, sz)
				_, gap := buttonIconDim(sz)
				px := controlPaddingX(sz)
				return s.Of(
					s.Height(h),
					s.Padding(0, px),
					s.Gap(gap),
					s.Radius(tok.Radius.Control),
					s.Background(pal.bg),
					s.BorderWidth(pal.bw),
					s.BorderColor(pal.border),
					s.TextColor(pal.fg),
					s.Cursor(cur),
					s.Scale(scale.Get()),
					s.Hover(s.Background(pal.hoverBg), s.BorderColor(pal.hoverBorder), s.TextColor(pal.hoverFg)),
					s.Pressed(s.Background(pal.pressBg), s.BorderColor(pal.pressBorder), s.TextColor(pal.pressFg)),
				)
			}),
		).
		Children(func() {
			ui.Icon(func() *ui.SVG {
				if cb.copied.Get() {
					return IconCheck()
				}
				return IconCopy()
			}).Style(
				s.NoShrink(true),
				s.Origin(0.5, 0.5),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					sz := cb.size.Get()
					var dim float32
					if !hasText.Get() {
						_, dim = iconButtonDim(sz)
					} else {
						dim, _ = buttonIconDim(sz)
					}
					attrs := []s.Attr{s.Width(dim), s.Height(dim), s.Scale(popScale.Get())}
					if cb.copied.Get() && !cb.disabled.Get() && cb.variant.Get() != VariantPrimary && cb.variant.Get() != VariantDanger {
						attrs = append(attrs, s.TextColor(tok.Success))
					}
					return s.Of(attrs...)
				}),
			)

			ui.Show(hasText.Get, func() {
				ui.Text(func() string {
					if cb.copied.Get() {
						if custom := cb.copiedLblFn.Get()(); custom != "" {
							return custom
						}
						return locSig.Get().Copied
					}
					return cb.labelFn.Get()()
				}).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.FontSize(controlFontSize(tok, cb.size.Get()))
					}),
				)
			})
		})

	return cb
}

// Variant changes the visual variant (defaults to VariantGhost for icon-only,
// or VariantSecondary when a Label is set if called explicitly).
func (c *CopyButtonEl) Variant(v ButtonVariant) *CopyButtonEl {
	c.variant.Set(v)
	return c
}

// Size sets the button size preset.
func (c *CopyButtonEl) Size(sz ControlSize) *CopyButtonEl {
	c.size.Set(sz)
	return c
}

// Label adds visible button text beside the copy icon.
func (c *CopyButtonEl) Label(label any) *CopyButtonEl {
	c.labelFn.Set(anyStringGetter(label))
	return c
}

// CopiedLabel overrides the temporary text shown after copying (defaults to Locale.Copied).
func (c *CopyButtonEl) CopiedLabel(label any) *CopyButtonEl {
	c.copiedLblFn.Set(anyStringGetter(label))
	return c
}

// Duration sets how long the copied confirmation state remains active (default 1.6s).
func (c *CopyButtonEl) Duration(d time.Duration) *CopyButtonEl {
	if d > 0 {
		c.duration = d
	}
	return c
}

// Disabled disables the copy button.
func (c *CopyButtonEl) Disabled(d any) *CopyButtonEl {
	c.disabledFn.Set(anyBoolGetter(d))
	return c
}

// OnCopy registers a callback invoked with the copied string.
func (c *CopyButtonEl) OnCopy(fn func(text string)) *CopyButtonEl {
	c.onCopy = fn
	return c
}

// Element returns the underlying ui.Element.
func (c *CopyButtonEl) Element() ui.Element {
	return c.el
}

// HoldToConfirmEl is a tactile confirmation button that requires holding down
// for a configured duration before invoking OnConfirm.
type HoldToConfirmEl struct {
	el            ui.Element
	variant       *ui.Signal[ButtonVariant]
	size          *ui.Signal[ControlSize]
	iconFn        *ui.Signal[func() *ui.SVG]
	holdingLblFn  *ui.Signal[func() string]
	disabledFn    *ui.Signal[func() bool]
	disabled      *ui.Memo[bool]
	duration      *ui.Signal[time.Duration]
	holding       *ui.Signal[bool]
	confirmed     *ui.Signal[bool]
	onConfirm     func()
}

// HoldToConfirm creates a button that fills smoothly while held and fires
// OnConfirm once the hold duration completes. Defaults to VariantDanger.
func HoldToConfirm[V ui.StringValue](label V) *HoldToConfirmEl {
	getLabel := stringGetter(label)
	tokSig := theme.Signal()
	locSig := LocaleSignal()

	hc := &HoldToConfirmEl{
		variant:      ui.NewSignal(VariantDanger).OwnedWrite(),
		size:         ui.NewSignal(SizeMD).OwnedWrite(),
		iconFn:       ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		holdingLblFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		disabledFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		duration:     ui.NewSignal(900 * time.Millisecond).OwnedWrite(),
		holding:      ui.NewSignal(false).OwnedWrite(),
		confirmed:    ui.NewSignal(false).OwnedWrite(),
	}
	hc.disabled = ui.NewMemo(func() bool { return hc.disabledFn.Get()() })

	var (
		progress float32
		lastTick time.Time
		fired    bool
	)

	scale := ui.AnimateTo(func() float32 {
		if hc.disabled.Get() {
			return 1.0
		}
		if hc.confirmed.Get() {
			return 1.02
		}
		if hc.holding.Get() {
			return 0.975
		}
		return 1.0
	}, motion.Press)

	startHold := func() {
		if hc.disabled.Peek() || hc.holding.Peek() {
			return
		}
		fired = false
		lastTick = time.Time{}
		hc.confirmed.Set(false)
		hc.holding.Set(true)
		hc.el.Repaint()
	}

	stopHold := func() {
		if !hc.holding.Peek() && !hc.confirmed.Peek() {
			return
		}
		lastTick = time.Time{}
		hc.holding.Set(false)
		hc.confirmed.Set(false)
		hc.el.Repaint()
	}

	hc.el = ui.ButtonBase().
		Label(func() string {
			if l := getLabel(); l != "" {
				return l
			}
			return locSig.Get().HoldToConfirm
		}).
		FocusRing(true).
		FocusRingOffset(1).
		Disabled(hc.disabled).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					startHold()
				}
			case ui.PointerRelease, ui.PointerCancel:
				stopHold()
			}
		}).
		OnHover(func(over bool) {
			if !over && hc.holding.Peek() {
				stopHold()
			}
		}).
		OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 || (ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter) {
				return false
			}
			if !hc.holding.Peek() {
				startHold()
			}
			return true
		}).
		Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Overflow(s.Clip),
			s.Origin(0.5, 0.5),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := hc.size.Get()
				dis := hc.disabled.Get()
				v := hc.variant.Get()
				h := controlHeight(tok, sz)
				_, gap := buttonIconDim(sz)
				px := controlPaddingX(sz)
				cur := s.CursorPointer
				if dis {
					cur = s.CursorDefault
				}

				// Soft tinted resting surface so the solid hold progress fill reads unmistakably.
				bg := tok.BgSurface
				border := tok.BorderStrong
				fg := tok.TextPrimary
				hoverBg := tok.BgHover
				switch v {
				case VariantDanger:
					_, tintBg, bdr, toneFg := toneColors(tok, ToneDanger)
					bg, border, fg = tintBg, bdr, toneFg
					hoverBg = cachedMixOklab(tok.Danger, tok.BgSurface, 0.80)
				case VariantPrimary:
					_, tintBg, bdr, toneFg := toneColors(tok, ToneAccent)
					bg, border, fg = tintBg, bdr, toneFg
					hoverBg = cachedMixOklab(tok.Accent, tok.BgSurface, 0.80)
				}
				if dis {
					bg = tok.BgMuted
					border = tok.BorderSubtle
					fg = tok.TextDisabled
					hoverBg = bg
				} else if hc.confirmed.Get() {
					if v == VariantDanger {
						fg = tok.DangerText
					} else if v == VariantPrimary {
						fg = tok.AccentText
					}
				}

				return s.Of(
					s.Height(h),
					s.Padding(0, px),
					s.Gap(gap),
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(border),
					s.TextColor(fg),
					s.Cursor(cur),
					s.Scale(scale.Get()),
					s.Hover(s.Background(hoverBg)),
				)
			}),
		).
		Draw(func(p *ui.Painter, r ui.Rect) {
			now := p.Now()
			isHolding := hc.holding.Peek() && !hc.disabled.Peek()
			dur := hc.duration.Peek()
			if dur <= 0 {
				dur = 900 * time.Millisecond
			}

			if !lastTick.IsZero() {
				dt := float32(now.Sub(lastTick).Seconds())
				if dt < 0 {
					dt = 0
				} else if dt > 0.1 {
					dt = 0.1
				}
				if isHolding {
					progress += dt / float32(dur.Seconds())
					if progress >= 1 {
						progress = 1
						if !fired {
							fired = true
							hc.confirmed.Set(true)
							if hc.onConfirm != nil {
								hc.onConfirm()
							}
						}
					}
				} else if progress > 0 {
					// Quick elastic release back to 0 (~200ms).
					progress -= dt * 5.0
					if progress < 0 {
						progress = 0
					}
				}
			}
			lastTick = now

			if progress > 0.001 && r.W > 0 && r.H > 0 {
				tok := tokSig.Peek()
				v := hc.variant.Peek()
				fill := tok.Accent.Alpha(0.28)
				switch v {
				case VariantDanger:
					if progress >= 1 {
						fill = tok.Danger
					} else {
						fill = tok.Danger.Alpha(0.28)
					}
				case VariantPrimary:
					if progress >= 1 {
						fill = tok.Accent
					} else {
						fill = tok.Accent.Alpha(0.28)
					}
				default:
					fill = tok.BgPressed
				}
				rad := tok.Radius.Control
				p.Clip(r, rad, func() {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * progress, H: r.H}, fill, 0)
				})
			}

			if (isHolding && progress < 1) || (!isHolding && progress > 0) {
				p.AnimationFrame()
			} else if !isHolding {
				lastTick = time.Time{}
			}
		}).
		Children(func() {
			ui.Show(func() bool { return hc.iconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return hc.iconFn.Get()() }).Style(s.Dynamic(func() s.Attr {
					dim, _ := buttonIconDim(hc.size.Get())
					return s.Of(s.Width(dim), s.Height(dim), s.NoShrink(true))
				}))
			})

			ui.Text(func() string {
				if hc.holding.Get() && !hc.confirmed.Get() {
					if custom := hc.holdingLblFn.Get()(); custom != "" {
						return custom
					}
				}
				return getLabel()
			}).Style(
				s.SingleLine(true),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.FontSize(controlFontSize(tok, hc.size.Get()))
				}),
			)
		})

	ui.Effect(func() {
		tokSig.Get()
		hc.variant.Get()
		hc.holding.Get()
		hc.confirmed.Get()
		hc.disabled.Get()
		hc.el.Repaint()
	})

	return hc
}

// Variant selects the color emphasis (defaults to VariantDanger).
func (h *HoldToConfirmEl) Variant(v ButtonVariant) *HoldToConfirmEl {
	h.variant.Set(v)
	return h
}

// Size sets the button height preset.
func (h *HoldToConfirmEl) Size(sz ControlSize) *HoldToConfirmEl {
	h.size.Set(sz)
	return h
}

// Icon adds a leading SVG icon.
func (h *HoldToConfirmEl) Icon(icon any) *HoldToConfirmEl {
	h.iconFn.Set(svgGetter(icon))
	return h
}

// Duration sets how long the user must hold before OnConfirm fires (default 900ms).
func (h *HoldToConfirmEl) Duration(d time.Duration) *HoldToConfirmEl {
	if d > 0 {
		h.duration.Set(d)
	}
	return h
}

// HoldingLabel overrides the label displayed while the button is actively held.
func (h *HoldToConfirmEl) HoldingLabel(label any) *HoldToConfirmEl {
	h.holdingLblFn.Set(anyStringGetter(label))
	return h
}

// Disabled disables hold interactions.
func (h *HoldToConfirmEl) Disabled(d any) *HoldToConfirmEl {
	h.disabledFn.Set(anyBoolGetter(d))
	return h
}

// OnConfirm registers the callback invoked once the hold completes.
func (h *HoldToConfirmEl) OnConfirm(fn func()) *HoldToConfirmEl {
	h.onConfirm = fn
	return h
}

// Element returns the underlying ui.Element.
func (h *HoldToConfirmEl) Element() ui.Element {
	return h.el
}
