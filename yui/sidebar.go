package yui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// SidebarMode selects one of the three layout states of a collapsible Sidebar.
//
// Most desktop apps pick a two-state pair rather than cycling all three states—either
// Expanded ⇄ Compact (icon rail, via ToggleCompact) or Expanded ⇄ Collapsed (full hide,
// via ToggleCollapsed). Passing an explicit two-state pair to SidebarToggle gives users
// crisp single-click toggling.
type SidebarMode uint8

const (
	// SidebarExpanded shows the full sidebar with icons, labels, section titles, and badges.
	SidebarExpanded SidebarMode = iota
	// SidebarCompact narrows the sidebar to a centered icon rail with side tooltips.
	SidebarCompact
	// SidebarCollapsed collapses the sidebar smoothly to 0 DIPs width.
	SidebarCollapsed
)

// String returns the human-readable label for a SidebarMode.
func (m SidebarMode) String() string {
	switch m {
	case SidebarCompact:
		return "Compact"
	case SidebarCollapsed:
		return "Collapsed"
	default:
		return "Expanded"
	}
}

// Next cycles through Expanded -> Compact -> Collapsed -> Expanded.
func (m SidebarMode) Next() SidebarMode {
	switch m {
	case SidebarExpanded:
		return SidebarCompact
	case SidebarCompact:
		return SidebarCollapsed
	default:
		return SidebarExpanded
	}
}

// ToggleCompact switches between Expanded and Compact (recovering from Collapsed to Expanded).
func (m SidebarMode) ToggleCompact() SidebarMode {
	if m == SidebarExpanded {
		return SidebarCompact
	}
	return SidebarExpanded
}

// ToggleCollapsed switches between Expanded/Compact and Collapsed.
func (m SidebarMode) ToggleCollapsed() SidebarMode {
	if m == SidebarCollapsed {
		return SidebarExpanded
	}
	return SidebarCollapsed
}

// SidebarSide selects which edge of the parent layout the Sidebar anchors to.
type SidebarSide uint8

const (
	// SidebarLeft anchors the sidebar on the left with a right-edge border and resize grip.
	SidebarLeft SidebarSide = iota
	// SidebarRight anchors the sidebar on the right with a left-edge border and resize grip.
	SidebarRight
)

type sidebarResizeConfig struct {
	sig  *ui.Signal[float32]
	minW float32
	maxW float32
}

// SidebarEl is a collapsible desktop navigation sidebar supporting Expanded, Compact
// (icon rail), and Collapsed (0 DIPs) modes so applications can pick any two-state
// toggle pair, with spring width transitions, zero-jitter icon alignment, side tooltips,
// keyboard navigation, and optional pointer drag resizing.
type SidebarEl struct {
	root        ui.Element
	headerSlot  ui.Element
	footerSlot  ui.Element
	navCol      ui.Element
	mode        *ui.Signal[SidebarMode]
	selected    *ui.Signal[string]
	expandedW   *ui.Signal[float32]
	compactW    *ui.Signal[float32]
	side        *ui.Signal[SidebarSide]
	showBorder  *ui.Signal[bool]
	bg          *ui.Signal[s.Color]
	hasBg       *ui.Signal[bool]
	resizeCfg   *ui.Signal[sidebarResizeConfig]
	snapCompact *ui.Signal[float32]
	dragging    *ui.Signal[bool]
	hasHeader   *ui.Signal[bool]
	hasFooter   *ui.Signal[bool]
	onSelect    func(id string)
	items       []*SidebarItemEl
	sectionSeq  int
}

// SidebarScope builds structured sections, items, header, and footer inside a Sidebar.
type SidebarScope struct {
	sb         *SidebarEl
	curSection int
	subSeq     int
}

// SidebarItemEl configures an individual navigation item inside a Sidebar.
type SidebarItemEl struct {
	el         ui.Element
	id         string
	order      [2]int
	iconFn     *ui.Signal[func() *ui.SVG]
	badgeFn    *ui.Signal[func() string]
	badgeTone  *ui.Signal[Tone]
	shortcutFn *ui.Signal[func() string]
	tooltipFn  *ui.Signal[func() string]
	disabledFn *ui.Signal[func() bool]
	disabled   *ui.Memo[bool]
	onClick    func()
}

