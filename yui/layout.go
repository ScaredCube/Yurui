package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

type inspectorResizeConfig struct {
	sig  *ui.Signal[float32]
	minW float32
	maxW float32
}

// AppShellEl is a composable desktop application frame organizing Top, Sidebar,
// Main content, collapsible right Inspector, and Bottom status regions.
type AppShellEl struct {
	root          ui.Element
	topSlot       ui.Element
	sidebarSlot   ui.Element
	mainSlot      ui.Element
	inspectorSlot ui.Element
	inspectorBody ui.Element
	bottomSlot    ui.Element

	bg           *ui.Signal[s.Color]
	hasBg        *ui.Signal[bool]
	hasTop       *ui.Signal[bool]
	hasBottom    *ui.Signal[bool]
	hasInspector *ui.Signal[bool]
	inspOpenFn   *ui.Signal[func() bool]
	inspWidth    *ui.Signal[float32]
	inspResize   *ui.Signal[inspectorResizeConfig]
	inspDragging *ui.Signal[bool]
}

// AppShellScope exposes slot builders inside an AppShell container.
type AppShellScope struct {
	sh *AppShellEl
}

// AppShell constructs a full-height Warm & Quiet desktop layout shell.
func AppShell(fn func(sh *AppShellScope)) *AppShellEl {
	tokSig := theme.Signal()
	sh := &AppShellEl{
		bg:           ui.NewSignal(s.Color{}).OwnedWrite(),
		hasBg:        ui.NewSignal(false).OwnedWrite(),
		hasTop:       ui.NewSignal(false).OwnedWrite(),
		hasBottom:    ui.NewSignal(false).OwnedWrite(),
		hasInspector: ui.NewSignal(false).OwnedWrite(),
		inspOpenFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		inspWidth:    ui.NewSignal(float32(280)).OwnedWrite(),
		inspResize:   ui.NewSignalFunc(inspectorResizeConfig{}, nil).OwnedWrite(),
		inspDragging: ui.NewSignal(false).OwnedWrite(),
	}

	inspOpen := ui.NewMemo(func() bool {
		return sh.hasInspector.Get() && sh.inspOpenFn.Get()()
	})
	inspClosed := ui.NewMemo(func() bool {
		return !inspOpen.Get()
	})
	inspTargetW := ui.NewMemo(func() float32 {
		if !inspOpen.Get() {
			return 0
		}
		cfg := sh.inspResize.Get()
		if cfg.sig != nil {
			w := cfg.sig.Get()
			if w > 0 {
				return clampInspectorWidth(w, cfg.minW, cfg.maxW)
			}
		}
		w := sh.inspWidth.Get()
		if w <= 0 {
			w = 280
		}
		return w
	})

	gripHover := ui.NewSignal(false).OwnedWrite()
	var dragFromW, dragStartX float32

	sh.root = ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				bg := tokSig.Get().BgCanvas
				if sh.hasBg.Get() {
					bg = sh.bg.Get()
				}
				return s.Background(bg)
			}),
		).
		Children(func() {
			sh.topSlot = ui.Column().Style(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if !sh.hasTop.Get() {
						return s.Height(s.Px(0))
					}
					return s.Attr{}
				}),
			)

			ui.Row().
				Style(
					s.Width(s.Fill),
					s.Grow(1),
					s.MinWidth(0),
					s.MinHeight(0),
					s.Align(s.Stretch),
				).
				Children(func() {
					sh.sidebarSlot = ui.Row().Style(
						s.Height(s.Fill),
						s.NoShrink(true),
						s.Align(s.Stretch),
					)

					sh.mainSlot = ui.Column().Style(
						s.Grow(1),
						s.MinWidth(0),
						s.MinHeight(0),
						s.Height(s.Fill),
					)

					sh.inspectorSlot = ui.Column().
						Style(
							s.Height(s.Fill),
							s.NoShrink(true),
							s.Overflow(s.Clip),
							s.Position(s.Relative),
							s.Dynamic(func() s.Attr {
								if sh.inspDragging.Get() {
									return ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: -1}})
								}
								return motion.SidebarWidthTransition()
							}),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								bw := float32(0)
								if inspOpen.Get() {
									bw = 1
								}
								return s.Of(
									s.Width(s.Px(inspTargetW.Get())),
									s.Background(tok.BgSurface),
									s.BorderWidth(0, 0, 0, bw),
									s.BorderColor(tok.BorderSubtle),
								)
							}),
						).
						Children(func() {
							sh.inspectorBody = ui.Column().
								Disabled(inspClosed).
								Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))

							ui.Show(func() bool {
								return sh.inspResize.Get().sig != nil && inspOpen.Get()
							}, func() {
								grip := ui.Box().
									Style(
										s.Position(s.Absolute),
										s.Top(0),
										s.Bottom(0),
										s.Left(0),
										s.Width(6),
										s.Cursor(s.CursorResizeEW),
									).
									OnHover(func(h bool) { gripHover.Set(h) }).
									OnPointer(func(ev ui.PointerEvent) {
										cfg := sh.inspResize.Get()
										if cfg.sig == nil {
											return
										}
										if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
											return
										}
										switch ev.Kind {
										case ui.PointerPress:
											if ev.Clicks == 2 {
												defW := sh.inspWidth.Peek()
												if defW <= 0 {
													defW = 280
												}
												cfg.sig.Set(clampInspectorWidth(defW, cfg.minW, cfg.maxW))
												return
											}
											dragFromW = inspTargetW.Peek()
											dragStartX = ev.Window.X
											sh.inspDragging.Set(true)
										case ui.PointerMove:
											if !sh.inspDragging.Peek() {
												return
											}
											dx := dragStartX - ev.Window.X
											cfg.sig.Set(clampInspectorWidth(dragFromW+dx, cfg.minW, cfg.maxW))
										case ui.PointerRelease, ui.PointerCancel:
											sh.inspDragging.Set(false)
										}
									}).
									Draw(func(p *ui.Painter, r ui.Rect) {
										if !gripHover.Peek() && !sh.inspDragging.Peek() {
											return
										}
										p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: r.H}, tokSig.Peek().Accent, 0)
									})
								ui.Effect(func() {
									tokSig.Get()
									gripHover.Get()
									sh.inspDragging.Get()
									grip.Repaint()
								})
							})
						})
				})

			sh.bottomSlot = ui.Column().Style(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if !sh.hasBottom.Get() {
						return s.Height(s.Px(0))
					}
					return s.Attr{}
				}),
			)
		})

	if fn != nil {
		fn(&AppShellScope{sh: sh})
	}
	return sh
}

