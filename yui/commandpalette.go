package yui

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// CommandItem describes an actionable entry inside CommandPalette or CommandView.
type CommandItem struct {
	ID       string
	Title    string
	Subtitle string
	Group    string
	Keywords string
	Shortcut string
	Icon     *ui.SVG
	Disabled bool
	OnSelect func()
}

type scoredCommand struct {
	key        string
	item       CommandItem
	score      int
	origIdx    int
	showHeader bool
}

func commandKey(it CommandItem, idx int) string {
	if it.ID != "" {
		return it.ID
	}
	return it.Title + "#" + itoaSmall(idx)
}

// scoreToken scores a single lowercase search token against a target string.
// Returns 0 if the token does not match as a subsequence.
func scoreToken(target, token string) int {
	if token == "" {
		return 1
	}
	if target == "" {
		return 0
	}
	lower := strings.ToLower(target)
	if lower == token {
		return 100
	}
	if strings.HasPrefix(lower, token) {
		return 85
	}
	if idx := strings.Index(lower, token); idx >= 0 {
		// Word-boundary match ranks higher than mid-word substring.
		if idx > 0 {
			prev := rune(lower[idx-1])
			if !unicode.IsLetter(prev) && !unicode.IsDigit(prev) {
				return 72
			}
		}
		return 55
	}
	// Subsequence match.
	tRunes := []rune(lower)
	qRunes := []rune(token)
	qi := 0
	consecutive := 0
	bonus := 0
	for i, r := range tRunes {
		if r == qRunes[qi] {
			qi++
			consecutive++
			if consecutive > 1 {
				bonus += 3
			}
			if i == 0 || (!unicode.IsLetter(tRunes[i-1]) && !unicode.IsDigit(tRunes[i-1])) {
				bonus += 4
			}
			if qi == len(qRunes) {
				return 20 + min(bonus, 30)
			}
		} else {
			consecutive = 0
		}
	}
	return 0
}

func filterCommandItems(items []CommandItem, query string) []scoredCommand {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		out := make([]scoredCommand, 0, len(items))
		lastGroup := ""
		for i, it := range items {
			showHdr := it.Group != "" && it.Group != lastGroup
			if it.Group != "" {
				lastGroup = it.Group
			}
			out = append(out, scoredCommand{
				key:        commandKey(it, i),
				item:       it,
				score:      1,
				origIdx:    i,
				showHeader: showHdr,
			})
		}
		return out
	}

	tokens := strings.Fields(strings.ToLower(trimmed))
	out := make([]scoredCommand, 0, len(items))
	for i, it := range items {
		total := 0
		matched := true
		for _, tok := range tokens {
			best := scoreToken(it.Title, tok) * 3
			if sc := scoreToken(it.Keywords, tok) * 2; sc > best {
				best = sc
			}
			if sc := scoreToken(it.Group, tok); sc > best {
				best = sc
			}
			if sc := scoreToken(it.Subtitle, tok); sc > best {
				best = sc
			}
			if best == 0 {
				matched = false
				break
			}
			total += best
		}
		if matched {
			out = append(out, scoredCommand{
				key:     commandKey(it, i),
				item:    it,
				score:   total,
				origIdx: i,
			})
		}
	}

	slices.SortStableFunc(out, func(a, b scoredCommand) int {
		if c := cmp.Compare(b.score, a.score); c != 0 {
			return c
		}
		return cmp.Compare(a.origIdx, b.origIdx)
	})
	return out
}