// Sidebar creates a collapsible sidebar bound to mode and selected item ID.
// It supports Expanded, Compact, and Collapsed layout states—pair it with an explicit
// two-state SidebarToggle (such as SidebarExpanded, SidebarCompact or
// SidebarExpanded, SidebarCollapsed) for single-click toggling. Passing nil for mode
// or selected creates a self-contained internal signal.
func Sidebar(mode *ui.Signal[SidebarMode], selected *ui.Signal[string], fn func(sb *SidebarScope)) *SidebarEl {
	if mode == nil {
		mode = ui.NewSignal(SidebarExpanded).OwnedWrite()
	}
	if selected == nil {
		selected = ui.NewSignal("").OwnedWrite()
	}

	tokSig := theme.Signal()
	sb := &SidebarEl{
		mode:        mode,
		selected:    selected,
		expandedW:   ui.NewSignal(float32(228)).OwnedWrite(),
		compactW:    ui.NewSignal(float32(56)).OwnedWrite(),
		side:        ui.NewSignal(SidebarLeft).OwnedWrite(),
		showBorder:  ui.NewSignal(true).OwnedWrite(),
		bg:          ui.NewSignal(s.Color{}).OwnedWrite(),
		hasBg:       ui.NewSignal(false).OwnedWrite(),
		resizeCfg:   ui.NewSignalFunc(sidebarResizeConfig{}, nil).OwnedWrite(),
		snapCompact: ui.NewSignal(float32(0)).OwnedWrite(),
		dragging:    ui.NewSignal(false).OwnedWrite(),
		hasHeader:   ui.NewSignal(false).OwnedWrite(),
		hasFooter:   ui.NewSignal(false).OwnedWrite(),
	}

	isExpanded := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarExpanded })
	isCollapsed := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarCollapsed })
	ui.Watch(isExpanded.Get, func(exp, _ bool) {
		if !exp && sb.dragging.Peek() {
			sb.dragging.Set(false)
		}
	})

	targetWidth := ui.NewMemo(func() float32 {
		switch sb.mode.Get() {
		case SidebarCollapsed:
			return 0
		case SidebarCompact:
			w := sb.compactW.Get()
			if w < 40 {
				w = 40
			}
			return w
		default:
			cfg := sb.resizeCfg.Get()
			if cfg.sig != nil {
				w := cfg.sig.Get()
				if w > 0 {
					return clampSidebarWidth(w, cfg.minW, cfg.maxW)
				}
			}
			w := sb.expandedW.Get()
			if w <= 0 {
				w = 228
			}
			return w
		}
	})

	var gripHover = ui.NewSignal(false).OwnedWrite()
	var dragFromW, dragStartX, lastRawW float32

	sb.root = ui.Column().
		Role(ui.RoleTree).
		Style(
			s.Height(s.Fill),
			s.NoShrink(true),
			s.Overflow(s.Clip),
			s.Position(s.Relative),
			s.Dynamic(func() s.Attr {
				if sb.dragging.Get() {
					return ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: -1}})
				}
				return motion.SidebarWidthTransition()
			}),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				bg := tok.BgSurface
				if sb.hasBg.Get() {
					bg = sb.bg.Get()
				}
				var bw s.Attr
				if sb.showBorder.Get() && !isCollapsed.Get() {
					if sb.side.Get() == SidebarRight {
						bw = s.BorderWidth(0, 0, 0, 1)
					} else {
						bw = s.BorderWidth(0, 1, 0, 0)
					}
				} else {
					bw = s.BorderWidth(0)
				}
				return s.Of(
					s.Width(s.Px(targetWidth.Get())),
					s.Background(bg),
					bw,
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).
		OnKey(func(k ui.KeyEvent) bool {
			if isCollapsed.Peek() || k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyDown:
				return sb.moveSelection(1)
			case ui.KeyUp:
				return sb.moveSelection(-1)
			case ui.KeyHome:
				return sb.selectEdge(true)
			case ui.KeyEnd:
				return sb.selectEdge(false)
			default:
				return false
			}
		}).
		Children(func() {
			sb.headerSlot = ui.Column().
				Disabled(isCollapsed).
				Style(
					s.Width(s.Fill),
					s.NoShrink(true),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						if !sb.hasHeader.Get() {
							return s.Height(s.Px(0))
						}
						return s.Attr{}
					}),
				)

			scrollBody := Scroll().
				Disabled(isCollapsed).
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			scrollBody.Children(func() {
				sb.navCol = ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(8, 8),
					s.Gap(2),
				)
	scope := &SidebarScope{sb: sb, curSection: 0}
	sb.sectionSeq = 1
	sb.navCol.Children(func() {
		if fn != nil {
			fn(scope)
		}
	})
			})

			sb.footerSlot = ui.Column().
				Disabled(isCollapsed).
				Style(
					s.Width(s.Fill),
					s.NoShrink(true),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						if !sb.hasFooter.Get() {
							return s.Of(s.Height(s.Px(0)), s.BorderWidth(0))
						}
						bw := float32(1)
						if isCollapsed.Get() {
							bw = 0
						}
						return s.Of(
							s.Padding(8, 8),
							s.Gap(2),
							s.BorderWidth(bw, 0, 0, 0),
							s.BorderColor(tok.BorderSubtle),
						)
					}),
				)

			ui.Show(func() bool {
				return sb.resizeCfg.Get().sig != nil && isExpanded.Get()
			}, func() {
				grip := ui.Box().
					DragAxis(s.Horizontal).
					Style(
						s.Position(s.Absolute),
						s.Top(0),
						s.Bottom(0),
						s.Width(6),
						s.Cursor(s.CursorResizeEW),
						s.Dynamic(func() s.Attr {
							if sb.side.Get() == SidebarRight {
								return s.Left(0)
							}
							return s.Right(0)
						}),
					).
					OnHover(func(h bool) { gripHover.Set(h) }).
					OnPointer(func(ev ui.PointerEvent) {
						cfg := sb.resizeCfg.Peek()
						if cfg.sig == nil {
							return
						}
						if ev.Button != 0 && (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) {
							return
						}
						switch ev.Kind {
						case ui.PointerPress:
							if ev.Clicks == 2 {
								defW := sb.expandedW.Peek()
								if defW <= 0 {
									defW = 228
								}
								cfg.sig.Set(clampSidebarWidth(defW, cfg.minW, cfg.maxW))
								return
							}
							dragFromW = targetWidth.Peek()
							dragStartX = ev.Window.X
							lastRawW = dragFromW
							sb.dragging.Set(true)
						case ui.PointerMove:
							if !sb.dragging.Peek() {
								return
							}
							dx := ev.Window.X - dragStartX
							if sb.side.Peek() == SidebarRight {
								dx = -dx
							}
							raw := dragFromW + dx
							lastRawW = raw
							cfg.sig.Set(clampSidebarWidth(raw, cfg.minW, cfg.maxW))
						case ui.PointerRelease, ui.PointerCancel:
							wasDragging := sb.dragging.Peek()
							sb.dragging.Set(false)
							if wasDragging {
								thresh := sb.snapCompact.Peek()
								if thresh > 0 && lastRawW < thresh {
									restoreW := clampSidebarWidth(dragFromW, cfg.minW, cfg.maxW)
									cfg.sig.Set(restoreW)
									sb.mode.Set(SidebarCompact)
								}
							}
						}
					}).
					Draw(func(p *ui.Painter, r ui.Rect) {
						if !gripHover.Peek() && !sb.dragging.Peek() {
							return
						}
						tok := tokSig.Peek()
						x := r.X + r.W - 2
						if sb.side.Peek() == SidebarRight {
							x = r.X
						}
						p.Fill(ui.Rect{X: x, Y: r.Y, W: 2, H: r.H}, tok.Accent, 0)
					})
				ui.Effect(func() {
					tokSig.Get()
					gripHover.Get()
					sb.dragging.Get()
					sb.side.Get()
					grip.Repaint()
				})
			})
		})

	return sb
}

