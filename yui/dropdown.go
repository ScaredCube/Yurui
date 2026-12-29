package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// virtualOptionThreshold matches MyGo's built-in threshold above which Select
// and Combobox popups virtualize their option rows instead of mounting all rows.
const virtualOptionThreshold = 50

// DropdownEl is a fluent-builder select dropdown built on ui.SelectBaseOpen.
type DropdownEl struct {
	host          ui.Element
	sel           *ui.SelectParts[int]
	open          *ui.Signal[bool]
	size          *ui.Signal[ControlSize]
	width         *ui.Signal[float32]
	fillWidth     *ui.Signal[bool]
	disabledFn    *ui.Signal[func() bool]
	placeholderFn *ui.Signal[func() string]
	mono          *ui.Signal[bool]
	textColor     *ui.Signal[s.Color]
	hasTextColor  *ui.Signal[bool]
	optionColorFn *ui.Signal[func(int) s.Color]
	iconFn        *ui.Signal[func() *ui.SVG]
	disabled      *ui.Memo[bool]
}

// Dropdown creates a select dropdown bound to selected over options.
func Dropdown(selected *ui.Signal[int], options []string) *DropdownEl {
	open := ui.NewSignal(false)
	locSig := LocaleSignal()
	d := &DropdownEl{
		open:          open,
		size:          ui.NewSignal(SizeMD).OwnedWrite(),
		width:         ui.NewSignal(float32(0)).OwnedWrite(),
		fillWidth:     ui.NewSignal(false).OwnedWrite(),
		disabledFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		placeholderFn: ui.NewSignalFunc(func() string { return locSig.Get().SelectPlaceholder }, nil).OwnedWrite(),
		mono:          ui.NewSignal(false).OwnedWrite(),
		textColor:     ui.NewSignal(s.Color{}).OwnedWrite(),
		hasTextColor:  ui.NewSignal(false).OwnedWrite(),
		optionColorFn: ui.NewSignalFunc(func(int) s.Color { return s.Color{} }, nil).OwnedWrite(),
		iconFn:        ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
	}
	d.disabled = ui.NewMemo(func() bool { return d.disabledFn.Get()() })
	tokSig := theme.Signal()

	ui.Watch(d.disabled.Get, func(dis, _ bool) {
		if dis && open.Peek() {
			open.Set(false)
		}
	})

	dropdownMetrics := func(sz ControlSize) (h, fs, px, iconDim float32) {
		tok := tokSig.Get()
		h = controlHeight(tok, sz)
		fs = controlFontSize(tok, sz)
		px, iconDim = 10, 14
		switch sz {
		case SizeSM:
			px, iconDim = 8, 13
		case SizeLG:
			px, iconDim = 12, 16
		}
		return h, fs, px, iconDim
	}

	d.host = ui.Box().
		Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				if w := d.width.Get(); w > 0 {
					return s.Width(w)
				}
				if d.fillWidth.Get() {
					return s.Width(s.Fill)
				}
				return s.Attr{}
			}),
		).
		Children(func() {
			sel := ui.SelectBaseOpen(selected, open)
			d.sel = sel
			tr := sel.Trigger

			hasSelection := ui.NewMemo(func() bool {
				if selected == nil {
					return false
				}
				idx := selected.Get()
				return idx >= 0 && idx < len(options)
			})
			displayText := ui.NewMemo(func() string {
				if hasSelection.Get() && selected != nil {
					return options[selected.Get()]
				}
				return d.placeholderFn.Get()()
			})

			tr.FocusRing(true).
				FocusRingOffset(1).
				Disabled(d.disabled).
				Label(displayText).
				Style(
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.BorderWidth(1),
					s.Origin(0.5, 0.5),
					ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true, Colors: true}),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						h, _, px, _ := dropdownMetrics(d.size.Get())
						dis := d.disabled.Get()

						bg := tok.BgSurface
						border := tok.BorderSubtle
						cur := s.CursorPointer
						if dis {
							bg = tok.BgMuted
							cur = s.CursorDefault
						} else if open.Get() {
							border = tok.Accent
						}

						attrs := s.Of(
							s.Height(h),
							s.PaddingX(px),
							s.Gap(tok.Space.SM),
							s.Radius(tok.Radius.Control),
							s.Background(bg),
							s.BorderColor(border),
							s.Cursor(cur),
							s.Scale(1),
						)
						if d.width.Get() > 0 || d.fillWidth.Get() {
							attrs = s.Of(attrs, s.Width(s.Fill))
						}
						if dis {
							return attrs
						}
						hoverAttr := s.Hover(s.BorderColor(tok.BorderStrong))
						if open.Get() {
							hoverAttr = s.Attr{}
						}
						return s.Of(
							attrs,
							hoverAttr,
							s.Pressed(s.Scale(0.985)),
						)
					}),
				).
				Children(func() {
					ui.Row().Style(s.Grow(1), s.Align(s.Center), s.MinWidth(0)).Children(func() {
						ui.Show(func() bool { return d.iconFn.Get()() != nil }, func() {
							ui.Icon(func() *ui.SVG { return d.iconFn.Get()() }).Style(
								s.NoShrink(true),
								s.MarginRight(6),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									_, _, _, iconDim := dropdownMetrics(d.size.Get())
									fg := tok.TextSecondary
									if d.disabled.Get() {
										fg = tok.TextDisabled
									}
									return s.Of(s.Width(iconDim), s.Height(iconDim), s.TextColor(fg))
								}),
							)
						})

						ui.Text(displayText).Style(
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								_, fs, _, _ := dropdownMetrics(d.size.Get())
								fg := tok.TextPrimary
								fw := s.Regular
								if !hasSelection.Get() || d.disabled.Get() {
									fg = tok.TextDisabled
								} else if d.hasTextColor.Get() {
									fg = d.textColor.Get()
								} else if fn := d.optionColorFn.Get(); fn != nil && selected != nil {
									if col := fn(selected.Get()); col.IsSet() {
										fg = col
										fw = s.Semibold
									}
								}
								font := ""
								if d.mono.Get() {
									font = tok.MonoFont()
								}
								return s.Of(s.FontSize(fs), s.TextColor(fg), s.FontWeight(fw), s.Font(font))
							}),
						)
					})

					ui.Icon(IconChevronDown()).Style(
						s.Width(14),
						s.Height(14),
						s.NoShrink(true),
						s.Origin(0.5, 0.5),
						collapsibleChevronTransition,
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							deg := float32(0)
							if open.Get() {
								deg = 180
							}
							fg := tok.TextSecondary
							if d.disabled.Get() {
								fg = tok.TextDisabled
							}
							return s.Of(s.Rotate(deg), s.TextColor(fg))
						}),
					)
				})

			var optionIndices []int
			if len(options) > virtualOptionThreshold {
				optionIndices = make([]int, len(options))
				for i := range optionIndices {
					optionIndices[i] = i
				}
			}

			sel.Popup(func(panel ui.Element) {
				applyFrostedPanel(panel, tokSig, 14, 0.84, 0.78, func(tok theme.Tokens) float32 {
					return tok.Radius.Container
				})
				panel.Style(
					s.MaxHeight(240),
					s.Padding(4),
					s.BorderWidth(1),
					s.Overflow(s.ClipY),
					motion.OverlayTransition(),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						minW := float32(160)
						if w := d.width.Get(); w > minW {
							minW = w
						}
						return s.Of(
							s.MinWidth(minW),
							s.Background(s.Transparent),
							s.BorderColor(frostedBorderColor(tok)),
							s.Radius(tok.Radius.Container),
							s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowSubtle}),
						)
					}),
				)

				renderOption := func(idx int, opt string, item ui.Element) {
					item.Label(opt).Style(
						s.Height(28),
						s.PaddingX(8),
						s.Justify(s.SpaceBetween),
						s.Align(s.Center),
						s.Cursor(s.CursorPointer),
						motion.ColorTransition(),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(
								s.Gap(tok.Space.MD),
								s.Radius(tok.Radius.Control),
								s.Background(s.Transparent),
								s.Focused(s.Background(overlayHoverBg(tok))),
							)
						}),
					).Children(func() {
						ui.Text(opt).Style(
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fg := tok.TextPrimary
								fw := s.Regular
								if selected != nil && selected.Get() == idx {
									fg = tok.Accent
									fw = s.Semibold
								}
								if fn := d.optionColorFn.Get(); fn != nil {
									if col := fn(idx); col.IsSet() {
										fg = col
										fw = s.Semibold
									}
								}
								font := ""
								if d.mono.Get() {
									font = tok.MonoFont()
								}
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(fg), s.FontWeight(fw), s.Font(font))
							}),
						)
						ui.Show(func() bool { return selected != nil && selected.Get() == idx }, func() {
							ui.Icon(IconCheck()).Style(
								s.Width(14),
								s.Height(14),
								s.NoShrink(true),
								s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().Accent) }),
							)
						})
					})
				}

				if len(optionIndices) > 0 {
					sel.Items(optionIndices, func(idx int, item ui.Element) {
						renderOption(idx, options[idx], item)
					}).
						RowHeight(28).
						ItemLabel(func(idx int) string { return options[idx] }).
						Style(s.Width(s.Fill), s.MaxHeight(230), s.Gap(2))
					return
				}

				Scroll().Style(s.Width(s.Fill), s.MaxHeight(230)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for i, opt := range options {
							renderOption(i, opt, sel.Item(i))
						}
					})
				})
			})
		})

	return d
}

