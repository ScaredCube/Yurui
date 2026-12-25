package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderOverlaysPage() {
	a.labSection("Modal Dialog", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.PrimaryButton("Open Dialog").OnClick(func() {
				a.demoModalOpen.Set(true)
			})
		})
	})

	a.labSection("Edge Drawers", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.Button("Left Drawer").Icon(yui.IconPanelLeft()).OnClick(func() {
				a.demoDrawerLeftOpen.Set(true)
			})
			yui.PrimaryButton("Right Drawer").Icon(yui.IconPanelRight()).OnClick(func() {
				a.demoDrawerRightOpen.Set(true)
			})
			yui.Button("Bottom Sheet").OnClick(func() {
				a.demoDrawerBottomOpen.Set(true)
			})
		})
	})

	a.labSection("Popover", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			popTrigger := yui.Button("Frosted Popover").OnClick(func() {
				a.popoverOpen.Set(!a.popoverOpen.Peek())
			})
			yui.Popover(popTrigger.Element(), a.popoverOpen, func(p *yui.PopoverScope) {
				p.Width(248).Frosted()
				ui.Text("Overlay").Style(
					s.FontWeight(s.Semibold),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Body), s.TextColor(tok.TextPrimary))
					}),
				)
				yui.Switch(a.popAutoSync, "Auto-sync")
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text("Tint").Style(s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
						}))
						ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.popOpacity.Get()) }).Style(
							s.Dynamic(func() s.Attr {
								tok := theme.Current()
								return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
							}),
						)
					})
					yui.Slider(a.popOpacity, 20, 100).FillWidth().Label("Tint")
				})
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					yui.Button("Done").Size(yui.SizeSM).OnClick(p.Close)
				})
			})
		})
	})

	a.labSection("Popconfirm & ConfirmDialog", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			delBtn := yui.DangerButton("Delete Item").Icon(yui.IconTrash()).OnClick(func() {
				a.popConfirm1.Set(true)
			})
			yui.Popconfirm(delBtn.Element(), a.popConfirm1, "Delete this item?").
				Description("This action cannot be undone.").
				ConfirmText("Delete").
				OnConfirm(func() {
					yui.ShowToast("Deleted", "Item removed safely.", yui.ToneDanger)
				})

			pubBtn := yui.Button("Publish Release").OnClick(func() {
				a.popConfirm2.Set(true)
			})
			yui.Popconfirm(pubBtn.Element(), a.popConfirm2, "Publish v0.5.0?").
				Tone(yui.ToneAccent).
				Icon(yui.IconInfo()).
				ConfirmText("Publish").
				OnConfirm(func() {
					yui.ShowToast("Published", "Release published.", yui.ToneSuccess)
				})

			yui.Button("Open ConfirmDialog").OnClick(func() {
				a.confirmDlgOp.Set(true)
			})
			yui.ConfirmDialog(a.confirmDlgOp, "Reset Workspace", "All local caches and temporary layouts will be cleared.", func() {
				yui.ShowToast("Reset", "Workspace reset complete.", yui.ToneWarning)
			}).ConfirmText("Reset Workspace")
		})
	})

	a.labSection("Command Palette", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.PrimaryButton("Open Command Palette").Icon(yui.IconSearch()).OnClick(func() {
				a.cmdPaletteOpen.Set(true)
			})
			yui.Kbd("Ctrl+K")
		})
	})

	a.labSection("Tooltips", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			tip1 := yui.Button("Top Tooltip")
			yui.Tooltip(tip1.Element(), "Default top tooltip")

			tip2 := yui.Button("Right Tooltip")
			yui.Tooltip(tip2.Element(), "Anchored to the right", ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 8})

			tip3 := yui.Button("Disabled").Disabled(true)
			yui.Tooltip(tip3.Element(), "Unavailable right now")
		})
	})
}

