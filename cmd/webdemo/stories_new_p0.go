package main

import (
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/yui"
)

func (a *demoApp) storySplitCopyHold() {
	a.sectionBlock("SplitButton", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.PrimarySplitButton("Deploy", func(m *yui.MenuScope) {
				m.ItemIcon(yui.IconPlay(), "Deploy to Staging", func() {
					yui.ShowToast("Deploy", "Deploying to staging.", yui.ToneAccent)
				})
				m.ItemIcon(yui.IconDownload(), "Export Artifact", func() {
					yui.ShowToast("Export", "Artifact exported.", yui.ToneNeutral)
				})
				m.Separator()
				m.DangerItemIcon(yui.IconTrash(), "Rollback Release", func() {
					yui.ShowToast("Rollback", "Release rolled back.", yui.ToneWarning)
				})
			}).Icon(yui.IconSend()).OnClick(func() {
				yui.ShowToast("Deploy", "Deploying to production.", yui.ToneSuccess)
			})

			yui.SplitButton("Save", func(m *yui.MenuScope) {
				m.Item("Save Copy", func() { yui.ShowToast("Saved", "Saved copy.", yui.ToneNeutral) })
				m.Item("Save All", func() { yui.ShowToast("Saved", "Saved all files.", yui.ToneSuccess) })
			}).Icon(yui.IconSave()).OnClick(func() {
				yui.ShowToast("Saved", "Saved active file.", yui.ToneSuccess)
			})

			yui.DangerSplitButton("Archive", func(m *yui.MenuScope) {
				m.DangerItem("Delete Permanently", func() {
					yui.ShowToast("Deleted", "Workspace removed.", yui.ToneDanger)
				})
			})
		})
	})

	a.sectionBlock("CopyButton", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.CopyButton("go get github.com/ScaredCube/Yurui").
				Variant(yui.VariantSecondary).
				Label("Copy Install").
				OnCopy(func(_ string) {
					yui.ShowToast("Copied", "Install command copied.", yui.ToneSuccess)
				})

			yui.CopyButton("yurui-api-key-9f2a").
				Variant(yui.VariantPrimary).
				Label("Copy Token").
				CopiedLabel("Token Copied")

			yui.CopyButton("https://yurui.scc.moe")
		})
	})

	a.sectionBlock("HoldToConfirm", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.HoldToConfirm("Hold to Delete").
				Icon(yui.IconTrash()).
				HoldingLabel("Keep holding...").
				OnConfirm(func() {
					yui.ShowToast("Confirmed", "Destructive action completed.", yui.ToneDanger)
				})

			yui.HoldToConfirm("Hold to Publish").
				Variant(yui.VariantPrimary).
				Icon(yui.IconSend()).
				OnConfirm(func() {
					yui.ShowToast("Published", "Release published.", yui.ToneSuccess)
				})
		})
	})
}

func (a *demoApp) storyColorPicker() {
	accent := ui.NewSignal(s.Hex("#7C6AF2"))
	surface := ui.NewSignal(s.Hex("#EC6C9B"))

	a.sectionBlock("ColorPicker & ColorSwatch", func() {
		ui.Row().Style(s.Align(s.End), s.Wrap(true), s.Gap(14)).Children(func() {
			yui.Field("Accent (HSVA)", "", false, func() {
				yui.ColorPicker(accent).Width(164)
			})
			yui.Field("Opaque Only", "", false, func() {
				yui.ColorPicker(surface).Alpha(false).Size(yui.SizeSM).Width(148)
			})
			yui.Field("Swatches", "", false, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					yui.ColorSwatch(accent).Size(28)
					yui.ColorSwatch(surface).Size(28)
				})
			})
		})
	})

	a.sectionBlock("Inline ColorPanel", func() {
		yui.Card().Children(func() {
			yui.ColorPanel(accent).Width(256)
		})
	})
}

