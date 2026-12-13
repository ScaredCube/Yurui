package main

import (
	"fmt"
	"slices"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderSchedule() {
	firstDayMemo := ui.NewMemo(func() time.Weekday {
		if a.schedFirstMonday.Get() {
			return time.Monday
		}
		return time.Sunday
	})

	markersMemo := ui.NewMemoFunc(func() []yui.CalendarMarker {
		evs := a.schedEvents.Get()
		out := make([]yui.CalendarMarker, len(evs))
		for i, ev := range evs {
			out[i] = yui.CalendarMarker{Date: ev.Start, Tone: ev.Tone}
		}
		return out
	}, nil)

	// 1. DatePicker, TimePicker & Month Calendar
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("DatePicker, TimePicker & Calendar", "Sunday week start by default (customizable via FirstWeekday), plus HH:MM time selector and event dot markers")

		var dp *yui.DatePickerEl
		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			ui.Row().Style(
				s.Align(s.Center),
				s.Wrap(true),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				dp = yui.DatePicker(a.schedDate).
					Markers(markersMemo).
					Clearable(true).
					Width(176)
				ui.Effect(func() { dp.FirstWeekday(firstDayMemo.Get()) })

				yui.TimePicker(a.schedTime).
					StepMinutes(5).
					Width(120)
			})

			yui.Switch(a.schedFirstMonday, "Start week on Monday")
		})

		yui.Divider()

		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Start),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.LG) }),
		).Children(func() {
			cal := yui.Calendar(a.schedDate).Markers(markersMemo)
			ui.Effect(func() { cal.FirstWeekday(firstDayMemo.Get()) })

			ui.Column().Style(
				s.Grow(1),
				s.MinWidth(260),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				summary := ui.NewMemo(func() string {
					d := a.schedDate.Get()
					dateStr := "None"
					if !d.IsZero() {
						dateStr = d.Format("Mon, Jan 2, 2006")
					}
					timeStr := a.schedTime.Get().Format("15:04")
					return fmt.Sprintf("%s · %s (Week starts %s)", dateStr, timeStr, firstDayMemo.Get().String())
				})

				yui.Alert("Selected Date & Time", summary).
					Tone(yui.ToneAccent).
					FillWidth()

				ui.Row().Style(
					s.Align(s.Center),
					s.Wrap(true),
					s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
				).Children(func() {
					yui.PrimaryButton("+ Add Event at Selected Time").OnClick(func() {
						base := a.schedDate.Peek()
						if base.IsZero() {
							base = time.Now()
						}
						tm := a.schedTime.Peek()
						start := time.Date(base.Year(), base.Month(), base.Day(), tm.Hour(), tm.Minute(), 0, 0, base.Location())
						ev := yui.ScheduleEvent{
							ID:       fmt.Sprintf("ev-%d", a.nextEventID),
							Title:    fmt.Sprintf("Custom Session #%d", a.nextEventID),
							Location: "Added from Lab",
							Start:    start,
							End:      start.Add(time.Hour),
							Tone:     yui.ToneSuccess,
						}
						a.nextEventID++
						a.schedEvents.Set(append(slices.Clone(a.schedEvents.Peek()), ev))
						yui.ShowToast("Event Added", start.Format("Jan 2 · 15:04"), yui.ToneSuccess)
					})
					yui.Button("Jump to Today").OnClick(func() {
						now := time.Now()
						a.schedDate.Set(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()))
						cal.JumpToSelected()
					})
				})

				// Live list of events on the selected date with directional page-flip animation
				// and right-click ContextMenu for editing or deleting.
				dayEventsMemo := ui.NewMemoFunc(func() []yui.ScheduleEvent {
					d := a.schedDate.Get()
					if d.IsZero() {
						return nil
					}
					sy, sm, sd := d.Date()
					var dayEvents []yui.ScheduleEvent
					for _, ev := range a.schedEvents.Get() {
						ey, em, ed := ev.Start.Date()
						if ey == sy && em == sm && ed == sd {
							dayEvents = append(dayEvents, ev)
						}
					}
					sort.Slice(dayEvents, func(i, j int) bool {
						return dayEvents[i].Start.Before(dayEvents[j].Start)
					})
					return dayEvents
				}, nil)

				prevDK := 0
				dayDir := float32(1)
				dateKeyFn := func() int {
					d := a.schedDate.Get()
					dk := 0
					if !d.IsZero() {
						sy, sm, sd := d.Date()
						dk = sy*10000 + int(sm)*100 + sd
					}
					if prevDK != 0 && dk != prevDK {
						if dk > prevDK {
							dayDir = 1
						} else {
							dayDir = -1
						}
					}
					prevDK = dk
					return dk
				}

				ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.MarginTop(4)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Text("Events on Selected Day").Style(
								s.SingleLine(true),
								s.FontSize(12),
								s.FontWeight(s.Semibold),
								s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextSecondary) }),
							)
							ui.Text("· Right-click to edit").Style(
								s.SingleLine(true),
								s.FontSize(11),
								s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextDisabled) }),
							)
						})
						yui.Badge(func() string { return fmt.Sprintf("%d", len(dayEventsMemo.Get())) }).Tone(yui.ToneAccent)
					})

					ui.Column().
						Style(s.Width(s.Fill), s.Height(168), s.Overflow(s.Clip)).
						ChildExit(s.Dynamic(func() s.Attr {
							return motion.TabPageExitAttr(dayDir, 20)
						})).
						Children(func() {
							ui.DynamicOn(dateKeyFn, func(_ int) {
								ui.Column().Style(
									s.Position(s.Absolute),
									s.Insets(0),
									motion.TabPageTransition(dayDir, 20),
								).Children(func() {
									yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
										ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
											ui.Show(func() bool { return len(dayEventsMemo.Get()) == 0 }, func() {
												ui.Text("No events on this date yet.").Style(
													s.FontSize(12),
													s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextDisabled) }),
												)
											}, func() {
												ui.For(dayEventsMemo.Get, func(ev yui.ScheduleEvent) string {
													return fmt.Sprintf("%s|%d|%d", ev.ID, ev.Start.Unix(), ev.End.Unix())
												}, func(evCopy yui.ScheduleEvent) {
													card := ui.Row().
														Style(
															s.Width(s.Fill),
															s.Padding(6, 10),
															s.Align(s.Center),
															s.Justify(s.SpaceBetween),
															s.Gap(8),
															s.BorderWidth(1),
															s.Cursor(s.CursorPointer),
															motion.ColorTransition(),
															s.Dynamic(func() s.Attr {
																tok := theme.Current()
																return s.Of(
																	s.Radius(tok.Radius.Control),
																	s.Background(tok.BgMuted),
																	s.BorderColor(tok.BorderSubtle),
																	s.Hover(s.Background(tok.BgHover), s.BorderColor(tok.BorderStrong)),
																)
															}),
														).
														Children(func() {
															ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Shrink(1)).Children(func() {
																ui.Box().Style(
																	s.Width(6),
																	s.Height(6),
																	s.Radius(3),
																	s.NoShrink(true),
																	s.Dynamic(func() s.Attr { return s.Background(theme.Current().Accent) }),
																)
																ui.Text(evCopy.Title).Style(
																	s.SingleLine(true),
																	s.FontSize(12),
																	s.FontWeight(s.Medium),
																	s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextPrimary) }),
																)
															})
															ui.Text(fmt.Sprintf("%s–%s", evCopy.Start.Format("15:04"), evCopy.End.Format("15:04"))).Style(
																s.SingleLine(true),
																s.Font("monospace"),
																s.FontSize(11),
																s.NoShrink(true),
																s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextSecondary) }),
															)
														})

													menuOpen := ui.NewSignal(false)
													yui.ContextMenu(card, menuOpen, func(m *yui.MenuScope) {
														m.Item("Edit Event...", func() {
															a.editEventID = evCopy.ID
															a.editEventTitle.Set(evCopy.Title)
															a.editEventLoc.Set(evCopy.Location)
															a.editEventTime.Set(evCopy.Start)
															a.editEventOpen.Set(true)
														})
														m.Item("Move +1 Hour", func() {
															evs := slices.Clone(a.schedEvents.Peek())
															for i := range evs {
																if evs[i].ID == evCopy.ID {
																	evs[i].Start = evs[i].Start.Add(time.Hour)
																	evs[i].End = evs[i].End.Add(time.Hour)
																	break
																}
															}
															a.schedEvents.Set(evs)
															yui.ShowToast("Event Moved", evCopy.Title+" (+1h)", yui.ToneAccent)
														})
														m.Separator()
														m.DangerItem("Delete Event", func() {
															cur := a.schedEvents.Peek()
															next := make([]yui.ScheduleEvent, 0, len(cur))
															for _, item := range cur {
																if item.ID != evCopy.ID {
																	next = append(next, item)
																}
															}
															a.schedEvents.Set(next)
															yui.ShowToast("Event Deleted", evCopy.Title, yui.ToneWarning)
														})
													})
												})
											})
										})
									})
								})
							})
						})
				})
			})
		})
	})

	// 2. Schedule (Week Timeline & Agenda)
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Schedule (Week Timeline & Agenda)", "Continuous vertical time grid with overlap lanes, current-time indicator, and day agenda list")

		sched := yui.Schedule(a.schedDate, a.schedEvents).
			HourRange(8, 20).
			Height(440).
			OnEventClick(func(ev yui.ScheduleEvent) {
				yui.ShowToast(ev.Title, fmt.Sprintf("%s–%s · %s", ev.Start.Format("15:04"), ev.End.Format("15:04"), ev.Location), ev.Tone)
			})
		ui.Effect(func() { sched.FirstWeekday(firstDayMemo.Get()) })
	})
}
