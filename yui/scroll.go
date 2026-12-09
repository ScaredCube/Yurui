package yui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type scrollContainKey struct{}

type scrollContainState struct {
	scroll       ui.ScrollState
	lockedDir    int // +1 scrolling down, -1 scrolling up, 0 unlocked
	lastEvent    time.Time
	lastScrollTo time.Time
	estTarget    float32
}

var activeScrollSession struct {
	owner    *scrollContainState
	lastTime time.Time
}

const (
	scrollGestureWindow = 460 * time.Millisecond
	scrollWheelScale    = float32(0.78)
	scrollPreciseScale  = float32(0.88)
)

// ContainScroll applies three desktop-grade scroll ergonomics to a scroll
// container:
//  1. Calibrated, gentler wheel & touchpad scroll speed with smooth glide.
//  2. Anti-overscroll chaining (防滚穿): once a scroll gesture starts moving
//     inside this container, hitting top/bottom swallows leftover momentum so it
//     doesn't accidentally drag the outer page.
//  3. Anti-roll-in (防滚入): if an outer scroll gesture is already in progress,
//     drifting over this inner container passes the scroll through to the outer
//     page instead of hijacking it mid-scroll.
func ContainScroll(el ui.Element) ui.Element {
	if el == (ui.Element{}) {
		return el
	}
	st := ui.Local(el, scrollContainKey{}, func() scrollContainState {
		return scrollContainState{}
	})
	if st == nil {
		return el
	}

	el.TrackScroll(&st.scroll)
	el.HandleInput(func(ev ui.InputEvent) bool {
		// Clicking inside a scrollable element claims immediate scroll ownership
		// so the user doesn't have to wait out the outer gesture cooldown.
		if ev.Kind == ui.InputPointerDown && st.scroll.MaxY > 0.5 {
			activeScrollSession.owner = st
			activeScrollSession.lastTime = time.Now()
			return false
		}

		if ev.Kind != ui.InputScroll || ev.DY == 0 || ev.Mods&ui.Shift != 0 {
			return false
		}
		if st.scroll.MaxY <= 0.5 {
			st.lockedDir = 0
			return false
		}

		now := time.Now()

		// Anti-roll-in: if another container (e.g. outer page) is actively being
		// scrolled, pass wheel/trackpad events through so small elements passing
		// under the cursor don't hijack the page scroll.
		if activeScrollSession.owner != nil &&
			activeScrollSession.owner != st &&
			(ev.Momentum || now.Sub(activeScrollSession.lastTime) < scrollGestureWindow) {
			return false
		}

		dir := 1
		if ev.DY < 0 {
			dir = -1
		}

		canMove := (dir > 0 && st.scroll.Y < st.scroll.MaxY-0.5) ||
			(dir < 0 && st.scroll.Y > 0.5)

		sameGesture := st.lockedDir == dir &&
			(ev.Momentum || now.Sub(st.lastEvent) < scrollGestureWindow)

		if !sameGesture {
			st.estTarget = st.scroll.Y
			if !canMove {
				st.lockedDir = 0
				st.lastEvent = now
				return false
			}
			st.lockedDir = dir
		}

		activeScrollSession.owner = st
		activeScrollSession.lastTime = now
		st.lastEvent = now

		if !canMove {
			return true
		}

		if !ev.Precise && sameGesture {
			if (dir > 0 && st.estTarget >= st.scroll.MaxY-0.5) ||
				(dir < 0 && st.estTarget <= 0.5) {
				return true
			}
		}

		baseY := st.scroll.Y
		if st.scroll.Scrolling() && now.Sub(st.lastScrollTo) < 250*time.Millisecond {
			baseY = st.estTarget
		}
		scale := scrollWheelScale
		anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}
		if ev.Precise {
			scale = scrollPreciseScale
			anim = ui.Animation{}
		}
		nextY := clampScrollY(baseY+ev.DY*scale, st.scroll.MaxY)
		st.estTarget = nextY
		st.lastScrollTo = now
		st.scroll.ScrollTo(st.scroll.X, nextY, anim)
		return true
	})
	return el
}

func clampScrollY(y, maxY float32) float32 {
	if y < 0 {
		return 0
	}
	if y > maxY {
		return maxY
	}
	return y
}

// Scroll creates a vertical scroll container with overscroll containment enabled.
func Scroll(c *ui.Context) ui.Element {
	return ContainScroll(ui.Scroll(c))
}
