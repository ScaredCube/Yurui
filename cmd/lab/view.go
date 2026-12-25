package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type labPageDef struct {
	id       string
	index    int
	group    string
	title    string
	keywords string
	icon     func() *ui.SVG
}

var labPages = []labPageDef{
	{id: "overview", index: 0, group: "Overview", title: "Overview", keywords: "home theme palette tokens colors", icon: yui.IconLayoutGrid},

	{id: "buttons", index: 1, group: "Actions & Inputs", title: "Buttons & Badges", keywords: "button primary ghost danger iconbadge kbd shortcut toggle active tag splitbutton copybutton holdtoconfirm avatar avatargroup", icon: yui.IconPlay},
	{id: "inputs", index: 2, group: "Actions & Inputs", title: "Text Inputs", keywords: "input field search clearable password prefix suffix textarea bar totp otp pin verification code number stepper rating star taginput dropzone upload file", icon: yui.IconEdit},
	{id: "selection", index: 3, group: "Actions & Inputs", title: "Selection", keywords: "switch toggle checkbox radio dropdown combobox select search color colorpicker swatch", icon: yui.IconCheck},
	{id: "sliders", index: 4, group: "Actions & Inputs", title: "Sliders", keywords: "slider range step continuous", icon: yui.IconSliders},

	{id: "tabs", index: 5, group: "Navigation & Layout", title: "Tabs & Disclosure", keywords: "tabs segmented collapsible accordion pagination stepper steps", icon: yui.IconLayers},
	{id: "sidebar", index: 6, group: "Navigation & Layout", title: "Sidebar & Shell", keywords: "sidebar appshell toolbar pageheader inspector", icon: yui.IconPanelLeft},
	{id: "panels", index: 7, group: "Navigation & Layout", title: "Split & Containers", keywords: "split collapsed card divider vdivider contextmenu", icon: yui.IconFolder},

	{id: "overlays", index: 8, group: "Overlays & Feedback", title: "Dialogs & Drawers", keywords: "dialog modal confirm confirmdialog popconfirm drawer sheet popover tooltip danger command commandpalette launcher", icon: yui.IconPanelRight},
	{id: "feedback", index: 9, group: "Overlays & Feedback", title: "Feedback", keywords: "alert toast progress progressring spinner skeleton emptystate", icon: yui.IconInfo},

	{id: "tables", index: 10, group: "Data & Editors", title: "Tables", keywords: "table edittable grid virtual rows", icon: yui.IconPanelTop},
	{id: "editor", index: 11, group: "Data & Editors", title: "Code Editor", keywords: "codeeditor codeview json http go syntax", icon: yui.IconTerminal},
	{id: "schedule", index: 12, group: "Data & Editors", title: "Date & Schedule", keywords: "datepicker timepicker calendar schedule events", icon: yui.IconCalendar},
	{id: "tree", index: 13, group: "Data & Editors", title: "Tree & Path", keywords: "tree treeview directory folder breadcrumb path navigation", icon: yui.IconFolderOpen},
}

var labGroups = []string{
	"Overview",
	"Actions & Inputs",
	"Navigation & Layout",
	"Overlays & Feedback",
	"Data & Editors",
}

func labPageByID(id string) labPageDef {
	for _, p := range labPages {
		if p.id == id {
			return p
		}
	}
	return labPages[0]
}

