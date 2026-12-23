package yui

import (
	"math"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

const (
	toastWidth       float32 = 340
	toastGap         float32 = 8
	toastDefaultH    float32 = 54
	toastShownMax            = 3 // newest 3 foreground slots: 0 (bottom), 1 (middle), 2 (top)
	toastPeekMax             = 2 // up to 2 older cards visibly peeking behind slot 2
	toastRenderDepth         = toastShownMax + toastPeekMax + 1
	toastPeekOffset1 float32 = 8
	toastPeekOffset2 float32 = 15
	toastPeekHidden  float32 = 20
	toastDefaultWait         = 4 * time.Second
	toastActionWait          = 8 * time.Second
	toastExitDur             = 200 * time.Millisecond
)

var (
	toastMoveAnim = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 280 * time.Millisecond,
			Bounce:   0,
		},
	}
	toastFadeAnim = ui.Animation{
		Duration: 200 * time.Millisecond,
		Ease:     ui.EaseOut,
	}
	toastExitMoveAnim = ui.Animation{
		Duration: toastExitDur,
		Ease:     ui.EaseOut,
	}

	toastMu    sync.RWMutex
	ctxToasts  = map[weak.Pointer[ui.Context]]*toastManager{}
)

type toastItem struct {
	seq           uint64
	id            string
	title         string
	description   string
	tone          Tone
	actionLabel   string
	onAction      func()
	left          time.Duration
	since         time.Time
	cancel        func()
	removeCancel  func()
	focused       bool
	exiting       bool
	height        float32
	depth         *ui.Signal[int]
	targetY       *ui.Signal[float32]
	targetScale   *ui.Signal[float32]
	targetOpacity *ui.Signal[float32]
}

type toastManager struct {
	ctx      weak.Pointer[ui.Context]
	items    []*toastItem
	rendered *ui.Signal[[]*toastItem]
	stackH   *ui.Signal[float32]
	nextSeq  uint64
	hover    bool
}

func getOrCreateToastManager(c *ui.Context) *toastManager {
	wp := weak.Make(c)
	toastMu.RLock()
	m, ok := ctxToasts[wp]
	toastMu.RUnlock()
	if ok {
		return m
	}

	toastMu.Lock()
	defer toastMu.Unlock()
	if m, ok = ctxToasts[wp]; ok {
		return m
	}
	m = &toastManager{
		ctx:      wp,
		rendered: ui.NewSignalFunc[[]*toastItem](nil, nil),
		stackH:   ui.NewSignal(float32(0)),
	}
	ctxToasts[wp] = m
	runtime.AddCleanup(c, func(k weak.Pointer[ui.Context]) {
		toastMu.Lock()
		delete(ctxToasts, k)
		toastMu.Unlock()
	}, wp)
	return m
}

func (m *toastManager) add(title, description string, tone Tone, timeout time.Duration, actionLabel string, onAction func()) string {
	m.nextSeq++
	if timeout == 0 {
		timeout = toastDefaultWait
	}
	it := &toastItem{
		seq:           m.nextSeq,
		id:            "toast-" + strconv.FormatUint(m.nextSeq, 10),
		title:         title,
		description:   description,
		tone:          tone,
		actionLabel:   actionLabel,
		onAction:      onAction,
		left:          timeout,
		height:        toastDefaultH,
		depth:         ui.NewSignal(0).OwnedWrite(),
		targetY:       ui.NewSignal(float32(0)).OwnedWrite(),
		targetScale:   ui.NewSignal(float32(1)).OwnedWrite(),
		targetOpacity: ui.NewSignal(float32(1)).OwnedWrite(),
	}
	m.items = append(m.items, it)
	m.recomputeTargets()
	m.syncRendered()
	m.timers()
	if c := m.ctx.Value(); c != nil {
		say := title
		if description != "" {
			say += ". " + description
		}
		c.Announce(say)
	}
	return it.id
}

