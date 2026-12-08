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

// ContainScroll prevents overscroll chaining to parent scroll containers within
// the same wheel or touchpad gesture: if a scroll gesture begins while the inner
// container can move in that direction, overscrolling past its top or bottom
// will not drag the outer page until the gesture stops or reverses.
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
		if ev.Kind != ui.InputScroll || ev.DY == 0 || ev.Mods&ui.Shift != 0 {
			return false
		}
		if st.scroll.MaxY <= 0.5 {
			st.lockedDir = 0
			return false
		}

		dir := 1
		if ev.DY < 0 {
			dir = -1
		}
		now := time.Now()

		canMove := (dir > 0 && st.scroll.Y < st.scroll.MaxY-0.5) ||
			(dir < 0 && st.scroll.Y > 0.5)

		sameGesture := st.lockedDir == dir &&
			(ev.Momentum || now.Sub(st.lastEvent) < 420*time.Millisecond)

		if !sameGesture {
			st.estTarget = st.scroll.Y
			if canMove {
				st.lockedDir = dir
				st.lastEvent = now
				st.estTarget = clampScrollY(st.estTarget+ev.DY, st.scroll.MaxY)
				return false
			}
			st.lockedDir = 0
			st.lastEvent = now
			return false
		}

		st.lastEvent = now
		if !canMove {
			return true
		}

		// For discrete mouse-wheel notches (glide), also swallow extra notches
		// once the predicted target has already hit the boundary so wheelMoves()
		// doesn't spill onto the parent page mid-scroll.
		if !ev.Precise {
			if (dir > 0 && st.estTarget >= st.scroll.MaxY-0.5) ||
				(dir < 0 && st.estTarget <= 0.5) {
				return true
			}
			st.estTarget = clampScrollY(st.estTarget+ev.DY, st.scroll.MaxY)
		}
		return false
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
