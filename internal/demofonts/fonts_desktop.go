//go:build !js

package demofonts

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

// DisplayFamily selects Outfit for Latin display headings with CJK system fallbacks.
const DisplayFamily = "Outfit, Noto Sans SC, Microsoft YaHei, PingFang SC, system-ui"

//go:embed Outfit-Variable.ttf
var outfitVariableTTF []byte

var (
	regOnce sync.Once
	regErr  error
)

// Register embeds and registers Outfit with MyGo once for desktop apps.
func Register() error {
	regOnce.Do(func() {
		regErr = ui.RegisterFont(outfitVariableTTF, "Outfit")
	})
	return regErr
}
