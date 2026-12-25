package yui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// StepStatus overrides the visual state of an individual StepItem.
type StepStatus uint8

const (
	// StepAuto derives the step status from the active step index.
	StepAuto StepStatus = iota
	// StepPending renders the step as upcoming.
	StepPending
	// StepCurrent renders the step as currently active.
	StepCurrent
	// StepCompleted renders the step with a check indicator.
	StepCompleted
	// StepError renders the step in the danger tone.
	StepError
)

// StepItem describes a single step inside a Stepper.
type StepItem struct {
	Title       string
	Description string
	Icon        *ui.SVG
	Status      StepStatus
	Disabled    bool
}

// StepperEl renders a horizontal or vertical multi-step progress indicator
// with spring connector fill and tactile indicator roll/pop transitions.
type StepperEl struct {
	el        ui.Element
	vertical  *ui.Signal[bool]
	clickable *ui.Signal[bool]
	size      *ui.Signal[ControlSize]
	onChange  func(int)
}

func resolveStepStatus(item StepItem, index, active int) StepStatus {
	if item.Status != StepAuto {
		return item.Status
	}
	if index < active {
		return StepCompleted
	}
	if index == active {
		return StepCurrent
	}
	return StepPending
}

func stepperMetrics(sz ControlSize) (circleDim, iconDim, titleFS, descFS float32) {
	switch sz {
	case SizeSM:
		return 22, 12, 12, 11
	case SizeLG:
		return 32, 16, 14, 12
	default:
		return 26, 14, 13, 12
	}
}

