package yui

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

func tagMetrics(sz ControlSize) (h, px, fs, iconDim, gap float32) {
	switch sz {
	case SizeSM:
		return 20, 6, 11, 11, 3.5
	case SizeLG:
		return 28, 10, 13, 14, 5
	default:
		return 24, 8, 12, 12, 4
	}
}

// TagEl is an interactive or dismissible chip sharing Badge's semantic tones.
type TagEl struct {
	el          ui.Element
	tone        *ui.Signal[Tone]
	variant     *ui.Signal[BadgeVariant]
	size        *ui.Signal[ControlSize]
	pill        *ui.Signal[bool]
	closableFn  *ui.Signal[func() bool]
	selectedFn  *ui.Signal[func() bool]
	disabledFn  *ui.Signal[func() bool]
	customCol   *ui.Signal[s.Color]
	hasCustom   *ui.Signal[bool]
	iconFn      *ui.Signal[func() *ui.SVG]
	onCloseFn   func()
	onClickFn   func()
	interactive *ui.Signal[bool]
}

// Tag creates a tag chip displaying text, supporting optional close button and
// clickable selection state.
func Tag[V ui.StringValue](text V) *TagEl {
	tokSig := theme.Signal()
	locSig := LocaleSignal()
	t := &TagEl{
		tone:        ui.NewSignal(ToneNeutral).OwnedWrite(),
		variant:     ui.NewSignal(BadgeSoft).OwnedWrite(),
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		pill:        ui.NewSignal(false).OwnedWrite(),
		closableFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		selectedFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		customCol:   ui.NewSignal(s.Color{}).OwnedWrite(),
		hasCustom:   ui.NewSignal(false).OwnedWrite(),
		iconFn:      ui.NewSignalFunc(func() *ui.SVG { return nil }, nil).OwnedWrite(),
		interactive: ui.NewSignal(false).OwnedWrite(),
	}

	disabled := ui.NewMemo(func() bool { return t.disabledFn.Get()() })
	selected := ui.NewMemo(func() bool { return t.selectedFn.Get()() })
	closable := ui.NewMemo(func() bool { return t.closableFn.Get()() })

	palette := ui.NewMemo(func() tagBadgePalette {
		tok := tokSig.Get()
		tone := t.tone.Get()
		variant := t.variant.Get()
		if selected.Get() {
			variant = BadgeSolid
			if tone == ToneNeutral {
				tone = ToneAccent
			}
		}
		pal := resolveTagBadgePalette(tok, tone, variant, t.customCol.Get(), t.hasCustom.Get())
		if disabled.Get() {
			pal.fg = tok.TextDisabled
			pal.bg = tok.BgMuted
			if pal.bw > 0 {
				pal.border = tok.BorderSubtle
			}
		}
		return pal
	})

	t.el = ui.Row().
		Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				h, px, _, _, gap := tagMetrics(t.size.Get())
				rad := float32(6)
				if t.pill.Get() {
					rad = h / 2
				}
				pal := palette.Get()
				bc := pal.border
				if pal.bw == 0 {
					bc = s.Transparent
				}
				padR := px
				if closable.Get() {
					padR = max(px-3, 3)
				}
				attrs := s.Of(
					s.Height(h),
					s.Padding(0, padR, 0, px),
					s.Gap(gap),
					s.Radius(rad),
					s.Background(pal.bg),
					s.BorderWidth(pal.bw),
					s.BorderColor(bc),
				)
				if t.interactive.Get() && !disabled.Get() {
					return s.Of(attrs, s.Cursor(s.CursorPointer), s.Hover(s.BorderColor(tok.BorderStrong)))
				}
				return attrs
			}),
		).
		OnClick(func() {
			if t.onClickFn != nil && !disabled.Peek() {
				t.onClickFn()
			}
		}).
		Children(func() {
			ui.Show(func() bool { return t.iconFn.Get()() != nil }, func() {
				ui.Icon(func() *ui.SVG { return t.iconFn.Get()() }).Style(
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						_, _, _, iconDim, _ := tagMetrics(t.size.Get())
						return s.Of(s.Width(iconDim), s.Height(iconDim), s.TextColor(palette.Get().fg))
					}),
				)
			})

			ui.Text(text).Style(
				s.SingleLine(true),
				s.FontWeight(500),
				s.Dynamic(func() s.Attr {
					_, _, fs, _, _ := tagMetrics(t.size.Get())
					return s.Of(s.FontSize(fs), s.TextColor(palette.Get().fg))
				}),
			)

			ui.Show(closable, func() {
				ui.ButtonBase().
					TabStop(false).
					Disabled(disabled).
					Label(func() string { return locSig.Get().RemoveTag }).
					OnClick(func() {
						if t.onCloseFn != nil && !disabled.Peek() {
							t.onCloseFn()
						}
					}).
					Style(
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
						s.Origin(0.5, 0.5),
						motion.ColorTransition(),
						ui.Animate(&ui.Transition{Animation: motion.Press, Pose: true}),
						s.Dynamic(func() s.Attr {
							_, _, _, iconDim, _ := tagMetrics(t.size.Get())
							d := iconDim + 4
							return s.Of(
								s.Width(d),
								s.Height(d),
								s.Radius(d/2),
								s.Background(s.Transparent),
								s.Hover(s.Background(palette.Get().fg.Alpha(0.14))),
								s.Pressed(s.Scale(0.86)),
							)
						}),
					).
					Children(func() {
						ui.Icon(IconClose()).Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								_, _, _, iconDim, _ := tagMetrics(t.size.Get())
								d := max(iconDim-2, 9)
								return s.Of(s.Width(d), s.Height(d), s.TextColor(palette.Get().fg.Alpha(0.82)))
							}),
						)
					})
			})
		})

	return t
}

