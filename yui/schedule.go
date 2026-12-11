package yui

import (
	"fmt"
	"sort"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// ScheduleView selects the layout mode of a Schedule widget.
type ScheduleView int

const (
	// ScheduleWeek displays a 7-day continuous vertical time grid.
	ScheduleWeek ScheduleView = iota
	// ScheduleAgenda displays a chronological card list for the selected day.
	ScheduleAgenda
)

// ScheduleEvent represents a timed event displayed inside Schedule.
type ScheduleEvent struct {
	ID       string
	Title    string
	Location string
	Start    time.Time
	End      time.Time
	Tone     Tone
	Color    ui.Color // optional custom color override
}

type scheduleStateKey struct{}

type scheduleState struct {
	firstDay    time.Weekday
	startHour   int
	endHour     int
	viewIdx     int // 0 = Week, 1 = Agenda
	hourHeight  float32
	selectedID  string
	navDir      float32
	lastDateKey int
	lastViewIdx int
	cfgPulse    float32
}

// ScheduleEl is a Warm & Quiet week-timeline and day-agenda schedule component.
type ScheduleEl struct {
	root       ui.Element
	state      *scheduleState
	tok        theme.Tokens
	changed    bool
	clickedEv  ScheduleEvent
	hasClicked bool
	bordered   bool
}

// Schedule creates an interactive schedule widget bound to *selectedDate
// (defaults to Sunday week start and 08:00–21:00 timeline).
func Schedule(c *ui.Context, selectedDate *time.Time, events []ScheduleEvent) *ScheduleEl {
	tok := theme.Current(c)
	root := ui.Column(c).
		FillWidth().
		Background(tok.BgSurface).
		Radius(tok.Radius.Container).
		Clip()

	st := ui.Local(root, scheduleStateKey{}, func() scheduleState {
		return scheduleState{
			firstDay:   time.Sunday,
			startHour:  8,
			endHour:    21,
			viewIdx:    int(ScheduleWeek),
			hourHeight: 48,
		}
	})
	if st == nil {
		st = &scheduleState{
			firstDay:   time.Sunday,
			startHour:  8,
			endHour:    21,
			viewIdx:    int(ScheduleWeek),
			hourHeight: 48,
		}
	}

	now := time.Now()
	cur := now
	if selectedDate != nil && !selectedDate.IsZero() {
		cur = *selectedDate
	}

	sc := &ScheduleEl{
		root:     root,
		state:    st,
		tok:      tok,
		bordered: true,
	}

	weekStart := startOfWeek(cur, st.firstDay)
	weekEnd := weekStart.AddDate(0, 0, 6)

	root.Children(func() {
		// Top toolbar: < Today > + range label on left, Week / Agenda tabs on right.
		ui.Row(c).
			FillWidth().
			Padding(10, 12).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Gap(10).
			Shrink(0).
			BorderWidth(0, 0, 1, 0).
			BorderColor(tok.BorderSubtle).
			Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					stepDays := 7
					if ScheduleView(st.viewIdx) == ScheduleAgenda {
						stepDays = 1
					}

					if IconButton(c, "Previous", IconChevronLeft()).Size(SizeSM).Clicked() && selectedDate != nil {
						*selectedDate = cur.AddDate(0, 0, -stepDays)
						sc.changed = true
					}

					todayBtn := ui.ButtonBase(c).
						Height(26).
						PaddingX(10).
						Center().
						Radius(tok.Radius.Control).
						Border(1, tok.BorderSubtle).
						Label("Today").
						Cursor(ui.CursorPointer).
						Transition(motion.ColorTransition())
					tBg := tok.BgMuted
					if todayBtn.Pressed() {
						tBg = tok.BgPressed
					} else if todayBtn.Hovered() {
						tBg = tok.BgHover
					}
					todayBtn.Background(tBg).Children(func() {
						ui.Text(c, "Today").
							SingleLine().
							FontSize(12).
							FontWeight(500).
							TextColor(tok.TextPrimary)
					})
					if todayBtn.Clicked() && selectedDate != nil {
						if applyPickedDate(selectedDate, now) {
							sc.changed = true
						}
					}

					if IconButton(c, "Next", IconChevronRight()).Size(SizeSM).Clicked() && selectedDate != nil {
						*selectedDate = cur.AddDate(0, 0, stepDays)
						sc.changed = true
					}

					var rangeTitle string
					if ScheduleView(st.viewIdx) == ScheduleAgenda {
						rangeTitle = cur.Format("Mon, Jan 2, 2006")
					} else if weekStart.Month() == weekEnd.Month() {
						rangeTitle = fmt.Sprintf("%s %d – %d, %d", weekStart.Format("Jan"), weekStart.Day(), weekEnd.Day(), weekEnd.Year())
					} else {
						rangeTitle = fmt.Sprintf("%s – %s, %d", weekStart.Format("Jan 2"), weekEnd.Format("Jan 2"), weekEnd.Year())
					}
					ui.Text(c, rangeTitle).
						SingleLine().
						MarginLeft(4).
						FontSize(tok.Type.Body).
						FontWeight(600).
						TextColor(tok.TextPrimary)
				})

				Tabs(c, &st.viewIdx, "Week", "Agenda").Size(SizeSM)
			})

		curDateKey := dateIntKey(weekStart)
		if ScheduleView(st.viewIdx) == ScheduleAgenda {
			curDateKey = dateIntKey(cur)
		}
		if st.lastDateKey == 0 {
			st.lastDateKey = curDateKey
			st.lastViewIdx = st.viewIdx
			st.navDir = 1
		} else if st.viewIdx != st.lastViewIdx {
			if st.viewIdx > st.lastViewIdx {
				st.navDir = 1
			} else {
				st.navDir = -1
			}
			st.lastViewIdx = st.viewIdx
			st.lastDateKey = curDateKey
		} else if curDateKey != st.lastDateKey {
			if curDateKey > st.lastDateKey {
				st.navDir = 1
			} else {
				st.navDir = -1
			}
			st.lastDateKey = curDateKey
		}

		type schedulePageKey struct {
			view int
			date int
		}
		dir := st.navDir
		if dir == 0 {
			dir = 1
		}
		bodyHost := ui.Column(c).FillWidth().Grow(1).Clip()
		bodyHost.ChildExit(motion.TabPageExitMotion(dir, 24))
		bodyHost.Children(func() {
			ui.Column(c.Key(schedulePageKey{view: st.viewIdx, date: curDateKey})).
				Absolute().
				Fill().
				Transition(motion.TabPageTransition(dir, 24)).
				Children(func() {
					if ScheduleView(st.viewIdx) == ScheduleAgenda {
						sc.renderAgenda(c, tok, cur, events)
					} else {
						sc.renderWeekGrid(c, tok, selectedDate, cur, now, weekStart, events)
					}
				})
		})
	})

	sc.sync()
	return sc
}

