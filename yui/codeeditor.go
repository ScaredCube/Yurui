package yui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
)

// CodeLang selects the syntax highlighting mode for CodeEditor and CodeView.
type CodeLang uint8

const (
	// LangJSON highlights JSON keys, strings, numbers, booleans, null, and punctuation.
	LangJSON CodeLang = iota
	// LangHTTP highlights HTTP request/status lines, header keys/values, and JSON bodies.
	LangHTTP
	// LangCode highlights Go / JS / C-like code comments, strings, numbers, and keywords.
	LangCode
	// LangPlain displays monospace text without syntax coloring.
	LangPlain
)

func (l CodeLang) label() string {
	switch l {
	case LangJSON:
		return "JSON"
	case LangHTTP:
		return "HTTP"
	case LangCode:
		return "CODE"
	default:
		return "TEXT"
	}
}

// CodeEditorEl is a themed monospace code editor / viewer with syntax
// highlighting, smart bracket/quote completion, auto-indentation, JSON
// validation/formatting, and one-click clipboard copy.
type CodeEditorEl struct {
	root       ui.Element
	scroll     ui.Element
	ed         *ui.TextAreaElement
	lang       CodeLang
	value      *ui.Signal[string]
	readOnlyFn *ui.Signal[func() bool]
	disabledFn *ui.Signal[func() bool]
	invalidFn  *ui.Signal[func() bool]
	hideHeader *ui.Signal[bool]
	titleFn    *ui.Signal[func() string]
	placeFn    *ui.Signal[func() string]
	readOnly   *ui.Memo[bool]
	disabled   *ui.Memo[bool]
	invalid    *ui.Memo[bool]
	validJSON  *ui.Memo[bool]
}

// CodeEditor creates an editable code editor bound to value for the given language.
func CodeEditor(value *ui.Signal[string], lang CodeLang) *CodeEditorEl {
	if value == nil {
		value = ui.NewSignal("")
	}
	return newCodeEditor(value, lang, false)
}

// CodeView creates a read-only syntax-highlighted code viewer with Copy support.
func CodeView[V ui.StringValue](code V, lang CodeLang) *CodeEditorEl {
	getCode, reactive := stringGetterReactive(code)
	val := ui.NewSignal(ui.Untrack(getCode)).OwnedWrite()
	if reactive {
		ui.Watch(getCode, func(v, _ string) {
			val.Set(v)
		})
	}
	return newCodeEditor(val, lang, true)
}