func (a *demoApp) storyDropZone() {
	selectedName := ui.NewSignal("tokens.json")
	compactName := ui.NewSignal("")

	formatSelection := func(files []string) string {
		if len(files) == 0 {
			return ""
		}
		base := filepath.Base(files[0])
		if len(files) == 1 {
			return base
		}
		return fmt.Sprintf("%s (+%d)", base, len(files)-1)
	}

	a.sectionBlock("Standard DropZone", func() {
		yui.DropZone().
			Description("Drop .png, .svg, or .json files here, or click to choose from disk").
			Accept(".png", ".svg", ".json").
			FileName(selectedName).
			OnDrop(func(dropped []string) {
				selectedName.Set(formatSelection(dropped))
				yui.ShowToast("Selected", fmt.Sprintf("Loaded %d file(s).", len(dropped)), yui.ToneSuccess)
			}).
			OnReject(func(rejected []string) {
				yui.ShowToast("Rejected", fmt.Sprintf("Skipped %d unsupported file(s).", len(rejected)), yui.ToneWarning)
			})
	})

	a.sectionBlock("Compact DropZone", func() {
		yui.DropZone().
			Compact(true).
			Title("Drop attachment or click to browse").
			Description("Single file mode").
			FileName(compactName).
			Multiple(false).
			OnDrop(func(dropped []string) {
				compactName.Set(formatSelection(dropped))
				yui.ShowToast("Selected", formatSelection(dropped), yui.ToneSuccess)
			})
	})
}

func (a *demoApp) storyPaginationStepper() {
	page := ui.NewSignal(4)
	step := ui.NewSignal(1)

	a.sectionBlock("Pagination", func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			yui.Pagination(page, 18)
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(16)).Children(func() {
				yui.Pagination(page, 18).Size(yui.SizeSM)
				yui.Pagination(page, 18).Compact(true).Size(yui.SizeSM)
			})
		})
	})

	a.sectionBlock("Stepper", func() {
		steps := []yui.StepItem{
			{Title: "Source", Description: "Pick files"},
			{Title: "Configure", Description: "Set options"},
			{Title: "Review", Description: "Verify output"},
			{Title: "Publish", Description: "Ship build"},
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
			yui.Stepper(step, steps).Clickable(true)
			ui.Row().Style(s.Gap(8)).Children(func() {
				yui.Button("Back").Size(yui.SizeSM).Disabled(func() bool { return step.Get() <= 0 }).OnClick(func() {
					step.Set(max(0, step.Peek()-1))
				})
				yui.PrimaryButton("Next Step").Size(yui.SizeSM).Disabled(func() bool { return step.Get() >= len(steps) }).OnClick(func() {
					step.Set(min(len(steps), step.Peek()+1))
				})
			})
		})
	})

	a.sectionBlock("Vertical Stepper", func() {
		vSteps := []yui.StepItem{
			{Title: "Build binary", Description: "Compiled for native desktop target"},
			{Title: "Run checks", Description: "All reactive diagnostics passed"},
			{Title: "Package release", Description: "Ready for distribution", Status: yui.StepPending},
		}
		yui.Stepper(ui.NewSignal(1), vSteps).Vertical(true).Size(yui.SizeSM)
	})
}

func (a *demoApp) storyCommandPalette() {
	open := ui.NewSignal(false)
	items := []yui.CommandItem{
		{ID: "new-doc", Title: "New Document", Subtitle: "Create a blank workspace file", Group: "File", Keywords: "create add file", Shortcut: "Ctrl+N", Icon: yui.IconPlus()},
		{ID: "save-all", Title: "Save All Files", Subtitle: "Persist pending workspace edits", Group: "File", Keywords: "write persist", Shortcut: "Ctrl+S", Icon: yui.IconSave()},
		{ID: "open-settings", Title: "Preferences", Subtitle: "Theme, contrast, and motion", Group: "Workspace", Keywords: "config options", Shortcut: "Ctrl+,", Icon: yui.IconSettings()},
		{ID: "toggle-sidebar", Title: "Toggle Sidebar Rail", Subtitle: "Switch between expanded and compact", Group: "Workspace", Keywords: "nav panel", Shortcut: "Ctrl+B", Icon: yui.IconPanelLeft()},
		{ID: "run-tests", Title: "Run Unit Tests", Subtitle: "Execute go test across packages", Group: "Developer", Keywords: "verify check", Shortcut: "Ctrl+T", Icon: yui.IconTerminal()},
		{ID: "export-disabled", Title: "Export Cloud Snapshot", Subtitle: "Sign in required", Group: "Developer", Icon: yui.IconDownload(), Disabled: true},
	}

	yui.CommandPalette(open, items).OnSelect(func(it yui.CommandItem) {
		yui.ShowToast("Command", "Ran "+it.Title, yui.ToneAccent)
	})

	a.sectionBlock("Modal CommandPalette", func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			yui.PrimaryButton("Open Command Palette").Icon(yui.IconSearch()).OnClick(func() {
				open.Set(true)
			})
			yui.Kbd("Ctrl+K")
		})
	})

	a.sectionBlock("Embedded CommandView", func() {
		yui.CommandView(items).MaxHeight(240).OnSelect(func(it yui.CommandItem) {
			yui.ShowToast("Command", "Selected "+it.Title, yui.ToneAccent)
		})
	})
}