// Tone sets the semantic color tone of the tag.
func (t *TagEl) Tone(tone Tone) *TagEl {
	t.tone.Set(tone)
	return t
}

// Variant selects soft, solid, or outline styling.
func (t *TagEl) Variant(v BadgeVariant) *TagEl {
	t.variant.Set(v)
	return t
}

// Size sets the tag height and typography preset.
func (t *TagEl) Size(sz ControlSize) *TagEl {
	t.size.Set(sz)
	return t
}

// Pill switches the tag corner radius to a full pill shape.
func (t *TagEl) Pill() *TagEl {
	t.pill.Set(true)
	return t
}

// Icon mounts a leading SVG icon before the tag text.
func (t *TagEl) Icon(icon any) *TagEl {
	t.iconFn.Set(svgGetter(icon))
	return t
}

// Color overrides the accent and text color with a custom color.
func (t *TagEl) Color(c s.Color) *TagEl {
	t.customCol.Set(c)
	t.hasCustom.Set(c.IsSet())
	return t
}

// Closable shows or hides the dismiss (×) button.
func (t *TagEl) Closable(on any) *TagEl {
	t.closableFn.Set(anyBoolGetter(on))
	return t
}

// Selected toggles active highlight styling (useful for filterable tags).
func (t *TagEl) Selected(sel any) *TagEl {
	t.selectedFn.Set(anyBoolGetter(sel))
	return t
}

// Disabled disables click and close callbacks and dims the tag.
func (t *TagEl) Disabled(d any) *TagEl {
	t.disabledFn.Set(anyBoolGetter(d))
	return t
}

// OnClose registers a callback invoked when the close button is clicked.
func (t *TagEl) OnClose(fn func()) *TagEl {
	t.onCloseFn = fn
	t.closableFn.Set(func() bool { return true })
	return t
}

// OnClick registers a callback invoked when the tag is clicked.
func (t *TagEl) OnClick(fn func()) *TagEl {
	t.onClickFn = fn
	t.interactive.Set(fn != nil)
	return t
}

// Element returns the underlying ui.Element.
func (t *TagEl) Element() ui.Element {
	return t.el
}

// TagGroupEl is a wrapped display container for a collection of tags, with
// optional max-visible overflow folding (+N), scrollable height cap, and border.
type TagGroupEl struct {
	root       ui.Element
	tone       *ui.Signal[Tone]
	toneFn     func(tag string) Tone
	variant    *ui.Signal[BadgeVariant]
	size       *ui.Signal[ControlSize]
	pill       *ui.Signal[bool]
	closable   *ui.Signal[bool]
	bordered   *ui.Signal[bool]
	maxVisible *ui.Signal[int]
	maxHeight  *ui.Signal[float32]
	emptyFn    *ui.Signal[func() string]
	onRemoveFn  func(tag string)
	onClickFn   func(tag string)
	trailingFn  func()
	trailingSeq *ui.Signal[int]
}

