package main

import (
	"fmt"
	"sort"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderSchedule(c *ui.Context, tok theme.Tokens) {
	firstDay := time.Sunday
	if a.schedFirstMonday {
		firstDay = time.Monday
	}

	markers := make([]yui.CalendarMarker, len(a.schedEvents))
	for i, ev := range a.schedEvents {
		markers[i] = yui.CalendarMarker{Date: ev.Start, Tone: ev.Tone}
	}

	// 1. DatePicker, TimePicker & Month Calendar
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "DatePicker, TimePicker & Calendar", "Sunday week start by default (customizable via FirstWeekday), plus HH:MM time selector and event dot markers")

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(tok.Space.MD).Children(func() {
			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
				yui.DatePicker(c, &a.schedDate).
					FirstWeekday(firstDay).
					Markers(markers).
					Clearable(true).
					Width(176)

				yui.TimePicker(c, &a.schedTime).
					StepMinutes(5).
					Width(120)
			})

			yui.Switch(c, &a.schedFirstMonday).Label("Start week on Monday")
		})

		yui.Divider(c)

		ui.Row(c).FillWidth().Gap(tok.Space.LG).AlignItems(ui.Start).Wrap().Children(func() {
			yui.Calendar(c, &a.schedDate).
				FirstWeekday(firstDay).
				Markers(markers).
				JumpSeq(a.schedJumpSeq)

			ui.Column(c).Grow(1).MinWidth(260).Gap(tok.Space.SM).Children(func() {
				dateStr := "None"
				if !a.schedDate.IsZero() {
					dateStr = a.schedDate.Format("Mon, Jan 2, 2006")
				}
				timeStr := a.schedTime.Format("15:04")

				yui.Alert(c, "Selected Date & Time", fmt.Sprintf("%s · %s (Week starts %s)", dateStr, timeStr, firstDay.String())).
					Tone(yui.ToneAccent).
					FillWidth()

				ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Wrap().Children(func() {
					if yui.PrimaryButton(c, "+ Add Event at Selected Time").Clicked() {
						base := a.schedDate
						if base.IsZero() {
							base = time.Now()
						}
						start := time.Date(base.Year(), base.Month(), base.Day(), a.schedTime.Hour(), a.schedTime.Minute(), 0, 0, base.Location())
						a.schedEvents = append(a.schedEvents, yui.ScheduleEvent{
							ID:       fmt.Sprintf("ev-%d", a.nextEventID),
							Title:    fmt.Sprintf("Custom Session #%d", a.nextEventID),
							Location: "Added from Lab",
							Start:    start,
							End:      start.Add(time.Hour),
							Tone:     yui.ToneSuccess,
						})
						a.nextEventID++
						yui.ShowToast(c, "Event Added", start.Format("Jan 2 · 15:04"), yui.ToneSuccess)
					}
					if yui.Button(c, "Jump to Today").Clicked() {
						now := time.Now()
						a.schedDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
						a.schedJumpSeq++
					}
				})

				// Live list of events on the selected date with directional page-flip animation
				// and right-click ContextMenu for editing or deleting.
				var dayEvents []yui.ScheduleEvent
				curDateKey := 0
				if !a.schedDate.IsZero() {
					sy, sm, sd := a.schedDate.Date()
					curDateKey = sy*10000 + int(sm)*100 + sd
					for _, ev := range a.schedEvents {
						ey, em, ed := ev.Start.Date()
						if ey == sy && em == sm && ed == sd {
							dayEvents = append(dayEvents, ev)
						}
					}
					sort.Slice(dayEvents, func(i, j int) bool {
						return dayEvents[i].Start.Before(dayEvents[j].Start)
					})
				}

				if a.schedPrevDateKey == 0 {
					a.schedPrevDateKey = curDateKey
					a.schedDayDir = 1
				} else if curDateKey != a.schedPrevDateKey {
					if curDateKey > a.schedPrevDateKey {
						a.schedDayDir = 1
					} else {
						a.schedDayDir = -1
					}
					a.schedPrevDateKey = curDateKey
				}
				dir := a.schedDayDir
				if dir == 0 {
					dir = 1
				}

				type eventMenuKey struct{}
				type eventMenuState struct {
					open bool
				}

				ui.Column(c).FillWidth().Gap(6).MarginTop(4).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
							ui.Text(c, "Events on Selected Day").
								SingleLine().
								FontSize(12).
								FontWeight(600).
								TextColor(tok.TextSecondary)
							ui.Text(c, "· Right-click to edit").
								SingleLine().
								FontSize(11).
								TextColor(tok.TextDisabled)
						})
						yui.Badge(c, fmt.Sprintf("%d", len(dayEvents))).Tone(yui.ToneAccent)
					})

					listHost := ui.Column(c).FillWidth().Height(168).Clip()
					listHost.ChildExit(motion.TabPageExitMotion(dir, 20))
					listHost.Children(func() {
						ui.Column(c.Key(curDateKey)).
							Absolute().
							Fill().
							Transition(motion.TabPageTransition(dir, 20)).
							Children(func() {
								yui.Scroll(c).Fill().Children(func() {
									ui.Column(c).FillWidth().Gap(6).Children(func() {
										if len(dayEvents) == 0 {
											ui.Text(c, "No events on this date yet.").
												FontSize(12).
												TextColor(tok.TextDisabled)
										} else {
											for _, ev := range dayEvents {
												evCopy := ev
												card := ui.Row(c.Key(evCopy.ID)).
													FillWidth().
													Padding(6, 10).
													Radius(tok.Radius.Control).
													AlignItems(ui.Center).
													Justify(ui.SpaceBetween).
													Gap(8).
													Cursor(ui.CursorPointer).
													Transition(motion.ColorTransition())

												bg := tok.BgMuted
												border := tok.BorderSubtle
												if card.Hovered() {
													bg = tok.BgHover
													border = tok.BorderStrong
												}
												card.Background(bg).Border(1, border).Children(func() {
													ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(1).Children(func() {
														ui.Box(c).Size(6, 6).Radius(3).Shrink(0).Background(tok.Accent)
														ui.Text(c, evCopy.Title).
															SingleLine().
															FontSize(12).
															FontWeight(500).
															TextColor(tok.TextPrimary)
													})
													ui.Text(c, fmt.Sprintf("%s–%s", evCopy.Start.Format("15:04"), evCopy.End.Format("15:04"))).
														SingleLine().
														Font("monospace").
														FontSize(11).
														TextColor(tok.TextSecondary).
														Shrink(0)
												})

												menuSt := ui.Local(card, eventMenuKey{}, func() eventMenuState {
													return eventMenuState{}
												})
												if menuSt != nil {
													yui.ContextMenu(c, card, &menuSt.open, func(m *yui.MenuScope) {
														m.Item("Edit Event...", func() {
															a.editEventID = evCopy.ID
															a.editEventTitle = evCopy.Title
															a.editEventLoc = evCopy.Location
															a.editEventTime = evCopy.Start
															a.editEventOpen = true
														})
														m.Item("Move +1 Hour", func() {
															for i := range a.schedEvents {
																if a.schedEvents[i].ID == evCopy.ID {
																	a.schedEvents[i].Start = a.schedEvents[i].Start.Add(time.Hour)
																	a.schedEvents[i].End = a.schedEvents[i].End.Add(time.Hour)
																	break
																}
															}
															yui.ShowToast(c, "Event Moved", evCopy.Title+" (+1h)", yui.ToneAccent)
														})
														m.Separator()
														m.DangerItem("Delete Event", func() {
															for i := range a.schedEvents {
																if a.schedEvents[i].ID == evCopy.ID {
																	a.schedEvents = append(a.schedEvents[:i], a.schedEvents[i+1:]...)
																	break
																}
															}
															yui.ShowToast(c, "Event Deleted", evCopy.Title, yui.ToneWarning)
														})
													})
												}
											}
										}
									})
								})
							})
					})
				})
			})
		})
	})

	// 2. Schedule (Week Timeline & Agenda)
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Schedule (Week Timeline & Agenda)", "Continuous vertical time grid with overlap lanes, current-time indicator, and day agenda list")

		sched := yui.Schedule(c, &a.schedDate, a.schedEvents).
			FirstWeekday(firstDay).
			HourRange(8, 20).
			Height(440)

		if ev, ok := sched.ClickedEvent(); ok {
			yui.ShowToast(c, ev.Title, fmt.Sprintf("%s–%s · %s", ev.Start.Format("15:04"), ev.End.Format("15:04"), ev.Location), ev.Tone)
		}
	})
}
