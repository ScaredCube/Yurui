package yui

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// PaginationEl is a page navigation bar with sibling collapsing, a spring-gliding
// active pill, directional digit roll, and compact mode.
type PaginationEl struct {
	el         ui.Element
	size       *ui.Signal[ControlSize]
	siblings   *ui.Signal[int]
	boundaries *ui.Signal[int]
	compact    *ui.Signal[bool]
	disabledFn *ui.Signal[func() bool]
	disabled   *ui.Memo[bool]
	onChange   func(int)
}

type pageToken struct {
	page     int // > 0 for real page, 0 for ellipsis
	ellipsis bool
}

func intGetter(v any) func() int {
	switch x := v.(type) {
	case int:
		return func() int { return x }
	case func() int:
		if x == nil {
			return func() int { return 0 }
		}
		return x
	case interface{ Get() int }:
		if isNilAny(x) {
			return func() int { return 0 }
		}
		return x.Get
	default:
		return func() int { return 0 }
	}
}

// computePageTokens always returns a fixed slot count (boundaries*2 + siblings*2 + 3)
// whenever total exceeds that window, so slot positions stay rock-steady when paging.
func computePageTokens(current, total, siblings, boundaries int) []pageToken {
	if total <= 0 {
		return nil
	}
	if siblings < 0 {
		siblings = 0
	}
	if boundaries < 1 {
		boundaries = 1
	}
	if current < 1 {
		current = 1
	} else if current > total {
		current = total
	}

	windowCount := boundaries*2 + siblings*2 + 3
	if total <= windowCount {
		out := make([]pageToken, total)
		for i := 1; i <= total; i++ {
			out[i-1] = pageToken{page: i}
		}
		return out
	}

	leftSibling := max(current-siblings, boundaries+1)
	rightSibling := min(current+siblings, total-boundaries)

	showLeftDots := leftSibling > boundaries+2
	showRightDots := rightSibling < total-boundaries-1

	out := make([]pageToken, 0, windowCount)
	if !showLeftDots && showRightDots {
		// Near start: 1, 2, ..., (boundaries + siblings*2 + 2), ..., total
		leftCount := boundaries + siblings*2 + 2
		for i := 1; i <= leftCount; i++ {
			out = append(out, pageToken{page: i})
		}
		out = append(out, pageToken{ellipsis: true})
		for i := total - boundaries + 1; i <= total; i++ {
			out = append(out, pageToken{page: i})
		}
		return out
	}

	if showLeftDots && !showRightDots {
		// Near end: 1, ..., (total - (boundaries + siblings*2 + 1))..total
		for i := 1; i <= boundaries; i++ {
			out = append(out, pageToken{page: i})
		}
		out = append(out, pageToken{ellipsis: true})
		rightStart := total - (boundaries + siblings*2 + 1)
		for i := rightStart; i <= total; i++ {
			out = append(out, pageToken{page: i})
		}
		return out
	}

	// Centered window: boundaries + dots + (2*siblings+1) + dots + boundaries
	for i := 1; i <= boundaries; i++ {
		out = append(out, pageToken{page: i})
	}
	out = append(out, pageToken{ellipsis: true})
	for i := leftSibling; i <= rightSibling; i++ {
		out = append(out, pageToken{page: i})
	}
	out = append(out, pageToken{ellipsis: true})
	for i := total - boundaries + 1; i <= total; i++ {
		out = append(out, pageToken{page: i})
	}
	return out
}

func paginationMetrics(sz ControlSize) (dim, slotW, fs, iconDim float32) {
	switch sz {
	case SizeSM:
		return 26, 28, 12, 13
	case SizeLG:
		return 36, 38, 14, 16
	default:
		return 30, 32, 13, 14
	}
}

// paintHorizontalSlideText draws a centered horizontal slide transition between
// prev and next when slideT is in [0, 1). dir > 0 (next page) slides prev out
// to the left and next in from the right; dir < 0 reverses the direction.
func paintHorizontalSlideText(p *ui.Painter, r ui.Rect, prev, next string, dir, slideT float32, st s.Attr, col s.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if slideT >= 1 || prev == "" || prev == next {
		l := p.ShapeText(next, st, 0)
		x := r.X + (r.W-l.Width)/2
		y := r.Y + (r.H-l.Height)/2
		p.Text(l, x, y, col)
		return
	}
	e := ui.EaseOut(slideT)
	const travel = float32(14)
	p.Clip(r, 0, func() {
		prevL := p.ShapeText(prev, st, 0)
		px := r.X + (r.W-prevL.Width)/2 - dir*travel*e
		py := r.Y + (r.H-prevL.Height)/2
		p.Text(prevL, px, py, col.Alpha(1-e))

		nextL := p.ShapeText(next, st, 0)
		nx := r.X + (r.W-nextL.Width)/2 + dir*travel*(1-e)
		ny := r.Y + (r.H-nextL.Height)/2
		p.Text(nextL, nx, ny, col.Alpha(e))
	})
}