// TagGroup creates a wrapped tag display showcase bound to items.
func TagGroup[V ui.ListValue[string]](items V) *TagGroupEl {
	getItems := listGetter[string](items)
	tokSig := theme.Signal()
	locSig := LocaleSignal()
	expanded := ui.NewSignal(false)

	tg := &TagGroupEl{
		tone:       ui.NewSignal(ToneNeutral).OwnedWrite(),
		variant:    ui.NewSignal(BadgeSoft).OwnedWrite(),
		size:       ui.NewSignal(SizeMD).OwnedWrite(),
		pill:       ui.NewSignal(false).OwnedWrite(),
		closable:   ui.NewSignal(false).OwnedWrite(),
		bordered:   ui.NewSignal(false).OwnedWrite(),
		maxVisible: ui.NewSignal(0).OwnedWrite(),
		maxHeight:   ui.NewSignal(float32(0)).OwnedWrite(),
		emptyFn:     ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		trailingSeq: ui.NewSignal(0).OwnedWrite(),
	}

	visibleItems := ui.NewMemoFunc(func() []string {
		all := getItems()
		mv := tg.maxVisible.Get()
		if mv <= 0 || expanded.Get() || len(all) <= mv {
			return all
		}
		return all[:mv]
	}, slices.Equal)
	hiddenItems := ui.NewMemoFunc(func() []string {
		all := getItems()
		mv := tg.maxVisible.Get()
		if mv <= 0 || expanded.Get() || len(all) <= mv {
			return nil
		}
		return all[mv:]
	}, slices.Equal)

	renderRow := func() {
		ui.Row().
			Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(6)).
			Children(func() {
				ui.Show(func() bool { return len(getItems()) == 0 && tg.emptyFn.Get()() != "" }, func() {
					ui.Text(func() string { return tg.emptyFn.Get()() }).Style(
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextDisabled))
						}),
					)
				})

				ui.For(visibleItems, func(s string) string { return s }, func(label string) {
					item := Tag(label)
					if tg.toneFn != nil {
						item.Tone(tg.toneFn(label))
					} else {
						item.Tone(tg.tone.Peek())
					}
					ui.Effect(func() {
						item.Variant(tg.variant.Get())
						item.Size(tg.size.Get())
						if tg.toneFn == nil {
							item.Tone(tg.tone.Get())
						}
					})
					if tg.pill.Peek() {
						item.Pill()
					}
					item.Closable(tg.closable)
					if tg.onRemoveFn != nil {
						item.OnClose(func() { tg.onRemoveFn(label) })
					}
					if tg.onClickFn != nil {
						item.OnClick(func() { tg.onClickFn(label) })
					}
				})

				ui.Show(func() bool { return len(hiddenItems.Get()) > 0 }, func() {
					more := Tag(func() string {
						n := len(hiddenItems.Get())
						return locSig.Get().FormatMoreTags(n)
					}).Variant(BadgeOutline).Tone(ToneNeutral).OnClick(func() {
						expanded.Set(true)
					})
					ui.Effect(func() {
						more.Size(tg.size.Get())
					})
					if tg.pill.Peek() {
						more.Pill()
					}
					Tooltip(more.Element(), func() string {
						return strings.Join(hiddenItems.Get(), ", ")
					})
				})

				ui.DynamicOn(tg.trailingSeq.Get, func(seq int) {
					if seq > 0 && tg.trailingFn != nil {
						tg.trailingFn()
					}
				})
			})
	}

	tg.root = ui.Column().
		Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if !tg.bordered.Get() {
					return s.Of(s.Background(s.Transparent), s.BorderWidth(0), s.Padding(0))
				}
				return s.Of(
					s.Background(tok.BgSurface),
					s.BorderWidth(1),
					s.BorderColor(tok.BorderSubtle),
					s.Radius(tok.Radius.Container),
					s.Padding(10),
				)
			}),
		).
		Children(func() {
			sc := Scroll()
			sc.Style(
				s.Width(s.Fill),
				s.Dynamic(func() s.Attr {
					mh := tg.maxHeight.Get()
					if mh > 0 {
						return s.MaxHeight(mh)
					}
					return s.Attr{}
				}),
			).Children(renderRow)
		})

	return tg
}

