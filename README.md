# Yurui

Warm & Quiet opaque native UI component library built on [MyGo](https://github.com/egoist/mygo).

## Requirements

- **Go**: `1.27.3+`
- **MyGo**: `github.com/egoist/mygo v1.0.0-beta.13` (`CGO_ENABLED=0`)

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

## Preview & Verification

```sh
go run ./cmd/lab
go run ./cmd/postman
go build -trimpath -ldflags="-s -w -H windowsgui" -o bin/lab.exe ./cmd/lab
go build -trimpath -ldflags="-s -w -H windowsgui" -o bin/postman.exe ./cmd/postman
go test -v ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.13 vet ./yui
```

## License

[MIT](LICENSE). Embedded Lucide SVG icons in `yui/icons/` are licensed under the [ISC License](yui/icons/LICENSE). The bundled Outfit font in `internal/demofonts/` is licensed under the [SIL Open Font License 1.1](internal/demofonts/LICENSE).