func newCodeEditor(value *ui.Signal[string], lang CodeLang, defaultReadOnly bool) *CodeEditorEl {
	ce := &CodeEditorEl{
		lang:       lang,
		value:      value,
		readOnlyFn: ui.NewSignalFunc(func() bool { return defaultReadOnly }, nil).OwnedWrite(),
		disabledFn: ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		invalidFn:  ui.NewSignalFunc(func() bool { return false }, nil).OwnedWrite(),
		hideHeader: ui.NewSignal(false).OwnedWrite(),
		titleFn:    ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
		placeFn:    ui.NewSignalFunc(func() string { return "" }, nil).OwnedWrite(),
	}
	tokSig := theme.Signal()
	ce.readOnly = ui.NewMemo(func() bool { return defaultReadOnly || ce.readOnlyFn.Get()() })
	ce.disabled = ui.NewMemo(func() bool { return ce.disabledFn.Get()() })
	ce.invalid = ui.NewMemo(func() bool { return ce.invalidFn.Get()() })
	ce.validJSON = ui.NewMemo(func() bool {
		if lang != LangJSON {
			return true
		}
		txt := value.Get()
		if strings.TrimSpace(txt) == "" {
			return true
		}
		return json.Valid([]byte(txt))
	})

	copied := ui.NewSignal(false)
	var copyCancel func()
	ui.OnCleanup(func() {
		if copyCancel != nil {
			copyCancel()
			copyCancel = nil
		}
	})

	formatDisabled := ui.NewMemo(func() bool {
		return ce.readOnly.Get() || ce.disabled.Get()
	})

	var selfEditing bool
	var skipAutoOnce bool
	var handlingUserChange bool
	prevRunes := []rune(value.Peek())

	ce.root = ui.Column()
	ce.root.
		Style(
			s.Width(s.Fill),
			s.MinHeight(120),
			s.BorderWidth(1),
			s.Overflow(s.Clip),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				dis := ce.disabled.Get()
				inv := ce.invalid.Get()
				ro := ce.readOnly.Get()
				foc := ce.root.FocusWithin()

				bg := tok.BgSurface
				border := tok.BorderSubtle
				if dis {
					bg = tok.BgMuted
				} else if inv {
					border = tok.Danger
				} else if foc {
					border = tok.Accent
				}
				if ro && !dis {
					bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.35)
				}
				attrs := s.Of(
					s.Radius(tok.Radius.Container),
					s.Background(bg),
					s.BorderColor(border),
				)
				if dis || inv || foc {
					return attrs
				}
				return s.Of(
					attrs,
					s.Hover(s.BorderColor(tok.BorderStrong)),
				)
			}),
		).
		Children(func() {
			ui.Show(func() bool { return !ce.hideHeader.Get() }, func() {
				ui.Row().
					Style(
						s.Width(s.Fill),
						s.Height(32),
						s.PaddingX(10),
						s.NoShrink(true),
						s.BorderWidth(0, 0, 1, 0),
						s.Justify(s.SpaceBetween),
						s.Align(s.Center),
						s.Gap(8),
						s.Dynamic(func() s.Attr {
							tok := tokSig.Get()
							return s.Of(
								s.Background(cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.45)),
								s.BorderColor(tok.BorderSubtle),
							)
						}),
					).
					Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
							Badge(lang.label()).Tone(ToneAccent).Size(SizeSM).Mono()

							ui.Show(func() bool { return ce.titleFn.Get()() != "" }, func() {
								ui.Text(func() string { return ce.titleFn.Get()() }).Style(
									s.SingleLine(true),
									s.FontSize(11.5),
									s.FontWeight(s.Medium),
									s.Dynamic(func() s.Attr {
										tok := tokSig.Get()
										return s.Of(s.TextColor(tok.TextSecondary), s.Font(tok.MonoFont()))
									}),
								)
							})

							if lang == LangJSON {
								hasJSONContent := ui.NewMemo(func() bool { return strings.TrimSpace(value.Get()) != "" })
								ui.Show(hasJSONContent, func() {
									ui.Show(ce.validJSON, func() {
										Badge("Valid").Tone(ToneSuccess).Size(SizeSM)
									}, func() {
										Badge("Invalid JSON").Tone(ToneDanger).Size(SizeSM)
									})
								})
							}
						})

						ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
							ui.Text(func() string {
								return fmt.Sprintf("%d lines", 1+strings.Count(value.Get(), "\n"))
							}).Style(
								s.SingleLine(true),
								s.MarginRight(4),
								s.FontSize(11),
								s.Dynamic(func() s.Attr {
									tok := tokSig.Get()
									return s.Of(s.TextColor(tok.TextSecondary), s.Font(tok.MonoFont()))
								}),
							)

							if lang == LangJSON && !defaultReadOnly {
								codeHeaderBtn("Format", 52, formatDisabled, func() {
									if ce.readOnly.Peek() || ce.disabled.Peek() || ce.ed == nil {
										return
									}
									raw := value.Peek()
									var buf bytes.Buffer
									if err := json.Indent(&buf, []byte(raw), "", "  "); err == nil {
										formatted := buf.String()
										totalRunes := len([]rune(raw))
										selfEditing = true
										ce.ed.ReplaceText(0, totalRunes, formatted)
										ce.ed.SetTextSelection(0, 0)
										prevRunes = []rune(value.Peek())
										selfEditing = false
									}
								})
							}

							copyLabel := ui.NewMemo(func() string {
								if copied.Get() {
									return "Copied"
								}
								return "Copy"
							})
							codeHeaderBtn(copyLabel, 54, false, func() {
								if c := ui.Current(); c != nil {
									c.Clipboard().SetText(value.Peek())
									copied.Set(true)
									if copyCancel != nil {
										copyCancel()
									}
									copyCancel = c.After(1200*time.Millisecond, func() {
										copied.Set(false)
									})
								}
							})
						})
					})
			})

			var ed *ui.TextAreaElement
			ce.scroll, ce.ed = newScrollableTextArea(
				value,
				ce.disabled,
				func(scroll ui.Element) {
					scroll.Style(
						s.Width(s.Fill),
						s.Grow(1),
						s.MinHeight(88),
						s.Dynamic(func() s.Attr {
							if ce.disabled.Get() {
								return s.Cursor(s.CursorDefault)
							}
							return s.Cursor(s.CursorText)
						}),
					)
				},
				func(taEd *ui.TextAreaElement) {
					ed = taEd
					ed.Placeholder(func() string { return ce.placeFn.Get()() }).
						ReadOnly(ce.readOnly).
						TextRanges(func() []ui.TextRange {
							return highlightCode(value.Get(), lang, tokSig.Get())
						}).
						FocusRing(false).
						Disabled(ce.disabled).
						Style(
							s.Padding(10, 12),
							s.FontSize(12.5),
							s.LineHeight(1.55),
							s.TabSize(2),
							s.Dynamic(func() s.Attr {
								tok := tokSig.Get()
								fg := tok.TextPrimary
								if ce.disabled.Get() {
									fg = tok.TextDisabled
								}
								return s.Of(
									s.Font(tok.MonoFont()),
									s.TextColor(fg),
									s.PlaceholderColor(tok.TextDisabled),
									s.CaretColor(tok.Accent),
									s.SelectionColor(tok.Accent.Alpha(0.24)),
								)
							}),
						)

					if !defaultReadOnly {
						ed.OnTextKey(func(k ui.TextKey) bool {
							if ce.readOnly.Peek() || ce.disabled.Peek() {
								return false
							}
							if k.Mods&(ui.Ctrl|ui.Cmd) != 0 {
								skipAutoOnce = true
								return false
							}
							curRunes := []rune(k.Text())
							selS, selE := ed.TextSelection()
							if selS > len(curRunes) {
								selS = len(curRunes)
							}
							if selE > len(curRunes) {
								selE = len(curRunes)
							}

							switch {
							case k.Key == ui.KeyEnter && k.Mods == 0:
								selfEditing = true
								ce.applySmartEnter(curRunes, selS, selE)
								prevRunes = []rune(value.Peek())
								selfEditing = false
								return true
							case k.Key == ui.KeyTab && k.Mods == 0:
								selfEditing = true
								ce.applyTabIndent(curRunes, selS, selE)
								prevRunes = []rune(value.Peek())
								selfEditing = false
								return true
							case k.Key == ui.KeyTab && k.Mods == ui.Shift:
								selfEditing = true
								ce.applyTabOutdent(curRunes, selS, selE)
								prevRunes = []rune(value.Peek())
								selfEditing = false
								return true
							case k.Key == ui.KeyBackspace && k.Mods == 0:
								if selS == selE && selS > 0 && selS < len(curRunes) && isMatchedPair(curRunes[selS-1], curRunes[selS]) {
									selfEditing = true
									ed.ReplaceText(selS-1, selS+1, "")
									ed.SetTextSelection(selS-1, selS-1)
									prevRunes = []rune(value.Peek())
									selfEditing = false
									return true
								}
							}
							return false
						})

						ed.OnChange(func() {
							curRunes := []rune(value.Peek())
							defer func() {
								prevRunes = []rune(value.Peek())
								handlingUserChange = false
							}()
							handlingUserChange = true
							skip := skipAutoOnce
							skipAutoOnce = false
							if selfEditing || skip || ce.readOnly.Peek() || ce.disabled.Peek() || ed.Composing() {
								return
							}
							selS, selE := ed.TextSelection()
							if selS > len(curRunes) {
								selS = len(curRunes)
							}
							if selE > len(curRunes) {
								selE = len(curRunes)
							}
							selfEditing = true
							ce.applyAutoPairOrSkip(prevRunes, curRunes, selS, selE)
							selfEditing = false
						})

						ui.Watch(value.Get, func(next, _ string) {
							if !selfEditing && !handlingUserChange {
								prevRunes = []rune(next)
							}
						})
					}
				},
			)
		})

	return ce
}

