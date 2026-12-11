package yui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// CalendarMarker places a small semantic indicator dot under a date in Calendar.
type CalendarMarker struct {
	Date time.Time
	Tone Tone
}

type calendarStateKey struct{}

type calendarState struct {
	initialized bool
	viewYear    int
	viewMonth   time.Month
	lastSel     time.Time
	navDir      float32
	jumpSeq     int

	firstDay time.Weekday
	hasMin   bool
	minDate  time.Time
	hasMax   bool
	maxDate  time.Time
	markers  []CalendarMarker
	cfgPulse float32
}

// CalendarEl is a Warm & Quiet month-grid date picker with customizable week
// start day, today shortcut, min/max bounds, and event dot markers.
type CalendarEl struct {
	root     ui.Element
	state    *calendarState
	tok      theme.Tokens
	width    float32
	bordered bool
	changed  bool
}

// Calendar creates a month calendar bound to *date (defaults to Sunday start).
func Calendar(c *ui.Context, date *time.Time) *CalendarEl {
	return buildCalendar(c, date, time.Sunday, false, time.Time{}, false, time.Time{}, nil, true)
}

func buildCalendar(
	c *ui.Context,
	date *time.Time,
	defaultFirstDay time.Weekday,
	defaultHasMin bool,
	defaultMinDate time.Time,
	defaultHasMax bool,
	defaultMaxDate time.Time,
	defaultMarkers []CalendarMarker,
	bordered bool,
) *CalendarEl {
	tok := theme.Current(c)
	root := ui.Column(c).
		Width(280).
		Padding(12).
		Gap(8).
		Shrink(0).
		Radius(tok.Radius.Container).
		Background(tok.BgSurface)

	now := time.Now()
	cur := now
	if date != nil && !date.IsZero() {
		cur = *date
	}

	st := ui.Local(root, calendarStateKey{}, func() calendarState {
		var cp []CalendarMarker
		if len(defaultMarkers) > 0 {
			cp = make([]CalendarMarker, len(defaultMarkers))
			copy(cp, defaultMarkers)
		}
		return calendarState{
			initialized: true,
			viewYear:    cur.Year(),
			viewMonth:   cur.Month(),
			lastSel:     cur,
			navDir:      1,
			firstDay:    defaultFirstDay,
			hasMin:      defaultHasMin,
			minDate:     defaultMinDate,
			hasMax:      defaultHasMax,
			maxDate:     defaultMaxDate,
			markers:     cp,
		}
	})
	if st == nil {
		st = &calendarState{
			initialized: true,
			viewYear:    cur.Year(),
			viewMonth:   cur.Month(),
			lastSel:     cur,
			navDir:      1,
			firstDay:    defaultFirstDay,
			hasMin:      defaultHasMin,
			minDate:     defaultMinDate,
			hasMax:      defaultHasMax,
			maxDate:     defaultMaxDate,
			markers:     defaultMarkers,
		}
	}

	if date != nil && !date.IsZero() && !sameCalendarDay(st.lastSel, *date) {
		curYM := st.viewYear*12 + int(st.viewMonth)
		newYM := date.Year()*12 + int(date.Month())
		if newYM > curYM {
			st.navDir = 1
		} else if newYM < curYM {
			st.navDir = -1
		}
		st.viewYear = date.Year()
		st.viewMonth = date.Month()
		st.lastSel = *date
	}

	cal := &CalendarEl{
		root:     root,
		state:    st,
		tok:      tok,
		width:    280,
		bordered: bordered,
	}

	// Build marker lookup keyed by YYYY-MM-DD integer (Y*10000 + M*100 + D).
	markerMap := make(map[int][]Tone, len(st.markers))
	for _, m := range st.markers {
		if m.Date.IsZero() {
			continue
		}
		k := dateIntKey(m.Date)
		if len(markerMap[k]) < 3 {
			markerMap[k] = append(markerMap[k], m.Tone)
		}
	}

	firstDay := st.firstDay
	weekdayNames := [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

	root.Children(func() {
		// Header: Month/Year + < Today >
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			monthLabel := time.Date(st.viewYear, st.viewMonth, 1, 0, 0, 0, 0, time.Local).Format("January 2006")
			ui.Text(c, monthLabel).
				SingleLine().
				FontSize(tok.Type.Body).
				FontWeight(600).
				TextColor(tok.TextPrimary)

			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
				if IconButton(c, "Previous month", IconChevronLeft()).Size(SizeSM).Clicked() {
					m := time.Date(st.viewYear, st.viewMonth, 1, 0, 0, 0, 0, time.Local).AddDate(0, -1, 0)
					st.navDir = -1
					st.viewYear, st.viewMonth = m.Year(), m.Month()
				}

				todayBtn := ui.ButtonBase(c).
					Height(24).
					PaddingX(8).
					Center().
					Radius(tok.Radius.Control).
					Label("Today").
					Cursor(ui.CursorPointer).
					Transition(motion.ColorTransition())
				tBg := ui.Transparent
				if todayBtn.Pressed() {
					tBg = tok.BgPressed
				} else if todayBtn.Hovered() {
					tBg = tok.BgHover
				}
				todayBtn.Background(tBg).Children(func() {
					ui.Text(c, "Today").
						SingleLine().
						FontSize(11).
						FontWeight(500).
						TextColor(tok.Accent)
				})
				if todayBtn.Clicked() {
					today := time.Now()
					curYM := st.viewYear*12 + int(st.viewMonth)
					todayYM := today.Year()*12 + int(today.Month())
					if todayYM > curYM {
						st.navDir = 1
					} else if todayYM < curYM {
						st.navDir = -1
					}
					st.viewYear, st.viewMonth = today.Year(), today.Month()
					if date != nil && !dateDisabled(today, st) {
						if applyPickedDate(date, today) {
							st.lastSel = *date
							cal.changed = true
						}
					}
				}

				if IconButton(c, "Next month", IconChevronRight()).Size(SizeSM).Clicked() {
					m := time.Date(st.viewYear, st.viewMonth, 1, 0, 0, 0, 0, time.Local).AddDate(0, 1, 0)
					st.navDir = 1
					st.viewYear, st.viewMonth = m.Year(), m.Month()
				}
			})
		})

		// Weekday labels row.
		ui.Row(c).FillWidth().Children(func() {
			for i := 0; i < 7; i++ {
				wd := (int(firstDay) + i) % 7
				ui.Row(c).Grow(1).Height(22).Center().Children(func() {
					ui.Text(c, weekdayNames[wd]).
						SingleLine().
						FontSize(11).
						FontWeight(500).
						TextColor(tok.TextSecondary)
				})
			}
		})

		// 6x7 day grid with directional slide + fade month transition.
		firstOfMonth := time.Date(st.viewYear, st.viewMonth, 1, 0, 0, 0, 0, time.Local)
		offset := (int(firstOfMonth.Weekday()) - int(firstDay) + 7) % 7
		gridStart := firstOfMonth.AddDate(0, 0, -offset)

		monthKey := st.viewYear*12 + int(st.viewMonth)
		dir := st.navDir
		if dir == 0 {
			dir = 1
		}
		gridHost := ui.Column(c).FillWidth().Height(214).Clip()
		gridHost.ChildExit(motion.TabPageExitMotion(dir, 18))
		gridHost.Children(func() {
			ui.Column(c.Key(monthKey)).
				Absolute().
				Fill().
				Gap(2).
				Transition(motion.TabPageTransition(dir, 18)).
				Children(func() {
					for week := 0; week < 6; week++ {
						ui.Row(c).FillWidth().Gap(2).Children(func() {
							for col := 0; col < 7; col++ {
								day := gridStart.AddDate(0, 0, week*7+col)
								inMonth := day.Month() == st.viewMonth
								isToday := sameCalendarDay(day, now)
								isSel := date != nil && !date.IsZero() && sameCalendarDay(day, *date)
								dis := dateDisabled(day, st)
								dots := markerMap[dateIntKey(day)]

								cellBtn := ui.ButtonBase(c).
									Grow(1).
									Height(34).
									Column().
									Center().
									Gap(2).
									Radius(6).
									Disabled(dis).
									Label(day.Format("2006-01-02")).
									FocusRing(true).
									FocusRingColor(tok.FocusRing).
									FocusRingOffset(1).
									Transition(motion.ColorTransition())

								bg := ui.Transparent
								fg := tok.TextPrimary
								fw := 400

								if !inMonth {
									fg = tok.TextDisabled
								}
								if isToday && !isSel {
									fg = tok.Accent
									fw = 600
								}
								if dis {
									fg = tok.TextDisabled
									cellBtn.Cursor(ui.CursorDefault)
								} else {
									cellBtn.Cursor(ui.CursorPointer)
									if isSel {
										bg = tok.Accent
										fg = tok.AccentText
										fw = 600
										if cellBtn.Pressed() {
											bg = tok.AccentPressed
										} else if cellBtn.Hovered() {
											bg = tok.AccentHover
										}
									} else if cellBtn.Pressed() {
										bg = tok.BgPressed
									} else if cellBtn.Hovered() {
										bg = tok.BgHover
									}
								}

								cellBtn.Background(bg)
								if isToday && !isSel {
									cellBtn.Border(1, tok.Accent.Alpha(0.55))
								} else {
									cellBtn.Border(0, ui.Transparent)
								}

								cellBtn.Children(func() {
									ui.Text(c, fmt.Sprintf("%d", day.Day())).
										SingleLine().
										FontSize(12).
										FontWeight(fw).
										TextColor(fg)

									if len(dots) > 0 {
										ui.Row(c).Gap(2).Height(4).Center().Children(func() {
											for _, tone := range dots {
												dotCol, _, _, _ := toneColors(tok, tone)
												if tone == ToneNeutral {
													dotCol = tok.TextSecondary
												}
												if isSel {
													dotCol = tok.AccentText.Alpha(0.88)
												} else if !inMonth || dis {
													dotCol = dotCol.Alpha(0.45)
												}
												ui.Box(c).Size(4, 4).Radius(2).Background(dotCol)
											}
										})
									} else {
										ui.Box(c).Height(4)
									}
								})

								if !dis && cellBtn.Clicked() && date != nil {
									if applyPickedDate(date, day) {
										st.lastSel = *date
										st.viewYear, st.viewMonth = day.Year(), day.Month()
										cal.changed = true
									}
								}
							}
						})
					}
				})
		})
	})

	cal.sync()
	return cal
}

