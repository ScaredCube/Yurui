package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type labTreeNode struct {
	id       string
	name     string
	path     []string
	isDir    bool
	badge    string
	children []labTreeNode
}

var labSampleTree = []labTreeNode{
	{
		id: "yurui", name: "Yurui", path: []string{"Yurui"}, isDir: true,
		children: []labTreeNode{
			{
				id: "yui", name: "yui", path: []string{"Yurui", "yui"}, isDir: true,
				children: []labTreeNode{
					{id: "button.go", name: "button.go", path: []string{"Yurui", "yui", "button.go"}},
					{id: "input.go", name: "input.go", path: []string{"Yurui", "yui", "input.go"}},
					{id: "tree.go", name: "tree.go", path: []string{"Yurui", "yui", "tree.go"}, badge: "NEW"},
					{id: "tag.go", name: "tag.go", path: []string{"Yurui", "yui", "tag.go"}, badge: "NEW"},
					{id: "rating.go", name: "rating.go", path: []string{"Yurui", "yui", "rating.go"}, badge: "NEW"},
					{id: "popconfirm.go", name: "popconfirm.go", path: []string{"Yurui", "yui", "popconfirm.go"}, badge: "NEW"},
					{id: "combobox.go", name: "combobox.go", path: []string{"Yurui", "yui", "combobox.go"}, badge: "NEW"},
					{id: "breadcrumb.go", name: "breadcrumb.go", path: []string{"Yurui", "yui", "breadcrumb.go"}, badge: "NEW"},
				},
			},
			{
				id: "cmd", name: "cmd", path: []string{"Yurui", "cmd"}, isDir: true,
				children: []labTreeNode{
					{id: "lab", name: "lab", path: []string{"Yurui", "cmd", "lab"}, isDir: true, children: []labTreeNode{
						{id: "main.go", name: "main.go", path: []string{"Yurui", "cmd", "lab", "main.go"}},
						{id: "view.go", name: "view.go", path: []string{"Yurui", "cmd", "lab", "view.go"}},
					}},
					{id: "webdemo", name: "webdemo", path: []string{"Yurui", "cmd", "webdemo"}, isDir: true, children: []labTreeNode{
						{id: "app.go", name: "app.go", path: []string{"Yurui", "cmd", "webdemo", "app.go"}},
					}},
				},
			},
			{id: "go.mod", name: "go.mod", path: []string{"Yurui", "go.mod"}},
			{id: "README.md", name: "README.md", path: []string{"Yurui", "README.md"}},
		},
	},
}

func findLabTreeNode(nodes []labTreeNode, id string) (labTreeNode, bool) {
	for _, n := range nodes {
		if n.id == id {
			return n, true
		}
		if len(n.children) > 0 {
			if found, ok := findLabTreeNode(n.children, id); ok {
				return found, true
			}
		}
	}
	return labTreeNode{}, false
}

func (a *labApp) renderTreePage() {
	pathMemo := ui.NewMemoFunc(func() []string {
		if n, ok := findLabTreeNode(labSampleTree, a.treeSelected.Get()); ok {
			return n.path
		}
		return []string{"Yurui"}
	}, slices.Equal)

	a.labSection("Breadcrumb", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			yui.Breadcrumb(pathMemo, func(idx int) {
				p := pathMemo.Peek()
				if idx >= 0 && idx < len(p) {
					name := p[idx]
					a.treeSelected.Set(name)
					if name == "Yurui" {
						a.treeSelected.Set("yurui")
					}
					yui.ShowToast("Breadcrumb", "Navigated to "+name, yui.ToneNeutral)
				}
			}).HomeIcon(yui.IconFolder()).MaxItems(4)
		})
	})

	a.labSection("TreeView", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			var tv *yui.TreeViewEl[labTreeNode, string]
			ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
				yui.Switch(a.treeShowLines, "Indent guide lines").Size(yui.SizeSM)
				yui.Button("Expand All").Size(yui.SizeSM).OnClick(func() {
					if tv != nil {
						tv.ExpandAll()
					}
				})
				yui.Button("Collapse All").Size(yui.SizeSM).OnClick(func() {
					if tv != nil {
						tv.CollapseAll()
					}
				})
			})

			tv = yui.TreeView(
				labSampleTree,
				func(n labTreeNode) string { return n.id },
				func(n labTreeNode) []labTreeNode { return n.children },
				func(n labTreeNode, r yui.TreeRow) {
					var trail []func()
					if n.badge != "" {
						trail = append(trail, func() {
							yui.Badge(n.badge).Tone(yui.ToneAccent).Size(yui.SizeSM)
						})
					}
					yui.TreeItemRow(func() *ui.SVG {
						if n.isDir {
							if r.Expanded() {
								return yui.IconFolderOpen()
							}
							return yui.IconFolder()
						}
						return yui.IconFile()
					}, n.name, trail...)
				},
			).
				Expanded(a.treeExpanded).
				Select(a.treeSelected).
				Label("Project files").
				RowLabel(func(n labTreeNode) string { return n.name }).
				OnActivate(func(n labTreeNode) {
					yui.ShowToast("Activated", n.name, yui.ToneAccent)
				}).
				Height(280).
				FillWidth()
			ui.Effect(func() {
				tv.ShowLines(a.treeShowLines.Get())
			})
		})
	})
}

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
				yui.CodeView(previewText, yui.LangHTTP).Title("response.http").Height(260)
			case 2:
				previewText := "// StreamJSON responds with formatted JSON.\nfunc handleEcho(w http.ResponseWriter, r *http.Request) {\n  if r.Method != \"POST\" {\n    return\n  }\n  w.WriteHeader(200)\n}"
				yui.CodeView(previewText, yui.LangCode).Title("handler.go").Height(260)
			default:
				yui.CodeView(a.codeJSON, yui.LangJSON).Title("response.json").Height(260)
			}
		})
	})
}
