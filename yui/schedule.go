package yui

import (
	"fmt"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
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
	Color    s.Color // optional custom color override
}

// ScheduleEl is a Warm & Quiet week-timeline and day-agenda schedule component.
type ScheduleEl struct {
	root         ui.Element
	firstDay     *ui.Signal[time.Weekday]
	startHour    *ui.Signal[int]
	endHour      *ui.Signal[int]
	viewIdx      *ui.Signal[int]
	hourHeight   float32
	selectedID   *ui.Signal[string]
	bordered     *ui.Signal[bool]
	onChange     func()
	onEventClick func(ScheduleEvent)
	tokSig       ui.Reader[theme.Tokens]
	locSig       ui.Reader[Locale]
}

// Schedule creates an interactive schedule widget bound to selectedDate
// (defaults to Sunday week start and 08:00–21:00 timeline).
func Schedule[V ui.ListValue[ScheduleEvent]](selectedDate *ui.Signal[time.Time], events V) *ScheduleEl {
	readEvents := listGetter[ScheduleEvent](events)
	c := ui.Current()
	nowFn := func() time.Time {
		if c != nil {
			return c.Now()
		}
		return time.Now()
	}

	sc := &ScheduleEl{
		firstDay:   ui.NewSignal(time.Sunday).OwnedWrite(),
		startHour:  ui.NewSignal(8).OwnedWrite(),
		endHour:    ui.NewSignal(21).OwnedWrite(),
		viewIdx:    ui.NewSignal(int(ScheduleWeek)).OwnedWrite(),
		hourHeight: 48,
		selectedID: ui.NewSignal("").OwnedWrite(),
		bordered:   ui.NewSignal(true).OwnedWrite(),
		tokSig:     theme.Signal(),
		locSig:     LocaleSignal(),
	}

	currentDate := ui.NewMemo(func() time.Time {
		if selectedDate != nil && !selectedDate.Get().IsZero() {
			return selectedDate.Get()
		}
		return nowFn()
	})
	weekStartMemo := ui.NewMemo(func() time.Time {
		return startOfWeek(currentDate.Get(), sc.firstDay.Get())
	})

	navDir := float32(1)
	lastDateKey := dateIntKey(weekStartMemo.Peek())
	lastViewIdx := sc.viewIdx.Peek()

	pageKey := func() struct {
		view int
		date int
	} {
		v := sc.viewIdx.Get()
		cur := currentDate.Get()
		ws := weekStartMemo.Get()
		dk := dateIntKey(ws)
		if ScheduleView(v) == ScheduleAgenda {
			dk = dateIntKey(cur)
		}
		if v != lastViewIdx {
			if v > lastViewIdx {
				navDir = 1
			} else {
				navDir = -1
			}
			lastViewIdx = v
			lastDateKey = dk
		} else if dk != lastDateKey {
			if dk > lastDateKey {
				navDir = 1
			} else {
				navDir = -1
			}
			lastDateKey = dk
		}
		return struct {
			view int
			date int
		}{view: v, date: dk}
	}

	stepDate := func(days int) {
		if selectedDate == nil {
			return
		}
		cur := currentDate.Peek()
		selectedDate.Set(cur.AddDate(0, 0, days))
		if sc.onChange != nil {
			sc.onChange()
		}
	}

	pickDate := func(day time.Time) {
		if selectedDate == nil {
			return
		}
		next, ok := computePickedDate(selectedDate.Peek(), day)
		if ok {
			selectedDate.Set(next)
			if sc.onChange != nil {
				sc.onChange()
			}
		}
	}

	sc.root = ui.Column().
		Style(
			s.Width(s.Fill),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := sc.tokSig.Get()
				if sc.bordered.Get() {
					return s.Of(
						s.Background(tok.BgSurface),
						s.Radius(tok.Radius.Container),
						s.BorderColor(tok.BorderSubtle),
					)
				}
				return s.Of(
					s.Background(tok.BgSurface),
					s.Radius(tok.Radius.Container),
					s.BorderColor(s.Transparent),
				)
			}),
		).
		Children(func() {
			// Top toolbar: < Today > + range label on left, Week / Agenda tabs on right.
			ui.Row().
				Style(
					s.Width(s.Fill),
					s.Padding(10, 12),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.Gap(10),
					s.NoShrink(true),
					s.BorderWidth(0, 0, 1, 0),
					s.Dynamic(func() s.Attr { return s.BorderColor(sc.tokSig.Get().BorderSubtle) }),
				).
				Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
						IconButton(func() string { return sc.locSig.Get().Previous }, IconChevronLeft()).Size(SizeSM).OnClick(func() {
							stepDays := 7
							if ScheduleView(sc.viewIdx.Peek()) == ScheduleAgenda {
								stepDays = 1
							}
							stepDate(-stepDays)
						})

						ui.ButtonBase().
							Label(func() string { return sc.locSig.Get().Today }).
							Style(
								s.Height(26),
								s.PaddingX(10),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.BorderWidth(1),
								s.Cursor(s.CursorPointer),
								motion.ColorTransition(),
								s.Dynamic(func() s.Attr {
									tok := sc.tokSig.Get()
									return s.Of(
										s.Radius(tok.Radius.Control),
										s.Background(tok.BgMuted),
										s.BorderColor(tok.BorderSubtle),
										s.Hover(s.Background(tok.BgHover)),
										s.Pressed(s.Background(tok.BgPressed)),
									)
								}),
							).
							OnClick(func() {
								pickDate(nowFn())
							}).
							Children(func() {
								ui.Text(func() string { return sc.locSig.Get().Today }).Style(
									s.SingleLine(true),
									s.FontSize(12),
									s.FontWeight(s.Medium),
									s.Dynamic(func() s.Attr { return s.TextColor(sc.tokSig.Get().TextPrimary) }),
								)
							})

						IconButton(func() string { return sc.locSig.Get().Next }, IconChevronRight()).Size(SizeSM).OnClick(func() {
							stepDays := 7
							if ScheduleView(sc.viewIdx.Peek()) == ScheduleAgenda {
								stepDays = 1
							}
							stepDate(stepDays)
						})

						ui.Text(func() string {
							loc := sc.locSig.Get()
							cur := currentDate.Get()
							if ScheduleView(sc.viewIdx.Get()) == ScheduleAgenda {
								return loc.WeekdaysShort[int(cur.Weekday())] + ", " + loc.FormatDate(cur)
							}
							ws := weekStartMemo.Get()
							we := ws.AddDate(0, 0, 6)
							return loc.FormatWeekRange(ws, we)
						}).Style(
							s.SingleLine(true),
							s.MarginLeft(4),
							s.FontWeight(s.Semibold),
							s.Dynamic(func() s.Attr {
								tok := sc.tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
							}),
						)
					})

					TabsWithIcons(sc.viewIdx,
						TabItem{LabelFunc: func() string { return sc.locSig.Get().ScheduleWeek }},
						TabItem{LabelFunc: func() string { return sc.locSig.Get().ScheduleAgenda }},
					).Size(SizeSM)
				})

			ui.Column().
				Style(s.Width(s.Fill), s.Grow(1), s.Overflow(s.Clip)).
				ChildExit(s.Dynamic(func() s.Attr {
					return motion.TabPageExitAttr(navDir, 24)
				})).
				Children(func() {
					ui.DynamicOn(pageKey, func(k struct {
						view int
						date int
					}) {
						ui.Column().Style(
							s.Position(s.Absolute),
							s.Insets(0),
							motion.TabPageTransition(navDir, 24),
						).Children(func() {
							if ScheduleView(k.view) == ScheduleAgenda {
								sc.renderAgenda(currentDate.Peek(), readEvents)
							} else {
								sc.renderWeekGrid(pickDate, currentDate.Peek(), nowFn, weekStartMemo.Peek(), readEvents)
							}
						})
					})
				})
		})

	return sc
}

