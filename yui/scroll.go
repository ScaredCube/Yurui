package yui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type scrollContainState struct {
	target      ui.Element
	scroll      *ui.ScrollState
	edState     *editor.State
	lockedDir   int // +1 scrolling down, -1 scrolling up, 0 unlocked
	lastEvent   time.Time
	estTarget   float32
	lastSeenY   float32
	hasPending  bool
	lastPrecise bool
}

var activeScrollSession struct {
	owner    *scrollContainState
	lastTime time.Time
}

const (
	scrollGestureWindow = 460 * time.Millisecond
	wheelGlideDuration  = 150 * time.Millisecond
)

func scrollClock() time.Time {
	if c := ui.Current(); c != nil {
		return c.Now()
	}
	return time.Now()
}

func clearActiveScrollOwner() {
	activeScrollSession.owner = nil
}

func stopScrollGlide(st *scrollContainState, curY float32) {
	if st != nil && st.target.Valid() {
		st.target.ScrollTo(st.scroll.X(), curY)
	}
}

func scrollBaseline(st *scrollContainState, ev ui.ScrollEvent, now time.Time) (baseY, curY float32, reversing bool) {
	curY = st.scroll.Y()
	sameFramePending := st.hasPending && curY == st.lastSeenY && now.Sub(st.lastEvent) < scrollGestureWindow
	inFlightGlide := st.scroll.Scrolling() || (sameFramePending && !st.lastPrecise)
	if inFlightGlide && (st.estTarget-curY)*ev.DY < 0 {
		return curY, curY, true
	}
	if ev.Precise {
		if st.lastPrecise && sameFramePending {
			return st.estTarget, curY, false
		}
		return curY, curY, false
	}
	if sameFramePending || (st.scroll.Scrolling() && now.Sub(st.lastEvent) < wheelGlideDuration) {
		return st.estTarget, curY, false
	}
	return curY, curY, false
}

func applyForwardedScroll(st *scrollContainState, ev ui.ScrollEvent, now time.Time) {
	if st == nil {
		return
	}
	if st.edState != nil {
		curY := ui.Untrack(func() float32 { return float32(st.edState.ScrollY()) })
		maxY := editorScrollMaxY(st.edState)
		if maxY <= 0.5 {
			return
		}
		nextY := clampScrollY(curY+ev.DY, maxY)
		st.estTarget = nextY
		st.lastSeenY = curY
		st.hasPending = false
		st.lastPrecise = ev.Precise
		if nextY != curY {
			st.edState.SetScrollY(float64(nextY))
			if st.target.Valid() {
				st.target.Relayout()
			}
		}
		return
	}
	if !st.target.Valid() || st.scroll.MaxY() <= 0.5 {
		return
	}
	baseY, curY, reversing := scrollBaseline(st, ev, now)
	nextY := clampScrollY(baseY+ev.DY, st.scroll.MaxY())
	if reversing {
		stopScrollGlide(st, curY)
	}
	st.estTarget = nextY
	st.lastSeenY = curY
	st.hasPending = true
	st.lastPrecise = ev.Precise
	if ev.Precise {
		// Touchpad / momentum: crisp 1:1 instant tracking matching native MyGo.
		st.target.ScrollTo(st.scroll.X(), nextY)
		return
	}

	// Discrete mouse wheel: match MyGo's native 150ms EaseOut wheel glide
	// while accumulating rapid notches cleanly on the active owner.
	st.target.ScrollTo(st.scroll.X(), nextY, ui.Animation{
		Duration: wheelGlideDuration,
		Ease:     ui.EaseOut,
	})
}

