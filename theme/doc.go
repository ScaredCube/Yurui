// Package theme defines the Warm & Quiet opaque design tokens and bridges
// them to github.com/egoist/mygo/ui.Theme.
//
// # Presets & Contrast
//
// Three curated color palettes are built in—[PresetLavender] (default),
// [PresetSakura], and [PresetInk]—each available in light and dark variants
// via [Light] and [Dark], or with explicit contrast tiers
// ([ContrastStandard], [ContrastMedium], [ContrastHigh]) via [Build].
//
// # Window-Scoped Reactive Theme
//
// Bind a [Tokens] value to the active window context using [Apply]:
//
//	theme.Apply(theme.Dark(theme.PresetLavender))
//
// Widgets read the theme reactively with [Signal] or [Current], and
// non-reactively inside Paint/event callbacks with [Peek]. Each window context
// stores its own isolated signal cleaned up automatically when the context is
// garbage-collected; call [Reset] to clear it manually.
//
// # Custom Typography
//
// Use [Tokens.WithFonts] with a [FontScale] to configure separate Body,
// Display, and Mono font families. Body is automatically bridged to
// [ui.Theme].Font when [Apply] runs, while [Tokens.DisplayFont] and
// [Tokens.MonoFont] resolve to the configured display/monospace families with
// graceful fallbacks.
package theme