func (cal *CalendarEl) sync() {
	cal.root.Width(cal.width)
	if cal.bordered {
		cal.root.Background(cal.tok.BgSurface).Border(1, cal.tok.BorderSubtle)
	} else {
		cal.root.Background(ui.Transparent).Border(0, ui.Transparent)
	}
}

func (cal *CalendarEl) requestRefresh() {
	if cal.state != nil {
		cal.state.cfgPulse = 1 - cal.state.cfgPulse
		cal.root.AnimateTo("cfg", cal.state.cfgPulse, motion.ColorFade)
	}
}

// FirstWeekday sets the first column of the calendar grid (default time.Sunday).
func (cal *CalendarEl) FirstWeekday(d time.Weekday) *CalendarEl {
	if cal.state != nil && cal.state.firstDay != d {
		cal.state.firstDay = d
		cal.requestRefresh()
	}
	return cal
}

// MinDate disables selecting dates earlier than min (date-only comparison).
func (cal *CalendarEl) MinDate(min time.Time) *CalendarEl {
	if cal.state != nil && (!cal.state.hasMin || !sameCalendarDay(cal.state.minDate, min)) {
		cal.state.hasMin = !min.IsZero()
		cal.state.minDate = min
		cal.requestRefresh()
	}
	return cal
}

