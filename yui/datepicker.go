package yui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"yurui/motion"
	"yurui/theme"
)

type datePickerStateKey struct{}

type datePickerState struct {
	open        bool
	format      string
	placeholder string
	clearable   bool
	firstDay    time.Weekday
	hasMin      bool
	minDate     time.Time
	hasMax      bool
	maxDate     time.Time
	markers     []CalendarMarker
}

// DatePickerEl is a fluent-builder date input that opens a Calendar popover.
type DatePickerEl struct {
	host      ui.Element
	trigger   ui.Element
	labelEl   ui.Element
	iconBox   ui.Element
	state     *datePickerState
	date      *time.Time
	tok       theme.Tokens
	size      ControlSize
	width     float32
	fillWidth bool
	disabled  bool
	changed   bool
}

// DatePicker creates a Warm & Quiet date picker bound to *date.
func DatePicker(c *ui.Context, date *time.Time) *DatePickerEl {
	tok := theme.Current(c)
	host := ui.Box(c).Shrink(0)

	st := ui.Local(host, datePickerStateKey{}, func() datePickerState {
		return datePickerState{
			format:      "2006-01-02",
			placeholder: "Select date...",
			firstDay:    time.Sunday,
		}
	})
	if st == nil {
		st = &datePickerState{
			format:      "2006-01-02",
			placeholder: "Select date...",
			firstDay:    time.Sunday,
		}
	}

	dp := &DatePickerEl{
		host:  host,
		state: st,
		date:  date,
		tok:   tok,
		size:  SizeMD,
	}

	hasDate := date != nil && !date.IsZero()
	display := st.placeholder
	if hasDate {
		layout := st.format
		if layout == "" {
			layout = "2006-01-02"
		}
		display = date.Format(layout)
	}

	host.Children(func() {
		dp.trigger = ui.ButtonBase(c).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Gap(tok.Space.SM).
			Radius(tok.Radius.Control).
			FocusRing(true).
			FocusRingColor(tok.FocusRing).
			FocusRingOffset(1).
			Transition(motion.ColorTransition())

		dp.trigger.Children(func() {
			dp.labelEl = ui.Text(c, display).SingleLine()
			if hasDate {
				dp.labelEl.Font("monospace")
			}

			ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
				if st.clearable && hasDate && !dp.disabled {
					clr := ui.ButtonBase(c).
						Size(18, 18).
						Center().
						Radius(4).
						Label("Clear date").
						Cursor(ui.CursorPointer)
					cFg := tok.TextSecondary
					cBg := ui.Transparent
					if clr.Pressed() {
						cBg = tok.BgPressed
						cFg = tok.TextPrimary
					} else if clr.Hovered() {
						cBg = tok.BgHover
						cFg = tok.TextPrimary
					}
					clr.Background(cBg).Children(func() {
						ui.Box(c).Size(10, 10).Draw(func(p *ui.Painter, r ui.Rect) {
							IconClose(p, r, cFg)
						})
					})
					if clr.Clicked() && date != nil {
						*date = time.Time{}
						st.open = false
						dp.changed = true
					}
				}
				dp.iconBox = ui.Box(c).Size(14, 14).Shrink(0)
			})
		})

		if dp.trigger.Clicked() && !dp.disabled {
			st.open = !st.open
		}

		Popover(c, host, &st.open, func(p *PopoverScope) {
			p.Padding(0).Width(280).Frosted()
			cal := buildCalendar(c, date, st.firstDay, st.hasMin, st.minDate, st.hasMax, st.maxDate, st.markers, false)
			if cal.Changed() {
				dp.changed = true
				p.Close()
			}
		})
	})

	dp.sync(hasDate)
	return dp
}