type placedEvent struct {
	ev        ScheduleEvent
	startMin  float32
	endMin    float32
	lane      int
	laneCount int
}

func (sc *ScheduleEl) renderWeekGrid(c *ui.Context, tok theme.Tokens, selectedDate *time.Time, cur, now, weekStart time.Time, events []ScheduleEvent) {
	st := sc.state
	startH, endH := st.startHour, st.endHour
	if endH <= startH {
		startH, endH = 8, 21
	}
	hourH := st.hourHeight
	if hourH <= 0 {
		hourH = 48
	}
	totalH := float32(endH-startH) * hourH
	const gutterW = float32(54)

	// Day column header strip.
	ui.Row(c).
		FillWidth().
		Height(40).
		Shrink(0).
		Background(cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)).
		BorderWidth(0, 0, 1, 0).
		BorderColor(tok.BorderSubtle).
		Children(func() {
			ui.Box(c).Width(gutterW).Height(40).Shrink(0).
				BorderWidth(0, 1, 0, 0).BorderColor(tok.BorderSubtle)

			for d := 0; d < 7; d++ {
				day := weekStart.AddDate(0, 0, d)
				isToday := sameCalendarDay(day, now)
				isSel := sameCalendarDay(day, cur)

				colHead := ui.ButtonBase(c).
					Grow(1).
					Height(40).
					Center().
					Gap(5).
					Cursor(ui.CursorPointer).
					BorderWidth(0, 1, 0, 0).
					BorderColor(tok.BorderSubtle.Alpha(0.6)).
					Transition(motion.ColorTransition())

				if d == 6 {
					colHead.BorderWidth(0, 0, 0, 0)
				}

				bg := ui.Transparent
				if isSel {
					bg = tok.BgSurface
				} else if colHead.Hovered() {
					bg = tok.BgHover
				}
				colHead.Background(bg).Children(func() {
					wdCol := tok.TextSecondary
					if isToday {
						wdCol = tok.Accent
					}
					ui.Text(c, day.Format("Mon")).
						SingleLine().
						FontSize(11).
						FontWeight(500).
						TextColor(wdCol)

					numBox := ui.Row(c).Size(22, 22).Center().Radius(11)
					numFg := tok.TextPrimary
					if isToday {
						numBox.Background(tok.Accent)
						numFg = tok.AccentText
					} else if isSel {
						numBox.Background(tok.BgMuted)
					}
					numBox.Children(func() {
						ui.Text(c, fmt.Sprintf("%d", day.Day())).
							SingleLine().
							FontSize(11.5).
							FontWeight(600).
							TextColor(numFg)
					})
				})

				if colHead.Clicked() && selectedDate != nil {
					if applyPickedDate(selectedDate, day) {
						sc.changed = true
					}
				}
			}
		})

	// Scrollable timeline body.
	Scroll(c).FillWidth().Grow(1).Children(func() {
		ui.Row(c).FillWidth().Height(totalH).Children(func() {
			// Left hour gutter.
			ui.Column(c).Width(gutterW).Height(totalH).Shrink(0).
				BorderWidth(0, 1, 0, 0).BorderColor(tok.BorderSubtle).
				Children(func() {
					for h := startH; h < endH; h++ {
						ui.Row(c).FillWidth().Height(hourH).Padding(4, 8, 0, 4).Justify(ui.End).Children(func() {
							ui.Text(c, fmt.Sprintf("%02d:00", h)).
								SingleLine().
								Font("monospace").
								FontSize(10.5).
								TextColor(tok.TextSecondary)
						})
					}
				})

			// 7 Day columns.
			for d := 0; d < 7; d++ {
				day := weekStart.AddDate(0, 0, d)
				isToday := sameCalendarDay(day, now)
				dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
				gridMin := time.Date(day.Year(), day.Month(), day.Day(), startH, 0, 0, 0, day.Location())
				gridMax := time.Date(day.Year(), day.Month(), day.Day(), endH, 0, 0, 0, day.Location())

				placed := layoutDayEvents(dayStart, gridMin, gridMax, startH, endH, events)

				colBox := ui.Box(c).
					Grow(1).
					Height(totalH).
					Clip()
				if isToday {
					colBox.Background(tok.Accent.Alpha(0.035))
				}
				if d < 6 {
					colBox.BorderWidth(0, 1, 0, 0).BorderColor(tok.BorderSubtle.Alpha(0.55))
				}

				colW := colBox.Bounds().W
				if colW <= 1 {
					colW = 110
				}

				// Draw horizontal hour grid lines directly on colBox.
				lineCol := tok.BorderSubtle.Alpha(0.50)
				halfCol := tok.BorderSubtle.Alpha(0.22)
				colBox.Draw(func(p *ui.Painter, r ui.Rect) {
					for h := 1; h < endH-startH; h++ {
						y := r.Y + float32(h)*hourH
						p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, lineCol, 0)
					}
					for h := 0; h < endH-startH; h++ {
						y := r.Y + float32(h)*hourH + hourH/2
						p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, halfCol, 0)
					}
				})

				colBox.Children(func() {
					for i := range placed {
						pe := placed[i]
						topY := (pe.startMin / 60.0) * hourH
						evH := ((pe.endMin - pe.startMin) / 60.0) * hourH
						if evH < 22 {
							evH = 22
						}

						lanes := pe.laneCount
						if lanes < 1 {
							lanes = 1
						}
						avail := colW - 4
						laneW := avail/float32(lanes) - 2
						if laneW < 24 {
							laneW = 24
						}
						leftX := 2 + (avail/float32(lanes))*float32(pe.lane)

						accent, _, _, fg := toneColors(tok, pe.ev.Tone)
						if pe.ev.Tone == ToneNeutral {
							accent = tok.Accent
							fg = tok.Accent
						}
						if pe.ev.Color != (ui.Color{}) {
							accent = pe.ev.Color
							fg = pe.ev.Color
						}

						mixRatio := float32(0.84)
						if tok.IsDark {
							mixRatio = 0.76
						}
						evBg := cachedMixOklab(accent, tok.BgSurface, mixRatio)
						isSelected := st.selectedID != "" && st.selectedID == pe.ev.ID

						evBtn := ui.ButtonBase(c).
							Absolute().
							Left(leftX).
							Top(topY+1).
							Width(laneW).
							Height(evH-2).
							Row().
							AlignItems(ui.Start).
							Padding(3, 5, 3, 4).
							Gap(5).
							Radius(6).
							Clip().
							Cursor(ui.CursorPointer).
							Label(pe.ev.Title).
							Transition(motion.ColorTransition())

						if evBtn.Pressed() {
							evBg = cachedMixOklab(accent, tok.BgSurface, mixRatio-0.12)
						} else if evBtn.Hovered() || isSelected {
							evBg = cachedMixOklab(accent, tok.BgSurface, mixRatio-0.06)
						}
						evBtn.Background(evBg)
						if isSelected {
							evBtn.Border(1.25, accent)
						} else {
							evBtn.Border(1, accent.Alpha(0.28))
						}

						evBtn.Children(func() {
							ui.Box(c).Width(3).FillHeight().Radius(1.5).Shrink(0).Background(accent)
							ui.Column(c).Grow(1).Gap(1).Clip().Children(func() {
								ui.Text(c, pe.ev.Title).
									SingleLine().
									FontSize(11).
									FontWeight(600).
									TextColor(tok.TextPrimary)
								timeStr := fmt.Sprintf("%s–%s", pe.ev.Start.Format("15:04"), pe.ev.End.Format("15:04"))
								if evH >= 38 {
									ui.Text(c, timeStr).
										SingleLine().
										Font("monospace").
										FontSize(10).
										TextColor(fg)
								}
								if evH >= 56 && pe.ev.Location != "" {
									ui.Text(c, pe.ev.Location).
										SingleLine().
										FontSize(10).
										TextColor(tok.TextSecondary)
								}
							})
						})

						if evBtn.Clicked() {
							st.selectedID = pe.ev.ID
							sc.clickedEv = pe.ev
							sc.hasClicked = true
						}
					}

					// Current time indicator line on Today.
					if isToday {
						nowMin := float32(now.Hour()-startH)*60 + float32(now.Minute())
						if nowMin >= 0 && nowMin <= float32(endH-startH)*60 {
							nowY := (nowMin / 60.0) * hourH
							ui.Box(c).
								Absolute().
								Left(0).
								Right(0).
								Top(nowY).
								Height(1.5).
								Background(tok.Danger)
							ui.Box(c).
								Absolute().
								Left(-3).
								Top(nowY-2.25).
								Size(6, 6).
								Radius(3).
								Background(tok.Danger)
						}
					}
				})
			}
		})
	})
}

