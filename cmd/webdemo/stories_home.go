package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *demoApp) renderHomeHero() {
	matchesList := func(it todoItem, list string) bool {
		switch list {
		case "today":
			return it.today.Get()
		case "starred":
			return it.starred.Get()
		default:
			return true
		}
	}

	matchesListPeek := func(it todoItem, list string) bool {
		switch list {
		case "today":
			return it.today.Peek()
		case "starred":
			return it.starred.Peek()
		default:
			return true
		}
	}

	listIndex := func(list string) int {
		switch list {
		case "today":
			return 1
		case "starred":
			return 2
		default:
			return 0
		}
	}

	listTitle := func(list string) string {
		switch list {
		case "today":
			return "Today"
		case "starred":
			return "Starred"
		default:
			return "Inbox"
		}
	}

	addTodo := func() {
		title := strings.TrimSpace(a.todoInput.Peek())
		if title == "" {
			return
		}
		curList := a.todoList.Peek()
		item := newTodoItem(
			a.nextTodoID,
			title,
			false,
			curList == "today" || curList == "inbox",
			curList == "starred",
		)
		a.nextTodoID++
		a.todoItems.Set(append([]todoItem{item}, a.todoItems.Peek()...))
		a.todoInput.Set("")
		yui.ShowToast("Task Added", title, yui.ToneAccent)
	}

	toggleDone := func(it todoItem) {
		it.done.Set(!it.done.Peek())
	}

	toggleStar := func(it todoItem) {
		next := !it.starred.Peek()
		it.starred.Set(next)
		if next {
			yui.ShowToast("Starred", it.title, yui.ToneAccent)
		} else {
			yui.ShowToast("Unstarred", it.title, yui.ToneNeutral)
		}
	}

	deleteTodo := func(id int) {
		cur := a.todoItems.Peek()
		next := make([]todoItem, 0, len(cur))
		removedTitle := ""
		for _, it := range cur {
			if it.id == id {
				removedTitle = it.title
				continue
			}
			next = append(next, it)
		}
		a.todoItems.Set(next)
		if removedTitle != "" {
			yui.ShowToast("Task Removed", removedTitle, yui.ToneNeutral)
		}
	}

	clearCompleted := func() {
		curList := a.todoList.Peek()
		cur := a.todoItems.Peek()
		next := make([]todoItem, 0, len(cur))
		removed := 0
		for _, it := range cur {
			if it.done.Peek() && matchesListPeek(it, curList) {
				removed++
				continue
			}
			next = append(next, it)
		}
		if removed == 0 {
			return
		}
		a.todoItems.Set(next)
		label := "task"
		if removed > 1 {
			label = "tasks"
		}
		yui.ShowToast("Cleared", fmt.Sprintf("Removed %d completed %s", removed, label), yui.ToneSuccess)
	}

	badgeCount := func(list string) func() string {
		return func() string {
			n := 0
			for _, it := range a.todoItems.Get() {
				if matchesList(it, list) && !it.done.Get() {
					n++
				}
			}
			if n == 0 {
				return ""
			}
			return fmt.Sprintf("%d", n)
		}
	}

	remainingMemo := ui.NewMemo(func() int {
		curList := a.todoList.Get()
		n := 0
		for _, it := range a.todoItems.Get() {
			if matchesList(it, curList) && !it.done.Get() {
				n++
			}
		}
		return n
	})

	doneCountMemo := ui.NewMemo(func() int {
		curList := a.todoList.Get()
		n := 0
		for _, it := range a.todoItems.Get() {
			if matchesList(it, curList) && it.done.Get() {
				n++
			}
		}
		return n
	})

	viewKeyMemo := ui.NewMemo(func() int {
		return listIndex(a.todoList.Get())*3 + a.todoFilter.Get()
	})

	renderFilteredList := func(panelKey int) {
		listIdx := panelKey / 3
		filterIdx := panelKey % 3
		targetList := "inbox"
		if listIdx == 1 {
			targetList = "today"
		} else if listIdx == 2 {
			targetList = "starred"
		}

		filteredMemo := ui.NewMemoFunc(func() []todoItem {
			items := a.todoItems.Get()
			out := make([]todoItem, 0, len(items))
			for _, it := range items {
				if !matchesList(it, targetList) {
					continue
				}
				done := it.done.Get()
				if filterIdx == 1 && done {
					continue
				}
				if filterIdx == 2 && !done {
					continue
				}
				out = append(out, it)
			}
			return out
		}, nil)

		yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Show(func() bool { return len(filteredMemo.Get()) == 0 }, func() {
					yui.EmptyState("All clear", "Add a task above or switch lists.").Compact()
				}, func() {
					ui.For(filteredMemo.Get, func(it todoItem) int { return it.id }, func(it todoItem) {
						initialized := false
						prevDone := it.done.Peek()
						ui.Effect(func() {
							cur := it.done.Get()
							if !initialized {
								initialized = true
								prevDone = cur
								return
							}
							if cur && !prevDone {
								yui.ShowToast("Completed", it.title, yui.ToneSuccess)
							}
							prevDone = cur
						})
						ui.Box().Style(
							s.Width(s.Fill),
							motion.ListItemTransition(),
						).Children(func() {
							ui.Row().
								Group().
								Style(
									s.Width(s.Fill),
									s.Padding(9, 12),
									s.Align(s.Center),
									s.Justify(s.SpaceBetween),
									s.Gap(8),
									s.BorderWidth(1),
									motion.ColorTransition(),
									s.Dynamic(func() s.Attr {
										tok := a.tokSig.Get()
										return s.Of(
											s.Radius(tok.Radius.Control),
											s.Background(tok.BgSurface),
											s.BorderColor(tok.BorderSubtle),
											s.Hover(s.BorderColor(tok.BorderStrong)),
										)
									}),
								).
								Children(func() {
									ui.Row().
										Style(
											s.Align(s.Center),
											s.Gap(10),
											s.Grow(1),
											s.MinWidth(0),
										).
										Children(func() {
											yui.Checkbox(it.done, "").Size(yui.SizeSM)
											ui.Box().
												Style(
													s.Grow(1),
													s.MinWidth(0),
													s.Padding(2, 0),
													s.Cursor(s.CursorPointer),
												).
												OnClick(func() {
													toggleDone(it)
												}).
												Children(func() {
													ui.Text(it.title).Style(
														s.SingleLine(true),
														s.Width(s.Fill),
														motion.ColorTransition(),
														s.Dynamic(func() s.Attr {
															tok := a.tokSig.Get()
															if it.done.Get() {
																return s.Of(
																	s.FontSize(tok.Type.Body),
																	s.TextColor(tok.TextDisabled),
																)
															}
															return s.Of(
																s.FontSize(tok.Type.Body),
																s.TextColor(tok.TextPrimary),
															)
														}),
													)
												})
										})

									ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
										yui.IconButton("Toggle star", func() *ui.SVG {
											if it.starred.Get() {
												return yui.IconStarFilled()
											}
											return yui.IconStar()
										}).
											Size(yui.SizeSM).
											Active(it.starred).
											OnClick(func() {
												toggleStar(it)
											})

										yui.IconButton("Delete task", yui.IconTrash()).
											Size(yui.SizeSM).
											OnClick(func() {
												deleteTodo(it.id)
											})
									})
								})
						})
					})
				})
			})
		})
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Stretch),
	).Children(func() {
		// Collapsible Sidebar with branded Yurui Display wordmark
		yui.Sidebar(a.todoSideMode, a.todoList, func(sb *yui.SidebarScope) {
			sb.Header(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(48),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						if a.todoSideMode.Get() == yui.SidebarCompact {
							return s.Of(s.Justify(s.Center), s.Padding(0, 8))
						}
						return s.Of(s.Justify(s.SpaceBetween), s.Padding(0, 12, 0, 14))
					}),
				).Children(func() {
					ui.Show(func() bool { return a.todoSideMode.Get() == yui.SidebarExpanded }, func() {
						ui.Text("Yurui").Style(
							s.SingleLine(true),
							s.FontWeight(800),
							s.Dynamic(func() s.Attr {
								tok := a.tokSig.Get()
								return s.Of(
									s.FontSize(22),
									s.TextColor(tok.TextPrimary),
									s.Font(tok.DisplayFont()),
								)
							}),
						)
					})
					yui.SidebarToggle(a.todoSideMode, yui.SidebarExpanded, yui.SidebarCompact).Size(yui.SizeSM)
				})
			})

			sb.Section("LISTS", func() {
				sb.Item("inbox", yui.IconLayers(), "Inbox").Badge(badgeCount("inbox")).BadgeTone(yui.ToneAccent)
				sb.Item("today", yui.IconCalendar(), "Today").Badge(badgeCount("today")).BadgeTone(yui.ToneNeutral)
				sb.Item("starred", yui.IconStar(), "Starred").Badge(badgeCount("starred")).BadgeTone(yui.ToneWarning)
			})
		}).
			ExpandedWidth(168).
			CompactWidth(52)

		// Main Todo workspace
		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(s.Fill),
			s.Padding(16, 20, 14, 20),
			s.Gap(12),
		).Children(func() {
			// Header: List title + remaining badge + filter tabs
			ui.Row().Style(
				s.Width(s.Fill),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
				s.Wrap(true),
				s.Gap(10),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(func() string { return listTitle(a.todoList.Get()) }).Style(
						s.SingleLine(true),
						s.FontWeight(700),
						s.Dynamic(func() s.Attr {
							tok := a.tokSig.Get()
							return s.Of(s.FontSize(18), s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
						}),
					)
					yui.Badge(func() string {
						rem := remainingMemo.Get()
						if rem == 0 {
							return "All done"
						}
						return fmt.Sprintf("%d left", rem)
					}).Tone(yui.ToneAccent).Size(yui.SizeSM).Pill()
				})

				yui.Tabs(a.todoFilter, "All", "Active", "Done").Size(yui.SizeSM)
			})

			// New task composer
			ui.Row().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Gap(8),
			).Children(func() {
				yui.Input(a.todoInput).
					Placeholder("What needs to be done?").
					Grow(1).
					OnSubmit(addTodo)
				yui.PrimaryButton("Add").
					Icon(yui.IconPlus()).
					Disabled(func() bool { return strings.TrimSpace(a.todoInput.Get()) == "" }).
					OnClick(addTodo)
			})

			// Directional tab transition container paired with Sidebar + yui.Tabs
			yui.TabPanels(viewKeyMemo, renderFilteredList).Fill()

			// Compact footer bar
			yui.Divider()
			ui.Row().Style(
				s.Width(s.Fill),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
			).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("%d active, %d completed", remainingMemo.Get(), doneCountMemo.Get())
				}).Style(
					s.SingleLine(true),
					s.Dynamic(func() s.Attr {
						tok := a.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)

				yui.GhostButton("Clear completed").
					Size(yui.SizeSM).
					Disabled(func() bool { return doneCountMemo.Get() == 0 }).
					OnClick(clearCompleted)
			})
		})
	})
}

