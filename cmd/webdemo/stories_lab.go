package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type labNavPageDef struct {
	id       string
	index    int
	group    string
	title    string
	keywords string
	icon     func() *ui.SVG
}

var labNavPages = []labNavPageDef{
	{id: "overview", index: 0, group: "Overview", title: "Overview", keywords: "home theme palette tokens colors", icon: yui.IconLayoutGrid},
	{id: "buttons", index: 1, group: "Actions & Inputs", title: "Buttons & Badges", keywords: "button primary ghost danger iconbadge kbd shortcut toggle tag splitbutton copybutton holdtoconfirm avatar", icon: yui.IconPlay},
	{id: "inputs", index: 2, group: "Actions & Inputs", title: "Text Inputs", keywords: "input field search clearable password prefix suffix textarea totp otp number stepper rating taginput dropzone upload", icon: yui.IconEdit},
	{id: "selection", index: 3, group: "Actions & Inputs", title: "Selection", keywords: "switch toggle checkbox radio dropdown combobox select color colorpicker swatch", icon: yui.IconCheck},
	{id: "sliders", index: 4, group: "Actions & Inputs", title: "Sliders", keywords: "slider range step continuous", icon: yui.IconSliders},
	{id: "tabs", index: 5, group: "Navigation & Layout", title: "Tabs & Disclosure", keywords: "tabs segmented collapsible accordion pagination stepper steps", icon: yui.IconLayers},
	{id: "sidebar", index: 6, group: "Navigation & Layout", title: "Sidebar & Shell", keywords: "sidebar appshell toolbar pageheader inspector", icon: yui.IconPanelLeft},
	{id: "panels", index: 7, group: "Navigation & Layout", title: "Split & Containers", keywords: "split collapsed card divider contextmenu", icon: yui.IconFolder},
	{id: "overlays", index: 8, group: "Overlays & Feedback", title: "Dialogs & Drawers", keywords: "dialog modal confirm popconfirm drawer sheet popover tooltip command commandpalette", icon: yui.IconPanelRight},
	{id: "feedback", index: 9, group: "Overlays & Feedback", title: "Feedback", keywords: "alert toast progress progressring spinner skeleton emptystate", icon: yui.IconInfo},
	{id: "tables", index: 10, group: "Data & Editors", title: "Tables", keywords: "table edittable grid virtual rows", icon: yui.IconPanelTop},
	{id: "editor", index: 11, group: "Data & Editors", title: "Code Editor", keywords: "codeeditor codeview json http go syntax", icon: yui.IconTerminal},
	{id: "schedule", index: 12, group: "Data & Editors", title: "Date & Schedule", keywords: "datepicker timepicker calendar schedule events", icon: yui.IconCalendar},
	{id: "tree", index: 13, group: "Data & Editors", title: "Tree & Path", keywords: "tree treeview breadcrumb directory folder path", icon: yui.IconFolderOpen},
}

var labNavGroups = []string{
	"Overview",
	"Actions & Inputs",
	"Navigation & Layout",
	"Overlays & Feedback",
	"Data & Editors",
}

func labNavPageByID(id string) labNavPageDef {
	for _, p := range labNavPages {
		if p.id == id {
			return p
		}
	}
	return labNavPages[0]
}

func (a *demoApp) renderFullLab() {
	pageIdx := ui.NewMemo(func() int {
		return labNavPageByID(a.labPageID.Get()).index
	})

	yui.AppShell(func(sh *yui.AppShellScope) {
		sh.Top(func() {
			yui.Toolbar().Compact().BorderBottom(true).
				Leading(func() {
					yui.SidebarToggle(a.labSideMode, yui.SidebarExpanded, yui.SidebarCompact).Size(yui.SizeSM)
					yui.VDivider().Height(16)
					ui.Text("Yurui Theme Lab").Style(s.FontWeight(600), s.SingleLine(true), s.Dynamic(func() s.Attr {
						tok := a.tokSig.Get()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
					}))
					yui.Badge("Live WASM").Size(yui.SizeSM).Tone(yui.ToneAccent)
				}).
				Trailing(func() {
					a.renderLabThemeControls()
				})
		})

		sh.Sidebar(func() {
			yui.Sidebar(a.labSideMode, a.labPageID, func(sb *yui.SidebarScope) {
				sb.Header(func() {
					ui.Show(func() bool { return a.labSideMode.Get() == yui.SidebarExpanded }, func() {
						ui.Box().Style(s.Width(s.Fill), s.Padding(10, 10, 4, 10)).Children(func() {
							yui.SearchInput(a.labNavSearch).Size(yui.SizeSM).Placeholder("Search...").FillWidth()
						})
					})
				})

				ui.DynamicOn(func() string {
					return strings.ToLower(strings.TrimSpace(a.labNavSearch.Get()))
				}, func(query string) {
					if query == "" {
						for _, grp := range labNavGroups {
							g := grp
							sb.Section(g, func() {
								for _, p := range labNavPages {
									if p.group == g {
										sb.Item(p.id, p.icon(), p.title)
									}
								}
							})
						}
						return
					}
					var matches []labNavPageDef
					for _, p := range labNavPages {
						hay := strings.ToLower(p.title + " " + p.group + " " + p.keywords)
						if strings.Contains(hay, query) {
							matches = append(matches, p)
						}
					}
					if len(matches) == 0 {
						ui.Box().Style(s.Width(s.Fill), s.Padding(12, 10)).Children(func() {
							ui.Text("No matching components").Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
								tok := a.tokSig.Get()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextDisabled))
							}))
						})
						return
					}
					for _, p := range matches {
						sb.Item(p.id, p.icon(), p.title)
					}
				})
			}).
				ExpandedWidth(220).
				CompactWidth(56).
				Resizable(a.labSideWidth, 184, 290).
				SnapCompactThreshold(120)
		})

		sh.Main(func() {
			yui.TabPanels(pageIdx, func(idx int) {
				yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(28, 36, 48, 36)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.MaxWidth(780), s.Gap(28)).Children(func() {
							a.renderLabContentPage(idx)
						})
					})
				})
			}).Fill()
		})
	})
}

