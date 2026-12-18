import type { Locale } from './i18n';

export interface ChapterMeta {
  id: string;
  number: string;
  title: Record<Locale, string>;
  description: Record<Locale, string>;
}

export const COMPONENT_CHAPTERS: ChapterMeta[] = [
  {
    id: 'actions-badges',
    number: '01',
    title: { en: 'Actions & Badges', zh: '操作与徽章' },
    description: {
      en: 'Action buttons with spring press feedback, toolbar icon buttons, status badges, and shortcut keycaps.',
      zh: '带有按压回弹反馈的按钮、工具栏图标按钮、状态徽章与快捷键键帽。',
    },
  },
  {
    id: 'inputs-selection',
    number: '02',
    title: { en: 'Inputs & Selection', zh: '输入与选择' },
    description: {
      en: 'Text fields, curtain password & TOTP inputs, multiline textareas, switches, checkboxes, radios, dropdowns, and continuous sliders.',
      zh: '单行输入框、密码/TOTP、多行文本域、开关与复选框、单选框、下拉菜单及平滑滑块。',
    },
  },
  {
    id: 'navigation-layout',
    number: '03',
    title: { en: 'Navigation & Layout', zh: '导航与布局' },
    description: {
      en: 'Spring-animated segmented tabs, accordions, collapsible sidebars, responsive AppShell, split panes, and opaque chrome surfaces.',
      zh: '弹簧滑块分段选项卡、手风琴折叠面板、可折叠侧栏、响应式 AppShell、分栏器与不透明表面容器。',
    },
  },
  {
    id: 'overlays-feedback',
    number: '04',
    title: { en: 'Overlays & Feedback', zh: '浮层与反馈' },
    description: {
      en: 'Measured-height modal dialogs, edge drawers, anchored popovers, context menus, alerts, toasts, progress bars, and empty states.',
      zh: '自动测量高度的对话框、边缘抽屉、锚点弹出层、右键菜单、提醒框、Toast 通知与进度/空状态。',
    },
  },
  {
    id: 'data-code-time',
    number: '05',
    title: { en: 'Data, Code & Time', zh: '数据、代码与日程' },
    description: {
      en: 'Read-only and inline-editable tables, syntax-highlighted code editor & viewer, calendar date/range pickers, and timeline schedule.',
      zh: '数据表与可编辑键值表、语法高亮代码编辑器与只读视图、日历与日期区间选择、日程时间轴。',
    },
  },
];

export function getChapterMeta(id: string): ChapterMeta | undefined {
  return COMPONENT_CHAPTERS.find((c) => c.id === id);
}