func (a *demoApp) renderHomeControls() {
	a.renderStoryScroll(func() {
		a.sectionBlock("Buttons & Actions", func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(10)).Children(func() {
				yui.PrimaryButton(func() string {
					return fmt.Sprintf("Click Me (%d)", a.pressCount.Get())
				}).Icon(yui.IconPlay()).OnClick(func() {
					next := a.pressCount.Peek() + 1
					a.pressCount.Set(next)
					yui.ShowToast("Native Button", fmt.Sprintf("Clicked %d times in WebGL2", next), yui.ToneAccent)
				})
				yui.Button("Loading").Loading(a.btnLoading).OnClick(func() {
					a.btnLoading.Set(!a.btnLoading.Peek())
				})
				yui.Button("Pinned").
					Icon(yui.IconStar()).
					Active(a.pinActive).
					OnClick(func() {
						a.pinActive.Set(!a.pinActive.Peek())
					})
				yui.GhostButton("Reset").OnClick(func() {
					a.pressCount.Set(0)
					a.btnLoading.Set(false)
					a.pinActive.Set(false)
				})
			})
		})

		a.sectionBlock("Switches, Sliders & Progress", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(16)).Children(func() {
					yui.Switch(a.heroSwitch, "Spring Motion")
					yui.Spinner().Size(yui.SizeMD).Label("Syncing")
					yui.Badge("WebGL2 Native").Tone(yui.ToneSuccess).Variant(yui.BadgeOutline).Size(yui.SizeSM)
				})

				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.Text("Gain").Style(s.Dynamic(func() s.Attr {
							tok := a.tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}))
						ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.heroSlider.Get()) }).Style(
							s.Font("monospace"),
							s.Dynamic(func() s.Attr {
								tok := a.tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
							}),
						)
					})
					yui.Slider(a.heroSlider, 0, 100).FillWidth().Label("Gain")
					yui.Progress(ui.NewMemo(func() float64 { return a.heroSlider.Get() / 100.0 })).
						Tone(yui.ToneAccent).
						FillWidth()
				})
			})
		})

		a.sectionBlock("Status & Feedback", func() {
			yui.Alert("Live Native Canvas", "Every button, switch, slider, spring animation, and toast runs natively in Go WebAssembly.").
				Tone(yui.ToneAccent).
				FillWidth().
				Action(func() {
					yui.Button("Toast").Size(yui.SizeSM).OnClick(func() {
						yui.ShowToast("Warm & Quiet", "Rendered directly by MyGo WebGL2", yui.ToneSuccess)
					})
				})
		})
	})
}

