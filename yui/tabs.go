package yui

import (
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

type tabsLayoutKey struct{}

type tabSpan struct {
	x, w float32
}

type tabsState struct {
	initialized bool
	spans       []tabSpan
}

// TabItem defines a segmented tab entry with a label and optional leading SVG icon.
type TabItem struct {
	Label string
	Icon  *ui.SVG
}

// TabsEl is a segmented control with a spring-animated sliding active pill.
type TabsEl struct {
	track    ui.Element
	segments []ui.Element
	icons    []ui.Element
	labels   []ui.Element
	active   *int
	tok      theme.Tokens
	size     ControlSize
	full     bool
}

// Tabs creates a segmented control bound to *active with spring sliding indicator.
func Tabs(c *ui.Context, active *int, items ...string) *TabsEl {
	tabItems := make([]TabItem, len(items))
	for i, s := range items {
		tabItems[i] = TabItem{Label: s}
	}
	return TabsWithIcons(c, active, tabItems...)
}

// TabsWithIcons creates a segmented control supporting optional per-tab SVG icons.
func TabsWithIcons(c *ui.Context, active *int, items ...TabItem) *TabsEl {
	tok := theme.Current(c)
	parts := ui.SegmentedBase(c, active, len(items))
	track := parts.Track

	st := ui.Local(track, tabsLayoutKey{}, func() tabsState {
		return tabsState{}
	})
	if st != nil && len(st.spans) != len(items) {
		st.spans = make([]tabSpan, len(items))
	}

	t := &TabsEl{
		track:  track,
		active: active,
		tok:    tok,
		size:   SizeMD,
	}

	selectedIdx := 0
	if active != nil && len(items) > 0 {
		if *active < 0 {
			*active = 0
		} else if *active >= len(items) {
			*active = len(items) - 1
		}
		selectedIdx = *active
	}

	track.AlignItems(ui.Stretch).
		Background(tok.BgMuted).
		Border(1, tok.BorderSubtle).
		Radius(8).
		Padding(3).
		Gap(2)

	t.segments = make([]ui.Element, len(items))
	t.icons = make([]ui.Element, len(items))
	t.labels = make([]ui.Element, len(items))

	track.Children(func() {
		for i, item := range items {
			seg := parts.Segment(i)
			isSel := i == selectedIdx
			fg := tok.TextSecondary
			fw := 500
			if isSel {
				fg = tok.TextPrimary
				fw = 600
			} else if seg.Hovered() {
				fg = tok.TextPrimary
			}

			var ic, lbl ui.Element
			seg.Center().
				Gap(6).
				PaddingX(12).
				Radius(tok.Radius.Control).
				Cursor(ui.CursorPointer).
				FocusRing(true).
				FocusRingColor(tok.FocusRing).
				FocusRingOffset(0).
				Children(func() {
					if item.Icon != nil {
						ic = ui.Icon(c, item.Icon).Shrink(0).TextColor(fg)
					}
					lbl = ui.Text(c, item.Label).
						SingleLine().
						FontWeight(fw).
						TextColor(fg)
				})

			t.segments[i] = seg
			t.icons[i] = ic
			t.labels[i] = lbl
		}
	})

	// Capture previous-frame laid-out segment coordinates relative to track.
	tb := track.Bounds()
	var targetX, targetW float32
	if st != nil && tb.W > 0 && selectedIdx >= 0 && selectedIdx < len(t.segments) {
		for i, seg := range t.segments {
			sb := seg.Bounds()
			if sb.W > 0 {
				st.spans[i] = tabSpan{x: sb.X - tb.X, w: sb.W}
			}
		}
		if sp := st.spans[selectedIdx]; sp.w > 0 {
			targetX = sp.x
			targetW = sp.w
		}
	}

	var indX, indW float32
	if targetW > 0 {
		if st != nil && !st.initialized {
			indX = track.Jump("indX", targetX)
			indW = track.Jump("indW", targetW)
			st.initialized = true
		} else {
			indX = track.AnimateTo("indX", targetX, motion.TabSlide)
			indW = track.AnimateTo("indW", targetW, motion.TabSlide)
		}
	}

	n := len(items)
	track.Draw(func(p *ui.Painter, r ui.Rect) {
		if n == 0 {
			return
		}
		x, w := indX, indW
		if w <= 0 {
			// Frame-0 paint fallback before layout bounds exist on next build.
			innerW := r.W - 6 - float32(max(0, n-1))*2
			if innerW <= 0 {
				return
			}
			w = innerW / float32(n)
			x = 3 + float32(selectedIdx)*(w+2)
		}
		pill := ui.Rect{
			X: r.X + x,
			Y: r.Y + 3,
			W: w,
			H: r.H - 6,
		}
		p.Fill(pill, tok.BgSurface, tok.Radius.Control)
		p.Stroke(pill, tok.BorderSubtle, tok.Radius.Control, 1)
	})

	t.sync()
	return t
}

func (t *TabsEl) sync() {
	h := controlHeight(t.tok, t.size)
	fs := controlFontSize(t.tok, t.size)
	iconDim := float32(14)
	if t.size == SizeSM {
		iconDim = 13
	} else if t.size == SizeLG {
		iconDim = 15
	}
	t.track.Height(h)
	for _, ic := range t.icons {
		if ic != (ui.Element{}) {
			ic.Size(iconDim, iconDim)
		}
	}
	for _, lbl := range t.labels {
		if lbl != (ui.Element{}) {
			lbl.FontSize(fs)
		}
	}
	if t.full {
		t.track.FillEqually()
	}
}

// Size sets the height and typography preset of the segmented tabs.
func (t *TabsEl) Size(s ControlSize) *TabsEl {
	t.size = s
	t.sync()
	return t
}

// FullWidth stretches the tab track across its parent and shares width equally.
func (t *TabsEl) FullWidth() *TabsEl {
	t.full = true
	t.sync()
	return t
}

// Changed reports whether the active tab index changed on the current frame.
func (t *TabsEl) Changed() bool {
	return t.track.Changed()
}

// Element returns the underlying track ui.Element.
func (t *TabsEl) Element() ui.Element {
	return t.track
}
