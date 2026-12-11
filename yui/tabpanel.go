package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
)

type tabPanelsStateKey struct{}
type tabPageKey int

type tabPanelsState struct {
	initialized bool
	prev        int
	dir         float32
}

// TabPanelsEl renders tab page content with directional spring slide + fade
// transitions whenever the active tab index changes.
type TabPanelsEl struct {
	host ui.Element
	page ui.Element
}

// TabPanels creates a directional page transition container for the active tab
// index, invoking render(active) inside a keyed animated page.
func TabPanels(c *ui.Context, active int, render func(index int)) *TabPanelsEl {
	host := ui.Column(c).FillWidth().ClipX()
	st := ui.Local(host, tabPanelsStateKey{}, func() tabPanelsState {
		return tabPanelsState{dir: 1}
	})

	var dir float32 = 1
	if st != nil {
		if !st.initialized {
			st.prev = active
			st.dir = 1
			st.initialized = true
		} else if active > st.prev {
			st.dir = 1
			st.prev = active
		} else if active < st.prev {
			st.dir = -1
			st.prev = active
		}
		dir = st.dir
	}

	const slideDistance float32 = 24
	host.ChildExit(motion.TabPageExitMotion(dir, slideDistance))

	var page ui.Element
	host.Children(func() {
		page = ui.Column(c).
			Key(tabPageKey(active)).
			FillWidth().
			Transition(motion.TabPageTransition(dir, slideDistance))

		page.Children(func() {
			if render != nil {
				render(active)
			}
		})
	})

	return &TabPanelsEl{
		host: host,
		page: page,
	}
}

// Fill expands the tab panel container to fill the remaining flex height and
// layers entering/exiting pages in place without height jumps.
func (t *TabPanelsEl) Fill() *TabPanelsEl {
	t.host.Grow(1).FillWidth().Clip()
	t.page.Absolute().Fill()
	return t
}

// Element returns the underlying host ui.Element.
func (t *TabPanelsEl) Element() ui.Element {
	return t.host
}