// Tone sets the default semantic tone for all tags in the group.
func (tg *TagGroupEl) Tone(t Tone) *TagGroupEl {
	tg.tone.Set(t)
	return tg
}

// ToneFunc assigns a per-tag semantic tone.
func (tg *TagGroupEl) ToneFunc(fn func(tag string) Tone) *TagGroupEl {
	tg.toneFn = fn
	return tg
}

// Variant sets the visual variant for all tags.
func (tg *TagGroupEl) Variant(v BadgeVariant) *TagGroupEl {
	tg.variant.Set(v)
	return tg
}

// Size sets the size preset for all tags.
func (tg *TagGroupEl) Size(sz ControlSize) *TagGroupEl {
	tg.size.Set(sz)
	return tg
}

// Pill renders all tags with pill rounding.
func (tg *TagGroupEl) Pill() *TagGroupEl {
	tg.pill.Set(true)
	return tg
}

// Closable shows a close button on each tag.
func (tg *TagGroupEl) Closable(on bool) *TagGroupEl {
	tg.closable.Set(on)
	return tg
}

// Bordered wraps the group in an opaque card-like bordered surface.
func (tg *TagGroupEl) Bordered(b bool) *TagGroupEl {
	tg.bordered.Set(b)
	return tg
}

// MaxVisible limits how many tags are shown before collapsing the rest into a +N chip.
func (tg *TagGroupEl) MaxVisible(n int) *TagGroupEl {
	tg.maxVisible.Set(n)
	return tg
}

// MaxHeight caps the scrollable height of the tag group viewport in DIPs.
func (tg *TagGroupEl) MaxHeight(px float32) *TagGroupEl {
	tg.maxHeight.Set(px)
	return tg
}

// EmptyText displays muted placeholder text when items is empty.
func (tg *TagGroupEl) EmptyText(t any) *TagGroupEl {
	tg.emptyFn.Set(anyStringGetter(t))
	return tg
}

// OnRemove registers a callback invoked when a tag's close button is clicked.
func (tg *TagGroupEl) OnRemove(fn func(tag string)) *TagGroupEl {
	tg.onRemoveFn = fn
	tg.closable.Set(fn != nil)
	return tg
}

// OnClick registers a callback invoked when a tag is clicked.
func (tg *TagGroupEl) OnClick(fn func(tag string)) *TagGroupEl {
	tg.onClickFn = fn
	return tg
}

// Trailing renders custom inline controls (such as an "+ Add" button) after the tags.
func (tg *TagGroupEl) Trailing(fn func()) *TagGroupEl {
	tg.trailingFn = fn
	tg.trailingSeq.Set(tg.trailingSeq.Peek() + 1)
	return tg
}

// Element returns the root container ui.Element.
func (tg *TagGroupEl) Element() ui.Element {
	return tg.root
}

// TagInputEl is an editable multi-tag input field with wrapped chips, keyboard
// deletion, paste splitting, validation, and optional autocomplete suggestions.
type TagInputEl struct {
	box          ui.Element
	ti           *ui.TextInputElement
	tags         *ui.Signal[[]string]
	draft        *ui.Signal[string]
	size         *ui.Signal[ControlSize]
	tone         *ui.Signal[Tone]
	disabledFn   *ui.Signal[func() bool]
	invalidFn    *ui.Signal[func() bool]
	placeholder  *ui.Signal[func() string]
	labelFn      *ui.Signal[func() string]
	suggestFn    *ui.Signal[func() []string]
	allowCustom    *ui.Signal[bool]
	allowDup       *ui.Signal[bool]
	swallowOutside *ui.Signal[bool]
	maxTags        *ui.Signal[int]
	delimiters   []rune
	validateFn   func(string) bool
	onChangeFn   func([]string)
	onAddFn      func(string)
	onRemoveFn   func(string)
	disabled     *ui.Memo[bool]
	invalid      *ui.Memo[bool]
}