// paintCompactPageRoll draws compact pagination copy (e.g. "12 / 18") with a
// NumberInput-style per-digit vertical odometer roll applied ONLY to the
// changed digits of the current page number, leaving unchanged digits and
// the "/ total" suffix completely stationary.
func paintCompactPageRoll(p *ui.Painter, r ui.Rect, full, prevPage, nextPage string, dir, rollT float32, st s.Attr, col s.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	fullL := p.ShapeText(full, st, 0)
	startX := r.X + (r.W-fullL.Width)/2
	baseY := r.Y + (r.H-fullL.Height)/2

	if rollT >= 1 || prevPage == "" || prevPage == nextPage {
		p.Text(fullL, startX, baseY, col)
		return
	}

	prefix, suffix, ok := strings.Cut(full, nextPage)
	if !ok {
		p.Text(fullL, startX, baseY, col)
		return
	}

	e := ui.EaseOut(rollT)
	const offset = float32(8)

	xCursor := startX
	if prefix != "" {
		preL := p.ShapeText(prefix, st, 0)
		p.Text(preL, xCursor, baseY, col)
		xCursor += preL.Width
	}

	nextNumL := p.ShapeText(nextPage, st, 0)
	prevRunes := []rune(prevPage)
	nextRunes := []rune(nextPage)

	if len(prevRunes) == len(nextRunes) && len(nextRunes) > 0 {
		for i := range nextRunes {
			colX := xCursor
			if i > 0 {
				colX += p.ShapeText(string(nextRunes[:i]), st, 0).Width
			}
			nGl := p.ShapeText(string(nextRunes[i]), st, 0)
			if prevRunes[i] == nextRunes[i] {
				p.Text(nGl, colX, baseY, col)
				continue
			}
			pGl := p.ShapeText(string(prevRunes[i]), st, 0)
			colW := max(pGl.Width, nGl.Width)
			slot := ui.Rect{X: colX - 0.5, Y: r.Y + 1, W: colW + 1, H: max(r.H-2, 0)}
			p.Clip(slot, 0, func() {
				p.Text(pGl, colX, baseY-dir*offset*e, col.Alpha(1-e))
				p.Text(nGl, colX, baseY+dir*offset*(1-e), col.Alpha(e))
			})
		}
	} else {
		prevNumL := p.ShapeText(prevPage, st, 0)
		slotW := max(prevNumL.Width, nextNumL.Width)
		slot := ui.Rect{X: xCursor - 0.5, Y: r.Y + 1, W: slotW + 1, H: max(r.H-2, 0)}
		p.Clip(slot, 0, func() {
			p.Text(prevNumL, xCursor+(nextNumL.Width-prevNumL.Width)/2, baseY-dir*offset*e, col.Alpha(1-e))
			p.Text(nextNumL, xCursor, baseY+dir*offset*(1-e), col.Alpha(e))
		})
	}
	xCursor += nextNumL.Width

	if suffix != "" {
		sufL := p.ShapeText(suffix, st, 0)
		p.Text(sufL, xCursor, baseY, col)
	}
}

