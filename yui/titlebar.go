package yui

import (
	"reflect"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

func isNilWindow(win WindowController) bool {
	if win == nil {
		return true
	}
	v := reflect.ValueOf(win)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// WindowController abstracts native window caption actions so TitleBar works
// seamlessly with *mygo.Window in desktop apps and mock controllers in tests.
type WindowController interface {
	Minimize()
	ToggleMaximize()
	IsMaximized() bool
	Close()
}

func paintWindowMinimize(p *ui.Painter, r ui.Rect, col ui.Color) {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	p.Fill(ui.Rect{X: cx - 5, Y: cy - 0.6, W: 10, H: 1.2}, col, 0.6)
}

func paintWindowMaximize(p *ui.Painter, r ui.Rect, maximized bool, col ui.Color) {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	if !maximized {
		p.Stroke(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, col, 1.5, 1.2)
		return
	}
	p.Stroke(ui.Rect{X: cx - 4.5, Y: cy - 2.5, W: 7.5, H: 7.5}, col, 1.2, 1.2)
	var back ui.Path
	back.MoveTo(cx-2.5, cy-2.5).
		LineTo(cx-2.5, cy-4.5).
		LineTo(cx+4.5, cy-4.5).
		LineTo(cx+4.5, cy+2.5).
		LineTo(cx+3.0, cy+2.5)
	p.StrokePath(&back, 1.2, col)
}

func paintWindowClose(p *ui.Painter, r ui.Rect, col ui.Color) {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	var d1, d2 ui.Path
	d1.MoveTo(cx-4.5, cy-4.5).LineTo(cx+4.5, cy+4.5)
	d2.MoveTo(cx+4.5, cy-4.5).LineTo(cx-4.5, cy+4.5)
	p.StrokePath(&d1, 1.3, col)
	p.StrokePath(&d2, 1.3, col)
}

// TitleBarEl is a draggable custom window title bar with native snap-layout
// maximize support and theme-aware active/inactive states.
type TitleBarEl struct {
	root         ui.Element
	leadRow      ui.Element
	iconSlot     ui.Element
	trailingSlot ui.Element
	minBtn       ui.Element
	maxBtn       ui.Element
	closeBtn     ui.Element
	tok          theme.Tokens
	height       float32
	leftInset    float32
	rightInset   float32
	bg           ui.Color
	hasBg        bool
	borderBottom bool
	hasIcon      bool
	hasTrailing  bool
	active       bool
}

// TitleBar creates a custom draggable title bar styled from the active theme.
// Pass "" for subtitle to omit it.
func TitleBar(c *ui.Context, title, subtitle string, win WindowController) *TitleBarEl {
	tok := theme.Current(c)
	tb := c.TitleBar()

	h := float32(36)
	if tb.Height > h {
		h = tb.Height
	}
	leftInset := float32(14)
	if tb.Left > 0 && tb.Left+10 > leftInset {
		leftInset = tb.Left + 10
	}
	rightInset := tb.Right
	active := c.WindowActive()

	root := ui.Row(c).
		FillWidth().
		Shrink(0).
		DragWindow().
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween)

	var leadRow, iconSlot, trailingSlot, minBtn, maxBtn, closeBtn ui.Element

	root.Children(func() {
		leadRow = ui.Row(c).AlignItems(ui.Center).Shrink(0)
		leadRow.Children(func() {
			iconSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)

			ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0).Children(func() {
				titleCol := tok.TextPrimary
				if !active {
					titleCol = tok.TextSecondary
				}
				ui.Text(c, title).
					SingleLine().
					FontSize(12.5).
					FontWeight(600).
					TextColor(titleCol)

				if subtitle != "" {
					subCol := tok.TextSecondary
					if !active {
						subCol = tok.TextDisabled
					}
					ui.Text(c, "·").
						SingleLine().
						FontSize(12).
						TextColor(tok.TextDisabled)
					ui.Text(c, subtitle).
						SingleLine().
						FontSize(12).
						TextColor(subCol)
				}
			})
		})

		ui.Box(c).Grow(1)

		trailingSlot = ui.Row(c).AlignItems(ui.Center).Gap(6).Shrink(0)

		if tb.Right == 0 && !isNilWindow(win) {
			idleGlyph := tok.TextSecondary
			if !active {
				idleGlyph = tok.TextDisabled
			}

			ui.Row(c).Shrink(0).AlignItems(ui.Center).Children(func() {
				minBtn = ui.ButtonBase(c).
					Width(46).
					Center().
					Label("Minimize").
					Transition(motion.ColorTransition())
				minBg, minFg := ui.Transparent, idleGlyph
				if minBtn.Pressed() {
					minBg, minFg = tok.BgPressed, tok.TextPrimary
				} else if minBtn.Hovered() {
					minBg, minFg = tok.BgHover, tok.TextPrimary
				}
				minBtn.Background(minBg).Draw(func(p *ui.Painter, r ui.Rect) {
					paintWindowMinimize(p, r, minFg)
				})
				if minBtn.Clicked() {
					win.Minimize()
				}

				maximized := win.IsMaximized()
				maxLabel := "Maximize"
				if maximized {
					maxLabel = "Restore"
				}
				maxBtn = ui.ButtonBase(c).
					Width(46).
					Center().
					MaximizeButton().
					Label(maxLabel).
					Transition(motion.ColorTransition())
				maxBg, maxFg := ui.Transparent, idleGlyph
				if maxBtn.Pressed() {
					maxBg, maxFg = tok.BgPressed, tok.TextPrimary
				} else if maxBtn.Hovered() {
					maxBg, maxFg = tok.BgHover, tok.TextPrimary
				}
				maxBtn.Background(maxBg).Draw(func(p *ui.Painter, r ui.Rect) {
					paintWindowMaximize(p, r, maximized, maxFg)
				})
				if maxBtn.Clicked() {
					win.ToggleMaximize()
				}

				closeBtn = ui.ButtonBase(c).
					Width(46).
					Center().
					Label("Close").
					Transition(motion.ColorTransition())
				closeBg, closeFg := ui.Transparent, idleGlyph
				if closeBtn.Pressed() {
					closeBg, closeFg = ui.Hex("#A42619"), ui.Hex("#FFFFFF")
				} else if closeBtn.Hovered() {
					closeBg, closeFg = ui.Hex("#C42B1C"), ui.Hex("#FFFFFF")
				}
				closeBtn.Background(closeBg).Draw(func(p *ui.Painter, r ui.Rect) {
					paintWindowClose(p, r, closeFg)
				})
				if closeBtn.Clicked() {
					win.Close()
				}
			})
		}
	})

	t := &TitleBarEl{
		root:         root,
		leadRow:      leadRow,
		iconSlot:     iconSlot,
		trailingSlot: trailingSlot,
		minBtn:       minBtn,
		maxBtn:       maxBtn,
		closeBtn:     closeBtn,
		tok:          tok,
		height:       h,
		leftInset:    leftInset,
		rightInset:   rightInset,
		active:       active,
	}
	t.sync()
	return t
}

