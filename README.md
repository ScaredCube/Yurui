# Yurui

Warm & Quiet opaque native UI component library built on [MyGo](https://github.com/egoist/mygo).

## Requirements

- **Go**: `1.27.3+` (required by `github.com/egoist/mygo v0.11.1`)
- **MyGo**: `github.com/egoist/mygo v0.11.1` (`CGO_ENABLED=0`)

## Installation

```sh
go get github.com/ScaredCube/Yurui@v0.3.0
```

## Minimal Example

```go
package main

import (
	"log"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	query := ""
	mygo.App.WhenReady(func() {
		tok := theme.Dark(theme.PresetLavender)
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Yurui",
			Width:  480,
			Height: 320,
			Content: ui.View(func(c *ui.Context) {
				theme.Apply(c, tok)
				ui.Column(c).Fill().Center().Padding(24).Gap(12).Background(tok.BgCanvas).Children(func() {
					yui.Input(c, &query).Icon(yui.IconSearch()).Placeholder("Search...").Width(240)
					yui.PrimaryButton(c, "Continue").TrailingIcon(yui.IconChevronRight())
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Preview

```sh
go run ./cmd/lab
go run ./cmd/postman
```

## License

[MIT](LICENSE). Embedded Lucide SVG icons in `yui/icons/` are licensed under the [ISC License](yui/icons/LICENSE).
