package yui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// CalendarMarker places a small semantic indicator dot under a date in Calendar.
type CalendarMarker struct {
	Date time.Time
	Tone Tone
}

// CalendarEl is a Warm & Quiet month-grid date picker with customizable week
// start day, today shortcut, min/max bounds, and event dot markers.
type CalendarEl struct {
	root      ui.Element
	firstDay  *ui.Signal[time.Weekday]
	minDate   *ui.Signal[time.Time]
	maxDate   *ui.Signal[time.Time]
	markersFn *ui.Signal[func() []CalendarMarker]
	width     *ui.Signal[float32]
	bordered  *ui.Signal[bool]
	viewYM    *ui.Signal[int]
	navDir    *ui.Signal[float32]
	date      *ui.Signal[time.Time]
	onChange  func()
}

func anyMarkersGetter(v any) func() []CalendarMarker {
	switch x := v.(type) {
	case []CalendarMarker:
		cp := make([]CalendarMarker, len(x))
		copy(cp, x)
		return func() []CalendarMarker { return cp }
	case func() []CalendarMarker:
		if x == nil {
			return func() []CalendarMarker { return nil }
		}
		return x
	case interface{ Get() []CalendarMarker }:
		if x == nil {
			return func() []CalendarMarker { return nil }
		}
		return x.Get
	default:
		return func() []CalendarMarker { return nil }
	}
}

// Calendar creates a month calendar bound to date (defaults to Sunday start).
func Calendar(date *ui.Signal[time.Time]) *CalendarEl {
	return buildCalendar(date, time.Sunday, time.Time{}, time.Time{}, nil, true)
}

