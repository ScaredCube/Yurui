package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// EditColumn configures a column in an EditTable.
type EditColumn struct {
	Title    string
	Width    float32 // 0 uses flexible Grow ratio
	MinWidth float32 // defaults to 72
	Grow     float32 // relative weight when Width == 0 (defaults to 1)
}

// EditRowMeta configures per-row checkbox toggle and delete action
// for an EditTable row.
type EditRowMeta struct {
	Key      any
	Enabled  *ui.Signal[bool] // non-nil renders a leading checkbox and header select-all
	OnDelete func()           // non-nil renders a trailing delete button
}

const defaultEditTableMaxHeight float32 = 260

// EditTableEl is a Postman-style checkable & inline-editable card-row table
// where each row is an independent rounded card sharing unified proportional
// resizable column widths and pinned left/right controls.
type EditTableEl struct {
	root       ui.Element
	rowsScroll ui.Element
	footerRow  ui.Element
}

// EditTable builds a checkable, column-resizable card-row table driven by reactive items.
// Leading checkboxes and trailing delete buttons stay pinned inside the row bounds,
// while column dividers only redistribute width between adjacent columns.
func EditTable[T any, K comparable, V ui.ListValue[T]](
	items V,
	key func(T) K,
	cols []EditColumn,
	rowMeta func(item T) EditRowMeta,
	cell func(item T, col int),
) *EditTableEl {
	readItems, itemsReactive := listGetterReactive[T](items)

	specs := make([]colSpec, len(cols))
	minWidths := make([]float32, len(cols))
	for i, col := range cols {
		minW := col.MinWidth
		if minW <= 0 {
			minW = 72
			if col.Width > 0 && col.Width < minW {
				minW = col.Width
			}
		}
		weight := col.Width
		if weight <= 0 {
			g := col.Grow
			if g <= 0 {
				g = 1
			}
			weight = g * 200
		}
		specs[i] = colSpec{weight: weight, minWidth: minW}
		minWidths[i] = minW
	}
	fracs := ui.NewSignalFunc(initColFracs(specs), nil)

	divCount := 0
	if len(cols) > 1 {
		divCount = len(cols) - 1
	}

	hasCheck := ui.NewMemo(func() bool {
		if rowMeta == nil {
			return false
		}
		for _, it := range readItems() {
			if rowMeta(it).Enabled != nil {
				return true
			}
		}
		return false
	})
	hasDelete := ui.NewMemo(func() bool {
		if rowMeta == nil {
			return false
		}
		for _, it := range readItems() {
			if rowMeta(it).OnDelete != nil {
				return true
			}
		}
		return false
	})

	computeAllState := func() ui.CheckState {
		if rowMeta == nil {
			return ui.CheckOff
		}
		total, enabled := 0, 0
		for _, it := range readItems() {
			if m := rowMeta(it); m.Enabled != nil {
				total++
				if m.Enabled.Get() {
					enabled++
				}
			}
		}
		switch {
		case total == 0 || enabled == 0:
			return ui.CheckOff
		case enabled == total:
			return ui.CheckOn
		default:
			return ui.CheckMixed
		}
	}
	allState := ui.NewSignal(ui.Untrack(computeAllState)).OwnedWrite()
	needsWatch := rowMeta != nil && itemsReactive
	if rowMeta != nil && !needsWatch {
		for _, it := range ui.Untrack(readItems) {
			if rowMeta(it).Enabled != nil {
				needsWatch = true
				break
			}
		}
	}
	if needsWatch {
		ui.Watch(computeAllState, func(st, _ ui.CheckState) {
			allState.Set(st)
		})
	}

	et := &EditTableEl{}
	tokSig := theme.Signal()
	locSig := LocaleSignal()

	et.root = ui.Column().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0), s.Gap(6)).Children(func() {
		var availW *ui.Memo[float32]
		var pxMemo *ui.Memo[[]float32]

		// Header row uses 11px side padding (matching card row 10px padding + 1px border).
		ui.Row().
			Style(
				s.Width(s.Fill),
				s.Height(28),
				s.NoShrink(true),
				s.Padding(0, 11),
				s.Gap(8),
				s.Align(s.Center),
				s.Overflow(s.Clip),
			).
			Children(func() {
				ui.Show(hasCheck, func() {
					ui.Row().Style(s.Width(24), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						cb := CheckboxState(allState, "").Size(SizeSM).Label(func() string { return locSig.Get().SelectAllRows })
						cb.OnChange(func() {
							if rowMeta == nil {
								return
							}
							target := allState.Peek() == ui.CheckOn
							for _, it := range readItems() {
								if m := rowMeta(it); m.Enabled != nil {
									m.Enabled.Set(target)
								}
							}
						})
					})
				})

				headColsWrap := ui.Row().Style(s.Grow(1), s.Shrink(1), s.Align(s.Center), s.Overflow(s.Clip))
				availW = ui.NewMemo(func() float32 {
					return headColsWrap.Size().Get().Width - float32(divCount)*colDividerWidth
				})
				pxMemo = ui.NewMemoFunc(func() []float32 {
					return resolveColWidths(availW.Get(), fracs.Get(), minWidths)
				}, nil)

				headColsWrap.Children(func() {
					for i, col := range cols {
						idx := i
						ui.Row().
							Style(
								s.Height(24),
								s.PaddingX(6),
								s.Align(s.Center),
								s.Overflow(s.Clip),
								s.Dynamic(func() s.Attr {
									return colSizeAttr(pxMemo.Get(), fracs.Get(), idx)
								}),
							).
							Children(func() {
								ui.Text(col.Title).Style(
									s.SingleLine(true),
									s.FontSize(11.5),
									s.FontWeight(600),
									s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
								)
							})

						if idx < len(cols)-1 {
							colResizeHandle(20, availW, fracs, specs, minWidths, idx)
						}
					}
				})

				ui.Show(hasDelete, func() {
					ui.Box().Style(s.Width(26), s.NoShrink(true))
				})
			})

		et.rowsScroll = Scroll().Style(
			s.Width(s.Fill),
			s.Shrink(1),
			s.MinHeight(0),
			s.MaxHeight(defaultEditTableMaxHeight),
		)
		et.rowsScroll.Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.For(items, key, func(item T) {
					var meta EditRowMeta
					if rowMeta != nil {
						meta = rowMeta(item)
					}

					rowEl := ui.Row().Style(
						s.Width(s.Fill),
						s.Height(38),
						s.Padding(4, 10),
						s.Gap(8),
						s.Radius(8),
						s.Align(s.Center),
						s.BorderWidth(1),
						s.Overflow(s.Clip),
						motion.ListItemTransition(),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(
								s.Background(tok.BgSurface),
								s.BorderColor(tok.BorderSubtle),
								s.Hover(s.BorderColor(tok.BorderStrong)),
							)
						}),
					)

					rowEl.Children(func() {
						ui.Show(hasCheck, func() {
							ui.Row().Style(s.Width(24), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								if meta.Enabled != nil {
									Checkbox(meta.Enabled, "").Size(SizeSM)
								}
							})
						})

						ui.Row().Style(
							s.Grow(1),
							s.Shrink(1),
							s.Align(s.Center),
							s.Overflow(s.Clip),
							motion.ColorTransition(),
							s.Dynamic(func() s.Attr {
								if meta.Enabled != nil && !meta.Enabled.Get() {
									return s.Opacity(0.48)
								}
								return s.Opacity(1)
							}),
						).Children(func() {
							for colIdx := range cols {
								cIdx := colIdx
								ui.Row().
									Style(
										s.Align(s.Center),
										s.PaddingX(2),
										s.Overflow(s.Clip),
										s.Dynamic(func() s.Attr {
											return colSizeAttr(pxMemo.Get(), fracs.Get(), cIdx)
										}),
									).
									Children(func() {
										if cell != nil {
											cell(item, cIdx)
										}
									})

								if cIdx < len(cols)-1 {
									ui.Row().Style(s.Width(colDividerWidth), s.Height(22), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
										ui.Box().Style(
											s.Width(1),
											s.Height(16),
											s.Dynamic(func() s.Attr { return s.Background(tokSig.Get().BorderSubtle) }),
										)
									})
								}
							}
						})

						ui.Show(hasDelete, func() {
							ui.Row().Style(s.Width(26), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								if meta.OnDelete != nil {
									IconButton(func() string { return locSig.Get().DeleteRow }, IconClose()).Size(SizeSM).OnClick(meta.OnDelete)
								}
							})
						})
					})
				})
			})
		})

		et.footerRow = ui.Row().Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr { return s.Gap(tokSig.Get().Space.SM) }),
		)
	})

	return et
}