// Pagination creates a 1-indexed page switcher bound to page (1..totalPages).
// totalPages accepts int, func() int, or ui.Reader[int].
func Pagination(page *ui.Signal[int], totalPages any) *PaginationEl {
	getTotal := intGetter(totalPages)
	tokSig := theme.Signal()
	locSig := LocaleSignal()

	pg := &PaginationEl{
		size:       ui.NewSignal(SizeMD).OwnedWrite(),
		siblings:   ui.NewSignal(1).OwnedWrite(),
		boundaries: ui.NewSignal(1).OwnedWrite(),
		compact:    ui.NewSignal(false).OwnedWrite(),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
	}
	pg.disabled = ui.NewMemo(func() bool { return pg.disabledFn.Get()() })

	clampedTotal := ui.NewMemo(func() int {
		t := getTotal()
		if t < 1 {
			return 1
		}
		return t
	})
	clampedPage := ui.NewMemo(func() int {
		p := 1
		if page != nil {
			p = page.Get()
		}
		t := clampedTotal.Get()
		if p < 1 {
			return 1
		}
		if p > t {
			return t
		}
		return p
	})

	lastDir := float32(1)
	prevPageVal := clampedPage.Peek()
	ui.Watch(clampedPage.Get, func(next, prev int) {
		if next > prev {
			lastDir = 1
		} else if next < prev {
			lastDir = -1
		}
		prevPageVal = prev
	})
	_ = prevPageVal

	goTo := func(next int) {
		if pg.disabled.Peek() {
			return
		}
		t := clampedTotal.Peek()
		if next < 1 {
			next = 1
		} else if next > t {
			next = t
		}
		cur := clampedPage.Peek()
		if next == cur && (page == nil || page.Peek() == next) {
			return
		}
		if next > cur {
			lastDir = 1
		} else {
			lastDir = -1
		}
		if page != nil {
			page.Set(next)
		}
		if pg.onChange != nil {
			pg.onChange(next)
		}
	}

	tokens := ui.NewMemoFunc(func() []pageToken {
		return computePageTokens(clampedPage.Get(), clampedTotal.Get(), pg.siblings.Get(), pg.boundaries.Get())
	}, nil)

	slotCount := ui.NewMemo(func() int {
		return len(tokens.Get())
	})

	makeNavBtn := func(labelFn func() string, icon *ui.SVG, isDis func() bool, step int) {
		ui.ButtonBase().
			Label(labelFn).
			FocusRing(true).
			FocusRingOffset(1).
			Disabled(isDis).
			Style(
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(1),
				motion.ColorTransition(),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					dim, _, _, _ := paginationMetrics(pg.size.Get())
					dis := isDis()
					bg := tok.BgSurface
					fg := tok.TextSecondary
					cur := s.CursorPointer
					hoverBg := tok.BgHover
					hoverFg := tok.TextPrimary
					if dis {
						bg = tok.BgMuted
						fg = tok.TextDisabled
						cur = s.CursorDefault
						hoverBg = bg
						hoverFg = fg
					}
					return s.Of(
						s.Width(dim),
						s.Height(dim),
						s.Radius(tok.Radius.Control),
						s.Background(bg),
						s.BorderColor(tok.BorderSubtle),
						s.TextColor(fg),
						s.Cursor(cur),
						s.Hover(s.Background(hoverBg), s.TextColor(hoverFg)),
						s.Pressed(s.Background(tok.BgPressed)),
					)
				}),
			).
			OnClick(func() {
				goTo(clampedPage.Peek() + step)
			}).
			Children(func() {
				ui.Icon(icon).Style(s.Dynamic(func() s.Attr {
					_, _, _, idim := paginationMetrics(pg.size.Get())
					return s.Of(s.Width(idim), s.Height(idim))
				}))
			})
	}

	pg.el = ui.Row().
		Role(ui.RoleNavigation).
		Label(func() string { return locSig.Get().Pagination }).
		Style(
			s.Align(s.Center),
			s.Gap(4),
			s.NoShrink(true),
		).
		Children(func() {
			makeNavBtn(
				func() string { return locSig.Get().PreviousPage },
				IconChevronLeft(),
				func() bool { return pg.disabled.Get() || clampedPage.Get() <= 1 },
				-1,
			)

			// Compact "7 / 18" readout with per-digit odometer roll on the page number only.
			ui.Show(func() bool { return pg.compact.Get() }, func() {
				var cPrevPage, cNextPage, cFull string
				var cStart time.Time
				var cDir float32 = 1
				var cRolling bool
				cNextPage = strconv.Itoa(clampedPage.Peek())
				cFull = locSig.Peek().FormatPageOf(clampedPage.Peek(), clampedTotal.Peek())

				compactBox := ui.Box().Style(
					s.NoShrink(true),
					s.MinWidth(60),
					s.PaddingX(8),
					s.Dynamic(func() s.Attr {
						dim, _, _, _ := paginationMetrics(pg.size.Get())
						return s.Height(dim)
					}),
				).Draw(func(p *ui.Painter, r ui.Rect) {
					tok := tokSig.Peek()
					_, _, fs, _ := paginationMetrics(pg.size.Peek())
					fg := tok.TextPrimary
					if pg.disabled.Peek() {
						fg = tok.TextDisabled
					}
					st := s.Of(s.FontSize(fs), s.FontWeight(500), s.Font(tok.MonoFont()))
					if cRolling {
						now := p.Now()
						if cStart.IsZero() {
							cStart = now
						}
						t := float32(now.Sub(cStart).Seconds() / 0.16)
						if t >= 1 {
							cRolling = false
							t = 1
						} else {
							p.AnimationFrame()
						}
						paintCompactPageRoll(p, r, cFull, cPrevPage, cNextPage, cDir, t, st, fg)
						return
					}
					paintCompactPageRoll(p, r, cFull, "", cNextPage, 1, 1, st, fg)
				})

				ui.Effect(func() {
					tokSig.Get()
					pg.size.Get()
					pg.disabled.Get()
					curP := clampedPage.Get()
					curT := clampedTotal.Get()
					cFull = locSig.Get().FormatPageOf(curP, curT)
					nextP := strconv.Itoa(curP)
					if nextP != cNextPage {
						cPrevPage = cNextPage
						cNextPage = nextP
						cDir = lastDir
						cStart = time.Time{}
						cRolling = true
					}
					compactBox.Repaint()
				})
			})

			// Full page strip with stable slots, gliding spring pill, and smooth digit roll.
			ui.Show(func() bool { return !pg.compact.Get() }, func() {
				ui.DynamicOn(slotCount.Get, func(n int) {
					if n <= 0 {
						return
					}
					slots := make([]ui.Element, n)
					indX := ui.NewAnimated(0, motion.TabSlide)
					indW := ui.NewAnimated(0, motion.TabSlide)
					indInit := false

					strip := ui.Row().Style(
						s.Align(s.Center),
						s.Gap(4),
						s.NoShrink(true),
					)

					strip.Children(func() {
						for i := 0; i < n; i++ {
							slotIdx := i
							slotTok := ui.NewMemo(func() pageToken {
								list := tokens.Get()
								if slotIdx < len(list) {
									return list[slotIdx]
								}
								return pageToken{}
							})
							isEllipsis := ui.NewMemo(func() bool { return slotTok.Get().ellipsis })
							isCurrent := ui.NewMemo(func() bool {
								t := slotTok.Get()
								return !t.ellipsis && t.page == clampedPage.Get()
							})
							isBtnDis := ui.NewMemo(func() bool {
								return pg.disabled.Get() || isEllipsis.Get()
							})

							var rollPrev, rollNext string
							var rollStart time.Time
							var rollDir float32 = 1
							var rolling bool
							initTok := slotTok.Peek()
							if initTok.ellipsis {
								rollNext = "…"
							} else if initTok.page > 0 {
								rollNext = strconv.Itoa(initTok.page)
							}

							btn := ui.ButtonBase().
								Label(func() string {
									t := slotTok.Get()
									if t.ellipsis || t.page <= 0 {
										return ""
									}
									return locSig.Get().FormatPage(t.page)
								}).
								FocusRing(true).
								FocusRingOffset(1).
								Disabled(isBtnDis).
								OnClick(func() {
									t := slotTok.Peek()
									if !t.ellipsis && t.page > 0 {
										goTo(t.page)
									}
								}).
								Style(
									s.NoShrink(true),
									s.Align(s.Center),
									s.Justify(s.Center),
									s.BorderWidth(1),
									s.BorderColor(s.Transparent),
									motion.ColorTransition(),
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										dim, slotW, _, _ := paginationMetrics(pg.size.Get())
										dis := pg.disabled.Get()
										ell := isEllipsis.Get()
										cur := isCurrent.Get()

										cursor := s.CursorPointer
										hoverBg := tok.BgHover
										pressBg := tok.BgPressed
										if dis || ell || cur {
											cursor = s.CursorDefault
											hoverBg = s.Transparent
											pressBg = s.Transparent
										}
										return s.Of(
											s.Width(slotW),
											s.Height(dim),
											s.Radius(tok.Radius.Control),
											s.Background(s.Transparent),
											s.Cursor(cursor),
											s.Hover(s.Background(hoverBg)),
											s.Pressed(s.Background(pressBg)),
										)
									}),
								).
								Draw(func(p *ui.Painter, r ui.Rect) {
									tok := tokSig.Peek()
									_, _, fs, _ := paginationMetrics(pg.size.Peek())
									dis := pg.disabled.Peek()
									cur := isCurrent.Peek()
									ell := isEllipsis.Peek()

									fg := tok.TextSecondary
									fw := 500
									if cur {
										fg = tok.AccentText
										fw = 600
										if dis {
											fg = tok.TextDisabled
										}
									} else if dis {
										fg = tok.TextDisabled
									} else if ell {
										fg = tok.TextSecondary
									}
									st := s.Of(s.FontSize(fs), s.FontWeight(fw), s.Font(tok.MonoFont()))

									if rolling {
										now := p.Now()
										if rollStart.IsZero() {
											rollStart = now
										}
										t := float32(now.Sub(rollStart).Seconds() / 0.18)
										if t >= 1 {
											rolling = false
											t = 1
										} else {
											p.AnimationFrame()
										}
										paintHorizontalSlideText(p, r, rollPrev, rollNext, rollDir, t, st, fg)
										return
									}
									paintHorizontalSlideText(p, r, "", rollNext, 1, 1, st, fg)
								})

							ui.Effect(func() {
								tokSig.Get()
								pg.size.Get()
								pg.disabled.Get()
								isCurrent.Get()
								t := slotTok.Get()
								nextTxt := "…"
								if !t.ellipsis && t.page > 0 {
									nextTxt = strconv.Itoa(t.page)
								}
								if nextTxt != rollNext {
									rollPrev = rollNext
									rollNext = nextTxt
									rollDir = lastDir
									rollStart = time.Time{}
									rolling = true
								}
								btn.Repaint()
							})

							slots[slotIdx] = btn
						}
					})

					// Draw spring-gliding active pill behind the stable slot row.
					strip.Draw(func(p *ui.Painter, r ui.Rect) {
						tok := tokSig.Peek()
						list := tokens.Peek()
						curPage := clampedPage.Peek()
						activeSlot := -1
						for i, t := range list {
							if !t.ellipsis && t.page == curPage {
								activeSlot = i
								break
							}
						}
						if activeSlot < 0 || activeSlot >= len(slots) {
							return
						}

						sb := strip.Bounds()
						ab := slots[activeSlot].Bounds()
						if sb.W > 0 && ab.W > 0 {
							targetX := ab.X - sb.X
							targetW := ab.W
							if !indInit {
								indX.Jump(targetX)
								indW.Jump(targetW)
								indInit = true
							} else if targetX != indX.Target() || targetW != indW.Target() {
								indX.Animate(targetX, motion.TabSlide)
								indW.Animate(targetW, motion.TabSlide)
							}
						}

						x, w := indX.Peek(), indW.Peek()
						if w <= 0 {
							_, slotW, _, _ := paginationMetrics(pg.size.Peek())
							w = slotW
							x = float32(activeSlot) * (slotW + 4)
						}
						bg := tok.Accent
						if pg.disabled.Peek() {
							bg = tok.InactiveAccent
						}
						p.Fill(ui.Rect{X: r.X + x, Y: r.Y, W: w, H: r.H}, bg, tok.Radius.Control)
					})

					ui.Effect(func() {
						tokSig.Get()
						pg.size.Get()
						pg.disabled.Get()
						clampedPage.Get()
						tokens.Get()
						strip.Size().Get()
						indX.Get()
						indW.Get()
						strip.Repaint()
					})
				})
			})

			makeNavBtn(
				func() string { return locSig.Get().NextPage },
				IconChevronRight(),
				func() bool { return pg.disabled.Get() || clampedPage.Get() >= clampedTotal.Get() },
				1,
			)
		})

	return pg
}

