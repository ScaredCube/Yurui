package yui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

func totpMetrics(tok theme.Tokens, size ControlSize) (fontSize, gap, radius float32) {
	switch size {
	case SizeSM:
		return 16, 6, tok.Radius.Control
	case SizeLG:
		return 24, 10, tok.Radius.Container
	default:
		return 20, 8, tok.Radius.Control + 2
	}
}

// TOTPInputEl is a 4-digit or 6-digit segmented one-time password / TOTP input
// styled for Warm & Quiet with spring completion pulse and invalid shake.
type TOTPInputEl struct {
	otc        *ui.OneTimeCodeElement
	size       *ui.Signal[ControlSize]
	invalidFn  *ui.Signal[func() bool]
	disabledFn *ui.Signal[func() bool]
	maskedFn   *ui.Signal[func() bool]
	invalid    *ui.Memo[bool]
	disabled   *ui.Memo[bool]
	masked     *ui.Memo[bool]
	onComplete func(string)
}

// TOTPInput creates a segmented TOTP verification input bound to value.
// Optional digits selects 4-digit or 6-digit mode (defaults to 6 with a 3-3 split).
func TOTPInput(value *ui.Signal[string], digits ...int) *TOTPInputEl {
	n := 6
	if len(digits) > 0 && digits[0] > 0 {
		n = digits[0]
	}

	el := &TOTPInputEl{
		otc:        ui.OneTimeCodeInput(value),
		size:       ui.NewSignal(SizeMD).OwnedWrite(),
		invalidFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		maskedFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
	}
	el.invalid = ui.NewMemo(func() bool { return el.invalidFn.Get()() })
	el.disabled = ui.NewMemo(func() bool { return el.disabledFn.Get()() })
	el.masked = ui.NewMemo(func() bool { return el.maskedFn.Get()() })

	if n == 6 {
		el.otc.Groups(3, 3)
	} else {
		el.otc.Length(n)
	}

	tokSig := theme.Signal()
	shakeAnim := ui.NewAnimated(0, motion.Press)
	popAnim := ui.NewAnimated(1, motion.DigitPop)

	ui.Watch(el.invalid.Get, func(cur, prev bool) {
		if cur && !prev {
			shakeAnim.Play([]ui.Keyframe{
				{At: 0, Value: 0},
				{At: 45 * time.Millisecond, Value: -5, Ease: ui.EaseOut},
				{At: 105 * time.Millisecond, Value: 4.5, Ease: ui.EaseInOut},
				{At: 165 * time.Millisecond, Value: -2.5, Ease: ui.EaseInOut},
				{At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
				{At: 270 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
			})
		}
	})

	el.otc.
		Autofill(ui.AutofillOneTimeCode).
		Masked(el.masked).
		OnComplete(func(code string) {
			popAnim.Play([]ui.Keyframe{
				{At: 0, Value: 1},
				{At: 95 * time.Millisecond, Value: 1.022, Ease: ui.EaseOut},
				{At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
			})
			if el.onComplete != nil {
				el.onComplete(code)
			}
		}).
		Disabled(el.disabled).
		Invalid(el.invalid).
		Style(
			s.Origin(0.5, 0.5),
			ui.LivePose(ui.AnimatedPose{X: shakeAnim, Scale: popAnim}),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				fs, gap, rad := totpMetrics(tok, el.size.Get())
				dis := el.disabled.Get()
				inv := el.invalid.Get()

				fg := tok.TextPrimary
				border := tok.BorderSubtle
				cur := s.CursorText
				op := float32(1)
				if dis {
					fg = tok.TextDisabled
					cur = s.CursorDefault
					op = 0.60
				} else if inv {
					border = tok.Danger
				}

				base := s.Of(
					s.Font(tok.MonoFont()),
					s.FontWeight(s.Semibold),
					s.FontSize(fs),
					s.Gap(gap),
					s.Radius(rad),
					s.TextColor(fg),
					s.CaretColor(tok.Accent),
					s.BorderColor(border),
					s.Cursor(cur),
					s.Opacity(op),
				)
				if dis || inv {
					return base
				}
				return s.Of(base, s.Hover(s.BorderColor(tok.BorderStrong)))
			}),
		)

	return el
}

// TOTP4 creates a 4-digit TOTP / PIN verification input bound to value.
func TOTP4(value *ui.Signal[string]) *TOTPInputEl {
	return TOTPInput(value, 4)
}

// TOTP6 creates a 6-digit TOTP verification input (grouped 3-3) bound to value.
func TOTP6(value *ui.Signal[string]) *TOTPInputEl {
	return TOTPInput(value, 6)
}

// Length sets the total number of digit boxes without group separators.
func (el *TOTPInputEl) Length(n int) *TOTPInputEl {
	el.otc.Length(n)
	return el
}

// Groups splits the boxes into groups separated by dashes (for example Groups(3, 3)).
func (el *TOTPInputEl) Groups(sizes ...int) *TOTPInputEl {
	el.otc.Groups(sizes...)
	return el
}

// Size sets the box typography and spacing preset.
func (el *TOTPInputEl) Size(sz ControlSize) *TOTPInputEl {
	el.size.Set(sz)
	return el
}

// Masked displays dots instead of digits while true.
// Accepts bool, func() bool, or ui.Reader[bool].
func (el *TOTPInputEl) Masked(v any) *TOTPInputEl {
	el.maskedFn.Set(anyBoolGetter(v))
	return el
}

// Autofill sets what the system offers to fill the field with.
// Defaults to ui.AutofillOneTimeCode (e.g. SMS/system verification codes);
// pass ui.AutofillNone for user-chosen PINs that should not trigger autofill.
func (el *TOTPInputEl) Autofill(k ui.AutofillKind) *TOTPInputEl {
	el.otc.Autofill(k)
	return el
}

// Alphanumeric allows both letters and digits.
func (el *TOTPInputEl) Alphanumeric() *TOTPInputEl {
	el.otc.Alphanumeric()
	return el
}

// Accept filters and transforms input runes with fn.
func (el *TOTPInputEl) Accept(fn func(r rune) (rune, bool)) *TOTPInputEl {
	el.otc.Accept(fn)
	return el
}

// Invalid marks the TOTP boxes with an error border and shake animation when true.
// Accepts bool, func() bool, or ui.Reader[bool].
func (el *TOTPInputEl) Invalid(bad any) *TOTPInputEl {
	el.invalidFn.Set(anyBoolGetter(bad))
	return el
}

// Disabled disables editing and dims the verification boxes.
// Accepts bool, func() bool, or ui.Reader[bool].
func (el *TOTPInputEl) Disabled(d any) *TOTPInputEl {
	el.disabledFn.Set(anyBoolGetter(d))
	return el
}

// Label sets the accessibility label of the TOTP input.
// Accepts string, func() string, or ui.Reader[string].
func (el *TOTPInputEl) Label(l any) *TOTPInputEl {
	el.otc.Label(anyStringGetter(l))
	return el
}

// AutoFocus focuses the TOTP input when mounted.
func (el *TOTPInputEl) AutoFocus() *TOTPInputEl {
	el.otc.AutoFocus()
	return el
}

// OnChange registers a callback invoked whenever the TOTP value changes.
func (el *TOTPInputEl) OnChange(fn func()) *TOTPInputEl {
	el.otc.OnChange(fn)
	return el
}

// OnComplete registers a callback invoked when the user fills all digits.
func (el *TOTPInputEl) OnComplete(fn func(code string)) *TOTPInputEl {
	el.onComplete = fn
	return el
}

// OnSubmit registers a callback invoked when Enter is pressed inside the field.
func (el *TOTPInputEl) OnSubmit(fn func()) *TOTPInputEl {
	el.otc.OnSubmit(fn)
	return el
}

// Focus gives keyboard focus to the TOTP input.
func (el *TOTPInputEl) Focus(options ...ui.FocusOptions) *TOTPInputEl {
	if !el.disabled.Peek() {
		el.otc.Focus(options...)
	}
	return el
}

// Focused reports whether the TOTP input currently has keyboard focus.
func (el *TOTPInputEl) Focused() bool {
	return !el.disabled.Peek() && el.otc.Focused()
}

// Element returns the underlying ui.Element.
func (el *TOTPInputEl) Element() ui.Element {
	return el.otc.Element
}