// Footer mounts custom trailing controls directly beneath the card rows.
func (et *EditTableEl) Footer(fn func()) *EditTableEl {
	if fn == nil || !et.footerRow.Valid() {
		return et
	}
	et.footerRow.Style(s.MarginTop(2)).Children(fn)
	return et
}

// AddAction adds a compact action ghost button beneath the card rows.
func (et *EditTableEl) AddAction(label string, onAdd func()) *EditTableEl {
	return et.Footer(func() {
		GhostButton(label).Size(SizeSM).OnClick(onAdd)
	})
}

// MaxHeight limits the scrollable rows viewport height in DIPs.
// Values <= 0 remove the height cap so all rows expand naturally.
func (et *EditTableEl) MaxHeight(h float32) *EditTableEl {
	if et.rowsScroll.Valid() {
		if h <= 0 {
			et.rowsScroll.Style(s.MaxHeight(s.Auto))
		} else {
			et.rowsScroll.Style(s.MaxHeight(h))
		}
	}
	return et
}

// TrackScroll binds a ScrollState to the EditTable rows scroll viewport.
func (et *EditTableEl) TrackScroll(sc *ui.ScrollState) *EditTableEl {
	if et.rowsScroll.Valid() && sc != nil {
		et.rowsScroll.TrackScroll(sc)
	}
	return et
}

