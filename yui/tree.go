package yui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// TreeRow exposes per-row hierarchy state for a TreeView item.
type TreeRow = ui.TreeRow

// TreeViewEl is a virtualized multi-level tree directory built on ui.TreeBase
// with smooth chevron disclosure, optional indent guide lines, single/multi
// selection, keyboard navigation, and nested scroll containment.
type TreeViewEl[T any, K comparable] struct {
	root        ui.Element
	tree        *ui.TreeElement[T, K]
	indent      *ui.Signal[float32]
	showLines   *ui.Signal[bool]
	bordered    *ui.Signal[bool]
	expandedSet *ui.Set[K]
	expandAllFn func()
	collapseAll func()
}

// TreeView creates a hierarchical tree directory from roots, using key for stable
// item identity, children to enumerate child nodes, and row to render each item's
// inner content (indentation, guide lines, and expand chevron are handled automatically).
func TreeView[T any, K comparable, V ui.ListValue[T]](
	roots V,
	key func(T) K,
	children func(T) []T,
	row func(item T, r TreeRow),
) *TreeViewEl[T, K] {
	tokSig := theme.Signal()
	getRoots := listGetter[T](roots)
	tv := &TreeViewEl[T, K]{
		indent:    ui.NewSignal(float32(18)).OwnedWrite(),
		showLines: ui.NewSignal(false).OwnedWrite(),
		bordered:  ui.NewSignal(true).OwnedWrite(),
	}

	// Staggered bottom-to-top collapse state.
	collapseGen := ui.NewSignal(0)
	collapseTarget := ui.NewSignal(float32(0))
	collapseOrders := make(map[K]int)
	collapseCount := 0
	var collapseActiveKey K
	collapseAllActive := false
	hasCollapsePending := false
	var collapseToggleFn func()

	collapseAnim := ui.AnimateTo(collapseTarget.Get, ui.Animation{
		Duration: 200 * time.Millisecond,
		Ease:     ui.Linear,
	})

	var collectExpandedDescendants func(node T, out *[]K)
	collectExpandedDescendants = func(node T, out *[]K) {
		for _, ch := range children(node) {
			ck := key(ch)
			*out = append(*out, ck)
			if tv.expandedSet != nil && tv.expandedSet.PeekHas(ck) {
				collectExpandedDescendants(ch, out)
			}
		}
	}

	var collectAllBranches func(nodes []T, out *[]K)
	collectAllBranches = func(nodes []T, out *[]K) {
		for _, n := range nodes {
			kids := children(n)
			if len(kids) > 0 {
				*out = append(*out, key(n))
				collectAllBranches(kids, out)
			}
		}
	}

	finishPendingCollapse := func() {
		if !hasCollapsePending {
			return
		}
		fn := collapseToggleFn
		hasCollapsePending = false
		collapseAllActive = false
		collapseToggleFn = nil
		clear(collapseOrders)
		collapseCount = 0
		if fn != nil {
			fn()
		}
	}

	ui.Watch(func() bool {
		return collapseTarget.Get() == 1 && collapseAnim.Settled()
	}, func(done, _ bool) {
		if done && hasCollapsePending {
			finishPendingCollapse()
			collapseTarget.Set(0)
			collapseGen.Set(collapseGen.Peek() + 1)
		}
	})

	tv.root = ui.Column().
		Style(
			s.Width(s.Fill),
			s.MinHeight(0),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if !tv.bordered.Get() {
					return s.Of(
						s.Background(s.Transparent),
						s.BorderWidth(0),
						s.Radius(0),
					)
				}
				return s.Of(
					s.Background(tok.BgSurface),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSubtle),
					s.Radius(tok.Radius.Container),
				)
			}),
		).
		Children(func() {
			var toggleAt time.Time
			revealSeq := 0
			markToggle := func() {
				now := time.Now()
				if now.Sub(toggleAt) > 120*time.Millisecond {
					revealSeq = 0
				}
				toggleAt = now
			}

			tv.expandAllFn = func() {
				if tv.expandedSet == nil {
					return
				}
				if hasCollapsePending {
					hasCollapsePending = false
					collapseAllActive = false
					collapseToggleFn = nil
					clear(collapseOrders)
					collapseCount = 0
					collapseTarget.Set(0)
					collapseGen.Set(collapseGen.Peek() + 1)
				}
				var branches []K
				collectAllBranches(getRoots(), &branches)
				markToggle()
				tv.expandedSet.Replace(branches...)
			}

			tv.collapseAll = func() {
				if tv.expandedSet == nil || tv.expandedSet.PeekLen() == 0 {
					return
				}
				if hasCollapsePending {
					finishPendingCollapse()
					collapseTarget.Set(0)
				}
				var desc []K
				for _, root := range getRoots() {
					if tv.expandedSet.PeekHas(key(root)) {
						collectExpandedDescendants(root, &desc)
					}
				}
				if len(desc) == 0 {
					tv.expandedSet.Clear()
					return
				}
				clear(collapseOrders)
				n := len(desc)
				for i, dk := range desc {
					rev := n - 1 - i
					if rev > 7 {
						rev = 7
					}
					collapseOrders[dk] = rev
				}
				collapseCount = n
				collapseAllActive = true
				hasCollapsePending = true
				collapseToggleFn = func() { tv.expandedSet.Clear() }
				collapseTarget.Set(1)
				collapseGen.Set(collapseGen.Peek() + 1)
			}

			tv.tree = ui.TreeBase(roots, key, children, func(item T, r ui.TreeRow) {
				depth := r.Depth()
				itemKey := key(item)
				inRevealWindow := !toggleAt.IsZero() && time.Since(toggleAt) < 80*time.Millisecond
				var stagger time.Duration
				if inRevealWindow && depth > 0 {
					step := revealSeq
					if step > 7 {
						step = 7
					}
					revealSeq++
					stagger = 45*time.Millisecond + time.Duration(step)*24*time.Millisecond
				}

				rowMotion := s.Attr{}
				if inRevealWindow && depth > 0 {
					rowMotion = s.Of(
						ui.Animate(&ui.Transition{
							Animation: ui.Animation{
								Duration: 160 * time.Millisecond,
								Delay:    stagger,
								Ease:     ui.EaseOut,
							},
							ExitDuration: -1,
							Opacity:      true,
							Pose:         true,
						}),
						s.Enter(s.Opacity(0), s.Y(-4)),
						s.Exit(s.Opacity(0)),
					)
				}

				r.Element().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Padding(0, 6),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					rowMotion,
					ui.LiveOpacity(func() float32 {
						_ = collapseGen.Get()
						order, ok := collapseOrders[itemKey]
						if !ok || !hasCollapsePending {
							return 1
						}
						t := collapseAnim.Get()
						// Stagger fade-out from bottom descendant (order 0) up to top child.
						maxSteps := float32(min(max(collapseCount-1, 1), 7))
						start := (float32(order) / maxSteps) * 0.48
						if collapseCount <= 1 {
							start = 0
						}
						local := clamp01((t - start) / 0.52)
						return 1 - ui.EaseIn(local)
					}),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						sel := r.Selected()
						bg := s.Transparent
						hoverBg := tok.BgHover
						if sel {
							mix := float32(0.86)
							if tok.IsDark {
								mix = 0.78
							}
							bg = cachedMixOklab(tok.Accent, tok.BgSurface, mix)
							hoverBg = cachedMixOklab(tok.Accent, tok.BgHover, mix-0.03)
						}
						return s.Of(
							s.Radius(tok.Radius.Control),
							s.Background(bg),
							s.Hover(s.Background(hoverBg)),
						)
					}),
				)

				ui.Row().
					Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Align(s.Center),
						s.MinWidth(0),
					).
					Children(func() {
						// Indentation + optional subtle vertical guide lines
						if depth > 0 {
							ui.Row().
								Style(
									s.Height(s.Fill),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr {
										return s.Width(float32(depth) * tv.indent.Get())
									}),
								).
								Children(func() {
									for d := 0; d < depth; d++ {
										ui.Box().
											Style(
												s.Height(s.Fill),
												s.NoShrink(true),
												s.Dynamic(func() s.Attr {
													ind := tv.indent.Get()
													if !tv.showLines.Get() {
														return s.Width(ind)
													}
													return s.Of(
														s.Width(ind),
														s.PaddingLeft(ind/2),
													)
												}),
											).
											Children(func() {
												ui.Box().Style(
													s.Width(1),
													s.Height(s.Fill),
													s.Dynamic(func() s.Attr {
														if !tv.showLines.Get() {
															return s.Background(s.Transparent)
														}
														return s.Background(tokSig.Get().BorderSubtle)
													}),
												)
											})
									}
								})
						}

						// Expand/collapse chevron or aligned placeholder for leaves
						if r.HasChildren() {
							ui.ButtonBase().
								TabStop(false).
								OnClick(func() {
									if r.Expanded() && !(hasCollapsePending && collapseActiveKey == itemKey) {
										// If another collapse is in flight, finish it immediately first.
										if hasCollapsePending {
											finishPendingCollapse()
											collapseTarget.Set(0)
										}
										var desc []K
										collectExpandedDescendants(item, &desc)
										if len(desc) > 0 {
											clear(collapseOrders)
											n := len(desc)
											for i, dk := range desc {
												// Reverse order: bottom-most row (n-1) starts fading first (order 0).
												rev := n - 1 - i
												if rev > 7 {
													rev = 7
												}
												collapseOrders[dk] = rev
											}
											collapseCount = n
											collapseActiveKey = itemKey
											hasCollapsePending = true
											collapseToggleFn = r.Toggle
											collapseTarget.Set(1)
											collapseGen.Set(collapseGen.Peek() + 1)
											return
										}
									}
									if hasCollapsePending && collapseActiveKey == itemKey {
										// Second click cancels pending collapse and keeps expanded.
										hasCollapsePending = false
										collapseToggleFn = nil
										clear(collapseOrders)
										collapseCount = 0
										collapseTarget.Set(0)
										collapseGen.Set(collapseGen.Peek() + 1)
										return
									}
									markToggle()
									r.Toggle()
								}).
								Style(
									s.Width(18),
									s.Height(18),
									s.NoShrink(true),
									s.MarginRight(4),
									s.Align(s.Center),
									s.Justify(s.Center),
									s.Cursor(s.CursorPointer),
									motion.ColorTransition(),
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										return s.Of(
											s.Radius(4),
											s.Background(s.Transparent),
											s.Hover(s.Background(tok.BgPressed)),
										)
									}),
								).
								Children(func() {
									ui.Icon(IconChevronRight()).Style(
										s.Width(13),
										s.Height(13),
										s.Origin(0.5, 0.5),
										collapsibleChevronTransition,
										s.Dynamic(func() s.Attr {
											tok := tokSig.Get()
											_ = collapseGen.Get()
											deg := float32(0)
											if r.Expanded() && !(hasCollapsePending && (collapseAllActive || collapseActiveKey == itemKey)) {
												deg = 90
											}
											return s.Of(s.Rotate(deg), s.TextColor(tok.TextSecondary))
										}),
									)
								})
						} else {
							ui.Box().Style(s.Width(18), s.Height(18), s.MarginRight(4), s.NoShrink(true))
						}

						// User-supplied row content
						ui.Row().
							Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).
							Children(func() {
								if row != nil {
									row(item, r)
								}
							})
					})
			})
			tv.tree.RowHeight(30).Indent(18).
				MoveAnimation(ui.Animation{
					Spring: ui.SpringOptions{
						Duration: 200 * time.Millisecond,
						Bounce:   0,
					},
				})
			tv.tree.Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinHeight(0),
				s.Padding(4),
			)
		})

	// Nested scroll guard without overwriting ui.TreeBase's internal wheel handler.
	containScrollGuard(tv.root, tv.tree.Element)
	return tv
}