func findNextEnabledCommand(list []scoredCommand, curKey string, delta int) string {
	if len(list) == 0 {
		return ""
	}
	curIdx := -1
	for i, sc := range list {
		if sc.key == curKey {
			curIdx = i
			break
		}
	}
	if curIdx < 0 {
		if delta >= 0 {
			for _, sc := range list {
				if !sc.item.Disabled {
					return sc.key
				}
			}
		} else {
			for i := len(list) - 1; i >= 0; i-- {
				if !list[i].item.Disabled {
					return list[i].key
				}
			}
		}
		return ""
	}

	n := len(list)
	step := 1
	count := delta
	if delta < 0 {
		step = -1
		count = -delta
	}
	idx := curIdx
	if count == 1 {
		for tries := 0; tries < n; tries++ {
			idx = (idx + step + n) % n
			if !list[idx].item.Disabled {
				return list[idx].key
			}
		}
		return curKey
	}
	// Multi-step (PageUp/PageDown): clamp rather than wrap.
	target := curIdx + delta
	if target < 0 {
		target = 0
	} else if target >= n {
		target = n - 1
	}
	for i := target; i >= 0 && i < n; i += step {
		if !list[i].item.Disabled {
			return list[i].key
		}
	}
	for i := target - step; i >= 0 && i < n; i -= step {
		if !list[i].item.Disabled {
			return list[i].key
		}
	}
	return curKey
}

type commandBodyConfig struct {
	query         *ui.Signal[string]
	placeholderFn *ui.Signal[func() string]
	emptyTextFn   *ui.Signal[func() string]
	maxHeight     *ui.Signal[float32]
	onSelect      func(CommandItem)
	onClose       func()
	autoFocus     bool
	footerFn      func()
}