func (sc *ScheduleEl) renderAgenda(c *ui.Context, tok theme.Tokens, cur time.Time, events []ScheduleEvent) {
	st := sc.state
	dayStart := time.Date(cur.Year(), cur.Month(), cur.Day(), 0, 0, 0, 0, cur.Location())
	dayEnd := dayStart.AddDate(0, 0, 1)

	var dayEvents []ScheduleEvent
	for _, ev := range events {
		if ev.End.After(dayStart) && ev.Start.Before(dayEnd) {
			dayEvents = append(dayEvents, ev)
		}
	}
	sort.Slice(dayEvents, func(i, j int) bool {
		return dayEvents[i].Start.Before(dayEvents[j].Start)
	})

	Scroll(c).FillWidth().Grow(1).Children(func() {
		if len(dayEvents) == 0 {
			EmptyState(c, "No Events Scheduled", fmt.Sprintf("Nothing planned for %s.", cur.Format("Jan 2, 2006"))).
				Compact().
				Fill()
			return
		}

		ui.Column(c).FillWidth().Padding(12).Gap(8).Children(func() {
			for _, ev := range dayEvents {
				item := ev
				accent, _, _, fg := toneColors(tok, item.Tone)
				if item.Tone == ToneNeutral {
					accent = tok.Accent
					fg = tok.Accent
				}
				if item.Color != (ui.Color{}) {
					accent = item.Color
					fg = item.Color
				}

				isSel := st.selectedID != "" && st.selectedID == item.ID
				card := ui.ButtonBase(c).
					FillWidth().
					Padding(10, 12).
					Row().
					AlignItems(ui.Center).
					Gap(12).
					Radius(8).
					Cursor(ui.CursorPointer).
					Transition(motion.ColorTransition())

				bg := tok.BgCanvas
				border := tok.BorderSubtle
				if isSel {
					border = accent
					bg = cachedMixOklab(accent, tok.BgSurface, 0.86)
				} else if card.Pressed() {
					bg = tok.BgPressed
				} else if card.Hovered() {
					bg = tok.BgHover
					border = tok.BorderStrong
				}

				card.Background(bg).Border(1, border).Children(func() {
					ui.Box(c).Width(3).Height(30).Radius(1.5).Shrink(0).Background(accent)

					ui.Column(c).Width(92).Shrink(0).Gap(2).Children(func() {
						ui.Text(c, item.Start.Format("15:04")).
							SingleLine().
							Font("monospace").
							FontSize(12).
							FontWeight(600).
							TextColor(fg)
						ui.Text(c, item.End.Format("15:04")).
							SingleLine().
							Font("monospace").
							FontSize(11).
							TextColor(tok.TextSecondary)
					})

					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, item.Title).
							SingleLine().
							FontSize(tok.Type.Body).
							FontWeight(600).
							TextColor(tok.TextPrimary)
						if item.Location != "" {
							ui.Text(c, item.Location).
								SingleLine().
								FontSize(tok.Type.Caption).
								TextColor(tok.TextSecondary)
						}
					})
				})

				if card.Clicked() {
					st.selectedID = item.ID
					sc.clickedEv = item
					sc.hasClicked = true
				}
			}
		})
	})
}