func (dp *DatePickerEl) sync(hasDate bool) {
	tok := dp.tok
	h := controlHeight(tok, dp.size)
	fs := controlFontSize(tok, dp.size)

	px := float32(10)
	switch dp.size {
	case SizeSM:
		px = 8
	case SizeLG:
		px = 12
	}

	bg := tok.BgSurface
	border := tok.BorderSubtle
	fg := tok.TextPrimary
	if !hasDate {
		fg = tok.TextDisabled
	}
	iconFg := tok.TextSecondary

	if dp.disabled {
		bg = tok.BgMuted
		fg = tok.TextDisabled
		iconFg = tok.TextDisabled
		dp.trigger.Cursor(ui.CursorDefault)
	} else {
		dp.trigger.Cursor(ui.CursorPointer)
		if dp.state.open {
			border = tok.Accent
		} else if dp.trigger.Hovered() {
			border = tok.BorderStrong
		}
	}

	dp.trigger.Height(h).
		PaddingX(px).
		Radius(tok.Radius.Control).
		Background(bg).
		Border(1, border)

	if dp.width > 0 {
		dp.host.Width(dp.width)
		dp.trigger.FillWidth()
	} else if dp.fillWidth {
		dp.host.FillWidth()
		dp.trigger.FillWidth()
	} else {
		dp.host.MinWidth(152)
		dp.trigger.FillWidth()
	}

	if dp.labelEl != (ui.Element{}) {
		dp.labelEl.FontSize(fs).TextColor(fg)
	}
	if dp.iconBox != (ui.Element{}) {
		col := iconFg
		dp.iconBox.Draw(func(p *ui.Painter, r ui.Rect) {
			IconCalendar(p, r, col)
		})
	}

	scale := dp.trigger.AnimateTo("press", motion.SubtlePressScale(dp.trigger.Pressed(), dp.disabled), motion.Press)
	dp.trigger.TransformOrigin(0.5, 0.5).Scale(scale, scale)
}

func (dp *DatePickerEl) hasDate() bool {
	return dp.date != nil && !dp.date.IsZero()
}

// Format sets the Go time layout used to format the selected date (default "2006-01-02").
func (dp *DatePickerEl) Format(layout string) *DatePickerEl {
	if dp.state != nil && layout != "" {
		dp.state.format = layout
	}
	return dp
}

// Placeholder sets the text shown when *date is zero.
func (dp *DatePickerEl) Placeholder(s string) *DatePickerEl {
	if dp.state != nil {
		dp.state.placeholder = s
	}
	return dp
}

// FirstWeekday sets the calendar's first column weekday (default time.Sunday).
func (dp *DatePickerEl) FirstWeekday(d time.Weekday) *DatePickerEl {
	if dp.state != nil {
		dp.state.firstDay = d
	}
	return dp
}

// MinDate disables dates earlier than min.
func (dp *DatePickerEl) MinDate(min time.Time) *DatePickerEl {
	if dp.state != nil {
		dp.state.hasMin = !min.IsZero()
		dp.state.minDate = min
	}
	return dp
}

// MaxDate disables dates later than max.
func (dp *DatePickerEl) MaxDate(max time.Time) *DatePickerEl {
	if dp.state != nil {
		dp.state.hasMax = !max.IsZero()
		dp.state.maxDate = max
	}
	return dp
}

// Markers forwards date dot markers to the popup Calendar.
func (dp *DatePickerEl) Markers(m []CalendarMarker) *DatePickerEl {
	if dp.state != nil {
		cp := make([]CalendarMarker, len(m))
		copy(cp, m)
		dp.state.markers = cp
	}
	return dp
}

// Clearable shows a clear button inside the trigger when a date is selected.
func (dp *DatePickerEl) Clearable(on bool) *DatePickerEl {
	if dp.state != nil {
		dp.state.clearable = on
	}
	return dp
}

// Size sets the control height preset (28 / 32 / 38 DIPs).
func (dp *DatePickerEl) Size(s ControlSize) *DatePickerEl {
	dp.size = s
	dp.sync(dp.hasDate())
	return dp
}

// Width fixes the trigger width in DIPs.
func (dp *DatePickerEl) Width(w float32) *DatePickerEl {
	dp.width = w
	dp.sync(dp.hasDate())
	return dp
}

// FillWidth stretches the trigger to fill its parent's width.
func (dp *DatePickerEl) FillWidth() *DatePickerEl {
	dp.fillWidth = true
	dp.sync(dp.hasDate())
	return dp
}

// Disabled disables opening the date picker.
func (dp *DatePickerEl) Disabled(d bool) *DatePickerEl {
	dp.disabled = d
	dp.trigger.Disabled(d)
	if d && dp.state != nil {
		dp.state.open = false
	}
	dp.sync(dp.hasDate())
	return dp
}

// Changed reports whether the date changed on the current frame.
func (dp *DatePickerEl) Changed() bool {
	return dp.changed
}

// Element returns the unscaled host ui.Element.
func (dp *DatePickerEl) Element() ui.Element {
	return dp.host
}

// --- TimePicker ---

type timePickerStateKey struct{}

type timePickerState struct {
	open        bool
	stepMinutes int
}