// Size sets the button height preset (SizeSM, SizeMD, SizeLG).
func (p *PaginationEl) Size(sz ControlSize) *PaginationEl {
	p.size.Set(sz)
	return p
}

// Siblings sets how many pages appear on each side of the current page (default 1).
func (p *PaginationEl) Siblings(n int) *PaginationEl {
	if n < 0 {
		n = 0
	}
	p.siblings.Set(n)
	return p
}

// Boundaries sets how many pages remain pinned at the start and end (default 1).
func (p *PaginationEl) Boundaries(n int) *PaginationEl {
	if n < 1 {
		n = 1
	}
	p.boundaries.Set(n)
	return p
}

// Compact toggles the compact "current / total" counter layout.
func (p *PaginationEl) Compact(on bool) *PaginationEl {
	p.compact.Set(on)
	return p
}

// Disabled disables all pagination controls.
func (p *PaginationEl) Disabled(d any) *PaginationEl {
	p.disabledFn.Set(anyBoolGetter(d))
	return p
}

// OnChange registers a callback invoked when the user navigates to a new page.
func (p *PaginationEl) OnChange(fn func(page int)) *PaginationEl {
	p.onChange = fn
	return p
}

// Element returns the underlying ui.Element.
func (p *PaginationEl) Element() ui.Element {
	return p.el
}
