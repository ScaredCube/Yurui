package yui

import (
	"reflect"

	s "github.com/egoist/mygo/style"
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

func paintWindowMinimize(p *ui.Painter, r ui.Rect, col s.Color) {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	p.Fill(ui.Rect{X: cx - 5, Y: cy - 0.6, W: 10, H: 1.2}, col, 0.6)
}

func paintWindowMaximize(p *ui.Painter, r ui.Rect, maximized bool, col s.Color) {
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	if !maximized {
		p.Border(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, col, 1.2, 1.5)
		return
	}
	p.Border(ui.Rect{X: cx - 4.5, Y: cy - 2.5, W: 7.5, H: 7.5}, col, 1.2, 1.2)
	var back ui.Path
	back.MoveTo(cx-2.5, cy-2.5).
		LineTo(cx-2.5, cy-4.5).
		LineTo(cx+4.5, cy-4.5).
		LineTo(cx+4.5, cy+2.5).
		LineTo(cx+3.0, cy+2.5)
	p.StrokePath(&back, 1.2, col)
}

func paintWindowClose(p *ui.Painter, r ui.Rect, col s.Color) {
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
	iconSlot     ui.Element
	trailingSlot ui.Element
	height       *ui.Signal[float32]
	bg           *ui.Signal[s.Color]
	hasBg        *ui.Signal[bool]
	borderBottom *ui.Signal[bool]
	hasIcon      *ui.Signal[bool]
	hasTrailing  *ui.Signal[bool]
	maxOverride  *ui.Signal[func() bool]
	hasMaxOver   *ui.Signal[bool]
}

// TitleBar creates a custom draggable title bar styled from the active theme.
// Pass "" for subtitle to omit it.
func TitleBar[T, S ui.StringValue](title T, subtitle S, win WindowController) *TitleBarEl {
	c := ui.Current()
	var tbReader ui.Reader[ui.TitleBar]
	var activeReader ui.Reader[bool]
	if c != nil {
		tbReader = c.TitleBar()
		activeReader = c.WindowActive()
	} else {
		tbReader = ui.NewSignal(ui.TitleBar{})
		activeReader = ui.NewSignal(true)
	}

	t := &TitleBarEl{
		height:       ui.NewSignal(float32(0)).OwnedWrite(),
		bg:           ui.NewSignal(s.Color{}).OwnedWrite(),
		hasBg:        ui.NewSignal(false).OwnedWrite(),
		borderBottom: ui.NewSignal(false).OwnedWrite(),
		hasIcon:      ui.NewSignal(false).OwnedWrite(),
		hasTrailing:  ui.NewSignal(false).OwnedWrite(),
		maxOverride:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		hasMaxOver:   ui.NewSignal(false).OwnedWrite(),
	}
	tokSig := theme.Signal()

	barHeight := ui.NewMemo(func() float32 {
		h := float32(36)
		if override := t.height.Get(); override > 0 {
			h = override
		} else if tb := tbReader.Get(); tb.Height > h {
			h = tb.Height
		}
		return h
	})
	leftInset := ui.NewMemo(func() float32 {
		left := float32(14)
		if tb := tbReader.Get(); tb.Left > 0 && tb.Left+10 > left {
			left = tb.Left + 10
		}
		return left
	})
	rightInset := ui.NewMemo(func() float32 {
		return tbReader.Get().Right
	})

	isMaximized := ui.NewMemo(func() bool {
		if t.hasMaxOver.Get() {
			return t.maxOverride.Get()()
		}
		return !isNilWindow(win) && win.IsMaximized()
	})

	getSubtitle := stringGetter(subtitle)

	t.root = ui.Row().
		DragWindow().
		Style(
			s.Width(s.Fill),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				bg := tok.BgSurface
				if t.hasBg.Get() {
					bg = t.bg.Get()
				}
				bw := float32(0)
				bc := s.Transparent
				if t.borderBottom.Get() {
					bw = 1
					bc = tok.BorderSubtle
				}
				return s.Of(
					s.Height(barHeight.Get()),
					s.Padding(0, rightInset.Get(), 0, leftInset.Get()),
					s.Background(bg),
					s.BorderWidth(0, 0, bw, 0),
					s.BorderColor(bc),
				)
			}),
		).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() {
				t.iconSlot = ui.Row().Style(
					s.Align(s.Center),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						if !t.hasIcon.Get() {
							return s.MarginRight(0)
						}
						op := float32(1)
						if !activeReader.Get() {
							op = 0.65
						}
						return s.Of(s.MarginRight(8), s.Opacity(op))
					}),
				)

				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
					ui.Text(title).Style(
						s.SingleLine(true),
						s.FontSize(12.5),
						s.FontWeight(600),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							col := tok.TextPrimary
							if !activeReader.Get() {
								col = tok.TextSecondary
							}
							return s.Of(s.TextColor(col), displayFontAttr(tok))
						}),
					)

					ui.Show(func() bool { return getSubtitle() != "" }, func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
							ui.Text("·").Style(
								s.SingleLine(true),
								s.FontSize(12),
								s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextDisabled) }),
							)
							ui.Text(getSubtitle).Style(
								s.SingleLine(true),
								s.FontSize(12),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									col := tok.TextSecondary
									if !activeReader.Get() {
										col = tok.TextDisabled
									}
									return s.TextColor(col)
								}),
							)
						})
					})
				})
			})

			ui.Box().Style(s.Grow(1))

			t.trailingSlot = ui.Row().Style(
				s.Align(s.Center),
				s.Gap(6),
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					if t.hasTrailing.Get() {
						return s.MarginRight(10)
					}
					return s.MarginRight(0)
				}),
			)

			ui.Show(func() bool { return rightInset.Get() == 0 && !isNilWindow(win) }, func() {
				captionGlyph := func(p *ui.Painter, tok theme.Tokens) s.Color {
					if p.Pressed() || p.Hovered() {
						return tok.TextPrimary
					}
					if !activeReader.Peek() {
						return tok.TextDisabled
					}
					return tok.TextSecondary
				}

				locSig := LocaleSignal()
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(func() {
					minBtn := ui.ButtonBase().
						Label(func() string { return locSig.Get().Minimize }).
						Style(
							s.Width(46),
							motion.ColorTransition(),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(
									s.Height(barHeight.Get()),
									s.Background(s.Transparent),
									s.Hover(s.Background(tok.BgHover)),
									s.Pressed(s.Background(tok.BgPressed)),
								)
							}),
						).
						OnClick(win.Minimize).
						Draw(func(p *ui.Painter, r ui.Rect) {
							paintWindowMinimize(p, r, captionGlyph(p, tokSig.Peek()))
						})

					var lastMax bool
					maxBtn := ui.ButtonBase().
						MaximizeButton().
						Label(func() string {
							if isMaximized.Get() {
								return locSig.Get().Restore
							}
							return locSig.Get().Maximize
						}).
						Style(
							s.Width(46),
							motion.ColorTransition(),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(
									s.Height(barHeight.Get()),
									s.Background(s.Transparent),
									s.Hover(s.Background(tok.BgHover)),
									s.Pressed(s.Background(tok.BgPressed)),
								)
							}),
						).
						OnClick(win.ToggleMaximize).
						Draw(func(p *ui.Painter, r ui.Rect) {
							paintWindowMaximize(p, r, lastMax, captionGlyph(p, tokSig.Peek()))
						})

					closeBtn := ui.ButtonBase().
						Label(func() string { return locSig.Get().Close }).
						Style(
							s.Width(46),
							motion.ColorTransition(),
							s.Dynamic(func() s.Attr {
								return s.Of(
									s.Height(barHeight.Get()),
									s.Background(s.Transparent),
									s.Hover(s.Background(s.Hex("#C42B1C"))),
									s.Pressed(s.Background(s.Hex("#A42619"))),
								)
							}),
						).
						OnClick(win.Close).
						Draw(func(p *ui.Painter, r ui.Rect) {
							tok := tokSig.Peek()
							fg := captionGlyph(p, tok)
							if p.Hovered() || p.Pressed() {
								fg = s.Hex("#FFFFFF")
							}
							paintWindowClose(p, r, fg)
						})

					ui.Effect(func() {
						tokSig.Get()
						activeReader.Get()
						lastMax = isMaximized.Get()
						minBtn.Repaint()
						maxBtn.Repaint()
						closeBtn.Repaint()
					})
				})
			})
		})

	return t
}

