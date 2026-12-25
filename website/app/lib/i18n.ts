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
      eyebrow: 'NATIVE UI FOR MYGO',
      heroTitle: 'Quiet, fluid native UI for MyGo.',
      heroSub:
        'A clean, lightweight component library with cohesive visual design and smooth interaction animations—ready for hand-crafted desktop apps and AI-assisted workflows.',
      browseCta: 'Browse Components',
      playgroundCta: 'Open Playground',
      installHint: 'Copy install command',
      copied: 'Copied',
      heroCanvasTitle: 'Todo List Demo',
      heroAppLabel: 'Todo List Demo',
      heroTabPreview: 'Live App',
      heroTabCode: 'main.go',
      heroCopyCode: 'Copy Go code',
      heroCopyShort: 'Copy',
      liveFeatures: [
        {
          index: '01',
          title: 'Actions & Controls',
          desc: 'Spring-animated buttons with loading and active states, tactile switches, sliders bound to progress bars, spinners, and live toast feedback.',
          story: 'home-controls',
          canvasTitle: 'Buttons, Sliders & Feedback',
          linkText: 'Explore Actions & Controls',
          linkHref: '/components/actions-badges/button',
        },
        {
          index: '02',
          title: 'Inputs & Auth',
          desc: 'Animated password inputs, 4/6-digit verification code fields, text affixes, and inline request bars.',
          story: 'home-inputs',
          canvasTitle: 'Inputs & TOTP',
          linkText: 'Explore Text Inputs',
          linkHref: '/components/inputs-selection/password-totp',
        },
        {
          index: '03',
          title: 'Layout & Shell',
          desc: 'Collapsible Sidebar (Expanded, Compact rail, or Collapsed), AppShell with a toggleable Inspector, and smooth Split panes.',
          story: 'home-layout',
          canvasTitle: 'Sidebar & Split',
          linkText: 'Explore Sidebar & Layout',
          linkHref: '/components/navigation-layout/sidebar',
        },
        {
          index: '04',
          title: 'Code & Data',
          desc: 'Syntax-highlighted CodeEditor for JSON, HTTP, and Go alongside virtualized and inline-editable tables.',
          story: 'home-data',
          canvasTitle: 'CodeEditor & EditTable',
          linkText: 'Explore Code & Tables',
          linkHref: '/components/data-code-time/code-editor',
        },
        {
          index: '05',
          title: 'Time & Schedule',
          desc: 'Anchored DatePicker, 24h TimePicker, event-marker Calendar, and interactive week/day Schedule timelines.',
          story: 'home-schedule',
          canvasTitle: 'Calendar & Pickers',
          linkText: 'Explore Schedule & Dates',
          linkHref: '/components/data-code-time/schedule',
        },
      ],
      themeBandTitle: 'Three Built-in Palettes',
      themeBandSub:
        'Switch palettes, light/dark modes, and contrast levels here to preview how every component adapts in real time.',
      chaptersTitle: '5 Chapters, 34 Interactive Examples',
      chaptersSub: 'Explore every component live, inspect the Go code, and copy snippets directly into your project.',
      ctaTitle: 'Start building with Yurui',
      ctaSub: 'Requires Go 1.27.3+ and MyGo v1.0. Includes LLM-friendly documentation and a starter prompt for AI coding agents.',
      readDocs: 'Read Guides',
    },
    canvas: {
      live: 'Live',
      wasmLabel: 'Interactive',
      reload: 'Reload example',
      openAlone: 'Open example alone',
      fullscreen: 'Fullscreen',
      exitFullscreen: 'Exit fullscreen',
    },
    componentsPage: {
      title: 'Components',
      subtitle: '34 interactive native components organized across 5 chapters.',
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
      title: 'Playground',
      subtitle: 'Explore the full 14-page Yurui showcase interactively.',
    },
    footer: {
      license: 'MIT License',
      source: 'GitHub',
      builtOn: 'Built on MyGo',
      icons: 'Icons: Lucide (ISC)',
      version: 'v0.4.4',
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
      eyebrow: 'MYGO 原生 UI 组件库',
      heroTitle: '轻盈、安静的 MyGo 原生组件库',
      heroSub:
        '视觉风格克制统一，交互动画流畅自然。无论是手动打磨原生桌面应用，还是配合 AI 助手快速搭建个人小工具，都能开箱即用。',
      browseCta: '浏览组件画廊',
      playgroundCta: '打开在线游乐场',
      installHint: '复制安装命令',
      copied: '已复制',
      heroCanvasTitle: 'Todo List Demo',
      heroAppLabel: 'Todo List Demo',
      heroTabPreview: '交互成品',
      heroTabCode: 'main.go',
      heroCopyCode: '复制 Go 源码',
      heroCopyShort: '复制',
      liveFeatures: [
        {
          index: '01',
          title: '动作与基础控件',
          desc: '带弹簧按压反馈、加载与激活态的按钮，搭配开关、联动进度条的滑块、加载指示器与轻量提示条。',
          story: 'home-controls',
          canvasTitle: '按钮、滑块与反馈',
          linkText: '查看动作与基础控件',
          linkHref: '/zh/components/actions-badges/button',
        },
        {
          index: '02',
          title: '输入与验证',
          desc: '带显隐过渡的密码输入框、4/6 位验证码输入、前后缀组合与行内请求栏。',
          story: 'home-inputs',
          canvasTitle: '输入与验证码',
          linkText: '查看输入与验证组件',
          linkHref: '/zh/components/inputs-selection/password-totp',
        },
        {
          index: '03',
          title: '布局与框架',
          desc: '支持展开/紧凑/收起自由组合的侧边栏 Sidebar、带侧边检查器的 AppShell，以及平滑可调的 Split 分栏。',
          story: 'home-layout',
          canvasTitle: '侧边栏与分栏',
          linkText: '查看侧边栏与布局组件',
          linkHref: '/zh/components/navigation-layout/sidebar',
        },
        {
          index: '04',
          title: '代码与数据',
          desc: '支持 JSON、HTTP 与 Go 语法高亮的代码编辑器，搭配虚拟化表格与行内可编辑表格。',
          story: 'home-data',
          canvasTitle: '代码编辑器与表格',
          linkText: '查看代码与表格组件',
          linkHref: '/zh/components/data-code-time/code-editor',
        },
        {
          index: '05',
          title: '日期与日程',
          desc: '日期选择器、24 小时制时间选择器、带事件标记的月历以及周/日日程时间轴。',
          story: 'home-schedule',
          canvasTitle: '日历与选择器',
          linkText: '查看日历与日程组件',
          linkHref: '/zh/components/data-code-time/schedule',
        },
      ],
      themeBandTitle: '三套内置色板',
      themeBandSub: '在此实时切换色板、明暗模式与三档对比度，预览页面与组件示例的整体视觉变化。',
      chaptersTitle: '5 大分类，34 个交互示例',
      chaptersSub: '每个组件都提供可交互预览与对应的 Go 代码，方便直接复制使用。',
      ctaTitle: '开始使用 Yurui',
      ctaSub: '需要 Go 1.27.3+ 与 MyGo v1.0，文档内置面向 AI 编程助手的预设提示词，方便快速上手。',
      readDocs: '阅读指南',
    },
    canvas: {
      live: '实时',
      wasmLabel: '交互预览',
      reload: '重载示例',
      openAlone: '在新标签单独打开',
      fullscreen: '全屏',
      exitFullscreen: '退出全屏',
    },
    componentsPage: {
      title: '组件画廊',
      subtitle: '5 大分类共 34 个原生交互组件示例。',
      searchPlaceholder: '搜索组件名、功能关键词或 yui 符号…',
      empty: '没有找到匹配的组件。',
      chaptersLabel: '组件分类',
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
      subtitle: '完整体验 14 页 Yurui 组件演示应用。',
    },
    footer: {
      license: 'MIT 协议',
      source: 'GitHub',
      builtOn: '基于 MyGo 构建',
      icons: '图标：Lucide (ISC)',
      version: 'v0.4.4',
    },
  },
} as const;
