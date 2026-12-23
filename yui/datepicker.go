package yui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// DatePickerEl is a fluent-builder date input that opens a Calendar popover.
type DatePickerEl struct {
	host       ui.Element
	open       *ui.Signal[bool]
	format     *ui.Signal[string]
	placeFn    *ui.Signal[func() string]
	clearable  *ui.Signal[bool]
	firstDay   *ui.Signal[time.Weekday]
	minDate    *ui.Signal[time.Time]
	maxDate    *ui.Signal[time.Time]
	markersFn  *ui.Signal[func() []CalendarMarker]
	size           *ui.Signal[ControlSize]
	width          *ui.Signal[float32]
	fillWidth      *ui.Signal[bool]
	swallowOutside *ui.Signal[bool]
	disabledFn     *ui.Signal[func() bool]
	disabled       *ui.Memo[bool]
	onChange       func()
}

// DatePicker creates a Warm & Quiet date picker bound to date.
func DatePicker(date *ui.Signal[time.Time]) *DatePickerEl {
	locSig := LocaleSignal()
	dp := &DatePickerEl{
		open:           ui.NewSignal(false),
		format:         ui.NewSignal("2006-01-02").OwnedWrite(),
		placeFn:        ui.NewSignalFunc(func() string { return locSig.Get().SelectDate }, nil).OwnedWrite(),
		clearable:      ui.NewSignal(false).OwnedWrite(),
		firstDay:       ui.NewSignal(time.Sunday).OwnedWrite(),
		minDate:        ui.NewSignal(time.Time{}).OwnedWrite(),
		maxDate:        ui.NewSignal(time.Time{}).OwnedWrite(),
		markersFn:      ui.NewSignalFunc(func() []CalendarMarker { return nil }, nil).OwnedWrite(),
		size:           ui.NewSignal(SizeMD).OwnedWrite(),
		width:          ui.NewSignal(float32(0)).OwnedWrite(),
		fillWidth:      ui.NewSignal(false).OwnedWrite(),
		swallowOutside: ui.NewSignal(false).OwnedWrite(),
		disabledFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
	}
	dp.disabled = ui.NewMemo(func() bool { return dp.disabledFn.Get()() })
	tokSig := theme.Signal()

	ui.Watch(dp.disabled.Get, func(dis, _ bool) {
		if dis && dp.open.Peek() {
			dp.open.Set(false)
		}
	})

	hasDate := ui.NewMemo(func() bool {
		return date != nil && !date.Get().IsZero()
	})
	display := ui.NewMemo(func() string {
		if hasDate.Get() && date != nil {
			layout := dp.format.Get()
			if layout == "" {
				layout = "2006-01-02"
			}
			return date.Get().Format(layout)
		}
		return dp.placeFn.Get()()
	})

	dpMetrics := func(sz ControlSize) (h, fs, px float32) {
		tok := tokSig.Get()
		h = controlHeight(tok, sz)
		fs = controlFontSize(tok, sz)
		px = 10
		switch sz {
		case SizeSM:
			px = 8
		case SizeLG:
			px = 12
		}
		return h, fs, px
	}

	dp.host = ui.Box().
		Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				if w := dp.width.Get(); w > 0 {
					return s.Width(w)
				}
				if dp.fillWidth.Get() {
					return s.Width(s.Fill)
				}
				return s.MinWidth(152)
			}),
		)
	dp.host.Children(func() {
			ui.ButtonBase().
				Label(display).
				Disabled(dp.disabled).
				FocusRing(true).
				FocusRingOffset(1).
				Style(
					s.Width(s.Fill),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.BorderWidth(1),
					s.Origin(0.5, 0.5),
					ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true, Colors: true}),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						h, _, px := dpMetrics(dp.size.Get())
						dis := dp.disabled.Get()

						bg := tok.BgSurface
						border := tok.BorderSubtle
						cur := s.CursorPointer
						if dis {
							bg = tok.BgMuted
							cur = s.CursorDefault
						} else if dp.open.Get() {
							border = tok.Accent
						}

						attrs := s.Of(
							s.Height(h),
							s.PaddingX(px),
							s.Gap(tok.Space.SM),
							s.Radius(tok.Radius.Control),
							s.Background(bg),
							s.BorderColor(border),
							s.Cursor(cur),
							s.Scale(1),
						)
						if dis {
							return attrs
						}
						hoverAttr := s.Hover(s.BorderColor(tok.BorderStrong))
						if dp.open.Get() {
							hoverAttr = s.Attr{}
						}
						return s.Of(attrs, hoverAttr, s.Pressed(s.Scale(0.985)))
					}),
				).
				OnClick(func() {
					if !dp.disabled.Peek() {
						dp.open.Set(!dp.open.Peek())
					}
				}).
				Children(func() {
					ui.Text(display).Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							_, fs, _ := dpMetrics(dp.size.Get())
							fg := tok.TextPrimary
							if !hasDate.Get() || dp.disabled.Get() {
								fg = tok.TextDisabled
							}
							font := ""
							if hasDate.Get() {
								font = "monospace"
							}
							return s.Of(s.FontSize(fs), s.TextColor(fg), s.Font(font))
						}),
					)

					ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
						ui.Show(func() bool {
							return dp.clearable.Get() && hasDate.Get() && !dp.disabled.Get()
						}, func() {
							ui.ButtonBase().
								Group().
								Label(func() string { return locSig.Get().ClearDate }).
								Style(
									s.Width(18),
									s.Height(18),
									s.Align(s.Center),
									s.Justify(s.Center),
									s.Radius(4),
									s.Cursor(s.CursorPointer),
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										return s.Of(
											s.Background(s.Transparent),
											s.Hover(s.Background(tok.BgHover)),
											s.Pressed(s.Background(tok.BgPressed)),
										)
									}),
								).
								OnClick(func() {
									if date != nil {
										date.Set(time.Time{})
										dp.open.Set(false)
										if dp.onChange != nil {
											dp.onChange()
										}
									}
								}).
								Children(func() {
									ui.Icon(IconClose()).Style(
										s.Width(12),
										s.Height(12),
										s.Dynamic(func() s.Attr {
											tok := tokSig.Get()
											return s.Of(
												s.TextColor(tok.TextSecondary),
												s.GroupHover(s.TextColor(tok.TextPrimary)),
												s.GroupPressed(s.TextColor(tok.TextPrimary)),
											)
										}),
									)
								})
						})

						ui.Icon(IconCalendar()).Style(
							s.Width(14),
							s.Height(14),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fg := tok.TextSecondary
								if dp.disabled.Get() {
									fg = tok.TextDisabled
								}
								return s.TextColor(fg)
							}),
						)
					})
				})

			ui.DynamicOn(dp.swallowOutside.Get, func(swallow bool) {
				Popover(dp.host, dp.open, func(p *PopoverScope) {
					p.Padding(0).Width(280).Frosted()
					cal := buildCalendar(
						date,
						dp.firstDay.Peek(),
						dp.minDate.Peek(),
						dp.maxDate.Peek(),
						func() []CalendarMarker { return dp.markersFn.Get()() },
						false,
					)
					cal.OnChange(func() {
						if dp.onChange != nil {
							dp.onChange()
						}
						p.Close()
					})
					ui.Effect(func() { cal.FirstWeekday(dp.firstDay.Get()) })
					ui.Effect(func() { cal.MinDate(dp.minDate.Get()) })
					ui.Effect(func() { cal.MaxDate(dp.maxDate.Get()) })
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6, SwallowOutside: swallow})
			})
		})

	return dp
}

