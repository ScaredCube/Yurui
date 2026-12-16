import type { Locale } from '~/lib/i18n';

export interface ChapterMeta {
  id: string;
  number: string;
  title: Record<Locale, string>;
  description: Record<Locale, string>;
}

export interface ComponentStory {
  id: string;
  chapterId: string;
  slug: string;
  title: Record<Locale, string>;
  summary: Record<Locale, string>;
  pkg: 'yui' | 'theme' | 'motion';
  sourceFile: string;
  pkgSymbol: string;
  canvasHeight: number;
  keywords: string[];
  snippet: string;
  constructors: string[];
  methods: string[];
}

export const CHAPTERS: ChapterMeta[] = [
  {
    id: 'actions-badges',
    number: '01',
    title: { en: 'Actions & Badges', zh: '操作与徽章' },
    description: {
      en: 'Tactile spring-scaled buttons, toolbar icon actions, semantic tags, and shortcut keycaps.',
      zh: '具备弹簧按压反馈的按钮、工具栏图标按钮、语义徽章与快捷键键帽。',
    },
  },
  {
    id: 'inputs-selection',
    number: '02',
    title: { en: 'Inputs & Selection', zh: '输入与选择' },
    description: {
      en: 'Text inputs, animated password curtain reveal, TOTP verification codes, toggles, radios, dropdowns, and sliders.',
      zh: '单行/多行文本输入、密码窗帘显隐动画、TOTP 验证码、开关、复选框、单选框、下拉与滑块。',
    },
  },
  {
    id: 'navigation-layout',
    number: '03',
    title: { en: 'Navigation & Layout', zh: '导航与布局' },
    description: {
      en: 'Segmented tabs, disclosure accordions, three-state resizable sidebars, AppShell frames, splits, and cards.',
      zh: '分段标签页、折叠面板、三态可调侧边栏、AppShell 桌面应用框架、分栏面板与卡片容器。',
    },
  },
  {
    id: 'overlays-feedback',
    number: '04',
    title: { en: 'Overlays & Feedback', zh: '浮层与反馈' },
    description: {
      en: 'Modal dialogs, edge-anchored drawers, frosted popovers, context menus, alerts, toasts, and progress indicators.',
      zh: '模态对话框、边缘抽屉、磨砂气泡、右键上下文菜单、提示横幅、Toast 与进度指示器。',
    },
  },
  {
    id: 'data-code-time',
    number: '05',
    title: { en: 'Data, Code & Time', zh: '数据、代码与日程' },
    description: {
      en: 'Virtualized tables, inline-editable grids, syntax-highlighted code editors, pickers, calendars, and schedules.',
      zh: '虚拟化表格、行内可编辑表格、语法高亮代码编辑器、日期/时间选择器、日历与周日程表。',
    },
  },
];