type placedEvent struct {
	ev        ScheduleEvent
	startMin  float32
	endMin    float32
	lane      int
	laneCount int
}

func (sc *ScheduleEl) renderWeekGrid(
	pickDate func(time.Time),
	cur time.Time,
	nowFn func() time.Time,
	weekStart time.Time,
	readEvents func() []ScheduleEvent,
) {
	now := nowFn()
	const gutterW = float32(54)

	// Day column header strip.
	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Height(40),
			s.NoShrink(true),
			s.BorderWidth(0, 0, 1, 0),
			s.Dynamic(func() s.Attr {
				tok := sc.tokSig.Get()
				return s.Of(
					s.Background(cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.55)),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).
		Children(func() {
			ui.Box().Style(
				s.Width(gutterW),
				s.Height(40),
				s.NoShrink(true),
				s.BorderWidth(0, 1, 0, 0),
				s.Dynamic(func() s.Attr { return s.BorderColor(sc.tokSig.Get().BorderSubtle) }),
			)

			for d := 0; d < 7; d++ {
				dayIdx := d
				day := weekStart.AddDate(0, 0, dayIdx)
				isToday := sameCalendarDay(day, now)
				isSel := sameCalendarDay(day, cur)

				borderRight := float32(1)
				if dayIdx == 6 {
					borderRight = 0
				}

				ui.ButtonBase().
					Label(func() string {
						loc := sc.locSig.Get()
						return loc.WeekdaysShort[int(day.Weekday())] + " " + loc.FormatMonthDay(day)
					}).
					Style(
						s.Grow(1),
						s.Height(40),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Gap(5),
						s.Cursor(s.CursorPointer),
						s.BorderWidth(0, borderRight, 0, 0),
						motion.ColorTransition(),
						s.Dynamic(func() s.Attr {
							tok := sc.tokSig.Get()
							if isSel {
								return s.Of(s.Background(tok.BgSurface), s.BorderColor(tok.BorderSubtle.Alpha(0.6)))
							}
							return s.Of(
								s.Background(s.Transparent),
								s.BorderColor(tok.BorderSubtle.Alpha(0.6)),
								s.Hover(s.Background(tok.BgHover)),
							)
						}),
					).
					OnClick(func() { pickDate(day) }).
					Children(func() {
						ui.Text(func() string {
							return sc.locSig.Get().WeekdaysShort[int(day.Weekday())]
						}).Style(
							s.SingleLine(true),
							s.FontSize(11),
							s.FontWeight(s.Medium),
							s.Dynamic(func() s.Attr {
								tok := sc.tokSig.Get()
								if isToday {
									return s.TextColor(tok.Accent)
								}
								return s.TextColor(tok.TextSecondary)
							}),
						)

						ui.Row().Style(
							s.Width(22),
							s.Height(22),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Radius(11),
							s.Dynamic(func() s.Attr {
								tok := sc.tokSig.Get()
								if isToday {
									return s.Background(tok.Accent)
								}
								if isSel {
									return s.Background(tok.BgMuted)
								}
								return s.Background(s.Transparent)
							}),
						).Children(func() {
							ui.Text(fmt.Sprintf("%d", day.Day())).Style(
								s.SingleLine(true),
								s.FontSize(11.5),
								s.FontWeight(s.Semibold),
								s.Dynamic(func() s.Attr {
									tok := sc.tokSig.Get()
									if isToday {
										return s.TextColor(tok.AccentText)
									}
									return s.TextColor(tok.TextPrimary)
								}),
							)
						})
					})
			}
		})

	hourH := sc.hourHeight
	if hourH <= 0 {
		hourH = 48
	}

	// Scrollable timeline body.
	Scroll().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
		ui.DynamicOn(func() int {
			return sc.startHour.Get()*100 + sc.endHour.Get()
		}, func(hrKey int) {
			startH, endH := hrKey/100, hrKey%100
			if endH <= startH {
				startH, endH = 8, 21
			}
			totalH := float32(endH-startH) * hourH

			ui.Row().Style(s.Width(s.Fill), s.Height(totalH)).Children(func() {
				// Left hour gutter.
				ui.Column().Style(
					s.Width(gutterW),
					s.Height(totalH),
					s.NoShrink(true),
					s.BorderWidth(0, 1, 0, 0),
					s.Dynamic(func() s.Attr { return s.BorderColor(sc.tokSig.Get().BorderSubtle) }),
				).Children(func() {
					for h := startH; h < endH; h++ {
						ui.Row().Style(s.Width(s.Fill), s.Height(hourH), s.Padding(4, 8, 0, 4), s.Justify(s.End)).Children(func() {
							ui.Text(fmt.Sprintf("%02d:00", h)).Style(
								s.SingleLine(true),
								s.Font("monospace"),
								s.FontSize(10.5),
								s.Dynamic(func() s.Attr { return s.TextColor(sc.tokSig.Get().TextSecondary) }),
							)
						})
					}
				})

				// 7 Day columns.
				for d := 0; d < 7; d++ {
					dayIdx := d
					day := weekStart.AddDate(0, 0, dayIdx)
					isToday := sameCalendarDay(day, now)
					dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
					gridMin := time.Date(day.Year(), day.Month(), day.Day(), startH, 0, 0, 0, day.Location())
					gridMax := time.Date(day.Year(), day.Month(), day.Day(), endH, 0, 0, 0, day.Location())

					borderRight := float32(1)
					if dayIdx == 6 {
						borderRight = 0
					}

					colBox := ui.Box().Style(
						s.Grow(1),
						s.Height(totalH),
						s.Overflow(s.Clip),
						s.BorderWidth(0, borderRight, 0, 0),
						s.Dynamic(func() s.Attr {
							tok := sc.tokSig.Get()
							bg := s.Transparent
							if isToday {
								bg = tok.Accent.Alpha(0.035)
							}
							return s.Of(s.Background(bg), s.BorderColor(tok.BorderSubtle.Alpha(0.55)))
						}),
					).Draw(func(p *ui.Painter, r ui.Rect) {
						tok := sc.tokSig.Peek()
						lineCol := tok.BorderSubtle.Alpha(0.50)
						halfCol := tok.BorderSubtle.Alpha(0.22)
						for h := 1; h < endH-startH; h++ {
							y := r.Y + float32(h)*hourH
							p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, lineCol, 0)
						}
						for h := 0; h < endH-startH; h++ {
							y := r.Y + float32(h)*hourH + hourH/2
							p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: 1}, halfCol, 0)
						}
					})

					ui.Watch(sc.tokSig.Get, func(_, _ theme.Tokens) {
						colBox.Repaint()
					})

					colBox.Children(func() {
						placedMemo := ui.NewMemoFunc(func() []placedEvent {
							return layoutDayEvents(dayStart, gridMin, gridMax, startH, endH, readEvents())
						}, nil)

						ui.For(placedMemo.Get, func(pe placedEvent) string {
							return fmt.Sprintf("%s|%s|%s|%d|%d|%d", pe.ev.ID, pe.ev.Title, pe.ev.Location, pe.ev.Start.UnixNano(), pe.ev.End.UnixNano(), pe.lane)
						}, func(pe placedEvent) {
							topY := (pe.startMin / 60.0) * hourH
							evH := ((pe.endMin - pe.startMin) / 60.0) * hourH
							if evH < 22 {
								evH = 22
							}
							lanes := pe.laneCount
							if lanes < 1 {
								lanes = 1
							}

							isSelected := ui.NewMemo(func() bool {
								sid := sc.selectedID.Get()
								return sid != "" && sid == pe.ev.ID
							})

							colWReader := colBox.Size()

							evBtn := ui.ButtonBase().
								Label(pe.ev.Title).
								Style(
									s.Position(s.Absolute),
									s.Direction(s.Horizontal),
									s.Align(s.Start),
									s.Padding(3, 5, 3, 4),
									s.Gap(5),
									s.Radius(6),
									s.Overflow(s.Clip),
									s.Cursor(s.CursorPointer),
									motion.ColorTransition(),
									s.Dynamic(func() s.Attr {
										tok := sc.tokSig.Get()
										colW := colWReader.Get().Width
										if colW <= 1 {
											colW = 110
										}
										avail := colW - 4
										laneW := avail/float32(lanes) - 2
										if laneW < 24 {
											laneW = 24
										}
										leftX := 2 + (avail/float32(lanes))*float32(pe.lane)

										accent, _, _ := resolveEventAccent(tok, pe.ev)
										mixRatio := float32(0.84)
										if tok.IsDark {
											mixRatio = 0.76
										}
										evBg := cachedMixOklab(accent, tok.BgSurface, mixRatio)
										sel := isSelected.Get()
										bw := float32(1)
										bc := accent.Alpha(0.28)
										if sel {
											bw = 1.25
											bc = accent
											evBg = cachedMixOklab(accent, tok.BgSurface, mixRatio-0.06)
										}
										return s.Of(
											s.Left(leftX),
											s.Top(topY+1),
											s.Width(laneW),
											s.Height(evH-2),
											s.Background(evBg),
											s.BorderWidth(bw),
											s.BorderColor(bc),
											s.Hover(s.Background(cachedMixOklab(accent, tok.BgSurface, mixRatio-0.06))),
											s.Pressed(s.Background(cachedMixOklab(accent, tok.BgSurface, mixRatio-0.12))),
										)
									}),
								).
								OnClick(func() {
									sc.selectedID.Set(pe.ev.ID)
									if sc.onEventClick != nil {
										sc.onEventClick(pe.ev)
									}
								})

							evBtn.Children(func() {
								ui.Box().Style(
									s.Width(3),
									s.Height(s.Fill),
									s.Radius(1.5),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr {
										accent, _, _ := resolveEventAccent(sc.tokSig.Get(), pe.ev)
										return s.Background(accent)
									}),
								)
								ui.Column().Style(s.Grow(1), s.Gap(1), s.Overflow(s.Clip)).Children(func() {
									ui.Text(pe.ev.Title).Style(
										s.SingleLine(true),
										s.FontSize(11),
										s.FontWeight(s.Semibold),
										s.Dynamic(func() s.Attr { return s.TextColor(sc.tokSig.Get().TextPrimary) }),
									)
									if evH >= 38 {
										timeStr := fmt.Sprintf("%s–%s", pe.ev.Start.Format("15:04"), pe.ev.End.Format("15:04"))
										ui.Text(timeStr).Style(
											s.SingleLine(true),
											s.Font("monospace"),
											s.FontSize(10),
											s.Dynamic(func() s.Attr {
												_, fg, _ := resolveEventAccent(sc.tokSig.Get(), pe.ev)
												return s.TextColor(fg)
											}),
										)
									}
									if evH >= 56 && pe.ev.Location != "" {
										ui.Text(pe.ev.Location).Style(
											s.SingleLine(true),
											s.FontSize(10),
											s.Dynamic(func() s.Attr { return s.TextColor(sc.tokSig.Get().TextSecondary) }),
										)
									}
								})
							})
						})

						// Current time indicator line on Today.
						if isToday {
							nowMin := float32(now.Hour()-startH)*60 + float32(now.Minute())
							if nowMin >= 0 && nowMin <= float32(endH-startH)*60 {
								nowY := (nowMin / 60.0) * hourH
								ui.Box().Style(
									s.Position(s.Absolute),
									s.Left(0),
									s.Right(0),
									s.Top(nowY),
									s.Height(1.5),
									s.Dynamic(func() s.Attr { return s.Background(sc.tokSig.Get().Danger) }),
								)
								ui.Box().Style(
									s.Position(s.Absolute),
									s.Left(-3),
									s.Top(nowY-2.25),
									s.Width(6),
									s.Height(6),
									s.Radius(3),
									s.Dynamic(func() s.Attr { return s.Background(sc.tokSig.Get().Danger) }),
								)
							}
						}
					})
				}
			})
		})
	})
}