func buildCalendar(
	date *ui.Signal[time.Time],
	defaultFirstDay time.Weekday,
	defaultMinDate time.Time,
	defaultMaxDate time.Time,
	defaultMarkers any,
	bordered bool,
) *CalendarEl {
	c := ui.Current()
	nowFn := func() time.Time {
		if c != nil {
			return c.Now()
		}
		return time.Now()
	}

	cur := nowFn()
	if date != nil && !date.Peek().IsZero() {
		cur = date.Peek()
	}
	initYM := cur.Year()*12 + int(cur.Month()) - 1

	cal := &CalendarEl{
		firstDay:  ui.NewSignal(defaultFirstDay).OwnedWrite(),
		minDate:   ui.NewSignal(defaultMinDate).OwnedWrite(),
		maxDate:   ui.NewSignal(defaultMaxDate).OwnedWrite(),
		markersFn: ui.NewSignalFunc(anyMarkersGetter(defaultMarkers), nil).OwnedWrite(),
		width:     ui.NewSignal(float32(280)).OwnedWrite(),
		bordered:  ui.NewSignal(bordered).OwnedWrite(),
		viewYM:    ui.NewSignal(initYM).OwnedWrite(),
		navDir:    ui.NewSignal(float32(1)).OwnedWrite(),
		date:      date,
	}
	tokSig := theme.Signal()

	lastSel := cur
	if date != nil {
		ui.Watch(date.Get, func(next, _ time.Time) {
			if !next.IsZero() && !sameCalendarDay(lastSel, next) {
				targetYM := next.Year()*12 + int(next.Month()) - 1
				curYM := cal.viewYM.Peek()
				if targetYM > curYM {
					cal.navDir.Set(1)
				} else if targetYM < curYM {
					cal.navDir.Set(-1)
				}
				cal.viewYM.Set(targetYM)
				lastSel = next
			}
		})
	}

	ymYearMonth := func(ym int) (int, time.Month) {
		return ym / 12, time.Month(ym%12 + 1)
	}

	markerMapMemo := ui.NewMemoFunc(func() map[int][]Tone {
		ms := cal.markersFn.Get()()
		out := make(map[int][]Tone, len(ms))
		for _, m := range ms {
			if m.Date.IsZero() {
				continue
			}
			k := dateIntKey(m.Date)
			if len(out[k]) < 3 {
				out[k] = append(out[k], m.Tone)
			}
		}
		return out
	}, nil)

	isDateDisabled := func(d time.Time) bool {
		dk := dateIntKey(d)
		minD := cal.minDate.Get()
		maxD := cal.maxDate.Get()
		if !minD.IsZero() && dk < dateIntKey(minD) {
			return true
		}
		if !maxD.IsZero() && dk > dateIntKey(maxD) {
			return true
		}
		return false
	}

	firePick := func(day time.Time) {
		if date == nil {
			return
		}
		prev := date.Peek()
		next, ok := computePickedDate(prev, day)
		lastSel = next
		yr, mo := day.Year(), day.Month()
		cal.viewYM.Set(yr*12 + int(mo) - 1)
		if ok {
			date.Set(next)
		}
		if cal.onChange != nil {
			cal.onChange()
		}
	}

	locSig := LocaleSignal()

	cal.root = ui.Column().
		Style(
			s.Padding(12),
			s.Gap(8),
			s.NoShrink(true),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				w := cal.width.Get()
				if cal.bordered.Get() {
					return s.Of(
						s.Width(w),
						s.Radius(tok.Radius.Container),
						s.Background(tok.BgSurface),
						s.BorderColor(tok.BorderSubtle),
					)
				}
				return s.Of(
					s.Width(w),
					s.Radius(tok.Radius.Container),
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
				)
			}),
		).
		Children(func() {
			// Header: Month/Year + < Today >
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					y, m := ymYearMonth(cal.viewYM.Get())
					return locSig.Get().FormatMonthYear(y, m)
				}).Style(
					s.SingleLine(true),
					s.FontWeight(s.Semibold),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}),
				)

				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					IconButton(func() string { return locSig.Get().PrevMonth }, IconChevronLeft()).Size(SizeSM).OnClick(func() {
						cal.navDir.Set(-1)
						cal.viewYM.Set(cal.viewYM.Peek() - 1)
					})

					ui.ButtonBase().
						Label(func() string { return locSig.Get().Today }).
						Style(
							s.Height(24),
							s.PaddingX(8),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Cursor(s.CursorPointer),
							motion.ColorTransition(),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								return s.Of(
									s.Radius(tok.Radius.Control),
									s.Background(s.Transparent),
									s.Hover(s.Background(tok.BgHover)),
									s.Pressed(s.Background(tok.BgPressed)),
								)
							}),
						).
						OnClick(func() {
							today := nowFn()
							todayYM := today.Year()*12 + int(today.Month()) - 1
							curYM := cal.viewYM.Peek()
							if todayYM > curYM {
								cal.navDir.Set(1)
							} else if todayYM < curYM {
								cal.navDir.Set(-1)
							}
							cal.viewYM.Set(todayYM)
							minD, maxD := cal.minDate.Peek(), cal.maxDate.Peek()
							dk := dateIntKey(today)
							if (minD.IsZero() || dk >= dateIntKey(minD)) && (maxD.IsZero() || dk <= dateIntKey(maxD)) {
								firePick(today)
							}
						}).
						Children(func() {
							ui.Text(func() string { return locSig.Get().Today }).Style(
								s.SingleLine(true),
								s.FontSize(11),
								s.FontWeight(s.Medium),
								s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().Accent) }),
							)
						})

					IconButton(func() string { return locSig.Get().NextMonth }, IconChevronRight()).Size(SizeSM).OnClick(func() {
						cal.navDir.Set(1)
						cal.viewYM.Set(cal.viewYM.Peek() + 1)
					})
				})
			})

			// Weekday labels row.
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				for i := 0; i < 7; i++ {
					colIdx := i
					ui.Row().Style(s.Grow(1), s.Height(22), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(func() string {
							wd := (int(cal.firstDay.Get()) + colIdx) % 7
							return locSig.Get().WeekdaysShort[wd]
						}).Style(
							s.SingleLine(true),
							s.FontSize(11),
							s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
						)
					})
				}
			})

			// 6x7 day grid with directional slide + fade month transition.
			ui.Column().
				Style(s.Width(s.Fill), s.Height(214), s.Overflow(s.Clip)).
				ChildExit(s.Dynamic(func() s.Attr {
					dir := cal.navDir.Peek()
					if dir == 0 {
						dir = 1
					}
					return motion.TabPageExitAttr(dir, 18)
				})).
				Children(func() {
					ui.DynamicOn(func() int {
						return cal.viewYM.Get()*8 + int(cal.firstDay.Get())
					}, func(combinedKey int) {
						ym := combinedKey / 8
						firstDay := time.Weekday(combinedKey % 8)
						yr, mo := ymYearMonth(ym)
						firstOfMonth := time.Date(yr, mo, 1, 0, 0, 0, 0, time.Local)
						offset := (int(firstOfMonth.Weekday()) - int(firstDay) + 7) % 7
						gridStart := firstOfMonth.AddDate(0, 0, -offset)

						dir := cal.navDir.Peek()
						if dir == 0 {
							dir = 1
						}
						ui.Column().Style(
							s.Position(s.Absolute),
							s.Insets(0),
							s.Gap(2),
							motion.TabPageTransition(dir, 18),
						).Children(func() {
							for week := 0; week < 6; week++ {
								ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
									for col := 0; col < 7; col++ {
										day := gridStart.AddDate(0, 0, week*7+col)
										inMonth := day.Month() == mo
										dis := ui.NewMemo(func() bool { return isDateDisabled(day) })
										isSel := ui.NewMemo(func() bool {
											if date == nil {
												return false
											}
											d := date.Get()
											return !d.IsZero() && sameCalendarDay(day, d)
										})
										isToday := sameCalendarDay(day, nowFn())

										cellBtn := ui.ButtonBase().
											Label(day.Format("2006-01-02")).
											Disabled(dis).
											FocusRing(true).
											FocusRingOffset(1).
											Style(
												s.Grow(1),
												s.Height(34),
												s.Direction(s.Vertical),
												s.Align(s.Center),
												s.Justify(s.Center),
												s.Gap(2),
												s.Radius(6),
												motion.ColorTransition(),
												s.Dynamic(func() s.Attr {
													tok := tokSig.Get()
													d := dis.Get()
													sel := isSel.Get()

													bg := s.Transparent
													bw := float32(0)
													bc := s.Transparent
													if isToday && !sel {
														bw = 1
														bc = tok.Accent.Alpha(0.55)
													}
													if d {
														return s.Of(
															s.Background(bg),
															s.BorderWidth(bw),
															s.BorderColor(bc),
															s.Cursor(s.CursorDefault),
														)
													}
													if sel {
														return s.Of(
															s.Background(tok.Accent),
															s.BorderWidth(0),
															s.BorderColor(s.Transparent),
															s.Cursor(s.CursorPointer),
															s.Hover(s.Background(tok.AccentHover)),
															s.Pressed(s.Background(tok.AccentPressed)),
														)
													}
													return s.Of(
														s.Background(bg),
														s.BorderWidth(bw),
														s.BorderColor(bc),
														s.Cursor(s.CursorPointer),
														s.Hover(s.Background(tok.BgHover)),
														s.Pressed(s.Background(tok.BgPressed)),
													)
												}),
											).
											OnClick(func() {
												if !dis.Peek() {
													firePick(day)
												}
											})

										cellBtn.Children(func() {
											ui.Text(fmt.Sprintf("%d", day.Day())).Style(
												s.SingleLine(true),
												s.FontSize(12),
												s.Dynamic(func() s.Attr {
													tok := tokSig.Get()
													fg := tok.TextPrimary
													fw := s.Regular
													if !inMonth {
														fg = tok.TextDisabled
													}
													if isToday && !isSel.Get() {
														fg = tok.Accent
														fw = s.Semibold
													}
													if dis.Get() {
														fg = tok.TextDisabled
													} else if isSel.Get() {
														fg = tok.AccentText
														fw = s.Semibold
													}
													return s.Of(s.TextColor(fg), s.FontWeight(fw))
												}),
											)

											dk := dateIntKey(day)
											hasDots := ui.NewMemo(func() bool { return len(markerMapMemo.Get()[dk]) > 0 })
											ui.Show(hasDots, func() {
												ui.Row().Style(s.Gap(2), s.Height(4), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
													ui.DynamicOn(func() int { return len(markerMapMemo.Get()[dk]) }, func(nDots int) {
														for idx := 0; idx < nDots; idx++ {
															dotIdx := idx
															ui.Box().Style(
																s.Width(4),
																s.Height(4),
																s.Radius(2),
																s.Dynamic(func() s.Attr {
																	tok := tokSig.Get()
																	dots := markerMapMemo.Get()[dk]
																	if dotIdx >= len(dots) {
																		return s.Background(s.Transparent)
																	}
																	tone := dots[dotIdx]
																	dotCol, _, _, _ := toneColors(tok, tone)
																	if tone == ToneNeutral {
																		dotCol = tok.TextSecondary
																	}
																	if isSel.Get() {
																		dotCol = tok.AccentText.Alpha(0.88)
																	} else if !inMonth || dis.Get() {
																		dotCol = dotCol.Alpha(0.45)
																	}
																	return s.Background(dotCol)
																}),
															)
														}
													})
												})
											}, func() {
												ui.Box().Style(s.Height(4))
											})
										})
									}
								})
							}
						})
					})
				})
		})

	return cal
}