func (a *labApp) renderFeedbackPage() {
	a.labSection("Alerts", func() {
		syncDesc := ui.NewMemo(func() string {
			if msg := a.alertSyncMsg.Get(); msg != "" {
				return msg
			}
			return "Tokens active."
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			yui.Alert("Accent", syncDesc).
				Tone(yui.ToneAccent).
				FillWidth().
				Action(func() {
					yui.Button("Refresh").Size(yui.SizeSM).OnClick(func() {
						msg := "Verified contrast ratios."
						a.alertSyncMsg.Set(msg)
						yui.ShowToast("Verified", msg, yui.ToneSuccess)
					})
				})
			yui.Alert("Success", "All tests passed cleanly.").Tone(yui.ToneSuccess).FillWidth()
			yui.Alert("Warning", "Reduced motion disables translations.").Tone(yui.ToneWarning).FillWidth()
			yui.Alert("Danger", "Clearing cache regenerates textures.").Tone(yui.ToneDanger).FillWidth()
		})
	})

	a.labSection("Toasts", func() {
		ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(10)).Children(func() {
			yui.Button("Neutral").OnClick(func() {
				yui.ShowToast("Copied", "Hex color copied.", yui.ToneNeutral)
			})
			yui.Button("Accent").OnClick(func() {
				yui.ShowToast("Theme", theme.Peek().Name, yui.ToneAccent)
			})
			yui.Button("Success").OnClick(func() {
				yui.ShowToast("Saved", "Changes persisted.", yui.ToneSuccess)
			})
			yui.Button("Warning").OnClick(func() {
				yui.ShowToast("Contrast", "Border contrast boosted.", yui.ToneWarning)
			})
			yui.DangerButton("With Undo").OnClick(func() {
				prev := a.pressCount.Peek()
				a.pressCount.Set(0)
				yui.ShowToastAction("Reset", "Counter cleared to 0.", yui.ToneDanger, "Undo", func() {
					a.pressCount.Set(prev)
				})
			})
		})
	})

	a.labSection("Progress & Spinners", func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
			ui.Column().Style(s.Width(420), s.MaxWidth(s.Fill), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("Transfer").Style(s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextSecondary))
					}))
					ui.Text(func() string { return fmt.Sprintf("%.0f%%", a.progressVal.Get()*100) }).Style(
						s.Dynamic(func() s.Attr {
							tok := theme.Current()
							return s.Of(s.FontSize(tok.Type.Caption), s.TextColor(tok.TextPrimary))
						}),
					)
				})
				yui.Progress(a.progressVal).Label("Transfer").FillWidth()
			})

			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				yui.Button("-15%").Size(yui.SizeSM).OnClick(func() {
					a.progressVal.Set(max(0, a.progressVal.Peek()-0.15))
				})
				yui.Button("+15%").Size(yui.SizeSM).OnClick(func() {
					a.progressVal.Set(min(1, a.progressVal.Peek()+0.15))
				})
				yui.Button("100%").Size(yui.SizeSM).OnClick(func() {
					a.progressVal.Set(1)
				})
			})

			ui.Row().Style(s.Width(420), s.MaxWidth(s.Fill), s.Gap(16)).Children(func() {
				ui.Box().Style(s.Grow(1)).Children(func() {
					yui.Progress(0.82).Tone(yui.ToneSuccess).Size(yui.SizeSM).FillWidth()
				})
				ui.Box().Style(s.Grow(1)).Children(func() {
					yui.Progress(-1).Tone(yui.ToneAccent).Size(yui.SizeSM).FillWidth()
				})
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(18)).Children(func() {
				yui.Spinner().Size(yui.SizeSM).Label("Small spinner")
				yui.Spinner().Size(yui.SizeMD).Label("Medium spinner")
				yui.Spinner().Size(yui.SizeLG).Label("Large spinner")
				yui.VDivider().Height(24)
				yui.ProgressRing(a.progressVal).Size(yui.SizeSM)
				yui.ProgressRing(a.progressVal).Size(yui.SizeMD).ShowValue(true)
				yui.ProgressRing(a.progressVal).Size(yui.SizeLG).Tone(yui.ToneSuccess).ShowValue(true)
				yui.ProgressRing(-1).Size(yui.SizeMD).Tone(yui.ToneAccent)
			})
		})
	})

	a.labSection("Skeleton Placeholders", func() {
		ui.Column().Style(s.Width(420), s.MaxWidth(s.Fill), s.Gap(12)).Children(func() {
			yui.Switch(a.skelAnimated, "Animate shimmer").Size(yui.SizeSM)
			yui.Card().FillWidth().Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
					yui.Skeleton().Circle(40).Animated(a.skelAnimated)
					ui.Column().Style(s.Grow(1), s.Gap(8)).Children(func() {
						yui.Skeleton().Width(140).Height(13).Animated(a.skelAnimated)
						yui.Skeleton().Width(210).Height(11).Animated(a.skelAnimated)
					})
				})
				yui.SkeletonText(3).Animated(a.skelAnimated)
			})
		})
	})

	a.labSection("Empty State", func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(
					s.Radius(tok.Radius.Container),
					s.Background(tok.BgSurface),
					s.BorderColor(tok.BorderSubtle),
				)
			}),
		).Children(func() {
			yui.EmptyState("No Results", "Adjust your search or create a new item.").
				Compact().
				Action(func() {
					yui.PrimaryButton("Create").Size(yui.SizeSM)
				})
		})
	})
}