func (ce *CodeEditorEl) applySmartEnter(curRunes []rune, selS, selE int) {
	indent := lineIndentBefore(curRunes, selS)
	var prevR, nextR rune
	if selS > 0 && selS <= len(curRunes) {
		prevR = curRunes[selS-1]
	}
	if selE >= 0 && selE < len(curRunes) {
		nextR = curRunes[selE]
	}

	if isOpenBracket(prevR) && isMatchingBracket(prevR, nextR) {
		insert := "\n" + indent + "  \n" + indent
		ce.ed.ReplaceText(selS, selE, insert)
		caret := selS + 1 + len([]rune(indent)) + 2
		ce.ed.SetTextSelection(caret, caret)
		return
	}

	extra := ""
	if isOpenBracket(prevR) {
		extra = "  "
	}
	insert := "\n" + indent + extra
	ce.ed.ReplaceText(selS, selE, insert)
	caret := selS + len([]rune(insert))
	ce.ed.SetTextSelection(caret, caret)
}

func (ce *CodeEditorEl) applyTabIndent(curRunes []rune, selS, selE int) {
	if selS == selE || !hasNewlineBetween(curRunes, selS, selE) {
		ce.ed.ReplaceText(selS, selE, "  ")
		caret := selS + 2
		ce.ed.SetTextSelection(caret, caret)
		return
	}

	blockStart := lineStartOf(curRunes, selS)
	blockEnd := selE
	if blockEnd > blockStart && blockEnd <= len(curRunes) && curRunes[blockEnd-1] == '\n' {
		blockEnd--
	}
	block := string(curRunes[blockStart:blockEnd])
	lines := strings.Split(block, "\n")
	for i := range lines {
		lines[i] = "  " + lines[i]
	}
	replaced := strings.Join(lines, "\n")
	ce.ed.ReplaceText(blockStart, blockEnd, replaced)
	newEnd := blockStart + len([]rune(replaced))
	ce.ed.SetTextSelection(selS+2, newEnd)
}