func clampSidebarWidth(w, minW, maxW float32) float32 {
	if minW <= 0 {
		minW = 140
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

func (sb *SidebarEl) registerItem(it *SidebarItemEl) {
	sb.items = append(sb.items, it)
	slices.SortStableFunc(sb.items, func(a, b *SidebarItemEl) int {
		if a.order[0] != b.order[0] {
			if a.order[0] < b.order[0] {
				return -1
			}
			return 1
		}
		if a.order[1] < b.order[1] {
			return -1
		}
		if a.order[1] > b.order[1] {
			return 1
		}
		return 0
	})
	ui.OnCleanup(func() {
		for i, cur := range sb.items {
			if cur == it {
				sb.items = append(sb.items[:i], sb.items[i+1:]...)
				break
			}
		}
	})
}

func (sb *SidebarEl) activateItem(it *SidebarItemEl) {
	if it == nil || it.disabled.Peek() {
		return
	}
	if sb.selected != nil {
		sb.selected.Set(it.id)
	}
	if sb.onSelect != nil {
		sb.onSelect(it.id)
	}
	if it.onClick != nil {
		it.onClick()
	}
}

func (sb *SidebarEl) enabledItems() []*SidebarItemEl {
	out := make([]*SidebarItemEl, 0, len(sb.items))
	for _, it := range sb.items {
		if it.el.Valid() && !it.disabled.Peek() {
			out = append(out, it)
		}
	}
	return out
}

func (sb *SidebarEl) moveSelection(delta int) bool {
	items := sb.enabledItems()
	if len(items) == 0 {
		return false
	}
	curID := ""
	if sb.selected != nil {
		curID = sb.selected.Peek()
	}
	curIdx := -1
	for i, it := range items {
		if it.id == curID {
			curIdx = i
			break
		}
	}
	nextIdx := 0
	if curIdx >= 0 {
		nextIdx = curIdx + delta
		if nextIdx < 0 {
			nextIdx = 0
		} else if nextIdx >= len(items) {
			nextIdx = len(items) - 1
		}
	} else if delta < 0 {
		nextIdx = len(items) - 1
	}
	sb.activateItem(items[nextIdx])
	return true
}

func (sb *SidebarEl) selectEdge(first bool) bool {
	items := sb.enabledItems()
	if len(items) == 0 {
		return false
	}
	if first {
		sb.activateItem(items[0])
	} else {
		sb.activateItem(items[len(items)-1])
	}
	return true
}

// ExpandedWidth sets the default width in DIPs when expanded (default 228).
func (sb *SidebarEl) ExpandedWidth(w float32) *SidebarEl {
	if w > 0 {
		sb.expandedW.Set(w)
	}
	return sb
}

// CompactWidth sets the width in DIPs for the icon-rail compact mode (default 56).
func (sb *SidebarEl) CompactWidth(w float32) *SidebarEl {
	if w > 0 {
		sb.compactW.Set(w)
	}
	return sb
}

// Side selects whether the sidebar is anchored on the left or right edge.
func (sb *SidebarEl) Side(side SidebarSide) *SidebarEl {
	sb.side.Set(side)
	return sb
}

// Resizable enables pointer drag resizing along the inner edge while expanded.
func (sb *SidebarEl) Resizable(width *ui.Signal[float32], minW, maxW float32) *SidebarEl {
	sb.resizeCfg.Set(sidebarResizeConfig{sig: width, minW: minW, maxW: maxW})
	return sb
}

// SnapCompactThreshold enables automatic snapping to SidebarCompact when the user
// drags a resizable sidebar narrower than px and releases the pointer (0 disables).
func (sb *SidebarEl) SnapCompactThreshold(px float32) *SidebarEl {
	if px < 0 {
		px = 0
	}
	sb.snapCompact.Set(px)
	return sb
}

// Border toggles the 1px vertical edge border between the sidebar and main content.
func (sb *SidebarEl) Border(show bool) *SidebarEl {
	sb.showBorder.Set(show)
	return sb
}

// Background overrides the sidebar surface background color.
func (sb *SidebarEl) Background(c s.Color) *SidebarEl {
	sb.bg.Set(c)
	sb.hasBg.Set(c.IsSet())
	return sb
}

// OnSelect registers a callback invoked whenever the selected item ID changes via interaction.
func (sb *SidebarEl) OnSelect(fn func(id string)) *SidebarEl {
	sb.onSelect = fn
	return sb
}

// Style merges additional style attributes onto the sidebar root container.
func (sb *SidebarEl) Style(attrs ...s.Attr) *SidebarEl {
	sb.root.Style(attrs...)
	return sb
}

// Element returns the underlying root ui.Element.
func (sb *SidebarEl) Element() ui.Element {
	return sb.root
}

// Mode returns a reactive reader of the current SidebarMode.
func (sc *SidebarScope) Mode() ui.Reader[SidebarMode] {
	return sc.sb.mode
}

// IsCompact returns a reactive reader that is true when mode == SidebarCompact.
func (sc *SidebarScope) IsCompact() ui.Reader[bool] {
	return ui.NewMemo(func() bool { return sc.sb.mode.Get() == SidebarCompact })
}

// IsCollapsed returns a reactive reader that is true when mode == SidebarCollapsed.
func (sc *SidebarScope) IsCollapsed() ui.Reader[bool] {
	return ui.NewMemo(func() bool { return sc.sb.mode.Get() == SidebarCollapsed })
}

// Header mounts a pinned non-scrolling header area at the top of the sidebar.
func (sc *SidebarScope) Header(fn func()) {
	if fn == nil || !sc.sb.headerSlot.Valid() {
		return
	}
	sc.sb.hasHeader.Set(true)
	sc.sb.headerSlot.Children(fn)
}

// Footer mounts a pinned non-scrolling footer area at the bottom of the sidebar.
func (sc *SidebarScope) Footer(fn func()) {
	if fn == nil || !sc.sb.footerSlot.Valid() {
		return
	}
	sc.sb.hasFooter.Set(true)
	sc.sb.footerSlot.Children(fn)
}

// Divider renders a subtle 1px horizontal divider inside the scrollable navigation area.
func (sc *SidebarScope) Divider() {
	tokSig := theme.Signal()
	ui.Box().Style(
		s.Width(s.Fill),
		s.Height(1),
		s.NoShrink(true),
		s.Margin(4, 8),
		s.Dynamic(func() s.Attr {
			return s.Background(tokSig.Get().BorderSubtle)
		}),
	)
}

// Custom mounts arbitrary elements inside the scrollable sidebar navigation body.
func (sc *SidebarScope) Custom(fn func()) {
	if fn != nil {
		fn()
	}
}

// Section groups items under a subtle section title when expanded, automatically
// collapsing the title into a clean horizontal divider in compact icon-rail mode.
func (sc *SidebarScope) Section(title string, fn func()) {
	tokSig := theme.Signal()
	sb := sc.sb
	secIdx := sb.sectionSeq
	sb.sectionSeq++
	prevSec := sc.curSection
	prevSub := sc.subSeq
	sc.curSection = secIdx
	sc.subSeq = 0

	isExpanded := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarExpanded })
	isCompact := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarCompact })

	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(2)).Children(func() {
		ui.Show(isExpanded.Get, func() {
			if title != "" {
				topPad := float32(6)
				if secIdx == 1 {
					topPad = 2
				}
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(topPad, 8, 2, 10),
					s.NoShrink(true),
					s.Overflow(s.Clip),
					motion.PanelFadeTransition(),
				).Children(func() {
					ui.Text(title).Style(
						s.SingleLine(true),
						s.FontWeight(600),
						s.Dynamic(func() s.Attr {
							return s.Of(s.FontSize(10.5), s.TextColor(tokSig.Get().TextDisabled))
						}),
					)
				})
			}
		})
		ui.Show(isCompact.Get, func() {
			if secIdx > 1 {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(1),
					s.Margin(4, 8),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr { return s.Background(tokSig.Get().BorderSubtle) }),
				)
			}
		})
		if fn != nil {
			fn()
		}
	})

	sc.curSection = prevSec
	sc.subSeq = prevSub
}

