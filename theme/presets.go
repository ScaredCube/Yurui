package theme

import "github.com/egoist/mygo/style"

type schemeSpec struct {
	primary                 string
	onPrimary               string
	err                     string
	onErr                   string
	surface                 string
	onSurface               string
	onSurfaceVariant        string
	outline                 string
	outlineVariant          string
	surfaceBright           string
	surfaceContainerLowest  string
	surfaceContainerLow     string
	surfaceContainer        string
	surfaceContainerHigh    string
	surfaceContainerHighest string
}

type presetSchemes struct {
	light       schemeSpec
	lightMedium schemeSpec
	lightHigh   schemeSpec
	dark        schemeSpec
	darkMedium  schemeSpec
	darkHigh    schemeSpec
}

func (ps presetSchemes) pick(dark bool, contrast ContrastLevel) schemeSpec {
	if dark {
		switch contrast {
		case ContrastMedium:
			return ps.darkMedium
		case ContrastHigh:
			return ps.darkHigh
		default:
			return ps.dark
		}
	}
	switch contrast {
	case ContrastMedium:
		return ps.lightMedium
	case ContrastHigh:
		return ps.lightHigh
	default:
		return ps.light
	}
}

func buildFromScheme(preset Preset, ps presetSchemes, dark bool, contrast ContrastLevel) Tokens {
	s := ps.pick(dark, contrast)

	surface := style.Hex(s.surface)
	onSurface := style.Hex(s.onSurface)
	onSurfaceVariant := style.Hex(s.onSurfaceVariant)
	primary := style.Hex(s.primary)
	onPrimary := style.Hex(s.onPrimary)
	errColor := style.Hex(s.err)
	onErr := style.Hex(s.onErr)
	outline := style.Hex(s.outline)
	outlineVariant := style.Hex(s.outlineVariant)

	borderSubtleAlpha := float32(0.55)
	borderStrongAlpha := float32(0.65)
	if dark {
		switch contrast {
		case ContrastMedium:
			borderSubtleAlpha = 0.82
			borderStrongAlpha = 1.0
		case ContrastHigh:
			borderSubtleAlpha = 1.0
			borderStrongAlpha = 1.0
		}
	} else {
		borderSubtleAlpha = 0.36
		borderStrongAlpha = 0.28
		switch contrast {
		case ContrastMedium:
			borderSubtleAlpha = 0.62
			borderStrongAlpha = 0.58
		case ContrastHigh:
			borderSubtleAlpha = 0.92
			borderStrongAlpha = 1.0
		}
	}

	if dark {
		return Tokens{
			Name:           preset.String(),
			IsDark:         true,
			Preset:         preset,
			BgCanvas:       surface,
			BgSurface:      style.Hex(s.surfaceContainerLow),
			BgMuted:        style.Hex(s.surfaceContainer),
			BgElevated:     style.Hex(s.surfaceContainerHigh),
			BgHover:        style.Hex(s.surfaceContainerHigh),
			BgPressed:      style.Hex(s.surfaceContainerHighest),
			BorderSubtle:   outlineVariant.Alpha(borderSubtleAlpha),
			BorderStrong:   outline.Alpha(borderStrongAlpha),
			TextPrimary:    onSurface,
			TextSecondary:  onSurfaceVariant,
			TextDisabled:   onSurfaceVariant.MixOklab(surface, 0.45),
			Accent:         primary,
			AccentHover:    primary.MixOklab(style.Hex("#FFFFFF"), 0.14),
			AccentPressed:  primary.MixOklab(onPrimary, 0.16),
			AccentText:     onPrimary,
			InactiveAccent: primary.MixOklab(surface, 0.45),
			Danger:         errColor,
			DangerText:     onErr,
			Warning:        style.Hex("#E3A23B"),
			Success:        style.Hex("#3FB950"),
			FocusRing:      primary.Alpha(0.45),
			Selection:      primary.Alpha(0.28),
			ShadowOverlay:  style.RGBA(0, 0, 0, 0.34),
			ShadowSubtle:   style.RGBA(0, 0, 0, 0.22),
			Space:          defaultSpacing,
			Radius:         defaultRadius,
			Height:         defaultHeights,
			Type:           defaultType,
		}
	}

	return Tokens{
		Name:           preset.String(),
		IsDark:         false,
		Preset:         preset,
		BgCanvas:       style.Hex(s.surfaceContainerLow),
		BgSurface:      style.Hex(s.surfaceContainerLowest),
		BgElevated:     style.Hex(s.surfaceBright),
		BgMuted:        style.Hex(s.surfaceContainer),
		BgHover:        style.Hex(s.surfaceContainerHigh),
		BgPressed:      style.Hex(s.surfaceContainerHighest),
		BorderSubtle:   outlineVariant.Alpha(borderSubtleAlpha),
		BorderStrong:   outline.Alpha(borderStrongAlpha),
		TextPrimary:    onSurface,
		TextSecondary:  onSurfaceVariant,
		TextDisabled:   onSurfaceVariant.MixOklab(surface, 0.48),
		Accent:         primary,
		AccentHover:    primary.MixOklab(style.Hex("#000000"), 0.10),
		AccentPressed:  primary.MixOklab(style.Hex("#000000"), 0.20),
		AccentText:     onPrimary,
		InactiveAccent: primary.MixOklab(surface, 0.45),
		Danger:         errColor,
		DangerText:     onErr,
		Warning:        style.Hex("#B86E00"),
		Success:        style.Hex("#1F883D"),
		FocusRing:      primary.Alpha(0.45),
		Selection:      primary.Alpha(0.20),
		ShadowOverlay:  style.RGBA(28, 25, 23, 0.09),
		ShadowSubtle:   style.RGBA(28, 25, 23, 0.05),
		Space:          defaultSpacing,
		Radius:         defaultRadius,
		Height:         defaultHeights,
		Type:           defaultType,
	}
}

