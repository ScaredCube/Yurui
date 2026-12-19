package yui

import (
	"embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed icons/*.svg
var iconFS embed.FS

func lazyIcon(name string) func() *ui.SVG {
	return sync.OnceValue(func() *ui.SVG {
		data, err := iconFS.ReadFile("icons/" + name + ".svg")
		if err != nil {
			panic("yui: missing embedded icon " + name + ": " + err.Error())
		}
		return ui.MustParseSVG(data)
	})
}

var (
	iconPlus         = lazyIcon("plus")
	iconClose        = lazyIcon("x")
	iconPlay         = lazyIcon("play")
	iconStar         = lazyIcon("star")
	iconStarFilled   = lazyIcon("star-filled")
	iconAlert        = lazyIcon("circle-exclamation-point")
	iconCheck        = lazyIcon("check")
	iconCopy         = lazyIcon("copy")
	iconTrash        = lazyIcon("trash")
	iconPanelTop     = lazyIcon("panel-top")
	iconChevronLeft  = lazyIcon("chevron-left")
	iconChevronRight = lazyIcon("chevron-right")
	iconChevronDown  = lazyIcon("chevron-down")
	iconChevronUp    = lazyIcon("chevron-up")
	iconMinus        = lazyIcon("minus")
	iconCalendar     = lazyIcon("calendar")
	iconClock        = lazyIcon("clock")
	iconSearch       = lazyIcon("search")
	iconSend         = lazyIcon("send")
	iconSave         = lazyIcon("save")
	iconDownload     = lazyIcon("download")
	iconEdit         = lazyIcon("pencil")
	iconSuccess      = lazyIcon("circle-check")
	iconInfo         = lazyIcon("info")
	iconPanelLeft      = lazyIcon("panel-left")
	iconPanelLeftClose = lazyIcon("panel-left-close")
	iconPanelLeftOpen  = lazyIcon("panel-left-open")
	iconPanelRight     = lazyIcon("panel-right")
	iconMenu           = lazyIcon("menu")
	iconLayoutGrid     = lazyIcon("layout-grid")
	iconSliders        = lazyIcon("sliders-horizontal")
	iconLayers         = lazyIcon("layers")
	iconTerminal       = lazyIcon("terminal")
	iconSettings       = lazyIcon("settings")
	iconFolder         = lazyIcon("folder")
	iconFolderOpen     = lazyIcon("folder-open")
	iconFile           = lazyIcon("file")
	iconTag            = lazyIcon("tag")
	iconEye            = lazyIcon("eye")
	iconEyeOff         = lazyIcon("eye-off")
)

// IconPlus returns the Lucide "plus" vector icon.
func IconPlus() *ui.SVG { return iconPlus() }

// IconClose returns the Lucide "x" close/dismiss vector icon.
func IconClose() *ui.SVG { return iconClose() }

// IconPlay returns the Lucide "play" vector icon.
func IconPlay() *ui.SVG { return iconPlay() }

// IconStar returns the Lucide outline "star" vector icon.
func IconStar() *ui.SVG { return iconStar() }

// IconStarFilled returns the filled "star" vector icon derived from Lucide's star.
func IconStarFilled() *ui.SVG { return iconStarFilled() }

// IconAlert returns the Lucide "circle-exclamation-point" alert vector icon.
func IconAlert() *ui.SVG { return iconAlert() }

// IconCheck returns the Lucide "check" vector icon.
func IconCheck() *ui.SVG { return iconCheck() }

// IconCopy returns the Lucide "copy" clipboard vector icon.
func IconCopy() *ui.SVG { return iconCopy() }

// IconTrash returns the Lucide "trash" delete vector icon.
func IconTrash() *ui.SVG { return iconTrash() }

// IconPanelTop returns the Lucide "panel-top" header toggle vector icon.
func IconPanelTop() *ui.SVG { return iconPanelTop() }

// IconChevronLeft returns the Lucide "chevron-left" vector icon.
func IconChevronLeft() *ui.SVG { return iconChevronLeft() }

// IconChevronRight returns the Lucide "chevron-right" vector icon.
func IconChevronRight() *ui.SVG { return iconChevronRight() }

// IconChevronDown returns the Lucide "chevron-down" vector icon.
func IconChevronDown() *ui.SVG { return iconChevronDown() }

// IconChevronUp returns the Lucide "chevron-up" vector icon.
func IconChevronUp() *ui.SVG { return iconChevronUp() }

// IconMinus returns the Lucide "minus" vector icon.
func IconMinus() *ui.SVG { return iconMinus() }

// IconCalendar returns the Lucide "calendar" vector icon.
func IconCalendar() *ui.SVG { return iconCalendar() }

// IconClock returns the Lucide "clock" vector icon.
func IconClock() *ui.SVG { return iconClock() }

// IconSearch returns the Lucide "search" magnifying glass vector icon.
func IconSearch() *ui.SVG { return iconSearch() }

// IconSend returns the Lucide "send" vector icon.
func IconSend() *ui.SVG { return iconSend() }

// IconSave returns the Lucide "save" vector icon.
func IconSave() *ui.SVG { return iconSave() }

// IconDownload returns the Lucide "download" vector icon.
func IconDownload() *ui.SVG { return iconDownload() }

// IconEdit returns the Lucide "pencil" edit vector icon.
func IconEdit() *ui.SVG { return iconEdit() }

// IconSuccess returns the Lucide "circle-check" success vector icon.
func IconSuccess() *ui.SVG { return iconSuccess() }

// IconInfo returns the Lucide "info" vector icon.
func IconInfo() *ui.SVG { return iconInfo() }

// IconPanelLeft returns the Lucide "panel-left" sidebar vector icon.
func IconPanelLeft() *ui.SVG { return iconPanelLeft() }

// IconPanelLeftClose returns the Lucide "panel-left-close" collapse sidebar vector icon.
func IconPanelLeftClose() *ui.SVG { return iconPanelLeftClose() }

// IconPanelLeftOpen returns the Lucide "panel-left-open" expand sidebar vector icon.
func IconPanelLeftOpen() *ui.SVG { return iconPanelLeftOpen() }

// IconPanelRight returns the Lucide "panel-right" right inspector vector icon.
func IconPanelRight() *ui.SVG { return iconPanelRight() }

// IconMenu returns the Lucide "menu" vector icon.
func IconMenu() *ui.SVG { return iconMenu() }

// IconLayoutGrid returns the Lucide "layout-grid" vector icon.
func IconLayoutGrid() *ui.SVG { return iconLayoutGrid() }

// IconSliders returns the Lucide "sliders-horizontal" vector icon.
func IconSliders() *ui.SVG { return iconSliders() }

// IconLayers returns the Lucide "layers" vector icon.
func IconLayers() *ui.SVG { return iconLayers() }

// IconTerminal returns the Lucide "terminal" vector icon.
func IconTerminal() *ui.SVG { return iconTerminal() }

// IconSettings returns the Lucide "settings" vector icon.
func IconSettings() *ui.SVG { return iconSettings() }

// IconFolder returns the Lucide "folder" vector icon.
func IconFolder() *ui.SVG { return iconFolder() }

// IconFolderOpen returns the Lucide "folder-open" vector icon.
func IconFolderOpen() *ui.SVG { return iconFolderOpen() }

// IconFile returns the Lucide "file" vector icon.
func IconFile() *ui.SVG { return iconFile() }

// IconTag returns the Lucide "tag" vector icon.
func IconTag() *ui.SVG { return iconTag() }

// IconEye returns the Lucide "eye" vector icon.
func IconEye() *ui.SVG { return iconEye() }

// IconEyeOff returns the Lucide "eye-off" vector icon.
func IconEyeOff() *ui.SVG { return iconEyeOff() }

// Icon renders an SVG vector icon inheriting ancestor TextColor and FontSize.
func Icon[V IconValue](s V) ui.Element {
	return ui.Icon(s)
}