// CollapsibleSection creates an expandable navigation section when expanded. In
// compact icon-rail mode, items remain directly accessible beneath a subtle divider.
func (sc *SidebarScope) CollapsibleSection(title string, open *ui.Signal[bool], fn func()) {
	if open == nil {
		open = ui.NewSignal(true).OwnedWrite()
	}
	tokSig := theme.Signal()
	sb := sc.sb
	secIdx := sb.sectionSeq
	sb.sectionSeq++
	prevSec := sc.curSection
	prevSub := sc.subSeq
	sc.curSection = secIdx
	sc.subSeq = 0

	isExpanded := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarExpanded })
	isCompact := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarCompact })
	panelVisible := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarCompact || open.Get() })

	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(2)).Children(func() {
		ui.Show(isExpanded.Get, func() {
			topMargin := float32(6)
			if secIdx == 1 {
				topMargin = 0
			}
			ui.ButtonBase().
				Label(title).
				FocusRing(true).
				FocusRingOffset(1).
				Style(
					s.Width(s.Fill),
					s.Height(26),
					s.MarginTop(topMargin),
					s.Padding(0, 8, 0, 10),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.NoShrink(true),
					s.Overflow(s.Clip),
					s.Cursor(s.CursorPointer),
					motion.ColorTransition(),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(
							s.Radius(tok.Radius.Control),
							s.Background(s.Transparent),
							s.Hover(s.Background(tok.BgHover)),
							s.Pressed(s.Background(tok.BgPressed)),
						)
					}),
				).
				OnClick(func() { open.Set(!open.Peek()) }).
				Children(func() {
					ui.Text(title).Style(
						s.SingleLine(true),
						s.FontWeight(600),
						s.Grow(1),
						s.MinWidth(0),
						s.Dynamic(func() s.Attr {
							return s.Of(s.FontSize(10.5), s.TextColor(tokSig.Get().TextDisabled))
						}),
					)
					ui.Icon(IconChevronRight()).Style(
						s.Width(13),
						s.Height(13),
						s.NoShrink(true),
						s.Origin(0.5, 0.5),
						s.Rotate(0),
						s.When(open, s.Rotate(90)),
						collapsibleChevronTransition,
						s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextDisabled) }),
					)
				})
		})

		ui.Show(isCompact.Get, func() {
			if secIdx > 1 {
				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(1),
					s.Margin(4, 8),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr { return s.Background(tokSig.Get().BorderSubtle) }),
				)
			}
		})

		ui.Show(panelVisible.Get, func() {
			panel := ui.Column().Style(
				s.Width(s.Fill),
				s.Gap(2),
				s.Overflow(s.Clip),
				collapsiblePanelTransition,
				s.Enter(s.Collapse(true), s.Opacity(0)),
				s.Exit(s.Collapse(true), s.Opacity(0)),
			)
			panel.Children(func() {
				if fn == nil {
					return
				}
				savedSec, savedSub := sc.curSection, sc.subSeq
				sc.curSection, sc.subSeq = secIdx, 0
				defer func() {
					sc.curSection, sc.subSeq = savedSec, savedSub
				}()
				fn()
			})
		})
	})

	sc.curSection = prevSec
	sc.subSeq = prevSub
}