func buildInk(dark bool, contrast ContrastLevel) Tokens {
	if dark {
		subtle := style.RGBA(255, 255, 255, 0.08)
		strong := style.RGBA(255, 255, 255, 0.16)
		switch contrast {
		case ContrastMedium:
			subtle = style.RGBA(255, 255, 255, 0.16)
			strong = style.RGBA(255, 255, 255, 0.26)
		case ContrastHigh:
			subtle = style.RGBA(255, 255, 255, 0.26)
			strong = style.RGBA(255, 255, 255, 0.40)
		}
		accent := style.Hex("#F2F1ED")
		return Tokens{
			Name:           PresetInk.String(),
			IsDark:         true,
			Preset:         PresetInk,
			BgCanvas:       style.Hex("#141413"),
			BgSurface:      style.Hex("#1C1C1A"),
			BgElevated:     style.Hex("#242422"),
			BgMuted:        style.Hex("#232320"),
			BgHover:        style.Hex("#2B2B28"),
			BgPressed:      style.Hex("#32322E"),
			BorderSubtle:   subtle,
			BorderStrong:   strong,
			TextPrimary:    style.Hex("#F2F1ED"),
			TextSecondary:  style.Hex("#A6A49D"),
			TextDisabled:   style.Hex("#63615B"),
			Accent:         accent,
			AccentHover:    style.Hex("#E2E0DA"),
			AccentPressed:  style.Hex("#D1CFC7"),
			AccentText:     style.Hex("#141413"),
			InactiveAccent: style.Hex("#9B9991"),
			Danger:         style.Hex("#CF3B33"),
			DangerText:     style.Hex("#FFFFFF"),
			Warning:        style.Hex("#E3A23B"),
			Success:        style.Hex("#3FB950"),
			FocusRing:      accent.Alpha(0.45),
			Selection:      accent.Alpha(0.28),
			ShadowOverlay:  style.RGBA(0, 0, 0, 0.32),
			ShadowSubtle:   style.RGBA(0, 0, 0, 0.20),
			Space:          defaultSpacing,
			Radius:         defaultRadius,
			Height:         defaultHeights,
			Type:           defaultType,
		}
	}

	subtle := style.RGBA(28, 25, 23, 0.09)
	strong := style.RGBA(28, 25, 23, 0.18)
	switch contrast {
	case ContrastMedium:
		subtle = style.RGBA(28, 25, 23, 0.18)
		strong = style.RGBA(28, 25, 23, 0.28)
	case ContrastHigh:
		subtle = style.RGBA(28, 25, 23, 0.28)
		strong = style.RGBA(28, 25, 23, 0.44)
	}
	accent := style.Hex("#1C1B18")
	return Tokens{
		Name:           PresetInk.String(),
		IsDark:         false,
		Preset:         PresetInk,
		BgCanvas:       style.Hex("#F7F6F3"),
		BgSurface:      style.Hex("#FFFFFF"),
		BgElevated:     style.Hex("#FDFCFA"),
		BgMuted:        style.Hex("#EFEDE8"),
		BgHover:        style.Hex("#E6E3DC"),
		BgPressed:      style.Hex("#DDD9D0"),
		BorderSubtle:   subtle,
		BorderStrong:   strong,
		TextPrimary:    style.Hex("#1C1B18"),
		TextSecondary:  style.Hex("#636058"),
		TextDisabled:   style.Hex("#A8A49B"),
		Accent:         accent,
		AccentHover:    style.Hex("#2E2C28"),
		AccentPressed:  style.Hex("#3E3B36"),
		AccentText:     style.Hex("#F7F6F3"),
		InactiveAccent: style.Hex("#78756E"),
		Danger:         style.Hex("#C9372C"),
		DangerText:     style.Hex("#FFFFFF"),
		Warning:        style.Hex("#B86E00"),
		Success:        style.Hex("#1F883D"),
		FocusRing:      accent.Alpha(0.45),
		Selection:      accent.Alpha(0.20),
		ShadowOverlay:  style.RGBA(28, 25, 23, 0.09),
		ShadowSubtle:   style.RGBA(28, 25, 23, 0.05),
		Space:          defaultSpacing,
		Radius:         defaultRadius,
		Height:         defaultHeights,
		Type:           defaultType,
	}
}

