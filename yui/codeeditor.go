package yui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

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

type codeKeyAction uint8

const (
	codeActionNone codeKeyAction = iota
	codeActionEnter
	codeActionTab
	codeActionOutdent
	codeActionDeletePair
)

type codeEditorStateKey struct{}

type codeEditorState struct {
	initialized   bool
	readOnly      bool
	disabled      bool
	lastText      string
	lastRunes     []rune
	lastStart     int
	lastEnd       int
	pendingAction codeKeyAction
	skipAutoOnce  bool
	copiedUntil   time.Time

	hlValid  bool
	hlText   string
	hlLang   CodeLang
	hlDark   bool
	hlAccent ui.Color
	hlRanges []ui.TextRange
}

// CodeEditorEl is a themed monospace code editor / viewer with syntax
// highlighting, smart bracket/quote completion, auto-indentation, JSON
// validation/formatting, and one-click clipboard copy.
type CodeEditorEl struct {
	c          *ui.Context
	root       ui.Element
	headerRow  ui.Element
	titleSlot  ui.Element
	el         ui.Element
	tok        theme.Tokens
	lang       CodeLang
	value      *string
	state      *codeEditorState
	readOnly   bool
	disabled   bool
	invalid    bool
	hideHeader bool
	validJSON  bool
	hasTitle   bool
	formatBtn  ui.Element
}

// CodeEditor creates an editable code editor bound to *value for the given language.
func CodeEditor(c *ui.Context, value *string, lang CodeLang) *CodeEditorEl {
	return newCodeEditor(c, value, lang, false)
}

// CodeView creates a read-only syntax-highlighted code viewer with Copy support.
func CodeView(c *ui.Context, code string, lang CodeLang) *CodeEditorEl {
	val := code
	return newCodeEditor(c, &val, lang, true)
}

func newCodeEditor(c *ui.Context, value *string, lang CodeLang, readOnly bool) *CodeEditorEl {
	if value == nil {
		empty := ""
		value = &empty
	}
	tok := theme.Current(c)

	root := ui.Column(c).
		FillWidth().
		MinHeight(120).
		Radius(tok.Radius.Container).
		Clip().
		Transition(motion.ColorTransition())

	st := ui.Local(root, codeEditorStateKey{}, func() codeEditorState {
		return codeEditorState{readOnly: readOnly}
	})
	if st == nil {
		st = &codeEditorState{readOnly: readOnly}
	}
	if readOnly {
		st.readOnly = true
	}

	var headerRow, titleSlot, formatBtn, edEl ui.Element

	trimmed := strings.TrimSpace(*value)
	isJSONValid := lang != LangJSON || trimmed == "" || json.Valid([]byte(*value))
	lineCount := 1 + strings.Count(*value, "\n")

	root.Children(func() {
		headerBg := cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.45)
		headerRow = ui.Row(c).
			FillWidth().
			Height(32).
			PaddingX(10).
			Shrink(0).
			Background(headerBg).
			BorderWidth(0, 0, 1, 0).
			BorderColor(tok.BorderSubtle).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Gap(8)

		headerRow.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0).Children(func() {
				Badge(c, lang.label()).Tone(ToneAccent).Size(SizeSM).Mono()
				titleSlot = ui.Row(c).AlignItems(ui.Center).Shrink(0)
				if lang == LangJSON && trimmed != "" {
					if isJSONValid {
						Badge(c, "Valid").Tone(ToneSuccess).Size(SizeSM)
					} else {
						Badge(c, "Invalid JSON").Tone(ToneDanger).Size(SizeSM)
					}
				}
			})

			ui.Row(c).AlignItems(ui.Center).Gap(4).Shrink(0).Children(func() {
				meta := fmt.Sprintf("%d lines", lineCount)
				ui.Text(c, meta).
					SingleLine().
					MarginRight(4).
					Font("monospace").
					FontSize(11).
					TextColor(tok.TextSecondary)

				if lang == LangJSON && !readOnly {
					formatBtn = codeHeaderBtn(c, tok, "Format", 52, st.readOnly || st.disabled)
				}

				copyLabel := "Copy"
				if time.Now().Before(st.copiedUntil) {
					copyLabel = "Copied"
				}
				copyBtn := codeHeaderBtn(c, tok, copyLabel, 54, false)
				if time.Now().Before(st.copiedUntil) {
					copyBtn.Animate("copiedTimer", 1, 1200*time.Millisecond)
				}
				if copyBtn.Clicked() {
					c.WriteClipboard(*value)
					st.copiedUntil = time.Now().Add(1200 * time.Millisecond)
				}
			})
		})

		edEl = ContainScroll(ui.TextAreaBase(c, value).
			FillWidth().
			Grow(1).
			MinHeight(88).
			Padding(10, 12).
			Font("monospace").
			FontSize(12.5).
			LineHeight(1.55).
			TabSize(2).
			CaretColor(tok.Accent).
			SelectionColor(tok.Accent.Alpha(0.24)).
			FocusRing(false))
	})

	ce := &CodeEditorEl{
		c:         c,
		root:      root,
		headerRow: headerRow,
		titleSlot: titleSlot,
		el:        edEl,
		tok:       tok,
		lang:      lang,
		value:     value,
		state:     st,
		readOnly:  readOnly,
		validJSON: isJSONValid,
		formatBtn: formatBtn,
	}

	if ce.formatBtn != (ui.Element{}) && ce.formatBtn.Clicked() && !st.readOnly && !st.disabled {
		var buf bytes.Buffer
		if err := json.Indent(&buf, []byte(*value), "", "  "); err == nil {
			formatted := buf.String()
			totalRunes := len([]rune(*value))
			edEl.ReplaceText(0, totalRunes, formatted)
			edEl.SetTextSelection(0, 0)
		}
	}

	if !st.readOnly && !st.disabled {
		ce.handleSmartEditing()
	}

	ce.applyHighlights()
	ce.sync()
	return ce
}

