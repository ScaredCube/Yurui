package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderOverlays() {
	// 1. Progress, Spinners & Button Loading
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Progress, Spinners & Loading Buttons", "Smooth determinate progress, indeterminate bars, and inline button spinners")

		ui.Column().Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text("Bundle Transfer").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
				ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.progressVal.Get()*100) }).Style(
					s.SingleLine(true),
					s.FontWeight(s.Medium),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			yui.Progress(a.progressVal).Label("Bundle Transfer").FillWidth()

			ui.Row().Style(
				s.Align(s.Center),
				s.Wrap(true),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				yui.Button("-15%").Size(yui.SizeSM).OnClick(func() {
					a.progressVal.Set(max(0, a.progressVal.Peek()-0.15))
				})
				yui.Button("+15%").Size(yui.SizeSM).OnClick(func() {
					a.progressVal.Set(min(1, a.progressVal.Peek()+0.15))
				})
				yui.Button("Complete").Size(yui.SizeSM).OnClick(func() {
					a.progressVal.Set(1)
				})
				yui.GhostButton("Reset").Size(yui.SizeSM).OnClick(func() {
					a.progressVal.Set(0.25)
				})
			})

			ui.Row().Style(
				s.Width(s.Fill),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
			).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
					ui.Text("Success Tone").Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
					yui.Progress(0.85).Tone(yui.ToneSuccess).Size(yui.SizeSM).FillWidth()
				})
				ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
					ui.Text("Indeterminate Sync").Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}),
					)
					yui.Progress(-1).Tone(yui.ToneAccent).Size(yui.SizeSM).FillWidth()
				})
			})
		})

		yui.Divider()

		ui.Row().Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).Children(func() {
			ui.Row().Style(
				s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
			).Children(func() {
				yui.Spinner().Size(yui.SizeSM).Label("Small spinner")
				yui.Spinner().Size(yui.SizeMD).Label("Medium spinner")
				yui.Spinner().Size(yui.SizeLG).Label("Large spinner")
				mutedSpin := yui.Spinner().Size(yui.SizeMD).Label("Muted spinner")
				ui.Effect(func() {
					mutedSpin.Color(theme.Current().TextSecondary)
				})
			})

			ui.Row().Style(
				s.Align(s.Center),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
			).Children(func() {
				yui.PrimaryButton("Save Project").
					Loading(a.btnLoading).
					OnClick(func() { yui.ShowToast("Saved", "Project saved cleanly.", yui.ToneSuccess) })
				yui.Button(func() string {
					if a.btnLoading.Get() {
						return "Stop Loading"
					}
					return "Enable Loading"
				}).OnClick(func() {
					a.btnLoading.Set(!a.btnLoading.Peek())
				})
			})
		})
	})

	// 2. Dialog, Popover & Tooltips
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Dialog, Popover & Tooltips", "Modal scrim dialogs, frosted anchored popovers, and hover tooltips")

		ui.Row().Style(
			s.Align(s.Center),
			s.Wrap(true),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.SM) }),
		).Children(func() {
			yui.PrimaryButton("Open Modal Dialog").OnClick(func() {
				a.demoModalOpen.Set(true)
			})

			popTrigger := yui.Button("Quick Popover").OnClick(func() {
				a.popoverOpen.Set(!a.popoverOpen.Peek())
			})
			yui.Popover(popTrigger.Element(), a.popoverOpen, func(p *yui.PopoverScope) {
				p.Width(260).Frosted()
				ui.Text("Display Overlay").Style(
					s.FontWeight(s.Semibold),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}),
				)
				yui.Switch(a.popAutoSync, "Auto-sync tokens")
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text("Backdrop Tint").Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
						ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.popOpacity.Get()) }).Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
					yui.Slider(a.popOpacity, 20, 100).FillWidth().Label("Backdrop Tint")
				})
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					yui.Button("Done").Size(yui.SizeSM).OnClick(p.Close)
				})
			})

			tip1 := yui.Button("Hover for Tooltip")
			yui.Tooltip(tip1.Element(), "Appears after 0.6s hover or keyboard focus")

			tip2 := yui.GhostButton("Toolbar Action")
			yui.Tooltip(tip2.Element(), "Warm-follows immediately between nearby tooltips")

			tip3 := yui.Button("Disabled with Tip").Disabled(true)
			yui.Tooltip(tip3.Element(), "Explains why this action is currently unavailable")
		})
	})

	// 3. Collapsible & Accordion
	yui.Card().FillWidth().Children(func() {
		yui.CardHeader("Collapsible & Accordion", "Smooth animated height disclosures with Up/Down arrow navigation")

		yui.Collapsible("Advanced GPU Diagnostics", a.diagOpen, func() {
			yui.Alert("Direct3D 11 Hardware Acceleration", "All transitions run off cached GPU layers at display refresh rate.").
				Tone(yui.ToneAccent).
				FillWidth()
		}).Icon(yui.IconInfo())

		yui.Accordion(func(acc *yui.AccordionScope) {
			acc.Item("Rendering Pipeline", a.accSec1, func() {
				ui.Text("100% pure Go without cgo. Windows uses Direct3D 11, macOS uses Metal, and Linux uses OpenGL.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			acc.Item("Keyboard Accessibility", a.accSec2, func() {
				ui.Text("Use Up/Down, Home, and End across accordion headers; Enter or Space toggles sections.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
			acc.Item("Motion & Reduced Motion", a.accSec3, func() {
				ui.Text("When the OS prefers reduced motion, translations snap while opacity fades stay gentle.").Style(
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}),
				)
			})
		})
	})
}