// Format sets the Go time layout used to format the selected date (default "2006-01-02").
func (dp *DatePickerEl) Format(layout string) *DatePickerEl {
	if layout != "" {
		dp.format.Set(layout)
	}
	return dp
}

// Placeholder sets the text shown when date is zero.
// Accepts string, func() string, or ui.Reader[string].
func (dp *DatePickerEl) Placeholder(p any) *DatePickerEl {
	dp.placeFn.Set(anyStringGetter(p))
	return dp
}

// FirstWeekday sets the calendar's first column weekday (default time.Sunday).
func (dp *DatePickerEl) FirstWeekday(d time.Weekday) *DatePickerEl {
	dp.firstDay.Set(d)
	return dp
}

// MinDate disables dates earlier than min.
func (dp *DatePickerEl) MinDate(min time.Time) *DatePickerEl {
	dp.minDate.Set(min)
	return dp
}

// MaxDate disables dates later than max.
func (dp *DatePickerEl) MaxDate(max time.Time) *DatePickerEl {
	dp.maxDate.Set(max)
	return dp
}

// Markers forwards date dot markers to the popup Calendar.
// Accepts []CalendarMarker, func() []CalendarMarker, or ui.Reader[[]CalendarMarker].
func (dp *DatePickerEl) Markers(m any) *DatePickerEl {
	dp.markersFn.Set(anyMarkersGetter(m))
	return dp
}

