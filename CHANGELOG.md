# Changelog

## v0.4.3 (2026-12-18)

### MyGo `v1.0.0-beta.14` Upgrade, Virtualized `CodeEditor` & Ergonomics
- **Dependency Sync (`go.mod`, `README.md`, `website/content/docs/installation*.mdx`)**: Upgraded `github.com/egoist/mygo` from `v1.0.0-beta.13` to `v1.0.0-beta.14` across `go.mod`, `README.md`, and bilingual installation docs.
- **Virtualized `CodeEditor` & `CodeView` (`yui/codeeditor.go`, `yui/scroll.go`, `cmd/lab/view_data.go`)**: Rebuilt `CodeEditor` / `CodeView` on MyGo's virtualized `ui/editor` (`editor.NewBuffer`, `editor.State`, `editor.View`) and `ui/syntax` (`syntax.LanguageNamed("json")` for `LangJSON` and `syntax.NewLexer` rules for `LangHTTP` / `LangCode`), enabling large-file scrolling, native find bar, code folding, and bracket pair colorization while preserving the public fluent API (`TrackScroll` retained as a compatibility no-op). Decoupled `CodeEditor` from `newScrollableTextArea` (retained for `TextArea`), wired `CodeEditor` / `CodeView` into `activeScrollSession` via `containEditorScroll` for anti-roll-in, anti-overscroll, and anti-roll-out containment, and increased `CodeView` height in `cmd/lab` to `260px`.
- **`Split` HitSlop & Dynamic Limits (`yui/split.go`, `website/content/components/navigation-layout/split*.mdx`)**: Added `s.HitSlop(0, 3)` / `s.HitSlop(3, 0)` on the `6px` splitter grip to expand the pointer hit area without altering visual width, added `(*SplitEl).LimitsFunc(func(room float32) ui.SplitLimits) *SplitEl`, and synced the bilingual `Split` website docs.
- **Tooltip Warm Handoff (`theme/tokens.go`)**: Set `TooltipWarm: 400 * time.Millisecond` in `Tokens.ToMyGoTheme()` so adjacent toolbar controls switch tooltips immediately without re-waiting the full hover delay.
- **Tests (`yui/export_test.go`, `yui/yui_test.go`)**: Updated the `TextArea` nested scroll test to `TestNestedScrollTextAreaContainAndGlide`, and added `TestBeta14Upgrades` and `TestNestedScrollCodeEditorContain` (`anti-overscroll`, `anti-roll-in-codeview`, `anti-roll-out`, `short-codeview-passthrough`) with zero reactive diagnostics.

### Component Localization (`Locale`) & Package GoDoc
- **Reactive `Locale` Support (`yui/locale.go`, `yui/tabs.go`, `yui/yui_test.go`)**: Added `yui.Locale` with `LocaleEN()` (default) and `LocaleZH()` (Simplified Chinese) presets plus window-context reactive helpers (`SetLocale`, `LocaleSignal`, `CurrentLocale`, `PeekLocale`, `ResetLocale`, with automatic fallback to `LocaleEN()` for partial overrides). Wired `LocaleSignal()` into `Calendar`, `DatePicker`, `TimePicker`, `Schedule` (including reactive `TabItem.LabelFunc` for `Week`/`Agenda`), `Dialog`, `Drawer`, `EditTable`, `Dropdown`, `TitleBar`, `Toast`, and `Split`, and added `TestLocalePresetsAndReactiveSwitch`.
- **Package `doc.go` Overviews (`yui/doc.go`, `theme/doc.go`, `motion/doc.go`)**: Added package overview documentation in `yui/doc.go`, `theme/doc.go`, and `motion/doc.go` so `pkg.go.dev` links from the website land on complete package overviews.