func clampInspectorWidth(w, minW, maxW float32) float32 {
	if minW <= 0 {
		minW = 180
	}
	if maxW > 0 && maxW < minW {
		maxW = minW
	}
	if w < minW {
		w = minW
	}
	if maxW > 0 && w > maxW {
		w = maxW
	}
	return w
}

// Top mounts the top chrome slot (such as a TitleBar or Toolbar).
func (sScope *AppShellScope) Top(fn func()) {
	if fn == nil || !sScope.sh.topSlot.Valid() {
		return
	}
	sScope.sh.hasTop.Set(true)
	sScope.sh.topSlot.Children(fn)
}

// Sidebar mounts the left navigation slot (typically a yui.Sidebar).
func (sScope *AppShellScope) Sidebar(fn func()) {
	if fn == nil || !sScope.sh.sidebarSlot.Valid() {
		return
	}
	sScope.sh.sidebarSlot.Children(fn)
}

// Main mounts the flexible primary content region.
func (sScope *AppShellScope) Main(fn func()) {
	if fn == nil || !sScope.sh.mainSlot.Valid() {
		return
	}
	sScope.sh.mainSlot.Children(fn)
}

// Inspector mounts a collapsible right-hand inspector panel controlled by open.
func (sScope *AppShellScope) Inspector(open ui.Reader[bool], fn func()) {
	if fn == nil || !sScope.sh.inspectorBody.Valid() {
		return
	}
	sScope.sh.hasInspector.Set(true)
	sScope.sh.inspOpenFn.Set(anyBoolGetter(open))
	sScope.sh.inspectorBody.Children(fn)
}