// Clearable shows a clear button inside the trigger when a date is selected.
func (dp *DatePickerEl) Clearable(on bool) *DatePickerEl {
	dp.clearable.Set(on)
	return dp
}

// Size sets the control height preset (28 / 32 / 38 DIPs).
func (dp *DatePickerEl) Size(sz ControlSize) *DatePickerEl {
	dp.size.Set(sz)
	return dp
}

// Width fixes the trigger width in DIPs.
func (dp *DatePickerEl) Width(w float32) *DatePickerEl {
	dp.width.Set(w)
	return dp
}

// FillWidth stretches the trigger to fill its parent's width.
func (dp *DatePickerEl) FillWidth() *DatePickerEl {
	dp.fillWidth.Set(true)
	return dp
}

// SwallowOutside controls whether a press outside the calendar popover that
// dismisses it is swallowed instead of passing through (defaults to false).
func (dp *DatePickerEl) SwallowOutside(swallow bool) *DatePickerEl {
	dp.swallowOutside.Set(swallow)
	return dp
}

// Disabled disables opening the date picker.
// Accepts bool, func() bool, or ui.Reader[bool].
func (dp *DatePickerEl) Disabled(d any) *DatePickerEl {
	dp.disabledFn.Set(anyBoolGetter(d))
	return dp
}

// OnChange registers a callback invoked when a date is picked or cleared.
func (dp *DatePickerEl) OnChange(fn func()) *DatePickerEl {
	dp.onChange = fn
	return dp
}

// Open reports whether the calendar popover is open.
func (dp *DatePickerEl) Open() bool {
	return dp.open.Get()
}

// Element returns the unscaled host ui.Element.
func (dp *DatePickerEl) Element() ui.Element {
	return dp.host
}

// --- TimePicker ---

// TimePickerEl is a fluent-builder 24-hour HH:MM time selector popover.
type TimePickerEl struct {
	host        ui.Element
	open        *ui.Signal[bool]
	stepMinutes    *ui.Signal[int]
	size           *ui.Signal[ControlSize]
	width          *ui.Signal[float32]
	fillWidth      *ui.Signal[bool]
	swallowOutside *ui.Signal[bool]
	disabledFn     *ui.Signal[func() bool]
	disabled       *ui.Memo[bool]
	onChange       func()
}

