package yui

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
)

// Locale holds localizable UI copy and date/time formatting callbacks used by
// Yurui components (Calendar, DatePicker, TimePicker, Schedule, Dialog,
// Drawer, EditTable, Dropdown, TitleBar, Toast, and Split).
//
// Zero-value fields fall back to LocaleEN() when passed to SetLocale.
type Locale struct {
	// Calendar & Date/Time
	Today          string
	WeekdaysShort  [7]string  // Sunday..Saturday
	MonthsShort    [12]string // January..December
	MonthsLong     [12]string // January..December
	PrevMonth      string
	NextMonth      string
	SelectDate     string
	ClearDate      string
	Hour           string
	Minute         string

	// Schedule
	Previous       string
	Next           string
	ScheduleWeek   string
	ScheduleAgenda string
	NoEventsTitle  string

	// Common actions & accessibility labels
	OK                string
	Cancel            string
	Confirm           string
	Close             string
	CloseDialog       string
	CloseDrawer       string
	Minimize          string
	Maximize          string
	Restore           string
	SelectAllRows     string
	DeleteRow         string
	SelectPlaceholder string
	Divider           string
	SearchPlaceholder string
	ClearSearch       string
	RemoveTag         string
	AddTagPlaceholder string
	NoMatchingTags    string
	NoMatches         string
	RatingLabel       string
	Increase          string
	Decrease          string
	Breadcrumb        string

	// Pagination
	Pagination   string
	PreviousPage string
	NextPage     string
	FirstPage    string
	LastPage     string

	// Actions, Copy & HoldToConfirm
	MoreOptions   string
	Copy          string
	Copied        string
	HoldToConfirm string

	// CommandPalette
	CommandPalette     string
	CommandPlaceholder string
	NoCommands         string

	// ColorPicker
	ColorPicker string
	Saturation  string
	Hue         string
	Opacity     string
	HexColor    string

	// DropZone
	DropZoneTitle  string
	DropZoneActive string
	BrowseFiles    string

	// Date & collection formatting callbacks (optional; default to English or Chinese formats)
	FormatMonthYear    func(year int, month time.Month) string
	FormatDate         func(t time.Time) string
	FormatMonthDay     func(t time.Time) string
	FormatWeekRange    func(start, end time.Time) string
	FormatNoEventsDesc func(t time.Time) string
	FormatMoreTags     func(count int) string
	FormatPage         func(page int) string
	FormatPageOf       func(page, total int) string
	FormatMoreAvatars  func(count int) string
}

var (
	enMonthsShort = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	enMonthsLong  = [12]string{
		"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}
	zhMonthsShort = [12]string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"}
	zhMonthsLong  = [12]string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}
)

