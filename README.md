# Yurui

A quiet, lightweight native UI component library built on [MyGo](https://github.com/egoist/mygo).

**[Website](https://yurui.scc.moe)** · **[Documentation](https://yurui.scc.moe/docs)** · **[Components](https://yurui.scc.moe/components)** · **[Playground](https://yurui.scc.moe/playground)** · **[中文文档](https://yurui.scc.moe/zh/docs)**

Yurui (*Yuru-ui*, inspired by *Yuru* from *Laid-Back Camp*) aims to make building clean, cohesive, and fluid native desktop applications in Go straightforward—whether you are crafting an app by hand or building personal tools with AI coding agents.

## Highlights

- **Quiet, uncluttered visual language**: Clean solid surface hierarchy with subtle frosted accents reserved for select overlays such as popovers and notifications.
- **Fluid native motion**: Built-in spring transitions across buttons, switches, tabs, sidebars, drawers, and dialogs so native interfaces feel responsive and natural.
- **Ready-to-use themes**: Three hand-tuned palettes (`Lavender`, `Sakura`, and `Monochrome Ink`) with Light/Dark modes, three contrast tiers, and custom font support.
- **Built for AI-assisted workflows**: Consistent Go APIs, complete component coverage, and LLM-friendly documentation ([`llms.txt`](https://yurui.scc.moe/llms.txt)).

## Documentation & Components

- **Guides & Quick Start**: [yurui.scc.moe/docs](https://yurui.scc.moe/docs) ([中文指南](https://yurui.scc.moe/zh/docs))
- **Interactive Components**: [yurui.scc.moe/components](https://yurui.scc.moe/components) — live previews, Go snippets, and API quick references for all 41 component stories
- **Live Playground**: [yurui.scc.moe/playground](https://yurui.scc.moe/playground) — full 14-page showcase
- **Real-World Desktop App**: [YuruiBili](https://github.com/ScaredCube/YuruiBili) — a cross-platform Bilibili video downloader built with Yurui; grab a prebuilt binary from [Releases](https://github.com/ScaredCube/YuruiBili/releases) to experience Yurui's native look and motion firsthand, or read the [Showcase guide](https://yurui.scc.moe/docs/showcase)

## Requirements

- **Go**: `1.27.3+`
- **MyGo**: `github.com/egoist/mygo v1.0.0-beta.15`

## Installation

```sh
go get github.com/ScaredCube/Yurui
```

## Minimal Example

```go
package main

import (
	"log"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func main() {
	query := ui.NewSignal("")
	mygo.App.WhenReady(func() {
		tok := theme.Dark(theme.PresetLavender)
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Yurui",
			Width:  480,
			Height: 320,
			Content: ui.View(func() {
				theme.Apply(tok)
				ui.Column().
					Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.Padding(24),
						s.Gap(12),
						s.Background(func() s.Color { return theme.Current().BgCanvas }),
					).
					Children(func() {
						yui.Input(query).Icon(yui.IconSearch()).Placeholder("Search...").Width(240)
						yui.PrimaryButton("Continue").TrailingIcon(yui.IconChevronRight())
					})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Sample Apps & Verification

```sh
go run ./cmd/lab
go run ./cmd/postman
go test -v ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.15 vet ./yui
```

## License

[MIT](LICENSE). Embedded Lucide SVG icons in `yui/icons/` are licensed under the [ISC License](yui/icons/LICENSE). The bundled Outfit font in `internal/demofonts/` is licensed under the [SIL Open Font License 1.1](internal/demofonts/LICENSE).
