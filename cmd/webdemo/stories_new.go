package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/yui"
)

type demoTreeNode struct {
	id       string
	name     string
	path     []string
	isDir    bool
	badge    string
	children []demoTreeNode
}

var webSampleTree = []demoTreeNode{
	{
		id: "yurui", name: "Yurui", path: []string{"Yurui"}, isDir: true,
		children: []demoTreeNode{
			{
				id: "yui", name: "yui", path: []string{"Yurui", "yui"}, isDir: true,
				children: []demoTreeNode{
					{id: "tree.go", name: "tree.go", path: []string{"Yurui", "yui", "tree.go"}, badge: "NEW"},
					{id: "tag.go", name: "tag.go", path: []string{"Yurui", "yui", "tag.go"}, badge: "NEW"},
					{id: "rating.go", name: "rating.go", path: []string{"Yurui", "yui", "rating.go"}, badge: "NEW"},
					{id: "popconfirm.go", name: "popconfirm.go", path: []string{"Yurui", "yui", "popconfirm.go"}, badge: "NEW"},
					{id: "combobox.go", name: "combobox.go", path: []string{"Yurui", "yui", "combobox.go"}, badge: "NEW"},
					{id: "breadcrumb.go", name: "breadcrumb.go", path: []string{"Yurui", "yui", "breadcrumb.go"}, badge: "NEW"},
					{id: "numberinput.go", name: "numberinput.go", path: []string{"Yurui", "yui", "numberinput.go"}, badge: "NEW"},
					{id: "toggle.go", name: "toggle.go", path: []string{"Yurui", "yui", "toggle.go"}, badge: "NEW"},
				},
			},
			{
				id: "cmd", name: "cmd", path: []string{"Yurui", "cmd"}, isDir: true,
				children: []demoTreeNode{
					{id: "lab", name: "lab", path: []string{"Yurui", "cmd", "lab"}, isDir: true, children: []demoTreeNode{
						{id: "main.go", name: "main.go", path: []string{"Yurui", "cmd", "lab", "main.go"}},
					}},
					{id: "webdemo", name: "webdemo", path: []string{"Yurui", "cmd", "webdemo"}, isDir: true, children: []demoTreeNode{
						{id: "app.go", name: "app.go", path: []string{"Yurui", "cmd", "webdemo", "app.go"}},
					}},
				},
			},
			{id: "README.md", name: "README.md", path: []string{"Yurui", "README.md"}},
		},
	},
}

func findDemoTreeNode(nodes []demoTreeNode, id string) (demoTreeNode, bool) {
	for _, n := range nodes {
		if n.id == id {
			return n, true
		}
		if len(n.children) > 0 {
			if found, ok := findDemoTreeNode(n.children, id); ok {
				return found, true
			}
		}
	}
	return demoTreeNode{}, false
}

func (a *demoApp) storyToggle() {
	active := ui.NewSignal(true)
	bold := ui.NewSignal(true)
	italic := ui.NewSignal(false)
	underline := ui.NewSignal(false)
	grid := ui.NewSignal(false)

	a.sectionBlock("Button.Active & Standalone ToggleButton", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.Button(func() string {
				if active.Get() {
					return "Pinned"
				}
				return "Pin View"
			}).Icon(func() *ui.SVG {
				if active.Get() {
					return yui.IconStarFilled()
				}
				return yui.IconStar()
			}).Active(active).OnClick(func() { active.Set(!active.Peek()) })

			yui.ToggleButton(bold, "Bold")
			yui.ToggleButton(grid, "").Icon(yui.IconLayoutGrid()).Label("Grid view")
			yui.GhostButton("Ghost Active").Active(active).OnClick(func() { active.Set(!active.Peek()) })
		})
	})

	a.sectionBlock("ToggleGroup", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(14)).Children(func() {
			yui.ToggleGroup(func() {
				yui.ToggleButton(bold, "B").Label("Bold")
				yui.ToggleButton(italic, "I").Label("Italic")
				yui.ToggleButton(underline, "U").Label("Underline")
			}).Label("Formatting")

			yui.ToggleGroup(func() {
				yui.ToggleButton(bold, "List").Icon(yui.IconMenu())
				yui.ToggleButton(grid, "Grid").Icon(yui.IconLayoutGrid())
			}).Label("Layout").Size(yui.SizeSM)
		})
	})
}