export const STORIES: ComponentStory[] = [
  // ── 01 Actions & Badges ──────────────────────────────────────────────────
  {
    id: 'button',
    chapterId: 'actions-badges',
    slug: 'button',
    title: { en: 'Button', zh: 'Button 按钮' },
    summary: {
      en: 'Fluent-builder action buttons with 0.97 spring press scaling, loading spinner, and leading/trailing Lucide icons.',
      zh: '支持 0.97 弹簧按压缩放、加载态旋转指示与前后置 Lucide 图标的链式构造按钮。',
    },
    pkg: 'yui',
    sourceFile: 'yui/button.go',
    pkgSymbol: 'ButtonEl',
    canvasHeight: 380,
    keywords: ['button', 'primary', 'ghost', 'danger', 'loading', 'icon', '按钮'],
    snippet: `count := ui.NewSignal(0)
loading := ui.NewSignal(false)

ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
\tyui.PrimaryButton(func() string {
\t\treturn fmt.Sprintf("Primary (%d)", count.Get())
\t}).OnClick(func() { count.Set(count.Peek() + 1) })

\tyui.Button("Secondary").Icon(yui.IconPlus())
\tyui.GhostButton("Ghost").TrailingIcon(yui.IconChevronRight())
\tyui.DangerButton("Reset").OnClick(func() { count.Set(0) })
\tyui.PrimaryButton("Save").Loading(loading).Size(yui.SizeLG)
})`,
    constructors: [
      'yui.Button[V ui.StringValue](label V) *ButtonEl',
      'yui.PrimaryButton[V ui.StringValue](label V) *ButtonEl',
      'yui.GhostButton[V ui.StringValue](label V) *ButtonEl',
      'yui.DangerButton[V ui.StringValue](label V) *ButtonEl',
    ],
    methods: [
      '.Variant(VariantSecondary | VariantPrimary | VariantGhost | VariantDanger)',
      '.Size(SizeSM | SizeMD | SizeLG)',
      '.Icon(icon) / .TrailingIcon(icon)',
      '.Loading(boolOrSignal) / .Disabled(boolOrSignal)',
      '.OnClick(func()) / .FillWidth() / .Width(px)',
    ],
  },
  {
    id: 'icon-button',
    chapterId: 'actions-badges',
    slug: 'icon-button',
    title: { en: 'IconButton', zh: 'IconButton 图标按钮' },
    summary: {
      en: 'Compact square action buttons with stable anchor bounds and active toggle state.',
      zh: '紧凑方形图标按钮，按压时仅内部图标缩放而不影响外部锚点布局，支持激活态切换。',
    },
    pkg: 'yui',
    sourceFile: 'yui/iconbutton.go',
    pkgSymbol: 'IconButtonEl',
    canvasHeight: 300,
    keywords: ['iconbutton', 'icon', 'toolbar', 'toggle', 'pin', '图标按钮'],
    snippet: `pinned := ui.NewSignal(false)

pin := yui.IconButton("Pin panel", func() *ui.SVG {
\tif pinned.Get() {
\t\treturn yui.IconStarFilled()
\t}
\treturn yui.IconStar()
}).Active(pinned).OnClick(func() {
\tpinned.Set(!pinned.Peek())
})

yui.Tooltip(pin.Element(), "Pin item")
yui.IconButton("Run", yui.IconPlay()).Variant(yui.VariantPrimary)
yui.IconButton("Delete", yui.IconTrash()).Variant(yui.VariantDanger)`,
    constructors: [
      'yui.IconButton[L ui.StringValue](label L, icon any) *IconButtonEl',
      'yui.SidebarToggle(mode *ui.Signal[SidebarMode], modes ...SidebarMode) *IconButtonEl',
    ],
    methods: [
      '.Variant(v ButtonVariant) / .Size(sz ControlSize)',
      '.Active(boolOrSignal) / .Disabled(boolOrSignal)',
      '.OnClick(func()) / .Element() ui.Element',
    ],
  },
  {
    id: 'badge',
    chapterId: 'actions-badges',
    slug: 'badge',
    title: { en: 'Badge', zh: 'Badge 徽章' },
    summary: {
      en: 'Semantic status, HTTP method, and metric tags with soft, outline, solid, and pill variants.',
      zh: '语义状态、HTTP 方法与指标标签，提供 Soft、Outline、Solid 与胶囊 Pill 变体。',
    },
    pkg: 'yui',
    sourceFile: 'yui/badge.go',
    pkgSymbol: 'BadgeEl',
    canvasHeight: 280,
    keywords: ['badge', 'tag', 'pill', 'status', 'tone', '徽章', '标签'],
    snippet: `ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
\tyui.Badge("GET").Tone(yui.ToneSuccess).Size(yui.SizeSM).Mono()
\tyui.Badge("POST").Tone(yui.ToneWarning).Size(yui.SizeSM).Mono()
\tyui.Badge("200 OK").Tone(yui.ToneSuccess).Variant(yui.BadgeOutline).Mono()
\tyui.Badge("500").Tone(yui.ToneDanger).Variant(yui.BadgeSolid).Mono()
\tyui.Badge("Verified").Icon(yui.IconSuccess()).Tone(yui.ToneAccent).Pill()
})`,
    constructors: ['yui.Badge[V ui.StringValue](text V) *BadgeEl'],
    methods: [
      '.Tone(ToneNeutral | ToneAccent | ToneSuccess | ToneWarning | ToneDanger)',
      '.Variant(BadgeSoft | BadgeOutline | BadgeSolid)',
      '.Size(sz ControlSize) / .Icon(icon) / .Mono() / .Pill() / .Color(s.Color)',
    ],
  },
  {
    id: 'kbd',
    chapterId: 'actions-badges',
    slug: 'kbd',
    title: { en: 'Kbd', zh: 'Kbd 快捷键键帽' },
    summary: {
      en: 'Subtle monospace desktop keycap badges for keyboard shortcut hints.',
      zh: '等宽桌面快捷键提示键帽，适配工具栏与菜单项提示。',
    },
    pkg: 'yui',
    sourceFile: 'yui/kbd.go',
    pkgSymbol: 'KbdEl',
    canvasHeight: 220,
    keywords: ['kbd', 'shortcut', 'hotkey', 'keycap', '快捷键'],
    snippet: `ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
\tyui.Kbd("Ctrl+B")
\tyui.Kbd("Ctrl+Enter")
\tyui.Kbd("Tab")
\tyui.Kbd("Esc")
})`,
    constructors: ['yui.Kbd[V ui.StringValue](keys V) *KbdEl'],
    methods: ['.Element() ui.Element'],
  },

  // ── 02 Inputs & Selection ────────────────────────────────────────────────
  {
    id: 'input',
    chapterId: 'inputs-selection',
    slug: 'input',
    title: { en: 'Input & Field', zh: 'Input 输入框与字段' },
    summary: {
      en: 'Single-line inputs with leading/trailing icons, text affixes, validation state, and inline composition.',
      zh: '支持前后图标、文本前后缀、校验错误态以及与下拉框/按钮组合的单行输入框。',
    },
    pkg: 'yui',
    sourceFile: 'yui/input.go',
    pkgSymbol: 'InputEl',
    canvasHeight: 380,
    keywords: ['input', 'field', 'prefix', 'suffix', 'validation', 'search', '输入框'],
    snippet: `workspace := ui.NewSignal("")
amount := ui.NewSignal("0.00")

yui.Field("Workspace", "", false, func() {
\tyui.Input(workspace).
\t\tIcon(yui.IconSearch()).
\t\tPlaceholder("Studio Core").
\t\tWidth(220)
})

yui.Field("Amount", "", false, func() {
\tyui.Input(amount).Prefix("$").Suffix("USD").Width(200)
})`,
    constructors: [
      'yui.Input(value *ui.Signal[string]) *InputEl',
      'yui.Field[L, H ui.StringValue, E ui.BoolValue](label L, helper H, isError E, content func()) ui.Element',
    ],
    methods: [
      '.Placeholder(p) / .Label(l) / .Icon(svg) / .TrailingIcon(svg)',
      '.Prefix(text) / .Suffix(text) / .Monospace()',
      '.Invalid(boolOrSignal) / .Disabled(boolOrSignal) / .ReadOnly(boolOrSignal)',
      '.OnChange(func()) / .OnSubmit(func()) / .Width(px) / .FillWidth()',
    ],
  },
  {
    id: 'password-totp',
    chapterId: 'inputs-selection',
    slug: 'password-totp',
    title: { en: 'Password & TOTPInput', zh: 'Password 与 TOTP 验证码' },
    summary: {
      en: 'Synchronized 240ms curtain-reveal PasswordInput plus 4/6-digit segmented TOTP inputs with spring completion & shake.',
      zh: '具备 240ms 窗帘扫光动画的密码框，以及支持分段粘贴、完成弹簧脉冲与错误震动的 4/6 位 TOTP 输入框。',
    },
    pkg: 'yui',
    sourceFile: 'yui/totp.go',
    pkgSymbol: 'TOTPInputEl',
    canvasHeight: 420,
    keywords: ['password', 'totp', 'otp', 'pin', 'verification', '密码', '验证码'],
    snippet: `secret := ui.NewSignal("yurui-secret-99")
code := ui.NewSignal("")
invalid := ui.NewSignal(false)

yui.PasswordInput(secret).Placeholder("Enter password").Width(260)

yui.TOTP6(code).
\tLabel("6-Digit TOTP").
\tInvalid(invalid).
\tOnChange(func() { invalid.Set(false) }).
\tOnComplete(func(v string) {
\t\tif v == "000000" {
\t\t\tinvalid.Set(true)
\t\t\treturn
\t\t}
\t\tyui.ShowToast("Verified", v, yui.ToneSuccess)
\t})`,
    constructors: [
      'yui.PasswordInput(value *ui.Signal[string]) *InputEl',
      'yui.TOTP6(value *ui.Signal[string]) *TOTPInputEl',
      'yui.TOTP4(value *ui.Signal[string]) *TOTPInputEl',
      'yui.TOTPInput(value *ui.Signal[string], digits ...int) *TOTPInputEl',
    ],
    methods: [
      'PasswordInput: .RevealToggle(bool) / .Revealed() bool / .SetRevealed(bool)',
      'TOTPInput: .Masked(boolOrSignal) / .Invalid(boolOrSignal) / .Groups(sizes ...int)',
      'TOTPInput: .Alphanumeric() / .OnComplete(func(string)) / .OnChange(func())',
    ],
  },
  {
    id: 'textarea',
    chapterId: 'inputs-selection',
    slug: 'textarea',
    title: { en: 'TextArea', zh: 'TextArea 多行文本域' },
    summary: {
      en: 'Scrollable multi-line text area with nested scroll containment, validation border, and reactive memos.',
      zh: '内置嵌套滚动隔离的多行文本域，支持实时校验边框与辅助提示。',
    },
    pkg: 'yui',
    sourceFile: 'yui/textarea.go',
    pkgSymbol: 'TextAreaEl',
    canvasHeight: 300,
    keywords: ['textarea', 'multiline', 'notes', 'validation', '文本域'],
    snippet: `notes := ui.NewSignal("Smooth spring physics with 100% opaque surfaces.")
errShort := ui.NewMemo(func() bool {
\treturn len(strings.TrimSpace(notes.Get())) < 12
})

yui.Field("Notes", "Minimum 12 characters", errShort, func() {
\tyui.TextArea(notes).
\t\tPlaceholder("Describe changes...").
\t\tHeight(120).
\t\tInvalid(errShort).
\t\tFillWidth()
})`,
    constructors: ['yui.TextArea(value *ui.Signal[string]) *TextAreaEl'],
    methods: [
      '.Placeholder(p) / .Label(l) / .Monospace()',
      '.Invalid(boolOrSignal) / .Disabled(boolOrSignal) / .ReadOnly(boolOrSignal)',
      '.Height(px) / .MinHeight(px) / .FillWidth() / .TrackScroll(*ui.ScrollState)',
    ],
  },
  {
    id: 'switch-checkbox',
    chapterId: 'inputs-selection',
    slug: 'switch-checkbox',
    title: { en: 'Switch & Checkbox', zh: 'Switch 开关与 Checkbox 复选框' },
    summary: {
      en: 'Velocity-stretched pill switches and tri-state checkboxes (off / on / mixed) with spring check pop.',
      zh: '带拇指拉伸弹簧动画的开关与支持三态（全选/未选/半选）的复选框。',
    },
    pkg: 'yui',
    sourceFile: 'yui/switch.go',
    pkgSymbol: 'SwitchEl',
    canvasHeight: 360,
    keywords: ['switch', 'toggle', 'checkbox', 'tristate', 'mixed', '开关', '复选框'],
    snippet: `enabled := ui.NewSignal(true)
state := ui.NewSignal(ui.CheckMixed)

yui.Switch(enabled, "Spring Physics").Size(yui.SizeMD)
yui.CheckboxState(state, "All Modules").OnChange(func() {
\tif state.Peek() == ui.CheckOn {
\t\t// select all children
\t}
})`,
    constructors: [
      'yui.Switch[V ui.StringValue](on *ui.Signal[bool], label V) *SwitchEl',
      'yui.Checkbox[V ui.StringValue](checked *ui.Signal[bool], label V) *CheckboxEl',
      'yui.CheckboxState[V ui.StringValue](state *ui.Signal[ui.CheckState], label V) *CheckboxEl',
    ],
    methods: [
      '.Size(SizeSM | SizeMD | SizeLG)',
      '.Disabled(boolOrSignal) / .OnChange(func()) / .Label(label)',
    ],
  },
  {
    id: 'radio-dropdown',
    chapterId: 'inputs-selection',
    slug: 'radio-dropdown',
    title: { en: 'Radio & Dropdown', zh: 'Radio 单选框与 Dropdown 下拉选择' },
    summary: {
      en: 'Arrow-key navigable RadioGroups and anchored Dropdown menus with icon & per-option color support.',
      zh: '支持方向键导航的单选框组，以及支持图标与逐项着色的下拉选择菜单。',
    },
    pkg: 'yui',
    sourceFile: 'yui/dropdown.go',
    pkgSymbol: 'DropdownEl',
    canvasHeight: 380,
    keywords: ['radio', 'radiogroup', 'dropdown', 'select', '单选', '下拉'],
    snippet: `density := ui.NewSignal("comfortable")
backendIdx := ui.NewSignal(0)

yui.RadioGroup(func() {
\tyui.Radio(density, "compact", "Compact (28px)")
\tyui.Radio(density, "comfortable", "Comfortable (32px)")
}).Label("Density")

yui.Dropdown(backendIdx, []string{"WebGL 2", "Direct3D 11", "Metal"}).
\tIcon(yui.IconPanelTop()).
\tWidth(180)`,
    constructors: [
      'yui.Radio[T comparable, V ui.StringValue](selected *ui.Signal[T], value T, label V) *RadioEl',
      'yui.RadioGroup(fn func()) *RadioGroupEl',
      'yui.Dropdown(selected *ui.Signal[int], options []string) *DropdownEl',
    ],
    methods: [
      'RadioGroup: .Row() / .Gap(px) / .Label(string)',
      'Dropdown: .Icon(svg) / .Mono() / .OptionColor(func(int) s.Color) / .Width(px) / .Size(sz)',
    ],
  },
  {
    id: 'slider',
    chapterId: 'inputs-selection',
    slug: 'slider',
    title: { en: 'Slider', zh: 'Slider 滑块' },
    summary: {
      en: 'Continuous and stepped range sliders with spring thumb snapping and keyboard step support.',
      zh: '支持连续调节与固定步长吸附的滑块组件，内置弹簧拇指缩放反馈。',
    },
    pkg: 'yui',
    sourceFile: 'yui/slider.go',
    pkgSymbol: 'SliderEl',
    canvasHeight: 340,
    keywords: ['slider', 'range', 'step', '滑块'],
    snippet: `gain := ui.NewSignal(64.0)
quality := ui.NewSignal(60.0)

yui.Slider(gain, 0, 100).Label("Gain").FillWidth()
yui.StepSlider(quality, 0, 100, 20).Label("Quality").FillWidth()`,
    constructors: [
      'yui.Slider(value *ui.Signal[float64], lo, hi float64, opts ...ui.SliderOptions) *SliderEl',
      'yui.StepSlider(value *ui.Signal[float64], lo, hi, step float64) *SliderEl',
    ],
    methods: [
      '.Label(string) / .Disabled(boolOrSignal)',
      '.OnChange(func()) / .Width(px) / .FillWidth() / .Grow(f)',
    ],
  },

  // ── 03 Navigation & Layout ───────────────────────────────────────────────
  {
    id: 'tabs',
    chapterId: 'navigation-layout',
    slug: 'tabs',
    title: { en: 'Tabs & TabPanels', zh: 'Tabs 分段标签与面板' },
    summary: {
      en: 'Segmented tab strip with spring-sliding active pill paired with directional cross-sliding TabPanels.',
      zh: '带弹簧滑动指示胶囊的分段标签栏，配合方向感知的 TabPanels 页面切换动画。',
    },
    pkg: 'yui',
    sourceFile: 'yui/tabs.go',
    pkgSymbol: 'TabsEl',
    canvasHeight: 360,
    keywords: ['tabs', 'segmented', 'tabpanels', '标签页', '切换'],
    snippet: `active := ui.NewSignal(0)

yui.Tabs(active, "Overview", "Tokens", "Physics", "Accessibility")
yui.TabPanels(active, func(idx int) {
\t// Renders each panel with directional spring slide
\tyui.Card().FillWidth().Children(func() {
\t\tui.Text(fmt.Sprintf("Panel #%d", idx))
\t})
})`,
    constructors: [
      'yui.Tabs(active *ui.Signal[int], items ...string) *TabsEl',
      'yui.TabsWithIcons(active *ui.Signal[int], items ...TabItem) *TabsEl',
      'yui.TabPanels(active ui.Reader[int], render func(index int)) *TabPanelsEl',
    ],
    methods: [
      'Tabs: .Size(sz ControlSize) / .FullWidth() / .OnChange(func())',
      'TabPanels: .Fill() / .Height(px) / .Distance(px)',
    ],
  },
  {
    id: 'collapsible-accordion',
    chapterId: 'navigation-layout',
    slug: 'collapsible-accordion',
    title: { en: 'Collapsible & Accordion', zh: 'Collapsible 与 Accordion 手风琴' },
    summary: {
      en: 'Smoothly expanding disclosure sections and keyboard-navigable accordion groups.',
      zh: '平滑展开的单个折叠区域与支持键盘上下导航的组合手风琴。',
    },
    pkg: 'yui',
    sourceFile: 'yui/collapsible.go',
    pkgSymbol: 'AccordionEl',
    canvasHeight: 400,
    keywords: ['collapsible', 'accordion', 'disclosure', '折叠', '手风琴'],
    snippet: `open := ui.NewSignal(false)
sec1 := ui.NewSignal(true)
sec2 := ui.NewSignal(false)

yui.Collapsible("GPU Render Pipeline", open, func() {
\tyui.Alert("Hardware Accelerated", "Runs in WebGL 2.").Tone(yui.ToneAccent).FillWidth()
}).Icon(yui.IconInfo())

yui.Accordion(func(acc *yui.AccordionScope) {
\tacc.Item("Backends", sec1, func() { ui.Text("Windows, macOS, Linux, WebAssembly") })
\tacc.Item("Keyboard", sec2, func() { ui.Text("Up/Down/Home/End navigation") })
})`,
    constructors: [
      'yui.Collapsible[V ui.StringValue](title V, open *ui.Signal[bool], content func()) *CollapsibleEl',
      'yui.Accordion(fn func(a *AccordionScope)) *AccordionEl',
    ],
    methods: [
      'Collapsible: .Icon(svg) / .OnChange(func())',
      'AccordionScope: .Item(title, open, content) / .ItemIcon(title, icon, open, content)',
    ],
  },
  {
    id: 'sidebar',
    chapterId: 'navigation-layout',
    slug: 'sidebar',
    title: { en: 'Sidebar', zh: 'Sidebar 三态侧边栏' },
    summary: {
      en: 'Three-state (Expanded / Compact / Collapsed) desktop sidebar with zero-jitter icons, badges, side tooltips, and pointer drag resizing.',
      zh: '支持展开、窄图标栏与完全折叠三态的桌面侧边栏，具备零抖动图标对齐、徽章、侧边提示与拖拽调宽。',
    },
    pkg: 'yui',
    sourceFile: 'yui/sidebar.go',
    pkgSymbol: 'SidebarEl',
    canvasHeight: 420,
    keywords: ['sidebar', 'navigation', 'rail', 'collapsible', '侧边栏'],
    snippet: `mode := ui.NewSignal(yui.SidebarExpanded)
selected := ui.NewSignal("overview")
width := ui.NewSignal(float32(216))

yui.Sidebar(mode, selected, func(sc *yui.SidebarScope) {
\tsc.Section("WORKSPACE", func() {
\t\tsc.Item("overview", yui.IconLayoutGrid(), "Overview")
\t\tsc.Item("inbox", yui.IconLayers(), "Inbox").Badge("4").BadgeTone(yui.ToneAccent)
\t})
}).ExpandedWidth(216).CompactWidth(56).Resizable(width, 160, 290)`,
    constructors: [
      'yui.Sidebar(mode *ui.Signal[SidebarMode], selected *ui.Signal[string], ...) *SidebarEl',
      'yui.SidebarToggle(mode *ui.Signal[SidebarMode], modes ...SidebarMode) *IconButtonEl',
    ],
    methods: [
      '.ExpandedWidth(w) / .CompactWidth(w) / .Side(SidebarLeft | SidebarRight)',
      '.Resizable(widthSig, minW, maxW) / .SnapCompactThreshold(px)',
      'SidebarScope: .Header(fn) / .Footer(fn) / .Section(title, fn) / .CollapsibleSection(title, open, fn) / .Item(id, icon, label)',
    ],
  },
  {
    id: 'app-shell',
    chapterId: 'navigation-layout',
    slug: 'app-shell',
    title: { en: 'AppShell & Chrome', zh: 'AppShell 应用框架与工具栏' },
    summary: {
      en: 'Composable desktop frame uniting Top Toolbar, responsive Sidebar, Main PageHeader, animated Inspector, and StatusBar.',
      zh: '组合顶部 Toolbar、响应式侧边栏、主区 PageHeader、动画右侧 Inspector 与底部 StatusBar 的桌面框架。',
    },
    pkg: 'yui',
    sourceFile: 'yui/layout.go',
    pkgSymbol: 'AppShellEl',
    canvasHeight: 380,
    keywords: ['appshell', 'toolbar', 'pageheader', 'inspector', 'statusbar', '框架'],
    snippet: `inspectorOpen := ui.NewSignal(true)

yui.AppShell(func(sh *yui.AppShellScope) {
\tsh.Top(func() {
\t\tyui.Toolbar().Compact().Leading(func() { yui.Badge("AppShell") })
\t})
\tsh.Main(func() {
\t\tyui.PageHeader("Canvas", "Main area resizes smoothly").BorderBottom(true)
\t})
\tsh.Inspector(inspectorOpen, func() {
\t\tui.Text("Properties & metadata")
\t})
}).InspectorWidth(210)`,
    constructors: [
      'yui.AppShell(fn func(sh *AppShellScope)) *AppShellEl',
      'yui.Toolbar() *ToolbarEl',
      'yui.PageHeader[T, S ui.StringValue](title T, subtitle S) *PageHeaderEl',
      'yui.StatusBar() *StatusBarEl',
    ],
    methods: [
      'AppShellScope: .Top(fn) / .Sidebar(fn) / .Main(fn) / .Inspector(open, fn) / .Bottom(fn)',
      'AppShellEl: .InspectorWidth(px) / .InspectorResizable(sig, min, max) / .ResponsiveSidebar(mode, compactBelow, collapseBelow)',
    ],
  },
  {
    id: 'split',
    chapterId: 'navigation-layout',
    slug: 'split',
    title: { en: 'Split', zh: 'Split 可折叠分栏' },
    summary: {
      en: '1:1 pointer-drag resizable split container with double-click reset, arrow nudging, and spring collapse.',
      zh: '支持 1:1 跟手拖拽调宽、双击重置、键盘微调与弹簧折叠动画的分栏容器。',
    },
    pkg: 'yui',
    sourceFile: 'yui/split.go',
    pkgSymbol: 'SplitEl',
    canvasHeight: 340,
    keywords: ['split', 'pane', 'divider', 'resizable', 'collapse', '分栏'],
    snippet: `paneWidth := ui.NewSignal(float32(200))
collapsed := ui.NewSignal(false)

yui.Split(paneWidth,
\tfunc() { ui.Text("Primary Pane") },
\tfunc() { ui.Text("Secondary Pane") },
).Limits(120, 340).Reset(200).Collapsed(collapsed).Fill()`,
    constructors: [
      'yui.Split(size *ui.Signal[float32], first, second func()) *SplitEl',
      'yui.SplitVertical(size *ui.Signal[float32], first, second func()) *SplitEl',
      'yui.SplitPercent(pct *ui.Signal[float32], first, second func()) *SplitEl',
      'yui.SplitVerticalPercent(pct *ui.Signal[float32], first, second func()) *SplitEl',
    ],
    methods: [
      '.Limits(min, max) / .Reset(px) / .Collapsed(boolOrSignal)',
      '.Second() / .Fill() / .FillWidth() / .OnChange(func())',
    ],
  },
  {
    id: 'card-chrome',
    chapterId: 'navigation-layout',
    slug: 'card-chrome',
    title: { en: 'Card, Divider & StatusBar', zh: 'Card 卡片、分割线与状态栏' },
    summary: {
      en: '100% opaque Surface and Elevated cards paired with 1px hairlines and 28px bottom StatusBars.',
      zh: '100% 不透明 Surface 与 Elevated 层级卡片、1px 分割线以及 28px 底部状态栏。',
    },
    pkg: 'yui',
    sourceFile: 'yui/card.go',
    pkgSymbol: 'CardEl',
    canvasHeight: 360,
    keywords: ['card', 'divider', 'vdivider', 'statusbar', '卡片', '状态栏'],
    snippet: `yui.Card().Elevated().FillWidth().Children(func() {
\tyui.CardHeader("Elevated Card", "BgElevated · ShadowSubtle")
\tyui.Divider()
\tui.Text("Emphasized callout container.")
})

yui.StatusBar().Leading(func() {
\tyui.StatusItem(yui.IconSuccess(), "Ready")
})`,
    constructors: [
      'yui.Card() *CardEl',
      'yui.CardHeader[T, S ui.StringValue](title T, subtitle S) ui.Element',
      'yui.Divider() ui.Element / yui.VDivider() *VDividerEl',
      'yui.StatusBar() *StatusBarEl / yui.StatusItem(icon, text) *StatusItemEl',
    ],
    methods: [
      'Card: .Elevated() / .Padding(...) / .Gap(px) / .Width(px) / .FillWidth() / .Grow(f)',
    ],
  },

  // ── 04 Overlays & Feedback ───────────────────────────────────────────────
  {
    id: 'dialog',
    chapterId: 'overlays-feedback',
    slug: 'dialog',
    title: { en: 'Dialog', zh: 'Dialog 模态对话框' },
    summary: {
      en: 'Centered modal panel with scrim backdrop, critically damped height transition, and Escape/outside dismissal.',
      zh: '带半透明遮罩、临界阻尼高度动画与 Esc / 点击外部关闭的居中模态对话框。',
    },
    pkg: 'yui',
    sourceFile: 'yui/dialog.go',
    pkgSymbol: 'DialogScope',
    canvasHeight: 340,
    keywords: ['dialog', 'modal', 'scrim', '对话框', '弹窗'],
    snippet: `open := ui.NewSignal(false)
name := ui.NewSignal("Studio Preset")

yui.PrimaryButton("Open Dialog").OnClick(func() { open.Set(true) })

yui.Dialog(open, func(d *yui.DialogScope) {
\td.Header("New Workspace", "Configure a Warm & Quiet profile.")
\td.Body(func() {
\t\tyui.Input(name).Label("Profile Name").FillWidth()
\t})
\td.Footer(func() {
\t\tyui.Button("Cancel").OnClick(d.Close)
\t\tyui.PrimaryButton("Create").OnClick(d.Close)
\t})
})`,
    constructors: ['yui.Dialog(open *ui.Signal[bool], fn func(d *DialogScope))'],
    methods: [
      'DialogScope: .Width(px) / .Header(title, desc) / .Body(fn) / .Footer(fn) / .Close() / .Panel()',
    ],
  },
  {
    id: 'drawer',
    chapterId: 'overlays-feedback',
    slug: 'drawer',
    title: { en: 'Drawer', zh: 'Drawer 边缘抽屉' },
    summary: {
      en: 'Edge-anchored slide-over panels (Left, Right, Bottom sheet) with scrollable body and pinned footer.',
      zh: '支持左、右、底三方向滑出的边缘抽屉面板，自带可滚动正文与固定底栏。',
    },
    pkg: 'yui',
    sourceFile: 'yui/drawer.go',
    pkgSymbol: 'DrawerScope',
    canvasHeight: 340,
    keywords: ['drawer', 'sheet', 'slideover', '抽屉', '底部面板'],
    snippet: `open := ui.NewSignal(false)

yui.PrimaryButton("Right Drawer").OnClick(func() { open.Set(true) })

yui.Drawer(open, func(d *yui.DrawerScope) {
\td.Side(yui.DrawerRight).Size(320)
\td.Header("Inspector Drawer", "Anchored to the right edge.")
\td.Body(func() { ui.Text("Drawer body content") })
\td.Footer(func() { yui.PrimaryButton("Done").OnClick(d.Close) })
})`,
    constructors: ['yui.Drawer(open *ui.Signal[bool], fn func(d *DrawerScope))'],
    methods: [
      '.Side(DrawerRight | DrawerLeft | DrawerBottom) / .Size(px)',
      '.Header(title, desc) / .Body(fn) / .Footer(fn) / .Close()',
    ],
  },
  {
    id: 'popover-tooltip',
    chapterId: 'overlays-feedback',
    slug: 'popover-tooltip',
    title: { en: 'Popover & Tooltip', zh: 'Popover 气泡与 Tooltip 提示' },
    summary: {
      en: 'Anchored floating popovers (with optional Frosted surface) and placement-aware hover tooltips.',
      zh: '锚定触发器的浮动 Popover（支持 Frosted 毛玻璃选项）与支持方向配置的 Tooltip 悬浮提示。',
    },
    pkg: 'yui',
    sourceFile: 'yui/popover.go',
    pkgSymbol: 'PopoverScope',
    canvasHeight: 360,
    keywords: ['popover', 'tooltip', 'overlay', 'placement', '气泡', '提示'],
    snippet: `open := ui.NewSignal(false)

trigger := yui.Button("Open Popover").OnClick(func() {
\topen.Set(!open.Peek())
})

yui.Popover(trigger.Element(), open, func(p *yui.PopoverScope) {
\tp.Width(248).Frosted()
\tui.Text("Overlay Settings")
\tyui.Button("Done").Size(yui.SizeSM).OnClick(p.Close)
})

yui.Tooltip(trigger.Element(), "Anchored tooltip", ui.Placement{Side: ui.SideRight, Offset: 8})`,
    constructors: [
      'yui.Popover(anchor ui.Element, open *ui.Signal[bool], fn func(p *PopoverScope), place ...ui.Placement)',
      'yui.Tooltip[V ui.StringValue](anchor ui.Element, text V, place ...ui.Placement)',
    ],
    methods: [
      'PopoverScope: .Width(px) / .Padding(...) / .Frosted() / .Close() / .Panel()',
    ],
  },
  {
    id: 'context-menu',
    chapterId: 'overlays-feedback',
    slug: 'context-menu',
    title: { en: 'ContextMenu', zh: 'ContextMenu 上下文菜单' },
    summary: {
      en: 'Right-click popup menus with sections, SVG icons, shortcut hints, separators, and danger actions.',
      zh: '右键唤起的上下文菜单，支持分组标题、图标、快捷键提示、分割线与危险操作项。',
    },
    pkg: 'yui',
    sourceFile: 'yui/menu.go',
    pkgSymbol: 'MenuScope',
    canvasHeight: 320,
    keywords: ['contextmenu', 'menu', 'rightclick', '右键菜单'],
    snippet: `menuOpen := ui.NewSignal(false)
row := ui.Row().Style(s.Padding(10, 14)).Children(func() {
\tyui.Badge("GET").Tone(yui.ToneSuccess).Mono()
\tui.Text("/api/users")
})

yui.ContextMenu(row, menuOpen, func(m *yui.MenuScope) {
\tm.Section("Endpoint")
\tm.ItemIconShortcut(yui.IconCopy(), "Copy Path", "Ctrl+C", func() {})
\tm.Separator()
\tm.DangerItemIcon(yui.IconTrash(), "Delete", func() {})
})`,
    constructors: ['yui.ContextMenu(target ui.Element, open *ui.Signal[bool], fn func(m *MenuScope))'],
    methods: [
      'MenuScope: .Section(title) / .Item(label, fn) / .ItemIcon(svg, label, fn)',
      '.ItemIconShortcut(svg, label, shortcut, fn) / .DangerItemIcon(svg, label, fn) / .Separator()',
    ],
  },
  {
    id: 'alert-toast',
    chapterId: 'overlays-feedback',
    slug: 'alert-toast',
    title: { en: 'Alert & Toast', zh: 'Alert 提示横幅与 Toast 通知' },
    summary: {
      en: 'Inline opaque Alert banners and stacked bottom-viewport Toasts with optional Undo action buttons.',
      zh: '不透明内联 Alert 横幅与支持堆栈折叠动画及撤销操作的 Toast 通知。',
    },
    pkg: 'yui',
    sourceFile: 'yui/toast.go',
    pkgSymbol: 'AlertEl',
    canvasHeight: 400,
    keywords: ['alert', 'toast', 'notification', 'undo', '通知', '横幅'],
    snippet: `// Mount once at window root:
yui.ToastViewport()

yui.Alert("Success", "All reactive checks passed.").Tone(yui.ToneSuccess).FillWidth()

yui.Button("Show Toast").OnClick(func() {
\tyui.ShowToastAction("Reset", "Counter cleared.", yui.ToneDanger, "Undo", func() {
\t\t// restore previous state
\t})
})`,
    constructors: [
      'yui.Alert[T, D ui.StringValue](title T, description D) *AlertEl',
      'yui.ToastViewport()',
      'yui.ShowToast(title, description string, tone Tone) string',
      'yui.ShowToastAction(title, description string, tone Tone, actionLabel string, onAction func()) string',
    ],
    methods: ['Alert: .Tone(t Tone) / .Icon(svg) / .Action(fn) / .FillWidth()'],
  },
  {
    id: 'progress-spinner-empty',
    chapterId: 'overlays-feedback',
    slug: 'progress-spinner-empty',
    title: { en: 'Progress, Spinner & EmptyState', zh: '进度条、加载圈与空状态' },
    summary: {
      en: 'Determinate & indeterminate Progress bars, C1-continuous GPU breathing Spinners, and EmptyState placeholders.',
      zh: '确定/不确定态进度条、连续呼吸弧线 GPU 加载旋转器以及居中 EmptyState 占位视图。',
    },
    pkg: 'yui',
    sourceFile: 'yui/spinner.go',
    pkgSymbol: 'ProgressEl',
    canvasHeight: 380,
    keywords: ['progress', 'spinner', 'emptystate', 'loading', '进度条', '空状态'],
    snippet: `pct := ui.NewSignal(0.55)

yui.Progress(pct).Label("Transfer").FillWidth()
yui.Progress(-1).Tone(yui.ToneAccent).Size(yui.SizeSM).FillWidth()
yui.Spinner().Size(yui.SizeMD).Label("Loading")

yui.EmptyState("No Results", "Adjust your filter or create a new item.").
\tCompact().
\tAction(func() { yui.PrimaryButton("Create").Size(yui.SizeSM) })`,
    constructors: [
      'yui.Progress[V ui.FloatValue](value V) *ProgressEl',
      'yui.Spinner() *SpinnerEl',
      'yui.EmptyState[T, D ui.StringValue](title T, description D) *EmptyStateEl',
    ],
    methods: [
      'Progress: .Tone(t) / .Size(sz) / .Width(px) / .FillWidth()',
      'EmptyState: .Compact() / .Icon(fn) / .Action(fn) / .Fill()',
    ],
  },

  // ── 05 Data, Code & Time ─────────────────────────────────────────────────
  {
    id: 'table',
    chapterId: 'data-code-time',
    slug: 'table',
    title: { en: 'Table', zh: 'Table 虚拟化表格' },
    summary: {
      en: 'Generic typed virtualized table with proportional resizable columns, selection, row context menus, and scroll tracking.',
      zh: '泛型强类型虚拟化表格，支持列宽拖拽重分配、行选中、右键菜单与滚动状态追踪。',
    },
    pkg: 'yui',
    sourceFile: 'yui/table.go',
    pkgSymbol: 'TableEl',
    canvasHeight: 330,
    keywords: ['table', 'virtual', 'grid', 'columns', '表格'],
    snippet: `type HeaderRow struct{ Name, Value string }
rows := []HeaderRow{
\t{"Content-Type", "application/json; charset=utf-8"},
\t{"Cache-Control", "no-store"},
}
cols := []ui.TableColumn{
\t{Title: "Header", Width: 200},
\t{Title: "Value", MinWidth: 240},
}
sel := ui.NewSignal("")

yui.Table(rows, func(r HeaderRow) string { return r.Name }, cols, func(r HeaderRow, col int) {
\tif col == 0 {
\t\tui.Text(r.Name)
\t} else {
\t\tui.Text(r.Value)
\t}
}).Select(sel).Height(220).FillWidth()`,
    constructors: [
      'yui.Table[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, cols []ui.TableColumn, cell func(item T, col int)) *TableEl[T, K]',
    ],
    methods: [
      '.Select(*ui.Signal[K]) / .OnActivate(func(T)) / .RowMenu(func(*MenuScope, T))',
      '.Height(px) / .Fill() / .FillWidth() / .Borderless() / .TrackScroll(*ui.ScrollState)',
    ],
  },
  {
    id: 'edit-table',
    chapterId: 'data-code-time',
    slug: 'edit-table',
    title: { en: 'EditTable & InlineInput', zh: 'EditTable 可编辑表格' },
    summary: {
      en: 'Card-row inline editable table with enable/disable checkboxes, proportional columns, delete buttons, and Add action.',
      zh: '卡片行样式的可编辑表格，每行自带启用复选框、等比调宽列、删除与底部新增按钮。',
    },
    pkg: 'yui',
    sourceFile: 'yui/edittable.go',
    pkgSymbol: 'EditTableEl',
    canvasHeight: 360,
    keywords: ['edittable', 'inlineinput', 'grid', 'crud', '可编辑表格'],
    snippet: `cols := []yui.EditColumn{
\t{Title: "Key", Width: 160, MinWidth: 90},
\t{Title: "Value", Width: 190, MinWidth: 110},
\t{Title: "Description", Grow: 1, MinWidth: 120},
}

yui.EditTable(params, func(p Param) int { return p.ID }, cols,
\tfunc(p Param) yui.EditRowMeta {
\t\treturn yui.EditRowMeta{Enabled: p.Enabled, OnDelete: func() { /* delete */ }}
\t},
\tfunc(p Param, col int) {
\t\tyui.InlineInput(p.Key).Monospace()
\t},
).AddAction("+ Add Parameter", func() { /* append */ })`,
    constructors: [
      'yui.EditTable[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, cols []EditColumn, rowMeta func(T) EditRowMeta, cell func(T, int)) *EditTableEl',
      'yui.InlineInput(value *ui.Signal[string]) *InlineInputEl',
    ],
    methods: ['.AddAction(label, onAdd) / .Footer(fn) / .Element()'],
  },
  {
    id: 'code-editor',
    chapterId: 'data-code-time',
    slug: 'code-editor',
    title: { en: 'CodeEditor & CodeView', zh: 'CodeEditor 代码编辑器' },
    summary: {
      en: 'Monospace code editor & read-only viewer with JSON/HTTP/Go syntax highlighting, smart brackets, formatting, and copy.',
      zh: '等宽代码编辑器与只读视图，内置 JSON/HTTP/Go 语法高亮、括号自动配对、JSON 格式化与一键复制。',
    },
    pkg: 'yui',
    sourceFile: 'yui/codeeditor.go',
    pkgSymbol: 'CodeEditorEl',
    canvasHeight: 440,
    keywords: ['codeeditor', 'codeview', 'json', 'http', 'syntax', '代码编辑器'],
    snippet: `src := ui.NewSignal("{\n  \"service\": \"yurui\"\n}")

yui.CodeEditor(src, yui.LangJSON).
\tTitle("request.json").
\tHeight(200)

yui.CodeView("HTTP/1.1 200 OK\nContent-Type: application/json", yui.LangHTTP).
\tTitle("response.http").
\tHeight(150)`,
    constructors: [
      'yui.CodeEditor(value *ui.Signal[string], lang CodeLang) *CodeEditorEl',
      'yui.CodeView[V ui.StringValue](code V, lang CodeLang) *CodeEditorEl',
    ],
    methods: [
      '.Title(string) / .Language(LangJSON | LangHTTP | LangCode)',
      '.Height(px) / .Fill() / .FillWidth() / .ReadOnly(bool) / .TrackScroll(*ui.ScrollState)',
    ],
  },
  {
    id: 'calendar-pickers',
    chapterId: 'data-code-time',
    slug: 'calendar-pickers',
    title: { en: 'Calendar, DatePicker & TimePicker', zh: '日历与日期时间选择器' },
    summary: {
      en: 'Month-grid Calendar with event markers, anchored DatePicker popover, and 24-hour TimePicker.',
      zh: '支持事件圆点标记的月历视图、自动锚定触发器的日期选择器与 24 小时制时间选择器。',
    },
    pkg: 'yui',
    sourceFile: 'yui/datepicker.go',
    pkgSymbol: 'DatePickerEl',
    canvasHeight: 460,
    keywords: ['calendar', 'datepicker', 'timepicker', 'date', 'time', '日历', '日期'],
    snippet: `selectedDate := ui.NewSignal(time.Now())
selectedTime := ui.NewSignal(time.Now())

yui.DatePicker(selectedDate).Clearable(true).Width(176)
yui.TimePicker(selectedTime).StepMinutes(5).Width(120)
yui.Calendar(selectedDate).FirstWeekday(time.Monday)`,
    constructors: [
      'yui.Calendar(date *ui.Signal[time.Time]) *CalendarEl',
      'yui.DatePicker(date *ui.Signal[time.Time]) *DatePickerEl',
      'yui.TimePicker(value *ui.Signal[time.Time]) *TimePickerEl',
    ],
    methods: [
      'DatePicker/Calendar: .Markers(m) / .FirstWeekday(time.Weekday) / .MinDate / .MaxDate',
      'TimePicker: .StepMinutes(int) / .Width(px)',
    ],
  },
  {
    id: 'schedule',
    chapterId: 'data-code-time',
    slug: 'schedule',
    title: { en: 'Schedule', zh: 'Schedule 日程时间轴' },
    summary: {
      en: 'Interactive week-timeline and day-agenda scheduler with overlap layout and event click callbacks.',
      zh: '支持周视图时间轴与日议程列表切换、并发事件自动分栏排布与点击事件回调的日程组件。',
    },
    pkg: 'yui',
    sourceFile: 'yui/schedule.go',
    pkgSymbol: 'ScheduleEl',
    canvasHeight: 460,
    keywords: ['schedule', 'timeline', 'events', 'agenda', '日程', '时间轴'],
    snippet: `selectedDate := ui.NewSignal(time.Now())
events := ui.NewSignal([]yui.ScheduleEvent{
\t{
\t\tID: "ev-1", Title: "Design Review", Location: "Studio",
\t\tStart: time.Now(), End: time.Now().Add(time.Hour), Tone: yui.ToneAccent,
\t},
})

yui.Schedule(selectedDate, events).
\tHourRange(8, 20).
\tHeight(380).
\tOnEventClick(func(ev yui.ScheduleEvent) {
\t\tyui.ShowToast(ev.Title, ev.Location, ev.Tone)
\t})`,
    constructors: [
      'yui.Schedule[V ui.ListValue[ScheduleEvent]](selectedDate *ui.Signal[time.Time], events V) *ScheduleEl',
    ],
    methods: [
      '.View(ScheduleWeek | ScheduleDay) / .HourRange(start, end) / .FirstWeekday(w)',
      '.Height(px) / .Fill() / .OnEventClick(func(ScheduleEvent)) / .Borderless()',
    ],
  },
];

