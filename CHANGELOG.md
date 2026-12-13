# Changelog

## Unreleased (MyGo v1.0 Migration)

### Breaking Changes
- **MyGo v1.0 Retained Signal Architecture**: Upgraded `github.com/egoist/mygo` from `v0.11.1` to `v1.0.0-beta.12`. Removed explicit `*ui.Context` parameters from `theme` and `yui` constructors, migrated pointer bindings (`*string`, `*bool`, `*int`, `*float64`) to `*ui.Signal[T]` / `ui.Reader[T]` / generic value constraints (`ui.StringValue`, `ui.BoolValue`, `ui.ListValue[T]`), and switched immediate-mode polling (`.Clicked()`, `.Hovered()`, `.Pressed()`) to event callbacks (`OnClick`, `OnChange`, `OnSubmit`) and `style` attributes.
- **Root-Scoped Reactive Theme**: `theme.Apply(tok)` registers a leak-safe `weak.Pointer[ui.Context]` + `runtime.AddCleanup` entry per window, synced via `theme.Signal()`, `theme.Current()`, and `theme.Peek()`, with `style.Color` (`DisableAutoDimming: true`) and `BorderStrong`.
- **Generic Collections (`Table`, `EditTable`, `Schedule`)**: Replaced index-based row callbacks with typed `ui.ListValue[T]` constructors (`Table[T, K, V]`, `EditTable[T, K, V]`, `Schedule[T, K, V]`), typed `RowMenu`/`OnActivate` item callbacks, and `EditRowMeta.Enabled *ui.Signal[bool]`.
- **Motion & Painter Updates**: Migrated `motion` presets to `style.Attr` (`ui.Animate`, `Enter`/`Exit`) and converted all canvas borders to MyGo v1.0 `p.Border(rect, color, width, radius)`.

### Improvements & Verification
- **Calibrated Nested Scroll Containment**: Applied `ContainScroll` strictly to `yui.Scroll()` (`ui.ScrollView`) while preserving built-in scroll handlers on `TextAreaBase` and `List`.
- **Migrated Sample Apps (`cmd/lab`, `cmd/postman`)**: Rewrote Lab and Postman apps onto reactive signals, root `theme.Apply` + `ui.Watch`, `ui.Show`/`ui.For`/`ui.DynamicOn`, and `c.Clipboard().SetText`.
- **Reactive Graph & Interaction Tests**: Added `yui/yui_test.go` covering zero reactive diagnostics (`Untracked`, `StaticEffects`, `OwnedWrites`), live theme switching, button disabled/loading guards, segmented tabs settling, toasts, and `EditTable` interactions.

## v0.3.0 (2026-12-11)

### Highlights
- **Module & Packaging**: Renamed module path to `github.com/ScaredCube/Yurui`, relaxed `go` directive to `1.27.3` (matching `github.com/egoist/mygo v0.11.1`), added root MIT `LICENSE`, `README.md`, and `CHANGELOG.md`.
- **Lucide SVG Icon System**: Replaced hand-drawn vector paths and Unicode glyphs with lazy `sync.OnceValue`-parsed embedded Lucide SVGs (`yui/icons/`) synced via `scripts/sync_icons.go`.
- **Component Icon Extensions**: Added `.Icon(...)` / `.TrailingIcon(...)` / `.Prefix(...)` / `.Suffix(...)` / `ItemIcon*` / `TabsWithIcons` across `Button`, `Input`, `ContextMenu`, `Badge`, `Alert`, `Dropdown`, `Tabs`, and `Collapsible`.
- **Widget & Interaction Fixes**:
  - Fixed compounded `.Scale(...)` press animation transforms across `Button`, `IconButton`, `Dropdown`, `DatePicker`, `TimePicker`, `Checkbox`, and `Radio` by switching to idempotent `.Transform(ui.Scaling(...))`.
  - Fixed disabled `Input` click-to-focus on icon/padding regions, forwarded `Focus`/`Focused`, enabled `.FillHeight()`, and fixed slot child accumulation when overwriting or clearing icons/affixes.
  - Added theme presets (`Lavender`, `Sakura`, `Monochrome Ink`), contrast tiers, calibrated scroll physics, and Lab / Postman sample apps.
