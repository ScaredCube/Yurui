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

func (a *labApp) renderSidebarPage() {
	ui.Watch(a.demoSidebarModeTab.Get, func(idx, _ int) {
		target := yui.SidebarMode(idx)
		if a.demoSidebarMode.Peek() != target {
			a.demoSidebarMode.Set(target)
		}
	})
	ui.Watch(a.demoSidebarMode.Get, func(m, _ yui.SidebarMode) {
		if a.demoSidebarModeTab.Peek() != int(m) {
			a.demoSidebarModeTab.Set(int(m))
		}
	})

	a.labSection("Collapsible Sidebar", func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Wrap(true),
			s.Gap(10),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				yui.SidebarToggle(a.demoSidebarMode, yui.SidebarExpanded, yui.SidebarCompact).Size(yui.SizeSM)
				yui.Tabs(a.demoSidebarModeTab, "Expanded", "Compact", "Collapsed").Size(yui.SizeSM)
			})
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
				yui.Tabs(a.demoSidebarSideTab, "Left", "Right").Size(yui.SizeSM)
				yui.Switch(a.demoSidebarResizable, "Resizable").Size(yui.SizeSM)
			})
		})

		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(300),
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
		).Children(func() {
			buildDemoSidebar := func(side yui.SidebarSide) {
				sb := yui.Sidebar(a.demoSidebarMode, a.demoSidebarSelected, func(sc *yui.SidebarScope) {
					sc.Header(func() {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Height(38),
							s.PaddingX(8),
							s.Align(s.Center),
							s.Overflow(s.Clip),
							s.Dynamic(func() s.Attr {
								return s.Of(
									s.BorderWidth(0, 0, 1, 0),
									s.BorderColor(theme.Current().BorderSubtle),
								)
							}),
						).Children(func() {
							ui.Box().Style(
								s.Width(40),
								s.Height(32),
								s.NoShrink(true),
								s.Align(s.Center),
								s.Justify(s.Center),
							).Children(func() {
								ui.Icon(yui.IconFolder()).Style(
									s.Width(16),
									s.Height(16),
									s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().Accent) }),
								)
							})
							ui.Text("Workspace").Style(
								s.SingleLine(true),
								s.FontWeight(600),
								s.Dynamic(func() s.Attr {
									tok := theme.Current()
									return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
								}),
							)
						})
					})

					sc.CollapsibleSection("WORKSPACE", a.demoSecMain, func() {
						sc.Item("overview", yui.IconLayoutGrid(), "Overview")
						sc.Item("inbox", yui.IconLayers(), "Inbox").Badge("4").BadgeTone(yui.ToneAccent)
						sc.Item("builds", yui.IconTerminal(), "Builds").Badge("2").BadgeTone(yui.ToneWarning)
					})

					sc.CollapsibleSection("TOOLS", a.demoSecTools, func() {
						sc.Item("sliders", yui.IconSliders(), "Parameters")
						sc.Item("schedule", yui.IconCalendar(), "Schedule")
						sc.Item("disabled", yui.IconInfo(), "Archived").Disabled(true)
					})
				}).
					ExpandedWidth(216).
					CompactWidth(56).
					Side(side).
					SnapCompactThreshold(110)

				if a.demoSidebarResizable.Peek() {
					sb.Resizable(a.demoSidebarWidth, 160, 290)
				}
			}

			buildMainPane := func() {
				ui.Column().Style(
					s.Grow(1),
					s.MinWidth(0),
					s.Height(s.Fill),
					s.Padding(20),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Gap(10),
				).Children(func() {
					yui.Badge(ui.NewMemo(func() string { return a.demoSidebarMode.Get().String() })).Tone(yui.ToneAccent)
					ui.Text(func() string {
						return fmt.Sprintf("Selected: %s · %.0f DIPs", a.demoSidebarSelected.Get(), a.demoSidebarWidth.Get())
					}).Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
				})
			}

			ui.DynamicOn(func() int {
				side := a.demoSidebarSideTab.Get()
				if a.demoSidebarResizable.Get() {
					return side + 10
				}
				return side
			}, func(key int) {
				sideIdx := key % 10
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
					if sideIdx == 1 {
						buildMainPane()
						buildDemoSidebar(yui.SidebarRight)
					} else {
						buildDemoSidebar(yui.SidebarLeft)
						buildMainPane()
					}
				})
			})
		})
	})

	a.labSection("AppShell, Toolbar & Inspector", func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(248),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(
					s.Radius(tok.Radius.Container),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).Children(func() {
			yui.AppShell(func(sh *yui.AppShellScope) {
				sh.Top(func() {
					yui.Toolbar().Compact().
						Leading(func() {
							yui.IconButton("Menu", yui.IconMenu()).
								Size(yui.SizeSM).
								Active(a.demoShellNavOpen).
								OnClick(func() {
									a.demoShellNavOpen.Set(!a.demoShellNavOpen.Peek())
								})
							yui.VDivider().Height(16)
							yui.Badge("Shell").Size(yui.SizeSM).Tone(yui.ToneAccent)
						}).
						Trailing(func() {
							yui.Button(func() string {
								if a.demoInspectorOpen.Get() {
									return "Hide Inspector"
								}
								return "Show Inspector"
							}).
								Icon(yui.IconPanelRight()).
								Size(yui.SizeSM).
								OnClick(func() {
									a.demoInspectorOpen.Set(!a.demoInspectorOpen.Peek())
								})
						})
				})

				sh.Sidebar(func() {
					ui.Column().
						Disabled(func() bool { return !a.demoShellNavOpen.Get() }).
						Style(
							s.Height(s.Fill),
							s.NoShrink(true),
							s.Overflow(s.Clip),
							motion.SidebarWidthTransition(),
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								w := float32(0)
								bw := float32(0)
								if a.demoShellNavOpen.Get() {
									w = 132
									bw = 1
								}
								return s.Of(
									s.Width(s.Px(w)),
									s.Background(tok.BgSurface),
									s.BorderWidth(0, bw, 0, 0),
									s.BorderColor(tok.BorderSubtle),
								)
							}),
						).
						Children(func() {
							ui.Column().Style(s.Width(132), s.Padding(10), s.Gap(4)).Children(func() {
								ui.Text("Files").Style(
									s.SingleLine(true),
									s.FontWeight(600),
									s.Dynamic(func() s.Attr {
										tok := theme.Current()
										return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
									}),
								)
								ui.Text("main.go").Style(
									s.SingleLine(true),
									s.Dynamic(func() s.Attr {
										tok := theme.Current()
										return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
									}),
								)
								ui.Text("layout.go").Style(
									s.SingleLine(true),
									s.Dynamic(func() s.Attr {
										tok := theme.Current()
										return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
									}),
								)
							})
						})
				})

				sh.Main(func() {
					yui.PageHeader("Canvas", "Main area resizes smoothly").
						BorderBottom(true).
						Padding(10, 14)

					ui.Column().Style(
						s.Width(s.Fill),
						s.Grow(1),
						s.Justify(s.Center),
						s.Align(s.Center),
					).Children(func() {
						ui.Text("Main Region").Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
							}),
						)
					})
				})

				sh.Inspector(a.demoInspectorOpen, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
							ui.Text("Inspector").Style(
								s.FontSize(12),
								s.FontWeight(600),
								s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().TextPrimary) }),
							)
							yui.IconButton("Close inspector", yui.IconClose()).Size(yui.SizeSM).OnClick(func() {
								a.demoInspectorOpen.Set(false)
							})
						})
						yui.Divider()
						ui.Text("Secondary properties pane.").Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
				})
			}).InspectorWidth(210)
		})
	})
}