// Maximized binds an optional reactive maximized state override (such as a window signal).
// Accepts bool, func() bool, or ui.Reader[bool].
func (t *TitleBarEl) Maximized(v any) *TitleBarEl {
	t.maxOverride.Set(anyBoolGetter(v))
	t.hasMaxOver.Set(true)
	return t
}

// Height sets the title bar height in DIPs.
func (t *TitleBarEl) Height(h float32) *TitleBarEl {
	if h > 0 {
		t.height.Set(h)
	}
	return t
}

// Background overrides the title bar surface background color.
func (t *TitleBarEl) Background(c s.Color) *TitleBarEl {
	t.bg.Set(c)
	t.hasBg.Set(c.IsSet())
	return t
}

// BorderBottom toggles a 1px bottom hairline border on the title bar.
func (t *TitleBarEl) BorderBottom(show bool) *TitleBarEl {
	t.borderBottom.Set(show)
	return t
}

// Icon renders a custom leading icon before the title. When omitted (or fn is nil),
// no icon slot or spacing is shown.
func (t *TitleBarEl) Icon(fn func()) *TitleBarEl {
	if fn == nil || !t.iconSlot.Valid() {
		return t
	}
	t.hasIcon.Set(true)
	t.iconSlot.Children(fn)
	return t
}

// Trailing mounts custom toolbar controls on the right side of the title bar
// before the window caption buttons.
func (t *TitleBarEl) Trailing(fn func()) *TitleBarEl {
	if fn == nil || !t.trailingSlot.Valid() {
		return t
	}
	t.hasTrailing.Set(true)
	t.trailingSlot.Children(fn)
	return t
}

// Element returns the underlying title bar ui.Element.
func (t *TitleBarEl) Element() ui.Element {
	return t.root
}