func (a *demoApp) renderLabThemeControls() {
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
		yui.Button(func() string {
			if a.darkMode.Get() {
				return "Dark"
			}
			return "Light"
		}).Size(yui.SizeSM).OnClick(func() {
			next := !a.darkMode.Peek()
			a.darkMode.Set(next)
			if next {
				a.labModeTab.Set(0)
			} else {
				a.labModeTab.Set(1)
			}
		})

		popBtn := yui.Button(func() string {
			return a.preset.Get().String()
		}).TrailingIcon(yui.IconChevronDown()).Size(yui.SizeSM).OnClick(func() {
			a.labThemePop.Set(!a.labThemePop.Peek())
		})

		yui.Popover(popBtn.Element(), a.labThemePop, func(p *yui.PopoverScope) {
			p.Width(264).Frosted()
			ui.Text("Theme").Style(s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
			}))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Mode").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
				yui.Tabs(a.labModeTab, "Dark", "Light").Size(yui.SizeSM).OnChange(func() {
					a.darkMode.Set(a.labModeTab.Peek() == 0)
				})
			})
			presets := theme.AllPresets()
			opts := make([]string, len(presets))
			for i, pr := range presets {
				opts[i] = pr.String()
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Palette").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
				yui.Dropdown(a.labPresetIdx, opts).Size(yui.SizeSM).Width(148).OnChange(func() {
					idx := a.labPresetIdx.Peek()
					if idx >= 0 && idx < len(presets) {
						a.preset.Set(presets[idx])
					}
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Contrast").Style(s.Dynamic(func() s.Attr {
					tok := a.tokSig.Get()
					return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
				}))
				yui.Tabs(a.labContrast, "Std", "Med", "High").Size(yui.SizeSM).OnChange(func() {
					a.contrast.Set(theme.ContrastLevel(a.labContrast.Peek()))
				})
			})
			yui.Divider()
			yui.Switch(a.labStrongBdr, "Strong borders").Size(yui.SizeSM)
		}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
	})
}

func (a *demoApp) renderLabContentPage(idx int) {
	switch idx {
	case 0:
		ui.Column().Style(s.Width(s.Fill), s.Padding(20, 0, 14, 0), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text("Yurui").Style(s.SingleLine(true), s.FontSize(40), s.FontWeight(s.Bold), s.Dynamic(func() s.Attr {
				tok := a.tokSig.Get()
				return s.Of(s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
			}))
			ui.Text("Warm & Quiet native components for MyGo.").Style(s.FontSize(14), s.Dynamic(func() s.Attr {
				return s.TextColor(a.tokSig.Get().TextSecondary)
			}))
			ui.Row().Style(s.PaddingTop(6), s.Gap(10)).Children(func() {
				yui.PrimaryButton("Buttons & Badges").Icon(yui.IconPlay()).OnClick(func() { a.labPageID.Set("buttons") })
				yui.Button("Sidebar & Shell").Icon(yui.IconPanelLeft()).OnClick(func() { a.labPageID.Set("sidebar") })
			})
		})
		yui.Divider()
		a.sectionBlock("Surface & Semantic Tokens", func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(10)).Children(func() {
				a.heroSwatch("BgCanvas", func(t theme.Tokens) s.Color { return t.BgCanvas })
				a.heroSwatch("BgSurface", func(t theme.Tokens) s.Color { return t.BgSurface })
				a.heroSwatch("BgElevated", func(t theme.Tokens) s.Color { return t.BgElevated })
				a.heroSwatch("BgMuted", func(t theme.Tokens) s.Color { return t.BgMuted })
				a.heroSwatch("Accent", func(t theme.Tokens) s.Color { return t.Accent })
				a.heroSwatch("Success", func(t theme.Tokens) s.Color { return t.Success })
				a.heroSwatch("Warning", func(t theme.Tokens) s.Color { return t.Warning })
				a.heroSwatch("Danger", func(t theme.Tokens) s.Color { return t.Danger })
			})
		})
	case 1:
		a.storyButton()
		a.storyIconButton()
		a.storySplitCopyHold()
		a.storyToggle()
		a.storyBadge()
		a.storyTags()
		a.storyAvatar()
		a.storyKbd()
	case 2:
		a.storyInput()
		a.storySearchNumber()
		a.storyRating()
		a.storyPasswordTOTP()
		a.storyTextArea()
		a.storyDropZone()
	case 3:
		a.storySwitchCheckbox()
		a.storyRadioDropdown()
		a.storyCombobox()
		a.storyColorPicker()
	case 4:
		a.storySlider()
	case 5:
		a.storyTabs()
		a.storyPaginationStepper()
		a.storyCollapsibleAccordion()
	case 6:
		a.storySidebar()
		a.storyAppShell()
	case 7:
		a.storySplit()
		a.storyContextMenu()
		a.storyCardChrome()
	case 8:
		a.storyDialog()
		a.storyCommandPalette()
		a.storyDrawer()
		a.storyPopoverTooltip()
		a.storyPopconfirm()
	case 9:
		a.storyAlertToast()
		a.storyProgressSpinnerEmpty()
		a.storySkeletonRing()
	case 10:
		a.storyTable()
		a.storyEditTable()
	case 11:
		a.storyCodeEditor()
	case 12:
		a.storyCalendarPickers()
		a.storySchedule()
	case 13:
		a.storyTreeBreadcrumb()
	}
	_ = fmt.Sprintf("")
}