func resolveEventAccent(tok theme.Tokens, ev ScheduleEvent) (accent, fg s.Color, ok bool) {
	accent, _, _, fg = toneColors(tok, ev.Tone)
	if ev.Tone == ToneNeutral {
		accent = tok.Accent
		fg = tok.Accent
	}
	if ev.Color.IsSet() {
		accent = ev.Color
		fg = ev.Color
	}
	return accent, fg, true
}

func (sc *ScheduleEl) renderAgenda(cur time.Time, readEvents func() []ScheduleEvent) {
	dayStart := time.Date(cur.Year(), cur.Month(), cur.Day(), 0, 0, 0, 0, cur.Location())
	dayEnd := dayStart.AddDate(0, 0, 1)

	dayEventsMemo := ui.NewMemoFunc(func() []ScheduleEvent {
		var list []ScheduleEvent
		for _, ev := range readEvents() {
			if ev.End.After(dayStart) && ev.Start.Before(dayEnd) {
				list = append(list, ev)
			}
		}
		sort.Slice(list, func(i, j int) bool {
			return list[i].Start.Before(list[j].Start)
		})
		return list
	}, nil)

	Scroll().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
		ui.Show(func() bool { return len(dayEventsMemo.Get()) == 0 }, func() {
			EmptyState(
				func() string { return sc.locSig.Get().NoEventsTitle },
				func() string { return sc.locSig.Get().FormatNoEventsDesc(cur) },
			).
				Compact().
				Fill()
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				ui.For(dayEventsMemo.Get, func(ev ScheduleEvent) string {
					return fmt.Sprintf("%s|%s|%s|%d|%d", ev.ID, ev.Title, ev.Location, ev.Start.UnixNano(), ev.End.UnixNano())
				}, func(item ScheduleEvent) {
					isSel := ui.NewMemo(func() bool {
						sid := sc.selectedID.Get()
						return sid != "" && sid == item.ID
					})

					ui.ButtonBase().
						Label(item.Title).
						Style(
							s.Width(s.Fill),
							s.Padding(10, 12),
							s.Direction(s.Horizontal),
							s.Align(s.Center),
							s.Gap(12),
							s.Radius(8),
							s.BorderWidth(1),
							s.Cursor(s.CursorPointer),
							motion.ColorTransition(),
							s.Dynamic(func() s.Attr {
								tok := sc.tokSig.Get()
								accent, _, _ := resolveEventAccent(tok, item)
								if isSel.Get() {
									return s.Of(
										s.Background(cachedMixOklab(accent, tok.BgSurface, 0.86)),
										s.BorderColor(accent),
									)
								}
								return s.Of(
									s.Background(tok.BgCanvas),
									s.BorderColor(tok.BorderSubtle),
									s.Hover(s.Background(tok.BgHover), s.BorderColor(tok.BorderStrong)),
									s.Pressed(s.Background(tok.BgPressed)),
								)
							}),
						).
						OnClick(func() {
							sc.selectedID.Set(item.ID)
							if sc.onEventClick != nil {
								sc.onEventClick(item)
							}
						}).
						Children(func() {
							ui.Box().Style(
								s.Width(3),
								s.Height(30),
								s.Radius(1.5),
								s.NoShrink(true),
								s.Dynamic(func() s.Attr {
									accent, _, _ := resolveEventAccent(sc.tokSig.Get(), item)
									return s.Background(accent)
								}),
							)

							ui.Column().Style(s.Width(92), s.NoShrink(true), s.Gap(2)).Children(func() {
								ui.Text(item.Start.Format("15:04")).Style(
									s.SingleLine(true),
									s.Font("monospace"),
									s.FontSize(12),
									s.FontWeight(s.Semibold),
									s.Dynamic(func() s.Attr {
										_, fg, _ := resolveEventAccent(sc.tokSig.Get(), item)
										return s.TextColor(fg)
									}),
								)
								ui.Text(item.End.Format("15:04")).Style(
									s.SingleLine(true),
									s.Font("monospace"),
									s.FontSize(11),
									s.Dynamic(func() s.Attr { return s.TextColor(sc.tokSig.Get().TextSecondary) }),
								)
							})

							ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
								ui.Text(item.Title).Style(
									s.SingleLine(true),
									s.FontWeight(s.Semibold),
									s.Dynamic(func() s.Attr {
										tok := sc.tokSig.Get()
										return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
									}),
								)
								if item.Location != "" {
									ui.Text(item.Location).Style(
										s.SingleLine(true),
										s.Dynamic(func() s.Attr {
											tok := sc.tokSig.Get()
											return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
										}),
									)
								}
							})
						})
				})
			})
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
		st := ev.Start
		if st.Before(gridMin) {
			st = gridMin
		}
		en := ev.End
		if en.After(gridMax) {
			en = gridMax
		}
		sMin := float32(st.Sub(gridMin).Minutes())
		eMin := float32(en.Sub(gridMin).Minutes())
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