func layoutDayEvents(dayStart, gridMin, gridMax time.Time, startH, endH int, events []ScheduleEvent) []placedEvent {
	var list []placedEvent
	maxMins := float32(endH-startH) * 60
	for _, ev := range events {
		if !ev.End.After(gridMin) || !ev.Start.Before(gridMax) {
			continue
		}
		s := ev.Start
		if s.Before(gridMin) {
			s = gridMin
		}
		e := ev.End
		if e.After(gridMax) {
			e = gridMax
		}
		sMin := float32(s.Sub(gridMin).Minutes())
		eMin := float32(e.Sub(gridMin).Minutes())
		if sMin < 0 {
			sMin = 0
		}
		if eMin > maxMins {
			eMin = maxMins
		}
		if eMin-sMin < 20 {
			eMin = sMin + 20
			if eMin > maxMins {
				eMin = maxMins
			}
		}
		list = append(list, placedEvent{
			ev:       ev,
			startMin: sMin,
			endMin:   eMin,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].startMin != list[j].startMin {
			return list[i].startMin < list[j].startMin
		}
		return list[i].endMin > list[j].endMin
	})

	// Assign overlap lanes per connected cluster.
	n := len(list)
	i := 0
	for i < n {
		clusterEnd := list[i].endMin
		j := i + 1
		for j < n && list[j].startMin < clusterEnd {
			if list[j].endMin > clusterEnd {
				clusterEnd = list[j].endMin
			}
			j++
		}
		var laneEnds []float32
		for k := i; k < j; k++ {
			placedLane := -1
			for lIdx, end := range laneEnds {
				if list[k].startMin >= end {
					placedLane = lIdx
					laneEnds[lIdx] = list[k].endMin
					break
				}
			}
			if placedLane < 0 {
				placedLane = len(laneEnds)
				laneEnds = append(laneEnds, list[k].endMin)
			}
			list[k].lane = placedLane
		}
		totalLanes := len(laneEnds)
		for k := i; k < j; k++ {
			list[k].laneCount = totalLanes
		}
		i = j
	}
	_ = dayStart
	return list
}