// containScrollGuard applies anti-overscroll chaining and anti-roll-in while
// aligning wheel glide physics with MyGo v1.0's native 150ms EaseOut wheel & 1:1 touchpad.
// guardEl receives OnPressInside/OnScroll; trackEl is bound via TrackScroll.
func containScrollGuard(guardEl, trackEl ui.Element) ui.Element {
	if !guardEl.Valid() || !trackEl.Valid() {
		return guardEl
	}
	st := &scrollContainState{
		target: trackEl,
		scroll: ui.NewScrollState(),
	}

	trackEl.TrackScroll(st.scroll)
	ui.OnCleanup(func() {
		if activeScrollSession.owner == st {
			clearActiveScrollOwner()
		}
	})
	guardEl.OnPressInside(func() {
		if st.scroll.MaxY() > 0.5 {
			activeScrollSession.owner = st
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

		// Anti-roll-in: if another scroll container owns the active gesture or
		// momentum stream, keep scrolling that owner instead of hijacking it.
		if owner := activeScrollSession.owner; owner != nil &&
			owner != st &&
			(ev.Momentum || (now.Sub(activeScrollSession.lastTime) >= 0 && now.Sub(activeScrollSession.lastTime) < scrollGestureWindow)) {
			activeScrollSession.lastTime = now
			applyForwardedScroll(owner, ev, now)
			owner.lastEvent = now
			return true
		}

		dir := 1
		if ev.DY < 0 {
			dir = -1
		}

		baseY, curY, reversing := scrollBaseline(st, ev, now)
		canMove := (dir > 0 && baseY < maxY-0.5) || (dir < 0 && baseY > 0.5)

		sameGesture := st.lockedDir == dir &&
			(ev.Momentum || now.Sub(st.lastEvent) < scrollGestureWindow)

		if !sameGesture {
			if !canMove {
				if reversing {
					stopScrollGlide(st, curY)
				}
				st.lockedDir = 0
				st.hasPending = false
				st.estTarget = curY
				st.lastEvent = now
				if activeScrollSession.owner == st {
					clearActiveScrollOwner()
				}
				return false
			}
			st.lockedDir = dir
			activeScrollSession.owner = st
			activeScrollSession.lastTime = now
			applyForwardedScroll(st, ev, now)
			st.lastEvent = now
			return true
		}

		activeScrollSession.owner = st
		activeScrollSession.lastTime = now

		// Anti-overscroll chaining: once a gesture locks onto this container,
		// reaching the edge swallows leftover wheel/momentum deltas.
		if !canMove {
			st.lastEvent = now
			return true
		}

		applyForwardedScroll(st, ev, now)
		st.lastEvent = now
		return true
	})
	return guardEl
}

func editorScrollMaxY(edState *editor.State) float32 {
	if edState == nil || edState.Buffer == nil {
		return 0
	}
	total := edState.LineTop(edState.Buffer.LineCount())
	vh := edState.ViewportHeight()
	if vh <= 0 || total <= vh {
		return 0
	}
	return float32(total - vh)
}

// containEditorScroll attaches scroll containment to a non-virtual wrapper element
// around editor.View(edState), ensuring CodeEditor / CodeView participate in Yurui's
// shared activeScrollSession (anti-roll-in, anti-overscroll, and anti-roll-out).
func containEditorScroll(guardEl, edView ui.Element, edState *editor.State) ui.Element {
	if !guardEl.Valid() || !edView.Valid() || edState == nil {
		return guardEl
	}
	st := &scrollContainState{
		target:  edView,
		edState: edState,
	}
	ui.OnCleanup(func() {
		if activeScrollSession.owner == st {
			clearActiveScrollOwner()
		}
	})
	guardEl.OnPressInside(func() {
		if editorScrollMaxY(edState) > 0.5 {
			activeScrollSession.owner = st
			activeScrollSession.lastTime = scrollClock()
		}
	})
	guardEl.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.Mods&ui.Shift != 0 || (ev.DY == 0 && ev.DX != 0) {
			dx := ev.DX
			if ev.Mods&ui.Shift != 0 && dx == 0 {
				dx = ev.DY
			}
			if dx == 0 || edState.SoftWrap {
				return false
			}
			curX := ui.Untrack(func() float32 { return edState.ScrollX() })
			maxX := ui.Untrack(func() float32 { return edState.MaxScrollX() })
			nextX := clampScrollY(curX+dx, maxX)
			if nextX != curX {
				edState.SetScrollX(nextX)
				if edView.Valid() {
					edView.Relayout()
				}
				return true
			}
			return false
		}
		if ev.DY == 0 {
			return false
		}

		now := scrollClock()
		maxY := editorScrollMaxY(edState)
		if maxY <= 0.5 {
			st.lockedDir = 0
			return false
		}

		// Anti-roll-in: if another scroll container owns the active gesture or
		// momentum stream, keep scrolling that owner instead of hijacking it.
		if owner := activeScrollSession.owner; owner != nil &&
			owner != st &&
			(ev.Momentum || (now.Sub(activeScrollSession.lastTime) >= 0 && now.Sub(activeScrollSession.lastTime) < scrollGestureWindow)) {
			activeScrollSession.lastTime = now
			applyForwardedScroll(owner, ev, now)
			owner.lastEvent = now
			return true
		}

		dir := 1
		if ev.DY < 0 {
			dir = -1
		}
		curY := ui.Untrack(func() float32 { return float32(edState.ScrollY()) })
		canMove := (dir > 0 && curY < maxY-0.5) || (dir < 0 && curY > 0.5)
		sameGesture := st.lockedDir == dir && (ev.Momentum || now.Sub(st.lastEvent) < scrollGestureWindow)

		if !sameGesture {
			if !canMove {
				st.lockedDir = 0
				st.hasPending = false
				st.estTarget = curY
				st.lastEvent = now
				if activeScrollSession.owner == st {
					clearActiveScrollOwner()
				}
				return false
			}
			st.lockedDir = dir
			activeScrollSession.owner = st
			activeScrollSession.lastTime = now
			applyForwardedScroll(st, ev, now)
			st.lastEvent = now
			return true
		}

		activeScrollSession.owner = st
		activeScrollSession.lastTime = now

		// Anti-overscroll chaining: once a gesture locks onto this editor,
		// reaching the top/bottom edge swallows leftover wheel/momentum deltas.
		if !canMove {
			st.lastEvent = now
			return true
		}

		applyForwardedScroll(st, ev, now)
		st.lastEvent = now
		return true
	})
	return guardEl
}

// newScrollableTextArea wraps an auto-growing ui.TextAreaBase inside yui.Scroll()
// for multi-line TextArea inputs, providing 150ms wheel glide, anti-overscroll,
// anti-roll-in, and click-below-to-focus. (CodeEditor uses ui/editor directly.)
const textAreaUnboundedLines = 100000

func newScrollableTextArea(
	value *ui.Signal[string],
	disabled ui.Reader[bool],
	setupScroll func(scroll ui.Element),
	setupEditor func(ed *ui.TextAreaElement),
) (scroll ui.Element, ed *ui.TextAreaElement) {
	scroll = Scroll()
	if setupScroll != nil {
		setupScroll(scroll)
	}
	scroll.OnClick(func() {
		if disabled != nil && disabled.Peek() {
			return
		}
		if ed != nil && !ed.Focused() {
			ed.Focus()
		}
	})
	scroll.Children(func() {
		ed = ui.TextAreaBase(value).Lines(1, textAreaUnboundedLines)
		ed.Style(s.Width(s.Fill), s.NoShrink(true))
		if setupEditor != nil {
			setupEditor(ed)
		}
	})
	return scroll, ed
}

// ContainScroll applies desktop-grade scroll ergonomics to a ui.ScrollView:
//  1. Drives scrolling via ScrollTo matching MyGo v1.0's 150ms EaseOut wheel glide
//     (with immediate mid-glide reversal) and 1:1 touchpad tracking.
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
