package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Named animation presets built on MyGo's native spring & curve engine.
var (
	// Press drives crisp tactile 0.97 press scaling on buttons and triggers.
	Press = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 220 * time.Millisecond,
			Bounce:   0.20,
		},
	}

	// TabSlide drives the active indicator gliding across segmented tabs.
	TabSlide = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 280 * time.Millisecond,
			Bounce:   0.14,
		},
	}

	// SwitchThumb drives the switch knob travel with slight overshoot.
	SwitchThumb = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 300 * time.Millisecond,
			Bounce:   0.24,
		},
	}

	// SwitchStretch smooths the transient width stretch during switch flips.
	SwitchStretch = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 180 * time.Millisecond,
			Bounce:   0.18,
		},
	}

	// ColorFade smoothly blends color changes without moving geometry.
	ColorFade = ui.Animation{
		Duration:  120 * time.Millisecond,
		Ease:      ui.EaseOut,
		NonMotion: true,
	}

	// TabPageSlide drives directional cross-slide page transitions.
	TabPageSlide = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 260 * time.Millisecond,
			Bounce:   0.08,
		},
	}

	// Pop drives crisp spring pop-in scaling for checkmarks, radio dots, and slider thumbs.
	Pop = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 240 * time.Millisecond,
			Bounce:   0.28,
		},
	}

	// SliderSnap drives elastic step-snapping and track-click jumps on sliders.
	SliderSnap = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 260 * time.Millisecond,
			Bounce:   0.26,
		},
	}

	// SliderTrack smooths continuous slider clicks and keyboard steps.
	SliderTrack = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 180 * time.Millisecond,
			Bounce:   0.14,
		},
	}

	// PanelSlide drives critically damped structural panel width and drawer transitions.
	PanelSlide = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 260 * time.Millisecond,
			Bounce:   0,
		},
	}

	// PasswordReveal drives the smooth left-to-right curtain reveal/conceal
	// transition and eye-slash stroke animation on password inputs.
	PasswordReveal = ui.Animation{
		Duration: 240 * time.Millisecond,
		Ease:     ui.EaseInOut,
	}

	// DigitPop drives crisp spring feedback on verification/TOTP inputs.
	DigitPop = ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 220 * time.Millisecond,
			Bounce:   0.26,
		},
	}
)

// ColorTransition returns a style attribute that smoothly fades background,
// border, and text color changes across hover, active, and focus states.
func ColorTransition() s.Attr {
	return ui.Animate(&ui.Transition{
		Animation: ColorFade,
		Colors:    true,
	})
}

// OverlayTransition returns a crisp 140ms scale + fade entrance/exit
// transition for anchored dropdowns, menus, and popovers.
// Uses symmetric scale rather than directional Y offset so reused overlay
// layers never animate backwards when auto-flipped by MyGo v1.0.0-beta.14.
func OverlayTransition() s.Attr {
	return OverlayTransitionSide(ui.SideBottom)
}

// OverlayTransitionSide returns a crisp 140ms scale + fade entrance/exit
// transition for anchored overlays. It avoids directional translation that can
// invert on repeated opens due to stale Flip state in MyGo v1.0.0-beta.14.
func OverlayTransitionSide(_ ui.Side) s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{
				Duration: 140 * time.Millisecond,
				Ease:     ui.EaseOut,
			},
			ExitDuration: 100 * time.Millisecond,
			ExitEase:     ui.EaseIn,
			Opacity:      true,
			Pose:         true,
		}),
		s.Enter(s.Scale(0.96), s.Opacity(0)),
		s.Exit(s.Scale(0.97), s.Opacity(0)),
	)
}

// TabPageTransition returns a directional horizontal slide + fade transition
// for tab content panels. dir > 0 slides forward (right-to-left); dir < 0
// reverses direction.
func TabPageTransition(dir, distance float32) s.Attr {
	if distance <= 0 {
		distance = 24
	}
	if dir == 0 {
		dir = 1
	}
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    TabPageSlide,
			ExitDuration: 150 * time.Millisecond,
			ExitEase:     ui.EaseOut,
			Opacity:      true,
			Pose:         true,
		}),
		s.Enter(s.X(distance*dir), s.Opacity(0)),
		s.Exit(s.X(-distance*dir), s.Opacity(0)),
	)
}

