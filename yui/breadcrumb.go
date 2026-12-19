package yui

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

type breadcrumbEntry struct {
	index    int
	label    string
	ellipsis bool
}

// BreadcrumbEl is a hierarchical path navigation bar pairing naturally with
// TreeView and nested workspace views.
type BreadcrumbEl struct {
	root      ui.Element
	size      *ui.Signal[ControlSize]
	separator *ui.Signal[string]
	maxItems  *ui.Signal[int]
	homeIcon  *ui.Signal[func() *ui.SVG]
}

// Breadcrumb creates a clickable path trail from items, calling onChoose with
// the original item index whenever an ancestor segment is clicked or activated.
// The final item represents the current location and is rendered non-interactively.
func Breadcrumb[V ui.ListValue[string]](items V, onChoose func(index int)) *BreadcrumbEl {
	getItems := listGetter[string](items)
	locSig := LocaleSignal()
	tokSig := theme.Signal()

	bc := &BreadcrumbEl{
		size:      ui.NewSignal(SizeMD).OwnedWrite(),
		separator: ui.NewSignal("").OwnedWrite(),
		maxItems:  ui.NewSignal(0).OwnedWrite(),
		homeIcon:  ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
	}

	entries := ui.NewMemoFunc(func() []breadcrumbEntry {
		all := getItems()
		n := len(all)
		if n == 0 {
			return nil
		}
		maxI := bc.maxItems.Get()
		if maxI <= 0 || maxI >= n || n <= 3 {
			out := make([]breadcrumbEntry, n)
			for i, l := range all {
				out[i] = breadcrumbEntry{index: i, label: l}
			}
			return out
		}
		// Keep first item + ellipsis + tail (maxI-1) items.
		tailCount := max(maxI-1, 1)
		if tailCount >= n-1 {
			out := make([]breadcrumbEntry, n)
			for i, l := range all {
				out[i] = breadcrumbEntry{index: i, label: l}
			}
			return out
		}
		out := make([]breadcrumbEntry, 0, tailCount+2)
		out = append(out, breadcrumbEntry{index: 0, label: all[0]})
		out = append(out, breadcrumbEntry{index: -1, label: "…", ellipsis: true})
		for i := n - tailCount; i < n; i++ {
			out = append(out, breadcrumbEntry{index: i, label: all[i]})
		}
		return out
	}, slices.Equal)

	bc.root = ui.Row().
		Role(ui.RoleNavigation).
		Label(func() string { return locSig.Get().Breadcrumb }).
		Style(s.Align(s.Center), s.Wrap(true), s.Gap(2)).
		Children(func() {
			ui.For(entries, func(e breadcrumbEntry) int {
				if e.ellipsis {
					return -1
				}
				return e.index
			}, func(entry breadcrumbEntry) {
				isFirst := entry.index == 0
				ui.Show(func() bool { return !isFirst }, func() {
					ui.Show(func() bool { return bc.separator.Get() != "" }, func() {
						ui.Text(func() string { return bc.separator.Get() }).Style(
							s.SingleLine(true),
							s.PaddingX(2),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(s.FontSize(controlFontSize(tok, bc.size.Get())), s.TextColor(tok.TextDisabled))
							}),
						)
					})
					ui.Show(func() bool { return bc.separator.Get() == "" }, func() {
						ui.Icon(IconChevronRight()).Style(
							s.Width(13),
							s.Height(13),
							s.NoShrink(true),
							s.MarginX(1),
							s.Dynamic(func() s.Attr {
								return s.TextColor(tokSig.Get().TextDisabled)
							}),
						)
					})
				})

				if entry.ellipsis {
					ui.Text("…").Style(
						s.SingleLine(true),
						s.PaddingX(4),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(s.FontSize(controlFontSize(tok, bc.size.Get())), s.TextColor(tok.TextSecondary))
						}),
					)
					return
				}

				isLast := ui.NewMemo(func() bool {
					all := getItems()
					return len(all) > 0 && entry.index == len(all)-1
				})

				ui.Show(isLast, func() {
					ui.Row().
						Style(s.Align(s.Center), s.Gap(5), s.Padding(3, 6)).
						Children(func() {
							ui.Show(func() bool { return isFirst && bc.homeIcon.Get()() != nil }, func() {
								ui.Icon(func() *ui.SVG { return bc.homeIcon.Get()() }).Style(
									s.Width(14),
									s.Height(14),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextPrimary) }),
								)
							})
							ui.Text(entry.label).Style(
								s.SingleLine(true),
								s.FontWeight(600),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									return s.Of(s.FontSize(controlFontSize(tok, bc.size.Get())), s.TextColor(tok.TextPrimary))
								}),
							)
						})
				})

				ui.Show(func() bool { return !isLast.Get() }, func() {
					ui.ButtonBase().
						Role(ui.RoleLink).
						FocusRing(true).
						FocusRingOffset(1).
						OnClick(func() {
							if onChoose != nil {
								onChoose(entry.index)
							}
						}).
						Style(
							s.Align(s.Center),
							s.Gap(5),
							s.Padding(3, 6),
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
						Children(func() {
							ui.Show(func() bool { return isFirst && bc.homeIcon.Get()() != nil }, func() {
								ui.Icon(func() *ui.SVG { return bc.homeIcon.Get()() }).Style(
									s.Width(14),
									s.Height(14),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
								)
							})
							ui.Text(entry.label).Style(
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									return s.Of(s.FontSize(controlFontSize(tok, bc.size.Get())), s.TextColor(tok.TextSecondary))
								}),
							)
						})
				})
			})
		})

	return bc
}

// Separator overrides the default chevron separator with a custom string (e.g. "/").
func (bc *BreadcrumbEl) Separator(sep string) *BreadcrumbEl {
	bc.separator.Set(sep)
	return bc
}

// MaxItems collapses middle segments into "…" when the path exceeds n segments.
func (bc *BreadcrumbEl) MaxItems(n int) *BreadcrumbEl {
	bc.maxItems.Set(n)
	return bc
}

// HomeIcon mounts a leading icon on the first breadcrumb segment.
func (bc *BreadcrumbEl) HomeIcon(icon any) *BreadcrumbEl {
	bc.homeIcon.Set(svgGetter(icon))
	return bc
}

// Size sets the text size preset.
func (bc *BreadcrumbEl) Size(sz ControlSize) *BreadcrumbEl {
	bc.size.Set(sz)
	return bc
}

// Label overrides the accessibility navigation landmark label.
func (bc *BreadcrumbEl) Label(l any) *BreadcrumbEl {
	bc.root.Label(anyStringGetter(l))
	return bc
}

// Element returns the root container ui.Element.
func (bc *BreadcrumbEl) Element() ui.Element {
	return bc.root
}