func (a *demoApp) storySearchNumber() {
	query := ui.NewSignal("yurui")
	busy := ui.NewSignal(false)
	port := ui.NewSignal(8080.0)
	retries := ui.NewSignal(3.0)
	scale := ui.NewSignal(1.5)

	a.sectionBlock("SearchInput", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.End), s.Gap(16)).Children(func() {
			yui.Field("Search (Esc to clear)", "", false, func() {
				yui.SearchInput(query).Loading(busy).Shortcut("Ctrl+K").Label("Search docs").Width(280)
			})
			ui.Row().Style(s.Height(32), s.Align(s.Center)).Children(func() {
				yui.Switch(busy, "Loading").Size(yui.SizeSM)
			})
		})
	})

	a.sectionBlock("NumberInput", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Field("Port", "", false, func() {
				yui.NumberInput(port, 1, 65535, 1).Label("Port").Width(150)
			})
			yui.Field("Retries (Stepper)", "", false, func() {
				yui.NumberInput(retries, 0, 10, 1).Stepper().Label("Retries").Width(150)
			})
			yui.Field("Scale", "", false, func() {
				yui.NumberInput(scale, 0.5, 4.0, 0.5).Suffix("x").Label("Scale").Width(150)
			})
		})
	})
}

func (a *demoApp) storyRating() {
	score := ui.NewSignal(4)
	half := ui.NewSignal(3.5)

	a.sectionBlock("Integer & Half-Star Rating", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(32)).Children(func() {
			yui.Field("Rating", "", false, func() {
				yui.Rating(score, 5).ShowValue(true).Label("Integer Rating")
			})
			yui.Field("HalfRating", "", false, func() {
				yui.HalfRating(half, 5).ShowValue(true).Size(yui.SizeLG).Label("Half Rating")
			})
			yui.Field("Read-only", "", false, func() {
				yui.Rating(score, 5).ReadOnly(true).Size(yui.SizeSM).Label("Read-only Rating")
			})
		})
	})
}

func (a *demoApp) storyTags() {
	toggleTags := []string{"Go", "MyGo", "Yurui", "GPU", "Spring", "Opaque", "WASM"}
	selected := ui.NewSignal(true)
	displayTags := ui.NewSignalFunc([]string{"Go", "MyGo", "Yurui", "GPU", "Spring", "Opaque", "WASM"}, nil)
	inputTags := ui.NewSignalFunc([]string{"design-system", "v0.5"}, nil)

	a.sectionBlock("Tag & TagGroup", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				yui.Tag("Design").Icon(yui.IconTag()).Tone(yui.ToneAccent)
				yui.Tag("Toggle").Selected(selected).OnClick(func() { selected.Set(!selected.Peek()) })
				yui.Tag("Success").Tone(yui.ToneSuccess).Pill()
				yui.Tag("Outline").Tone(yui.ToneWarning).Variant(yui.BadgeOutline)
				yui.Tag("Closable").Tone(yui.ToneDanger).OnClose(func() {
					yui.ShowToast("Tag", "Removed chip.", yui.ToneNeutral)
				})
			})
			yui.TagGroup(displayTags).
				Bordered(true).
				MaxVisible(5).
				Tone(yui.ToneAccent).
				EmptyText("No tags selected.").
				OnRemove(func(tag string) {
					cur := displayTags.Peek()
					if i := slices.Index(cur, tag); i >= 0 {
						displayTags.Set(append(slices.Clone(cur[:i]), cur[i+1:]...))
					}
				})
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(6)).Children(func() {
				for _, t := range toggleTags {
					name := t
					yui.Tag(name).
						Size(yui.SizeSM).
						Variant(yui.BadgeOutline).
						Selected(func() bool {
							return slices.Contains(displayTags.Get(), name)
						}).
						OnClick(func() {
							cur := displayTags.Peek()
							if i := slices.Index(cur, name); i >= 0 {
								displayTags.Set(append(slices.Clone(cur[:i]), cur[i+1:]...))
							} else {
								displayTags.Set(append(slices.Clone(cur), name))
							}
						})
				}
			})
		})
	})

	a.sectionBlock("TagInput", func() {
		yui.Field("Enter, comma, paste, or Backspace", "", false, func() {
			yui.TagInput(inputTags).
				Suggestions([]string{"design-system", "v0.5", "desktop", "gpu", "wasm", "motion", "theme", "a11y"}).
				Tone(yui.ToneAccent).
				Label("Tags").
				Width(440)
		})
	})
}