// TagInput creates a multi-tag input field bound to tags.
func TagInput(tags *ui.Signal[[]string]) *TagInputEl {
	locSig := LocaleSignal()
	tokSig := theme.Signal()
	draft := ui.NewSignal("")
	popOpen := ui.NewSignal(false)
	highlightIdx := ui.NewSignal(0)
	userNavigated := ui.NewSignal(false)

	ti := &TagInputEl{
		tags:        tags,
		draft:       draft,
		size:        ui.NewSignal(SizeMD).OwnedWrite(),
		tone:        ui.NewSignal(ToneNeutral).OwnedWrite(),
		disabledFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		invalidFn:   ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		placeholder: ui.NewSignalFunc(func() string { return locSig.Get().AddTagPlaceholder }, nil).OwnedWrite(),
		labelFn:     ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		suggestFn:   ui.NewSignalFunc(func() []string { return nil }, nil).OwnedWrite(),
		allowCustom:    ui.NewSignal(true).OwnedWrite(),
		allowDup:       ui.NewSignal(false).OwnedWrite(),
		swallowOutside: ui.NewSignal(false).OwnedWrite(),
		maxTags:        ui.NewSignal(0).OwnedWrite(),
		delimiters:  []rune{',', '，'},
	}
	ti.disabled = ui.NewMemo(func() bool { return ti.disabledFn.Get()() })
	ti.invalid = ui.NewMemo(func() bool { return ti.invalidFn.Get()() })

	currentTags := func() []string {
		if tags == nil {
			return nil
		}
		return tags.Get()
	}
	peekTags := func() []string {
		if tags == nil {
			return nil
		}
		return tags.Peek()
	}

	isDelim := func(r rune) bool {
		for _, d := range ti.delimiters {
			if r == d {
				return true
			}
		}
		return false
	}

	splitDelims := func(raw string) []string {
		return strings.FieldsFunc(raw, func(r rune) bool {
			return r == '\n' || r == '\r' || isDelim(r)
		})
	}

	filteredSuggestions := ui.NewMemoFunc(func() []string {
		src := ti.suggestFn.Get()()
		if len(src) == 0 {
			return nil
		}
		q := strings.ToLower(strings.TrimSpace(draft.Get()))
		cur := currentTags()
		var prefix, contains []string
		for _, cand := range src {
			if !ti.allowDup.Get() && slices.Contains(cur, cand) {
				continue
			}
			lc := strings.ToLower(cand)
			if q == "" || strings.HasPrefix(lc, q) {
				prefix = append(prefix, cand)
			} else if strings.Contains(lc, q) {
				contains = append(contains, cand)
			}
		}
		return append(prefix, contains...)
	}, slices.Equal)

	addTag := func(raw string) bool {
		if ti.disabled.Peek() || tags == nil {
			return false
		}
		val := strings.TrimSpace(raw)
		if val == "" {
			return false
		}
		cur := peekTags()
		if m := ti.maxTags.Peek(); m > 0 && len(cur) >= m {
			return false
		}
		if !ti.allowDup.Peek() && slices.Contains(cur, val) {
			return false
		}
		if ti.validateFn != nil && !ti.validateFn(val) {
			return false
		}
		next := append(slices.Clone(cur), val)
		tags.Set(next)
		if ti.onAddFn != nil {
			ti.onAddFn(val)
		}
		if ti.onChangeFn != nil {
			ti.onChangeFn(next)
		}
		return true
	}

	removeTag := func(target string) {
		if ti.disabled.Peek() || tags == nil {
			return
		}
		cur := peekTags()
		idx := slices.Index(cur, target)
		if idx < 0 {
			return
		}
		next := append(slices.Clone(cur[:idx]), cur[idx+1:]...)
		tags.Set(next)
		if ti.onRemoveFn != nil {
			ti.onRemoveFn(target)
		}
		if ti.onChangeFn != nil {
			ti.onChangeFn(next)
		}
	}

	removeLast := func() {
		if ti.disabled.Peek() || tags == nil {
			return
		}
		cur := peekTags()
		if len(cur) == 0 {
			return
		}
		last := cur[len(cur)-1]
		next := slices.Clone(cur[:len(cur)-1])
		tags.Set(next)
		if ti.onRemoveFn != nil {
			ti.onRemoveFn(last)
		}
		if ti.onChangeFn != nil {
			ti.onChangeFn(next)
		}
	}

	commitDraft := func(fromSuggestion bool) {
		sugs := filteredSuggestions.Peek()
		if fromSuggestion && popOpen.Peek() && len(sugs) > 0 {
			hi := highlightIdx.Peek()
			if hi < 0 || hi >= len(sugs) {
				hi = 0
			}
			if addTag(sugs[hi]) {
				draft.Set("")
				highlightIdx.Set(0)
			}
			return
		}
		val := strings.TrimSpace(draft.Peek())
		if val == "" {
			return
		}
		if !ti.allowCustom.Peek() {
			if len(sugs) > 0 && strings.EqualFold(sugs[0], val) {
				if addTag(sugs[0]) {
					draft.Set("")
				}
			}
			return
		}
		if addTag(val) {
			draft.Set("")
		}
	}

	ti.box = ui.Row()
	ti.box.
		Disabled(ti.disabled).
		Style(
			s.Wrap(true),
			s.Align(s.Center),
			s.BorderWidth(1),
			s.Gap(5),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				sz := ti.size.Get()
				minH := controlHeight(tok, sz)
				dis := ti.disabled.Get()
				inv := ti.invalid.Get()
				foc := ti.box.FocusWithin()

				bg := tok.BgSurface
				border := tok.BorderSubtle
				cur := s.CursorText
				if dis {
					bg = tok.BgMuted
					cur = s.CursorDefault
				} else if inv {
					border = tok.Danger
				} else if foc {
					border = tok.Accent
				}
				base := s.Of(
					s.MinHeight(minH),
					s.Padding(4, 8),
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderColor(border),
					s.Cursor(cur),
				)
				if dis || inv || foc {
					return base
				}
				return s.Of(base, s.Hover(s.BorderColor(tok.BorderStrong)))
			}),
		).
		OnClick(func() {
			if !ti.disabled.Peek() && ti.ti != nil {
				ti.ti.Focus()
				if len(ti.suggestFn.Peek()()) > 0 {
					popOpen.Set(true)
				}
			}
		}).
		Children(func() {
			ui.For(currentTags, func(s string) string { return s }, func(label string) {
				chip := Tag(label).Disabled(ti.disabled).Closable(true).OnClose(func() {
					removeTag(label)
					if ti.ti != nil && !ti.disabled.Peek() {
						ti.ti.Focus()
					}
				})
				chip.Element().Style(motion.TagChipTransition())
				ui.Effect(func() {
					chip.Tone(ti.tone.Get())
					sz := ti.size.Get()
					switch sz {
					case SizeLG:
						chip.Size(SizeMD)
					default:
						chip.Size(SizeSM)
					}
				})
			})

			ti.ti = ui.TextInputBase(draft)
			ti.ti.
				FocusRing(false).
				Disabled(ti.disabled).
				Label(func() string { return ti.labelFn.Get()() }).
				Placeholder(func() string {
					if len(currentTags()) > 0 {
						return ""
					}
					return ti.placeholder.Get()()
				})
			ti.ti.OnChange(func() {
				raw := draft.Peek()
				if strings.ContainsFunc(raw, isDelim) {
					parts := splitDelims(raw)
					for _, p := range parts {
						addTag(p)
					}
					draft.Set("")
				}
				highlightIdx.Set(0)
				userNavigated.Set(false)
				if len(ti.suggestFn.Peek()()) > 0 && ti.ti.Focused() {
					popOpen.Set(true)
				}
			})
			ti.ti.OnPaste(func(text string) bool {
				if ti.disabled.Peek() {
					return false
				}
				if strings.ContainsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' || isDelim(r) }) {
					for _, p := range splitDelims(text) {
						addTag(p)
					}
					return true
				}
				return false
			})
			ti.ti.OnTextKey(func(ev ui.TextKey) bool {
				if ti.disabled.Peek() {
					return false
				}
				switch ev.Key {
				case ui.KeyEnter:
					if userNavigated.Peek() && popOpen.Peek() && len(filteredSuggestions.Peek()) > 0 {
						commitDraft(true)
						userNavigated.Set(false)
						return true
					}
					commitDraft(false)
					userNavigated.Set(false)
					return true
				case ui.KeyBackspace:
					if draft.Peek() == "" {
						removeLast()
						return true
					}
				case ui.KeyDown:
					sugs := filteredSuggestions.Peek()
					if len(sugs) > 0 {
						if !popOpen.Peek() {
							popOpen.Set(true)
							highlightIdx.Set(0)
						} else if userNavigated.Peek() {
							highlightIdx.Set((highlightIdx.Peek() + 1) % len(sugs))
						} else {
							highlightIdx.Set(0)
						}
						userNavigated.Set(true)
						return true
					}
				case ui.KeyUp:
					sugs := filteredSuggestions.Peek()
					if popOpen.Peek() && len(sugs) > 0 {
						n := len(sugs)
						highlightIdx.Set((highlightIdx.Peek() - 1 + n) % n)
						userNavigated.Set(true)
						return true
					}
				case ui.KeyEscape:
					if popOpen.Peek() {
						popOpen.Set(false)
						userNavigated.Set(false)
						return true
					}
				}
				return false
			})
			ti.ti.OnFocus(func(foc bool) {
				if foc {
					if len(ti.suggestFn.Peek()()) > 0 {
						popOpen.Set(true)
					}
				} else {
					popOpen.Set(false)
				}
			})
			ti.ti.Style(
				s.Grow(1),
				s.MinWidth(72),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					h := controlHeight(tok, ti.size.Get()) - 10
					if h < 20 {
						h = 20
					}
					fg := tok.TextPrimary
					if ti.disabled.Get() {
						fg = tok.TextDisabled
					}
					return s.Of(
						s.Height(h),
						s.FontSize(controlFontSize(tok, ti.size.Get())),
						s.TextColor(fg),
						s.PlaceholderColor(tok.TextDisabled),
					)
				}),
			)
		})

	// Suggestion autocomplete popover
	ui.DynamicOn(ti.swallowOutside.Get, func(swallow bool) {
		ui.PopoverBase(ti.box, popOpen, func(panel ui.Element) {
			applyFrostedPanel(panel, tokSig, 14, 0.84, 0.78, func(tok theme.Tokens) float32 {
				return tok.Radius.Container
			})
			panel.Style(
				s.MinWidth(180),
				s.MaxHeight(220),
				s.Padding(4),
				s.Gap(2),
				s.BorderWidth(1),
				s.Overflow(s.ClipY),
				motion.DynamicOverlayTransition(),
				s.Dynamic(func() s.Attr {
					tok := tokSig.Get()
					return s.Of(
						s.Radius(tok.Radius.Container),
						s.Background(s.Transparent),
						s.BorderColor(frostedBorderColor(tok)),
						s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: tok.ShadowSubtle}),
					)
				}),
			).Children(func() {
				Scroll().Style(s.Width(s.Fill), s.MaxHeight(210)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						ui.Show(func() bool { return len(filteredSuggestions.Get()) == 0 }, func() {
							ui.Text(func() string { return locSig.Get().NoMatchingTags }).Style(
								s.Padding(6, 10),
								ui.Animate(&ui.Transition{
									Animation: ui.Animation{
										Duration: 150 * time.Millisecond,
										Ease:     ui.EaseOut,
									},
									ExitDuration: 100 * time.Millisecond,
									ExitEase:     ui.EaseOut,
									Opacity:      true,
								}),
								s.Enter(s.Opacity(0)),
								s.Exit(s.Opacity(0)),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextDisabled))
								}),
							)
						})
						ui.For(filteredSuggestions, func(s string) string { return s }, func(opt string) {
							ui.ButtonBase().
								TabStop(false).
								KeepFocus().
								OnClick(func() {
									if addTag(opt) {
										draft.Set("")
										highlightIdx.Set(0)
										userNavigated.Set(false)
										if ti.ti != nil {
											ti.ti.Focus()
										}
									}
								}).
								Style(
									s.Width(s.Fill),
									s.Height(28),
									s.PaddingX(8),
									s.Align(s.Center),
									s.Justify(s.Start),
									s.Cursor(s.CursorPointer),
									ui.Animate(&ui.Transition{
										Animation: ui.Animation{
											Duration: 150 * time.Millisecond,
											Ease:     ui.EaseOut,
										},
										ExitDuration: 130 * time.Millisecond,
										ExitEase:     ui.EaseOut,
										Opacity:      true,
										Colors:       true,
									}),
									s.Enter(s.Collapse(true), s.Opacity(0)),
									s.Exit(s.Collapse(true), s.Opacity(0)),
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										sugs := filteredSuggestions.Get()
										hi := highlightIdx.Get()
										active := userNavigated.Get() && hi >= 0 && hi < len(sugs) && sugs[hi] == opt
										hoverBg := overlayHoverBg(tok)
										bg := s.Transparent
										if active {
											bg = hoverBg
										}
										return s.Of(
											s.Radius(tok.Radius.Control),
											s.Background(bg),
											s.Hover(s.Background(hoverBg)),
										)
									}),
								).
								Children(func() {
									ui.Text(opt).Style(
										s.SingleLine(true),
										s.Dynamic(func() s.Attr {
											tok := tokSig.Get()
											return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
										}),
									)
								})
						})
					})
				})
			})
		}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4, SwallowOutside: swallow})
	})

	return ti
}