func (ce *CodeEditorEl) applyTabOutdent(curRunes []rune, selS, selE int) {
	blockStart := lineStartOf(curRunes, selS)
	blockEnd := selE
	if selS != selE && blockEnd > blockStart && blockEnd <= len(curRunes) && curRunes[blockEnd-1] == '\n' {
		blockEnd--
	}
	lineEnd := lineEndOf(curRunes, blockEnd)
	block := string(curRunes[blockStart:lineEnd])
	lines := strings.Split(block, "\n")
	var removedFirst int
	var removedTotal int
	for i := range lines {
		removed := 0
		if strings.HasPrefix(lines[i], "  ") {
			lines[i] = lines[i][2:]
			removed = 2
		} else if strings.HasPrefix(lines[i], " ") || strings.HasPrefix(lines[i], "\t") {
			lines[i] = lines[i][1:]
			removed = 1
		}
		if i == 0 {
			removedFirst = removed
		}
		removedTotal += removed
	}
	if removedTotal == 0 {
		return
	}
	replaced := strings.Join(lines, "\n")
	ce.ed.ReplaceText(blockStart, lineEnd, replaced)
	newS := selS - removedFirst
	if newS < blockStart {
		newS = blockStart
	}
	newE := selE - removedTotal
	if newE < newS {
		newE = newS
	}
	ce.ed.SetTextSelection(newS, newE)
}

func (ce *CodeEditorEl) applyAutoPairOrSkip(prevRunes, curRunes []rune, selS, selE int) {
	if selS != selE || selS <= 0 || selS > len(curRunes) {
		return
	}
	insPos := selS - 1
	if insPos > len(prevRunes) || string(curRunes[:insPos]) != string(prevRunes[:insPos]) {
		return
	}
	suffixLen := len(curRunes) - selS
	if suffixLen > len(prevRunes) || string(curRunes[selS:]) != string(prevRunes[len(prevRunes)-suffixLen:]) {
		return
	}

	typed := curRunes[insPos]
	var nextR rune
	if selS < len(curRunes) {
		nextR = curRunes[selS]
	}

	// Skip over matching closing delimiter.
	if (typed == '}' || typed == ']' || typed == ')' || typed == '"' || typed == '\'') && nextR == typed {
		if (typed == '"' || typed == '\'') && isEscapedRune(curRunes, insPos) {
			return
		}
		ce.ed.ReplaceText(insPos, selS, "")
		ce.ed.SetTextSelection(insPos+1, insPos+1)
		return
	}

	var closer rune
	switch typed {
	case '{':
		closer = '}'
	case '[':
		closer = ']'
	case '(':
		closer = ')'
	case '"', '\'':
		if ce.lang == LangCode && typed == '\'' || typed == '"' {
			if isEscapedRune(curRunes, insPos) {
				return
			}
			if nextR == typed || isWordOrQuote(nextR) {
				return
			}
			if countUnescapedOnLineBefore(curRunes, insPos, typed)%2 != 0 {
				return
			}
			closer = typed
		}
	}

	if closer == 0 {
		return
	}
	if (typed == '{' || typed == '[' || typed == '(') && isWordOrQuote(nextR) {
		return
	}

	ce.ed.ReplaceText(selS, selS, string(closer))
	ce.ed.SetTextSelection(selS, selS)
}