// TimePicker creates a Warm & Quiet HH:MM time selector bound to value.
func TimePicker(value *ui.Signal[time.Time]) *TimePickerEl {
	c := ui.Current()
	nowFn := func() time.Time {
		if c != nil {
			return c.Now()
		}
		return time.Now()
	}

	tp := &TimePickerEl{
		open:           ui.NewSignal(false),
		stepMinutes:    ui.NewSignal(5).OwnedWrite(),
		size:           ui.NewSignal(SizeMD).OwnedWrite(),
		width:          ui.NewSignal(float32(0)).OwnedWrite(),
		fillWidth:      ui.NewSignal(false).OwnedWrite(),
		swallowOutside: ui.NewSignal(false).OwnedWrite(),
		disabledFn:     ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
	}
	tp.disabled = ui.NewMemo(func() bool { return tp.disabledFn.Get()() })
	tpTokSig := theme.Signal()
	tpLocSig := LocaleSignal()

	ui.Watch(tp.disabled.Get, func(dis, _ bool) {
		if dis && tp.open.Peek() {
			tp.open.Set(false)
		}
	})

	curHour := ui.NewMemo(func() int {
		if value != nil && !value.Get().IsZero() {
			return value.Get().Hour()
		}
		return nowFn().Hour()
	})
	curMin := ui.NewMemo(func() int {
		if value != nil && !value.Get().IsZero() {
			return value.Get().Minute()
		}
		return nowFn().Minute()
	})
	display := ui.NewMemo(func() string {
		return fmt.Sprintf("%02d:%02d", curHour.Get(), curMin.Get())
	})

	tpMetrics := func(sz ControlSize) (h, fs, px float32) {
		tok := tpTokSig.Get()
		h = controlHeight(tok, sz)
		fs = controlFontSize(tok, sz)
		px = 10
		switch sz {
		case SizeSM:
			px = 8
		case SizeLG:
			px = 12
		}
		return h, fs, px
	}

	pickHM := func(hour, minute int) {
		if value == nil {
			return
		}
		base := value.Peek()
		if base.IsZero() {
			base = nowFn()
		}
		value.Set(time.Date(base.Year(), base.Month(), base.Day(), hour, minute, 0, 0, base.Location()))
		if tp.onChange != nil {
			tp.onChange()
		}
	}

	tp.host = ui.Box().
		Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				if w := tp.width.Get(); w > 0 {
					return s.Width(w)
				}
				if tp.fillWidth.Get() {
					return s.Width(s.Fill)
				}
				return s.MinWidth(112)
			}),
		)
	tp.host.Children(func() {
			ui.ButtonBase().
				Label(display).
				Disabled(tp.disabled).
				FocusRing(true).
				FocusRingOffset(1).
				Style(
					s.Width(s.Fill),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.BorderWidth(1),
					s.Origin(0.5, 0.5),
					ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true, Colors: true}),
					s.Dynamic(func() s.Attr {
						tok := tpTokSig.Get()
						h, _, px := tpMetrics(tp.size.Get())
						dis := tp.disabled.Get()

						bg := tok.BgSurface
						border := tok.BorderSubtle
						cur := s.CursorPointer
						if dis {
							bg = tok.BgMuted
							cur = s.CursorDefault
						} else if tp.open.Get() {
							border = tok.Accent
						}

						attrs := s.Of(
							s.Height(h),
							s.PaddingX(px),
							s.Gap(tok.Space.SM),
							s.Radius(tok.Radius.Control),
							s.Background(bg),
							s.BorderColor(border),
							s.Cursor(cur),
							s.Scale(1),
						)
						if dis {
							return attrs
						}
						hoverAttr := s.Hover(s.BorderColor(tok.BorderStrong))
						if tp.open.Get() {
							hoverAttr = s.Attr{}
						}
						return s.Of(attrs, hoverAttr, s.Pressed(s.Scale(0.985)))
					}),
				).
				OnClick(func() {
					if !tp.disabled.Peek() {
						tp.open.Set(!tp.open.Peek())
					}
				}).
				Children(func() {
					ui.Text(display).Style(
						s.SingleLine(true),
						s.Font("monospace"),
						s.Dynamic(func() s.Attr {
							tok := tpTokSig.Get()
							_, fs, _ := tpMetrics(tp.size.Get())
							fg := tok.TextPrimary
							if tp.disabled.Get() {
								fg = tok.TextDisabled
							}
							return s.Of(s.FontSize(fs), s.TextColor(fg))
						}),
					)
					ui.Icon(IconClock()).Style(
						s.Width(14),
						s.Height(14),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							tok := tpTokSig.Get()
							fg := tok.TextSecondary
							if tp.disabled.Get() {
								fg = tok.TextDisabled
							}
							return s.TextColor(fg)
						}),
					)
				})

			ui.DynamicOn(tp.swallowOutside.Get, func(swallow bool) {
				Popover(tp.host, tp.open, func(p *PopoverScope) {
					p.Width(216).Padding(10).Frosted()

					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.Text(display).Style(
							s.SingleLine(true),
							s.Font("monospace"),
							s.FontWeight(s.Semibold),
							s.Dynamic(func() s.Attr {
								tok := tpTokSig.Get()
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
							}),
						)

						ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
							GhostButton("Now").Size(SizeSM).OnClick(func() {
								now := nowFn()
								pickHM(now.Hour(), now.Minute())
							})
							PrimaryButton("Done").Size(SizeSM).OnClick(p.Close)
						})
					})

					Divider()

					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Height(176)).Children(func() {
						// Hours column (00..23)
						ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(4)).Children(func() {
							ui.Text(func() string { return tpLocSig.Get().Hour }).Style(
								s.FontSize(11),
								s.FontWeight(s.Semibold),
								s.PaddingX(6),
								s.Dynamic(func() s.Attr { return s.TextColor(tpTokSig.Get().TextSecondary) }),
							)
							Scroll().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
									for h := 0; h < 24; h++ {
										hr := h
										selected := ui.NewMemo(func() bool { return curHour.Get() == hr })
										timeSlotItem(fmt.Sprintf("%02d", hr), selected, func() {
											pickHM(hr, curMin.Peek())
										})
									}
								})
							})
						})

						ui.Box().Style(
							s.Width(1),
							s.Height(s.Fill),
							s.Dynamic(func() s.Attr { return s.Background(tpTokSig.Get().BorderSubtle) }),
						)

						// Minutes column (stepped by tp.stepMinutes)
						ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Gap(4)).Children(func() {
							ui.Text(func() string { return tpLocSig.Get().Minute }).Style(
								s.FontSize(11),
								s.FontWeight(s.Semibold),
								s.PaddingX(6),
								s.Dynamic(func() s.Attr { return s.TextColor(tpTokSig.Get().TextSecondary) }),
							)
							Scroll().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
									ui.DynamicOn(func() int { return tp.stepMinutes.Get() }, func(step int) {
										if step <= 0 || step > 30 {
											step = 5
										}
										for m := 0; m < 60; m += step {
											minVal := m
											selected := ui.NewMemo(func() bool { return curMin.Get() == minVal })
											timeSlotItem(fmt.Sprintf("%02d", minVal), selected, func() {
												pickHM(curHour.Peek(), minVal)
												p.Close()
											})
										}
									})
								})
							})
						})
					})
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6, SwallowOutside: swallow})
			})
		})

	return tp
}