export function getChapter(id: string): ChapterMeta | undefined {
  return CHAPTERS.find((c) => c.id === id);
}

export function getStory(chapterId: string, slug: string): ComponentStory | undefined {
  return STORIES.find((s) => s.chapterId === chapterId && s.slug === slug);
}

export function getStoriesByChapter(chapterId: string): ComponentStory[] {
  return STORIES.filter((s) => s.chapterId === chapterId);
}

export function getAdjacentStories(storyId: string): {
  prev: ComponentStory | null;
  next: ComponentStory | null;
} {
  const idx = STORIES.findIndex((s) => s.id === storyId);
  if (idx === -1) return { prev: null, next: null };
  return {
    prev: idx > 0 ? STORIES[idx - 1] : null,
    next: idx < STORIES.length - 1 ? STORIES[idx + 1] : null,
  };
}

export function buildFullExample(story: ComponentStory): string {
  const indented = story.snippet
    .split('\n')
    .map((line) => (line.trim() === '' ? '' : `\t\t\t\t\t\t${line}`))
    .join('\n');

  return `package main

import (
\t"fmt"
\t"log"
\t"strings"
\t"time"

\t"github.com/ScaredCube/Yurui/theme"
\t"github.com/ScaredCube/Yurui/yui"
\t"github.com/egoist/mygo"
\ts "github.com/egoist/mygo/style"
\t"github.com/egoist/mygo/ui"
)

func main() {
\t_ = fmt.Sprintf
\t_ = strings.TrimSpace
\t_ = time.Now

\tmygo.App.WhenReady(func() {
\t\ttok := theme.Dark(theme.PresetLavender)
\t\tmygo.NewWindow(mygo.WindowOptions{
\t\t\tTitle:  "Yurui — ${story.title.en}",
\t\t\tWidth:  840,
\t\t\tHeight: 560,
\t\t\tContent: ui.View(func() {
\t\t\t\ttheme.Apply(tok)
\t\t\t\tui.Column().
\t\t\t\t\tStyle(
\t\t\t\t\t\ts.Width(s.Fill),
\t\t\t\t\t\ts.Height(s.Fill),
\t\t\t\t\t\ts.Padding(24),
\t\t\t\t\t\ts.Gap(16),
\t\t\t\t\t\ts.Background(func() s.Color { return theme.Current().BgCanvas }),
\t\t\t\t\t).
\t\t\t\t\tChildren(func() {
${indented}
\t\t\t\t\t})
\t\t\t\tyui.ToastViewport()
\t\t\t}),
\t\t})
\t})
\tif err := mygo.App.Run(); err != nil {
\t\tlog.Fatal(err)
\t}
}
`;
}
