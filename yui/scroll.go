package yui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type scrollContainKey struct{}

type scrollContainState struct {
	scroll    ui.ScrollState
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

func applyCalibratedScroll(st *scrollContainState, ev ui.InputEvent, now time.Time) {
	if st == nil || st.scroll.MaxY <= 0.5 {
		return
	}
	if ev.Precise {
		// Touchpad / momentum: crisp 1:1 instant tracking with zero lag.
		nextY := clampScrollY(st.scroll.Y+ev.DY*scrollPreciseScale, st.scroll.MaxY)
		st.estTarget = nextY
		st.scroll.ScrollTo(st.scroll.X, nextY, ui.Animation{})
		return
	}

	// Discrete mouse wheel: smooth 115ms EaseOut glide accumulating rapid notches
	// so wheel steps connect seamlessly without choppy stepping or viscous lag.
	baseY := st.scroll.Y
	if st.scroll.Scrolling() && now.Sub(st.lastEvent) < 220*time.Millisecond {
		baseY = st.estTarget
	}
	nextY := clampScrollY(baseY+ev.DY*scrollWheelScale, st.scroll.MaxY)
	st.estTarget = nextY
	st.scroll.ScrollTo(st.scroll.X, nextY, ui.Animation{
		Duration: 115 * time.Millisecond,
		Ease:     ui.EaseOut,
	})
}

// ContainScroll applies desktop-grade scroll ergonomics:
//  1. Crisp calibrated speed (0.65x with 0ms touchpad tracking / 55ms wheel glide)
//     so a light flick doesn't fly to the bottom and feels never sticky.
//  2. Anti-overscroll chaining (防滚穿): once a scroll gesture starts moving
//     inside this container, hitting top/bottom swallows leftover momentum so it
//     doesn't accidentally drag the outer page.
//  3. Anti-roll-in (防滚入): if an outer scroll gesture is already in progress,
//     drifting over this inner container forwards the scroll to the outer page
//     instead of hijacking it mid-scroll.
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
		// scrolled, consume the event on the inner container (so its native
		// scroller won't grab it) and forward the calibrated delta to the owner.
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
			if (dir > 0 && st.estTarget >= st.scroll.MaxY-0.5) ||
				(dir < 0 && st.estTarget <= 0.5) {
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
func Scroll(c *ui.Context) ui.Element {
	return ContainScroll(ui.Scroll(c))
}