func (m *toastManager) close(it *toastItem) {
	if it == nil || it.exiting {
		return
	}
	if !slices.Contains(m.items, it) {
		return
	}
	it.exiting = true
	it.focused = false
	if it.cancel != nil {
		it.cancel()
		it.cancel = nil
	}
	it.targetY.Set(it.targetY.Peek() + 4)
	it.targetOpacity.Set(0)
	m.recomputeTargets()
	m.syncRendered()
	m.timers()

	if c := m.ctx.Value(); c != nil {
		it.removeCancel = c.After(toastExitDur, func() {
			it.removeCancel = nil
			m.remove(it)
		})
	} else {
		m.remove(it)
	}
}

func (m *toastManager) remove(it *toastItem) {
	if it.cancel != nil {
		it.cancel()
		it.cancel = nil
	}
	if it.removeCancel != nil {
		it.removeCancel()
		it.removeCancel = nil
	}
	i := slices.Index(m.items, it)
	if i < 0 {
		return
	}
	m.items = slices.Delete(m.items, i, i+1)
	m.recomputeTargets()
	m.syncRendered()
	m.timers()
}

func (m *toastManager) setHover(in bool) {
	if m.hover == in {
		return
	}
	m.hover = in
	m.timers()
}

func (m *toastManager) timers() {
	c := m.ctx.Value()
	if c == nil {
		return
	}
	now := c.Now()
	paused := m.hover
	if !paused {
		for _, it := range m.items {
			if !it.exiting && it.focused {
				paused = true
				break
			}
		}
	}
	for _, it := range m.items {
		if it.exiting || it.left < 0 {
			continue
		}
		switch {
		case paused && it.cancel != nil:
			it.cancel()
			it.cancel = nil
			rem := it.left - now.Sub(it.since)
			if rem < 0 {
				rem = 0
			}
			it.left = rem
		case !paused && it.cancel == nil:
			item := it
			item.since = now
			item.cancel = c.After(item.left, func() {
				item.cancel = nil
				m.close(item)
			})
		}
	}
}

// recomputeTargets assigns depth, resting Y offset (from bottom edge), scale,
// and opacity for all active (non-exiting) toasts in newest-at-bottom order.
func (m *toastManager) recomputeTargets() {
	var yAccum float32
	var yTop2 float32
	var activeDepth int
	var hasPeek1, hasPeek2 bool

	for i := len(m.items) - 1; i >= 0; i-- {
		it := m.items[i]
		if it.exiting {
			continue
		}
		h := it.height
		if h <= 0 {
			h = toastDefaultH
		}
		it.depth.Set(activeDepth)
		switch activeDepth {
		case 0:
			it.targetY.Set(0)
			it.targetScale.Set(1)
			it.targetOpacity.Set(1)
			yAccum = h
			yTop2 = -yAccum
		case 1:
			y := -(yAccum + toastGap)
			it.targetY.Set(y)
			it.targetScale.Set(1)
			it.targetOpacity.Set(1)
			yAccum += toastGap + h
			yTop2 = -yAccum
		case 2:
			y := -(yAccum + toastGap)
			it.targetY.Set(y)
			it.targetScale.Set(1)
			it.targetOpacity.Set(1)
			yAccum += toastGap + h
			yTop2 = -yAccum
		case 3:
			hasPeek1 = true
			// Origin(0.5, 0.0): top edge sits exactly toastPeekOffset1 above slot 2.
			it.targetY.Set(yTop2 + h - toastPeekOffset1)
			it.targetScale.Set(0.94)
			it.targetOpacity.Set(0.72)
		case 4:
			hasPeek2 = true
			it.targetY.Set(yTop2 + h - toastPeekOffset2)
			it.targetScale.Set(0.88)
			it.targetOpacity.Set(0.42)
		default:
			it.targetY.Set(yTop2 + h - toastPeekHidden)
			it.targetScale.Set(0.82)
			it.targetOpacity.Set(0)
		}
		activeDepth++
	}

	hTotal := yAccum
	if hasPeek2 {
		hTotal += toastPeekOffset2
	} else if hasPeek1 {
		hTotal += toastPeekOffset1
	}
	if m.stackH.Peek() != hTotal {
		m.stackH.Set(hTotal)
	}
}