// Bottom mounts the bottom bar slot (such as a StatusBar).
func (sScope *AppShellScope) Bottom(fn func()) {
	if fn == nil || !sScope.sh.bottomSlot.Valid() {
		return
	}
	sScope.sh.hasBottom.Set(true)
	sScope.sh.bottomSlot.Children(fn)
}

// InspectorWidth sets the default width in DIPs for the right Inspector panel (default 280).
func (sh *AppShellEl) InspectorWidth(w float32) *AppShellEl {
	if w > 0 {
		sh.inspWidth.Set(w)
	}
	return sh
}

// InspectorResizable enables drag resizing along the left edge of the Inspector panel.
func (sh *AppShellEl) InspectorResizable(width *ui.Signal[float32], minW, maxW float32) *AppShellEl {
	sh.inspResize.Set(inspectorResizeConfig{sig: width, minW: minW, maxW: maxW})
	return sh
}

// ResponsiveSidebar automatically adapts mode when the AppShell crosses compactBelow
// or collapseBelow width breakpoints without overriding manual toggles within a band.
func (sh *AppShellEl) ResponsiveSidebar(mode *ui.Signal[SidebarMode], compactBelow, collapseBelow float32) *AppShellEl {
	if mode == nil {
		return sh
	}
	bandFor := func(w float32) int {
		if w <= 0 {
			return -1
		}
		if collapseBelow > 0 && w < collapseBelow {
			return 2
		}
		if compactBelow > 0 && w < compactBelow {
			return 1
		}
		return 0
	}
	initialized := false
	ui.Watch(func() int {
		return bandFor(sh.root.Size().Get().Width)
	}, func(band, prev int) {
		if band < 0 {
			return
		}
		if !initialized {
			initialized = true
			if band == 2 {
				mode.Set(SidebarCollapsed)
			} else if band == 1 && mode.Peek() == SidebarExpanded {
				mode.Set(SidebarCompact)
			}
			return
		}
		if band == prev {
			return
		}
		switch band {
		case 2:
			mode.Set(SidebarCollapsed)
		case 1:
			mode.Set(SidebarCompact)
		case 0:
			mode.Set(SidebarExpanded)
		}
	})
	return sh
}

// Background overrides the shell's main canvas background color.
func (sh *AppShellEl) Background(c s.Color) *AppShellEl {
	sh.bg.Set(c)
	sh.hasBg.Set(c.IsSet())
	return sh
}

// Style merges additional style attributes onto the AppShell root container.
func (sh *AppShellEl) Style(attrs ...s.Attr) *AppShellEl {
	sh.root.Style(attrs...)
	return sh
}

// Element returns the underlying root ui.Element.
func (sh *AppShellEl) Element() ui.Element {
	return sh.root
}

// VDividerEl is a crisp 1px vertical separator using BorderSubtle.
type VDividerEl struct {
	el ui.Element
}

// VDivider creates a 1px vertical divider line.
func VDivider() *VDividerEl {
	tokSig := theme.Signal()
	el := ui.Box().Style(
		s.Width(1),
		s.Height(s.Fill),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			return s.Background(tokSig.Get().BorderSubtle)
		}),
	)
	return &VDividerEl{el: el}
}

// Height fixes the vertical divider height in DIPs (e.g. 16 inside a Toolbar).
func (v *VDividerEl) Height(h float32) *VDividerEl {
	if h > 0 {
		v.el.Style(s.Height(s.Px(h)))
	}
	return v
}

// MarginY applies vertical top/bottom margin around the divider.
func (v *VDividerEl) MarginY(m float32) *VDividerEl {
	v.el.Style(s.MarginY(m))
	return v
}

// Element returns the underlying ui.Element.
func (v *VDividerEl) Element() ui.Element {
	return v.el
}

// Spacer returns an expanding invisible flex spacer (`Grow(1)`).
func Spacer() ui.Element {
	return ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
}

// ToolbarEl is a structured horizontal desktop action bar with Leading, Center,
// and Trailing slots or freeform Children.
type ToolbarEl struct {
	root         ui.Element
	leadingSlot  ui.Element
	centerSlot   ui.Element
	trailingSlot ui.Element
	compact      *ui.Signal[bool]
	borderTop    *ui.Signal[bool]
	borderBottom *ui.Signal[bool]
	bg           *ui.Signal[s.Color]
	hasBg        *ui.Signal[bool]
	hasCenter    *ui.Signal[bool]
	hasCustom    *ui.Signal[bool]
}