func (a *demoApp) heroSwatch(label string, pick func(theme.Tokens) s.Color) {
	ui.Column().Style(
		s.Width(104),
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			tok := a.tokSig.Get()
			return s.Of(
				s.Padding(tok.Space.SM),
				s.Gap(tok.Space.XS),
				s.Radius(tok.Radius.Control),
				s.Background(tok.BgSurface),
				s.BorderColor(tok.BorderSubtle),
			)
		}),
	).Children(func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(24),
			s.Radius(4),
			s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.Background(pick(tok)), s.BorderWidth(1), s.BorderColor(tok.BorderStrong))
			}),
		)
		ui.Text(label).Style(
			s.SingleLine(true),
			s.FontWeight(s.Medium),
			s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
			}),
		)
	})
}

func (a *demoApp) renderHomeInputs() {
	a.renderStoryScroll(func() {
		a.sectionBlock("Password Curtain & Validation", func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(14)).Children(func() {
				yui.Field("Password", "", false, func() {
					yui.PasswordInput(a.passVal).Width(230)
				})
				yui.Field("Amount", "", false, func() {
					yui.Input(a.amountVal).Prefix("$").Suffix("USD").Width(190)
				})
				yui.Field("Endpoint", "", false, func() {
					yui.Input(a.verifiedVal).Icon(yui.IconInfo()).TrailingIcon(yui.IconSuccess()).Width(200)
				})
			})
		})

		a.sectionBlock("6-Digit Verification (TOTP)", func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				yui.TOTP6(a.totp6Val).
					Label("Enter 6-digit code (000000 triggers error)").
					Masked(a.totp6Masked).
					Invalid(a.totp6Invalid).
					OnChange(func() { a.totp6Invalid.Set(false) }).
					OnComplete(func(code string) {
						if code == "000000" {
							a.totp6Invalid.Set(true)
							yui.ShowToast("Rejected", "Code 000000 is invalid", yui.ToneDanger)
							return
						}
						a.totp6Invalid.Set(false)
						yui.ShowToast("Verified", fmt.Sprintf("Code %s accepted", code), yui.ToneSuccess)
					})
				ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
					yui.Switch(a.totp6Masked, "Masked").Size(yui.SizeSM)
					yui.Button("Fill 482916").Size(yui.SizeSM).OnClick(func() {
						a.totp6Invalid.Set(false)
						a.totp6Val.Set("482916")
					})
					yui.Button("Shake Error").Size(yui.SizeSM).OnClick(func() {
						a.totp6Invalid.Set(true)
					})
				})
			})
		})

		a.sectionBlock("Inline Request Bar", func() {
			methods := []string{"GET", "POST", "PUT", "DELETE"}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				yui.Dropdown(a.methodIdx, methods).Mono().Width(104)
				yui.Input(a.urlInput).Monospace().Grow(1).OnSubmit(func() {
					yui.ShowToast("Submitted", a.urlInput.Peek(), yui.ToneAccent)
				})
				yui.PrimaryButton("Send").Icon(yui.IconSend()).OnClick(func() {
					idx := a.methodIdx.Peek()
					m := "GET"
					if idx >= 0 && idx < len(methods) {
						m = methods[idx]
					}
					yui.ShowToast(m+" Request", a.urlInput.Peek(), yui.ToneAccent)
				})
			})
		})
	})
}

