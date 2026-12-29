package yui

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// ComboboxEl is a searchable dropdown combining a single-line text input with a
// keyboard-navigable autocomplete popup built on ui.ComboboxBase.
type ComboboxEl struct {
	box         ui.Element
	cb          *ui.ComboboxParts
	selected    *ui.Signal[string]
	text        *ui.Signal[string]
	size           *ui.Signal[ControlSize]
	allowCustom    *ui.Signal[bool]
	clearable      *ui.Signal[bool]
	swallowOutside *ui.Signal[bool]
	disabledFn     *ui.Signal[func() bool]
	invalidFn   *ui.Signal[func() bool]
	placeholder *ui.Signal[func() string]
	emptyFn     *ui.Signal[func() string]
	labelFn     *ui.Signal[func() string]
	disabled    *ui.Memo[bool]
	invalid     *ui.Memo[bool]
	onChangeFn  func(string)
}

func matchComboboxOptions(all []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return all
	}
	var prefix, contains []string
	for _, opt := range all {
		lc := strings.ToLower(opt)
		if strings.HasPrefix(lc, q) {
			prefix = append(prefix, opt)
		} else if strings.Contains(lc, q) {
			contains = append(contains, opt)
		}
	}
	return append(prefix, contains...)
}

// Combobox creates a searchable select input bound to selected over options.
func Combobox[V ui.ListValue[string]](selected *ui.Signal[string], options V) *ComboboxEl {
	getOpts := listGetter[string](options)
	locSig := LocaleSignal()
	tokSig := theme.Signal()

	initVal := ""
	if selected != nil {
		initVal = selected.Peek()
	}
	text := ui.NewSignal(initVal)

	c := &ComboboxEl{
		selected:    selected,
		text:        text,
		size:           ui.NewSignal(SizeMD).OwnedWrite(),
		allowCustom:    ui.NewSignal(false).OwnedWrite(),
		clearable:      ui.NewSignal(true).OwnedWrite(),
		swallowOutside: ui.NewSignal(false).OwnedWrite(),
		disabledFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		invalidFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		placeholder: ui.NewSignalFunc(func() string { return locSig.Get().SelectPlaceholder }, nil).OwnedWrite(),
		emptyFn:     ui.NewSignalFunc(func() string { return locSig.Get().NoMatches }, nil).OwnedWrite(),
		labelFn:     ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	c.disabled = ui.NewMemo(func() bool { return c.disabledFn.Get()() })
	c.invalid = ui.NewMemo(func() bool { return c.invalidFn.Get()() })

	var cb *ui.ComboboxParts
	userNavigated := false
	var showClear *ui.Memo[bool]

	// Sync external selected writes into displayed input text.
	ui.Watch(func() string {
		if selected == nil {
			return ""
		}
		return selected.Get()
	}, func(v, _ string) {
		if selected == nil {
			return
		}
		if cb == nil || !cb.Open() {
			if text.Peek() != v {
				text.Set(v)
			}
		}
	})

	commitChoice := func(v string) {
		text.Set(v)
		if selected != nil {
			selected.Set(v)
		}
		if c.onChangeFn != nil {
			c.onChangeFn(v)
		}
	}

	showClear = ui.NewMemo(func() bool {
		return c.clearable.Get() && !c.disabled.Get() && text.Get() != ""
	})

	c.box = ui.Row()
	c.box.
		Disabled(c.disabled).
		Style(
			s.Align(s.Center),
			s.BorderWidth(1),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := c.size.Get()
				h := controlHeight(tok, sz)
				px, _, _ := inputAffixMetrics(sz)
				dis := c.disabled.Get()
				inv := c.invalid.Get()
				foc := c.box.FocusWithin() || (cb != nil && cb.Open())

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
				base := s.Of(
					s.Height(h),
					s.Padding(0, max(px-4, 4), 0, px),
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderColor(border),
					s.Cursor(cur),
				)
				if dis || inv || foc {
					return base
				}
				return s.Of(base, s.Hover(s.BorderColor(tok.BorderStrong)))
			}),
		).
		Children(func() {
			// Create ComboboxBase inside c.box.Children so cb.Input mounts inside c.box!
			cb = ui.ComboboxBase(text)
			c.cb = cb

			cb.Input.OnTextKey(func(ev ui.TextKey) bool {
				switch ev.Key {
				case ui.KeyDown, ui.KeyUp:
					userNavigated = true
				case ui.KeyEscape:
					userNavigated = false
				case ui.KeyEnter:
					if c.allowCustom.Peek() && !userNavigated {
						commitChoice(strings.TrimSpace(text.Peek()))
						cb.Close()
						return true
					}
					userNavigated = false
				}
				return false
			})
			cb.Input.
				FocusRing(false).
				Disabled(c.disabled).
				Placeholder(func() string { return c.placeholder.Get()() }).
				Label(func() string { return c.labelFn.Get()() }).
				OnChange(func() {
					userNavigated = false
					if c.allowCustom.Peek() && selected != nil {
						v := text.Peek()
						selected.Set(v)
						if c.onChangeFn != nil {
							c.onChangeFn(v)
						}
					}
				}).
				OnFocus(func(foc bool) {
					if !foc {
						curText := strings.TrimSpace(text.Peek())
						if c.allowCustom.Peek() {
							commitChoice(curText)
							return
						}
						if curText == "" {
							commitChoice("")
							return
						}
						all := getOpts()
						if slices.Contains(all, curText) {
							commitChoice(curText)
						} else if selected != nil {
							text.Set(selected.Peek())
						}
					}
				}).
				Style(
					s.Grow(1),
					s.Height(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fg := tok.TextPrimary
						if c.disabled.Get() {
							fg = tok.TextDisabled
						}
						return s.Of(
							s.FontSize(controlFontSize(tok, c.size.Get())),
							s.TextColor(fg),
							s.PlaceholderColor(tok.TextDisabled),
						)
					}),
				)

			ui.Show(showClear, func() {
				ui.ButtonBase().
					TabStop(false).
					Label(func() string { return locSig.Get().ClearSearch }).
					OnClick(func() {
						commitChoice("")
						cb.Input.Focus()
					}).
					Style(
						s.Width(20),
						s.Height(20),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.MarginLeft(4),
						s.Cursor(s.CursorPointer),
						motion.ColorTransition(),
						s.Dynamic(func() s.Attr {
							return s.Of(s.Radius(4), s.Background(s.Transparent), s.Hover(s.Background(tokSig.Get().BgHover)))
						}),
					).
					Children(func() {
						ui.Icon(IconClose()).Style(s.Width(12), s.Height(12), s.Dynamic(func() s.Attr {
							return s.TextColor(tokSig.Get().TextSecondary)
						}))
					})
			})

			ui.ButtonBase().
				TabStop(false).
				Disabled(c.disabled).
				OnClick(func() {
					if c.disabled.Peek() {
						return
					}
					if cb.Open() {
						cb.Close()
					} else {
						cb.Input.Focus()
						cb.SetOpen(true)
					}
				}).
				Style(
					s.Width(20),
					s.Height(20),
					s.NoShrink(true),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.MarginLeft(2),
					s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Icon(IconChevronDown()).Style(
						s.Width(14),
						s.Height(14),
						s.Origin(0.5, 0.5),
						collapsibleChevronTransition,
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							deg := float32(0)
							if cb.Open() {
								deg = 180
							}
							fg := tok.TextSecondary
							if c.disabled.Get() {
								fg = tok.TextDisabled
							}
							return s.Of(s.Rotate(deg), s.TextColor(fg))
						}),
					)
				})
		})

	filtered := ui.NewMemoFunc(func() []string {
		all := getOpts()
		if !cb.Filtering() {
			return all
		}
		return matchComboboxOptions(all, cb.Filter())
	}, slices.Equal)

	ui.DynamicOn(c.swallowOutside.Get, func(swallow bool) {
		cb.Popup(func(panel ui.Element) {
			applyFrostedPanel(panel, tokSig, 14, 0.84, 0.78, func(tok theme.Tokens) float32 {
				return tok.Radius.Container
			})
			panel.Style(
				s.MinWidth(180),
				s.MaxHeight(240),
				s.Padding(4),
				s.BorderWidth(1),
				s.Overflow(s.ClipY),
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
			).Children(func() {
				cb.Empty(func() {
					ui.Text(func() string { return c.emptyFn.Get()() }).Style(
						s.Padding(6, 10),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextDisabled))
						}),
					)
				})
				renderOption := func(opt string, item ui.Element) {
					item.
						OnClick(func() { commitChoice(opt) }).
						Style(
							s.Width(s.Fill),
							s.Height(30),
							s.PaddingX(8),
							s.Align(s.Center),
							s.Justify(s.SpaceBetween),
							s.Cursor(s.CursorPointer),
							motion.ColorTransition(),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								hoverBg := overlayHoverBg(tok)
								return s.Of(
									s.Radius(tok.Radius.Control),
									s.Background(s.Transparent),
									s.Hover(s.Background(hoverBg)),
									s.Checked(s.Background(hoverBg)),
								)
							}),
						).
						Children(func() {
							ui.Text(opt).Style(
								s.SingleLine(true),
								s.Grow(1),
								s.MinWidth(0),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									isSel := selected != nil && selected.Get() == opt
									fw := 400
									fg := tok.TextPrimary
									if isSel {
										fw = 600
										fg = tok.Accent
									}
									return s.Of(s.FontSize(tok.Type.Body), s.FontWeight(fw), s.TextColor(fg))
								}),
							)
							ui.Show(func() bool { return selected != nil && selected.Get() == opt }, func() {
								ui.Icon(IconCheck()).Style(
									s.Width(13),
									s.Height(13),
									s.NoShrink(true),
									s.MarginLeft(6),
									s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().Accent) }),
								)
							})
						})
				}

				if len(ui.Untrack(getOpts)) > virtualOptionThreshold {
					cb.Items(filtered, renderOption).
						RowHeight(30).
						Style(s.Width(s.Fill), s.MaxHeight(230), s.Gap(2))
					return
				}

				Scroll().Style(s.Width(s.Fill), s.MaxHeight(230)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						ui.For(filtered, func(s string) string { return s }, func(opt string) {
							renderOption(opt, cb.Item(opt))
						})
					})
				})
			})
		}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4, SwallowOutside: swallow})
	})

	return c
}