// Toolbar creates a Warm & Quiet horizontal toolbar.
func Toolbar() *ToolbarEl {
	tokSig := theme.Signal()
	tb := &ToolbarEl{
		compact:      ui.NewSignal(false).OwnedWrite(),
		borderTop:    ui.NewSignal(false).OwnedWrite(),
		borderBottom: ui.NewSignal(true).OwnedWrite(),
		bg:           ui.NewSignal(s.Color{}).OwnedWrite(),
		hasBg:        ui.NewSignal(false).OwnedWrite(),
		hasCenter:    ui.NewSignal(false).OwnedWrite(),
		hasCustom:    ui.NewSignal(false).OwnedWrite(),
	}

	tb.root = ui.Row().
		Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				bg := tok.BgSurface
				if tb.hasBg.Get() {
					bg = tb.bg.Get()
				}
				padY := float32(8)
				padX := tok.Space.MD
				if tb.compact.Get() {
					padY = 5
					padX = tok.Space.SM
				}
				var bt, bb float32
				if tb.borderTop.Get() {
					bt = 1
				}
				if tb.borderBottom.Get() {
					bb = 1
				}
				return s.Of(
					s.Background(bg),
					s.Padding(padY, padX),
					s.Gap(tok.Space.SM),
					s.BorderWidth(bt, 0, bb, 0),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).
		Children(func() {
			tb.leadingSlot = ui.Row().Hidden(tb.hasCustom).Style(
				s.Align(s.Center),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.SM) }),
			)
			tb.centerSlot = ui.Row().Hidden(tb.hasCustom).Style(
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					if !tb.hasCenter.Get() {
						return s.Width(s.Px(0))
					}
					return s.Of(s.Grow(1), s.MinWidth(0), s.Gap(tokSig.Get().Space.SM))
				}),
			)
			tb.trailingSlot = ui.Row().Hidden(tb.hasCustom).Style(
				s.Align(s.Center),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.SM) }),
			)
		})

	return tb
}

// Leading mounts controls on the leading (left) side of the toolbar.
func (tb *ToolbarEl) Leading(fn func()) *ToolbarEl {
	if fn != nil && tb.leadingSlot.Valid() {
		tb.leadingSlot.Children(fn)
	}
	return tb
}

// Center mounts controls in the center of the toolbar.
func (tb *ToolbarEl) Center(fn func()) *ToolbarEl {
	if fn != nil && tb.centerSlot.Valid() {
		tb.hasCenter.Set(true)
		tb.centerSlot.Children(fn)
	}
	return tb
}

// Trailing mounts controls on the trailing (right) side of the toolbar.
func (tb *ToolbarEl) Trailing(fn func()) *ToolbarEl {
	if fn != nil && tb.trailingSlot.Valid() {
		tb.trailingSlot.Children(fn)
	}
	return tb
}

// Children replaces the toolbar interior with custom direct children.
func (tb *ToolbarEl) Children(fn func()) *ToolbarEl {
	if fn != nil && tb.root.Valid() {
		tb.hasCustom.Set(true)
		tb.root.Children(fn)
	}
	return tb
}

// Compact reduces vertical and horizontal toolbar padding.
func (tb *ToolbarEl) Compact() *ToolbarEl {
	tb.compact.Set(true)
	return tb
}

// BorderBottom toggles the 1px bottom hairline border (default true).
func (tb *ToolbarEl) BorderBottom(show bool) *ToolbarEl {
	tb.borderBottom.Set(show)
	return tb
}

// BorderTop toggles a 1px top hairline border (default false).
func (tb *ToolbarEl) BorderTop(show bool) *ToolbarEl {
	tb.borderTop.Set(show)
	return tb
}

// Background overrides the toolbar background color.
func (tb *ToolbarEl) Background(c s.Color) *ToolbarEl {
	tb.bg.Set(c)
	tb.hasBg.Set(c.IsSet())
	return tb
}

// Padding overrides the toolbar padding.
func (tb *ToolbarEl) Padding(v ...float32) *ToolbarEl {
	if len(v) > 0 {
		tb.root.Style(s.Padding(v[0], v[1:]...))
	}
	return tb
}

