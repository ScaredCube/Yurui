package yui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
)

// TabPanelsEl renders tab page content with directional spring slide + fade
// transitions whenever the active tab index changes.
type TabPanelsEl struct {
	host ui.Element
	fill *ui.Signal[bool]
}

// TabPanels creates a directional page transition container for the active tab
// reader, invoking render(active) only when the active index changes.
func TabPanels(active ui.Reader[int], render func(index int)) *TabPanelsEl {
	tp := &TabPanelsEl{
		fill: ui.NewSignal(false).OwnedWrite(),
	}

	const slideDistance float32 = 24
	prev := active.Peek()
	dir := float32(1)

	tp.host = ui.Column().
		Style(
			s.Width(s.Fill),
			s.Overflow(s.ClipX),
			s.Dynamic(func() s.Attr {
				if tp.fill.Get() {
					return s.Of(s.Grow(1), s.Width(s.Fill), s.Overflow(s.Clip))
				}
				return s.Attr{}
			}),
		).
		ChildExit(s.Dynamic(func() s.Attr {
			return motion.TabPageExitAttr(dir, slideDistance)
		})).
		Children(func() {
			ui.DynamicOn(func() int {
				next := active.Get()
				if next > prev {
					dir = 1
				} else if next < prev {
					dir = -1
				}
				prev = next
				return next
			}, func(idx int) {
				page := ui.Column().Style(
					s.Width(s.Fill),
					s.Dynamic(func() s.Attr {
						attrs := motion.TabPageTransition(dir, slideDistance)
						if tp.fill.Get() {
							return s.Of(attrs, s.Position(s.Absolute), s.Insets(0))
						}
						return attrs
					}),
				)
				page.Children(func() {
					if render != nil {
						render(idx)
					}
				})
			})
		})

	return tp
}

// Fill expands the tab panel container to fill the remaining flex height and
// layers entering/exiting pages in place without height jumps.
func (tp *TabPanelsEl) Fill() *TabPanelsEl {
	tp.fill.Set(true)
	return tp
}

// Element returns the underlying host ui.Element.
func (tp *TabPanelsEl) Element() ui.Element {
	return tp.host
}