### Custom Fonts & Demo Display Typography
- **Font Tokens (`theme/tokens.go`)**: Added `theme.FontScale` (`Body`, `Display`, `Mono`), `Tokens.Font`, `Tokens.WithFonts(...)`, `Tokens.DisplayFont()`, and `Tokens.MonoFont()`, and bridged `Font.Body` into `ui.Theme.Font`.
- **Component Font Wiring (`yui/`)**: Wired `DisplayFont()` into `CardHeader`, `PageHeader`, `Dialog.Header`, `Drawer.Header`, `TitleBar`, and `EmptyState`, and wired `MonoFont()` into `Badge`, `Input`, `TextArea`, `InlineInput`, `Dropdown`, `Kbd`, `TOTPInput`, and `CodeEditor`/`CodeView`.
- **Outfit / Noto Sans SC Display Headings (`internal/demofonts/`, `cmd/lab/`, `cmd/webdemo/`, `website/`)**: Embedded `Outfit-Variable.ttf` (SIL Open Font License 1.1) for desktop registration via `ui.RegisterFont`, loaded Outfit and Noto Sans SC web fonts via CSS in `website/public/wasm/embed.html` with zero WASM binary bloat, documented custom fonts in `theme.mdx` / `theme.zh.mdx`, and added `TestRegister` and `TestThemeCustomFontsAndDisplayFont`.

### Website Docs, Component MDX Migration & LLMs
- **Standalone Component MDX Pages (`website/content/components/`, `website/app/lib/source.ts`, `website/app/lib/chapters.ts`, `website/app/routes/component-story.tsx`)**: Migrated all 27 components from hardcoded `website/app/data/components.ts` into 54 individual bilingual Fumadocs MDX files (`<chapter>/<slug>.mdx` & `.zh.mdx` with `meta.json` / `meta.zh.json`), validated with a Zod frontmatter schema, wired into `DocsPage` (native `On this page` TOC, Prev/Next navigation, and custom `<WasmCanvas>` MDX embeds), updated search/home/components-index/prerender to read `componentsSource`, and removed `app/data/components.ts`, `app/data/component-slugs.ts`, `app/lib/llms-components.ts`, and `app/components/code-panel.tsx`.
- **Docs & Snippet Accuracy (`website/content/docs/`, `website/content/components/`, `README.md`)**: Refreshed bilingual website docs/copy and `README.md` (adding an AI coding starter prompt in Quick Start and removing the standalone WebAssembly doc page), and fixed Go snippet/API inaccuracies for `EditTable` (standalone `Param` definition, `ui.NewSignalFunc`, `.MaxHeight(px)`, `.TrackScroll`), `Schedule` (`ui.NewSignalFunc`), `CodeEditor` (real `CodeEditorEl` methods and valid Go string escapes), `Switch`/`Checkbox` (`.Text` / `.Label`), and `AppShell` (`.InspectorElement()`).
- **English-Only `/llms.txt` & `/llms-full.txt` (`website/app/routes/llms.*.ts`)**: Passed `'en'` to `docsLlms.serve` and `componentsLlms.serve` for `/llms.txt` and `/llms-full.txt` to eliminate EN/ZH duplication for AI crawlers, while keeping both EN and ZH per-page `.md` endpoints working via `llms.md.ts`.
- **Two-State `Sidebar` Demos & Guidance (`cmd/lab/`, `cmd/webdemo/`, `yui/sidebar.go`, `website/content/components/navigation-layout/sidebar*.mdx`, `website/app/lib/i18n.ts`)**: Switched all desktop Lab and WebAssembly `SidebarToggle` buttons (and Lab `Ctrl+B`) to crisp single-click two-state toggling (`SidebarExpanded ⇄ SidebarCompact` via `SidebarToggle(mode, SidebarExpanded, SidebarCompact)` and `ToggleCompact()`), updated GoDoc and added bilingual `Picking Two States` / `按需任选两态` guidance explaining `Expanded ⇄ Compact` vs `Expanded ⇄ Collapsed` pairing, updated `TestLabAppShellLayoutAndSidebar`, and used the full `yurui.scc.moe/llms.txt` URL in Quick Start's AI prompt.

## v0.4.2 (2026-12-17)