// syncRendered updates the back-to-front slice (oldest first) rendered by ui.For.
// Keeps up to toastRenderDepth active items plus any currently exiting items so
// fading cards remain painted until their exit completes.
func (m *toastManager) syncRendered() {
	activeSeen := 0
	var out []*toastItem
	for i := len(m.items) - 1; i >= 0; i-- {
		it := m.items[i]
		if it.exiting {
			out = append(out, it)
			continue
		}
		if activeSeen < toastRenderDepth {
			out = append(out, it)
			activeSeen++
		}
	}
	slices.Reverse(out)
	m.rendered.Set(out)
}

// ShowToast queues a transient notification in ToastViewport and returns its ID.
func ShowToast(title, description string, tone Tone) string {
	c := ui.Current()
	if c == nil {
		return ""
	}
	return getOrCreateToastManager(c).add(title, description, tone, toastDefaultWait, "", nil)
}

// ShowToastAction queues a longer-lived notification with an interactive action button.
func ShowToastAction(title, description string, tone Tone, actionLabel string, onAction func()) string {
	c := ui.Current()
	if c == nil {
		return ""
	}
	return getOrCreateToastManager(c).add(title, description, tone, toastActionWait, actionLabel, onAction)
}

// ToastViewport renders active notifications in the bottom-right corner with a
// translucent frosted-glass backdrop, whisper-thin border, and a bidirectional
// peeking card stack (up to 3 foreground cards plus up to 2 peeking behind).
func ToastViewport() {
	c := ui.Current()
	if c == nil {
		return
	}
	mgr := getOrCreateToastManager(c)
	tokSig := theme.Signal()
	locSig := LocaleSignal()

	// Mount inside MyGo's layerTop toast layer so notifications always float
	// above dialogs, drawers, popovers, and menus.
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.
			OnHover(mgr.setHover).
			HitTest(func(x, y float32, r ui.Rect) bool {
				return mgr.stackH.Peek() > 0 && r.Contains(ui.Point{X: x, Y: y})
			}).
			Style(
				s.Position(s.Absolute),
				s.Right(20),
				s.Bottom(20),
				s.Width(toastWidth),
				s.Overflow(s.Visible),
				s.Dynamic(func() s.Attr {
					return s.Height(mgr.stackH.Get())
				}),
			).
			Children(func() {
				ui.For(mgr.rendered.Get, func(it *toastItem) uint64 { return it.seq }, func(it *toastItem) {
					initDepth := it.depth.Peek()
					initTargetY := it.targetY.Peek()
					var startY, startScale float32
					if initDepth < toastShownMax {
						// New notification floats up from below the bottom edge.
						startY = initTargetY + 22
						startScale = 0.96
					} else {
						// Queued notification re-emerges from behind the peeking top deck.
						startY = initTargetY - 6
						startScale = 0.82
					}

					animY := ui.NewAnimated(startY, toastMoveAnim)
					animScale := ui.NewAnimated(startScale, toastMoveAnim)
					animOpacity := ui.NewAnimated(0, toastFadeAnim)

					ui.Effect(func() {
						ty := it.targetY.Get()
						ts := it.targetScale.Get()
						to := it.targetOpacity.Get()
						if it.exiting {
							animY.Animate(ty, toastExitMoveAnim)
							animScale.Animate(ts, toastExitMoveAnim)
							animOpacity.Animate(to, toastFadeAnim)
							return
						}
						animY.Animate(ty, toastMoveAnim)
						animScale.Animate(ts, toastMoveAnim)
						animOpacity.Animate(to, toastFadeAnim)
					})

					isInteractive := func() bool {
						return !it.exiting && it.depth.Get() < toastShownMax
					}

					card := ui.Row()
					card.
						Role(ui.RoleStatus).
						Label(it.title).
						HitTest(func(x, y float32, r ui.Rect) bool {
							if it.exiting || it.depth.Peek() >= toastShownMax {
								return false
							}
							return r.Contains(ui.Point{X: x, Y: y})
						}).
						OnKey(func(k ui.KeyEvent) bool {
							if k.Key == ui.KeyEscape && k.Mods == 0 && !it.exiting {
								mgr.close(it)
								return true
							}
							return false
						})

					applyFrostedPanel(card, tokSig, 14, 0.80, 0.74, func(tok theme.Tokens) float32 {
						return tok.Radius.Container
					})

					card.Style(
						s.Position(s.Absolute),
						s.Left(0),
						s.Right(0),
						s.Bottom(0),
						s.Origin(0.5, 0.0),
						s.Direction(s.Horizontal),
						s.Width(toastWidth),
						s.Padding(12, 14),
						s.Gap(10),
						s.Align(s.Center),
						s.Background(s.Transparent),
						s.BorderWidth(1),
						ui.LivePose(ui.AnimatedPose{Y: animY, Scale: animScale}),
						ui.LiveOpacity(animOpacity.Get),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(
								s.BorderColor(frostedBorderColor(tok)),
								s.Radius(tok.Radius.Container),
								s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowSubtle}),
							)
						}),
					)

					ui.Watch(card.Size().Get, func(sz, _ ui.Size) {
						if sz.Height > 0 && math.Abs(float64(sz.Height-it.height)) > 0.5 {
							it.height = sz.Height
							mgr.recomputeTargets()
						}
					})

					card.Children(func() {
						ui.Box().Style(
							s.Width(3),
							s.AlignSelf(s.Stretch),
							s.MinHeight(24),
							s.Radius(1.5),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								accent, _, _, _ := toneColors(tokSig.Get(), it.tone)
								return s.Background(accent)
							}),
						)

						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							if it.title != "" {
								ui.Text(it.title).Style(
									s.FontWeight(600),
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
									}),
								)
							}
							if it.description != "" {
								ui.Text(it.description).Style(
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
									}),
								)
							}
						})

						if it.actionLabel != "" {
							ui.ButtonBase().
								Label(it.actionLabel).
								Disabled(func() bool { return !isInteractive() }).
								OnFocus(func(in bool) {
									it.focused = in && !it.exiting
									mgr.timers()
								}).
								OnClick(func() {
									if it.exiting {
										return
									}
									mgr.close(it)
									if it.onAction != nil {
										it.onAction()
									}
								}).
								Style(
									s.Height(26),
									s.PaddingX(10),
									s.BorderWidth(1),
									s.Cursor(s.CursorPointer),
									motion.ColorTransition(),
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										return s.Of(
											s.Radius(tok.Radius.Control),
											s.Background(tok.BgMuted.Alpha(0.75)),
											s.BorderColor(frostedBorderColor(tok)),
											s.Hover(s.Background(overlayHoverBg(tok))),
											s.Pressed(s.Background(tok.BgPressed)),
										)
									}),
								).
								Children(func() {
									ui.Text(it.actionLabel).Style(
										s.SingleLine(true),
										s.FontWeight(500),
										s.Dynamic(func() s.Attr {
											tok := tokSig.Get()
											return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
										}),
									)
								})
						}

						ui.ButtonBase().
							Label(func() string { return locSig.Get().Close }).
							Disabled(func() bool { return !isInteractive() }).
							OnFocus(func(in bool) {
								it.focused = in && !it.exiting
								mgr.timers()
							}).
							OnClick(func() {
								mgr.close(it)
							}).
							Style(
								s.Width(24),
								s.Height(24),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Cursor(s.CursorPointer),
								motion.ColorTransition(),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									return s.Of(
										s.Radius(tok.Radius.Control),
										s.Background(s.Transparent),
										s.Hover(s.Background(overlayHoverBg(tok).Alpha(0.7))),
										s.Pressed(s.Background(tok.BgPressed.Alpha(0.7))),
									)
								}),
							).
							Children(func() {
								ui.Icon(IconClose()).Style(
									s.Width(14),
									s.Height(14),
									s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
								)
							})
					})
				})
			})
	}, func(ui.ToastParts) {})
}