func (a *demoApp) storyCombobox() {
	preset := ui.NewSignal("Lavender")
	backend := ui.NewSignal("WebGL 2")
	timezones := []string{
		"UTC", "America/New_York", "America/Chicago", "America/Denver",
		"America/Los_Angeles", "America/Toronto", "America/Sao_Paulo",
		"Europe/London", "Europe/Paris", "Europe/Berlin", "Europe/Amsterdam",
		"Europe/Zurich", "Europe/Stockholm", "Asia/Dubai", "Asia/Kolkata",
		"Asia/Bangkok", "Asia/Singapore", "Asia/Shanghai", "Asia/Tokyo",
		"Asia/Seoul", "Australia/Sydney", "Pacific/Auckland",
	}

	a.sectionBlock("Combobox", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Field("Searchable Select", "", false, func() {
				yui.Combobox(preset, []string{"Lavender", "Sakura", "Monochrome Ink", "Solar", "Ocean", "Forest"}).
					Placeholder("Search preset...").
					Label("Preset").
					Width(220)
			})
			yui.Field("Allow Custom", "", false, func() {
				yui.Combobox(backend, []string{"WebGL 2", "Direct3D 11", "Metal", "Vulkan", "OpenGL"}).
					AllowCustom(true).
					Placeholder("Backend...").
					Label("Backend").
					Width(220)
			})
			yui.Field("Scrollable (22 items)", "", false, func() {
				yui.Combobox(a.comboTZ, timezones).
					Placeholder("Search timezone...").
					Label("Timezone").
					Width(240)
			})
		})
	})
}

func (a *demoApp) storyPopconfirm() {
	pop1 := ui.NewSignal(false)
	pop2 := ui.NewSignal(false)
	dlgOpen := ui.NewSignal(false)

	a.sectionBlock("Popconfirm & ConfirmDialog", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12)).Children(func() {
			del := yui.DangerButton("Delete Item").Icon(yui.IconTrash()).OnClick(func() { pop1.Set(true) })
			yui.Popconfirm(del.Element(), pop1, "Delete this item?").
				Description("This action cannot be undone.").
				ConfirmText("Delete").
				OnConfirm(func() { yui.ShowToast("Deleted", "Item removed.", yui.ToneDanger) })

			pub := yui.Button("Publish").OnClick(func() { pop2.Set(true) })
			yui.Popconfirm(pub.Element(), pop2, "Publish release?").
				Tone(yui.ToneAccent).
				Icon(yui.IconInfo()).
				ConfirmText("Publish").
				OnConfirm(func() { yui.ShowToast("Published", "Release is live.", yui.ToneSuccess) })

			yui.Button("Open ConfirmDialog").OnClick(func() { dlgOpen.Set(true) })
			yui.ConfirmDialog(dlgOpen, "Reset Workspace", "All temporary layouts will be cleared.", func() {
				yui.ShowToast("Reset", "Workspace reset.", yui.ToneWarning)
			}).ConfirmText("Reset")
		})
	})
}

func (a *demoApp) storyTreeBreadcrumb() {
	expanded := ui.NewSet("yurui", "yui", "cmd")
	selected := ui.NewSignal("tree.go")
	showLines := ui.NewSignal(true)

	pathMemo := ui.NewMemoFunc(func() []string {
		if n, ok := findDemoTreeNode(webSampleTree, selected.Get()); ok {
			return n.path
		}
		return []string{"Yurui"}
	}, slices.Equal)

	a.sectionBlock("Breadcrumb", func() {
		yui.Breadcrumb(pathMemo, func(idx int) {
			p := pathMemo.Peek()
			if idx >= 0 && idx < len(p) {
				target := p[idx]
				if target == "Yurui" {
					target = "yurui"
				}
				selected.Set(target)
			}
		}).HomeIcon(yui.IconFolder()).MaxItems(4)
	})

	a.sectionBlock("TreeView", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			var tv *yui.TreeViewEl[demoTreeNode, string]
			ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
				yui.Switch(showLines, "Indent guide lines").Size(yui.SizeSM)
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
				webSampleTree,
				func(n demoTreeNode) string { return n.id },
				func(n demoTreeNode) []demoTreeNode { return n.children },
				func(n demoTreeNode, r yui.TreeRow) {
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
				Expanded(expanded).
				Select(selected).
				Label("Repository files").
				RowLabel(func(n demoTreeNode) string { return n.name }).
				Height(260).
				FillWidth()
			ui.Effect(func() {
				tv.ShowLines(showLines.Get())
			})
		})
	})
}