// TimePickerEl is a fluent-builder 24-hour HH:MM time selector popover.
type TimePickerEl struct {
	host      ui.Element
	trigger   ui.Element
	labelEl   ui.Element
	iconBox   ui.Element
	state     *timePickerState
	value     *time.Time
	tok       theme.Tokens
	size      ControlSize
	width     float32
	fillWidth bool
	disabled  bool
	changed   bool
}

// TimePicker creates a Warm & Quiet HH:MM time selector bound to *value.
func TimePicker(c *ui.Context, value *time.Time) *TimePickerEl {
	tok := theme.Current(c)
	host := ui.Box(c).Shrink(0)

	st := ui.Local(host, timePickerStateKey{}, func() timePickerState {
		return timePickerState{stepMinutes: 5}
	})
	if st == nil {
		st = &timePickerState{stepMinutes: 5}
	}
	if st.stepMinutes <= 0 || st.stepMinutes > 30 {
		st.stepMinutes = 5
	}

	tp := &TimePickerEl{
		host:  host,
		state: st,
		value: value,
		tok:   tok,
		size:  SizeMD,
	}

	cur := time.Now()
	if value != nil && !value.IsZero() {
		cur = *value
	}
	curHour, curMin := cur.Hour(), cur.Minute()
	display := fmt.Sprintf("%02d:%02d", curHour, curMin)

	host.Children(func() {
		tp.trigger = ui.ButtonBase(c).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Gap(tok.Space.SM).
			Radius(tok.Radius.Control).
			FocusRing(true).
			FocusRingColor(tok.FocusRing).
			FocusRingOffset(1).
			Transition(motion.ColorTransition())

		tp.trigger.Children(func() {
			tp.labelEl = ui.Text(c, display).SingleLine().Font("monospace")
			tp.iconBox = ui.Box(c).Size(14, 14).Shrink(0)
		})

		if tp.trigger.Clicked() && !tp.disabled {
			st.open = !st.open
		}

		Popover(c, host, &st.open, func(p *PopoverScope) {
			p.Width(216).Padding(10).Frosted()

			ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%02d:%02d", curHour, curMin)).
					SingleLine().
					Font("monospace").
					FontSize(tok.Type.Body).
					FontWeight(600).
					TextColor(tok.TextPrimary)

				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					if GhostButton(c, "Now").Size(SizeSM).Clicked() && value != nil {
						now := time.Now()
						applyPickedTime(value, now.Hour(), now.Minute())
						tp.changed = true
					}
					if PrimaryButton(c, "Done").Size(SizeSM).Clicked() {
						p.Close()
					}
				})
			})

			Divider(c)

			ui.Row(c).FillWidth().Gap(8).Height(176).Children(func() {
				// Hours column (00..23)
				ui.Column(c).Grow(1).FillHeight().Gap(4).Children(func() {
					ui.Text(c, "Hour").FontSize(11).FontWeight(600).TextColor(tok.TextSecondary).PaddingX(6)
					Scroll(c).FillWidth().Grow(1).Children(func() {
						ui.Column(c).FillWidth().Gap(2).Children(func() {
							for h := 0; h < 24; h++ {
								hr := h
								selected := hr == curHour
								item := timeSlotItem(c, tok, fmt.Sprintf("%02d", hr), selected)
								if item.Clicked() && value != nil {
									applyPickedTime(value, hr, curMin)
									tp.changed = true
								}
							}
						})
					})
				})

				ui.Box(c).Width(1).FillHeight().Background(tok.BorderSubtle)

				// Minutes column (stepped by st.stepMinutes)
				ui.Column(c).Grow(1).FillHeight().Gap(4).Children(func() {
					ui.Text(c, "Min").FontSize(11).FontWeight(600).TextColor(tok.TextSecondary).PaddingX(6)
					Scroll(c).FillWidth().Grow(1).Children(func() {
						ui.Column(c).FillWidth().Gap(2).Children(func() {
							for m := 0; m < 60; m += st.stepMinutes {
								minVal := m
								selected := minVal == curMin
								item := timeSlotItem(c, tok, fmt.Sprintf("%02d", minVal), selected)
								if item.Clicked() && value != nil {
									applyPickedTime(value, curHour, minVal)
									tp.changed = true
									p.Close()
								}
							}
						})
					})
				})
			})
		})
	})

	tp.sync()
	return tp
}