// Gap overrides the spacing between toolbar slots or direct children.
func (tb *ToolbarEl) Gap(g float32) *ToolbarEl {
	tb.root.Style(s.Gap(g))
	return tb
}

// Element returns the underlying ui.Element.
func (tb *ToolbarEl) Element() ui.Element {
	return tb.root
}

// PageHeaderEl displays a page title, optional subtitle, leading badge/icon, and trailing actions.
type PageHeaderEl struct {
	root         ui.Element
	leadingSlot  ui.Element
	actionsSlot  ui.Element
	hasLeading   *ui.Signal[bool]
	hasActions   *ui.Signal[bool]
	borderBottom *ui.Signal[bool]
}

// PageHeader creates a structured desktop view header. Pass "" for subtitle to omit it.
func PageHeader[T, S ui.StringValue](title T, subtitle S) *PageHeaderEl {
	tokSig := theme.Signal()
	getTitle := stringGetter(title)
	getSub := stringGetter(subtitle)

	ph := &PageHeaderEl{
		hasLeading:   ui.NewSignal(false).OwnedWrite(),
		hasActions:   ui.NewSignal(false).OwnedWrite(),
		borderBottom: ui.NewSignal(true).OwnedWrite(),
	}

	ph.root = ui.Row().
		Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				var bb float32
				if ph.borderBottom.Get() {
					bb = 1
				}
				return s.Of(
					s.Background(tok.BgSurface),
					s.Padding(tok.Space.MD, tok.Space.LG),
					s.Gap(tok.Space.MD),
					s.BorderWidth(0, 0, bb, 0),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).
		Children(func() {
			ui.Row().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.MD) }),
			).Children(func() {
				ph.leadingSlot = ui.Row().Style(
					s.Align(s.Center),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						if !ph.hasLeading.Get() {
							return s.Width(s.Px(0))
						}
						return s.Attr{}
					}),
				)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Show(func() bool { return getTitle() != "" }, func() {
						ui.Text(getTitle).Style(
							s.SingleLine(true),
							s.FontWeight(600),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Title), s.TextColor(tok.TextPrimary))
							}),
						)
					})
					ui.Show(func() bool { return getSub() != "" }, func() {
						ui.Text(getSub).Style(
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
				})
			})

			ph.actionsSlot = ui.Row().Style(
				s.Align(s.Center),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if !ph.hasActions.Get() {
						return s.Width(s.Px(0))
					}
					return s.Gap(tokSig.Get().Space.SM)
				}),
			)
		})

	return ph
}

// Leading mounts an icon, avatar, or back button before the page title.
func (ph *PageHeaderEl) Leading(fn func()) *PageHeaderEl {
	if fn != nil && ph.leadingSlot.Valid() {
		ph.hasLeading.Set(true)
		ph.leadingSlot.Children(fn)
	}
	return ph
}

// Actions mounts action controls on the trailing edge of the header.
func (ph *PageHeaderEl) Actions(fn func()) *PageHeaderEl {
	if fn != nil && ph.actionsSlot.Valid() {
		ph.hasActions.Set(true)
		ph.actionsSlot.Children(fn)
	}
	return ph
}

// BorderBottom toggles the 1px bottom border (default true).
func (ph *PageHeaderEl) BorderBottom(show bool) *PageHeaderEl {
	ph.borderBottom.Set(show)
	return ph
}

// Padding overrides the page header padding.
func (ph *PageHeaderEl) Padding(v ...float32) *PageHeaderEl {
	if len(v) > 0 {
		ph.root.Style(s.Padding(v[0], v[1:]...))
	}
	return ph
}

// Element returns the underlying ui.Element.
func (ph *PageHeaderEl) Element() ui.Element {
	return ph.root
}

// StatusBarEl is a compact 28px bottom status strip with Leading and Trailing slots.
type StatusBarEl struct {
	root         ui.Element
	leadingSlot  ui.Element
	trailingSlot ui.Element
}

