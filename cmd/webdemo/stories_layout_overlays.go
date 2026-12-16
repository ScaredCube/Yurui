package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *demoApp) storyTabs() {
	a.sectionBlock("Segmented Tabs & TabPanels", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			yui.Tabs(a.galleryTab, "Overview", "Tokens", "Physics", "Accessibility")
			yui.TabPanels(a.galleryTab, func(idx int) {
				titles := []string{"Opaque Surfaces", "4px Spacing Grid", "Spring Page Slide", "Keyboard Navigation"}
				if idx < 0 || idx >= len(titles) {
					idx = 0
				}
				yui.Card().FillWidth().Children(func() {
					ui.Text(titles[idx]).Style(s.FontWeight(s.Medium), s.Dynamic(func() s.Attr {
						tok := a.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}))
				})
			})
		})
	})

	a.sectionBlock("Full Width & Icon Tabs", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			yui.Tabs(a.fullWidthTab, "Day", "Week", "Month").FullWidth()
			yui.TabsWithIcons(a.iconTab,
				yui.TabItem{Label: "Info", Icon: yui.IconInfo()},
				yui.TabItem{Label: "Edit", Icon: yui.IconEdit()},
				yui.TabItem{Label: "Run", Icon: yui.IconPlay()},
				yui.TabItem{Label: "Checks", Icon: yui.IconSuccess()},
			)
		})
	})
}

func (a *demoApp) storyCollapsibleAccordion() {
	a.sectionBlock("Collapsible", func() {
		yui.Collapsible("GPU Render Pipeline", a.diagOpen, func() {
			yui.Alert("Hardware Accelerated", "Transitions run smoothly in WebGL2.").Tone(yui.ToneAccent).FillWidth()
		}).Icon(yui.IconInfo())
	})

	a.sectionBlock("Accordion", func() {
		yui.Accordion(func(acc *yui.AccordionScope) {
			acc.Item("Backends", a.accSec1, func() {
				ui.Text("Pure Go without cgo across Windows, macOS, Linux, and WebAssembly.").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
			})
			acc.Item("Keyboard", a.accSec2, func() {
				ui.Text("Up/Down, Home, and End navigate headers; Enter or Space toggles.").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
			})
			acc.Item("Motion", a.accSec3, func() {
				ui.Text("Respects OS reduced-motion preferences.").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
			})
		})
	})
}