func timeSlotItem(c *ui.Context, tok theme.Tokens, label string, selected bool) ui.Element {
	btn := ui.ButtonBase(c).
		FillWidth().
		Height(26).
		Center().
		Radius(5).
		Cursor(ui.CursorPointer).
		Transition(motion.ColorTransition())

	bg := ui.Transparent
	fg := tok.TextPrimary
	fw := 400
	if selected {
		bg = cachedMixOklab(tok.Accent, tok.BgElevated, 0.80)
		fg = tok.Accent
		fw = 600
	} else if btn.Pressed() {
		bg = tok.BgPressed
	} else if btn.Hovered() {
		bg = tok.BgHover
	}

	btn.Background(bg).Children(func() {
		ui.Text(c, label).
			SingleLine().
			Font("monospace").
			FontSize(12).
			FontWeight(fw).
			TextColor(fg)
	})
	return btn
}

func applyPickedTime(dst *time.Time, hour, minute int) {
	if dst == nil {
		return
	}
	base := *dst
	if base.IsZero() {
		base = time.Now()
	}
	*dst = time.Date(base.Year(), base.Month(), base.Day(), hour, minute, 0, 0, base.Location())
}

func (tp *TimePickerEl) sync() {
	tok := tp.tok
	h := controlHeight(tok, tp.size)
	fs := controlFontSize(tok, tp.size)

	px := float32(10)
	switch tp.size {
	case SizeSM:
		px = 8
	case SizeLG:
		px = 12
	}

	bg := tok.BgSurface
	border := tok.BorderSubtle
	fg := tok.TextPrimary
	iconFg := tok.TextSecondary

	if tp.disabled {
		bg = tok.BgMuted
		fg = tok.TextDisabled
		iconFg = tok.TextDisabled
		tp.trigger.Cursor(ui.CursorDefault)
	} else {
		tp.trigger.Cursor(ui.CursorPointer)
		if tp.state.open {
			border = tok.Accent
		} else if tp.trigger.Hovered() {
			border = tok.BorderStrong
		}
	}

	tp.trigger.Height(h).
		PaddingX(px).
		Radius(tok.Radius.Control).
		Background(bg).
		Border(1, border)

	if tp.width > 0 {
		tp.host.Width(tp.width)
		tp.trigger.FillWidth()
	} else if tp.fillWidth {
		tp.host.FillWidth()
		tp.trigger.FillWidth()
	} else {
		tp.host.MinWidth(112)
		tp.trigger.FillWidth()
	}

	if tp.labelEl != (ui.Element{}) {
		tp.labelEl.FontSize(fs).TextColor(fg)
	}
	if tp.iconBox != (ui.Element{}) {
		col := iconFg
		tp.iconBox.Draw(func(p *ui.Painter, r ui.Rect) {
			IconClock(p, r, col)
		})
	}

	scale := tp.trigger.AnimateTo("press", motion.SubtlePressScale(tp.trigger.Pressed(), tp.disabled), motion.Press)
	tp.trigger.TransformOrigin(0.5, 0.5).Scale(scale, scale)
}

// StepMinutes sets the minute step interval in the popup list (e.g. 1, 5, 10, 15, 30).
func (tp *TimePickerEl) StepMinutes(step int) *TimePickerEl {
	if tp.state != nil && step > 0 && step <= 30 {
		tp.state.stepMinutes = step
	}
	return tp
}

// Size sets the control height preset (28 / 32 / 38 DIPs).
func (tp *TimePickerEl) Size(s ControlSize) *TimePickerEl {
	tp.size = s
	tp.sync()
	return tp
}

// Width fixes the trigger width in DIPs.
func (tp *TimePickerEl) Width(w float32) *TimePickerEl {
	tp.width = w
	tp.sync()
	return tp
}

// FillWidth stretches the trigger to fill its parent's width.
func (tp *TimePickerEl) FillWidth() *TimePickerEl {
	tp.fillWidth = true
	tp.sync()
	return tp
}

// Disabled disables opening the time picker.
func (tp *TimePickerEl) Disabled(d bool) *TimePickerEl {
	tp.disabled = d
	tp.trigger.Disabled(d)
	if d && tp.state != nil {
		tp.state.open = false
	}
	tp.sync()
	return tp
}

// Changed reports whether the time changed on the current frame.
func (tp *TimePickerEl) Changed() bool {
	return tp.changed
}

// Element returns the unscaled host ui.Element.
func (tp *TimePickerEl) Element() ui.Element {
	return tp.host
}