func (a *labApp) view() {
	tokensMemo := ui.NewMemo(func() theme.Tokens { return a.computeTokens() })
	initTok := tokensMemo.Peek()
	theme.Apply(initTok)
	a.syncWindowTheme(initTok)
	ui.Watch(tokensMemo.Get, func(tok, _ theme.Tokens) {
		theme.Apply(tok)
		a.syncWindowTheme(tok)
	})

	ui.Shortcut(ui.Ctrl, ui.KeyB, func() {
		a.sidebarMode.Set(a.sidebarMode.Peek().ToggleCompact())
	})
	ui.Shortcut(ui.Ctrl, ui.KeyK, func() {
		a.cmdPaletteOpen.Set(!a.cmdPaletteOpen.Peek())
	})

	pageIdx := ui.NewMemo(func() int {
		return labPageByID(a.activePageID.Get()).index
	})

	yui.AppShell(func(sh *yui.AppShellScope) {
		sh.Top(func() {
			var winCtrl yui.WindowController
			if a.winRef != nil {
				winCtrl = a.winRef
			}
			yui.TitleBar("Yurui", "", winCtrl).
				Maximized(a.maximized).
				BorderBottom(true).
				Trailing(func() {
					yui.SidebarToggle(a.sidebarMode, yui.SidebarExpanded, yui.SidebarCompact).Size(yui.SizeSM)
				})
		})

		sh.Sidebar(func() {
			yui.Sidebar(a.sidebarMode, a.activePageID, func(sb *yui.SidebarScope) {
				sb.Header(func() {
					ui.Show(func() bool { return a.sidebarMode.Get() == yui.SidebarExpanded }, func() {
						ui.Box().Style(s.Width(s.Fill), s.Padding(10, 10, 4, 10)).Children(func() {
							yui.SearchInput(a.navSearch).
								Size(yui.SizeSM).
								Placeholder("Search...").
								Label("Search components").
								FillWidth()
						})
					})
				})

				ui.DynamicOn(func() string {
					return strings.ToLower(strings.TrimSpace(a.navSearch.Get()))
				}, func(query string) {
					if query == "" {
						for _, grp := range labGroups {
							g := grp
							sb.Section(g, func() {
								for _, p := range labPages {
									if p.group == g {
										sb.Item(p.id, p.icon(), p.title)
									}
								}
							})
						}
						return
					}

					var matches []labPageDef
					for _, p := range labPages {
						hay := strings.ToLower(p.title + " " + p.group + " " + p.keywords)
						if strings.Contains(hay, query) {
							matches = append(matches, p)
						}
					}
					if len(matches) == 0 {
						ui.Box().Style(s.Width(s.Fill), s.Padding(12, 10)).Children(func() {
							ui.Text("No matching components").Style(
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									tok := theme.Current()
									return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextDisabled))
								}),
							)
						})
						return
					}
					for _, p := range matches {
						sb.Item(p.id, p.icon(), p.title)
					}
				})

				sb.Footer(func() {
					ui.Show(func() bool { return a.sidebarMode.Get() == yui.SidebarExpanded }, func() {
						yui.GhostButton("Narrow Rail").
							Icon(yui.IconPanelLeftClose()).
							Size(yui.SizeSM).
							FillWidth().
							OnClick(func() {
								a.sidebarMode.Set(yui.SidebarCompact)
							})
					}, func() {
						ui.Row().Style(s.Width(40), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
							expBtn := yui.IconButton("Expand sidebar", yui.IconPanelLeftOpen()).
								Size(yui.SizeSM).
								OnClick(func() {
									a.sidebarMode.Set(yui.SidebarExpanded)
								})
							yui.Tooltip(expBtn.Element(), "Expand sidebar", ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 8})
						})
					})
				})
			}).
				ExpandedWidth(224).
				CompactWidth(56).
				Resizable(a.sidebarWidth, 188, 300).
				SnapCompactThreshold(120)
		})

		sh.Main(func() {
			yui.TabPanels(pageIdx, func(idx int) {
				a.renderLabPage(idx)
			}).Fill()
		})
	})

	a.renderLabModals()
	yui.ToastViewport()
}

func (a *labApp) renderLabPage(idx int) {
	yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Padding(36, 48, 56, 48),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(800),
				s.Gap(36),
			).Children(func() {
				if idx == 0 {
					a.renderOverviewPage()
					return
				}

				title := ""
				if idx >= 0 && idx < len(labPages) {
					title = labPages[idx].title
				}
				a.renderPageTopRow(title)

				switch idx {
				case 1:
					a.renderButtonsPage()
				case 2:
					a.renderInputsPage()
				case 3:
					a.renderSelectionPage()
				case 4:
					a.renderSlidersPage()
				case 5:
					a.renderTabsPage()
				case 6:
					a.renderSidebarPage()
				case 7:
					a.renderPanelsPage()
				case 8:
					a.renderOverlaysPage()
				case 9:
					a.renderFeedbackPage()
				case 10:
					a.renderTablesPage()
				case 11:
					a.renderEditorPage()
				case 12:
					a.renderSchedulePage()
				case 13:
					a.renderTreePage()
				}
			})
		})
	})
}