// FirstWeekday sets the first column weekday in Week view (default time.Sunday).
func (sc *ScheduleEl) FirstWeekday(d time.Weekday) *ScheduleEl {
	sc.firstDay.Set(d)
	return sc
}

// HourRange sets the visible start and end hours (24h, e.g. 8, 21).
func (sc *ScheduleEl) HourRange(startHour, endHour int) *ScheduleEl {
	if endHour > startHour && startHour >= 0 && endHour <= 24 {
		sc.startHour.Set(startHour)
		sc.endHour.Set(endHour)
	}
	return sc
}

// View switches between ScheduleWeek and ScheduleAgenda.
func (sc *ScheduleEl) View(v ScheduleView) *ScheduleEl {
	sc.viewIdx.Set(int(v))
	return sc
}

// Height fixes the schedule widget height in DIPs.
func (sc *ScheduleEl) Height(h float32) *ScheduleEl {
	sc.root.Style(s.Height(h))
	return sc
}

// Fill stretches the schedule widget to fill its parent.
func (sc *ScheduleEl) Fill() *ScheduleEl {
	sc.root.Style(s.Width(s.Fill), s.Height(s.Fill))
	return sc
}

// Borderless removes the outer 1px border.
func (sc *ScheduleEl) Borderless() *ScheduleEl {
	sc.bordered.Set(false)
	return sc
}

// SelectedID returns the ID of the currently selected event, if any.
func (sc *ScheduleEl) SelectedID() string {
	return sc.selectedID.Get()
}

// OnChange registers a callback invoked when the selected date changes via navigation controls.
func (sc *ScheduleEl) OnChange(fn func()) *ScheduleEl {
	sc.onChange = fn
	return sc
}

// OnEventClick registers a callback invoked when an event block or agenda card is clicked.
func (sc *ScheduleEl) OnEventClick(fn func(ScheduleEvent)) *ScheduleEl {
	sc.onEventClick = fn
	return sc
}

// Element returns the underlying ui.Element.
func (sc *ScheduleEl) Element() ui.Element {
	return sc.root
}