func renderCommandBody(getItems func() []CommandItem, cfg *commandBodyConfig, tokSig ui.Reader[theme.Tokens], locSig ui.Reader[Locale]) *ui.TextInputElement {
	filtered := ui.NewMemoFunc(func() []scoredCommand {
		return filterCommandItems(getItems(), cfg.query.Get())
	}, nil)

	activeKey := ui.NewSignal("").OwnedWrite()
	ensureValidActive := func(list []scoredCommand) {
		cur := activeKey.Peek()
		for _, sc := range list {
			if sc.key == cur && !sc.item.Disabled {
				return
			}
		}
		for _, sc := range list {
			if !sc.item.Disabled {
				activeKey.Set(sc.key)
				return
			}
		}
		activeKey.Set("")
	}
	ui.Effect(func() {
		ensureValidActive(filtered.Get())
	})

	chooseItem := func(it CommandItem) {
		if it.Disabled {
			return
		}
		if cfg.onClose != nil {
			cfg.onClose()
		}
		if it.OnSelect != nil {
			it.OnSelect()
		}
		if cfg.onSelect != nil {
			cfg.onSelect(it)
		}
	}

	var ti *ui.TextInputElement

	// Search header bar.
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(46),
		s.PaddingX(14),
		s.Align(s.Center),
		s.Gap(10),
		s.NoShrink(true),
		s.BorderWidth(0, 0, 1, 0),
		s.Dynamic(func() s.Attr {
			return s.BorderColor(tokSig.Get().BorderSubtle)
		}),
	).Children(func() {
		ui.Icon(IconSearch()).Style(
			s.Width(16),
			s.Height(16),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
		)

		ti = ui.TextInputBase(cfg.query)
		ti.Placeholder(func() string {
			if custom := cfg.placeholderFn.Get()(); custom != "" {
				return custom
			}
			return locSig.Get().CommandPlaceholder
		})
		ti.Label(func() string { return locSig.Get().CommandPalette })
		ti.FocusRing(false)
		ti.Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(s.Fill),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Padding(0),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				return s.Of(s.FontSize(tok.Type.Body+1), s.TextColor(tok.TextPrimary))
			}),
		)
		ti.OnKey(func(ev ui.KeyEvent) bool {
			list := filtered.Peek()
			switch ev.Key {
			case ui.KeyDown:
				if next := findNextEnabledCommand(list, activeKey.Peek(), 1); next != "" {
					activeKey.Set(next)
				}
				return true
			case ui.KeyUp:
				if next := findNextEnabledCommand(list, activeKey.Peek(), -1); next != "" {
					activeKey.Set(next)
				}
				return true
			case ui.KeyPageDown:
				if next := findNextEnabledCommand(list, activeKey.Peek(), 5); next != "" {
					activeKey.Set(next)
				}
				return true
			case ui.KeyPageUp:
				if next := findNextEnabledCommand(list, activeKey.Peek(), -5); next != "" {
					activeKey.Set(next)
				}
				return true
			case ui.KeyEnter:
				cur := activeKey.Peek()
				for _, sc := range list {
					if sc.key == cur && !sc.item.Disabled {
						chooseItem(sc.item)
						return true
					}
				}
				return true
			case ui.KeyEscape:
				if cfg.onClose != nil {
					cfg.onClose()
					return true
				}
				if cfg.query.Peek() != "" {
					cfg.query.Set("")
					return true
				}
			}
			return false
		})

		ui.Show(func() bool { return cfg.query.Get() != "" }, func() {
			IconButton(func() string { return locSig.Get().ClearSearch }, IconClose()).
				Size(SizeSM).
				OnClick(func() {
					cfg.query.Set("")
					ti.Focus()
				})
		})
		ui.Show(func() bool { return cfg.query.Get() == "" && cfg.onClose != nil }, func() {
			Kbd("Esc")
		})
	})

	// Results viewport.
	Scroll().
		Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				mh := cfg.maxHeight.Get()
				if mh <= 0 {
					mh = 320
				}
				return s.MaxHeight(mh)
			}),
		).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6), s.Gap(2)).Children(func() {
				ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Padding(28, 12),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text(func() string {
							if custom := cfg.emptyTextFn.Get()(); custom != "" {
								return custom
							}
							return locSig.Get().NoCommands
						}).Style(s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextSecondary))
						}))
					})
				})
				ui.Show(func() bool { return len(filtered.Get()) > 0 }, func() {
					ui.For(filtered, func(sc scoredCommand) string { return sc.key }, func(sc scoredCommand) {
						if sc.showHeader {
							ui.Text(sc.item.Group).Style(
								s.SingleLine(true),
								s.Padding(6, 10, 3, 10),
								s.FontSize(11),
								s.FontWeight(600),
								s.Dynamic(func() s.Attr { return s.TextColor(tokSig.Get().TextSecondary) }),
							)
						}

						item := sc.item
						key := sc.key
						isActive := ui.NewMemo(func() bool { return !item.Disabled && activeKey.Get() == key })

						row := ui.Row().
							Role(ui.RoleOption).
							Disabled(item.Disabled).
							OnHover(func(over bool) {
								if over && !item.Disabled {
									activeKey.Set(key)
								}
							}).
							OnClick(func() {
								chooseItem(item)
							}).
							Style(
								s.Width(s.Fill),
								s.MinHeight(36),
								s.Padding(6, 10),
								s.Align(s.Center),
								s.Justify(s.SpaceBetween),
								s.Gap(12),
								motion.ColorTransition(),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									bg := s.Transparent
									if isActive.Get() {
										bg = overlayHoverBg(tok)
									}
									cur := s.CursorPointer
									if item.Disabled {
										cur = s.CursorDefault
									}
									return s.Of(
										s.Radius(tok.Radius.Control),
										s.Background(bg),
										s.Cursor(cur),
									)
								}),
							).
							Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Grow(1), s.MinWidth(0)).Children(func() {
									if item.Icon != nil {
										ui.Icon(item.Icon).Style(
											s.Width(15),
											s.Height(15),
											s.NoShrink(true),
											s.Dynamic(func() s.Attr {
												tok := tokSig.Get()
												fg := tok.TextSecondary
												if item.Disabled {
													fg = tok.TextDisabled
												} else if isActive.Get() {
													fg = tok.Accent
												}
												return s.TextColor(fg)
											}),
										)
									}
									ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
										ui.Text(item.Title).Style(
											s.SingleLine(true),
											s.FontWeight(500),
											s.Dynamic(func() s.Attr {
												tok := tokSig.Get()
												fg := tok.TextPrimary
												if item.Disabled {
													fg = tok.TextDisabled
												}
												return s.Of(s.FontSize(tok.Type.Body), s.TextColor(fg))
											}),
										)
										if item.Subtitle != "" {
											ui.Text(item.Subtitle).Style(
												s.SingleLine(true),
												s.Dynamic(func() s.Attr {
													tok := tokSig.Get()
													fg := tok.TextSecondary
													if item.Disabled {
														fg = tok.TextDisabled
													}
													return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(fg))
												}),
											)
										}
									})
								})

								if item.Shortcut != "" {
									Kbd(item.Shortcut)
								}
							})
						_ = row
					})
				})
			})
		})

	if cfg.footerFn != nil {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(8, 12),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(12),
			s.NoShrink(true),
			s.BorderWidth(1, 0, 0, 0),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				return s.Of(s.BorderColor(tok.BorderSubtle), s.Background(tok.BgMuted.Alpha(0.5)))
			}),
		).Children(cfg.footerFn)
	}

	if cfg.autoFocus && ti != nil {
		ti.Focus()
	}
	return ti
}