func timeSlotItem(label string, selected ui.Reader[bool], onClick func()) ui.Element {
	tokSig := theme.Signal()
	btn := ui.ButtonBase().
		Label(label).
		Style(
			s.Width(s.Fill),
			s.Height(26),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(5),
			s.Cursor(s.CursorPointer),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if selected.Get() {
					return s.Background(cachedMixOklab(tok.Accent, tok.BgElevated, 0.80))
				}
				return s.Of(
					s.Background(s.Transparent),
					s.Hover(s.Background(overlayHoverBg(tok))),
					s.Pressed(s.Background(tok.BgPressed)),
				)
			}),
		)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		ui.Text(label).Style(
			s.SingleLine(true),
			s.Font("monospace"),
			s.FontSize(12),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if selected.Get() {
					return s.Of(s.TextColor(tok.Accent), s.FontWeight(s.Semibold))
				}
				return s.Of(s.TextColor(tok.TextPrimary), s.FontWeight(s.Regular))
			}),
		)
	})
	return btn
}

// StepMinutes sets the minute step interval in the popup list (e.g. 1, 5, 10, 15, 30).
func (tp *TimePickerEl) StepMinutes(step int) *TimePickerEl {
	if step > 0 && step <= 30 {
		tp.stepMinutes.Set(step)
	}
	return tp
}

// Size sets the control height preset (28 / 32 / 38 DIPs).
func (tp *TimePickerEl) Size(sz ControlSize) *TimePickerEl {
	tp.size.Set(sz)
	return tp
}

// Width fixes the trigger width in DIPs.
func (tp *TimePickerEl) Width(w float32) *TimePickerEl {
	tp.width.Set(w)
	return tp
}

// FillWidth stretches the trigger to fill its parent's width.
func (tp *TimePickerEl) FillWidth() *TimePickerEl {
	tp.fillWidth.Set(true)
	return tp
}

// SwallowOutside controls whether a press outside the time picker popover that
// dismisses it is swallowed instead of passing through (defaults to false).
func (tp *TimePickerEl) SwallowOutside(swallow bool) *TimePickerEl {
	tp.swallowOutside.Set(swallow)
	return tp
}

// Disabled disables opening the time picker.
// Accepts bool, func() bool, or ui.Reader[bool].
func (tp *TimePickerEl) Disabled(d any) *TimePickerEl {
	tp.disabledFn.Set(anyBoolGetter(d))
	return tp
}

// OnChange registers a callback invoked when the time changes.
func (tp *TimePickerEl) OnChange(fn func()) *TimePickerEl {
	tp.onChange = fn
	return tp
}

// Open reports whether the time picker popover is open.
func (tp *TimePickerEl) Open() bool {
	return tp.open.Get()
}

// Element returns the unscaled host ui.Element.
func (tp *TimePickerEl) Element() ui.Element {
	return tp.host
}
