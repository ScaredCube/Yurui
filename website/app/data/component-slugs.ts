export interface ComponentRouteSeed {
  chapter: string;
  story: string;
}

export const COMPONENT_ROUTE_SEEDS: ComponentRouteSeed[] = [
  // 01 Actions & Badges
  { chapter: 'actions-badges', story: 'button' },
  { chapter: 'actions-badges', story: 'icon-button' },
  { chapter: 'actions-badges', story: 'badge' },
  { chapter: 'actions-badges', story: 'kbd' },

  // 02 Inputs & Selection
  { chapter: 'inputs-selection', story: 'input' },
  { chapter: 'inputs-selection', story: 'password-totp' },
  { chapter: 'inputs-selection', story: 'textarea' },
  { chapter: 'inputs-selection', story: 'switch-checkbox' },
  { chapter: 'inputs-selection', story: 'radio-dropdown' },
  { chapter: 'inputs-selection', story: 'slider' },

  // 03 Navigation & Layout
  { chapter: 'navigation-layout', story: 'tabs' },
  { chapter: 'navigation-layout', story: 'collapsible-accordion' },
  { chapter: 'navigation-layout', story: 'sidebar' },
  { chapter: 'navigation-layout', story: 'app-shell' },
  { chapter: 'navigation-layout', story: 'split' },
  { chapter: 'navigation-layout', story: 'card-chrome' },

  // 04 Overlays & Feedback
  { chapter: 'overlays-feedback', story: 'dialog' },
  { chapter: 'overlays-feedback', story: 'drawer' },
  { chapter: 'overlays-feedback', story: 'popover-tooltip' },
  { chapter: 'overlays-feedback', story: 'context-menu' },
  { chapter: 'overlays-feedback', story: 'alert-toast' },
  { chapter: 'overlays-feedback', story: 'progress-spinner-empty' },

  // 05 Data, Code & Time
  { chapter: 'data-code-time', story: 'table' },
  { chapter: 'data-code-time', story: 'edit-table' },
  { chapter: 'data-code-time', story: 'code-editor' },
  { chapter: 'data-code-time', story: 'calendar-pickers' },
  { chapter: 'data-code-time', story: 'schedule' },
];
