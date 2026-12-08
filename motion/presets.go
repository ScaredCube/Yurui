// Package motion defines unified spring physics and transition presets
// for the Warm & Quiet native UI component library.
package motion

import (
	"time"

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
)

// ColorTransition returns an ElementTransition that smoothly fades background
// and border color changes across hover, active, and focus states.
func ColorTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration: 120 * time.Millisecond,
		Ease:     ui.EaseOut,
		Colors:   true,
	}
}

// OverlayTransition returns a crisp 140ms 4px slide + fade entrance/exit
// transition for anchored dropdowns and popovers.
func OverlayTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     140 * time.Millisecond,
		Ease:         ui.EaseOut,
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Y: -4, Opacity: 0, Flip: true},
		Exit:         &ui.Motion{Y: -4, Opacity: 0, Flip: true},
	}
}

// TabPageTransition returns a directional horizontal slide + fade transition
// for tab content panels. dir > 0 slides forward (right-to-left); dir < 0
// reverses direction.
func TabPageTransition(dir, distance float32) ui.ElementTransition {
	if distance <= 0 {
		distance = 24
	}
	if dir == 0 {
		dir = 1
	}
	slide := TabPageSlide
	return ui.ElementTransition{
		Animation:    &slide,
		ExitDuration: 150 * time.Millisecond,
		ExitEase:     ui.EaseOut,
		Enter:        &ui.Motion{X: distance * dir, Opacity: 0},
		Exit:         &ui.Motion{X: -distance * dir, Opacity: 0},
	}
}

// TabPageExitMotion returns the matching ChildExit motion so the departing page
// slides opposite to the incoming page's entrance direction.
func TabPageExitMotion(dir, distance float32) ui.Motion {
	if distance <= 0 {
		distance = 24
	}
	if dir == 0 {
		dir = 1
	}
	return ui.Motion{X: -distance * dir, Opacity: 0}
}

// ToastTransition returns a stacked spring entrance and crisp fade-down exit
// transition for toast notifications.
func ToastTransition() ui.ElementTransition {
	slide := TabPageSlide
	return ui.ElementTransition{
		Animation:    &slide,
		ExitDuration: 150 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Position:     true,
		Enter:        &ui.Motion{Y: 12, Opacity: 0},
		Exit:         &ui.Motion{Y: 6, Opacity: 0},
	}
}

// DialogPanelTransition returns a subtle spring scale + rise entrance for modal dialogs.
func DialogPanelTransition() ui.ElementTransition {
	spring := ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 220 * time.Millisecond,
			Bounce:   0.12,
		},
	}
	return ui.ElementTransition{
		Animation:    &spring,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Scale: 0.96, Y: 6, Opacity: 0},
		Exit:         &ui.Motion{Scale: 0.97, Y: 4, Opacity: 0},
	}
}

// DialogBackdropTransition returns a clean opacity fade for dialog scrims.
func DialogBackdropTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     160 * time.Millisecond,
		Ease:         ui.EaseOut,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}
}

// TooltipTransition returns a fast micro-slide fade for hover tooltips.
func TooltipTransition() ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     110 * time.Millisecond,
		Ease:         ui.EaseOut,
		ExitDuration: 80 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Enter:        &ui.Motion{Y: 3, Opacity: 0, Flip: true},
		Exit:         &ui.Motion{Y: 2, Opacity: 0, Flip: true},
	}
}

// ListItemTransition animates insertion, removal, and reordering of list rows.
func ListItemTransition() ui.ElementTransition {
	spring := ui.Animation{
		Spring: ui.SpringOptions{
			Duration: 220 * time.Millisecond,
			Bounce:   0.12,
		},
	}
	return ui.ElementTransition{
		Animation:    &spring,
		ExitDuration: 130 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Position:     true,
		Enter:        &ui.Motion{Y: -6, Opacity: 0},
		Exit:         &ui.Motion{X: -10, Opacity: 0},
	}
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