// TabPageExitAttr returns the matching ChildExit style attribute so the departing page
// slides opposite to the incoming page's entrance direction.
func TabPageExitAttr(dir, distance float32) s.Attr {
	if distance <= 0 {
		distance = 24
	}
	if dir == 0 {
		dir = 1
	}
	return s.Of(s.X(-distance*dir), s.Opacity(0))
}

// ToastTransition returns a stacked spring entrance and crisp collapse-fade exit
// transition for toast notifications anchored in a bottom viewport.
func ToastTransition() s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{
				Spring: ui.SpringOptions{
					Duration: 220 * time.Millisecond,
					Bounce:   0,
				},
			},
			ExitDuration: 160 * time.Millisecond,
			ExitEase:     ui.EaseIn,
			Opacity:      true,
			Pose:         true,
		}),
		s.Enter(s.Collapse(true), s.Y(8), s.Opacity(0)),
		s.Exit(s.Collapse(true), s.Y(4), s.Opacity(0)),
	)
}

// DialogPanelTransition returns a subtle spring scale + rise entrance and smooth
// critically-damped height animation for modal dialogs.
func DialogPanelTransition() s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{
				Spring: ui.SpringOptions{
					Duration: 220 * time.Millisecond,
					Bounce:   0,
				},
			},
			ExitDuration: 120 * time.Millisecond,
			ExitEase:     ui.EaseIn,
			Opacity:      true,
			Pose:         true,
			Height:       true,
		}),
		s.Enter(s.Scale(0.96), s.Y(6), s.Opacity(0)),
		s.Exit(s.Scale(0.97), s.Y(4), s.Opacity(0)),
	)
}

// DialogBackdropTransition returns a clean opacity fade for dialog scrims.
func DialogBackdropTransition() s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{
				Duration: 160 * time.Millisecond,
				Ease:     ui.EaseOut,
			},
			ExitDuration: 120 * time.Millisecond,
			ExitEase:     ui.EaseIn,
			Opacity:      true,
		}),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
	)
}

// TooltipTransition returns a fast micro-scale fade for hover tooltips.
func TooltipTransition() s.Attr {
	return TooltipTransitionSide(ui.SideTop)
}

// TooltipTransitionSide returns a fast micro-scale fade for hover tooltips,
// avoiding directional Flip inversion on reused tooltip layers.
func TooltipTransitionSide(_ ui.Side) s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{
				Duration: 110 * time.Millisecond,
				Ease:     ui.EaseOut,
			},
			ExitDuration: 80 * time.Millisecond,
			ExitEase:     ui.EaseIn,
			Opacity:      true,
			Pose:         true,
		}),
		s.Enter(s.Scale(0.95), s.Opacity(0)),
		s.Exit(s.Scale(0.96), s.Opacity(0)),
	)
}

// ListItemTransition animates insertion, removal, and reordering of list rows.
func ListItemTransition() s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{
				Spring: ui.SpringOptions{
					Duration: 220 * time.Millisecond,
					Bounce:   0,
				},
			},
			ExitDuration: 160 * time.Millisecond,
			ExitEase:     ui.EaseInOut,
			Position:     true,
			Opacity:      true,
			Pose:         true,
		}),
		s.Enter(s.Collapse(true), s.Y(-6), s.Opacity(0)),
		s.Exit(s.Collapse(true), s.X(-10), s.Opacity(0)),
	)
}

// SidebarWidthTransition animates single-axis width transitions for collapsible
// sidebars and inspector panes while allowing height to follow layout immediately.
func SidebarWidthTransition() s.Attr {
	return ui.Animate(&ui.Transition{
		Animation: PanelSlide,
		Width:     true,
	})
}

