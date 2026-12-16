import { defineI18n } from 'fumadocs-core/i18n';

export type Locale = 'en' | 'zh';

export const i18n = defineI18n({
  defaultLanguage: 'en',
  languages: ['en', 'zh'],
  hideLocale: 'default-locale',
});

export function resolveLocale(lang?: string): Locale {
  return lang === 'zh' ? 'zh' : 'en';
}

export function localePath(locale: Locale, path: string): string {
  const normalized = path.startsWith('/') ? path : `/${path}`;
  if (locale === 'zh') {
    return normalized === '/' ? '/zh' : `/zh${normalized}`;
  }
  return normalized;
}

export function switchLocalePathname(pathname: string, target: Locale, basename = '/'): string {
  let clean = pathname || '/';
  if (basename !== '/' && clean.startsWith(basename)) {
    clean = clean.slice(basename.length) || '/';
  }
  if (!clean.startsWith('/')) clean = `/${clean}`;
  const withoutLocale = clean === '/zh' ? '/' : clean.startsWith('/zh/') ? clean.slice(3) : clean;
  return localePath(target, withoutLocale);
}

export const UI_COPY = {
  en: {
    nav: {
      components: 'Components',
      docs: 'Docs',
      playground: 'Playground',
      search: 'Search',
      searchPlaceholder: 'Search components & guides…',
    },
    theme: {
      button: 'Theme',
      title: 'Appearance',
      mode: 'Mode',
      dark: 'Dark',
      light: 'Light',
      palette: 'Palette',
      contrast: 'Contrast',
      standard: 'Std',
      medium: 'Med',
      high: 'High',
      presets: {
        lavender: 'Lavender',
        sakura: 'Sakura',
        ink: 'Monochrome Ink',
      },
    },
    home: {
      eyebrow: 'PURE GO · MYGO v1.0 · WEBASSEMBLY LIVE',
      heroTitle: 'Warm & Quiet native UI for MyGo.',
      heroSub:
        '40+ GPU-rendered desktop widgets with 100% opaque surface hierarchy, spring physics, and zero cgo — running live in your browser via WebGL 2.',
      browseCta: 'Browse Components',
      playgroundCta: 'Open Playground',
      installHint: 'Copy install command',
      copied: 'Copied',
      heroCanvasTitle: 'Yurui Interactive Studio',
      liveFeatures: [
        {
          index: '01',
          title: 'Inputs & Auth.',
          desc: 'Curtain-reveal PasswordInput, 4/6-digit TOTP verification with invalid shake, affixes, and inline request bars.',
          story: 'home-inputs',
          canvasTitle: 'Inputs & TOTP, live',
          linkText: 'Explore Text Inputs',
          linkHref: '/components/inputs-selection/password-totp',
        },
        {
          index: '02',
          title: 'Layout & Shell.',
          desc: 'Three-state zero-jitter Sidebar, AppShell with animated Inspector, and spring-collapsible Split panes.',
          story: 'home-layout',
          canvasTitle: 'Sidebar & Split, live',
          linkText: 'Explore Sidebar & Layout',
          linkHref: '/components/navigation-layout/sidebar',
        },
        {
          index: '03',
          title: 'Code & Data.',
          desc: 'Syntax-highlighted CodeEditor for JSON, HTTP, and Go alongside virtualized and inline-editable tables.',
          story: 'home-data',
          canvasTitle: 'CodeEditor & EditTable, live',
          linkText: 'Explore Code & Tables',
          linkHref: '/components/data-code-time/code-editor',
        },
        {
          index: '04',
          title: 'Time & Schedule.',
          desc: 'Anchored DatePicker, 24h TimePicker, marker Calendar, and interactive week/day Schedule timelines.',
          story: 'home-schedule',
          canvasTitle: 'Calendar & Pickers, live',
          linkText: 'Explore Schedule & Dates',
          linkHref: '/components/data-code-time/schedule',
        },
      ],
      themeBandTitle: 'Three Opaque Palettes.',
      themeBandSub:
        'Switch palette, mode, and contrast live — every surface token across the website and embedded WebGL 2 canvases updates in unison.',
      chaptersTitle: '5 Chapters, 27 Live Stories.',
      chaptersSub: 'Every widget compiled directly from yui/ into WebAssembly.',
      ctaTitle: 'Build with Yurui.',
      ctaSub: 'Pure Go 1.27.3+ with zero cgo across Windows Direct3D 11, macOS Metal, Linux OpenGL, and Browsers.',
      readDocs: 'Read Guides',
    },
    canvas: {
      live: 'Live',
      wasmLabel: 'Go WASM · WebGL2',
      reload: 'Reload example',
      openAlone: 'Open example alone',
      fullscreen: 'Fullscreen',
      exitFullscreen: 'Exit fullscreen',
    },
    componentsPage: {
      title: 'Components.',
      subtitle: '27 interactive native stories across 5 chapters, running live in WebAssembly.',
      searchPlaceholder: 'Search components, widgets, or yui symbols…',
      empty: 'No components match your filter.',
      chaptersLabel: 'Chapters',
      snippetTab: 'Snippet',
      fullTab: 'Full main.go',
      copyCode: 'Copy Go code',
      apiTitle: 'API Quick Reference',
      constructors: 'Constructors',
      methods: 'Key Methods',
      viewSource: 'View Source on GitHub',
      pkgGoDev: 'pkg.go.dev Reference',
      prev: 'Previous',
      next: 'Next',
    },
    playgroundPage: {
      title: 'Live Playground',
      subtitle: 'Full 13-page Yurui Theme Lab running natively in Go WebAssembly.',
    },
    footer: {
      license: 'MIT License',
      source: 'GitHub',
      builtOn: 'Built on MyGo',
      icons: 'Icons: Lucide (ISC)',
      version: 'v0.4.2',
    },
  },
  zh: {
    nav: {
      components: '组件画廊',
      docs: '指南文档',
      playground: '在线游乐场',
      search: '搜索',
      searchPlaceholder: '搜索组件、API 或指南…',
    },
    theme: {
      button: '主题',
      title: '外观设置',
      mode: '明暗',
      dark: '暗色',
      light: '浅色',
      palette: '色板',
      contrast: '对比度',
      standard: '标准',
      medium: '中等',
      high: '高对比',
      presets: {
        lavender: 'Lavender',
        sakura: 'Sakura',
        ink: 'Monochrome Ink',
      },
    },
    home: {
      eyebrow: '纯 GO · MYGO v1.0 · WEBASSEMBLY 实时运行',
      heroTitle: '温润静谧的 MyGo 原生组件库。',
      heroSub:
        '40+ GPU 渲染原生桌面组件，100% 不透明层级表面、统一弹簧物理动效、零 cgo——编译为 WebAssembly 直接在浏览器中实时交互。',
      browseCta: '浏览组件画廊',
      playgroundCta: '打开全屏游乐场',
      installHint: '复制安装命令',
      copied: '已复制',
      heroCanvasTitle: 'Yurui 实时互动工作台',
      liveFeatures: [
        {
          index: '01',
          title: '输入与验证。',
          desc: '带窗帘扫光遮罩的 PasswordInput、4/6 位 TOTP 验证码（支持错误震动）、前后缀与行内请求栏。',
          story: 'home-inputs',
          canvasTitle: '输入与 TOTP 实时演示',
          linkText: '查看文本输入与 TOTP',
          linkHref: '/zh/components/inputs-selection/password-totp',
        },
        {
          index: '02',
          title: '布局与外壳。',
          desc: '三态零抖动 Sidebar、带动画 Inspector 的 AppShell，以及弹簧折叠 Split 分栏面板。',
          story: 'home-layout',
          canvasTitle: 'Sidebar 与 Split 实时演示',
          linkText: '查看侧边栏与布局组件',
          linkHref: '/zh/components/navigation-layout/sidebar',
        },
        {
          index: '03',
          title: '代码与数据。',
          desc: '支持 JSON / HTTP / Go 语法高亮的 CodeEditor，搭配虚拟化 Table 与内联可编辑 EditTable。',
          story: 'home-data',
          canvasTitle: 'CodeEditor 与 EditTable 实时演示',
          linkText: '查看代码编辑器与表格',
          linkHref: '/zh/components/data-code-time/code-editor',
        },
        {
          index: '04',
          title: '日期与日程。',
          desc: '自动锚定的 DatePicker、24 小时制 TimePicker、带事件标记的 Calendar 与周/日 Schedule 时间轴。',
          story: 'home-schedule',
          canvasTitle: '日历与选择器实时演示',
          linkText: '查看日历与日程组件',
          linkHref: '/zh/components/data-code-time/schedule',
        },
      ],
      themeBandTitle: '三套不透明色板。',
      themeBandSub: '实时切换色板、明暗模式与三档对比度——网页界面与所有内嵌 WebGL 2 画布同步生效。',
      chaptersTitle: '5 大章节，27 个实时场景。',
      chaptersSub: '全部直接由 yui/ 原生 Go 代码编译为 WebAssembly 驱动。',
      ctaTitle: '开始使用 Yurui。',
      ctaSub: '纯 Go 1.27.3+、零 cgo，原生支持 Windows Direct3D 11、macOS Metal、Linux OpenGL 与浏览器。',
      readDocs: '阅读指南',
    },
    canvas: {
      live: '实时',
      wasmLabel: 'Go WASM · WebGL2',
      reload: '重载示例',
      openAlone: '在新标签单独打开',
      fullscreen: '全屏',
      exitFullscreen: '退出全屏',
    },
    componentsPage: {
      title: '组件画廊。',
      subtitle: '5 大章节共 27 个可交互原生组件场景，基于 WebAssembly 实时运行。',
      searchPlaceholder: '搜索组件名、功能关键词或 yui 符号…',
      empty: '没有找到匹配的组件。',
      chaptersLabel: '组件章节',
      snippetTab: '核心片段',
      fullTab: '完整 main.go',
      copyCode: '复制 Go 源码',
      apiTitle: 'API 速查',
      constructors: '构造函数',
      methods: '常用方法',
      viewSource: '在 GitHub 查看源码',
      pkgGoDev: 'pkg.go.dev 文档',
      prev: '上一个',
      next: '下一个',
    },
    playgroundPage: {
      title: '在线游乐场',
      subtitle: '完整的 13 页 Yurui Theme Lab，由 Go WebAssembly 实时渲染。',
    },
    footer: {
      license: 'MIT 协议',
      source: 'GitHub',
      builtOn: '基于 MyGo 构建',
      icons: '图标：Lucide (ISC)',
      version: 'v0.4.2',
    },
  },
} as const;
