package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Preset selects one of the built-in color palettes.
type Preset int

const (
	// PresetLavender is a muted lavender-gray palette (default).
	PresetLavender Preset = iota
	// PresetSakura is a warm plum-and-sakura palette.
	PresetSakura
	// PresetInk is a minimal monochrome ink palette on warm neutral surfaces.
	PresetInk
)

// AllPresets returns every built-in color preset in display order.
func AllPresets() []Preset {
	return []Preset{
		PresetLavender,
		PresetSakura,
		PresetInk,
	}
}

// String returns the human-readable name of the preset.
func (p Preset) String() string {
	switch p {
	case PresetLavender:
		return "Lavender"
	case PresetSakura:
		return "Sakura"
	case PresetInk:
		return "Monochrome Ink"
	default:
		return "Lavender"
	}
}

// ContrastLevel selects one of the three contrast tiers.
type ContrastLevel uint8

const (
	ContrastStandard ContrastLevel = iota
	ContrastMedium
	ContrastHigh
)

// String returns the human-readable label for a ContrastLevel.
func (c ContrastLevel) String() string {
	switch c {
	case ContrastMedium:
		return "Medium"
	case ContrastHigh:
		return "High"
	default:
		return "Standard"
	}
}

// SpacingScale locks all layout spacing to a strict 4px grid.
type SpacingScale struct {
	XS  float32 // 4
	SM  float32 // 8
	MD  float32 // 12
	LG  float32 // 16
	XL  float32 // 24
	XXL float32 // 32
}

// RadiusScale defines the desktop geometry corner radii.
type RadiusScale struct {
	Control   float32 // 6  - buttons, inputs, checkboxes, dropdown items
	Container float32 // 10 - cards, panels, dropdown menus, dialogs
	Pill      float32 // 9999 - switches, badges
}

// ControlHeights defines baseline heights so inline controls align cleanly.
type ControlHeights struct {
	SM float32 // 28
	MD float32 // 32
	LG float32 // 38
}

// TypographyScale defines the four locked type sizes for desktop UI.
type TypographyScale struct {
	Caption float32 // 12
	Body    float32 // 13
	Title   float32 // 16
	Heading float32 // 20
}

// FontScale defines optional font family stacks for UI body text, display headings,
// and monospace code/numeric text. Empty fields keep the platform default
// (or "monospace" for Mono).
type FontScale struct {
	Body    string
	Display string
	Mono    string
}

// Tokens holds all semantic colors and metrics for a single theme appearance.
type Tokens struct {
	Name   string
	IsDark bool
	Preset Preset

	// 100% Opaque surface elevation hierarchy
	BgCanvas   s.Color
	BgSurface  s.Color
	BgElevated s.Color
	BgMuted    s.Color
	BgHover    s.Color
	BgPressed  s.Color

	// Crisp 1px borders
	BorderSubtle s.Color
	BorderStrong s.Color

	// Text hierarchy
	TextPrimary   s.Color
	TextSecondary s.Color
	TextDisabled  s.Color

	// Accent & status colors
	Accent         s.Color
	AccentHover    s.Color
	AccentPressed  s.Color
	AccentText     s.Color
	InactiveAccent s.Color
	Danger         s.Color
	DangerText     s.Color
	Warning        s.Color
	Success        s.Color
	FocusRing      s.Color
	Selection      s.Color

	// Elevation shadows (reserved for floating overlays and elevated containers)
	ShadowOverlay s.Color
	ShadowSubtle  s.Color

	// Geometry & typography metrics
	Space  SpacingScale
	Radius RadiusScale
	Height ControlHeights
	Type   TypographyScale
	Font   FontScale
}

var (
	defaultSpacing = SpacingScale{XS: 4, SM: 8, MD: 12, LG: 16, XL: 24, XXL: 32}
	defaultRadius  = RadiusScale{Control: 6, Container: 10, Pill: 9999}
	defaultHeights = ControlHeights{SM: 28, MD: 32, LG: 38}
	defaultType    = TypographyScale{Caption: 12, Body: 13, Title: 16, Heading: 20}
)

// Dark returns the standard-contrast dark Tokens for preset p.
func Dark(p Preset) Tokens {
	return Build(p, true, ContrastStandard)
}

// Light returns the standard-contrast light Tokens for preset p.
func Light(p Preset) Tokens {
	return Build(p, false, ContrastStandard)
}

// Build constructs opaque Tokens for the given preset, appearance, and contrast tier.
func Build(p Preset, dark bool, contrast ContrastLevel) Tokens {
	switch p {
	case PresetSakura:
		return buildFromScheme(p, sakuraSchemes, dark, contrast)
	case PresetInk:
		return buildInk(dark, contrast)
	default:
		return buildFromScheme(PresetLavender, lavenderSchemes, dark, contrast)
	}
}

// WithFonts returns a copy of Tokens using the given font family overrides.
func (t Tokens) WithFonts(f FontScale) Tokens {
	t.Font = f
	return t
}

// DisplayFont returns the heading/title display font family, falling back to Font.Body.
func (t Tokens) DisplayFont() string {
	if t.Font.Display != "" {
		return t.Font.Display
	}
	return t.Font.Body
}

// MonoFont returns the monospace font family, defaulting to "monospace".
func (t Tokens) MonoFont() string {
	if t.Font.Mono != "" {
		return t.Font.Mono
	}
	return "monospace"
}

// ToMyGoTheme converts these design tokens into a native *ui.Theme so built-in
// widgets (e.g. text carets, selections, scrollbars, focus rings) align cleanly.
func (t Tokens) ToMyGoTheme() *ui.Theme {
	scrollbar := s.RGBA(28, 25, 23, 0.28)
	menuHighlight := t.BgHover
	if t.IsDark {
		scrollbar = s.RGBA(255, 255, 255, 0.28)
		menuHighlight = t.BgPressed
	}
	return &ui.Theme{
		Dark:               t.IsDark,
		DisableAutoDimming: true,
		Background:         t.BgCanvas,
		Surface:            t.BgSurface,
		SurfaceHover:       t.BgHover,
		SurfacePressed:     t.BgPressed,
		Border:             t.BorderSubtle,
		BorderStrong:       t.BorderStrong,
		Text:               t.TextPrimary,
		TextMuted:          t.TextSecondary,
		Accent:             t.Accent,
		AccentHover:        t.AccentHover,
		AccentPressed:      t.AccentPressed,
		AccentText:         t.AccentText,
		InactiveAccent:     t.InactiveAccent,
		Danger:             t.Danger,
		Warning:            t.Warning,
		Success:            t.Success,
		Selection:          t.Selection,
		Focus:              t.FocusRing,
		FocusRingWidth:     2,
		FocusRingOffset:    1,
		Inverse:            t.TextPrimary,
		InverseText:        t.BgCanvas,
		MenuHighlight:      menuHighlight,
		MenuHighlightText:  t.TextPrimary,
		Scrollbar:          scrollbar,
		Radius:             t.Radius.Control,
		Spacing:            t.Space.XS,
		FontSize:           t.Type.Body,
		Font:               t.Font.Body,
		TooltipWarm:        400 * time.Millisecond,
	}
}