// AllowCustom allows freeform typed values not present in options.
func (c *ComboboxEl) AllowCustom(allow bool) *ComboboxEl {
	c.allowCustom.Set(allow)
	return c
}

// Clearable toggles the inline clear (×) button (defaults to true).
func (c *ComboboxEl) Clearable(on bool) *ComboboxEl {
	c.clearable.Set(on)
	return c
}

// SwallowOutside controls whether a press outside the popup that dismisses it
// is swallowed instead of passing through (defaults to false).
func (c *ComboboxEl) SwallowOutside(swallow bool) *ComboboxEl {
	c.swallowOutside.Set(swallow)
	return c
}

// Size sets the input height and typography preset.
func (c *ComboboxEl) Size(sz ControlSize) *ComboboxEl {
	c.size.Set(sz)
	return c
}

// Placeholder sets the placeholder shown when empty.
func (c *ComboboxEl) Placeholder(p any) *ComboboxEl {
	c.placeholder.Set(anyStringGetter(p))
	return c
}

// EmptyText customizes the text shown when no options match the query.
func (c *ComboboxEl) EmptyText(t any) *ComboboxEl {
	c.emptyFn.Set(anyStringGetter(t))
	return c
}

// Label sets the accessibility label for the combobox input.
func (c *ComboboxEl) Label(l any) *ComboboxEl {
	c.labelFn.Set(anyStringGetter(l))
	return c
}

// Disabled disables editing and opening the popup.
func (c *ComboboxEl) Disabled(d any) *ComboboxEl {
	c.disabledFn.Set(anyBoolGetter(d))
	return c
}

// Invalid marks the combobox with a danger border.
func (c *ComboboxEl) Invalid(inv any) *ComboboxEl {
	c.invalidFn.Set(anyBoolGetter(inv))
	return c
}

// Width fixes the combobox width in DIPs.
func (c *ComboboxEl) Width(w float32) *ComboboxEl {
	c.box.Style(s.Width(w))
	return c
}

// FillWidth stretches the combobox to fill its parent width.
func (c *ComboboxEl) FillWidth() *ComboboxEl {
	c.box.Style(s.Width(s.Fill))
	return c
}

// OnChange registers a callback invoked when the selected value changes.
func (c *ComboboxEl) OnChange(fn func(string)) *ComboboxEl {
	c.onChangeFn = fn
	return c
}

// Element returns the root container ui.Element.
func (c *ComboboxEl) Element() ui.Element {
	return c.box
}