// CommandPaletteEl configures a modal searchable command palette dialog.
type CommandPaletteEl struct {
	open          *ui.Signal[bool]
	query         *ui.Signal[string]
	placeholderFn *ui.Signal[func() string]
	emptyTextFn   *ui.Signal[func() string]
	width         *ui.Signal[float32]
	maxHeight     *ui.Signal[float32]
	onSelect      func(CommandItem)
	footerFn      func()
}

// CommandPalette renders a modal searchable command launcher while open is true.
// Closing automatically clears the search query.
func CommandPalette[V ui.ListValue[CommandItem]](open *ui.Signal[bool], items V) *CommandPaletteEl {
	getItems := listGetter[CommandItem](items)
	tokSig := theme.Signal()
	locSig := LocaleSignal()

	cp := &CommandPaletteEl{
		open:          open,
		query:         ui.NewSignal(""),
		placeholderFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		emptyTextFn:   ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		width:         ui.NewSignal(float32(540)).OwnedWrite(),
		maxHeight:     ui.NewSignal(float32(340)).OwnedWrite(),
	}

	if open != nil {
		ui.Watch(open.Get, func(isOpen, _ bool) {
			if !isOpen {
				cp.query.Set("")
			}
		})
	}

	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Padding(56, 24, 24, 24),
			s.Justify(s.Start),
			s.Align(s.Center),
			motion.DialogBackdropTransition(),
			s.Dynamic(func() s.Attr {
				scrim := s.RGBA(0, 0, 0, 0.28)
				if tokSig.Get().IsDark {
					scrim = s.RGBA(0, 0, 0, 0.48)
				}
				return s.Background(scrim)
			}),
		)

		applyFrostedPanel(panel, tokSig, 18, 0.90, 0.84, func(tok theme.Tokens) float32 {
			return 12
		})

		panel.Label(func() string { return locSig.Get().CommandPalette }).Style(
			s.MaxWidth(s.Percent(94)),
			s.Radius(12),
			s.Padding(0),
			s.Gap(0),
			s.BorderWidth(1),
			s.Overflow(s.Clip),
			motion.DialogPanelTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				w := cp.width.Get()
				if w <= 0 {
					w = 540
				}
				return s.Of(
					s.Width(w),
					s.Background(s.Transparent),
					s.BorderColor(frostedBorderColor(tok)),
					s.Shadow(s.BoxShadow{Y: 18, Blur: 44, Color: tok.ShadowOverlay}),
				)
			}),
		)

		renderCommandBody(getItems, &commandBodyConfig{
			query:         cp.query,
			placeholderFn: cp.placeholderFn,
			emptyTextFn:   cp.emptyTextFn,
			maxHeight:     cp.maxHeight,
			onSelect: func(it CommandItem) {
				if cp.onSelect != nil {
					cp.onSelect(it)
				}
			},
			onClose: func() {
				if cp.open != nil {
					cp.open.Set(false)
				}
			},
			autoFocus: true,
			footerFn:  cp.footerFn,
		}, tokSig, locSig)
	})

	return cp
}

