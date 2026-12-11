package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderWorkbench(c *ui.Context, tok theme.Tokens) {
	// 1. Code Editor & Syntax Highlighting
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "CodeEditor & CodeView", "Rune-accurate syntax highlighting, auto-closing {} [] () \"\", Enter auto-indent, Tab/Shift+Tab, JSON Format & Copy")

		yui.CodeEditor(c, &a.codeJSON, yui.LangJSON).
			Title("request.json").
			Height(210)

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(tok.Space.SM).Children(func() {
			ui.Text(c, "Read-only CodeView language modes:").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
			yui.Tabs(c, &a.codePreviewLang, "JSON", "HTTP", "Go").Size(yui.SizeSM)
		})

		var previewText, previewTitle string
		var previewLang yui.CodeLang
		switch a.codePreviewLang {
		case 1:
			previewLang = yui.LangHTTP
			previewTitle = "response.http"
			previewText = "HTTP/1.1 200 OK\nContent-Type: application/json; charset=utf-8\nCache-Control: no-store\nX-Trace-Id: 8f31c0a2\n\n{\n  \"ok\": true,\n  \"latencyMs\": 18\n}"
		case 2:
			previewLang = yui.LangCode
			previewTitle = "handler.go"
			previewText = "// StreamJSON responds with formatted JSON.\nfunc handleEcho(w http.ResponseWriter, r *http.Request) {\n  if r.Method != \"POST\" {\n    return\n  }\n  w.WriteHeader(200)\n}"
		default:
			previewLang = yui.LangJSON
			previewTitle = "response.json"
			previewText = a.codeJSON
		}
		yui.CodeView(c, previewText, previewLang).
			Title(previewTitle).
			Height(148)
	})

	// 2. Badges, IconButtons, Kbd & Colored Method Bar
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Badges, IconButtons, Kbd & Method Bar", "Compact rounded badges, square icon buttons, keycaps, and semantic colored Dropdown/Input")

		ui.Row(c).Gap(tok.Space.SM).Wrap().AlignItems(ui.Center).Children(func() {
			yui.Badge(c, "GET").Tone(yui.ToneSuccess).Size(yui.SizeSM).Mono()
			yui.Badge(c, "POST").Tone(yui.ToneWarning).Size(yui.SizeSM).Mono()
			yui.Badge(c, "PUT").Tone(yui.ToneAccent).Size(yui.SizeSM).Mono()
			yui.Badge(c, "DELETE").Tone(yui.ToneDanger).Size(yui.SizeSM).Mono()
			yui.Badge(c, "200 OK").Tone(yui.ToneSuccess).Variant(yui.BadgeOutline).Mono()
			yui.Badge(c, "404 Not Found").Tone(yui.ToneWarning).Variant(yui.BadgeOutline).Mono()
			yui.Badge(c, "500 Error").Tone(yui.ToneDanger).Variant(yui.BadgeSolid).Mono()
			yui.Badge(c, "18 ms").Tone(yui.ToneNeutral).Mono()
		})

		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Wrap().Gap(tok.Space.MD).Children(func() {
			ui.Row(c).Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
				if yui.IconButton(c, "Add row", yui.IconPlus()).Variant(yui.VariantSecondary).Clicked() {
					yui.ShowToast(c, "IconButton", "Clicked Add vector button.", yui.ToneAccent)
				}
				pinIcon := yui.IconStar()
				if a.pinActive {
					pinIcon = yui.IconStarFilled()
				}
				pin := yui.IconButton(c, "Pin panel", pinIcon).Active(a.pinActive)
				if pin.Clicked() {
					a.pinActive = !a.pinActive
				}
				yui.Tooltip(c, pin.Element(), "Toggle pinned state")
				yui.IconButton(c, "Run request", yui.IconPlay()).Variant(yui.VariantPrimary)
				yui.IconButton(c, "Copy payload", yui.IconCopy())
				yui.IconButton(c, "Delete item", yui.IconTrash())
				yui.IconButton(c, "Warning action", yui.IconAlert()).Variant(yui.VariantDanger)
			})

			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				yui.Kbd(c, "Ctrl+Enter")
				yui.Kbd(c, "Tab")
				yui.Kbd(c, "Shift+Tab")
				yui.Kbd(c, "Esc")
			})
		})

		yui.Divider(c)

		methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE"}
		methodColor := func(idx int) ui.Color {
			switch idx {
			case 0:
				return tok.Success
			case 1:
				return tok.Warning
			case 2, 3:
				return tok.Accent
			case 4:
				return tok.Danger
			default:
				return tok.TextPrimary
			}
		}

		ui.Row(c).FillWidth().Gap(tok.Space.SM).AlignItems(ui.Center).Children(func() {
			yui.Dropdown(c, &a.methodIdx, methods).
				Mono().
				OptionColor(methodColor).
				Width(112)
			urlField := yui.Input(c, &a.urlInput).
				Label("Request URL").
				Placeholder("https://...").
				Monospace().
				Grow(1)
			send := urlField.Submitted()
			if yui.PrimaryButton(c, "Send").Icon(yui.IconSend()).Clicked() {
				send = true
			}
			if send {
				yui.ShowToast(c, fmt.Sprintf("%s Request", methods[a.methodIdx]), a.urlInput, yui.ToneAccent)
			}
		})
	})

	// 3. Resizable Split & Right-Click ContextMenu
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Resizable Split & ContextMenu", "Drag the divider or press arrows/double-click to reset; right-click any endpoint row")

		splitFrame := ui.Box(c).
			FillWidth().
			Height(220).
			Radius(tok.Radius.Container).
			Background(tok.BgCanvas).
			Border(1, tok.BorderSubtle).
			Clip()

		splitFrame.Children(func() {
			yui.Split(c, &a.splitWidth,
				func() {
					ui.Column(c).Fill().Background(tok.BgSurface).Padding(8).Gap(6).Children(func() {
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).PaddingX(4).Shrink(0).Children(func() {
							ui.Text(c, "ENDPOINTS").FontSize(11).FontWeight(600).TextColor(tok.TextSecondary)
							if yui.IconButton(c, "Add endpoint", yui.IconPlus()).Size(yui.SizeSM).Clicked() {
								a.endpoints = append(a.endpoints, labEndpoint{
									id:     a.nextEpID,
									method: "GET",
									path:   fmt.Sprintf("/api/v1/item/%d", a.nextEpID),
								})
								a.nextEpID++
								a.selectedEp = len(a.endpoints) - 1
							}
						})
						if len(a.endpoints) == 0 {
							yui.EmptyState(c, "No Endpoints", "Restore defaults or click +.").Compact().Action(func() {
								if yui.Button(c, "Restore").Size(yui.SizeSM).Clicked() {
									a.endpoints = []labEndpoint{
										{id: a.nextEpID, method: "GET", path: "/api/users"},
										{id: a.nextEpID + 1, method: "POST", path: "/api/echo"},
										{id: a.nextEpID + 2, method: "DELETE", path: "/api/cache"},
									}
									a.nextEpID += 3
									a.selectedEp = 0
								}
							})
						} else {
							dupIdx, delIdx := -1, -1
							yui.Scroll(c).FillWidth().Grow(1).Children(func() {
								ui.Column(c).FillWidth().Gap(3).Children(func() {
									for i := range a.endpoints {
										idx := i
										ep := &a.endpoints[i]
										selected := idx == a.selectedEp

										row := ui.Row(c.Key(ep.id)).
											FillWidth().
											Height(32).
											Padding(0, 8, 0, 6).
											Gap(7).
											Radius(tok.Radius.Control).
											AlignItems(ui.Center).
											Cursor(ui.CursorPointer).
											Transition(motion.ListItemTransition())

										targetBg := ui.Transparent
										if selected {
											targetBg = tok.BgMuted
										} else if row.Hovered() {
											targetBg = tok.BgHover
										}
										rowBg := row.AnimateColor("bg", targetBg, motion.ColorFade)
										row.Background(rowBg)

										selTarget := float32(0)
										if selected {
											selTarget = 1
										}
										selP := row.AnimateTo("sel", selTarget, motion.TabSlide)
										if selP < 0 {
											selP = 0
										}

										row.Children(func() {
											barH := 14 * selP
											ui.Box(c).
												Width(3).
												Height(barH).
												Radius(1.5).
												Shrink(0).
												Background(tok.Accent.Alpha(min(1, selP)))

											tone := yui.ToneAccent
											switch ep.method {
											case "GET":
												tone = yui.ToneSuccess
											case "POST":
												tone = yui.ToneWarning
											case "DELETE":
												tone = yui.ToneDanger
											}
											yui.Badge(c, ep.method).Tone(tone).Size(yui.SizeSM).Mono()
											ui.Text(c, ep.path).SingleLine().Font("monospace").FontSize(12).TextColor(tok.TextPrimary)
										})
										if row.Clicked() {
											a.selectedEp = idx
										}
										yui.ContextMenu(c, row, &ep.menuOpen, func(m *yui.MenuScope) {
											m.Section("Endpoint Actions")
											m.ItemIconShortcut(yui.IconCopy(), "Duplicate", "Ctrl+D", func() { dupIdx = idx })
											m.ItemIconShortcut(yui.IconCopy(), "Copy Path", "Ctrl+C", func() {
												c.WriteClipboard(ep.path)
												yui.ShowToast(c, "Path Copied", ep.path, yui.ToneNeutral)
											})
											m.DisabledItemIcon(yui.IconEdit(), "Edit Schema (Read-only)")
											m.Separator()
											m.DangerItemIcon(yui.IconTrash(), "Delete", func() { delIdx = idx })
										})
									}
								})
							})
							if dupIdx >= 0 && dupIdx < len(a.endpoints) {
								src := a.endpoints[dupIdx]
								a.endpoints = append(a.endpoints, labEndpoint{
									id:     a.nextEpID,
									method: src.method,
									path:   src.path + "/copy",
								})
								a.nextEpID++
								a.selectedEp = len(a.endpoints) - 1
							}
							if delIdx >= 0 && delIdx < len(a.endpoints) {
								a.endpoints = append(a.endpoints[:delIdx], a.endpoints[delIdx+1:]...)
								if a.selectedEp >= len(a.endpoints) {
									a.selectedEp = len(a.endpoints) - 1
								}
							}
						}
					})
				},
				func() {
					ui.Column(c).Fill().Padding(16).Justify(ui.Center).Children(func() {
						if a.selectedEp >= 0 && a.selectedEp < len(a.endpoints) {
							ep := a.endpoints[a.selectedEp]
							yui.EmptyState(c, fmt.Sprintf("%s %s", ep.method, ep.path), "Right-click the row on the left to test ContextMenu, or drag the divider between panes.").
								Compact().
								Icon(func() {
									yui.Badge(c, ep.method).Tone(yui.ToneAccent).Mono()
								})
						} else {
							yui.EmptyState(c, "No Endpoint Selected", "Select or create an endpoint on the left pane.").Compact()
						}
					})
				},
			).Limits(160, 360).Reset(220).Fill()
		})
	})

	// 4. Virtualized Table & EmptyState
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Virtualized Table & EmptyState", "Resizable header columns with keyboard/mouse row selection")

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
			{Title: "Size", Width: 84, Align: ui.End},
		}

		yui.Table(c, &a.tableState, cols, len(rows), func(row, col int) {
			r := rows[row]
			switch col {
			case 0:
				ui.Text(c, r.name).SingleLine().Font("monospace").FontSize(12).TextColor(tok.Accent)
			case 1:
				ui.Text(c, r.val).SingleLine().Font("monospace").FontSize(12).TextColor(tok.TextPrimary)
			default:
				ui.Text(c, r.bytes).SingleLine().Font("monospace").FontSize(12).TextColor(tok.TextSecondary)
			}
		}).Height(192)
	})

	// 5. Editable Card-Row Table (Postman Params / Headers)
	yui.Card(c).FillWidth().Children(func() {
		yui.CardHeader(c, "Editable Card-Row Table (EditTable)", "Checkable rounded cards with unified resizable column dividers and inline inputs")

		paramCols := []yui.EditColumn{
			{Title: "Key", Width: 170, MinWidth: 100},
			{Title: "Value", Width: 210, MinWidth: 120},
			{Title: "Description", Grow: 1, MinWidth: 120},
		}

		yui.EditTable(c, paramCols, len(a.params),
			func(row int) yui.EditRowMeta {
				idx := row
				return yui.EditRowMeta{
					Key:     a.params[idx].id,
					Enabled: &a.params[idx].enabled,
					OnDelete: func() {
						a.params = append(a.params[:idx], a.params[idx+1:]...)
					},
				}
			},
			func(row, col int) {
				p := &a.params[row]
				switch col {
				case 0:
					yui.InlineInput(c, &p.key).
						Label("Parameter key").
						Placeholder("Key").
						Monospace()
				case 1:
					yui.InlineInput(c, &p.val).
						Label("Parameter value").
						Placeholder("Value").
						Monospace()
				default:
					yui.InlineInput(c, &p.desc).
						Label("Parameter description").
						Placeholder("Description")
				}
			},
		).AddAction("+ Add Parameter", func() {
			a.params = append(a.params, labParam{
				id:      a.nextParamID,
				enabled: true,
			})
			a.nextParamID++
		})
	})
}