// Item adds a selectable navigation row with zero-jitter leading icon alignment
// and automatic side tooltips when narrowed to Compact mode.
func (sc *SidebarScope) Item(id string, icon any, label any) *SidebarItemEl {
	tokSig := theme.Signal()
	sb := sc.sb
	subIdx := sc.subSeq
	sc.subSeq++

	getLabel := anyStringGetter(label)
	it := &SidebarItemEl{
		id:         id,
		order:      [2]int{sc.curSection, subIdx},
		iconFn:     ui.NewSignalFunc(svgGetter(icon), nil).OwnedWrite(),
		badgeFn:    ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		badgeTone:  ui.NewSignal(ToneAccent).OwnedWrite(),
		shortcutFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		tooltipFn:  ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
	}

	isExpanded := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarExpanded })
	isCompact := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarCompact })
	isCollapsed := ui.NewMemo(func() bool { return sb.mode.Get() == SidebarCollapsed })
	it.disabled = ui.NewMemo(func() bool {
		return isCollapsed.Get() || it.disabledFn.Get()()
	})
	isSelected := ui.NewMemo(func() bool {
		return sb.selected != nil && sb.selected.Get() == id
	})
	selProgress := ui.AnimateTo(func() float32 {
		if isSelected.Get() {
			return 1
		}
		return 0
	}, motion.TabSlide)

	compactInnerW := ui.NewMemo(func() float32 {
		w := sb.compactW.Get()
		if w < 40 {
			w = 40
		}
		inner := w - 16
		if inner < 28 {
			inner = 28
		}
		return inner
	})

	getBadge := func() string { return it.badgeFn.Get()() }
	getShortcut := func() string { return it.shortcutFn.Get()() }

	it.el = ui.ButtonBase().
		Key("sidebar-item-" + id).
		Group().
		Role(ui.RoleTreeItem).
		Label(getLabel).
		Checked(isSelected.Get).
		Disabled(it.disabled).
		FocusRing(true).
		FocusRingOffset(1).
		Style(
			s.Width(s.Fill),
			s.Height(34),
			s.NoShrink(true),
			s.Overflow(s.Clip),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Padding(0),
			s.Position(s.Relative),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				rad := s.Radius(tok.Radius.Control)
				if it.disabled.Get() {
					return s.Of(rad, s.Background(s.Transparent), s.Cursor(s.CursorDefault))
				}
				if isSelected.Get() {
					return s.Of(
						rad,
						s.Background(tok.BgMuted),
						s.Hover(s.Background(tok.BgMuted)),
						s.Pressed(s.Background(tok.BgPressed)),
						s.Cursor(s.CursorPointer),
					)
				}
				return s.Of(
					rad,
					s.Background(s.Transparent),
					s.Hover(s.Background(tok.BgHover)),
					s.Pressed(s.Background(tok.BgPressed)),
					s.Cursor(s.CursorPointer),
				)
			}),
		).
		OnClick(func() {
			sb.activateItem(it)
		}).
		Children(func() {
			// Active indicator bar pinned to the leading edge (zero horizontal shift across modes).
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Top(0),
				s.Bottom(0),
				s.Width(3),
				s.Justify(s.Center),
				s.Align(s.Center),
			).Children(func() {
				ui.Box().Style(
					s.Width(3),
					s.Radius(1.5),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						p := selProgress.Get()
						if p < 0 {
							p = 0
						} else if p > 1 {
							p = 1
						}
						return s.Of(
							s.Height(s.Px(16*p)),
							s.Background(tok.Accent.Alpha(p)),
						)
					}),
				)
			})

			// Fixed-width icon slot guarantees icon center X stays invariant between Expanded and Compact.
			ui.Box().Style(
				s.Height(34),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Position(s.Relative),
				s.Dynamic(func() s.Attr {
					return s.Width(s.Px(compactInnerW.Get()))
				}),
			).Children(func() {
				ui.Show(func() bool { return it.iconFn.Get()() != nil }, func() {
					ui.Icon(func() *ui.SVG { return it.iconFn.Get()() }).Style(
						s.Width(16),
						s.Height(16),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							if it.disabled.Get() {
								return s.TextColor(tok.TextDisabled)
							}
							if isSelected.Get() {
								return s.TextColor(tok.Accent)
							}
							return s.Of(
								s.TextColor(tok.TextSecondary),
								s.GroupHover(s.TextColor(tok.TextPrimary)),
							)
						}),
					)
				})

				// Compact mode badge dot when item has a badge.
				ui.Show(func() bool { return isCompact.Get() && getBadge() != "" }, func() {
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Top(6),
						s.Right(7),
						s.Width(6),
						s.Height(6),
						s.Radius(999),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							accent, _, _, _ := toneColors(tok, it.badgeTone.Get())
							if it.badgeTone.Get() == ToneNeutral {
								accent = tok.TextSecondary
							}
							return s.Background(accent)
						}),
					)
				})
			})

			// Label, badge, and shortcut container smoothly fades & clips when narrowing.
			ui.Row().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				s.Align(s.Center),
				s.PaddingRight(8),
				s.Gap(6),
				motion.PanelFadeTransition(),
				s.Dynamic(func() s.Attr {
					if isExpanded.Get() {
						return s.Opacity(1)
					}
					return s.Opacity(0)
				}),
			).Children(func() {
				ui.Text(getLabel).Style(
					s.SingleLine(true),
					s.Grow(1),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fw := s.FontWeight(500)
						if isSelected.Get() {
							fw = s.FontWeight(600)
						}
						if it.disabled.Get() {
							return s.Of(fw, s.FontSize(tok.Type.Body), s.TextColor(tok.TextDisabled))
						}
						if isSelected.Get() {
							return s.Of(fw, s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
						}
						return s.Of(
							fw,
							s.FontSize(tok.Type.Body),
							s.TextColor(tok.TextSecondary),
							s.GroupHover(s.TextColor(tok.TextPrimary)),
						)
					}),
				)

				ui.Show(func() bool { return getBadge() != "" }, func() {
					ui.DynamicOn(it.badgeTone.Get, func(t Tone) {
						Badge(getBadge).Size(SizeSM).Tone(t)
					})
				})

				ui.Show(func() bool { return getShortcut() != "" }, func() {
					ui.Text(getShortcut).Style(
						s.SingleLine(true),
						s.NoShrink(true),
						s.Font("monospace"),
						s.FontSize(10.5),
						s.Dynamic(func() s.Attr {
							return s.TextColor(tokSig.Get().TextDisabled)
						}),
					)
				})
			})
		})

	tipText := func() string {
		if !isCompact.Get() || isCollapsed.Get() {
			return ""
		}
		if custom := it.tooltipFn.Get()(); custom != "" {
			return custom
		}
		lbl := getLabel()
		if lbl == "" {
			return ""
		}
		if scText := getShortcut(); scText != "" {
			return lbl + "  " + scText
		}
		return lbl
	}
	Tooltip(it.el, tipText, ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 8})
	ui.Effect(func() {
		placeSide := ui.SideRight
		if sb.side.Get() == SidebarRight {
			placeSide = ui.SideLeft
		}
		it.el.TooltipPlacement(ui.Placement{Side: placeSide, Align: s.Center, Offset: 8})
	})

	sb.registerItem(it)
	return it
}