func (ce *CodeEditorEl) handleSmartEditing() {
	el := ce.el
	st := ce.state
	if el == (ui.Element{}) || st == nil {
		return
	}

	el.OnTextKey(func(k ui.TextKey) bool {
		if k.Mods&(ui.Ctrl|ui.Cmd) != 0 {
			st.skipAutoOnce = true
			return false
		}
		switch {
		case k.Key == ui.KeyEnter && k.Mods == 0:
			st.pendingAction = codeActionEnter
			return true
		case k.Key == ui.KeyTab && k.Mods == 0:
			st.pendingAction = codeActionTab
			return true
		case k.Key == ui.KeyTab && k.Mods == ui.Shift:
			st.pendingAction = codeActionOutdent
			return true
		case k.Key == ui.KeyBackspace && k.Mods == 0:
			if st.lastStart == st.lastEnd && st.lastStart > 0 && st.lastStart < len(st.lastRunes) && k.Text() == st.lastText {
				if isMatchedPair(st.lastRunes[st.lastStart-1], st.lastRunes[st.lastStart]) {
					st.pendingAction = codeActionDeletePair
					return true
				}
			}
			return false
		default:
			return false
		}
	})

	curText := *ce.value
	curRunes := []rune(curText)
	selS, selE := el.TextSelection()
	if selS > len(curRunes) {
		selS = len(curRunes)
	}
	if selE > len(curRunes) {
		selE = len(curRunes)
	}

	action := st.pendingAction
	st.pendingAction = codeActionNone
	skipAuto := st.skipAutoOnce
	st.skipAutoOnce = false

	if !st.initialized {
		st.initialized = true
		st.lastText = curText
		st.lastRunes = curRunes
		st.lastStart, st.lastEnd = selS, selE
		return
	}

	switch action {
	case codeActionEnter:
		ce.applySmartEnter(curRunes, selS, selE)
	case codeActionTab:
		ce.applyTabIndent(curRunes, selS, selE)
	case codeActionOutdent:
		ce.applyTabOutdent(curRunes, selS, selE)
	case codeActionDeletePair:
		if selS == selE && selS > 0 && selS < len(curRunes) && isMatchedPair(curRunes[selS-1], curRunes[selS]) {
			el.ReplaceText(selS-1, selS+1, "")
			el.SetTextSelection(selS-1, selS-1)
		}
	default:
		if el.Changed() && !skipAuto && !el.Composing() {
			ce.applyAutoPairOrSkip(curRunes, selS, selE)
		}
	}

	// Refresh snapshot after any programmatic replacement.
	curText = *ce.value
	st.lastText = curText
	st.lastRunes = []rune(curText)
	st.lastStart, st.lastEnd = el.TextSelection()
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
		ce.el.ReplaceText(selS, selE, insert)
		caret := selS + 1 + len([]rune(indent)) + 2
		ce.el.SetTextSelection(caret, caret)
		return
	}

	extra := ""
	if isOpenBracket(prevR) {
		extra = "  "
	}
	insert := "\n" + indent + extra
	ce.el.ReplaceText(selS, selE, insert)
	caret := selS + len([]rune(insert))
	ce.el.SetTextSelection(caret, caret)
}