func codeHeaderBtn[V ui.StringValue, D ui.BoolValue](label V, width float32, disabled D, onClick func()) ui.Element {
	disFn := boolGetter(disabled)
	tokSig := theme.Signal()
	btn := ui.ButtonBase().
		Group().
		Label(label).
		Disabled(disabled).
		FocusRing(true).
		FocusRingOffset(1).
		Style(
			s.Width(width),
			s.Height(22),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(4),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if disFn() {
					return s.Of(s.Background(s.Transparent), s.Cursor(s.CursorDefault))
				}
				return s.Of(
					s.Background(s.Transparent),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(tok.BgHover)),
					s.Pressed(s.Background(tok.BgPressed)),
				)
			}),
		)
	if onClick != nil {
		btn.OnClick(onClick)
	}
	btn.Children(func() {
		ui.Text(label).Style(
			s.SingleLine(true),
			s.FontSize(11.5),
			s.FontWeight(s.Medium),
			s.Dynamic(func() s.Attr {
				tok := tokSig.Get()
				if disFn() {
					return s.TextColor(tok.TextDisabled)
				}
				return s.Of(
					s.TextColor(tok.TextSecondary),
					s.GroupHover(s.TextColor(tok.TextPrimary)),
					s.GroupPressed(s.TextColor(tok.TextPrimary)),
				)
			}),
		)
	})
	return btn
}

// Title mounts an optional filename or subtitle label inside the editor header.
// Accepts string, func() string, or ui.Reader[string].
func (ce *CodeEditorEl) Title(t any) *CodeEditorEl {
	ce.titleFn.Set(anyStringGetter(t))
	return ce
}

// Placeholder sets placeholder text displayed when the editor is empty.
// Accepts string, func() string, or ui.Reader[string].
func (ce *CodeEditorEl) Placeholder(p any) *CodeEditorEl {
	ce.placeFn.Set(anyStringGetter(p))
	return ce
}

// ReadOnly sets whether the editor can be modified while preserving syntax colors and copy.
// Accepts bool, func() bool, or ui.Reader[bool].
func (ce *CodeEditorEl) ReadOnly(ro any) *CodeEditorEl {
	ce.readOnlyFn.Set(anyBoolGetter(ro))
	return ce
}

// Disabled disables focus and editing.
// Accepts bool, func() bool, or ui.Reader[bool].
func (ce *CodeEditorEl) Disabled(d any) *CodeEditorEl {
	ce.disabledFn.Set(anyBoolGetter(d))
	return ce
}

// Invalid marks the editor border with the semantic danger color.
// Accepts bool, func() bool, or ui.Reader[bool].
func (ce *CodeEditorEl) Invalid(bad any) *CodeEditorEl {
	ce.invalidFn.Set(anyBoolGetter(bad))
	return ce
}

// HideHeader collapses the top language/toolbar header bar.
func (ce *CodeEditorEl) HideHeader() *CodeEditorEl {
	ce.hideHeader.Set(true)
	return ce
}

// Height fixes the overall editor container height in DIPs.
func (ce *CodeEditorEl) Height(h float32) *CodeEditorEl {
	ce.root.Style(s.Height(h))
	return ce
}

// MinHeight sets the minimum container height in DIPs.
func (ce *CodeEditorEl) MinHeight(h float32) *CodeEditorEl {
	ce.root.Style(s.MinHeight(h))
	return ce
}

// Fill stretches the editor to fill both width and height of its parent.
func (ce *CodeEditorEl) Fill() *CodeEditorEl {
	ce.root.Style(s.Width(s.Fill), s.Height(s.Fill))
	return ce
}

// FillWidth stretches the editor horizontally.
func (ce *CodeEditorEl) FillWidth() *CodeEditorEl {
	ce.root.Style(s.Width(s.Fill))
	return ce
}