// LocaleEN returns the default English Locale.
func LocaleEN() Locale {
	return Locale{
		Today:          "Today",
		WeekdaysShort:  [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		MonthsShort:    enMonthsShort,
		MonthsLong:     enMonthsLong,
		PrevMonth:      "Previous month",
		NextMonth:      "Next month",
		SelectDate:     "Select date...",
		ClearDate:      "Clear date",
		Hour:           "Hour",
		Minute:         "Min",
		Previous:       "Previous",
		Next:           "Next",
		ScheduleWeek:   "Week",
		ScheduleAgenda: "Agenda",
		NoEventsTitle:  "No Events Scheduled",

		OK:                "OK",
		Cancel:            "Cancel",
		Confirm:           "Confirm",
		Close:             "Close",
		CloseDialog:       "Close dialog",
		CloseDrawer:       "Close drawer",
		Minimize:          "Minimize",
		Maximize:          "Maximize",
		Restore:           "Restore",
		SelectAllRows:     "Select all rows",
		DeleteRow:         "Delete row",
		SelectPlaceholder: "Select...",
		Divider:           "Divider",
		SearchPlaceholder: "Search...",
		ClearSearch:       "Clear search",
		RemoveTag:         "Remove tag",
		AddTagPlaceholder: "Add tag...",
		NoMatchingTags:    "No matching tags",
		NoMatches:         "No matches",
		RatingLabel:       "Rating",
		Increase:          "Increase",
		Decrease:          "Decrease",
		Breadcrumb:        "Breadcrumb",

		Pagination:         "Pagination",
		PreviousPage:       "Previous page",
		NextPage:           "Next page",
		FirstPage:          "First page",
		LastPage:           "Last page",
		MoreOptions:        "More options",
		Copy:               "Copy",
		Copied:             "Copied",
		HoldToConfirm:      "Hold to confirm",
		CommandPalette:     "Command palette",
		CommandPlaceholder: "Type a command or search...",
		NoCommands:         "No matching commands",
		ColorPicker:        "Color picker",
		Saturation:         "Saturation and brightness",
		Hue:                "Hue",
		Opacity:            "Opacity",
		HexColor:           "Hex color",
		DropZoneTitle:      "Drop files here or click to browse",
		DropZoneActive:     "Release to drop files",
		BrowseFiles:        "Browse files",

		FormatMonthYear: func(year int, month time.Month) string {
			return fmt.Sprintf("%s %d", enMonthsLong[int(month)-1], year)
		},
		FormatDate: func(t time.Time) string {
			return fmt.Sprintf("%s %d, %d", enMonthsShort[int(t.Month())-1], t.Day(), t.Year())
		},
		FormatMonthDay: func(t time.Time) string {
			return fmt.Sprintf("%s %d", enMonthsShort[int(t.Month())-1], t.Day())
		},
		FormatWeekRange: func(ws, we time.Time) string {
			if ws.Month() == we.Month() {
				return fmt.Sprintf("%s %d – %d, %d", enMonthsShort[int(ws.Month())-1], ws.Day(), we.Day(), we.Year())
			}
			return fmt.Sprintf("%s %d – %s %d, %d",
				enMonthsShort[int(ws.Month())-1], ws.Day(),
				enMonthsShort[int(we.Month())-1], we.Day(),
				we.Year(),
			)
		},
		FormatNoEventsDesc: func(t time.Time) string {
			return fmt.Sprintf("Nothing planned for %s %d, %d.", enMonthsShort[int(t.Month())-1], t.Day(), t.Year())
		},
		FormatMoreTags: func(count int) string {
			return fmt.Sprintf("+%d more", count)
		},
		FormatPage: func(page int) string {
			return fmt.Sprintf("Page %d", page)
		},
		FormatPageOf: func(page, total int) string {
			return fmt.Sprintf("%d / %d", page, total)
		},
		FormatMoreAvatars: func(count int) string {
			return fmt.Sprintf("+%d more", count)
		},
	}
}

// LocaleZH returns the built-in Simplified Chinese Locale preset.
func LocaleZH() Locale {
	return Locale{
		Today:          "今天",
		WeekdaysShort:  [7]string{"日", "一", "二", "三", "四", "五", "六"},
		MonthsShort:    zhMonthsShort,
		MonthsLong:     zhMonthsLong,
		PrevMonth:      "上个月",
		NextMonth:      "下个月",
		SelectDate:     "选择日期...",
		ClearDate:      "清除日期",
		Hour:           "时",
		Minute:         "分",
		Previous:       "上一个",
		Next:           "下一个",
		ScheduleWeek:   "周",
		ScheduleAgenda: "日程",
		NoEventsTitle:  "暂无日程",

		OK:                "确定",
		Cancel:            "取消",
		Confirm:           "确认",
		Close:             "关闭",
		CloseDialog:       "关闭对话框",
		CloseDrawer:       "关闭抽屉",
		Minimize:          "最小化",
		Maximize:          "最大化",
		Restore:           "还原",
		SelectAllRows:     "全选行",
		DeleteRow:         "删除行",
		SelectPlaceholder: "请选择...",
		Divider:           "分隔条",
		SearchPlaceholder: "搜索...",
		ClearSearch:       "清空搜索",
		RemoveTag:         "移除标签",
		AddTagPlaceholder: "添加标签...",
		NoMatchingTags:    "无匹配标签",
		NoMatches:         "无匹配项",
		RatingLabel:       "评分",
		Increase:          "增加",
		Decrease:          "减少",
		Breadcrumb:        "面包屑导航",

		Pagination:         "分页导航",
		PreviousPage:       "上一页",
		NextPage:           "下一页",
		FirstPage:          "第一页",
		LastPage:           "最后一页",
		MoreOptions:        "更多选项",
		Copy:               "复制",
		Copied:             "已复制",
		HoldToConfirm:      "按住确认",
		CommandPalette:     "命令面板",
		CommandPlaceholder: "输入命令或搜索...",
		NoCommands:         "未找到匹配命令",
		ColorPicker:        "颜色选择器",
		Saturation:         "饱和度与明度",
		Hue:                "色相",
		Opacity:            "不透明度",
		HexColor:           "十六进制颜色",
		DropZoneTitle:      "拖拽文件到此处，或点击选择",
		DropZoneActive:     "松开鼠标以添加文件",
		BrowseFiles:        "选择文件",

		FormatMonthYear: func(year int, month time.Month) string {
			return fmt.Sprintf("%d年%d月", year, int(month))
		},
		FormatDate: func(t time.Time) string {
			return fmt.Sprintf("%d年%d月%d日", t.Year(), int(t.Month()), t.Day())
		},
		FormatMonthDay: func(t time.Time) string {
			return fmt.Sprintf("%d月%d日", int(t.Month()), t.Day())
		},
		FormatWeekRange: func(ws, we time.Time) string {
			if ws.Year() == we.Year() && ws.Month() == we.Month() {
				return fmt.Sprintf("%d年%d月%d日 – %d日", ws.Year(), int(ws.Month()), ws.Day(), we.Day())
			}
			if ws.Year() == we.Year() {
				return fmt.Sprintf("%d年%d月%d日 – %d月%d日", ws.Year(), int(ws.Month()), ws.Day(), int(we.Month()), we.Day())
			}
			return fmt.Sprintf("%d年%d月%d日 – %d年%d月%d日", ws.Year(), int(ws.Month()), ws.Day(), we.Year(), int(we.Month()), we.Day())
		},
		FormatNoEventsDesc: func(t time.Time) string {
			return fmt.Sprintf("%d年%d月%d日暂无安排。", t.Year(), int(t.Month()), t.Day())
		},
		FormatMoreTags: func(count int) string {
			return fmt.Sprintf("+%d 更多", count)
		},
		FormatPage: func(page int) string {
			return fmt.Sprintf("第 %d 页", page)
		},
		FormatPageOf: func(page, total int) string {
			return fmt.Sprintf("%d / %d", page, total)
		},
		FormatMoreAvatars: func(count int) string {
			return fmt.Sprintf("+%d 更多", count)
		},
	}
}

func (l Locale) withDefaults() Locale {
	def := LocaleEN()
	if l.Today == "" {
		l.Today = def.Today
	}
	for i := range l.WeekdaysShort {
		if l.WeekdaysShort[i] == "" {
			l.WeekdaysShort[i] = def.WeekdaysShort[i]
		}
	}
	for i := range l.MonthsShort {
		if l.MonthsShort[i] == "" {
			l.MonthsShort[i] = def.MonthsShort[i]
		}
	}
	for i := range l.MonthsLong {
		if l.MonthsLong[i] == "" {
			l.MonthsLong[i] = def.MonthsLong[i]
		}
	}
	if l.PrevMonth == "" {
		l.PrevMonth = def.PrevMonth
	}
	if l.NextMonth == "" {
		l.NextMonth = def.NextMonth
	}
	if l.SelectDate == "" {
		l.SelectDate = def.SelectDate
	}
	if l.ClearDate == "" {
		l.ClearDate = def.ClearDate
	}
	if l.Hour == "" {
		l.Hour = def.Hour
	}
	if l.Minute == "" {
		l.Minute = def.Minute
	}
	if l.Previous == "" {
		l.Previous = def.Previous
	}
	if l.Next == "" {
		l.Next = def.Next
	}
	if l.ScheduleWeek == "" {
		l.ScheduleWeek = def.ScheduleWeek
	}
	if l.ScheduleAgenda == "" {
		l.ScheduleAgenda = def.ScheduleAgenda
	}
	if l.NoEventsTitle == "" {
		l.NoEventsTitle = def.NoEventsTitle
	}
	if l.OK == "" {
		l.OK = def.OK
	}
	if l.Cancel == "" {
		l.Cancel = def.Cancel
	}
	if l.Confirm == "" {
		l.Confirm = def.Confirm
	}
	if l.Close == "" {
		l.Close = def.Close
	}
	if l.CloseDialog == "" {
		l.CloseDialog = def.CloseDialog
	}
	if l.CloseDrawer == "" {
		l.CloseDrawer = def.CloseDrawer
	}
	if l.Minimize == "" {
		l.Minimize = def.Minimize
	}
	if l.Maximize == "" {
		l.Maximize = def.Maximize
	}
	if l.Restore == "" {
		l.Restore = def.Restore
	}
	if l.SelectAllRows == "" {
		l.SelectAllRows = def.SelectAllRows
	}
	if l.DeleteRow == "" {
		l.DeleteRow = def.DeleteRow
	}
	if l.SelectPlaceholder == "" {
		l.SelectPlaceholder = def.SelectPlaceholder
	}
	if l.Divider == "" {
		l.Divider = def.Divider
	}
	if l.SearchPlaceholder == "" {
		l.SearchPlaceholder = def.SearchPlaceholder
	}
	if l.ClearSearch == "" {
		l.ClearSearch = def.ClearSearch
	}
	if l.RemoveTag == "" {
		l.RemoveTag = def.RemoveTag
	}
	if l.AddTagPlaceholder == "" {
		l.AddTagPlaceholder = def.AddTagPlaceholder
	}
	if l.NoMatchingTags == "" {
		l.NoMatchingTags = def.NoMatchingTags
	}
	if l.NoMatches == "" {
		l.NoMatches = def.NoMatches
	}
	if l.RatingLabel == "" {
		l.RatingLabel = def.RatingLabel
	}
	if l.Increase == "" {
		l.Increase = def.Increase
	}
	if l.Decrease == "" {
		l.Decrease = def.Decrease
	}
	if l.Breadcrumb == "" {
		l.Breadcrumb = def.Breadcrumb
	}
	if l.Pagination == "" {
		l.Pagination = def.Pagination
	}
	if l.PreviousPage == "" {
		l.PreviousPage = def.PreviousPage
	}
	if l.NextPage == "" {
		l.NextPage = def.NextPage
	}
	if l.FirstPage == "" {
		l.FirstPage = def.FirstPage
	}
	if l.LastPage == "" {
		l.LastPage = def.LastPage
	}
	if l.MoreOptions == "" {
		l.MoreOptions = def.MoreOptions
	}
	if l.Copy == "" {
		l.Copy = def.Copy
	}
	if l.Copied == "" {
		l.Copied = def.Copied
	}
	if l.HoldToConfirm == "" {
		l.HoldToConfirm = def.HoldToConfirm
	}
	if l.CommandPalette == "" {
		l.CommandPalette = def.CommandPalette
	}
	if l.CommandPlaceholder == "" {
		l.CommandPlaceholder = def.CommandPlaceholder
	}
	if l.NoCommands == "" {
		l.NoCommands = def.NoCommands
	}
	if l.ColorPicker == "" {
		l.ColorPicker = def.ColorPicker
	}
	if l.Saturation == "" {
		l.Saturation = def.Saturation
	}
	if l.Hue == "" {
		l.Hue = def.Hue
	}
	if l.Opacity == "" {
		l.Opacity = def.Opacity
	}
	if l.HexColor == "" {
		l.HexColor = def.HexColor
	}
	if l.DropZoneTitle == "" {
		l.DropZoneTitle = def.DropZoneTitle
	}
	if l.DropZoneActive == "" {
		l.DropZoneActive = def.DropZoneActive
	}
	if l.BrowseFiles == "" {
		l.BrowseFiles = def.BrowseFiles
	}
	if l.FormatMonthYear == nil {
		l.FormatMonthYear = func(year int, month time.Month) string {
			return fmt.Sprintf("%s %d", l.MonthsLong[int(month)-1], year)
		}
	}
	if l.FormatDate == nil {
		l.FormatDate = func(t time.Time) string {
			return fmt.Sprintf("%s %d, %d", l.MonthsShort[int(t.Month())-1], t.Day(), t.Year())
		}
	}
	if l.FormatMonthDay == nil {
		l.FormatMonthDay = func(t time.Time) string {
			return fmt.Sprintf("%s %d", l.MonthsShort[int(t.Month())-1], t.Day())
		}
	}
	if l.FormatWeekRange == nil {
		l.FormatWeekRange = func(ws, we time.Time) string {
			if ws.Month() == we.Month() {
				return fmt.Sprintf("%s %d – %d, %d", l.MonthsShort[int(ws.Month())-1], ws.Day(), we.Day(), we.Year())
			}
			return fmt.Sprintf("%s – %s, %d", l.FormatMonthDay(ws), l.FormatMonthDay(we), we.Year())
		}
	}
	if l.FormatNoEventsDesc == nil {
		l.FormatNoEventsDesc = func(t time.Time) string {
			return fmt.Sprintf("Nothing planned for %s.", l.FormatDate(t))
		}
	}
	if l.FormatMoreTags == nil {
		l.FormatMoreTags = def.FormatMoreTags
	}
	if l.FormatPage == nil {
		l.FormatPage = def.FormatPage
	}
	if l.FormatPageOf == nil {
		l.FormatPageOf = def.FormatPageOf
	}
	if l.FormatMoreAvatars == nil {
		l.FormatMoreAvatars = def.FormatMoreAvatars
	}
	return l
}

var (
	localeMu      sync.RWMutex
	ctxLocales    = make(map[weak.Pointer[ui.Context]]*ui.Signal[Locale])
	defaultLocale = LocaleEN()
)

func getOrCreateLocaleSignal(c *ui.Context, init Locale, hasInit bool) (sig *ui.Signal[Locale], created bool) {
	wp := weak.Make(c)
	localeMu.Lock()
	defer localeMu.Unlock()

	if existing, ok := ctxLocales[wp]; ok {
		return existing, false
	}
	if !hasInit {
		init = defaultLocale
	} else {
		init = init.withDefaults()
	}

	sig = ui.NewSignalFunc(init, func(a, b Locale) bool { return false })
	ctxLocales[wp] = sig
	runtime.AddCleanup(c, func(k weak.Pointer[ui.Context]) {
		localeMu.Lock()
		delete(ctxLocales, k)
		localeMu.Unlock()
	}, wp)
	return sig, true
}

// SetLocale binds loc to the current window context. Missing fields fall back
// to LocaleEN(). Subsequent calls update the context's reactive Locale signal
// so components re-render with the new copy automatically.
func SetLocale(loc Locale) {
	loc = loc.withDefaults()
	c := ui.Current()
	if c == nil {
		localeMu.Lock()
		defaultLocale = loc
		localeMu.Unlock()
		return
	}
	sig, created := getOrCreateLocaleSignal(c, loc, true)
	if !created {
		sig.Set(loc)
	}
}

// LocaleSignal returns the reactive Locale reader bound to the current window context.
func LocaleSignal() ui.Reader[Locale] {
	c := ui.Current()
	if c == nil {
		localeMu.RLock()
		d := defaultLocale
		localeMu.RUnlock()
		return ui.NewSignalFunc(d, func(a, b Locale) bool { return false })
	}
	wp := weak.Make(c)
	localeMu.RLock()
	sig, ok := ctxLocales[wp]
	localeMu.RUnlock()
	if ok {
		return sig
	}
	sig, _ = getOrCreateLocaleSignal(c, Locale{}, false)
	return sig
}

// CurrentLocale reactively reads the Locale bound to the current window context.
func CurrentLocale() Locale {
	return LocaleSignal().Get()
}

// PeekLocale reads the Locale bound to the current window context without subscribing.
func PeekLocale() Locale {
	return LocaleSignal().Peek()
}

// ResetLocale removes any cached Locale entry for the current window context.
func ResetLocale() {
	c := ui.Current()
	if c == nil {
		return
	}
	wp := weak.Make(c)
	localeMu.Lock()
	delete(ctxLocales, wp)
	localeMu.Unlock()
}