func (a *labApp) renderPageTopRow(title string) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Justify(s.SpaceBetween),
		s.Align(s.Center),
		s.Gap(16),
	).Children(func() {
		ui.Text(title).Style(
			s.SingleLine(true),
			s.FontSize(24),
			s.FontWeight(s.Bold),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
			}),
		)
		a.renderThemeControls()
	})
}

func (a *labApp) renderThemeControls() {
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
		yui.Button(func() string {
			if a.modeTab.Get() == 0 {
				return "Dark"
			}
			return "Light"
		}).Size(yui.SizeSM).OnClick(func() {
			if a.modeTab.Peek() == 0 {
				a.modeTab.Set(1)
			} else {
				a.modeTab.Set(0)
			}
		})

		popBtn := yui.Button(func() string {
			presets := theme.AllPresets()
			idx := a.paletteIndex.Get()
			if idx >= 0 && idx < len(presets) {
				return presets[idx].String()
			}
			return "Theme"
		}).
			TrailingIcon(yui.IconChevronDown()).
			Size(yui.SizeSM).
			OnClick(func() {
				a.themePopOpen.Set(!a.themePopOpen.Peek())
			})

		yui.Popover(popBtn.Element(), a.themePopOpen, func(p *yui.PopoverScope) {
			p.Width(264).Frosted()
			ui.Text("Theme").Style(
				s.FontWeight(s.Semibold),
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
				}),
			)
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Mode").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
				yui.Tabs(a.modeTab, "Dark", "Light").Size(yui.SizeSM)
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Palette").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
				yui.Dropdown(a.paletteIndex, a.paletteOptions()).Size(yui.SizeSM).Width(148)
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Contrast").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
				yui.Tabs(a.contrastTab, "Std", "Med", "High").Size(yui.SizeSM)
			})
			yui.Divider()
			yui.Switch(a.highContrast, "Strong borders").Size(yui.SizeSM)
		}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
	})
}

func (a *labApp) labSection(title string, fn func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		if title != "" {
			ui.Text(title).Style(
				s.SingleLine(true),
				s.FontWeight(600),
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(14), s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
				}),
			)
		}
		if fn != nil {
			fn()
		}
	})
}