// Badge attaches a trailing status or count badge (shown as a dot in Compact mode).
// Accepts string, func() string, or ui.Reader[string].
func (it *SidebarItemEl) Badge(text any) *SidebarItemEl {
	it.badgeFn.Set(anyStringGetter(text))
	return it
}

// BadgeTone sets the semantic color tone of the item's badge and compact dot.
func (it *SidebarItemEl) BadgeTone(tone Tone) *SidebarItemEl {
	it.badgeTone.Set(tone)
	return it
}

// Shortcut attaches a subtle monospace keyboard shortcut hint on the trailing edge.
// Accepts string, func() string, or ui.Reader[string].
func (it *SidebarItemEl) Shortcut(kbd any) *SidebarItemEl {
	it.shortcutFn.Set(anyStringGetter(kbd))
	return it
}

// Tooltip sets a custom tooltip shown in Compact icon-rail mode (defaults to label).
// Accepts string, func() string, or ui.Reader[string].
func (it *SidebarItemEl) Tooltip(text any) *SidebarItemEl {
	it.tooltipFn.Set(anyStringGetter(text))
	return it
}

// Disabled disables pointer/keyboard selection for this navigation item.
// Accepts bool, func() bool, or ui.Reader[bool].
func (it *SidebarItemEl) Disabled(d any) *SidebarItemEl {
	it.disabledFn.Set(anyBoolGetter(d))
	return it
}

