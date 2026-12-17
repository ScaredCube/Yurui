//go:build js && wasm

package demofonts

// DisplayFamily targets the preloaded Outfit Variable and Noto Sans SC Variable web fonts.
const DisplayFamily = "Outfit Variable, Outfit, Noto Sans SC Variable, Noto Sans SC, PingFang SC, Microsoft YaHei, system-ui"

// Register is a no-op under js/wasm because fonts are loaded via CSS in embed.html.
func Register() error {
	return nil
}
