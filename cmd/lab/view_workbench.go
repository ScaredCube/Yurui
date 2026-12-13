package main

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderWorkbench() {
	// 1. Code Editor & Syntax Highlighting
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("CodeEditor & CodeView", "Rune-accurate syntax highlighting, auto-closing {} [] () \"\", Enter auto-indent, Tab/Shift+Tab, JSON Format & Copy")

		yui.CodeEditor(a.codeJSON, yui.LangJSON).
			Title("request.json").
			Height(210)

		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			ui.Text("Read-only CodeView language modes:").Style(
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}),
			)
			yui.Tabs(a.codePreviewLang, "JSON", "HTTP", "Go").Size(yui.SizeSM)
		})

		ui.DynamicOn(a.codePreviewLang.Get, func(langIdx int) {
			switch langIdx {
			case 1:
				previewText := "HTTP/1.1 200 OK\nContent-Type: application/json; charset=utf-8\nCache-Control: no-store\nX-Trace-Id: 8f31c0a2\n\n{\n  \"ok\": true,\n  \"latencyMs\": 18\n}"
				yui.CodeView(previewText, yui.LangHTTP).Title("response.http").Height(148)
			case 2:
				previewText := "// StreamJSON responds with formatted JSON.\nfunc handleEcho(w http.ResponseWriter, r *http.Request) {\n  if r.Method != \"POST\" {\n    return\n  }\n  w.WriteHeader(200)\n}"
				yui.CodeView(previewText, yui.LangCode).Title("handler.go").Height(148)
			default:
				yui.CodeView(a.codeJSON, yui.LangJSON).Title("response.json").Height(148)
			}
		})
	})

	// 2. Badges, IconButtons, Kbd & Colored Method Bar
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Badges, IconButtons, Kbd & Method Bar", "Compact rounded badges, square icon buttons, keycaps, and semantic colored Dropdown/Input")

		ui.Row().Style(
			s.Wrap(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			yui.Badge("GET").Tone(yui.ToneSuccess).Size(yui.SizeSM).Mono()
			yui.Badge("POST").Tone(yui.ToneWarning).Size(yui.SizeSM).Mono()
			yui.Badge("PUT").Tone(yui.ToneAccent).Size(yui.SizeSM).Mono()
			yui.Badge("DELETE").Tone(yui.ToneDanger).Size(yui.SizeSM).Mono()
			yui.Badge("200 OK").Tone(yui.ToneSuccess).Variant(yui.BadgeOutline).Mono()
			yui.Badge("404 Not Found").Tone(yui.ToneWarning).Variant(yui.BadgeOutline).Mono()
			yui.Badge("500 Error").Tone(yui.ToneDanger).Variant(yui.BadgeSolid).Mono()
			yui.Badge("18 ms").Tone(yui.ToneNeutral).Mono()
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			ui.Row().Style(
				s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				yui.IconButton("Add row", yui.IconPlus()).Variant(yui.VariantSecondary).OnClick(func() {
					yui.ShowToast("IconButton", "Clicked Add vector button.", yui.ToneAccent)
				})
				pin := yui.IconButton("Pin panel", func() *ui.SVG {
					if a.pinActive.Get() {
						return yui.IconStarFilled()
					}
					return yui.IconStar()
				}).Active(a.pinActive).OnClick(func() {
					a.pinActive.Set(!a.pinActive.Peek())
				})
				yui.Tooltip(pin.Element(), "Toggle pinned state")
				yui.IconButton("Run request", yui.IconPlay()).Variant(yui.VariantPrimary)
				yui.IconButton("Copy payload", yui.IconCopy())
				yui.IconButton("Delete item", yui.IconTrash())
				yui.IconButton("Warning action", yui.IconAlert()).Variant(yui.VariantDanger)
			})

			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				yui.Kbd("Ctrl+Enter")
				yui.Kbd("Tab")
				yui.Kbd("Shift+Tab")
				yui.Kbd("Esc")
			})
		})

		yui.Divider()

		methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE"}
		methodColor := func(idx int) s.Color {
			tok := theme.Current()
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

		sendRequest := func() {
			idx := a.methodIdx.Peek()
			m := "GET"
			if idx >= 0 && idx < len(methods) {
				m = methods[idx]
			}
			yui.ShowToast(fmt.Sprintf("%s Request", m), a.urlInput.Peek(), yui.ToneAccent)
		}

		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			yui.Dropdown(a.methodIdx, methods).
				Mono().
				OptionColor(methodColor).
				Width(112)
			yui.Input(a.urlInput).
				Label("Request URL").
				Placeholder("https://...").
				Monospace().
				Grow(1).
				OnSubmit(sendRequest)
			yui.PrimaryButton("Send").Icon(yui.IconSend()).OnClick(sendRequest)
		})
	})

	// 3. Resizable Split & Right-Click ContextMenu
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Resizable Split & ContextMenu", "Drag the divider or press arrows/double-click to reset; right-click any endpoint row")

		ui.Box().
			Style(
				s.Width(s.Fill),
				s.Height(220),
				s.Overflow(s.Clip),
				s.BorderWidth(1),
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(
						s.Radius(tok.Radius.Container),
						s.Background(tok.BgCanvas),
						s.BorderColor(tok.BorderSubtle),
					)
				}),
			).
			Children(func() {
				yui.Split(a.splitWidth,
					func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Padding(8),
							s.Gap(6),
							s.Dynamic(func() s.Attr { return s.Background(theme.Current().BgSurface) }),
						).Children(func() {
							ui.Row().Style(
								s.Width(s.Fill),
								s.Justify(s.SpaceBetween),
								s.Align(s.Center),
								s.PaddingX(4),
								s.NoShrink(true),
							).Children(func() {
								ui.Text("ENDPOINTS").Style(
									s.FontSize(11),
									s.FontWeight(s.Semibold),
									s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextSecondary) }),
								)
								yui.IconButton("Add endpoint", yui.IconPlus()).Size(yui.SizeSM).OnClick(func() {
									ep := labEndpoint{
										id:     a.nextEpID,
										method: "GET",
										path:   fmt.Sprintf("/api/v1/item/%d", a.nextEpID),
									}
									a.nextEpID++
									list := append(slices.Clone(a.endpoints.Peek()), ep)
									a.endpoints.Set(list)
									a.selectedEpID.Set(ep.id)
								})
							})

							ui.Show(func() bool { return len(a.endpoints.Get()) == 0 }, func() {
								yui.EmptyState("No Endpoints", "Restore defaults or click +.").Compact().Action(func() {
									yui.Button("Restore").Size(yui.SizeSM).OnClick(func() {
										restored := []labEndpoint{
											{id: a.nextEpID, method: "GET", path: "/api/users"},
											{id: a.nextEpID + 1, method: "POST", path: "/api/echo"},
											{id: a.nextEpID + 2, method: "DELETE", path: "/api/cache"},
										}
										a.nextEpID += 3
										a.endpoints.Set(restored)
										a.selectedEpID.Set(restored[0].id)
									})
								})
							}, func() {
								yui.Scroll().Style(s.Width(s.Fill), s.Grow(1)).Children(func() {
									ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
										ui.For(a.endpoints, func(ep labEndpoint) int { return ep.id }, func(ep labEndpoint) {
											isSel := ui.NewMemo(func() bool { return a.selectedEpID.Get() == ep.id })
											selP := ui.AnimateTo(func() float32 {
												if isSel.Get() {
													return 1
												}
												return 0
											}, motion.TabSlide)

											row := ui.Row().
												Style(
													s.Width(s.Fill),
													s.Height(32),
													s.Padding(0, 8, 0, 6),
													s.Gap(7),
													s.Align(s.Center),
													s.Cursor(s.CursorPointer),
													motion.ListItemTransition(),
													s.Dynamic(func() s.Attr {
														tok := theme.Current()
														rad := s.Radius(tok.Radius.Control)
														if isSel.Get() {
															return s.Of(rad, s.Background(tok.BgMuted))
														}
														return s.Of(rad, s.Background(s.Transparent), s.Hover(s.Background(tok.BgHover)))
													}),
												).
												OnClick(func() { a.selectedEpID.Set(ep.id) }).
												Children(func() {
													ui.Box().Style(
														s.Width(3),
														s.Radius(1.5),
														s.NoShrink(true),
														s.Dynamic(func() s.Attr {
															tok := theme.Current()
															p := selP.Get()
															if p < 0 {
																p = 0
															}
															return s.Of(s.Height(14*p), s.Background(tok.Accent.Alpha(min(1, p))))
														}),
													)

													tone := yui.ToneAccent
													switch ep.method {
													case "GET":
														tone = yui.ToneSuccess
													case "POST":
														tone = yui.ToneWarning
													case "DELETE":
														tone = yui.ToneDanger
													}
													yui.Badge(ep.method).Tone(tone).Size(yui.SizeSM).Mono()
													ui.Text(ep.path).Style(
														s.SingleLine(true),
														s.Font("monospace"),
														s.FontSize(12),
														s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextPrimary) }),
													)
												})

											menuOpen := ui.NewSignal(false)
											yui.ContextMenu(row, menuOpen, func(m *yui.MenuScope) {
												m.Section("Endpoint Actions")
												m.ItemIconShortcut(yui.IconCopy(), "Duplicate", "Ctrl+D", func() {
													dup := labEndpoint{
														id:     a.nextEpID,
														method: ep.method,
														path:   ep.path + "/copy",
													}
													a.nextEpID++
													a.endpoints.Set(append(slices.Clone(a.endpoints.Peek()), dup))
													a.selectedEpID.Set(dup.id)
												})
												m.ItemIconShortcut(yui.IconCopy(), "Copy Path", "Ctrl+C", func() {
													if c := ui.Current(); c != nil {
														c.Clipboard().SetText(ep.path)
													}
													yui.ShowToast("Path Copied", ep.path, yui.ToneNeutral)
												})
												m.DisabledItemIcon(yui.IconEdit(), "Edit Schema (Read-only)")
												m.Separator()
												m.DangerItemIcon(yui.IconTrash(), "Delete", func() {
													list := a.endpoints.Peek()
													next := make([]labEndpoint, 0, len(list))
													for _, cur := range list {
														if cur.id != ep.id {
															next = append(next, cur)
														}
													}
													a.endpoints.Set(next)
													if a.selectedEpID.Peek() == ep.id {
														if len(next) > 0 {
															a.selectedEpID.Set(next[0].id)
														} else {
															a.selectedEpID.Set(0)
														}
													}
												})
											})
										})
									})
								})
							})
						})
					},
					func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Padding(16),
							s.Justify(s.Center),
						).Children(func() {
							ui.DynamicOn(func() int { return a.selectedEpID.Get() }, func(selID int) {
								var found *labEndpoint
								for _, ep := range a.endpoints.Peek() {
									if ep.id == selID {
										cp := ep
										found = &cp
										break
									}
								}
								if found != nil {
									ep := *found
									yui.EmptyState(fmt.Sprintf("%s %s", ep.method, ep.path), "Right-click the row on the left to test ContextMenu, or drag the divider between panes.").
										Compact().
										Icon(func() {
											yui.Badge(ep.method).Tone(yui.ToneAccent).Mono()
										})
								} else {
									yui.EmptyState("No Endpoint Selected", "Select or create an endpoint on the left pane.").Compact()
								}
							})
						})
					},
				).Limits(160, 360).Reset(220).Fill()
			})
	})

	// 4. Virtualized Table & EmptyState
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Virtualized Table & EmptyState", "Resizable header columns with keyboard/mouse row selection")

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
		}).Select(a.tableSel).Height(192)
	})

	// 5. Editable Card-Row Table (Postman Params / Headers)
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Editable Card-Row Table (EditTable)", "Checkable rounded cards with unified resizable column dividers and inline inputs")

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