func (ce *CodeEditorEl) applyTabIndent(curRunes []rune, selS, selE int) {
	if selS == selE || !hasNewlineBetween(curRunes, selS, selE) {
		ce.el.ReplaceText(selS, selE, "  ")
		caret := selS + 2
		ce.el.SetTextSelection(caret, caret)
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
	ce.el.ReplaceText(blockStart, blockEnd, replaced)
	newEnd := blockStart + len([]rune(replaced))
	ce.el.SetTextSelection(selS+2, newEnd)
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
	ce.el.ReplaceText(blockStart, lineEnd, replaced)
	newS := selS - removedFirst
	if newS < blockStart {
		newS = blockStart
	}
	newE := selE - removedTotal
	if newE < newS {
		newE = newS
	}
	ce.el.SetTextSelection(newS, newE)
}

func (ce *CodeEditorEl) applyAutoPairOrSkip(curRunes []rune, selS, selE int) {
	st := ce.state
	s0, e0 := st.lastStart, st.lastEnd
	if s0 < 0 || e0 < s0 || e0 > len(st.lastRunes) {
		return
	}
	expectedLen := len(st.lastRunes) - (e0 - s0) + 1
	if len(curRunes) != expectedLen || selS != selE || selS != s0+1 {
		return
	}
	if string(curRunes[:s0]) != string(st.lastRunes[:s0]) || string(curRunes[selS:]) != string(st.lastRunes[e0:]) {
		return
	}

	insPos := s0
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
		ce.el.ReplaceText(insPos, selS, "")
		ce.el.SetTextSelection(insPos+1, insPos+1)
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

	ce.el.ReplaceText(selS, selS, string(closer))
	ce.el.SetTextSelection(selS, selS)
}

func (ce *CodeEditorEl) applyHighlights() {
	if ce.el == (ui.Element{}) || ce.state == nil {
		return
	}
	st := ce.state
	tok := ce.tok
	text := *ce.value
	if !st.hlValid || st.hlText != text || st.hlLang != ce.lang || st.hlDark != tok.IsDark || st.hlAccent != tok.Accent {
		st.hlRanges = highlightCode(text, ce.lang, tok)
		st.hlText = text
		st.hlLang = ce.lang
		st.hlDark = tok.IsDark
		st.hlAccent = tok.Accent
		st.hlValid = true
	}
	if len(st.hlRanges) > 0 {
		ce.el.TextRanges(st.hlRanges...)
	}
}

func (ce *CodeEditorEl) sync() {
	tok := ce.tok
	if ce.state != nil {
		ce.state.readOnly = ce.readOnly
		ce.state.disabled = ce.disabled
	}

	bg := tok.BgSurface
	fg := tok.TextPrimary
	border := tok.BorderSubtle

	if ce.disabled {
		bg = tok.BgMuted
		fg = tok.TextDisabled
	} else if ce.invalid {
		border = tok.Danger
	} else if ce.el != (ui.Element{}) && ce.el.Focused() {
		border = tok.Accent
	} else if ce.el != (ui.Element{}) && ce.el.Hovered() {
		border = tok.BorderStrong
	}

	if ce.readOnly && !ce.disabled {
		bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.35)
	}

	ce.root.Background(bg).Border(1, border)
	if ce.el != (ui.Element{}) {
		ce.el.TextColor(fg).PlaceholderColor(tok.TextDisabled)
		ce.el.ReadOnly(ce.readOnly)
		ce.el.Disabled(ce.disabled)
	}
	if ce.formatBtn != (ui.Element{}) {
		ce.formatBtn.Disabled(ce.readOnly || ce.disabled)
	}
	if ce.headerRow != (ui.Element{}) && ce.hideHeader {
		ce.headerRow.Height(0).PaddingX(0).BorderWidth(0, 0, 0, 0).Clip()
	}
	if ce.titleSlot != (ui.Element{}) {
		if ce.hasTitle {
			ce.titleSlot.MarginRight(4)
		} else {
			ce.titleSlot.MarginRight(0)
		}
	}
}