// Icon mounts a leading SVG icon on the dropdown trigger before the label.
// Accepts *ui.SVG, func() *ui.SVG, or ui.Reader[*ui.SVG] (nil clears).
func (d *DropdownEl) Icon(icon any) *DropdownEl {
	d.iconFn.Set(svgGetter(icon))
	return d
}

// Size sets the dropdown trigger height and font size.
func (d *DropdownEl) Size(sz ControlSize) *DropdownEl {
	d.size.Set(sz)
	return d
}

// Width fixes the dropdown trigger width in DIPs.
func (d *DropdownEl) Width(w float32) *DropdownEl {
	d.width.Set(w)
	return d
}

// FillWidth stretches the dropdown to fill its parent's width.
func (d *DropdownEl) FillWidth() *DropdownEl {
	d.fillWidth.Set(true)
	return d
}

// Placeholder sets the placeholder shown when selected is outside [0, len(options)).
// Accepts string, func() string, or ui.Reader[string].
func (d *DropdownEl) Placeholder(p any) *DropdownEl {
	d.placeholderFn.Set(anyStringGetter(p))
	return d
}

// Mono renders the dropdown trigger and options in a monospace font.
func (d *DropdownEl) Mono() *DropdownEl {
	d.mono.Set(true)
	return d
}

// TextColor overrides the trigger display label color when enabled.
func (d *DropdownEl) TextColor(c s.Color) *DropdownEl {
	d.textColor.Set(c)
	d.hasTextColor.Set(c.IsSet())
	return d
}

// OptionColor assigns a per-index semantic color to both the popup menu items
// and the selected trigger label (unless overridden by TextColor).
func (d *DropdownEl) OptionColor(fn func(int) s.Color) *DropdownEl {
	d.optionColorFn.Set(fn)
	return d
}

// Disabled disables opening the dropdown menu.
// Accepts bool, func() bool, or ui.Reader[bool].
func (d *DropdownEl) Disabled(dis any) *DropdownEl {
	d.disabledFn.Set(anyBoolGetter(dis))
	return d
}

// OnChange registers a callback invoked when the user selects a new option.
func (d *DropdownEl) OnChange(fn func()) *DropdownEl {
	if d.sel != nil {
		d.sel.Trigger.OnChange(fn)
	}
	return d
}

// Open reports whether the dropdown menu is currently open.
func (d *DropdownEl) Open() bool {
	return d.open.Get()
}

// Element returns the underlying trigger host ui.Element.
func (d *DropdownEl) Element() ui.Element {
	return d.host
}
