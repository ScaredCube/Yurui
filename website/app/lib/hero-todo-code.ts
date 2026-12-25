export const HERO_TODO_CODE = `package main

import (
	"log"
	"strings"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Todo struct {
	ID      int
	Title   string
	Done    *ui.Signal[bool]
	Starred *ui.Signal[bool]
}

func TodoApp() {
	sideMode := ui.NewSignal(yui.SidebarExpanded)
	activeList := ui.NewSignal("inbox")
	filter := ui.NewSignal(0) // All / Active / Done
	input := ui.NewSignal("")
	todos := ui.NewSignalFunc([]Todo{
		{1, "Configure Lavender theme tokens", ui.NewSignal(true), ui.NewSignal(false)},
		{2, "Wire spring transitions to task list", ui.NewSignal(false), ui.NewSignal(true)},
		{3, "Add collapsible sidebar navigation", ui.NewSignal(false), ui.NewSignal(false)},
	}, nil)
	nextID := 4

	addTodo := func() {
		if title := strings.TrimSpace(input.Peek()); title != "" {
			item := Todo{nextID, title, ui.NewSignal(false), ui.NewSignal(activeList.Peek() == "starred")}
			nextID++
			todos.Set(append([]Todo{item}, todos.Peek()...))
			input.Set("")
			yui.ShowToast("Task Added", title, yui.ToneAccent)
		}
	}

	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(func() s.Color { return theme.Current().BgCanvas }),
	).Children(func() {
		// Collapsible Sidebar with branded Yurui Display title
		yui.Sidebar(sideMode, activeList, func(sb *yui.SidebarScope) {
			sb.Header(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(48), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("Yurui").Style(s.FontSize(22), s.FontWeight(800), s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.TextColor(tok.TextPrimary), s.Font(tok.DisplayFont()))
					}))
					yui.SidebarToggle(sideMode, yui.SidebarExpanded, yui.SidebarCompact).Size(yui.SizeSM)
				})
			})
			sb.Section("LISTS", func() {
				sb.Item("inbox", yui.IconLayers(), "Inbox")
				sb.Item("today", yui.IconCalendar(), "Today")
				sb.Item("starred", yui.IconStar(), "Starred")
			})
		}).ExpandedWidth(168).CompactWidth(52)

		// Main workspace with Tabs + TabPanels + ListItemTransition + Toast
		ui.Column().Style(s.Grow(1), s.Padding(16, 20), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Inbox").Style(s.FontSize(18), s.FontWeight(700))
				yui.Tabs(filter, "All", "Active", "Done").Size(yui.SizeSM)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				yui.Input(input).Placeholder("What needs to be done?").Grow(1).OnSubmit(addTodo)
				yui.PrimaryButton("Add").Icon(yui.IconPlus()).OnClick(addTodo)
			})
			yui.TabPanels(filter, func(tabIdx int) {
				yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.For(todos.Get, func(t Todo) int { return t.ID }, func(t Todo) {
							ui.Box().Style(s.Width(s.Fill), motion.ListItemTransition()).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
									yui.Checkbox(t.Done, t.Title).Size(yui.SizeSM)
									yui.IconButton("Delete", yui.IconTrash()).Size(yui.SizeSM)
								})
							})
						})
					})
				})
			}).Fill()
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		tok := theme.Dark(theme.PresetLavender).WithFonts(theme.FontScale{
			Display: "Outfit, system-ui",
		})
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Todo List Demo", Width: 720, Height: 440,
			Content: ui.View(func() {
				theme.Apply(tok)
				TodoApp()
				yui.ToastViewport()
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
`;