func (a *demoApp) storySkeletonRing() {
	animated := ui.NewSignal(true)
	ringVal := ui.NewSignal(0.68)

	a.sectionBlock("ProgressRing", func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(20)).Children(func() {
				yui.ProgressRing(ringVal).Size(yui.SizeSM)
				yui.ProgressRing(ringVal).Size(yui.SizeMD).ShowValue(true)
				yui.ProgressRing(ringVal).Size(yui.SizeLG).Tone(yui.ToneSuccess).ShowValue(true)
				yui.ProgressRing(-1).Size(yui.SizeMD).Tone(yui.ToneAccent)
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				yui.Button("-20%").Size(yui.SizeSM).OnClick(func() { ringVal.Set(max(0, ringVal.Peek()-0.20)) })
				yui.Button("+20%").Size(yui.SizeSM).OnClick(func() { ringVal.Set(min(1, ringVal.Peek()+0.20)) })
				yui.Button("100%").Size(yui.SizeSM).OnClick(func() { ringVal.Set(1) })
			})
		})
	})

	a.sectionBlock("Skeleton & SkeletonText", func() {
		ui.Column().Style(s.Width(420), s.MaxWidth(s.Fill), s.Gap(12)).Children(func() {
			yui.Switch(animated, "Animate shimmer").Size(yui.SizeSM)
			yui.Card().FillWidth().Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
					yui.Skeleton().Circle(40).Animated(animated)
					ui.Column().Style(s.Grow(1), s.Gap(8)).Children(func() {
						yui.Skeleton().Width(140).Height(13).Animated(animated)
						yui.Skeleton().Width(210).Height(11).Animated(animated)
					})
				})
				yui.SkeletonText(3).Animated(animated)
			})
		})
	})
}

func (a *demoApp) storyAvatar() {
	a.sectionBlock("Sizes, Shapes & Presence", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Avatar("Rin Shima").Size(yui.SizeSM).Status(yui.AvatarOnline)
			yui.Avatar("Nadeshiko Kagamihara").Size(yui.SizeMD).Status(yui.AvatarAway)
			yui.Avatar("Chiaki Ogaki").Size(yui.SizeLG).Status(yui.AvatarBusy)
			yui.Avatar("Aoi Inuyama").Size(yui.SizeMD).Shape(yui.AvatarRounded).Status(yui.AvatarOffline)
			yui.Avatar("Workspace").Icon(yui.IconLayers()).Tone(yui.ToneAccent)
		})
	})

	a.sectionBlock("AvatarGroup", func() {
		members := []yui.AvatarMember{
			{Name: "Rin Shima"},
			{Name: "Nadeshiko Kagamihara"},
			{Name: "Chiaki Ogaki"},
			{Name: "Aoi Inuyama"},
			{Name: "Ena Saito"},
			{Name: "Minami Toba"},
		}
		ui.Column().Style(s.Gap(12)).Children(func() {
			yui.AvatarGroup(members).Max(4)
			yui.AvatarGroup(members).Max(3).Size(yui.SizeSM).Shape(yui.AvatarRounded)
		})
	})
}