func (a *demoApp) renderHomeLayout() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				yui.SidebarToggle(a.demoSidebarMode, yui.SidebarExpanded, yui.SidebarCompact).Size(yui.SizeSM)
				yui.Badge(ui.NewMemo(func() string { return a.demoSidebarMode.Get().String() })).Tone(yui.ToneAccent).Size(yui.SizeSM)
			})
			yui.Button(func() string {
				if a.demoSplitCollapsed.Get() {
					return "Restore Split"
				}
				return "Collapse Split"
			}).Size(yui.SizeSM).OnClick(func() {
				a.demoSplitCollapsed.Set(!a.demoSplitCollapsed.Peek())
			})
		})

		ui.Box().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			s.Overflow(s.Clip),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.Radius(tok.Radius.Container), s.Background(tok.BgSurface), s.BorderColor(tok.BorderSubtle))
			}),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
				yui.Sidebar(a.demoSidebarMode, a.demoSidebarSelected, func(sc *yui.SidebarScope) {
					sc.Section("WORKSPACE", func() {
						sc.Item("overview", yui.IconLayoutGrid(), "Overview")
						sc.Item("inbox", yui.IconLayers(), "Inbox").Badge("4").BadgeTone(yui.ToneAccent)
						sc.Item("builds", yui.IconTerminal(), "Builds").Badge("2").BadgeTone(yui.ToneWarning)
					})
					sc.Section("TOOLS", func() {
						sc.Item("sliders", yui.IconSliders(), "Parameters")
						sc.Item("schedule", yui.IconCalendar(), "Schedule")
					})
				}).
					ExpandedWidth(200).
					CompactWidth(56).
					Resizable(a.demoSidebarWidth, 150, 260).
					SnapCompactThreshold(110)

				yui.Split(a.demoSplitWidth,
					func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Padding(16),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Gap(6),
						).Children(func() {
							ui.Text("Primary Split Pane").Style(s.FontWeight(600), s.Dynamic(func() s.Attr {
								tok := a.tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
							}))
							ui.Text("Drag divider or toggle collapse").Style(s.Dynamic(func() s.Attr {
								tok := a.tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}))
						})
					},
					func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Padding(16),
							s.Justify(s.Center),
							s.Align(s.Center),
							s.Gap(8),
							s.Dynamic(func() s.Attr { return s.Background(a.tokSig.Get().BgCanvas) }),
						).Children(func() {
							yui.Badge(ui.NewMemo(func() string { return "Selected: " + a.demoSidebarSelected.Get() })).Tone(yui.ToneAccent)
							ui.Text(func() string {
								return fmt.Sprintf("Sidebar %.0f px / Split %.0f px", a.demoSidebarWidth.Get(), a.demoSplitWidth.Get())
							}).Style(s.Font("monospace"), s.Dynamic(func() s.Attr {
								tok := a.tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}))
						})
					},
				).Limits(160, 340).Reset(256).Collapsed(a.demoSplitCollapsed).Fill()
			})
		})
	})
}