// TreeItemRow is a convenience helper inside a TreeView row callback that renders
// an optional leading icon, a single-line truncated label, and optional trailing content.
func TreeItemRow(icon any, label any, trailing ...func()) {
	tokSig := theme.Signal()
	getIcon := svgGetter(icon)
	getLabel := anyStringGetter(label)

	ui.Show(func() bool { return getIcon() != nil }, func() {
		ui.Icon(getIcon).Style(
			s.Width(15),
			s.Height(15),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				return s.TextColor(tokSig.Get().TextSecondary)
			}),
		)
	})

	ui.Text(getLabel).Style(
		s.Grow(1),
		s.MinWidth(0),
		s.SingleLine(true),
		s.Dynamic(func() s.Attr {
			tok := tokSig.Get()
			return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
		}),
	)

	for _, fn := range trailing {
		if fn != nil {
			fn()
		}
	}
}

// ExpandAll expands every branch node using the staggered reveal animation.
func (tv *TreeViewEl[T, K]) ExpandAll() *TreeViewEl[T, K] {
	if tv.expandAllFn != nil {
		tv.expandAllFn()
	}
	return tv
}

// CollapseAll collapses all expanded nodes using the bottom-to-top staggered fade-out animation.
func (tv *TreeViewEl[T, K]) CollapseAll() *TreeViewEl[T, K] {
	if tv.collapseAll != nil {
		tv.collapseAll()
	}
	return tv
}

