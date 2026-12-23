package yui

import (
	"math"
	"reflect"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
)

// IconValue is what Icon setters accept: an *ui.SVG, or a function, signal,
// memo, or async giving one.
type IconValue = ui.SVGValue

type mixOklabKey struct {
	a, b  s.Color
	tBits uint32
}

type mixOklabEntry struct {
	key mixOklabKey
	val s.Color
	set bool
}

var mixOklabCache [256]mixOklabEntry

// cachedMixOklab memoizes Oklab color mixing across repeated theme/state updates.
// Palette or LightDark colors are resolved against the current theme before mixing
// so symbolic tokens never mix against black.
func cachedMixOklab(a, b s.Color, t float32) s.Color {
	if a.Themed() || b.Themed() {
		if c := ui.Current(); c != nil {
			if th := c.Theme(); th != nil {
				a = th.Resolve(a)
				b = th.Resolve(b)
			}
		}
	}
	tBits := math.Float32bits(t)
	k := mixOklabKey{a: a, b: b, tBits: tBits}
	h := (uint32(a.R)*31 ^ uint32(a.G)*17 ^ uint32(a.B)*13 ^ uint32(a.A)*7) ^
		(uint32(b.R)*37 ^ uint32(b.G)*23 ^ uint32(b.B)*19 ^ uint32(b.A)*11) ^
		(tBits >> 16) ^ tBits
	slot := &mixOklabCache[h&255]
	if slot.set && slot.key == k {
		return slot.val
	}
	v := a.MixOklab(b, t)
	slot.key = k
	slot.val = v
	slot.set = true
	return v
}

func isNilAny(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Func, reflect.Interface, reflect.Slice, reflect.Map:
		return rv.IsNil()
	}
	return false
}

func stringGetterReactive[V ui.StringValue](v V) (func() string, bool) {
	switch x := any(v).(type) {
	case string:
		return func() string { return x }, false
	case func() string:
		if x == nil {
			return func() string { return "" }, false
		}
		return x, true
	case interface{ Get() string }:
		if isNilAny(x) {
			return func() string { return "" }, false
		}
		return x.Get, true
	default:
		rv := reflect.ValueOf(v)
		if !rv.IsValid() {
			return func() string { return "" }, false
		}
		val := rv.String()
		return func() string { return val }, false
	}
}

func stringGetter[V ui.StringValue](v V) func() string {
	fn, _ := stringGetterReactive(v)
	return fn
}

func boolGetter[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		if x == nil {
			return func() bool { return false }
		}
		return x
	case interface{ Get() bool }:
		if isNilAny(x) {
			return func() bool { return false }
		}
		return x.Get
	default:
		rv := reflect.ValueOf(v)
		if !rv.IsValid() {
			return func() bool { return false }
		}
		val := rv.Bool()
		return func() bool { return val }
	}
}

func floatGetter[V ui.FloatValue](v V) func() float64 {
	switch x := any(v).(type) {
	case float32:
		f := float64(x)
		return func() float64 { return f }
	case float64:
		return func() float64 { return x }
	case int:
		f := float64(x)
		return func() float64 { return f }
	case func() float64:
		if x == nil {
			return func() float64 { return 0 }
		}
		return x
	case interface{ Get() float64 }:
		if isNilAny(x) {
			return func() float64 { return 0 }
		}
		return x.Get
	default:
		r := reflect.ValueOf(v)
		if !r.IsValid() {
			return func() float64 { return 0 }
		}
		var f float64
		switch r.Kind() {
		case reflect.Float32, reflect.Float64:
			f = r.Float()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			f = float64(r.Int())
		}
		return func() float64 { return f }
	}
}

func svgGetter(v any) func() *ui.SVG {
	switch x := v.(type) {
	case *ui.SVG:
		if x == nil {
			return func() *ui.SVG { return nil }
		}
		return func() *ui.SVG { return x }
	case func() *ui.SVG:
		if x == nil {
			return func() *ui.SVG { return nil }
		}
		return x
	case interface{ Get() *ui.SVG }:
		if isNilAny(x) {
			return func() *ui.SVG { return nil }
		}
		return x.Get
	default:
		return func() *ui.SVG { return nil }
	}
}

func anyStringGetter(v any) func() string {
	switch x := v.(type) {
	case string:
		return func() string { return x }
	case func() string:
		if x == nil {
			return func() string { return "" }
		}
		return x
	case interface{ Get() string }:
		if isNilAny(x) {
			return func() string { return "" }
		}
		return x.Get
	default:
		return func() string { return "" }
	}
}

func anyBoolGetter(v any) func() bool {
	switch x := v.(type) {
	case bool:
		return func() bool { return x }
	case func() bool:
		if x == nil {
			return func() bool { return false }
		}
		return x
	case interface{ Get() bool }:
		if isNilAny(x) {
			return func() bool { return false }
		}
		return x.Get
	default:
		return func() bool { return false }
	}
}

func listGetterReactive[T any, V ui.ListValue[T]](v V) (func() []T, bool) {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }, false
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x, true
	case interface{ Get() []T }:
		if isNilAny(x) {
			return func() []T { return nil }, false
		}
		return x.Get, true
	default:
		return func() []T { return nil }, false
	}
}

