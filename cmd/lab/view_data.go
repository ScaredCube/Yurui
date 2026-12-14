package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderTablesPage() {
	a.labSection("Virtualized Table", func() {
		type headerRow struct {
			name, val, bytes string
		}
		rows := []headerRow{
			{"Content-Type", "application/json; charset=utf-8", "31 B"},
			{"Cache-Control", "no-store, max-age=0", "19 B"},
			{"X-RateLimit-Remaining", "98", "2 B"},
			{"X-Request-Id", "req_01hf8z9q2k4m", "16 B"},
			{"Vary", "Origin, Accept-Encoding", "23 B"},
		}
		cols := []ui.TableColumn{
			{Title: "Header", Width: 210},
			{Title: "Value", MinWidth: 260},
			{Title: "Size", Width: 84, Align: s.End},
		}

		yui.Table(rows, func(r headerRow) string { return r.name }, cols, func(r headerRow, col int) {
			switch col {
			case 0:
				ui.Text(r.name).Style(
					s.SingleLine(true),
					s.Font("monospace"),
					s.FontSize(12),
					s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().Accent) }),
				)
			case 1:
				ui.Text(r.val).Style(
					s.SingleLine(true),
					s.Font("monospace"),
					s.FontSize(12),
					s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextPrimary) }),
				)
			default:
				ui.Text(r.bytes).Style(
					s.SingleLine(true),
					s.Font("monospace"),
					s.FontSize(12),
					s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextSecondary) }),
				)
			}
		}).Select(a.tableSel).Height(200).FillWidth()
	})

	a.labSection("Editable Table", func() {
		paramCols := []yui.EditColumn{
			{Title: "Key", Width: 170, MinWidth: 100},
			{Title: "Value", Width: 210, MinWidth: 120},
			{Title: "Description", Grow: 1, MinWidth: 120},
		}

		yui.EditTable(a.params, func(p labParam) int { return p.id }, paramCols,
			func(p labParam) yui.EditRowMeta {
				return yui.EditRowMeta{
					Enabled: p.enabled,
					OnDelete: func() {
						cur := a.params.Peek()
						next := make([]labParam, 0, len(cur))
						for _, row := range cur {
							if row.id != p.id {
								next = append(next, row)
							}
						}
						a.params.Set(next)
					},
				}
			},
			func(p labParam, col int) {
				switch col {
				case 0:
					yui.InlineInput(p.key).
						Label("Parameter key").
						Placeholder("Key").
						Monospace()
				case 1:
					yui.InlineInput(p.val).
						Label("Parameter value").
						Placeholder("Value").
						Monospace()
				default:
					yui.InlineInput(p.desc).
						Label("Parameter description").
						Placeholder("Description")
				}
			},
		).AddAction("+ Add Parameter", func() {
			next := append(slices.Clone(a.params.Peek()), newLabParam(a.nextParamID, true, "", "", ""))
			a.nextParamID++
			a.params.Set(next)
		})
	})
}

func (a *labApp) renderEditorPage() {
	a.labSection("Code Editor", func() {
		yui.CodeEditor(a.codeJSON, yui.LangJSON).
			Title("request.json").
			Height(220)
	})

	a.labSection("Code View", func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			yui.Tabs(a.codePreviewLang, "JSON", "HTTP", "Go").Size(yui.SizeSM)
		})

		ui.DynamicOn(a.codePreviewLang.Get, func(langIdx int) {
			switch langIdx {
			case 1:
				previewText := "HTTP/1.1 200 OK\nContent-Type: application/json; charset=utf-8\nCache-Control: no-store\nX-Trace-Id: 8f31c0a2\n\n{\n  \"ok\": true,\n  \"latencyMs\": 18\n}"
				yui.CodeView(previewText, yui.LangHTTP).Title("response.http").Height(168)
			case 2:
				previewText := "// StreamJSON responds with formatted JSON.\nfunc handleEcho(w http.ResponseWriter, r *http.Request) {\n  if r.Method != \"POST\" {\n    return\n  }\n  w.WriteHeader(200)\n}"
				yui.CodeView(previewText, yui.LangCode).Title("handler.go").Height(168)
			default:
				yui.CodeView(a.codeJSON, yui.LangJSON).Title("response.json").Height(168)
			}
		})
	})
}
