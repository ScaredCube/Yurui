# Changelog

## v0.3.0 (2026-12-11)

### Highlights
- **Module & Packaging**: Renamed module path to `github.com/ScaredCube/Yurui`, relaxed `go` directive to `1.27.3` (matching `github.com/egoist/mygo v0.11.1`), added root MIT `LICENSE`, `README.md`, and `CHANGELOG.md`.
- **Lucide SVG Icon System**: Replaced hand-drawn vector paths and Unicode glyphs with lazy `sync.OnceValue`-parsed embedded Lucide SVGs (`yui/icons/`) synced via `scripts/sync_icons.go`.
- **Component Icon Extensions**: Added `.Icon(...)` / `.TrailingIcon(...)` / `.Prefix(...)` / `.Suffix(...)` / `ItemIcon*` / `TabsWithIcons` across `Button`, `Input`, `ContextMenu`, `Badge`, `Alert`, `Dropdown`, `Tabs`, and `Collapsible`.
- **Widget & Interaction Fixes**:
  - Fixed compounded `.Scale(...)` press animation transforms across `Button`, `IconButton`, `Dropdown`, `DatePicker`, `TimePicker`, `Checkbox`, and `Radio` by switching to idempotent `.Transform(ui.Scaling(...))`.
  - Fixed disabled `Input` click-to-focus on icon/padding regions, forwarded `Focus`/`Focused`, enabled `.FillHeight()`, and fixed slot child accumulation when overwriting or clearing icons/affixes.
  - Added theme presets (`Lavender`, `Sakura`, `Monochrome Ink`), contrast tiers, calibrated scroll physics, and Lab / Postman sample apps.
