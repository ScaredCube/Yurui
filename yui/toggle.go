package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

type toggleGroupCtx struct {
	count int
	size  *ui.Signal[ControlSize]
	equal *ui.Signal[bool]
}

var currentToggleGroup *toggleGroupCtx

// ToggleButtonEl is a semantic toggle button built on ui.ToggleBase that exposes
// RoleToggleButton and pressed state to assistive technology and supports
// standalone or joined ToggleGroup presentation.
type ToggleButtonEl struct {
	el          ui.Element
	on          *ui.Signal[bool]
	variant     *ui.Signal[ButtonVariant]
	size        *ui.Signal[ControlSize]
	disabledFn  *ui.Signal[func() bool]
	leadIconFn  *ui.Signal[func() *ui.SVG]
	trailIconFn *ui.Signal[func() *ui.SVG]
	disabled    *ui.Memo[bool]
	inGroup     bool
	groupIdx    int
	changeFn    func(bool)
}

// ToggleButton creates a checkable button bound to on. Clicking it or pressing
// Space / Enter flips on and highlights the button with an active accent state.
// Passing an empty label renders a square icon-only toggle button.
func ToggleButton[V ui.StringValue](on *ui.Signal[bool], label V) *ToggleButtonEl {
	getLabel := stringGetter(label)
	grp := currentToggleGroup
	inGroup := grp != nil
	groupIdx := 0
	initSize := SizeMD
	if inGroup {
		groupIdx = grp.count
		grp.count++
		initSize = grp.size.Peek()
	}

	tb := &ToggleButtonEl{
		on:          on,
		variant:     ui.NewSignal(VariantSecondary).OwnedWrite(),
		size:        ui.NewSignal(initSize).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		leadIconFn:  ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		trailIconFn: ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		inGroup:     inGroup,
		groupIdx:    groupIdx,
	}
	tb.disabled = ui.NewMemo(func() bool { return tb.disabledFn.Get()() })
	isOn := func() bool { return on != nil && on.Get() }
	tokSig := theme.Signal()

	palette := ui.NewMemo(func() buttonPalette {
		tok := tokSig.Get()
		if inGroup {
			dis := tb.disabled.Get()
			act := isOn()
			var pal buttonPalette
			pal.bg = s.Transparent
			pal.fg = tok.TextSecondary
			pal.hoverBg = tok.BgHover
			pal.hoverFg = tok.TextPrimary
			pal.pressBg = tok.BgPressed
			pal.pressFg = tok.TextPrimary
			if act {
				mixRatio := float32(0.86)
				if tok.IsDark {
					mixRatio = 0.80
				}
				pal.bg = cachedMixOklab(tok.Accent, tok.BgSurface, mixRatio)
				pal.fg = tok.Accent
				pal.hoverBg = cachedMixOklab(tok.Accent, tok.BgHover, mixRatio-0.03)
				pal.hoverFg = tok.Accent
				pal.pressBg = cachedMixOklab(tok.Accent, tok.BgPressed, mixRatio-0.05)
				pal.pressFg = tok.Accent
			}
			if dis {
				pal.fg = tok.TextDisabled
				pal.hoverBg = pal.bg
				pal.hoverFg = pal.fg
				pal.pressBg = pal.bg
				pal.pressFg = pal.fg
			}
			return pal
		}
		return resolveButtonPaletteActive(tok, tb.variant.Get(), isOn(), tb.disabled.Get())
	})

	var sizeSource func() ControlSize
	if inGroup {
		sizeSource = func() ControlSize { return grp.size.Get() }
	} else {
		sizeSource = func() ControlSize { return tb.size.Get() }
	}

	tb.el = ui.ToggleBase(on)
	tb.el.
		Group().
		FocusRing(true).
		FocusRingOffset(func() float32 {
			if inGroup {
				return -2
			}
			return 1
		}()).
		Disabled(tb.disabled).
		Style(s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			sz := sizeSource()
			h := controlHeight(tok, sz)
			cur := s.CursorPointer
			if tb.disabled.Get() {
				cur = s.CursorDefault
			}
			if inGroup {
				innerH := max(h-6, 20)
				attrs := s.Of(s.Height(innerH), s.Cursor(cur), s.Radius(max(tok.Radius.Control-2, 4)))
				if grp.equal.Get() {
					attrs = s.Of(attrs, s.Grow(1), s.Basis(0), s.MinWidth(0))
				}
				return attrs
			}
			return s.Of(s.Height(h), s.Cursor(cur), s.Radius(tok.Radius.Control))
		})).
		OnChange(func() {
			if tb.changeFn != nil && on != nil {
				tb.changeFn(on.Peek())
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
						sz := sizeSource()
						h := controlHeight(tok, sz)
						textEmpty := getLabel() == ""
						pal := palette.Get()

						var base s.Attr
						if inGroup {
							innerH := max(h-6, 20)
							innerRad := max(tok.Radius.Control-2, 4)
							px := controlPaddingX(sz) - 3
							if textEmpty {
								base = s.Of(s.Height(innerH), s.MinWidth(innerH), s.PaddingX(6), s.Radius(innerRad), s.Background(pal.bg), s.Scale(1))
							} else {
								base = s.Of(s.Height(innerH), s.PaddingX(px), s.Radius(innerRad), s.Background(pal.bg), s.Scale(1))
							}
							if tb.disabled.Get() {
								return base
							}
							return s.Of(
								base,
								s.GroupHover(s.Background(pal.hoverBg)),
								s.GroupPressed(s.Background(pal.pressBg), s.Scale(0.96)),
							)
						}

						px := controlPaddingX(sz)
						bc, hoverBC, pressBC := pal.border, pal.hoverBorder, pal.pressBorder
						if pal.bw == 0 {
							bc, hoverBC, pressBC = s.Transparent, s.Transparent, s.Transparent
						}
						if textEmpty {
							dim, _ := iconButtonDim(sz)
							base = s.Of(
								s.Width(dim),
								s.Height(dim),
								s.Radius(tok.Radius.Control),
								s.Background(pal.bg),
								s.BorderWidth(pal.bw),
								s.BorderColor(bc),
								s.Scale(1),
							)
						} else {
							base = s.Of(
								s.Height(h),
								s.PaddingX(px),
								s.Radius(tok.Radius.Control),
								s.Background(pal.bg),
								s.BorderWidth(pal.bw),
								s.BorderColor(bc),
								s.Scale(1),
							)
						}
						if tb.disabled.Get() {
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
					ui.Show(func() bool { return tb.leadIconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return tb.leadIconFn.Get()() }).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								iconDim, iconGap := buttonIconDim(sizeSource())
								if getLabel() == "" {
									iconGap = 0
								}
								pal := palette.Get()
								fgAttr := s.TextColor(pal.fg)
								if tb.disabled.Get() {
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

					ui.Show(func() bool { return getLabel() != "" }, func() {
						ui.Text(getLabel).Style(
							s.SingleLine(true),
							s.FontWeight(500),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fs := controlFontSize(tok, sizeSource())
								pal := palette.Get()
								attrs := s.Of(s.FontSize(fs), s.TextColor(pal.fg))
								if tb.disabled.Get() {
									return attrs
								}
								return s.Of(
									attrs,
									s.GroupHover(s.TextColor(pal.hoverFg)),
									s.GroupPressed(s.TextColor(pal.pressFg)),
								)
							}),
						)
					})

					ui.Show(func() bool { return tb.trailIconFn.Get()() != nil }, func() {
						ui.Icon(func() *ui.SVG { return tb.trailIconFn.Get()() }).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								iconDim, iconGap := buttonIconDim(sizeSource())
								if getLabel() == "" {
									iconGap = 0
								}
								pal := palette.Get()
								fgAttr := s.TextColor(pal.fg)
								if tb.disabled.Get() {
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

	return tb
}

// Icon mounts a leading SVG icon before the label (or as the sole content when label is "").
func (tb *ToggleButtonEl) Icon(icon any) *ToggleButtonEl {
	tb.leadIconFn.Set(svgGetter(icon))
	return tb
}

// TrailingIcon mounts a trailing SVG icon after the label.
func (tb *ToggleButtonEl) TrailingIcon(icon any) *ToggleButtonEl {
	tb.trailIconFn.Set(svgGetter(icon))
	return tb
}

// Label sets the accessibility label (recommended for icon-only toggle buttons).
func (tb *ToggleButtonEl) Label(l any) *ToggleButtonEl {
	tb.el.Label(anyStringGetter(l))
	return tb
}

// Variant selects the standalone visual hierarchy (defaults to VariantSecondary).
func (tb *ToggleButtonEl) Variant(v ButtonVariant) *ToggleButtonEl {
	tb.variant.Set(v)
	return tb
}

// Size sets the toggle button height and typography preset.
func (tb *ToggleButtonEl) Size(sz ControlSize) *ToggleButtonEl {
	tb.size.Set(sz)
	return tb
}

// Disabled disables pointer/keyboard activation and dims the control.
func (tb *ToggleButtonEl) Disabled(d any) *ToggleButtonEl {
	tb.disabledFn.Set(anyBoolGetter(d))
	return tb
}

// Width fixes the toggle button width in DIPs.
func (tb *ToggleButtonEl) Width(w float32) *ToggleButtonEl {
	tb.el.Style(s.Width(w))
	return tb
}

// FillWidth stretches the toggle button to fill its parent width.
func (tb *ToggleButtonEl) FillWidth() *ToggleButtonEl {
	tb.el.Style(s.Width(s.Fill))
	return tb
}

// OnChange registers a callback invoked after the user toggles the button.
func (tb *ToggleButtonEl) OnChange(fn func(on bool)) *ToggleButtonEl {
	tb.changeFn = fn
	return tb
}

// Element returns the underlying ui.Element.
func (tb *ToggleButtonEl) Element() ui.Element {
	return tb.el
}

// ToggleGroupEl joins multiple ToggleButtons into a single bordered toolbar strip
// with one Tab stop and arrow-key navigation across members.
type ToggleGroupEl struct {
	ch    *ui.ChoiceElement
	size  *ui.Signal[ControlSize]
	equal *ui.Signal[bool]
}

// ToggleGroup groups the ToggleButtons created inside fn into one joined control.
func ToggleGroup(fn func()) *ToggleGroupEl {
	tokSig := theme.Signal()
	sz := ui.NewSignal(SizeMD).OwnedWrite()
	eq := ui.NewSignal(false).OwnedWrite()

	ch := ui.ToggleGroup(func() {
		prev := currentToggleGroup
		currentToggleGroup = &toggleGroupCtx{size: sz, equal: eq}
		defer func() { currentToggleGroup = prev }()
		if fn != nil {
			fn()
		}
	})
	ch.Element.Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.BorderWidth(1),
		s.Padding(2),
		s.Gap(2),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			return s.Of(
				s.Height(controlHeight(tok, sz.Get())),
				s.Background(tok.BgSurface),
				s.BorderColor(tok.BorderSubtle),
				s.Radius(tok.Radius.Control),
			)
		}),
	)

	return &ToggleGroupEl{ch: ch, size: sz, equal: eq}
}

// Size sets the height preset for all ToggleButtons inside the group.
func (g *ToggleGroupEl) Size(sz ControlSize) *ToggleGroupEl {
	g.size.Set(sz)
	return g
}

// FillEqually stretches the group across its parent with equal-width members.
func (g *ToggleGroupEl) FillEqually() *ToggleGroupEl {
	g.equal.Set(true)
	g.ch.FillEqually()
	g.ch.Element.Style(s.Width(s.Fill))
	return g
}

// Label sets the accessibility name of the toggle group.
func (g *ToggleGroupEl) Label(l any) *ToggleGroupEl {
	g.ch.Element.Label(anyStringGetter(l))
	return g
}

// Element returns the underlying ui.Element.
func (g *ToggleGroupEl) Element() ui.Element {
	return g.ch.Element
}
