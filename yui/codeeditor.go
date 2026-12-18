package yui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/syntax"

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

var (
	customLangsOnce sync.Once
	httpSyntaxLang  *syntax.Language
	codeSyntaxLang  *syntax.Language
)

func initCustomLanguages() {
	customLangsOnce.Do(func() {
		httpTok, _ := syntax.NewLexer(syntax.LexerRules{
			Strings: []syntax.StringRule{
				{Open: `"`, Close: `"`, Escape: '\\'},
			},
			Words: map[string]syntax.TokenKind{
				"GET":     syntax.TokenKeyword,
				"POST":    syntax.TokenKeyword,
				"PUT":     syntax.TokenKeyword,
				"PATCH":   syntax.TokenKeyword,
				"DELETE":  syntax.TokenKeyword,
				"HEAD":    syntax.TokenKeyword,
				"OPTIONS": syntax.TokenKeyword,
				"CONNECT": syntax.TokenKeyword,
				"TRACE":   syntax.TokenKeyword,
				"HTTP":    syntax.TokenType,
				"true":    syntax.TokenConstant,
				"false":   syntax.TokenConstant,
				"null":    syntax.TokenConstant,
			},
			Keys:       true,
			IdentChars: "-",
			Operators:  ":/?&=+-",
		})
		httpSyntaxLang = &syntax.Language{
			Name:      "HTTP",
			Brackets:  []syntax.BracketPair{{Open: "{", Close: "}"}, {Open: "[", Close: "]"}, {Open: "(", Close: ")"}},
			AutoClose: []syntax.BracketPair{{Open: "{", Close: "}"}, {Open: "[", Close: "]"}, {Open: "(", Close: ")"}, {Open: `"`, Close: `"`}},
			TabSize:   2,
			Tokenizer: httpTok,
		}

		codeTok, _ := syntax.NewLexer(syntax.LexerRules{
			LineComments:  []string{"//"},
			BlockComments: [][2]string{{"/*", "*/"}},
			Strings: []syntax.StringRule{
				{Open: `"`, Close: `"`, Escape: '\\'},
				{Open: `'`, Close: `'`, Escape: '\\'},
				{Open: "`", Close: "`", Multiline: true},
			},
			Words: map[string]syntax.TokenKind{
				"package":   syntax.TokenKeyword,
				"import":    syntax.TokenKeyword,
				"func":      syntax.TokenKeyword,
				"return":    syntax.TokenKeyword,
				"type":      syntax.TokenKeyword,
				"struct":    syntax.TokenKeyword,
				"interface": syntax.TokenKeyword,
				"if":        syntax.TokenKeyword,
				"else":      syntax.TokenKeyword,
				"for":       syntax.TokenKeyword,
				"range":     syntax.TokenKeyword,
				"switch":    syntax.TokenKeyword,
				"case":      syntax.TokenKeyword,
				"default":   syntax.TokenKeyword,
				"break":     syntax.TokenKeyword,
				"continue":  syntax.TokenKeyword,
				"var":       syntax.TokenKeyword,
				"const":     syntax.TokenKeyword,
				"defer":     syntax.TokenKeyword,
				"go":        syntax.TokenKeyword,
				"chan":      syntax.TokenKeyword,
				"map":       syntax.TokenKeyword,
				"select":    syntax.TokenKeyword,
				"let":       syntax.TokenKeyword,
				"function":  syntax.TokenKeyword,
				"async":     syntax.TokenKeyword,
				"await":     syntax.TokenKeyword,
				"export":    syntax.TokenKeyword,
				"from":      syntax.TokenKeyword,
				"true":      syntax.TokenConstant,
				"false":     syntax.TokenConstant,
				"nil":       syntax.TokenConstant,
				"null":      syntax.TokenConstant,
				"undefined": syntax.TokenConstant,
			},
			CapitalTypes: true,
			Calls:        true,
			Operators:    "+-*/=<>!&|^%~",
		})
		codeSyntaxLang = &syntax.Language{
			Name:         "Code",
			LineComment:  "//",
			BlockComment: [2]string{"/*", "*/"},
			Brackets:     []syntax.BracketPair{{Open: "{", Close: "}"}, {Open: "[", Close: "]"}, {Open: "(", Close: ")"}},
			AutoClose: []syntax.BracketPair{
				{Open: "{", Close: "}"},
				{Open: "[", Close: "]"},
				{Open: "(", Close: ")"},
				{Open: `"`, Close: `"`},
				{Open: `'`, Close: `'`},
				{Open: "`", Close: "`"},
			},
			TabSize:   2,
			Tokenizer: codeTok,
		}
	})
}