func (a *demoApp) storySidebar() {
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

	a.sectionBlock("Three-State Resizable Sidebar", func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				yui.SidebarToggle(a.demoSidebarMode).Size(yui.SizeSM)
				yui.Tabs(a.demoSidebarModeTab, "Expanded", "Compact", "Collapsed").Size(yui.SizeSM)
			})
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				yui.Tabs(a.demoSidebarSideTab, "Left", "Right").Size(yui.SizeSM)
				yui.Switch(a.demoSidebarResizable, "Resizable").Size(yui.SizeSM)
			})
		})

		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(290),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.Radius(tok.Radius.Container), s.Background(tok.BgCanvas), s.BorderColor(tok.BorderSubtle))
			}),
		).Children(func() {
			buildDemoSidebar := func(side yui.SidebarSide) {
				sb := yui.Sidebar(a.demoSidebarMode, a.demoSidebarSelected, func(sc *yui.SidebarScope) {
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
					ExpandedWidth(210).
					CompactWidth(56).
					Side(side).
					SnapCompactThreshold(110)

				if a.demoSidebarResizable.Peek() {
					sb.Resizable(a.demoSidebarWidth, 160, 280)
				}
			}

			buildMainPane := func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(16), s.Justify(s.Center), s.Align(s.Center), s.Gap(8)).Children(func() {
					yui.Badge(ui.NewMemo(func() string { return a.demoSidebarMode.Get().String() })).Tone(yui.ToneAccent)
					ui.Text(func() string {
						return fmt.Sprintf("Selected: %s · %.0f DIPs", a.demoSidebarSelected.Get(), a.demoSidebarWidth.Get())
					}).Style(s.Font("monospace"), s.Dynamic(func() s.Attr {
						tok := a.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}))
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
}

func (a *demoApp) storyAppShell() {
	a.sectionBlock("AppShell, Toolbar, PageHeader & Inspector", func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(280),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.Radius(tok.Radius.Container), s.BorderColor(tok.BorderSubtle))
			}),
		).Children(func() {
			yui.AppShell(func(sh *yui.AppShellScope) {
				sh.Top(func() {
					yui.Toolbar().Compact().
						Leading(func() {
							yui.IconButton("Menu", yui.IconMenu()).Size(yui.SizeSM).Active(a.demoShellNavOpen).OnClick(func() {
								a.demoShellNavOpen.Set(!a.demoShellNavOpen.Peek())
							})
							yui.VDivider().Height(16)
							yui.Badge("AppShell").Size(yui.SizeSM).Tone(yui.ToneAccent)
						}).
						Trailing(func() {
							yui.Button(func() string {
								if a.demoInspectorOpen.Get() {
									return "Hide Inspector"
								}
								return "Show Inspector"
							}).Icon(yui.IconPanelRight()).Size(yui.SizeSM).OnClick(func() {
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
								tok := a.tokSig.Get()
								w := float32(0)
								bw := float32(0)
								if a.demoShellNavOpen.Get() {
									w = 132
									bw = 1
								}
								return s.Of(s.Width(s.Px(w)), s.Background(tok.BgSurface), s.BorderWidth(0, bw, 0, 0), s.BorderColor(tok.BorderSubtle))
							}),
						).
						Children(func() {
							ui.Column().Style(s.Width(132), s.Padding(10), s.Gap(6)).Children(func() {
								ui.Text("Explorer").Style(s.FontSize(11), s.FontWeight(600), s.Dynamic(func() s.Attr {
									return s.TextColor(a.tokSig.Get().TextSecondary)
								}))
								ui.Text("main.go").Style(s.FontSize(12), s.Dynamic(func() s.Attr {
									return s.TextColor(a.tokSig.Get().TextPrimary)
								}))
								ui.Text("theme.go").Style(s.FontSize(12), s.Dynamic(func() s.Attr {
									return s.TextColor(a.tokSig.Get().TextSecondary)
								}))
							})
						})
				})

				sh.Main(func() {
					yui.PageHeader("Canvas", "Main area resizes smoothly").BorderBottom(true).Padding(10, 14)
					ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
						ui.Text("Main Workspace").Style(s.Dynamic(func() s.Attr {
							tok := a.tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
						}))
					})
				})

				sh.Inspector(a.demoInspectorOpen, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
							ui.Text("Inspector").Style(s.FontSize(12), s.FontWeight(600), s.Dynamic(func() s.Attr {
								return s.TextColor(a.tokSig.Get().TextPrimary)
							}))
							yui.IconButton("Close", yui.IconClose()).Size(yui.SizeSM).OnClick(func() {
								a.demoInspectorOpen.Set(false)
							})
						})
						yui.Divider()
						ui.Text("Properties & metadata.").Style(s.Dynamic(func() s.Attr {
							tok := a.tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}))
					})
				})
			}).InspectorWidth(200)
		})
	})
}

func (a *demoApp) storySplit() {
	a.sectionBlock("Collapsible Resizable Split", func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("First pane: %.0f px (double-click divider to reset)", a.demoSplitWidth.Get())
			}).Style(s.Font("monospace"), s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
			}))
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
			s.Height(200),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.Radius(tok.Radius.Container), s.Background(tok.BgCanvas), s.BorderColor(tok.BorderSubtle))
			}),
		).Children(func() {
			yui.Split(a.demoSplitWidth,
				func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Dynamic(func() s.Attr {
						return s.Background(a.tokSig.Get().BgSurface)
					})).Children(func() {
						ui.Text("Primary Pane").Style(s.FontWeight(600), s.Dynamic(func() s.Attr {
							tok := a.tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
						}))
					})
				},
				func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
						ui.Text("Secondary Pane").Style(s.Dynamic(func() s.Attr {
							tok := a.tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
						}))
					})
				},
			).Limits(120, 340).Reset(200).Collapsed(a.demoSplitCollapsed).Fill()
		})
	})
}

