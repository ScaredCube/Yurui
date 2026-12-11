package yui

import (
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

// EditRowMeta configures per-row identity, checkbox toggle, and delete action
// for an EditTable row.
type EditRowMeta struct {
	Key      any
	Enabled  *bool  // non-nil renders a leading checkbox and header select-all
	OnDelete func() // non-nil renders a trailing delete button
}

type editTableStateKey struct{}

type editTableState struct {
	fracs    []float32
	colCount int
}

// EditTableEl is a Postman-style checkable & inline-editable card-row table
// where each row is an independent rounded card sharing unified proportional
// resizable column widths and pinned left/right controls.
type EditTableEl struct {
	c         *ui.Context
	root      ui.Element
	footerRow ui.Element
	tok       theme.Tokens
}

// EditTable builds a checkable, column-resizable card-row table.
// Leading checkboxes and trailing delete buttons stay pinned inside the row
// bounds, while column dividers only redistribute width between adjacent columns.
func EditTable(
	c *ui.Context,
	cols []EditColumn,
	n int,
	rowMeta func(row int) EditRowMeta,
	cell func(row, col int),
) *EditTableEl {
	tok := theme.Current(c)
	root := ui.Column(c).FillWidth().Gap(6)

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

	st := ui.Local(root, editTableStateKey{}, func() editTableState {
		return editTableState{}
	})
	if st != nil && (st.colCount != len(cols) || len(st.fracs) != len(cols)) {
		st.fracs = initColFracs(specs)
		st.colCount = len(cols)
	}
	var fracs []float32
	if st != nil {
		fracs = st.fracs
	} else {
		fracs = initColFracs(specs)
	}

	metas := make([]EditRowMeta, n)
	hasCheck := false
	hasDelete := false
	enabledCount := 0
	checkTotal := 0
	for i := 0; i < n; i++ {
		if rowMeta != nil {
			metas[i] = rowMeta(i)
		}
		if metas[i].Enabled != nil {
			hasCheck = true
			checkTotal++
			if *metas[i].Enabled {
				enabledCount++
			}
		}
		if metas[i].OnDelete != nil {
			hasDelete = true
		}
	}

	var footerRow ui.Element
	var pendingDelete func()
	root.Children(func() {
		// Header row uses 11px side padding (matching card row 10px padding + 1px border).
		headColsWrap := ui.Element{}
		divCount := 0
		if len(cols) > 1 {
			divCount = len(cols) - 1
		}

		ui.Row(c).
			FillWidth().
			Height(28).
			Padding(0, 11).
			Gap(8).
			AlignItems(ui.Center).
			Clip().
			Children(func() {
				if hasCheck {
					allState := ui.CheckOff
					if checkTotal > 0 {
						if enabledCount == checkTotal {
							allState = ui.CheckOn
						} else if enabledCount > 0 {
							allState = ui.CheckMixed
						}
					}
					prevAll := allState
					ui.Row(c).Width(24).Shrink(0).Center().Children(func() {
						cb := CheckboxState(c, &allState).Size(SizeSM)
						cb.Element().Label("Select all rows")
						if cb.Changed() {
							target := prevAll != ui.CheckOn
							for i := range metas {
								if metas[i].Enabled != nil {
									*metas[i].Enabled = target
								}
							}
						}
					})
				}

				headColsWrap = ui.Row(c).Grow(1).Shrink(1).AlignItems(ui.Center).Clip()
				availW := headColsWrap.Bounds().W - float32(divCount)*colDividerWidth
				px := resolveColWidths(availW, fracs, minWidths)

				headColsWrap.Children(func() {
					for i, col := range cols {
						idx := i
						hCell := ui.Row(c).
							Height(24).
							PaddingX(6).
							AlignItems(ui.Center).
							Clip()
						applyResolvedColSize(hCell, px, fracs, idx)
						hCell.Children(func() {
							ui.Text(c, col.Title).
								SingleLine().
								FontSize(11.5).
								FontWeight(600).
								TextColor(tok.TextSecondary)
						})

						if idx < len(cols)-1 {
							handle := ui.Box(c).
								Width(colDividerWidth).
								Height(20).
								Shrink(0).
								Cursor(ui.CursorResizeEW)
							dx, _, held := handle.Dragged()
							if handle.DoubleClicked() && st != nil {
								reset := initColFracs(specs)
								copy(st.fracs, reset)
							} else if held && dx != 0 && availW > 1 {
								dragColDivider(availW, fracs, minWidths, idx, dx)
							}

							lineCol := tok.BorderSubtle
							if held || handle.Hovered() {
								lineCol = tok.Accent
							}
							handle.Draw(func(p *ui.Painter, r ui.Rect) {
								p.Fill(ui.Rect{
									X: r.X + (r.W-1)/2,
									Y: r.Y + 3,
									W: 1,
									H: r.H - 6,
								}, lineCol, 0)
							})
						}
					}
				})

				if hasDelete {
					ui.Box(c).Width(26).Shrink(0)
				}
			})

		// Compute column widths once for card rows from measured header columns width.
		availW := headColsWrap.Bounds().W - float32(divCount)*colDividerWidth
		px := resolveColWidths(availW, fracs, minWidths)

		// Independent rounded card rows.
		for i := 0; i < n; i++ {
			rowIdx := i
			meta := metas[i]
			rowKey := meta.Key
			if rowKey == nil {
				rowKey = rowIdx
			}

			rowEl := ui.Row(c.Key(rowKey)).
				FillWidth().
				MinHeight(38).
				Padding(4, 10).
				Gap(8).
				Radius(8).
				Background(tok.BgSurface).
				AlignItems(ui.Center).
				Clip().
				Transition(motion.ListItemTransition())

			border := tok.BorderSubtle
			if rowEl.Hovered() {
				border = tok.BorderStrong
			}
			rowEl.Border(1, border)

			rowEnabled := meta.Enabled == nil || *meta.Enabled
			rowEl.Children(func() {
				if hasCheck {
					ui.Row(c).Width(24).Shrink(0).Center().Children(func() {
						if meta.Enabled != nil {
							Checkbox(c, meta.Enabled).Size(SizeSM)
						}
					})
				}

				colsWrap := ui.Row(c).
					Grow(1).
					Shrink(1).
					AlignItems(ui.Center).
					Clip().
					Transition(motion.ColorTransition())
				if rowEnabled {
					colsWrap.Opacity(1)
				} else {
					colsWrap.Opacity(0.48)
				}
				colsWrap.Children(func() {
					for colIdx := range cols {
						cellBox := ui.Row(c).
							AlignItems(ui.Center).
							PaddingX(2).
							Clip()
						applyResolvedColSize(cellBox, px, fracs, colIdx)
						cellBox.Children(func() {
							if cell != nil {
								cell(rowIdx, colIdx)
							}
						})

						if colIdx < len(cols)-1 {
							ui.Row(c).Width(colDividerWidth).Height(22).Shrink(0).Center().Children(func() {
								ui.Box(c).Width(1).Height(16).Background(tok.BorderSubtle)
							})
						}
					}
				})

				if hasDelete {
					ui.Row(c).Width(26).Shrink(0).Center().Children(func() {
						if meta.OnDelete != nil {
							if IconButton(c, "Delete row", IconClose()).Size(SizeSM).Clicked() {
								pendingDelete = meta.OnDelete
							}
						}
					})
				}
			})
		}

		if pendingDelete != nil {
			pendingDelete()
		}

		footerRow = ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(tok.Space.SM)
	})

	return &EditTableEl{
		c:         c,
		root:      root,
		footerRow: footerRow,
		tok:       tok,
	}
}

// Footer mounts custom trailing controls directly beneath the card rows.
func (et *EditTableEl) Footer(fn func()) *EditTableEl {
	if fn == nil || et.footerRow == (ui.Element{}) {
		return et
	}
	et.footerRow.MarginTop(2).Children(fn)
	return et
}

// AddAction adds a compact action ghost button beneath the card rows.
func (et *EditTableEl) AddAction(label string, onAdd func()) *EditTableEl {
	return et.Footer(func() {
		if GhostButton(et.c, label).Size(SizeSM).Clicked() && onAdd != nil {
			onAdd()
		}
	})
}

// Element returns the root container ui.Element.
func (et *EditTableEl) Element() ui.Element {
	return et.root
}

// InlineInputEl is a borderless, cell-friendly text input designed for
// EditTable cells, showing a clean subtle focus outline only when active.
type InlineInputEl struct {
	el       ui.Element
	tok      theme.Tokens
	disabled bool
	readOnly bool
	mono     bool
}

// InlineInput creates a compact cell input bound to *value.
func InlineInput(c *ui.Context, value *string) *InlineInputEl {
	tok := theme.Current(c)
	el := ui.TextInputBase(c, value).
		FillWidth().
		Height(28).
		Padding(4, 6).
		Radius(5).
		FocusRing(false).
		Transition(motion.ColorTransition())

	in := &InlineInputEl{
		el:  el,
		tok: tok,
	}
	in.sync()
	return in
}

func (in *InlineInputEl) sync() {
	tok := in.tok
	bg := ui.Transparent
	border := ui.Transparent
	fg := tok.TextPrimary

	if in.disabled {
		fg = tok.TextDisabled
	} else if in.el.Focused() {
		bg = tok.BgCanvas
		border = tok.Accent
	} else if in.el.Hovered() {
		bg = tok.BgMuted.Alpha(0.65)
	}

	in.el.FontSize(tok.Type.Caption).
		Background(bg).
		TextColor(fg).
		PlaceholderColor(tok.TextDisabled).
		Border(1, border)
	if in.mono {
		in.el.Font("monospace")
	}
}

// Placeholder sets the placeholder shown when empty.
func (in *InlineInputEl) Placeholder(s string) *InlineInputEl {
	in.el.Placeholder(s)
	return in
}

// Label sets the accessibility label for the cell input.
func (in *InlineInputEl) Label(s string) *InlineInputEl {
	in.el.Label(s)
	return in
}

// Monospace switches the input to monospace font.
func (in *InlineInputEl) Monospace() *InlineInputEl {
	in.mono = true
	in.sync()
	return in
}

// ReadOnly sets read-only mode.
func (in *InlineInputEl) ReadOnly(ro bool) *InlineInputEl {
	in.readOnly = ro
	in.el.ReadOnly(ro)
	in.sync()
	return in
}

// Disabled disables editing.
func (in *InlineInputEl) Disabled(d bool) *InlineInputEl {
	in.disabled = d
	in.el.Disabled(d)
	in.sync()
	return in
}

// Changed reports whether the value changed on the current frame.
func (in *InlineInputEl) Changed() bool {
	return in.el.Changed()
}

// Submitted reports whether Enter was pressed while focused.
func (in *InlineInputEl) Submitted() bool {
	return in.el.Submitted()
}

// Element returns the underlying ui.Element.
func (in *InlineInputEl) Element() ui.Element {
	return in.el
}