### Website & WebAssembly Showcase
- **Official Static Website (`website/`, `cmd/webdemo/`)**: Built a pure-static bilingual (EN/ZH) documentation and interactive gallery site using Fumadocs + React Router, compiling Yurui widgets via `cmd/webdemo` to Go WebAssembly (`js/wasm` + WebGL 2) across 27 component stories and a fullscreen 13-page Theme Lab Playground.
- **Theme Sync & Typography**: Added real-time theme synchronization across the website and embedded WASM iframes (`Lavender`, `Sakura`, `Monochrome Ink` × `Dark`/`Light` × `Standard`/`Medium`/`High`), **Outfit** (EN) + **Noto Sans SC** (ZH) display headings and brand wordmark, unified collapsible Fumadocs sidebar across Docs and Components with instant locale switching, and clean single-document viewport scrolling.
- **Markdown for LLMs (`website/app/routes/llms.*.ts`, `website/app/lib/llms-components.ts`)**: Enabled Fumadocs `includeProcessedMarkdown` and pre-rendered `/llms.txt`, `/llms-full.txt`, and per-page `.md` endpoints for all EN/ZH docs and component pages, paired with `Copy Markdown` and `Open` AI action popovers.

### Component & Motion Improvements
- **Non-Squish Collapse & Layout Polish (`yui/split.go`, `yui/layout.go`)**: Preserved uncollapsed content widths inside `Split` and `AppShell` `Inspector` during collapse transitions so text clips cleanly instead of narrowing/rewrapping; added `(*AppShellEl).InspectorElement()`, hid empty layout slots, skipped unnecessary non-password `Input` repaints, and read signals with `Peek` in drag handlers.
- **`EditTable` Max-Height Scroll & Dialog Ergonomics (`yui/edittable.go`, `motion/presets.go`, `cmd/postman/`)**: Wrapped `EditTable` rows in a height-capped `yui.Scroll()` viewport (default `260px`) with `.MaxHeight(px)` and `.TrackScroll(sc)`, pinned non-shrinking headers and `+ Add` footers so adding rows inside `Dialog` never clips beneath the dialog bottom (`cmd/postman` Environment Variables dialog caps at `220px`), and enabled `Collapse(true)` height transitions in `motion.ListItemTransition()`.
- **Control Label Separation (`yui/checkbox.go`, `yui/switch.go`, `yui/radio.go`)**: Split visible `.Text(...)` labels from accessibility-only `.Label(...)` attributes to prevent overlapping caption text on compact checkboxes (`EditTable` header select-all).

### Breaking Changes
- **Removed `StatusBar` & `AppShellScope.Bottom` (`yui/layout.go`)**: Removed `StatusBar`, `StatusItem`, and `AppShellScope.Bottom` along with their demo/doc entries.

### Verification
- Expanded `yui/yui_test.go` with `TestSplitNoTextSquishAndCheckboxA11yLabel`, `TestEditTableMaxHeightAndDialogAddRow`, and `TestAppShellInspectorNoTextSquish` (all passing with zero reactive diagnostics).

## v0.4.1 (2026-12-14)

### Layout & Navigation
- **Desktop Layout Primitives (`yui/sidebar.go`, `yui/layout.go`, `yui/drawer.go`)**: Added three-state `Sidebar` (`SidebarExpanded` / `SidebarCompact` / `SidebarCollapsed`) with zero-jitter icon alignment, side tooltips, collapsible sections, keyboard navigation, drag resizing, and `SidebarToggle`; added `AppShell` (with animated `Inspector` and `ResponsiveSidebar`), `Toolbar`, `PageHeader`, `StatusBar`/`StatusItem`, `VDivider`, `Spacer`, and edge-anchored `Drawer` (`DrawerLeft` / `DrawerRight` / `DrawerBottom`).
- **Animated `Split` & `Tooltip` Placement**: Rebuilt `Split` / `SplitVertical` / `SplitPercent` / `SplitVerticalPercent` with spring-animated `.Collapsed(...)` transitions (`motion.PanelSlide`) and 1:1 drag resizing; added optional `ui.Placement` support to `yui.Tooltip` with untracked-read safety.
- **Lucide Icons**: Added 13 embedded Lucide icons (`panel-left`, `panel-left-close`, `panel-left-open`, `panel-right`, `menu`, `layout-grid`, `sliders-horizontal`, `layers`, `terminal`, `settings`, `folder`, `eye`, `eye-off`) in `yui/icons/`, `yui/icons.go`, and `scripts/sync_icons.go`.