// FirstWeekday sets the first column of the calendar grid (default time.Sunday).
func (cal *CalendarEl) FirstWeekday(d time.Weekday) *CalendarEl {
	cal.firstDay.Set(d)
	return cal
}

// MinDate disables selecting dates earlier than min (date-only comparison).
func (cal *CalendarEl) MinDate(min time.Time) *CalendarEl {
	cal.minDate.Set(min)
	return cal
}

// MaxDate disables selecting dates later than max (date-only comparison).
func (cal *CalendarEl) MaxDate(max time.Time) *CalendarEl {
	cal.maxDate.Set(max)
	return cal
}

// Markers sets semantic dot indicators shown beneath matching calendar dates.
// Accepts []CalendarMarker, func() []CalendarMarker, or ui.Reader[[]CalendarMarker].
func (cal *CalendarEl) Markers(m any) *CalendarEl {
	cal.markersFn.Set(anyMarkersGetter(m))
	return cal
}

// Width fixes the calendar card width in DIPs (default 280).
func (cal *CalendarEl) Width(w float32) *CalendarEl {
	if w > 0 {
		cal.width.Set(w)
	}
	return cal
}

// Borderless removes the outer 1px border (useful inside Popover).
func (cal *CalendarEl) Borderless() *CalendarEl {
	cal.bordered.Set(false)
	return cal
}

