// Package yui implements the Warm & Quiet opaque native UI component library
// on top of github.com/egoist/mygo/ui headless primitives.
//
// Yurui follows a retained-signal architecture powered by MyGo v1.0:
// constructors accept reactive signals or getters, style updates flow through
// [theme.Signal], and built-in component copy adapts reactively via [LocaleSignal].
//
// # Component Families
//
//   - Actions & Inputs: [Button], [PrimaryButton], [GhostButton], [DangerButton],
//     [IconButton], [SplitButton], [PrimarySplitButton], [DangerSplitButton],
//     [CopyButton], [HoldToConfirm], [ToggleButton], [ToggleGroup], [Input],
//     [PasswordInput], [SearchInput], [NumberInput], [TextArea], [TOTPInput],
//     [TOTP4], [TOTP6], [Tag], [TagGroup], [TagInput], [DropZone].
//   - Selection & Forms: [Checkbox], [CheckboxState], [Switch], [RadioGroup],
//     [Dropdown], [Combobox], [Slider], [Rating], [HalfRating], [ColorSwatch],
//     [ColorPanel], [ColorPicker].
//   - Data & Code: [Table], [EditTable], [TreeView], [CodeView], [CodeEditor],
//     [Calendar], [DatePicker], [TimePicker], [Schedule], [Avatar], [AvatarGroup].
//   - Layout & Navigation: [AppShell], [Sidebar], [Toolbar], [PageHeader],
//     [Split], [SplitVertical], [Scroll], [Tabs], [TabPanel], [Breadcrumb],
//     [Pagination], [Stepper], [CommandPalette], [CommandView], [Collapsible],
//     [Accordion], [Divider], [VDivider], [Spacer], [TitleBar].
//   - Feedback & Overlays: [Card], [Badge], [Alert], [Toast], [Spinner],
//     [Progress], [ProgressRing], [Skeleton], [SkeletonText], [EmptyState],
//     [Kbd], [Dialog], [ConfirmDialog], [Drawer], [Popover], [Popconfirm],
//     [ContextMenu], [Tooltip].
//
// # Localization
//
// Built-in component strings (such as Calendar weekdays/Today, DatePicker
// placeholders, TimePicker labels, Schedule views, and accessibility labels)
// default to English ([LocaleEN]) and can be switched at runtime per window
// context with [SetLocale]:
//
//	yui.SetLocale(yui.LocaleZH())
//
// Partial [Locale] values are merged over [LocaleEN] so applications only need
// to specify the fields they wish to customize.
//
// # Theming
//
// Components automatically subscribe to the current window context's theme via
// [theme.Signal]. Call [theme.Apply] inside your window setup to switch
// presets, light/dark mode, contrast levels, or custom font families.
package yui