func (a *demoApp) storyCardChrome() {
	a.sectionBlock("Cards & Dividers", func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Card().Grow(1).MinWidth(240).Children(func() {
				yui.CardHeader("Surface Card", "BgSurface · BorderSubtle")
				yui.Divider()
				ui.Text("Default opaque container for grouped content.").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
				}))
			})
			yui.Card().Elevated().Grow(1).MinWidth(240).Children(func() {
				yui.CardHeader("Elevated Card", "BgElevated · ShadowSubtle")
				yui.Divider()
				ui.Text("Emphasized callout container with elevation shadow.").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
				}))
			})
		})
	})

	a.sectionBlock("StatusBar", func() {
		yui.StatusBar().
			Leading(func() {
				yui.StatusItem(yui.IconSuccess(), "Ready")
				yui.VDivider().Height(14)
				yui.StatusItem(yui.IconTerminal(), "Go 1.27 · WebGL2")
			}).
			Trailing(func() {
				yui.StatusItem(nil, "UTF-8")
			})
	})
}

func (a *demoApp) storyDialog() {
	a.sectionBlock("Modal Dialog", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12)).Children(func() {
			yui.PrimaryButton("Open Dialog").OnClick(func() {
				a.demoModalOpen.Set(true)
			})
			ui.Text(func() string {
				return fmt.Sprintf("Current profile: %q", a.demoModalName.Get())
			}).Style(s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
			}))
		})
	})
}

func (a *demoApp) storyDrawer() {
	a.sectionBlock("Edge-Anchored Drawers", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.Button("Left Drawer").Icon(yui.IconPanelLeft()).OnClick(func() {
				a.demoDrawerLeftOpen.Set(true)
			})
			yui.PrimaryButton("Right Drawer").Icon(yui.IconPanelRight()).OnClick(func() {
				a.demoDrawerRightOpen.Set(true)
			})
			yui.Button("Bottom Sheet").OnClick(func() {
				a.demoDrawerBottomOpen.Set(true)
			})
		})
	})
}

func (a *demoApp) storyPopoverTooltip() {
	a.sectionBlock("Frosted Popover", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12)).Children(func() {
			popTrigger := yui.Button("Open Popover").OnClick(func() {
				a.popoverOpen.Set(!a.popoverOpen.Peek())
			})
			yui.Popover(popTrigger.Element(), a.popoverOpen, func(p *yui.PopoverScope) {
				p.Width(248).Frosted()
				ui.Text("Overlay Settings").Style(s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
				}))
				yui.Switch(a.popAutoSync, "Auto-sync")
				yui.Slider(a.popOpacity, 20, 100).FillWidth().Label("Tint")
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					yui.Button("Done").Size(yui.SizeSM).OnClick(p.Close)
				})
			})
		})
	})

	a.sectionBlock("Tooltips", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			tip1 := yui.Button("Top Tooltip")
			yui.Tooltip(tip1.Element(), "Default top tooltip")
			tip2 := yui.Button("Right Tooltip")
			yui.Tooltip(tip2.Element(), "Anchored right", ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 8})
			tip3 := yui.Button("Disabled").Disabled(true)
			yui.Tooltip(tip3.Element(), "Unavailable right now")
		})
	})
}

func (a *demoApp) storyContextMenu() {
	a.sectionBlock("Context Menu (Right-Click a Row)", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.For(a.endpoints, func(ep demoEndpoint) int { return ep.id }, func(ep demoEndpoint) {
				isSel := ui.NewMemo(func() bool { return a.selectedEpID.Get() == ep.id })
				row := ui.Row().
					Style(
						s.Width(s.Fill),
						s.Height(36),
						s.Padding(0, 12),
						s.Gap(10),
						s.Align(s.Center),
						s.BorderWidth(1),
						s.Cursor(s.CursorPointer),
						motion.ListItemTransition(),
						s.Dynamic(func() s.Attr {
							tok := a.tokSig.Get()
							bg := tok.BgSurface
							if isSel.Get() {
								bg = tok.BgMuted
							}
							return s.Of(
								s.Radius(tok.Radius.Control),
								s.Background(bg),
								s.BorderColor(tok.BorderSubtle),
								s.Hover(s.Background(tok.BgHover), s.BorderColor(tok.BorderStrong)),
							)
						}),
					).
					OnClick(func() { a.selectedEpID.Set(ep.id) }).
					Children(func() {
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
						ui.Text(ep.path).Style(s.Font("monospace"), s.FontSize(12), s.Dynamic(func() s.Attr {
							return s.TextColor(a.tokSig.Get().TextPrimary)
						}))
					})

				menuOpen := ui.NewSignal(false)
				yui.ContextMenu(row, menuOpen, func(m *yui.MenuScope) {
					m.Section("Endpoint")
					m.ItemIconShortcut(yui.IconCopy(), "Copy Path", "Ctrl+C", func() {
						if c := ui.Current(); c != nil {
							c.Clipboard().SetText(ep.path)
						}
						yui.ShowToast("Copied", ep.path, yui.ToneNeutral)
					})
					m.Separator()
					m.DangerItemIcon(yui.IconTrash(), "Notify Delete", func() {
						yui.ShowToast("Deleted", ep.method+" "+ep.path, yui.ToneDanger)
					})
				})
			})
		})
	})
}