// JumpToSelected jumps the visible month back to the bound date (or today if zero).
func (cal *CalendarEl) JumpToSelected() *CalendarEl {
	var target time.Time
	if cal.date != nil {
		target = cal.date.Peek()
	}
	if target.IsZero() {
		if c := ui.Current(); c != nil {
			target = c.Now()
		} else {
			target = time.Now()
		}
	}
	targetYM := target.Year()*12 + int(target.Month()) - 1
	curYM := cal.viewYM.Peek()
	if targetYM > curYM {
		cal.navDir.Set(1)
	} else if targetYM < curYM {
		cal.navDir.Set(-1)
	}
	cal.viewYM.Set(targetYM)
	return cal
}

// OnChange registers a callback invoked when a date or Today is picked.
func (cal *CalendarEl) OnChange(fn func()) *CalendarEl {
	cal.onChange = fn
	return cal
}

// Element returns the underlying ui.Element.
func (cal *CalendarEl) Element() ui.Element {
	return cal.root
}

func dateIntKey(t time.Time) int {
	return t.Year()*10000 + int(t.Month())*100 + t.Day()
}

func sameCalendarDay(a, b time.Time) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

func computePickedDate(cur, picked time.Time) (time.Time, bool) {
	loc := time.Local
	hr, min, sec, nsec := 0, 0, 0, 0
	if !cur.IsZero() {
		loc = cur.Location()
		hr, min, sec = cur.Clock()
		nsec = cur.Nanosecond()
	}
	next := time.Date(picked.Year(), picked.Month(), picked.Day(), hr, min, sec, nsec, loc)
	return next, !sameCalendarDay(cur, next)
}