// Suggestions sets autocomplete suggestion candidates (slice, func, signal, or memo).
func (ti *TagInputEl) Suggestions(sugs any) *TagInputEl {
	switch x := sugs.(type) {
	case []string:
		ti.suggestFn.Set(func() []string { return x })
	case func() []string:
		if x != nil {
			ti.suggestFn.Set(x)
		}
	case interface{ Get() []string }:
		if !isNilAny(x) {
			ti.suggestFn.Set(x.Get)
		}
	}
	return ti
}

// AllowCustom controls whether users may add freeform tags outside Suggestions.
func (ti *TagInputEl) AllowCustom(allow bool) *TagInputEl {
	ti.allowCustom.Set(allow)
	return ti
}

// AllowDuplicates controls whether duplicate tag strings are permitted.
func (ti *TagInputEl) AllowDuplicates(allow bool) *TagInputEl {
	ti.allowDup.Set(allow)
	return ti
}

// SwallowOutside controls whether a press outside the suggestion popover that
// dismisses it is swallowed instead of passing through (defaults to false).
func (ti *TagInputEl) SwallowOutside(swallow bool) *TagInputEl {
	ti.swallowOutside.Set(swallow)
	return ti
}

// MaxTags caps the total number of tags (0 means unlimited).
func (ti *TagInputEl) MaxTags(n int) *TagInputEl {
	ti.maxTags.Set(n)
	return ti
}