func syntaxLanguageFor(lang CodeLang) *syntax.Language {
	switch lang {
	case LangJSON:
		return syntax.LanguageNamed("json")
	case LangHTTP:
		initCustomLanguages()
		return httpSyntaxLang
	case LangCode:
		initCustomLanguages()
		return codeSyntaxLang
	default:
		return nil
	}
}

func buildEditorTheme(tok theme.Tokens, readOnly, disabled bool) *editor.Theme {
	ct := editor.DefaultTheme(tok.ToMyGoTheme())
	bg := tok.BgSurface
	if disabled {
		bg = tok.BgMuted
	} else if readOnly {
		bg = cachedMixOklab(tok.BgMuted, tok.BgSurface, 0.35)
	}
	fg := tok.TextPrimary
	if disabled {
		fg = tok.TextDisabled
	}
	ct.Background = bg
	ct.Text = fg
	ct.Cursor = tok.Accent
	ct.Selection = tok.Accent.Alpha(0.24)
	ct.InactiveSelection = tok.Accent.Alpha(0.14)
	ct.LineNumber = tok.TextDisabled
	ct.ActiveLineNumber = tok.TextSecondary
	ct.GutterBorder = tok.BorderSubtle
	ct.IndentGuide = tok.BorderSubtle.Alpha(0.65)
	ct.ActiveIndentGuide = tok.BorderStrong
	return ct
}

// CodeEditorEl is a themed monospace code editor / viewer backed by MyGo's
// virtualized ui/editor with syntax highlighting, find bar, code folding,
// bracket pair colorization, JSON validation/formatting, and clipboard copy.
type CodeEditorEl struct {
	root       ui.Element
	edView     ui.Element
	st         *editor.State
	buf        *editor.Buffer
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
	onChange   []func()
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

	buf := editor.NewBuffer(value.Peek())
	buf.SetLanguage(syntaxLanguageFor(lang))
	initTok := tokSig.Peek()
	initRO := defaultReadOnly
	st := &editor.State{
		Buffer:          buf,
		Font:            editor.Font{Family: initTok.MonoFont(), Size: 12.5},
		LineHeight:      1.55,
		TabSize:         2,
		Indent:          editor.IndentSpaces,
		ReadOnly:        initRO,
		GutterDigits:    2,
		BracketColors:   true,
		NoScrollPastEnd: true,
		Theme:           buildEditorTheme(initTok, initRO, false),
	}
	ce.buf = buf
	ce.st = st

	var syncingFromValue bool
	var syncingFromEditor bool

	ui.Watch(value.Get, func(next, _ string) {
		if syncingFromEditor || next == buf.String() {
			return
		}
		syncingFromValue = true
		if defaultReadOnly {
			buf.Reset(next)
		} else {
			buf.Set(next)
		}
		syncingFromValue = false
	})

	if !defaultReadOnly {
		ui.Watch(st.Version, func(_, _ uint64) {
			if syncingFromValue {
				return
			}
			next := buf.String()
			if next == value.Peek() {
				return
			}
			syncingFromEditor = true
			value.Set(next)
			syncingFromEditor = false
			for _, fn := range ce.onChange {
				fn()
			}
		})
	}

	ui.Effect(func() {
		tok := tokSig.Get()
		ro := ce.readOnly.Get()
		dis := ce.disabled.Get()
		ph := ce.placeFn.Get()()
		st.ReadOnly = ro || dis
		st.Placeholder = ph
		st.Font = editor.Font{Family: tok.MonoFont(), Size: 12.5}
		st.Theme = buildEditorTheme(tok, ro, dis)
		st.Refresh()
	})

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
									if ce.readOnly.Peek() || ce.disabled.Peek() {
										return
									}
									raw := buf.String()
									var out bytes.Buffer
									if err := json.Indent(&out, []byte(raw), "", "  "); err == nil {
										buf.Set(out.String())
										st.Select(0, 0)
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

			edWrap := ui.Box().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinHeight(88),
			)
			edWrap.Children(func() {
				ce.edView = editor.View(st).
					FocusRing(false).
					Disabled(ce.disabled).
					Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
					)
			})
			containEditorScroll(edWrap, ce.edView, st)
		})

	return ce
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

// TrackScroll is retained for API compatibility; ui/editor manages its own
// virtualized viewport scrolling internally.
func (ce *CodeEditorEl) TrackScroll(_ *ui.ScrollState) *CodeEditorEl {
	return ce
}

// OnChange registers a callback invoked when the user edits the text.
func (ce *CodeEditorEl) OnChange(fn func()) *CodeEditorEl {
	if fn != nil {
		ce.onChange = append(ce.onChange, fn)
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