func listGetter[T any, V ui.ListValue[T]](v V) func() []T {
	fn, _ := listGetterReactive[T](v)
	return fn
}

// ControlSize selects one of the three aligned desktop control height presets.
type ControlSize uint8

const (
	// SizeMD is the default 32px desktop control height.
	SizeMD ControlSize = iota
	// SizeSM is the compact 28px control height.
	SizeSM
	// SizeLG is the roomy 38px control height.
	SizeLG
)

// Tone selects a semantic visual tone for Alerts and Toasts.
type Tone uint8

const (
	ToneNeutral Tone = iota
	ToneAccent
	ToneSuccess
	ToneWarning
	ToneDanger
)

func controlHeight(tok theme.Tokens, size ControlSize) float32 {
	switch size {
	case SizeSM:
		return tok.Height.SM
	case SizeLG:
		return tok.Height.LG
	default:
		return tok.Height.MD
	}
}

func controlFontSize(tok theme.Tokens, size ControlSize) float32 {
	switch size {
	case SizeSM:
		return tok.Type.Caption
	case SizeLG:
		return tok.Type.Body + 1
	default:
		return tok.Type.Body
	}
}

func displayFontAttr(tok theme.Tokens) s.Attr {
	if f := tok.DisplayFont(); f != "" {
		return s.Font(f)
	}
	return s.Attr{}
}

func controlPaddingX(size ControlSize) float32 {
	switch size {
	case SizeSM:
		return 10
	case SizeLG:
		return 18
	default:
		return 14
	}
}

// overlayHoverBg returns a hover highlight color that contrasts cleanly against
// tok.BgElevated (in dark mode presets, BgHover shares the same surface token as BgElevated).
func frostedBorderColor(tok theme.Tokens) s.Color {
	if tok.IsDark {
		return s.RGBA(255, 255, 255, 0.10)
	}
	return tok.BorderSubtle
}

// applyFrostedPanel applies a subtle frosted-glass backdrop blur and tinted
// translucent fill consistent with Popover.Frosted() and ToastViewport.
func applyFrostedPanel(el ui.Element, tokSig ui.Reader[theme.Tokens], blur, lightAlpha, darkAlpha float32, radiusFn func(theme.Tokens) float32) {
	el.
		Material(glass.Blur{Radius: blur}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			tok := tokSig.Peek()
			tint := tok.BgSurface.Alpha(lightAlpha)
			if tok.IsDark {
				tint = tok.BgElevated.Alpha(darkAlpha)
			}
			var rad float32
			if radiusFn != nil {
				rad = radiusFn(tok)
			}
			p.Fill(r, tint, rad)
		})
	ui.Effect(func() {
		tokSig.Get()
		el.Repaint()
	})
}

func overlayHoverBg(tok theme.Tokens) s.Color {
	if tok.IsDark {
		return tok.BgPressed
	}
	return tok.BgHover
}

func toneColors(tok theme.Tokens, tone Tone) (accent, tintBg, border, fg s.Color) {
	switch tone {
	case ToneAccent:
		accent = tok.Accent
	case ToneSuccess:
		accent = tok.Success
	case ToneWarning:
		accent = tok.Warning
	case ToneDanger:
		accent = tok.Danger
	default: // ToneNeutral
		return tok.TextSecondary, tok.BgMuted, tok.BorderSubtle, tok.TextPrimary
	}

	mixRatio := float32(0.90)
	borderAlpha := float32(0.14)
	if tok.IsDark {
		mixRatio = 0.86
		borderAlpha = 0.18
	}
	tintBg = cachedMixOklab(accent, tok.BgSurface, mixRatio)
	border = accent.Alpha(borderAlpha)
	fg = accent
	if !tok.IsDark && (tone == ToneWarning || tone == ToneSuccess) {
		fg = cachedMixOklab(accent, tok.TextPrimary, 0.25)
	}
	return accent, tintBg, border, fg
}

// Field wraps a form control with an optional caption label above and helper
// or validation error message below.
func Field[L, H ui.StringValue, E ui.BoolValue](label L, helper H, isError E, content func()) ui.Element {
	getLabel := stringGetter(label)
	getHelper := stringGetter(helper)
	getErr := boolGetter(isError)
	tokSig := theme.Signal()

	return ui.Column().
		Style(s.Dynamic(func() s.Attr {
			return s.Gap(tokSig.Get().Space.XS)
		})).
		Children(func() {
			ui.Show(func() bool { return getLabel() != "" }, func() {
				ui.Text(getLabel).Style(
					s.SingleLine(true),
					s.FontWeight(500),
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			if content != nil {
				content()
			}
			ui.Show(func() bool { return getHelper() != "" }, func() {
				ui.Text(getHelper).Style(
					s.Dynamic(func() s.Attr {
						tok := tokSig.Get()
						fg := tok.TextSecondary
						if getErr() {
							fg = tok.Danger
						}
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(fg))
					}),
				)
			})
		})
}