// Stepper creates a multi-step progress indicator bound to 0-indexed active step.
func Stepper[V ui.ListValue[StepItem]](active *ui.Signal[int], steps V) *StepperEl {
	getSteps := listGetter[StepItem](steps)
	tokSig := theme.Signal()

	st := &StepperEl{
		vertical:  ui.NewSignal(false).OwnedWrite(),
		clickable: ui.NewSignal(false).OwnedWrite(),
		size:      ui.NewSignal(SizeMD).OwnedWrite(),
	}

	activeIdx := func() int {
		if active == nil {
			return 0
		}
		return active.Get()
	}

	selectStep := func(idx int, dis bool) {
		if dis || !st.clickable.Peek() {
			return
		}
		if active != nil {
			if active.Peek() == idx {
				return
			}
			active.Set(idx)
		}
		if st.onChange != nil {
			st.onChange(idx)
		}
	}

	renderIndicator := func(item StepItem, idx int) {
		status := ui.NewMemo(func() StepStatus {
			return resolveStepStatus(item, idx, activeIdx())
		})

		ui.Box().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				dim, _, _, _ := stepperMetrics(st.size.Get())
				stat := status.Get()
				var bg, border s.Color
				bw := float32(1)
				switch stat {
				case StepCompleted:
					bg = tok.Accent
					border = tok.Accent
					bw = 0
				case StepCurrent:
					bg = cachedMixOklab(tok.Accent, tok.BgSurface, 0.86)
					border = tok.Accent
					bw = 1.5
				case StepError:
					bg = cachedMixOklab(tok.Danger, tok.BgSurface, 0.86)
					border = tok.Danger
					bw = 1.5
				default: // StepPending
					bg = tok.BgSurface
					border = tok.BorderStrong
				}
				return s.Of(
					s.Width(dim),
					s.Height(dim),
					s.Radius(dim/2),
					s.Background(bg),
					s.BorderWidth(bw),
					s.BorderColor(border),
				)
			}),
		).Children(func() {
			ui.Show(func() bool { return status.Get() == StepCompleted }, func() {
				ui.Icon(IconCheck()).Style(s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					_, idim, _, _ := stepperMetrics(st.size.Get())
					return s.Of(s.Width(idim), s.Height(idim), s.TextColor(tok.AccentText))
				}))
			})
			ui.Show(func() bool { return status.Get() == StepError }, func() {
				ui.Icon(IconAlert()).Style(s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					_, idim, _, _ := stepperMetrics(st.size.Get())
					return s.Of(s.Width(idim), s.Height(idim), s.TextColor(tok.Danger))
				}))
			})
			ui.Show(func() bool {
				stat := status.Get()
				return stat != StepCompleted && stat != StepError
			}, func() {
				if item.Icon != nil {
					ui.Icon(item.Icon).Style(s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						_, idim, _, _ := stepperMetrics(st.size.Get())
						fg := tok.TextSecondary
						if status.Get() == StepCurrent {
							fg = tok.Accent
						}
						return s.Of(s.Width(idim), s.Height(idim), s.TextColor(fg))
					}))
				} else {
					ui.Text(strconv.Itoa(idx + 1)).Style(
						s.SingleLine(true),
						s.FontWeight(600),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							_, _, titleFS, _ := stepperMetrics(st.size.Get())
							fg := tok.TextSecondary
							if status.Get() == StepCurrent {
								fg = tok.Accent
							}
							return s.Of(s.FontSize(titleFS-1), s.TextColor(fg), s.Font(tok.MonoFont()))
						}),
					)
				}
			})
		})
	}

	renderConnector := func(filled *ui.Memo[bool], vertical bool) {
		fillFrac := ui.AnimateTo(func() float32 {
			if filled.Get() {
				return 1
			}
			return 0
		}, motion.TabSlide)

		var track ui.Element
		if vertical {
			track = ui.Box().Style(
				s.Width(2),
				s.MinHeight(24),
				s.Margin(4, 0, 4, 0),
				s.Radius(1),
				s.Overflow(s.Clip),
			)
		} else {
			track = ui.Box().Style(
				s.Grow(1),
				s.MinWidth(20),
				s.Height(2),
				s.Radius(1),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					dim, _, _, _ := stepperMetrics(st.size.Get())
					return s.Margin(dim/2-1, 4, 0, 4)
				}),
			)
		}

		track.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 0 || r.H <= 0 {
				return
			}
			tok := tokSig.Peek()
			p.Fill(r, tok.BorderSubtle, 1)
			f := fillFrac.Peek()
			if f < 0 {
				f = 0
			} else if f > 1 {
				f = 1
			}
			if f > 0.001 {
				if vertical {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H * f}, tok.Accent, 1)
				} else {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * f, H: r.H}, tok.Accent, 1)
				}
			}
		})

		ui.Effect(func() {
			tokSig.Get()
			fillFrac.Get()
			track.Repaint()
		})
	}

	renderLabels := func(item StepItem, idx int, center bool) {
		status := ui.NewMemo(func() StepStatus {
			return resolveStepStatus(item, idx, activeIdx())
		})
		align := s.Start
		if center {
			align = s.Center
		}
		ui.Column().Style(s.Gap(2), s.Align(align), s.MinWidth(0)).Children(func() {
			if item.Title != "" {
				ui.Text(item.Title).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						_, _, titleFS, _ := stepperMetrics(st.size.Get())
						stat := status.Get()
						fg := tok.TextSecondary
						fw := 500
						if stat == StepCurrent || stat == StepCompleted {
							fg = tok.TextPrimary
						}
						if stat == StepCurrent {
							fw = 600
						}
						if stat == StepError {
							fg = tok.Danger
							fw = 600
						}
						if item.Disabled {
							fg = tok.TextDisabled
						}
						return s.Of(s.FontSize(titleFS), s.FontWeight(fw), s.TextColor(fg))
					}),
				)
			}
			if item.Description != "" {
				ui.Text(item.Description).Style(
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						_, _, _, descFS := stepperMetrics(st.size.Get())
						return s.Of(s.FontSize(descFS), s.TextColor(tok.TextSecondary))
					}),
				)
			}
		})
	}

	type indexedStep struct {
		idx   int
		total int
		item  StepItem
	}
	indexed := ui.NewMemoFunc(func() []indexedStep {
		raw := getSteps()
		out := make([]indexedStep, len(raw))
		for i, it := range raw {
			out[i] = indexedStep{idx: i, total: len(raw), item: it}
		}
		return out
	}, nil)

	st.el = ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { return st.vertical.Get() }, func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
				ui.For(indexed, func(is indexedStep) int { return is.idx }, func(is indexedStep) {
					isLast := is.idx == is.total-1
					filled := ui.NewMemo(func() bool {
						return resolveStepStatus(is.item, is.idx, activeIdx()) == StepCompleted
					})

					row := ui.Row().Style(
						s.Width(s.Fill),
						s.Align(s.Start),
						s.Gap(12),
						s.Dynamic(func() s.Attr {
							cur := s.CursorDefault
							if st.clickable.Get() && !is.item.Disabled {
								cur = s.CursorPointer
							}
							return s.Cursor(cur)
						}),
					)
					row.OnClick(func() { selectStep(is.idx, is.item.Disabled) })
					row.Children(func() {
						ui.Column().Style(s.Align(s.Center), s.NoShrink(true)).Children(func() {
							renderIndicator(is.item, is.idx)
							if !isLast {
								renderConnector(filled, true)
							}
						})
						ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Padding(2, 0, 12, 0)).Children(func() {
							renderLabels(is.item, is.idx, false)
						})
					})
				})
			})
		})
		ui.Show(func() bool { return !st.vertical.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
				ui.For(indexed, func(is indexedStep) int { return is.idx }, func(is indexedStep) {
					isLast := is.idx == is.total-1
					filled := ui.NewMemo(func() bool {
						return resolveStepStatus(is.item, is.idx, activeIdx()) == StepCompleted
					})

					stepNode := ui.Row().Style(
						s.Align(s.Start),
						s.Gap(8),
						s.NoShrink(true),
						s.Dynamic(func() s.Attr {
							cur := s.CursorDefault
							if st.clickable.Get() && !is.item.Disabled {
								cur = s.CursorPointer
							}
							return s.Cursor(cur)
						}),
					)
					stepNode.OnClick(func() { selectStep(is.idx, is.item.Disabled) })
					stepNode.Children(func() {
						renderIndicator(is.item, is.idx)
						ui.Box().Style(s.Padding(2, 0, 0, 0)).Children(func() {
							renderLabels(is.item, is.idx, false)
						})
					})

					if !isLast {
						renderConnector(filled, false)
					}
				})
			})
		})
	})

	return st
}

// Vertical switches the stepper between horizontal (false) and vertical (true) layout.
func (st *StepperEl) Vertical(v bool) *StepperEl {
	st.vertical.Set(v)
	return st
}

// Clickable allows clicking non-disabled steps to update active.
func (st *StepperEl) Clickable(on bool) *StepperEl {
	st.clickable.Set(on)
	return st
}

// Size sets the indicator size preset.
func (st *StepperEl) Size(sz ControlSize) *StepperEl {
	st.size.Set(sz)
	return st
}

// OnChange registers a callback invoked when a step is clicked.
func (st *StepperEl) OnChange(fn func(index int)) *StepperEl {
	st.onChange = fn
	return st
}

// Element returns the underlying ui.Element.
func (st *StepperEl) Element() ui.Element {
	return st.el
}