// Grow sets the flex grow factor of the editor container.
func (ce *CodeEditorEl) Grow(f float32) *CodeEditorEl {
	ce.root.Style(s.Grow(f))
	return ce
}

// TrackScroll binds a ScrollState to the editor's scrollable body.
func (ce *CodeEditorEl) TrackScroll(sc *ui.ScrollState) *CodeEditorEl {
	if sc != nil && ce.scroll.Valid() {
		ce.scroll.TrackScroll(sc)
	}
	return ce
}

// OnChange registers a callback invoked when the user edits the text.
func (ce *CodeEditorEl) OnChange(fn func()) *CodeEditorEl {
	if ce.ed != nil {
		ce.ed.OnChange(fn)
	}
	return ce
}

// ValidJSON reports whether the current text is empty or valid JSON.
func (ce *CodeEditorEl) ValidJSON() bool {
	return ce.validJSON.Get()
}

// Element returns the root container ui.Element.
func (ce *CodeEditorEl) Element() ui.Element {
	return ce.root
}

// --- smart editing rune helpers ---

func isMatchedPair(a, b rune) bool {
	return (a == '{' && b == '}') ||
		(a == '[' && b == ']') ||
		(a == '(' && b == ')') ||
		(a == '"' && b == '"') ||
		(a == '\'' && b == '\'')
}

func isOpenBracket(r rune) bool {
	return r == '{' || r == '[' || r == '('
}

func isMatchingBracket(open, closeR rune) bool {
	return (open == '{' && closeR == '}') ||
		(open == '[' && closeR == ']') ||
		(open == '(' && closeR == ')')
}