// Expanded binds the set of expanded node keys.
func (tv *TreeViewEl[T, K]) Expanded(set *ui.Set[K]) *TreeViewEl[T, K] {
	tv.expandedSet = set
	if tv.tree != nil {
		tv.tree.Expanded(set)
	}
	return tv
}

// Select binds single-node selection to sel.
func (tv *TreeViewEl[T, K]) Select(sel *ui.Signal[K]) *TreeViewEl[T, K] {
	if tv.tree != nil {
		tv.tree.Select(sel)
	}
	return tv
}

// SelectMany binds multi-node selection to set.
func (tv *TreeViewEl[T, K]) SelectMany(set *ui.Set[K]) *TreeViewEl[T, K] {
	if tv.tree != nil {
		tv.tree.SelectMany(set)
	}
	return tv
}

// OnActivate registers a callback invoked on double-click or Enter.
func (tv *TreeViewEl[T, K]) OnActivate(fn func(item T)) *TreeViewEl[T, K] {
	if tv.tree != nil {
		tv.tree.OnActivate(fn)
	}
	return tv
}

// RowHeight sets the uniform height of tree rows in DIPs (defaults to 30).
func (tv *TreeViewEl[T, K]) RowHeight(h float32) *TreeViewEl[T, K] {
	if tv.tree != nil {
		tv.tree.RowHeight(h)
	}
	return tv
}