var lavenderSchemes = presetSchemes{
	light: schemeSpec{
		primary:                 "#7858D6",
		onPrimary:               "#FFFFFF",
		err:                     "#BA1A1A",
		onErr:                   "#FFFFFF",
		surface:                 "#FAF8FF",
		onSurface:               "#191724",
		onSurfaceVariant:        "#474356",
		outline:                 "#78728C",
		outlineVariant:          "#D1C9E6",
		surfaceBright:           "#FFFFFF",
		surfaceContainerLowest:  "#FCFBFF",
		surfaceContainerLow:     "#F9F7FE",
		surfaceContainer:        "#EFEBF9",
		surfaceContainerHigh:    "#E8E2F6",
		surfaceContainerHighest: "#E0D8F2",
	},
	lightMedium: schemeSpec{
		primary:                 "#5335A8",
		onPrimary:               "#FFFFFF",
		err:                     "#740006",
		onErr:                   "#FFFFFF",
		surface:                 "#FAF8FF",
		onSurface:               "#121016",
		onSurfaceVariant:        "#37353D",
		outline:                 "#54515A",
		outlineVariant:          "#6F6B75",
		surfaceBright:           "#FFFFFF",
		surfaceContainerLowest:  "#FCFBFF",
		surfaceContainerLow:     "#F9F7FE",
		surfaceContainer:        "#E8E2F6",
		surfaceContainerHigh:    "#DDD6EE",
		surfaceContainerHighest: "#D2CAE6",
	},
	lightHigh: schemeSpec{
		primary:                 "#302359",
		onPrimary:               "#FFFFFF",
		err:                     "#600004",
		onErr:                   "#FFFFFF",
		surface:                 "#FAF8FF",
		onSurface:               "#000000",
		onSurfaceVariant:        "#000000",
		outline:                 "#2D2B33",
		outlineVariant:          "#4B4851",
		surfaceBright:           "#FAF8FF",
		surfaceContainerLowest:  "#FFFFFF",
		surfaceContainerLow:     "#F3EFFB",
		surfaceContainer:        "#E6E1E9",
		surfaceContainerHigh:    "#D8D3DA",
		surfaceContainerHighest: "#CAC5CD",
	},
	dark: schemeSpec{
		primary:                 "#CDBDFF",
		onPrimary:               "#34275E",
		err:                     "#FFB4AB",
		onErr:                   "#690005",
		surface:                 "#141318",
		onSurface:               "#E6E1E9",
		onSurfaceVariant:        "#CAC4CF",
		outline:                 "#938F99",
		outlineVariant:          "#48454E",
		surfaceBright:           "#3A383E",
		surfaceContainerLowest:  "#0F0D13",
		surfaceContainerLow:     "#1C1B20",
		surfaceContainer:        "#201F24",
		surfaceContainerHigh:    "#2B292F",
		surfaceContainerHighest: "#36343A",
	},
	darkMedium: schemeSpec{
		primary:                 "#E2D6FF",
		onPrimary:               "#291C52",
		err:                     "#FFD2CC",
		onErr:                   "#540003",
		surface:                 "#141318",
		onSurface:               "#FFFFFF",
		onSurfaceVariant:        "#E0DAE5",
		outline:                 "#B5B0BB",
		outlineVariant:          "#938E99",
		surfaceBright:           "#46434A",
		surfaceContainerLowest:  "#08070C",
		surfaceContainerLow:     "#1E1D22",
		surfaceContainer:        "#29272D",
		surfaceContainerHigh:    "#343238",
		surfaceContainerHighest: "#3F3D43",
	},
	darkHigh: schemeSpec{
		primary:                 "#F4EDFF",
		onPrimary:               "#000000",
		err:                     "#FFECE9",
		onErr:                   "#000000",
		surface:                 "#141318",
		onSurface:               "#FFFFFF",
		onSurfaceVariant:        "#FFFFFF",
		outline:                 "#F4EEF9",
		outlineVariant:          "#C6C0CB",
		surfaceBright:           "#524F55",
		surfaceContainerLowest:  "#000000",
		surfaceContainerLow:     "#201F24",
		surfaceContainer:        "#312F35",
		surfaceContainerHigh:    "#3D3A41",
		surfaceContainerHighest: "#48464C",
	},
}

