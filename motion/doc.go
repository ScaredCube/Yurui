// Package motion defines unified spring physics and transition presets
// for the Warm & Quiet native UI component library.
//
// # Animation Primitives
//
// Spring and curve configurations ([Press], [TabSlide], [SwitchThumb],
// [SwitchStretch], [ColorFade], [TabPageSlide], [Pop], [SliderSnap],
// [SliderTrack], [PanelSlide], [PasswordReveal], [DigitPop]) are defined as
// [ui.Animation] values compatible with MyGo's retained animation engine.
//
// # Style Transitions
//
// Ready-to-attach [style.Attr] helpers wrap enter, exit, and property
// transitions for common UI patterns:
//
//   - [ColorTransition] for hover/pressed surface and border colors.
//   - [OverlayTransition], [Popover] and [TooltipTransition] for floating surfaces.
//   - [DialogPanelTransition] / [DialogBackdropTransition] and
//     [DrawerPanelTransition] / [DrawerBackdropTransition] for modal overlays.
//   - [TabPageTransition] / [TabPageExitAttr] for directional page slides.
//   - [ToastTransition] and [ListItemTransition] for stacked list enter/exit.
//   - [SidebarWidthTransition] and [PanelFadeTransition] for layout chrome.
//
// # Procedural Helpers
//
// [PressScale], [SubtlePressScale], [SwitchStretchExtra], [SpinnerArc], and
// [IndeterminateBar] compute frame-by-frame geometry for custom canvas painters.
package motion