func (a *labApp) renderPanelsPage() {
	a.labSection("Resizable Split & Context Menu", func() {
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
								yui.EmptyState("No Endpoints", "Click + to add one.").Compact().Action(func() {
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
												m.Section("Endpoint")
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
													yui.ShowToast("Copied", ep.path, yui.ToneNeutral)
												})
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
									yui.EmptyState(fmt.Sprintf("%s %s", ep.method, ep.path), "Right-click a row for ContextMenu.").
										Compact().
										Icon(func() {
											yui.Badge(ep.method).Tone(yui.ToneAccent).Mono()
										})
								} else {
									yui.EmptyState("No Selection", "Choose an endpoint.").Compact()
								}
							})
						})
					},
				).Limits(160, 360).Reset(220).Fill()
			})
	})

	a.labSection("Collapsible Split", func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			yui.Button(func() string {
				if a.demoSplitCollapsed.Get() {
					return "Restore Pane"
				}
				return "Collapse Pane"
			}).Size(yui.SizeSM).OnClick(func() {
				a.demoSplitCollapsed.Set(!a.demoSplitCollapsed.Peek())
			})
		})

		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(110),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Background(tok.BgCanvas),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).Children(func() {
			yui.Split(a.demoSplitWidth, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr { return s.Background(theme.Current().BgSurface) }),
				).Children(func() {
					ui.Text("Primary").Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
				})
			}, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Justify(s.Center),
					s.Align(s.Center),
				).Children(func() {
					ui.Text("Secondary").Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
						}),
					)
				})
			}).Limits(120, 280).Reset(200).Collapsed(a.demoSplitCollapsed).Fill()
		})
	})

	a.labSection("Cards", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Card().Grow(1).MinWidth(240).Children(func() {
				yui.CardHeader("Surface Card", "BgSurface · BorderSubtle")
				ui.Text("Default container for grouped content.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			yui.Card().Elevated().Grow(1).MinWidth(240).Children(func() {
				yui.CardHeader("Elevated Card", "BgElevated · ShadowSubtle")
				ui.Text("Emphasized callout container.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
					}),
				)
			})
		})
	})
}