func codeHeaderBtn(c *ui.Context, tok theme.Tokens, label string, width float32, disabled bool) ui.Element {
	btn := ui.ButtonBase(c).
		Width(width).
		Height(22).
		Shrink(0).
		Center().
		Radius(4).
		Disabled(disabled).
		FocusRing(true).
		FocusRingColor(tok.FocusRing).
		FocusRingOffset(1).
		Transition(motion.ColorTransition())

	bg := ui.Transparent
	fg := tok.TextSecondary
	if disabled {
		fg = tok.TextDisabled
		btn.Cursor(ui.CursorDefault)
	} else {
		btn.Cursor(ui.CursorPointer)
		if btn.Pressed() {
			bg = tok.BgPressed
			fg = tok.TextPrimary
		} else if btn.Hovered() {
			bg = tok.BgHover
			fg = tok.TextPrimary
		}
	}

	btn.Background(bg).Children(func() {
		ui.Text(c, label).
			SingleLine().
			FontSize(11.5).
			FontWeight(500).
			TextColor(fg)
	})
	return btn
}

// Title mounts an optional filename or subtitle label inside the editor header.
func (ce *CodeEditorEl) Title(s string) *CodeEditorEl {
	if s == "" || ce.titleSlot == (ui.Element{}) {
		return ce
	}
	ce.hasTitle = true
	ce.titleSlot.Children(func() {
		ui.Text(ce.c, s).
			SingleLine().
			Font("monospace").
			FontSize(11.5).
			FontWeight(500).
			TextColor(ce.tok.TextSecondary)
	})
	ce.sync()
	return ce
}

// Placeholder sets placeholder text displayed when the editor is empty.
func (ce *CodeEditorEl) Placeholder(s string) *CodeEditorEl {
	ce.el.Placeholder(s)
	return ce
}

// ReadOnly sets whether the editor can be modified while preserving syntax colors and copy.
func (ce *CodeEditorEl) ReadOnly(ro bool) *CodeEditorEl {
	ce.readOnly = ro
	ce.sync()
	return ce
}

// Disabled disables focus and editing.
func (ce *CodeEditorEl) Disabled(d bool) *CodeEditorEl {
	ce.disabled = d
	ce.sync()
	return ce
}

// Invalid marks the editor border with the semantic danger color.
func (ce *CodeEditorEl) Invalid(bad bool) *CodeEditorEl {
	ce.invalid = bad
	ce.sync()
	return ce
}

// HideHeader collapses the top language/toolbar header bar.
func (ce *CodeEditorEl) HideHeader() *CodeEditorEl {
	ce.hideHeader = true
	ce.sync()
	return ce
}

// Height fixes the overall editor container height in DIPs.
func (ce *CodeEditorEl) Height(h float32) *CodeEditorEl {
	ce.root.Height(h)
	return ce
}

// MinHeight sets the minimum container height in DIPs.
func (ce *CodeEditorEl) MinHeight(h float32) *CodeEditorEl {
	ce.root.MinHeight(h)
	return ce
}

// Fill stretches the editor to fill both width and height of its parent.
func (ce *CodeEditorEl) Fill() *CodeEditorEl {
	ce.root.Fill()
	return ce
}

// FillWidth stretches the editor horizontally.
func (ce *CodeEditorEl) FillWidth() *CodeEditorEl {
	ce.root.FillWidth()
	return ce
}

// Grow sets the flex grow factor of the editor container.
func (ce *CodeEditorEl) Grow(f float32) *CodeEditorEl {
	ce.root.Grow(f)
	return ce
}

// Changed reports whether the text changed on the current frame.
func (ce *CodeEditorEl) Changed() bool {
	return ce.el.Changed()
}

// ValidJSON reports whether the current text is empty or valid JSON.
func (ce *CodeEditorEl) ValidJSON() bool {
	return ce.validJSON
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
	key     ui.Color
	str     ui.Color
	num     ui.Color
	boolNil ui.Color
	comment ui.Color
	punct   ui.Color
	okCode  ui.Color
	warn    ui.Color
	errCode ui.Color
}

func makeSyntaxPalette(tok theme.Tokens) syntaxPalette {
	if tok.IsDark {
		return syntaxPalette{
			key:     tok.Accent,
			str:     ui.Hex("#86D696"),
			num:     ui.Hex("#F0B266"),
			boolNil: ui.Hex("#F28B82"),
			comment: tok.TextDisabled,
			punct:   tok.TextSecondary,
			okCode:  tok.Success,
			warn:    tok.Warning,
			errCode: tok.Danger,
		}
	}
	return syntaxPalette{
		key:     tok.Accent,
		str:     ui.Hex("#1B7A43"),
		num:     ui.Hex("#B45309"),
		boolNil: ui.Hex("#C43E3E"),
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