func startOfWeek(d time.Time, first time.Weekday) time.Time {
	diff := (int(d.Weekday()) - int(first) + 7) % 7
	return time.Date(d.Year(), d.Month(), d.Day()-diff, 0, 0, 0, 0, d.Location())
}

func (sc *ScheduleEl) sync() {
	if sc.bordered {
		sc.root.Border(1, sc.tok.BorderSubtle)
	} else {
		sc.root.Border(0, ui.Transparent)
	}
}

func (sc *ScheduleEl) requestRefresh() {
	if sc.state != nil {
		sc.state.cfgPulse = 1 - sc.state.cfgPulse
		sc.root.AnimateTo("cfg", sc.state.cfgPulse, motion.ColorFade)
	}
}

// FirstWeekday sets the first column weekday in Week view (default time.Sunday).
func (sc *ScheduleEl) FirstWeekday(d time.Weekday) *ScheduleEl {
	if sc.state != nil && sc.state.firstDay != d {
		sc.state.firstDay = d
		sc.requestRefresh()
	}
	return sc
}

// HourRange sets the visible start and end hours (24h, e.g. 8, 21).
func (sc *ScheduleEl) HourRange(startHour, endHour int) *ScheduleEl {
	if sc.state != nil && endHour > startHour && startHour >= 0 && endHour <= 24 {
		if sc.state.startHour != startHour || sc.state.endHour != endHour {
			sc.state.startHour = startHour
			sc.state.endHour = endHour
			sc.requestRefresh()
		}
	}
	return sc
}