// OnClick registers an extra click/activation handler in addition to updating selected.
func (it *SidebarItemEl) OnClick(fn func()) *SidebarItemEl {
	it.onClick = fn
	return it
}

// Element returns the underlying item ui.Element.
func (it *SidebarItemEl) Element() ui.Element {
	return it.el
}

// SidebarToggle creates a state-aware IconButton that cycles mode through modes
// with dynamic icon and tooltip feedback.
//
// Pass the two modes your app uses for crisp single-click toggling, for example:
//
//	yui.SidebarToggle(mode, yui.SidebarExpanded, yui.SidebarCompact)   // Expanded ⇄ Icon Rail
//	yui.SidebarToggle(mode, yui.SidebarExpanded, yui.SidebarCollapsed) // Expanded ⇄ Hidden
//
// Omitting modes defaults to cycling all three states (Expanded -> Compact -> Collapsed -> Expanded).
func SidebarToggle(mode *ui.Signal[SidebarMode], modes ...SidebarMode) *IconButtonEl {
	if mode == nil {
		mode = ui.NewSignal(SidebarExpanded).OwnedWrite()
	}
	cycle := modes
	if len(cycle) == 0 {
		cycle = []SidebarMode{SidebarExpanded, SidebarCompact, SidebarCollapsed}
	}

	nextMode := func(cur SidebarMode) SidebarMode {
		for i, m := range cycle {
			if m == cur {
				return cycle[(i+1)%len(cycle)]
			}
		}
		return cycle[0]
	}

	tipMemo := ui.NewMemo(func() string {
		switch nextMode(mode.Get()) {
		case SidebarCompact:
			return "Narrow sidebar to icons"
		case SidebarCollapsed:
			return "Collapse sidebar"
		default:
			return "Expand sidebar"
		}
	})

	btn := IconButton(tipMemo, func() *ui.SVG {
		switch mode.Get() {
		case SidebarCollapsed:
			return IconPanelLeftOpen()
		case SidebarCompact:
			return IconPanelLeft()
		default:
			return IconPanelLeftClose()
		}
	}).
		Active(func() bool { return mode.Get() == SidebarCompact }).
		OnClick(func() {
			mode.Set(nextMode(mode.Peek()))
		})

	Tooltip(btn.Element(), tipMemo)
	return btn
}