// Element returns the root container ui.Element.
func (et *EditTableEl) Element() ui.Element {
	return et.root
}

// InlineInputEl is a borderless, cell-friendly text input designed for
// EditTable cells, showing a clean subtle focus outline only when active.
type InlineInputEl struct {
	ti            *ui.TextInputElement
	disabledFn    *ui.Signal[func() bool]
	readOnlyFn    *ui.Signal[func() bool]
	mono          *ui.Signal[bool]
	placeholderFn *ui.Signal[func() string]
	labelFn       *ui.Signal[func() string]
	disabled      *ui.Memo[bool]
	readOnly      *ui.Memo[bool]
}

// InlineInput creates a compact cell input bound to value.
func InlineInput(value *ui.Signal[string]) *InlineInputEl {
	tokSig := theme.Signal()
	in := &InlineInputEl{
		disabledFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		readOnlyFn:    ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		mono:          ui.NewSignal(false).OwnedWrite(),
		placeholderFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		labelFn:       ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	in.disabled = ui.NewMemo(func() bool { return in.disabledFn.Get()() })
	in.readOnly = ui.NewMemo(func() bool { return in.readOnlyFn.Get()() })

	ti := ui.TextInputBase(value).
		Placeholder(func() string { return in.placeholderFn.Get()() }).
		ReadOnly(in.readOnly)
	in.ti = ti

	ti.FocusRing(false).
		Disabled(in.disabled).
		Label(func() string { return in.labelFn.Get()() }).
		Style(
			s.Width(s.Fill),
			s.Height(28),
			s.Padding(4, 6),
			s.Radius(5),
			s.BorderWidth(1),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				dis := in.disabled.Get()
				fg := tok.TextPrimary
				if dis {
					fg = tok.TextDisabled
				}
				font := ""
				if in.mono.Get() {
					font = tok.MonoFont()
				}
				base := s.Of(
					s.FontSize(tok.Type.Caption),
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(fg),
					s.PlaceholderColor(tok.TextDisabled),
					s.Font(font),
				)
				if dis {
					return base
				}
				return s.Of(
					base,
					s.Hover(s.Background(tok.BgMuted.Alpha(0.65))),
					s.Focused(s.Background(tok.BgCanvas), s.BorderColor(tok.Accent)),
				)
			}),
		)

	return in
}

// Placeholder sets the placeholder shown when empty.
// Accepts string, func() string, or ui.Reader[string].
func (in *InlineInputEl) Placeholder(p any) *InlineInputEl {
	in.placeholderFn.Set(anyStringGetter(p))
	return in
}

// Label sets the accessibility label for the cell input.
// Accepts string, func() string, or ui.Reader[string].
func (in *InlineInputEl) Label(l any) *InlineInputEl {
	in.labelFn.Set(anyStringGetter(l))
	return in
}

// Monospace switches the input to monospace font.
func (in *InlineInputEl) Monospace() *InlineInputEl {
	in.mono.Set(true)
	return in
}

// ReadOnly sets read-only mode.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InlineInputEl) ReadOnly(ro any) *InlineInputEl {
	in.readOnlyFn.Set(anyBoolGetter(ro))
	return in
}

// Disabled disables editing.
// Accepts bool, func() bool, or ui.Reader[bool].
func (in *InlineInputEl) Disabled(d any) *InlineInputEl {
	in.disabledFn.Set(anyBoolGetter(d))
	return in
}

// OnChange registers a callback invoked whenever the cell text changes.
func (in *InlineInputEl) OnChange(fn func()) *InlineInputEl {
	if in.ti != nil {
		in.ti.OnChange(fn)
	}
	return in
}

// OnSubmit registers a callback invoked when Enter is pressed while focused.
func (in *InlineInputEl) OnSubmit(fn func()) *InlineInputEl {
	if in.ti != nil {
		in.ti.OnSubmit(fn)
	}
	return in
}

// Element returns the underlying ui.Element.
func (in *InlineInputEl) Element() ui.Element {
	return in.ti.Element
}