### Password & TOTP Inputs
- **Animated Password Input (`yui/input.go`, `motion/presets.go`)**: Added `PasswordInput` constructor plus `.RevealToggle(bool)`, `.Revealed()`, and `.SetRevealed(bool)`. Toggling dot masking and plaintext plays a synchronized 240ms curtain sweep (`motion.PasswordReveal`) and animated diagonal-slash vector eye toggle.
- **4-Digit / 6-Digit TOTP Input (`yui/totp.go`)**: Added `TOTPInput`, `TOTP4`, and `TOTP6` (default `3-3` grouping for 6-digit codes) with digit filtering, formatted clipboard paste, keyboard navigation, `.Masked(...)`, `.Invalid(...)` damped horizontal shake, and `OnComplete` spring pulse (`motion.DigitPop`).

### Fixes, Lab Redesign & Tests
- **Overlay & Dialog Fixes**: Fixed `Drawer` initial slide direction on `DrawerLeft` and `DrawerBottom`; added default `6px` gap offset on `Popover`; fixed `DatePicker` and `TimePicker` popover anchoring so popups open beneath triggers instead of `(0, 0)`; added critically damped `Height: true` animation (`DialogPanelTransition`), `DialogScope.Panel()`, and overflow clipping to `Dialog` to prevent inner exit animations from clipping outside the panel.
- **Sample Apps (`cmd/lab`, `cmd/postman`)**: Redesigned `cmd/lab` into an airy 13-page component showcase with searchable `Sidebar`, top-right Theme popover, and updated Text Inputs / TOTP demos (removing `Ctrl+digit` page shortcuts and bottom bars); added `Ctrl+B` sidebar toggle to `cmd/postman` and removed its bottom status bar.
- **Verification**: Added unit and zero-diagnostic reactive tests in `yui/yui_test.go` and `cmd/lab/view_test.go` covering layout icons, `Sidebar`, `AppShell`/`Inspector`, `Drawer`, `Split.Collapsed`, `DatePicker`/`TimePicker` anchoring, `PasswordInput` reveal animation, `TOTPInput` 4/6-digit flows, and `Dialog` height transitions.

## v0.4.0 (2026-12-14)

### Breaking Changes
- **MyGo v1.0 Retained Signal Architecture**: Upgraded `github.com/egoist/mygo` from `v0.11.1` to `v1.0.0-beta.13`. Removed explicit `*ui.Context` parameters from `theme` and `yui` constructors, migrated pointer bindings (`*string`, `*bool`, `*int`, `*float64`) to `*ui.Signal[T]` / `ui.Reader[T]` / generic value constraints (`ui.StringValue`, `ui.BoolValue`, `ui.ListValue[T]`), and switched immediate-mode polling (`.Clicked()`, `.Hovered()`, `.Pressed()`) to event callbacks (`OnClick`, `OnChange`, `OnSubmit`) and `style` attributes.
- **Root-Scoped Reactive Theme**: `theme.Apply(tok)` registers a leak-safe `weak.Pointer[ui.Context]` + `runtime.AddCleanup` entry per window, synced via `theme.Signal()`, `theme.Current()`, and `theme.Peek()`, with `style.Color` (`DisableAutoDimming: true`) and `BorderStrong`.
- **Generic Collections (`Table`, `EditTable`, `Schedule`)**: Replaced index-based row callbacks with typed `ui.ListValue[T]` constructors (`Table[T, K, V]`, `EditTable[T, K, V]`, `Schedule[V]`), typed `RowMenu`/`OnActivate` item callbacks, and `EditRowMeta.Enabled *ui.Signal[bool]`.
- **Motion & Painter Updates**: Migrated `motion` presets to `style.Attr` (`ui.Animate`, `Enter`/`Exit`) and converted all canvas borders to MyGo v1.0 `p.Border(rect, color, width, radius)`.