func (a *demoApp) storyAlertToast() {
	a.sectionBlock("Alerts", func() {
		syncDesc := ui.NewMemo(func() string {
			if msg := a.alertSyncMsg.Get(); msg != "" {
				return msg
			}
			return "Tokens active."
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			yui.Alert("Accent", syncDesc).Tone(yui.ToneAccent).FillWidth().Action(func() {
				yui.Button("Refresh").Size(yui.SizeSM).OnClick(func() {
					a.alertSyncMsg.Set("Verified contrast ratios.")
					yui.ShowToast("Verified", "Contrast ratios look great.", yui.ToneSuccess)
				})
			})
			yui.Alert("Success", "All reactive checks passed cleanly.").Tone(yui.ToneSuccess).FillWidth()
			yui.Alert("Warning", "Reduced motion disables translations.").Tone(yui.ToneWarning).FillWidth()
			yui.Alert("Danger", "Clearing cache regenerates textures.").Tone(yui.ToneDanger).FillWidth()
		})
	})

	a.sectionBlock("Toasts", func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(10)).Children(func() {
			yui.Button("Neutral").OnClick(func() { yui.ShowToast("Copied", "Hex color copied.", yui.ToneNeutral) })
			yui.Button("Accent").OnClick(func() { yui.ShowToast("Theme", theme.Peek().Name, yui.ToneAccent) })
			yui.Button("Success").OnClick(func() { yui.ShowToast("Saved", "Changes persisted.", yui.ToneSuccess) })
			yui.DangerButton("With Undo").OnClick(func() {
				prev := a.pressCount.Peek()
				a.pressCount.Set(0)
				yui.ShowToastAction("Reset", "Counter cleared.", yui.ToneDanger, "Undo", func() {
					a.pressCount.Set(prev)
				})
			})
		})
	})
}

func (a *demoApp) storyProgressSpinnerEmpty() {
	a.sectionBlock("Progress & Spinners", func() {
		ui.Column().Style(s.Width(420), s.MaxWidth(s.Fill), s.Gap(10)).Children(func() {
			yui.Progress(a.progressVal).Label("Transfer").FillWidth()
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				yui.Button("-15%").Size(yui.SizeSM).OnClick(func() { a.progressVal.Set(max(0, a.progressVal.Peek()-0.15)) })
				yui.Button("+15%").Size(yui.SizeSM).OnClick(func() { a.progressVal.Set(min(1, a.progressVal.Peek()+0.15)) })
				yui.Button("100%").Size(yui.SizeSM).OnClick(func() { a.progressVal.Set(1) })
			})
			yui.Progress(-1).Tone(yui.ToneAccent).Size(yui.SizeSM).FillWidth()
			ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
				yui.Spinner().Size(yui.SizeSM)
				yui.Spinner().Size(yui.SizeMD)
				yui.Spinner().Size(yui.SizeLG)
			})
		})
	})

	a.sectionBlock("Empty State", func() {
		yui.Card().FillWidth().Children(func() {
			yui.EmptyState("No Results", "Adjust your filter or create a new item.").
				Compact().
				Action(func() {
					yui.PrimaryButton("Create").Size(yui.SizeSM).OnClick(func() {
						yui.ShowToast("Created", "New item added.", yui.ToneSuccess)
					})
				})
		})
	})
}