// View switches between ScheduleWeek and ScheduleAgenda.
func (sc *ScheduleEl) View(v ScheduleView) *ScheduleEl {
	if sc.state != nil && sc.state.viewIdx != int(v) {
		sc.state.viewIdx = int(v)
		sc.requestRefresh()
	}
	return sc
}

// Height fixes the schedule widget height in DIPs.
func (sc *ScheduleEl) Height(h float32) *ScheduleEl {
	sc.root.Height(h)
	return sc
}

// Fill stretches the schedule widget to fill its parent.
func (sc *ScheduleEl) Fill() *ScheduleEl {
	sc.root.Fill()
	return sc
}

// Borderless removes the outer 1px border.
func (sc *ScheduleEl) Borderless() *ScheduleEl {
	sc.bordered = false
	sc.sync()
	return sc
}

// SelectedID returns the ID of the currently selected event, if any.
func (sc *ScheduleEl) SelectedID() string {
	if sc.state == nil {
		return ""
	}
	return sc.state.selectedID
}

// ClickedEvent reports whether an event block or agenda card was clicked this frame.
func (sc *ScheduleEl) ClickedEvent() (ScheduleEvent, bool) {
	return sc.clickedEv, sc.hasClicked
}

// Changed reports whether the active date changed via navigation controls.
func (sc *ScheduleEl) Changed() bool {
	return sc.changed
}

// Element returns the underlying ui.Element.
func (sc *ScheduleEl) Element() ui.Element {
	return sc.root
}