func isWordOrQuote(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func isEscapedRune(runes []rune, pos int) bool {
	bs := 0
	for i := pos - 1; i >= 0 && runes[i] == '\\'; i-- {
		bs++
	}
	return bs%2 == 1
}

func countUnescapedOnLineBefore(runes []rune, pos int, quote rune) int {
	start := lineStartOf(runes, pos)
	count := 0
	for i := start; i < pos; i++ {
		if runes[i] == quote && !isEscapedRune(runes, i) {
			count++
		}
	}
	return count
}

func lineStartOf(runes []rune, pos int) int {
	if pos > len(runes) {
		pos = len(runes)
	}
	for i := pos - 1; i >= 0; i-- {
		if runes[i] == '\n' {
			return i + 1
		}
	}
	return 0
}

func lineEndOf(runes []rune, pos int) int {
	if pos < 0 {
		pos = 0
	}
	for i := pos; i < len(runes); i++ {
		if runes[i] == '\n' {
			return i
		}
	}
	return len(runes)
}

func lineIndentBefore(runes []rune, pos int) string {
	start := lineStartOf(runes, pos)
	end := start
	for end < pos && (runes[end] == ' ' || runes[end] == '\t') {
		end++
	}
	return string(runes[start:end])
}

func hasNewlineBetween(runes []rune, start, end int) bool {
	if end > len(runes) {
		end = len(runes)
	}
	for i := start; i < end; i++ {
		if runes[i] == '\n' {
			return true
		}
	}
	return false
}

// --- rune-indexed syntax highlighters ---

type syntaxPalette struct {
	key     s.Color
	str     s.Color
	num     s.Color
	boolNil s.Color
	comment s.Color
	punct   s.Color
	okCode  s.Color
	warn    s.Color
	errCode s.Color
}

func makeSyntaxPalette(tok theme.Tokens) syntaxPalette {
	if tok.IsDark {
		return syntaxPalette{
			key:     tok.Accent,
			str:     s.Hex("#86D696"),
			num:     s.Hex("#F0B266"),
			boolNil: s.Hex("#F28B82"),
			comment: tok.TextDisabled,
			punct:   tok.TextSecondary,
			okCode:  tok.Success,
			warn:    tok.Warning,
			errCode: tok.Danger,
		}
	}
	return syntaxPalette{
		key:     tok.Accent,
		str:     s.Hex("#1B7A43"),
		num:     s.Hex("#B45309"),
		boolNil: s.Hex("#C43E3E"),
		comment: tok.TextDisabled,
		punct:   tok.TextSecondary,
		okCode:  tok.Success,
		warn:    tok.Warning,
		errCode: tok.Danger,
	}
}

func highlightCode(text string, lang CodeLang, tok theme.Tokens) []ui.TextRange {
	if text == "" || lang == LangPlain {
		return nil
	}
	runes := []rune(text)
	pal := makeSyntaxPalette(tok)
	switch lang {
	case LangJSON:
		return highlightJSONRunes(runes, 0, pal)
	case LangHTTP:
		return highlightHTTPRunes(runes, pal)
	case LangCode:
		return highlightGenericCodeRunes(runes, pal)
	default:
		return nil
	}
}

func highlightJSONRunes(r []rune, offset int, pal syntaxPalette) []ui.TextRange {
	var out []ui.TextRange
	n := len(r)
	i := 0
	for i < n {
		ch := r[i]
		switch {
		case ch == '"':
			start := i
			i++
			for i < n {
				if r[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if r[i] == '"' {
					i++
					break
				}
				if r[i] == '\n' {
					break
				}
				i++
			}
			j := i
			for j < n && (r[j] == ' ' || r[j] == '\t') {
				j++
			}
			if j < n && r[j] == ':' {
				out = append(out, ui.TextRange{Start: offset + start, End: offset + i, Color: pal.key, Weight: 500})
			} else {
				out = append(out, ui.TextRange{Start: offset + start, End: offset + i, Color: pal.str})
			}
		case ch == '-' && i+1 < n && unicode.IsDigit(r[i+1]) || unicode.IsDigit(ch):
			start := i
			if r[i] == '-' {
				i++
			}
			for i < n && (unicode.IsDigit(r[i]) || r[i] == '.' || r[i] == 'e' || r[i] == 'E' || r[i] == '+' || r[i] == '-') {
				if (r[i] == '+' || r[i] == '-') && i > start && r[i-1] != 'e' && r[i-1] != 'E' {
					break
				}
				i++
			}
			out = append(out, ui.TextRange{Start: offset + start, End: offset + i, Color: pal.num})
		case unicode.IsLetter(ch):
			start := i
			for i < n && unicode.IsLetter(r[i]) {
				i++
			}
			word := string(r[start:i])
			if word == "true" || word == "false" || word == "null" {
				out = append(out, ui.TextRange{Start: offset + start, End: offset + i, Color: pal.boolNil, Weight: 500})
			}
		case ch == '{' || ch == '}' || ch == '[' || ch == ']' || ch == ':' || ch == ',':
			out = append(out, ui.TextRange{Start: offset + i, End: offset + i + 1, Color: pal.punct})
			i++
		default:
			i++
		}
	}
	return out
}

func highlightHTTPRunes(r []rune, pal syntaxPalette) []ui.TextRange {
	var out []ui.TextRange
	n := len(r)
	i := 0
	lineIdx := 0
	inBody := false

	for i < n {
		if inBody {
			rest := r[i:]
			trimmedStart := 0
			for trimmedStart < len(rest) && unicode.IsSpace(rest[trimmedStart]) {
				trimmedStart++
			}
			if trimmedStart < len(rest) && (rest[trimmedStart] == '{' || rest[trimmedStart] == '[') {
				out = append(out, highlightJSONRunes(rest, i, pal)...)
			}
			break
		}

		lineStart := i
		for i < n && r[i] != '\n' {
			i++
		}
		lineEnd := i
		if i < n && r[i] == '\n' {
			i++
		}

		line := r[lineStart:lineEnd]
		if len(line) == 0 {
			if lineIdx > 0 {
				inBody = true
			}
			lineIdx++
			continue
		}

		if lineIdx == 0 {
			pos := 0
			for pos < len(line) {
				for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
					pos++
				}
				tStart := pos
				for pos < len(line) && !unicode.IsSpace(line[pos]) {
					pos++
				}
				if tStart >= pos {
					continue
				}
				tokStr := string(line[tStart:pos])
				switch {
				case tStart == 0 && (tokStr == "GET" || tokStr == "POST" || tokStr == "PUT" || tokStr == "PATCH" || tokStr == "DELETE" || tokStr == "HEAD" || tokStr == "OPTIONS"):
					out = append(out, ui.TextRange{Start: lineStart + tStart, End: lineStart + pos, Color: pal.key, Weight: 600})
				case strings.HasPrefix(tokStr, "HTTP/"):
					out = append(out, ui.TextRange{Start: lineStart + tStart, End: lineStart + pos, Color: pal.punct, Weight: 500})
				case len(tokStr) == 3 && tokStr[0] >= '1' && tokStr[0] <= '5' && tokStr[1] >= '0' && tokStr[1] <= '9' && tokStr[2] >= '0' && tokStr[2] <= '9':
					col := pal.okCode
					switch tokStr[0] {
					case '3':
						col = pal.key
					case '4':
						col = pal.warn
					case '5':
						col = pal.errCode
					}
					out = append(out, ui.TextRange{Start: lineStart + tStart, End: lineStart + pos, Color: col, Weight: 600})
				case strings.HasPrefix(tokStr, "/") || strings.Contains(tokStr, "://"):
					out = append(out, ui.TextRange{Start: lineStart + tStart, End: lineStart + pos, Color: pal.str})
				}
			}
		} else {
			colon := -1
			for k := 0; k < len(line); k++ {
				if line[k] == ':' {
					colon = k
					break
				}
			}
			if colon > 0 {
				out = append(out, ui.TextRange{Start: lineStart, End: lineStart + colon, Color: pal.key, Weight: 500})
				out = append(out, ui.TextRange{Start: lineStart + colon, End: lineStart + colon + 1, Color: pal.punct})
				valStart := colon + 1
				for valStart < len(line) && (line[valStart] == ' ' || line[valStart] == '\t') {
					valStart++
				}
				if valStart < len(line) {
					out = append(out, ui.TextRange{Start: lineStart + valStart, End: lineStart + len(line), Color: pal.str})
				}
			}
		}
		lineIdx++
	}
	return out
}

var codeKeywords = map[string]bool{
	"package": true, "import": true, "func": true, "return": true, "type": true,
	"struct": true, "interface": true, "if": true, "else": true, "for": true,
	"range": true, "switch": true, "case": true, "default": true, "break": true,
	"continue": true, "var": true, "const": true, "defer": true, "go": true,
	"chan": true, "map": true, "select": true, "let": true, "function": true,
	"async": true, "await": true, "export": true, "from": true,
}

func highlightGenericCodeRunes(r []rune, pal syntaxPalette) []ui.TextRange {
	var out []ui.TextRange
	n := len(r)
	i := 0
	for i < n {
		ch := r[i]
		switch {
		case ch == '/' && i+1 < n && r[i+1] == '/':
			start := i
			for i < n && r[i] != '\n' {
				i++
			}
			out = append(out, ui.TextRange{Start: start, End: i, Color: pal.comment})
		case ch == '/' && i+1 < n && r[i+1] == '*':
			start := i
			i += 2
			for i+1 < n && !(r[i] == '*' && r[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			out = append(out, ui.TextRange{Start: start, End: i, Color: pal.comment})
		case ch == '"' || ch == '\'' || ch == '`':
			quote := ch
			start := i
			i++
			for i < n {
				if quote != '`' && r[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				if r[i] == quote {
					i++
					break
				}
				if quote != '`' && r[i] == '\n' {
					break
				}
				i++
			}
			out = append(out, ui.TextRange{Start: start, End: i, Color: pal.str})
		case unicode.IsDigit(ch):
			start := i
			for i < n && (unicode.IsDigit(r[i]) || unicode.IsLetter(r[i]) || r[i] == '.') {
				i++
			}
			out = append(out, ui.TextRange{Start: start, End: i, Color: pal.num})
		case unicode.IsLetter(ch) || ch == '_':
			start := i
			for i < n && (unicode.IsLetter(r[i]) || unicode.IsDigit(r[i]) || r[i] == '_') {
				i++
			}
			word := string(r[start:i])
			if word == "true" || word == "false" || word == "nil" || word == "null" || word == "undefined" {
				out = append(out, ui.TextRange{Start: start, End: i, Color: pal.boolNil, Weight: 500})
			} else if codeKeywords[word] {
				out = append(out, ui.TextRange{Start: start, End: i, Color: pal.key, Weight: 500})
			}
		case strings.ContainsRune("{}()[].,:;+-*/=<>!&|", ch):
			out = append(out, ui.TextRange{Start: i, End: i + 1, Color: pal.punct})
			i++
		default:
			i++
		}
	}
	return out
}