// PanelFadeTransition smoothly fades labels and section titles during panel collapse/expand.
func PanelFadeTransition() s.Attr {
	return ui.Animate(&ui.Transition{
		Animation: ui.Animation{
			Duration: 150 * time.Millisecond,
			Ease:     ui.EaseOut,
		},
		Opacity: true,
	})
}

// DrawerPanelTransition returns an edge-anchored slide + fade entrance/exit transition
// for modal Drawers using percentage translations along the anchored edge.
func DrawerPanelTransition(enterXPercent, enterYPercent float32) s.Attr {
	return s.Of(
		ui.Animate(&ui.Transition{
			Animation:    PanelSlide,
			ExitDuration: 160 * time.Millisecond,
			ExitEase:     ui.EaseIn,
			Opacity:      true,
			Pose:         true,
		}),
		s.Enter(s.TranslatePercent(enterXPercent, enterYPercent), s.Opacity(0.95)),
		s.Exit(s.TranslatePercent(enterXPercent, enterYPercent), s.Opacity(0.95)),
	)
}

// DrawerBackdropTransition returns a clean opacity fade for drawer scrims.
func DrawerBackdropTransition() s.Attr {
	return DialogBackdropTransition()
}

// PressScale returns the target scale for interactive buttons.
func PressScale(pressed, disabled bool) float32 {
	if pressed && !disabled {
		return 0.97
	}
	return 1.0
}

// SubtlePressScale returns a gentler target scale for wider triggers such as
// dropdowns.
func SubtlePressScale(pressed, disabled bool) float32 {
	if pressed && !disabled {
		return 0.985
	}
	return 1.0
}

// SwitchStretchExtra computes transient horizontal thumb stretch (in DIPs)
// from thumb velocity and pointer press state, clamped to [0, maxExtra].
func SwitchStretchExtra(velocity float32, pressed, disabled bool, maxExtra float32) float32 {
	if disabled || maxExtra <= 0 {
		return 0
	}
	speed := velocity
	if speed < 0 {
		speed = -speed
	}
	// Velocity is normalized progress units/sec (typically 0..8 during flips).
	extra := (speed / 7.5) * maxExtra
	if pressed {
		extra += maxExtra * 0.45
	}
	if extra > maxExtra {
		extra = maxExtra
	}
	if extra < 0 {
		return 0
	}
	return extra
}

// SpinnerArc returns the start angle and arc span (both in degrees) for a
// C1-continuous Material-style breathing circular spinner driven by a linear
// loop parameter t in [0, 1).
func SpinnerArc(t float32) (startDeg, spanDeg float32) {
	if t < 0 {
		t = 0
	} else if t >= 1 {
		t -= float32(int(t))
	}

	const minSpan = float32(32)
	const sweep = float32(240)

	var head, tail float32
	if t < 0.5 {
		head = sweep * ui.EaseInOut(t*2)
		tail = 0
	} else {
		head = sweep
		tail = sweep * ui.EaseInOut((t-0.5)*2)
	}

	carrier := float32(480) * t
	startDeg = carrier + tail
	spanDeg = minSpan + (head - tail)
	return startDeg, spanDeg
}

// IndeterminateBar returns clamped normalized [leftFrac, rightFrac] bounds in
// [0, 1] for a smooth accelerating/decelerating indeterminate progress bar.
func IndeterminateBar(t float32) (leftFrac, rightFrac float32) {
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}

	headT := t / 0.82
	if headT < 0 {
		headT = 0
	} else if headT > 1 {
		headT = 1
	}
	rightFrac = ui.EaseInOut(headT)

	tailT := (t - 0.18) / 0.82
	if tailT < 0 {
		tailT = 0
	} else if tailT > 1 {
		tailT = 1
	}
	leftFrac = ui.EaseInOut(tailT)

	if leftFrac < 0 {
		leftFrac = 0
	}
	if rightFrac > 1 {
		rightFrac = 1
	}
	if leftFrac > rightFrac {
		leftFrac = rightFrac
	}
	return leftFrac, rightFrac
}