// Placeholder overrides the search input placeholder.
func (c *CommandPaletteEl) Placeholder(text any) *CommandPaletteEl {
	c.placeholderFn.Set(anyStringGetter(text))
	return c
}

// EmptyText overrides the empty-results message.
func (c *CommandPaletteEl) EmptyText(text any) *CommandPaletteEl {
	c.emptyTextFn.Set(anyStringGetter(text))
	return c
}

// Width sets the modal panel width in DIPs (default 540).
func (c *CommandPaletteEl) Width(w float32) *CommandPaletteEl {
	c.width.Set(w)
	return c
}

// MaxHeight sets the results list max height in DIPs (default 340).
func (c *CommandPaletteEl) MaxHeight(h float32) *CommandPaletteEl {
	c.maxHeight.Set(h)
	return c
}

// OnSelect registers a fallback handler invoked whenever any command is chosen.
func (c *CommandPaletteEl) OnSelect(fn func(CommandItem)) *CommandPaletteEl {
	c.onSelect = fn
	return c
}

// Footer adds an optional bottom hint bar inside the palette.
func (c *CommandPaletteEl) Footer(fn func()) *CommandPaletteEl {
	c.footerFn = fn
	return c
}

// CommandViewEl is an inline, non-modal command palette surface.
type CommandViewEl struct {
	el            ui.Element
	query         *ui.Signal[string]
	placeholderFn *ui.Signal[func() string]
	emptyTextFn   *ui.Signal[func() string]
	maxHeight     *ui.Signal[float32]
	onSelect      func(CommandItem)
}

// CommandView creates an embedded command search list suitable for panels,
// drawers, and inline demos.
func CommandView[V ui.ListValue[CommandItem]](items V) *CommandViewEl {
	getItems := listGetter[CommandItem](items)
	tokSig := theme.Signal()
	locSig := LocaleSignal()

	cv := &CommandViewEl{
		query:         ui.NewSignal(""),
		placeholderFn: ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		emptyTextFn:   ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		maxHeight:     ui.NewSignal(float32(280)).OwnedWrite(),
	}

	cv.el = ui.Column().
		Style(
			s.Width(s.Fill),
			s.BorderWidth(1),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				return s.Of(
					s.Radius(tok.Radius.Container),
					s.Background(tok.BgSurface),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).
		Children(func() {
			renderCommandBody(getItems, &commandBodyConfig{
				query:         cv.query,
				placeholderFn: cv.placeholderFn,
				emptyTextFn:   cv.emptyTextFn,
				maxHeight:     cv.maxHeight,
				onSelect: func(it CommandItem) {
					if cv.onSelect != nil {
						cv.onSelect(it)
					}
				},
			}, tokSig, locSig)
		})

	return cv
}

// Placeholder overrides the search input placeholder.
func (c *CommandViewEl) Placeholder(text any) *CommandViewEl {
	c.placeholderFn.Set(anyStringGetter(text))
	return c
}

// EmptyText overrides the empty-results message.
func (c *CommandViewEl) EmptyText(text any) *CommandViewEl {
	c.emptyTextFn.Set(anyStringGetter(text))
	return c
}

// Width fixes the embedded palette width in DIPs.
func (c *CommandViewEl) Width(w float32) *CommandViewEl {
	c.el.Style(s.Width(w))
	return c
}

// MaxHeight sets the scrollable list maximum height in DIPs (default 280).
func (c *CommandViewEl) MaxHeight(h float32) *CommandViewEl {
	c.maxHeight.Set(h)
	return c
}

// OnSelect registers a callback invoked when any command item is chosen.
func (c *CommandViewEl) OnSelect(fn func(CommandItem)) *CommandViewEl {
	c.onSelect = fn
	return c
}

// Element returns the underlying ui.Element.
func (c *CommandViewEl) Element() ui.Element {
	return c.el
}