// Validate registers a predicate that rejects tags returning false.
func (ti *TagInputEl) Validate(fn func(string) bool) *TagInputEl {
	ti.validateFn = fn
	return ti
}

// Delimiters overrides the rune delimiters that split input/paste into tags.
func (ti *TagInputEl) Delimiters(runes ...rune) *TagInputEl {
	if len(runes) > 0 {
		ti.delimiters = runes
	}
	return ti
}

// Size sets the minimum height and typography preset.
func (ti *TagInputEl) Size(sz ControlSize) *TagInputEl {
	ti.size.Set(sz)
	return ti
}

// Tone sets the semantic tone of the rendered tag chips.
func (ti *TagInputEl) Tone(t Tone) *TagInputEl {
	ti.tone.Set(t)
	return ti
}

// Placeholder sets the placeholder shown when no tags are present.
func (ti *TagInputEl) Placeholder(p any) *TagInputEl {
	ti.placeholder.Set(anyStringGetter(p))
	return ti
}

// Label sets the accessibility label of the inner text input.
func (ti *TagInputEl) Label(l any) *TagInputEl {
	ti.labelFn.Set(anyStringGetter(l))
	return ti
}

// Disabled disables editing and chip removal.
func (ti *TagInputEl) Disabled(d any) *TagInputEl {
	ti.disabledFn.Set(anyBoolGetter(d))
	return ti
}

// Invalid highlights the container with a danger border.
func (ti *TagInputEl) Invalid(inv any) *TagInputEl {
	ti.invalidFn.Set(anyBoolGetter(inv))
	return ti
}

// Width fixes the tag input width in DIPs.
func (ti *TagInputEl) Width(w float32) *TagInputEl {
	ti.box.Style(s.Width(w))
	return ti
}

// FillWidth stretches the tag input to fill its parent width.
func (ti *TagInputEl) FillWidth() *TagInputEl {
	ti.box.Style(s.Width(s.Fill))
	return ti
}

// OnChange registers a callback invoked whenever tags are added or removed.
func (ti *TagInputEl) OnChange(fn func([]string)) *TagInputEl {
	ti.onChangeFn = fn
	return ti
}

// OnAdd registers a callback invoked when a tag is added.
func (ti *TagInputEl) OnAdd(fn func(string)) *TagInputEl {
	ti.onAddFn = fn
	return ti
}

// OnRemove registers a callback invoked when a tag is removed.
func (ti *TagInputEl) OnRemove(fn func(string)) *TagInputEl {
	ti.onRemoveFn = fn
	return ti
}

// Element returns the root container ui.Element.
func (ti *TagInputEl) Element() ui.Element {
	return ti.box
}
