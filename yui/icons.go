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
	iconCalendar     = lazyIcon("calendar")
	iconClock        = lazyIcon("clock")
	iconSearch       = lazyIcon("search")
	iconSend         = lazyIcon("send")
	iconSave         = lazyIcon("save")
	iconDownload     = lazyIcon("download")
	iconEdit         = lazyIcon("pencil")
	iconSuccess      = lazyIcon("circle-check")
	iconInfo         = lazyIcon("info")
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

// Icon renders an SVG vector icon inheriting ancestor TextColor and FontSize.
func Icon(c *ui.Context, s *ui.SVG) ui.Element {
	return ui.Icon(c, s)
}