// MaxDate disables selecting dates later than max (date-only comparison).
func (cal *CalendarEl) MaxDate(max time.Time) *CalendarEl {
	if cal.state != nil && (!cal.state.hasMax || !sameCalendarDay(cal.state.maxDate, max)) {
		cal.state.hasMax = !max.IsZero()
		cal.state.maxDate = max
		cal.requestRefresh()
	}
	return cal
}

// Markers sets semantic dot indicators shown beneath matching calendar dates.
func (cal *CalendarEl) Markers(m []CalendarMarker) *CalendarEl {
	if cal.state != nil {
		changed := len(cal.state.markers) != len(m)
		if !changed {
			for i := range m {
				if !sameCalendarDay(cal.state.markers[i].Date, m[i].Date) || cal.state.markers[i].Tone != m[i].Tone {
					changed = true
					break
				}
			}
		}
		if changed {
			cp := make([]CalendarMarker, len(m))
			copy(cp, m)
			cal.state.markers = cp
			cal.requestRefresh()
		}
	}
	return cal
}

// Width fixes the calendar card width in DIPs (default 280).
func (cal *CalendarEl) Width(w float32) *CalendarEl {
	if w > 0 {
		cal.width = w
		cal.sync()
	}
	return cal
}

// Borderless removes the outer 1px border (useful inside Popover).
func (cal *CalendarEl) Borderless() *CalendarEl {
	cal.bordered = false
	cal.sync()
	return cal
}

// JumpSeq jumps the visible month back to the bound date whenever seq changes
// (even if the bound date itself was unchanged while browsing other months).
func (cal *CalendarEl) JumpSeq(seq int) *CalendarEl {
	if cal.state != nil && seq != cal.state.jumpSeq {
		cal.state.jumpSeq = seq
		target := cal.state.lastSel
		if target.IsZero() {
			target = time.Now()
		}
		curYM := cal.state.viewYear*12 + int(cal.state.viewMonth)
		targetYM := target.Year()*12 + int(target.Month())
		if targetYM > curYM {
			cal.state.navDir = 1
		} else if targetYM < curYM {
			cal.state.navDir = -1
		}
		cal.state.viewYear = target.Year()
		cal.state.viewMonth = target.Month()
		cal.requestRefresh()
	}
	return cal
}

// Changed reports whether the selected date changed on the current frame.
func (cal *CalendarEl) Changed() bool {
	return cal.changed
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

func dateDisabled(d time.Time, st *calendarState) bool {
	if st == nil {
		return false
	}
	dk := dateIntKey(d)
	if st.hasMin && !st.minDate.IsZero() && dk < dateIntKey(st.minDate) {
		return true
	}
	if st.hasMax && !st.maxDate.IsZero() && dk > dateIntKey(st.maxDate) {
		return true
	}
	return false
}

func applyPickedDate(dst *time.Time, picked time.Time) bool {
	if dst == nil {
		return false
	}
	loc := time.Local
	hr, min, sec, nsec := 0, 0, 0, 0
	if !dst.IsZero() {
		loc = dst.Location()
		hr, min, sec = dst.Clock()
		nsec = dst.Nanosecond()
	}
	next := time.Date(picked.Year(), picked.Month(), picked.Day(), hr, min, sec, nsec, loc)
	if sameCalendarDay(*dst, next) {
		return false
	}
	*dst = next
	return true
}
