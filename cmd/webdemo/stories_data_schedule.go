package main

import (
	"fmt"
	"slices"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *demoApp) storyTable() {
	a.sectionBlock("Virtualized Table (Resizable Columns & Selection)", func() {
		type headerRow struct {
			name, val, bytes string
		}
		rows := []headerRow{
			{"Content-Type", "application/json; charset=utf-8", "31 B"},
			{"Cache-Control", "no-store, max-age=0", "19 B"},
			{"X-RateLimit-Remaining", "98", "2 B"},
			{"X-Request-Id", "req_01hf8z9q2k4m", "16 B"},
			{"Vary", "Origin, Accept-Encoding", "23 B"},
		}
		cols := []ui.TableColumn{
			{Title: "Header", Width: 200},
			{Title: "Value", MinWidth: 220},
			{Title: "Size", Width: 80, Align: s.End},
		}
		yui.Table(rows, func(r headerRow) string { return r.name }, cols, func(r headerRow, col int) {
			switch col {
			case 0:
				ui.Text(r.name).Style(s.SingleLine(true), s.Font("monospace"), s.FontSize(12), s.Dynamic(func() s.Attr {
					return s.TextColor(a.tokSig.Get().Accent)
				}))
			case 1:
				ui.Text(r.val).Style(s.SingleLine(true), s.Font("monospace"), s.FontSize(12), s.Dynamic(func() s.Attr {
					return s.TextColor(a.tokSig.Get().TextPrimary)
				}))
			default:
				ui.Text(r.bytes).Style(s.SingleLine(true), s.Font("monospace"), s.FontSize(12), s.Dynamic(func() s.Attr {
					return s.TextColor(a.tokSig.Get().TextSecondary)
				}))
			}
		}).Select(a.tableSel).Height(220).FillWidth()
	})
}

func (a *demoApp) storyEditTable() {
	a.sectionBlock("Editable Table", func() {
		paramCols := []yui.EditColumn{
			{Title: "Key", Width: 160, MinWidth: 90},
			{Title: "Value", Width: 190, MinWidth: 110},
			{Title: "Description", Grow: 1, MinWidth: 120},
		}

		yui.EditTable(a.params, func(p demoParam) int { return p.id }, paramCols,
			func(p demoParam) yui.EditRowMeta {
				return yui.EditRowMeta{
					Enabled: p.enabled,
					OnDelete: func() {
						cur := a.params.Peek()
						next := make([]demoParam, 0, len(cur))
						for _, row := range cur {
							if row.id != p.id {
								next = append(next, row)
							}
						}
						a.params.Set(next)
					},
				}
			},
			func(p demoParam, col int) {
				switch col {
				case 0:
					yui.InlineInput(p.key).Label("Parameter key").Placeholder("Key").Monospace()
				case 1:
					yui.InlineInput(p.val).Label("Parameter value").Placeholder("Value").Monospace()
				default:
					yui.InlineInput(p.desc).Label("Parameter description").Placeholder("Description")
				}
			},
		).AddAction("+ Add Parameter", func() {
			next := append(slices.Clone(a.params.Peek()), newDemoParam(a.nextParamID, true, "", "", ""))
			a.nextParamID++
			a.params.Set(next)
		})
	})
}

func (a *demoApp) storyCodeEditor() {
	a.sectionBlock("CodeEditor (Editable JSON + Format)", func() {
		yui.CodeEditor(a.codeJSON, yui.LangJSON).Title("request.json").Height(200)
	})

	a.sectionBlock("CodeView (JSON / HTTP / Go)", func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			yui.Tabs(a.codePreviewLang, "JSON", "HTTP", "Go").Size(yui.SizeSM)
		})
		ui.DynamicOn(a.codePreviewLang.Get, func(langIdx int) {
			switch langIdx {
			case 1:
				previewText := "HTTP/1.1 200 OK\nContent-Type: application/json; charset=utf-8\nCache-Control: no-store\n\n{\n  \"ok\": true,\n  \"latencyMs\": 18\n}"
				yui.CodeView(previewText, yui.LangHTTP).Title("response.http").Height(150)
			case 2:
				previewText := "func main() {\n\ttok := theme.Dark(theme.PresetLavender)\n\ttheme.Apply(tok)\n\tyui.PrimaryButton(\"Continue\")\n}"
				yui.CodeView(previewText, yui.LangCode).Title("main.go").Height(150)
			default:
				yui.CodeView(a.codeJSON, yui.LangJSON).Title("response.json").Height(150)
			}
		})
	})
}