func (a *demoApp) renderHomeData() {
	a.renderStoryScroll(func() {
		a.sectionBlock("Syntax-Highlighted Code Editor", func() {
			yui.CodeEditor(a.codeJSON, yui.LangJSON).
				Title("yurui.config.json").
				Height(180)
		})

		a.sectionBlock("Editable Key-Value Table", func() {
			paramCols := []yui.EditColumn{
				{Title: "Key", Width: 150, MinWidth: 90},
				{Title: "Value", Width: 180, MinWidth: 100},
				{Title: "Description", Grow: 1, MinWidth: 110},
			}
			yui.EditTable(a.params, func(p demoParam) int { return p.id }, paramCols,
				func(p demoParam) yui.EditRowMeta {
					return yui.EditRowMeta{
						Enabled: p.enabled,
						OnDelete: func() {
							cur := a.params.Peek()
							next := make([]demoParam, 0, len(cur))
							for _, row := range cur {
								if row.id != p.id {
									next = append(next, row)
								}
							}
							a.params.Set(next)
						},
					}
				},
				func(p demoParam, col int) {
					switch col {
					case 0:
						yui.InlineInput(p.key).Placeholder("Key").Monospace()
					case 1:
						yui.InlineInput(p.val).Placeholder("Value").Monospace()
					default:
						yui.InlineInput(p.desc).Placeholder("Description")
					}
				},
			).AddAction("+ Add Row", func() {
				next := append(slices.Clone(a.params.Peek()), newDemoParam(a.nextParamID, true, "", "", ""))
				a.nextParamID++
				a.params.Set(next)
			})
		})
	})
}