// StatusBar creates a 28px bottom status bar styled from the active theme.
func StatusBar() *StatusBarEl {
	tokSig := theme.Signal()
	sb := &StatusBarEl{}

	sb.root = ui.Row().
		Style(
			s.Width(s.Fill),
			s.Height(28),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.PaddingX(12),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				return s.Of(
					s.Background(tok.BgSurface),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(tok.BorderSubtle),
					s.Gap(tok.Space.MD),
				)
			}),
		).
		Children(func() {
			sb.leadingSlot = ui.Row().Style(
				s.Align(s.Center),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.SM) }),
			)
			sb.trailingSlot = ui.Row().Style(
				s.Align(s.Center),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.SM) }),
			)
		})

	return sb
}

// Leading mounts status items on the left side of the StatusBar.
func (sb *StatusBarEl) Leading(fn func()) *StatusBarEl {
	if fn != nil && sb.leadingSlot.Valid() {
		sb.leadingSlot.Children(fn)
	}
	return sb
}

// Trailing mounts status items on the right side of the StatusBar.
func (sb *StatusBarEl) Trailing(fn func()) *StatusBarEl {
	if fn != nil && sb.trailingSlot.Valid() {
		sb.trailingSlot.Children(fn)
	}
	return sb
}

// Element returns the underlying ui.Element.
func (sb *StatusBarEl) Element() ui.Element {
	return sb.root
}

// StatusItemEl is a compact status indicator item inside a StatusBar.
type StatusItemEl struct {
	el      ui.Element
	tone    *ui.Signal[Tone]
	hasTone *ui.Signal[bool]
	iconFn  *ui.Signal[func() *ui.SVG]
	clickFn *ui.Signal[func()]
}

// StatusItem creates a compact caption item for use inside StatusBar (icon may be nil).
func StatusItem[V ui.StringValue](icon any, text V) *StatusItemEl {
	tokSig := theme.Signal()
	it := &StatusItemEl{
		tone:    ui.NewSignal(ToneNeutral).OwnedWrite(),
		hasTone: ui.NewSignal(false).OwnedWrite(),
		iconFn:  ui.NewSignalFunc(svgGetter(icon), nil).OwnedWrite(),
		clickFn: ui.NewSignalFunc((func())(nil), nil).OwnedWrite(),
	}

	fgColor := ui.NewMemo(func() s.Color {
		tok := tokSig.Get()
		if !it.hasTone.Get() || it.tone.Get() == ToneNeutral {
			return tok.TextSecondary
		}
		_, _, _, fg := toneColors(tok, it.tone.Get())
		return fg
	})

	it.el = ui.ButtonBase().
		Group().
		Label(text).
		FocusRing(true).
		FocusRingOffset(1).
		Style(
			s.Height(20),
			s.PaddingX(6),
			s.Gap(5),
			s.Align(s.Center),
			s.NoShrink(true),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				rad := s.Radius(4)
				if it.clickFn.Get() != nil {
					return s.Of(
						rad,
						s.Background(s.Transparent),
						s.Hover(s.Background(tok.BgHover)),
						s.Pressed(s.Background(tok.BgPressed)),
						s.Cursor(s.CursorPointer),
					)
				}
				return s.Of(rad, s.Background(s.Transparent), s.Cursor(s.CursorDefault))
			}),
		).
		OnClick(func() {
			if fn := it.clickFn.Peek(); fn != nil {
				fn()
			}
		}).
		Children(func() {
			ui.Show(func() bool { return it.iconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return it.iconFn.Get()() }).Style(
					s.Width(12),
					s.Height(12),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						return s.TextColor(fgColor.Get())
					}),
				)
			})
			ui.Text(text).Style(
				s.SingleLine(true),
				s.FontSize(11.5),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					return s.TextColor(fgColor.Get())
				}),
			)
		})

	return it
}

// Tone sets a semantic highlight tone on the status item.
func (it *StatusItemEl) Tone(t Tone) *StatusItemEl {
	it.tone.Set(t)
	it.hasTone.Set(true)
	return it
}

// OnClick makes the status item interactive and invokes fn when clicked.
func (it *StatusItemEl) OnClick(fn func()) *StatusItemEl {
	it.clickFn.Set(fn)
	return it
}

// Element returns the underlying ui.Element.
func (it *StatusItemEl) Element() ui.Element {
	return it.el
}
