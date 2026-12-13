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
	hovered   bool
}

var activeScrollSession struct {
	owner        *scrollContainState
	nativeTarget *scrollContainState
	lastTime     time.Time
}

const (
	scrollGestureWindow = 460 * time.Millisecond
)

func scrollClock() time.Time {
	if c := ui.Current(); c != nil {
		return c.Now()
	}
	return time.Now()
}

func clearActiveScrollOwner() {
	activeScrollSession.owner = nil
	activeScrollSession.nativeTarget = nil
}

func applyForwardedScroll(st *scrollContainState, ev ui.ScrollEvent, now time.Time) {
	if st == nil || st.scroll.MaxY() <= 0.5 {
		return
	}
	if ev.Precise {
		// Touchpad / momentum: crisp 1:1 instant tracking matching native MyGo.
		nextY := clampScrollY(st.scroll.Y()+ev.DY, st.scroll.MaxY())
		st.estTarget = nextY
		st.scroll.ScrollTo(st.scroll.X(), nextY)
		return
	}

	// Discrete mouse wheel: match MyGo's native 150ms EaseOut wheel glide
	// while accumulating rapid notches cleanly on the active owner.
	baseY := st.scroll.Y()
	if st.scroll.Scrolling() && now.Sub(st.lastEvent) < 220*time.Millisecond {
		baseY = st.estTarget
	}
	nextY := clampScrollY(baseY+ev.DY, st.scroll.MaxY())
	st.estTarget = nextY
	st.scroll.ScrollTo(st.scroll.X(), nextY, ui.Animation{
		Duration: 150 * time.Millisecond,
		Ease:     ui.EaseOut,
	})
}

// containScrollGuard applies anti-overscroll chaining and anti-roll-in while
// delegating active scrolling to MyGo v1.0's native wheel & touchpad engine.
// guardEl receives OnHover/OnPressInside/OnScroll; trackEl is bound via TrackScroll.
func containScrollGuard(guardEl, trackEl ui.Element) ui.Element {
	if !guardEl.Valid() || !trackEl.Valid() {
		return guardEl
	}
	st := &scrollContainState{
		scroll: ui.NewScrollState(),
	}

	trackEl.TrackScroll(st.scroll)
	guardEl.OnHover(func(in bool) {
		st.hovered = in
	})
	guardEl.OnPressInside(func() {
		if st.scroll.MaxY() > 0.5 {
			activeScrollSession.owner = st
			activeScrollSession.nativeTarget = nil
			activeScrollSession.lastTime = scrollClock()
		}
	})
	guardEl.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY == 0 || ev.Mods&ui.Shift != 0 {
			return false
		}
		now := scrollClock()
		maxY := st.scroll.MaxY()
		if maxY <= 0.5 {
			st.lockedDir = 0
			return false
		}

		// If an inner hovered scroll guard just yielded this event for MyGo's
		// native Loop-2 scroller, let it pass through untouched.
		if nt := activeScrollSession.nativeTarget; nt != nil &&
			nt != st &&
			nt.hovered &&
			(ev.Momentum || now.Sub(activeScrollSession.lastTime) < scrollGestureWindow) {
			return false
		}

		// Anti-roll-in: if another scroll container owns the active gesture or
		// momentum stream, keep scrolling that owner instead of hijacking it.
		if owner := activeScrollSession.owner; owner != nil &&
			owner != st &&
			(ev.Momentum || now.Sub(activeScrollSession.lastTime) < scrollGestureWindow) {
			activeScrollSession.lastTime = now
			activeScrollSession.nativeTarget = nil
			applyForwardedScroll(owner, ev, now)
			owner.lastEvent = now
			return true
		}

		dir := 1
		if ev.DY < 0 {
			dir = -1
		}

		curY := st.scroll.Y()
		canMove := (dir > 0 && curY < maxY-0.5) || (dir < 0 && curY > 0.5)

		sameGesture := st.lockedDir == dir &&
			(ev.Momentum || now.Sub(st.lastEvent) < scrollGestureWindow)

		if !sameGesture {
			st.estTarget = curY
			if !canMove {
				st.lockedDir = 0
				st.lastEvent = now
				if activeScrollSession.owner == st {
					clearActiveScrollOwner()
				}
				return false
			}
			st.lockedDir = dir
			activeScrollSession.owner = st
			activeScrollSession.nativeTarget = st
			activeScrollSession.lastTime = now
			st.lastEvent = now
			return false
		}

		activeScrollSession.owner = st
		activeScrollSession.lastTime = now

		// Anti-overscroll chaining: once a gesture locks onto this container,
		// reaching the edge swallows leftover wheel/momentum deltas.
		if !canMove {
			activeScrollSession.nativeTarget = nil
			st.lastEvent = now
			return true
		}

		activeScrollSession.nativeTarget = st
		st.lastEvent = now
		return false
	})
	return guardEl
}

// ContainScroll applies desktop-grade scroll ergonomics to a ui.ScrollView:
//  1. Delegates scrolling to MyGo v1.0's native 150ms wheel glide and 1:1 touchpad physics.
//  2. Anti-overscroll chaining: hitting top/bottom during an active gesture swallows
//     leftover momentum so it doesn't accidentally drag an outer container.
//  3. Anti-roll-in: if another scroll container is actively scrolling, drifting
//     over this container forwards deltas to the active owner.
//
// NOTE: Do NOT call ContainScroll on ui.List or ui.TextAreaBase, because Element.OnScroll
// overwrites their internal scroll handlers.
func ContainScroll(el ui.Element) ui.Element {
	return containScrollGuard(el, el)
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
