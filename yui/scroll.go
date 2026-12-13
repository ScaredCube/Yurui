package yui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type scrollContainState struct {
	scroll    *ui.ScrollState
	lockedDir int // +1 scrolling down, -1 scrolling up, 0 unlocked
	lastEvent time.Time
	estTarget float32
}

var activeScrollSession struct {
	owner    *scrollContainState
	lastTime time.Time
}

const (
	scrollGestureWindow = 460 * time.Millisecond
	scrollWheelScale    = float32(0.80)
	scrollPreciseScale  = float32(1.00)
)

func applyCalibratedScroll(st *scrollContainState, ev ui.ScrollEvent, now time.Time) {
	if st == nil || st.scroll.MaxY() <= 0.5 {
		return
	}
	if ev.Precise {
		// Touchpad / momentum: crisp 1:1 instant tracking with zero lag.
		// Omit animation args so ScrollTo jumps immediately instead of using ui.Smooth.
		nextY := clampScrollY(st.scroll.Y()+ev.DY*scrollPreciseScale, st.scroll.MaxY())
		st.estTarget = nextY
		st.scroll.ScrollTo(st.scroll.X(), nextY)
		return
	}

	// Discrete mouse wheel: smooth 115ms EaseOut glide accumulating rapid notches
	// so wheel steps connect seamlessly without choppy stepping or viscous lag.
	baseY := st.scroll.Y()
	if st.scroll.Scrolling() && now.Sub(st.lastEvent) < 220*time.Millisecond {
		baseY = st.estTarget
	}
	nextY := clampScrollY(baseY+ev.DY*scrollWheelScale, st.scroll.MaxY())
	st.estTarget = nextY
	st.scroll.ScrollTo(st.scroll.X(), nextY, ui.Animation{
		Duration: 115 * time.Millisecond,
		Ease:     ui.EaseOut,
	})
}

// ContainScroll applies desktop-grade scroll ergonomics to a ui.ScrollView:
//  1. Crisp calibrated speed with instant touchpad tracking and 115ms wheel glide.
//  2. Anti-overscroll chaining: hitting top/bottom during an active gesture swallows
//     leftover momentum so it doesn't accidentally drag an outer container.
//  3. Anti-roll-in: if an outer scroll container is actively scrolling, drifting
//     over this inner container forwards deltas to the active owner.
//
// NOTE: Do NOT call ContainScroll on ui.List or ui.TextAreaBase, because Element.OnScroll
// overwrites their internal scroll handlers.
func ContainScroll(el ui.Element) ui.Element {
	if !el.Valid() {
		return el
	}
	st := &scrollContainState{
		scroll: ui.NewScrollState(),
	}

	el.TrackScroll(st.scroll)
	el.OnPressInside(func() {
		if st.scroll.MaxY() > 0.5 {
			activeScrollSession.owner = st
			activeScrollSession.lastTime = time.Now()
		}
	})
	el.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY == 0 || ev.Mods&ui.Shift != 0 {
			return false
		}
		if st.scroll.MaxY() <= 0.5 {
			st.lockedDir = 0
			return false
		}

		now := time.Now()

		// Anti-roll-in: if another container (e.g. outer page) is actively being
		// scrolled, consume the event on the inner container and forward to the owner.
		if owner := activeScrollSession.owner; owner != nil &&
			owner != st &&
			(ev.Momentum || now.Sub(activeScrollSession.lastTime) < scrollGestureWindow) {
			activeScrollSession.lastTime = now
			applyCalibratedScroll(owner, ev, now)
			owner.lastEvent = now
			return true
		}

		dir := 1
		if ev.DY < 0 {
			dir = -1
		}

		maxY := st.scroll.MaxY()
		curY := st.scroll.Y()
		canMove := (dir > 0 && curY < maxY-0.5) || (dir < 0 && curY > 0.5)

		sameGesture := st.lockedDir == dir &&
			(ev.Momentum || now.Sub(st.lastEvent) < scrollGestureWindow)

		if !sameGesture {
			st.estTarget = curY
			if !canMove {
				st.lockedDir = 0
				st.lastEvent = now
				return false
			}
			st.lockedDir = dir
			activeScrollSession.owner = st
			activeScrollSession.lastTime = now
			applyCalibratedScroll(st, ev, now)
			st.lastEvent = now
			return true
		}

		activeScrollSession.owner = st
		activeScrollSession.lastTime = now

		if !canMove {
			st.lastEvent = now
			return true
		}

		if !ev.Precise {
			if (dir > 0 && st.estTarget >= maxY-0.5) || (dir < 0 && st.estTarget <= 0.5) {
				st.lastEvent = now
				return true
			}
		}
		applyCalibratedScroll(st, ev, now)
		st.lastEvent = now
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
func Scroll() ui.Element {
	return ContainScroll(ui.ScrollView())
}