### Improvements & Verification
- **Nested Scroll Containment & Wheel Ergonomics**: Aligned `yui.Scroll()` with MyGo v1.0's 150ms cubic `EaseOut` wheel glide, immediate mid-glide direction reversal (stopping active tracks cleanly), wheel-to-touchpad handoff, same-frame pending baseline tracking, and anti-overscroll / anti-roll-in chaining across `Scroll`, `Table`, `CodeEditor`, `CodeView`, and `TextArea`. Wrapped `CodeEditor`/`CodeView`/`TextArea`'s `ui.TextAreaBase` in `yui.Scroll()` with `Lines(1, 100000)` and click-below-content focus, and added `.TrackScroll(*ui.ScrollState)` to `Table`, `CodeEditor`, and `TextArea`.
- **Widget & Reactive Polish**: Captured `theme.Signal()` at construction across all `yui` widgets so dynamic styling/drawing no longer depends on `ui.Current()`; fixed stacked `Toast` collapse transitions, continuous `Slider` spring damping, focused-hover border precedence on `Input`/`TextArea`/`CodeEditor`, zero-`StaticEffects` static `CodeView`/`EditTable`, conditional `Table` `RowMenu`, typed-nil `*Getter` guards, and composite `Schedule` `ui.For` keys.
- **Migrated Sample Apps (`cmd/lab`, `cmd/postman`)**: Rewrote Lab and Postman apps onto reactive signals, root `theme.Apply` + `ui.Watch`, deferred `windowRef` controller wiring with `win.Update(...)` initial maximized/background sync, `ui.Show`/`ui.For`/`ui.DynamicOn`, and `c.Clipboard().SetText`.
- **Reactive Graph & Interaction Tests**: Expanded `yui/yui_test.go` covering zero reactive diagnostics (`Untracked`, `StaticEffects`, `OwnedWrites`, `DisposedMemos`), live theme switching and external `.Set()` on non-button widgets, focused-hover borders, nested scroll containment & wheel reversal (`Table`/`CodeEditor`/`TextArea`), stacked toasts, conditional `Table.RowMenu`, typed-nil getter safety, and `EditTable` interactions.

## v0.3.0 (2026-12-11)

### Highlights
- **Module & Packaging**: Renamed module path to `github.com/ScaredCube/Yurui`, relaxed `go` directive to `1.27.3` (matching `github.com/egoist/mygo v0.11.1`), added root MIT `LICENSE`, `README.md`, and `CHANGELOG.md`.
- **Lucide SVG Icon System**: Replaced hand-drawn vector paths and Unicode glyphs with lazy `sync.OnceValue`-parsed embedded Lucide SVGs (`yui/icons/`) synced via `scripts/sync_icons.go`.
- **Component Icon Extensions**: Added `.Icon(...)` / `.TrailingIcon(...)` / `.Prefix(...)` / `.Suffix(...)` / `ItemIcon*` / `TabsWithIcons` across `Button`, `Input`, `ContextMenu`, `Badge`, `Alert`, `Dropdown`, `Tabs`, and `Collapsible`.
- **Widget & Interaction Fixes**:
  - Fixed compounded `.Scale(...)` press animation transforms across `Button`, `IconButton`, `Dropdown`, `DatePicker`, `TimePicker`, `Checkbox`, and `Radio` by switching to idempotent `.Transform(ui.Scaling(...))`.
  - Fixed disabled `Input` click-to-focus on icon/padding regions, forwarded `Focus`/`Focused`, enabled `.FillHeight()`, and fixed slot child accumulation when overwriting or clearing icons/affixes.
  - Added theme presets (`Lavender`, `Sakura`, `Monochrome Ink`), contrast tiers, calibrated scroll physics, and Lab / Postman sample apps.