func (a *demoApp) storyCalendarPickers() {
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

	var cal *yui.CalendarEl
	a.sectionBlock("DatePicker & TimePicker", func() {
		var dp *yui.DatePickerEl
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
				dp = yui.DatePicker(a.schedDate).Markers(markersMemo).Clearable(true).Width(176)
				ui.Effect(func() { dp.FirstWeekday(firstDayMemo.Get()) })
				yui.TimePicker(a.schedTime).StepMinutes(5).Width(120)
				yui.Button("Today").OnClick(func() {
					now := time.Now()
					a.schedDate.Set(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()))
					if cal != nil {
						cal.JumpToSelected()
					}
				})
			})
			yui.Switch(a.schedFirstMonday, "Monday first")
		})
	})

	a.sectionBlock("Calendar & Day Agenda", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Start), s.Gap(24)).Children(func() {
			cal = yui.Calendar(a.schedDate).Markers(markersMemo)
			ui.Effect(func() { cal.FirstWeekday(firstDayMemo.Get()) })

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
				sort.Slice(dayEvents, func(i, j int) bool { return dayEvents[i].Start.Before(dayEvents[j].Start) })
				return dayEvents
			}, nil)

			ui.Column().Style(s.Grow(1), s.MinWidth(240), s.Gap(8)).Children(func() {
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

				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
					ui.Text("Events").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr {
						return s.TextColor(a.tokSig.Get().TextSecondary)
					}))
					yui.Badge(func() string { return fmt.Sprintf("%d", len(dayEventsMemo.Get())) }).Tone(yui.ToneAccent)
				})

				ui.Column().
					Style(s.Width(s.Fill), s.Height(184), s.Overflow(s.Clip)).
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
											yui.EmptyState("No Events", "Select another date.").Compact()
										}, func() {
											ui.For(dayEventsMemo.Get, func(ev yui.ScheduleEvent) string { return ev.ID }, func(evCopy yui.ScheduleEvent) {
												ui.Row().Style(
													s.Width(s.Fill), s.Padding(8, 10), s.Justify(s.SpaceBetween), s.Align(s.Center), s.BorderWidth(1),
													motion.ColorTransition(),
													s.Dynamic(func() s.Attr {
														tok := a.tokSig.Get()
														return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.BgSurface), s.BorderColor(tok.BorderSubtle))
													}),
												).Children(func() {
													ui.Text(evCopy.Title).Style(s.SingleLine(true), s.FontSize(12), s.FontWeight(s.Medium), s.Dynamic(func() s.Attr {
														return s.TextColor(a.tokSig.Get().TextPrimary)
													}))
													ui.Text(fmt.Sprintf("%s-%s", evCopy.Start.Format("15:04"), evCopy.End.Format("15:04"))).Style(
														s.SingleLine(true), s.Font("monospace"), s.FontSize(11), s.Dynamic(func() s.Attr {
															return s.TextColor(a.tokSig.Get().TextSecondary)
														}),
													)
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
}

func (a *demoApp) storySchedule() {
	firstDayMemo := ui.NewMemo(func() time.Weekday {
		if a.schedFirstMonday.Get() {
			return time.Monday
		}
		return time.Sunday
	})
	a.sectionBlock("Week & Day Schedule Timeline", func() {
		sched := yui.Schedule(a.schedDate, a.schedEvents).
			HourRange(8, 20).
			Height(380).
			OnEventClick(func(ev yui.ScheduleEvent) {
				yui.ShowToast(ev.Title, fmt.Sprintf("%s-%s · %s", ev.Start.Format("15:04"), ev.End.Format("15:04"), ev.Location), ev.Tone)
			})
		ui.Effect(func() { sched.FirstWeekday(firstDayMemo.Get()) })
	})
}

func (a *demoApp) renderSharedModals() {
	yui.Dialog(a.demoModalOpen, func(d *yui.DialogScope) {
		d.Header("New Workspace", "Configure a Warm & Quiet profile.")
		d.Body(func() {
			yui.Field("Profile Name", "", false, func() {
				yui.Input(a.demoModalName).Label("Profile Name").FillWidth()
			})
		})
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.PrimaryButton("Create").OnClick(func() {
				d.Close()
				yui.ShowToast("Profile Created", fmt.Sprintf("Created %q.", a.demoModalName.Peek()), yui.ToneSuccess)
			})
		})
	})

	yui.Drawer(a.demoDrawerLeftOpen, func(d *yui.DrawerScope) {
		d.Side(yui.DrawerLeft).Size(280)
		d.Header("Navigation Drawer", "Anchored to the left edge.")
		d.Body(func() {
			for _, label := range []string{"Overview", "Buttons", "Inputs", "Sidebar", "Schedule"} {
				l := label
				yui.GhostButton(l).FillWidth().OnClick(func() {
					yui.ShowToast("Navigated", l, yui.ToneAccent)
					d.Close()
				})
			}
		})
		d.Footer(func() { yui.Button("Close").OnClick(d.Close) })
	})

	yui.Drawer(a.demoDrawerRightOpen, func(d *yui.DrawerScope) {
		d.Side(yui.DrawerRight).Size(320)
		d.Header("Inspector Drawer", "Anchored to the right edge.")
		d.Body(func() {
			yui.Switch(a.labStrongBdr, "Strong Borders")
			yui.Switch(a.popAutoSync, "Auto-sync")
		})
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.PrimaryButton("Done").OnClick(d.Close)
		})
	})

	yui.Drawer(a.demoDrawerBottomOpen, func(d *yui.DrawerScope) {
		d.Side(yui.DrawerBottom).Size(200)
		d.Header("Bottom Sheet", "Anchored to the bottom edge.")
		d.Body(func() {
			ui.Text("Quick pickers, previews, or action logs.").Style(s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
			}))
		})
		d.Footer(func() { yui.PrimaryButton("Dismiss").OnClick(d.Close) })
	})
}