func (a *demoApp) renderHomeSchedule() {
	a.renderStoryScroll(func() {
		markersMemo := ui.NewMemoFunc(func() []yui.CalendarMarker {
			evs := a.schedEvents.Get()
			out := make([]yui.CalendarMarker, len(evs))
			for i, ev := range evs {
				out[i] = yui.CalendarMarker{Date: ev.Start, Tone: ev.Tone}
			}
			return out
		}, nil)

		a.sectionBlock("Date & Time Pickers", func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(10)).Children(func() {
				yui.DatePicker(a.schedDate).Markers(markersMemo).Clearable(true).Width(172)
				yui.TimePicker(a.schedTime).StepMinutes(5).Width(116)
				yui.PrimaryButton("+ Add Session").OnClick(func() {
					base := a.schedDate.Peek()
					if base.IsZero() {
						base = time.Now()
					}
					tm := a.schedTime.Peek()
					start := time.Date(base.Year(), base.Month(), base.Day(), tm.Hour(), tm.Minute(), 0, 0, base.Location())
					ev := yui.ScheduleEvent{
						ID:       fmt.Sprintf("ev-%d", a.nextEventID),
						Title:    fmt.Sprintf("Session #%d", a.nextEventID),
						Location: "WebGL2",
						Start:    start,
						End:      start.Add(time.Hour),
						Tone:     yui.ToneSuccess,
					}
					a.nextEventID++
					a.schedEvents.Set(append(slices.Clone(a.schedEvents.Peek()), ev))
					yui.ShowToast("Added", start.Format("Jan 2, 15:04"), yui.ToneSuccess)
				})
			})
		})

		a.sectionBlock("Calendar & Day Agenda", func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Start), s.Gap(20)).Children(func() {
				yui.Calendar(a.schedDate).Markers(markersMemo)

				dayEventsMemo := ui.NewMemoFunc(func() []yui.ScheduleEvent {
					d := a.schedDate.Get()
					if d.IsZero() {
						return nil
					}
					sy, sm, sd := d.Date()
					var dayEvents []yui.ScheduleEvent
					for _, ev := range a.schedEvents.Get() {
						ey, em, ed := ev.Start.Date()
						if ey == sy && em == sm && ed == sd {
							dayEvents = append(dayEvents, ev)
						}
					}
					sort.Slice(dayEvents, func(i, j int) bool {
						return dayEvents[i].Start.Before(dayEvents[j].Start)
					})
					return dayEvents
				}, nil)

				ui.Column().Style(s.Grow(1), s.MinWidth(230), s.Gap(8)).Children(func() {
					prevDK := 0
					dayDir := float32(1)
					dateKeyFn := func() int {
						d := a.schedDate.Get()
						dk := 0
						if !d.IsZero() {
							sy, sm, sd := d.Date()
							dk = sy*10000 + int(sm)*100 + sd
						}
						if prevDK != 0 && dk != prevDK {
							if dk > prevDK {
								dayDir = 1
							} else {
								dayDir = -1
							}
						}
						prevDK = dk
						return dk
					}

					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
						ui.Text("Events").Style(s.FontSize(12), s.FontWeight(600), s.Dynamic(func() s.Attr {
							return s.TextColor(a.tokSig.Get().TextSecondary)
						}))
						yui.Badge(func() string { return fmt.Sprintf("%d", len(dayEventsMemo.Get())) }).Tone(yui.ToneAccent)
					})

					ui.Column().
						Style(s.Width(s.Fill), s.Height(184), s.Overflow(s.Clip)).
						ChildExit(s.Dynamic(func() s.Attr {
							return motion.TabPageExitAttr(dayDir, 20)
						})).
						Children(func() {
							ui.DynamicOn(dateKeyFn, func(_ int) {
								ui.Column().Style(
									s.Position(s.Absolute),
									s.Insets(0),
									motion.TabPageTransition(dayDir, 20),
								).Children(func() {
									yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
										ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
											ui.Show(func() bool { return len(dayEventsMemo.Get()) == 0 }, func() {
												yui.EmptyState("No Events", "Pick a highlighted date or add one.").Compact()
											}, func() {
												ui.For(dayEventsMemo.Get, func(ev yui.ScheduleEvent) string { return ev.ID }, func(evCopy yui.ScheduleEvent) {
													ui.Row().Style(
														s.Width(s.Fill),
														s.Padding(8, 10),
														s.Justify(s.SpaceBetween),
														s.Align(s.Center),
														s.BorderWidth(1),
														motion.ColorTransition(),
														s.Dynamic(func() s.Attr {
															tok := a.tokSig.Get()
															return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.BgSurface), s.BorderColor(tok.BorderSubtle))
														}),
													).Children(func() {
														ui.Text(evCopy.Title).Style(s.SingleLine(true), s.FontSize(12), s.FontWeight(s.Medium), s.Dynamic(func() s.Attr {
															return s.TextColor(a.tokSig.Get().TextPrimary)
														}))
														ui.Text(fmt.Sprintf("%s-%s", evCopy.Start.Format("15:04"), evCopy.End.Format("15:04"))).Style(
															s.SingleLine(true), s.Font("monospace"), s.FontSize(11), s.Dynamic(func() s.Attr {
																return s.TextColor(a.tokSig.Get().TextSecondary)
															}),
														)
													})
												})
											})
										})
									})
								})
							})
						})
				})
			})
		})
	})
}