var sakuraSchemes = presetSchemes{
	light: schemeSpec{
		primary:                 "#D42B69",
		onPrimary:               "#FFFFFF",
		err:                     "#BA1A1A",
		onErr:                   "#FFFFFF",
		surface:                 "#FFF9FA",
		onSurface:               "#24171B",
		onSurfaceVariant:        "#574248",
		outline:                 "#8A7278",
		outlineVariant:          "#E2C6CC",
		surfaceBright:           "#FFFFFF",
		surfaceContainerLowest:  "#FFFCFD",
		surfaceContainerLow:     "#FFF9FA",
		surfaceContainer:        "#FCECEF",
		surfaceContainerHigh:    "#F7E2E7",
		surfaceContainerHighest: "#F1D8DE",
	},
	lightMedium: schemeSpec{
		primary:                 "#A31B4F",
		onPrimary:               "#FFFFFF",
		err:                     "#740006",
		onErr:                   "#FFFFFF",
		surface:                 "#FFF9FA",
		onSurface:               "#170F11",
		onSurfaceVariant:        "#403336",
		outline:                 "#5D4F52",
		outlineVariant:          "#79696D",
		surfaceBright:           "#FFFFFF",
		surfaceContainerLowest:  "#FFFCFD",
		surfaceContainerLow:     "#FFF9FA",
		surfaceContainer:        "#F7E2E7",
		surfaceContainerHigh:    "#ECD4DA",
		surfaceContainerHighest: "#E0C5CC",
	},
	lightHigh: schemeSpec{
		primary:                 "#4F182E",
		onPrimary:               "#FFFFFF",
		err:                     "#600004",
		onErr:                   "#FFFFFF",
		surface:                 "#FFF9FA",
		onSurface:               "#000000",
		onSurfaceVariant:        "#000000",
		outline:                 "#35292C",
		outlineVariant:          "#544649",
		surfaceBright:           "#FFF9FA",
		surfaceContainerLowest:  "#FFFFFF",
		surfaceContainerLow:     "#FDF0F3",
		surfaceContainer:        "#EFDFE1",
		surfaceContainerHigh:    "#E0D1D3",
		surfaceContainerHighest: "#D2C3C5",
	},
	dark: schemeSpec{
		primary:                 "#FFB0C8",
		onPrimary:               "#541D32",
		err:                     "#FFB4AB",
		onErr:                   "#690005",
		surface:                 "#191113",
		onSurface:               "#EFDFE1",
		onSurfaceVariant:        "#D5C2C6",
		outline:                 "#9E8C90",
		outlineVariant:          "#514347",
		surfaceBright:           "#413739",
		surfaceContainerLowest:  "#140C0E",
		surfaceContainerLow:     "#22191C",
		surfaceContainer:        "#261D20",
		surfaceContainerHigh:    "#31282A",
		surfaceContainerHighest: "#3C3235",
	},
	darkMedium: schemeSpec{
		primary:                 "#FFD0DC",
		onPrimary:               "#471227",
		err:                     "#FFD2CC",
		onErr:                   "#540003",
		surface:                 "#191113",
		onSurface:               "#FFFFFF",
		onSurfaceVariant:        "#ECD7DB",
		outline:                 "#C0ADB1",
		outlineVariant:          "#9D8C90",
		surfaceBright:           "#4C4244",
		surfaceContainerLowest:  "#0C0607",
		surfaceContainerLow:     "#241B1E",
		surfaceContainer:        "#2F2628",
		surfaceContainerHigh:    "#3A3032",
		surfaceContainerHighest: "#453B3D",
	},
	darkHigh: schemeSpec{
		primary:                 "#FFEBEF",
		onPrimary:               "#000000",
		err:                     "#FFECE9",
		onErr:                   "#000000",
		surface:                 "#191113",
		onSurface:               "#FFFFFF",
		onSurfaceVariant:        "#FFFFFF",
		outline:                 "#FFEBEF",
		outlineVariant:          "#D1BEC2",
		surfaceBright:           "#584D50",
		surfaceContainerLowest:  "#000000",
		surfaceContainerLow:     "#261D20",
		surfaceContainer:        "#372E30",
		surfaceContainerHigh:    "#43393B",
		surfaceContainerHighest: "#4F4446",
	},
}