// Indent sets the horizontal step per nesting level in DIPs (defaults to 18).
func (tv *TreeViewEl[T, K]) Indent(px float32) *TreeViewEl[T, K] {
	if px < 8 {
		px = 8
	}
	tv.indent.Set(px)
	if tv.tree != nil {
		tv.tree.Indent(px)
	}
	return tv
}

// ShowLines toggles subtle vertical indent guide lines between hierarchy levels.
func (tv *TreeViewEl[T, K]) ShowLines(show bool) *TreeViewEl[T, K] {
	tv.showLines.Set(show)
	return tv
}

// Bordered toggles the outer surface background and 1px border (defaults to true).
func (tv *TreeViewEl[T, K]) Bordered(b bool) *TreeViewEl[T, K] {
	tv.bordered.Set(b)
	return tv
}

// Label sets the accessibility name of the tree.
func (tv *TreeViewEl[T, K]) Label(v any) *TreeViewEl[T, K] {
	if tv.tree != nil {
		tv.tree.Label(anyStringGetter(v))
	}
	return tv
}

// RowLabel sets the accessible label generator for individual rows.
func (tv *TreeViewEl[T, K]) RowLabel(fn func(T) string) *TreeViewEl[T, K] {
	if tv.tree != nil {
		tv.tree.RowLabel(fn)
	}
	return tv
}

// TrackScroll binds a ScrollState to the tree's internal virtual scroller.
func (tv *TreeViewEl[T, K]) TrackScroll(sc *ui.ScrollState) *TreeViewEl[T, K] {
	if tv.tree != nil {
		tv.tree.TrackScroll(sc)
	}
	return tv
}

// Height fixes the tree viewport height in DIPs.
func (tv *TreeViewEl[T, K]) Height(h float32) *TreeViewEl[T, K] {
	tv.root.Style(s.Height(h))
	return tv
}

// Fill stretches the tree container to fill both axes of its parent.
func (tv *TreeViewEl[T, K]) Fill() *TreeViewEl[T, K] {
	tv.root.Style(s.Width(s.Fill), s.Height(s.Fill))
	return tv
}

// FillWidth stretches the tree container horizontally.
func (tv *TreeViewEl[T, K]) FillWidth() *TreeViewEl[T, K] {
	tv.root.Style(s.Width(s.Fill))
	return tv
}

// Grow sets the flex grow factor of the tree container.
func (tv *TreeViewEl[T, K]) Grow(f float32) *TreeViewEl[T, K] {
	tv.root.Style(s.Grow(f))
	return tv
}

// Element returns the root container ui.Element.
func (tv *TreeViewEl[T, K]) Element() ui.Element {
	return tv.root
}