func (t *TitleBarEl) sync() {
	tok := t.tok
	bg := tok.BgSurface
	if t.hasBg {
		bg = t.bg
	}

	t.root.
		Height(t.height).
		Padding(0, t.rightInset, 0, t.leftInset).
		Background(bg)

	if t.borderBottom {
		t.root.BorderWidth(0, 0, 1, 0).BorderColor(tok.BorderSubtle)
	} else {
		t.root.BorderWidth(0, 0, 0, 0).BorderColor(ui.Transparent)
	}

	if t.iconSlot != (ui.Element{}) {
		if t.hasIcon {
			opacity := float32(1)
			if !t.active {
				opacity = 0.65
			}
			t.iconSlot.MarginRight(8).Opacity(opacity)
		} else {
			t.iconSlot.MarginRight(0)
		}
	}

	if t.trailingSlot != (ui.Element{}) {
		if t.hasTrailing {
			t.trailingSlot.MarginRight(10)
		} else {
			t.trailingSlot.MarginRight(0)
		}
	}

	for _, btn := range []ui.Element{t.minBtn, t.maxBtn, t.closeBtn} {
		if btn != (ui.Element{}) {
			btn.Height(t.height)
		}
	}
}

// Height sets the title bar height in DIPs.
func (t *TitleBarEl) Height(h float32) *TitleBarEl {
	if h > 0 {
		t.height = h
	}
	t.sync()
	return t
}

// Background overrides the title bar surface background color.
func (t *TitleBarEl) Background(c ui.Color) *TitleBarEl {
	t.bg = c
	t.hasBg = true
	t.sync()
	return t
}

// BorderBottom toggles a 1px bottom hairline border on the title bar.
func (t *TitleBarEl) BorderBottom(show bool) *TitleBarEl {
	t.borderBottom = show
	t.sync()
	return t
}

// Icon renders a custom leading icon before the title. When omitted (or fn is nil),
// no icon slot or spacing is shown.
func (t *TitleBarEl) Icon(fn func()) *TitleBarEl {
	if fn == nil || t.iconSlot == (ui.Element{}) {
		return t
	}
	t.hasIcon = true
	t.iconSlot.Children(fn)
	t.sync()
	return t
}

// Trailing mounts custom toolbar controls on the right side of the title bar
// before the window caption buttons.
func (t *TitleBarEl) Trailing(fn func()) *TitleBarEl {
	if fn == nil || t.trailingSlot == (ui.Element{}) {
		return t
	}
	t.hasTrailing = true
	t.trailingSlot.Children(fn)
	t.sync()
	return t
}

// Element returns the underlying title bar ui.Element.
func (t *TitleBarEl) Element() ui.Element {
	return t.root
}