func (a *labApp) renderLabModals() {
	yui.Dialog(a.demoModalOpen, func(d *yui.DialogScope) {
		d.Header("New Workspace", "Configure a Warm & Quiet profile.")
		d.Body(func() {
			yui.Field("Profile Name", "", false, func() {
				yui.Input(a.demoModalName).Label("Profile Name").FillWidth()
			})
		})
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.PrimaryButton("Create").OnClick(func() {
				d.Close()
				yui.ShowToast("Profile Created", fmt.Sprintf("Created %q.", a.demoModalName.Peek()), yui.ToneSuccess)
			})
		})
	})

	yui.Dialog(a.editEventOpen, func(d *yui.DialogScope) {
		d.Width(420)
		d.Header("Edit Event", "")
		d.Body(func() {
			yui.Field("Title", "", false, func() {
				yui.Input(a.editEventTitle).Label("Event title").FillWidth()
			})
			yui.Field("Location", "", false, func() {
				yui.Input(a.editEventLoc).Label("Event location").FillWidth()
			})
			yui.Field("Start Time", "", false, func() {
				yui.TimePicker(a.editEventTime).StepMinutes(5).Width(140)
			})
		})
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.PrimaryButton("Save").OnClick(func() {
				evs := slices.Clone(a.schedEvents.Peek())
				t := a.editEventTime.Peek()
				newTitle := a.editEventTitle.Peek()
				newLoc := a.editEventLoc.Peek()
				for i := range evs {
					if evs[i].ID == a.editEventID {
						dur := evs[i].End.Sub(evs[i].Start)
						if dur <= 0 {
							dur = time.Hour
						}
						oldStart := evs[i].Start
						newStart := time.Date(oldStart.Year(), oldStart.Month(), oldStart.Day(), t.Hour(), t.Minute(), 0, 0, oldStart.Location())
						evs[i].Title = newTitle
						evs[i].Location = newLoc
						evs[i].Start = newStart
						evs[i].End = newStart.Add(dur)
						break
					}
				}
				a.schedEvents.Set(evs)
				d.Close()
				yui.ShowToast("Event Updated", newTitle, yui.ToneSuccess)
			})
		})
	})

	yui.Drawer(a.demoDrawerLeftOpen, func(d *yui.DrawerScope) {
		d.Side(yui.DrawerLeft).Size(300)
		d.Header("Navigation Drawer", "Anchored to the left edge.")
		d.Body(func() {
			for _, page := range labPages[:6] {
				p := page
				yui.GhostButton(p.title).FillWidth().OnClick(func() {
					a.activePageID.Set(p.id)
					d.Close()
				})
			}
		})
		d.Footer(func() {
			yui.Button("Close").OnClick(d.Close)
		})
	})

	yui.Drawer(a.demoDrawerRightOpen, func(d *yui.DrawerScope) {
		d.Side(yui.DrawerRight).Size(340)
		d.Header("Inspector Drawer", "Anchored to the right edge.")
		d.Body(func() {
			yui.Switch(a.highContrast, "Strong Borders")
			yui.Tabs(a.modeTab, "Dark", "Light").Size(yui.SizeSM).FullWidth()
			yui.Dropdown(a.paletteIndex, a.paletteOptions()).Size(yui.SizeSM).FillWidth()
		})
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.PrimaryButton("Done").OnClick(d.Close)
		})
	})

	yui.Drawer(a.demoDrawerBottomOpen, func(d *yui.DrawerScope) {
		d.Side(yui.DrawerBottom).Size(220)
		d.Header("Bottom Sheet", "Anchored to the bottom edge.")
		d.Body(func() {
			ui.Text("Quick pickers, previews, or action logs.").Style(
				s.Dynamic(func() s.Attr {
					tok := theme.Current()
					return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
				}),
			)
		})
		d.Footer(func() {
			yui.PrimaryButton("Dismiss").OnClick(d.Close)
		})
	})

	cmds := make([]yui.CommandItem, 0, len(labPages)+4)
	for _, p := range labPages {
		page := p
		cmds = append(cmds, yui.CommandItem{
			ID:       "page-" + page.id,
			Title:    page.title,
			Subtitle: page.group,
			Group:    "Pages",
			Keywords: page.keywords,
			Icon:     page.icon(),
			OnSelect: func() { a.activePageID.Set(page.id) },
		})
	}
	cmds = append(cmds,
		yui.CommandItem{
			ID:       "theme-toggle",
			Title:    "Toggle Dark / Light Mode",
			Group:    "Appearance",
			Keywords: "theme dark light mode",
			Icon:     yui.IconSettings(),
			OnSelect: func() {
				if a.modeTab.Peek() == 0 {
					a.modeTab.Set(1)
				} else {
					a.modeTab.Set(0)
				}
			},
		},
		yui.CommandItem{
			ID:       "sidebar-toggle",
			Title:    "Toggle Compact Sidebar",
			Group:    "Window",
			Keywords: "sidebar rail compact collapse",
			Shortcut: "Ctrl+B",
			Icon:     yui.IconPanelLeft(),
			OnSelect: func() { a.sidebarMode.Set(a.sidebarMode.Peek().ToggleCompact()) },
		},
	)
	yui.CommandPalette(a.cmdPaletteOpen, cmds)
}
