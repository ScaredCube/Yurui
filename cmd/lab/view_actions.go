package main

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *labApp) renderButtonsPage() {
	a.labSection("Variants", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.PrimaryButton(func() string {
				return fmt.Sprintf("Primary (%d)", a.pressCount.Get())
			}).OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.Button("Secondary").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.GhostButton("Ghost").OnClick(func() { a.pressCount.Set(a.pressCount.Peek() + 1) })
			yui.DangerButton("Danger").OnClick(func() { a.pressCount.Set(0) })
			yui.Button("Disabled").Disabled(true)
			yui.PrimaryButton("Primary Disabled").Disabled(true)
		})
	})

	a.labSection("Sizes", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.PrimaryButton("Small").Size(yui.SizeSM)
			yui.PrimaryButton("Medium").Size(yui.SizeMD)
			yui.PrimaryButton("Large").Size(yui.SizeLG)
		})
	})

	a.labSection("With Icons & Loading", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.Button("New Item").Icon(yui.IconPlus())
			yui.Button("Download").Icon(yui.IconDownload())
			yui.GhostButton("Edit").Icon(yui.IconEdit())
			yui.Button("Continue").TrailingIcon(yui.IconChevronRight())
			yui.PrimaryButton("Save Project").
				Loading(a.btnLoading).
				OnClick(func() { yui.ShowToast("Saved", "Project saved cleanly.", yui.ToneSuccess) })
			yui.Button(func() string {
				if a.btnLoading.Get() {
					return "Stop Loading"
				}
				return "Loading State"
			}).OnClick(func() {
				a.btnLoading.Set(!a.btnLoading.Peek())
			})
		})
	})

	a.labSection("Icon Buttons", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
			yui.IconButton("Add row", yui.IconPlus()).Variant(yui.VariantSecondary).OnClick(func() {
				yui.ShowToast("IconButton", "Added item.", yui.ToneAccent)
			})
			pin := yui.IconButton("Pin panel", func() *ui.SVG {
				if a.pinActive.Get() {
					return yui.IconStarFilled()
				}
				return yui.IconStar()
			}).Active(a.pinActive).OnClick(func() {
				a.pinActive.Set(!a.pinActive.Peek())
			})
			yui.Tooltip(pin.Element(), "Pin")
			yui.IconButton("Run request", yui.IconPlay()).Variant(yui.VariantPrimary)
			yui.IconButton("Copy payload", yui.IconCopy())
			yui.IconButton("Delete item", yui.IconTrash())
			yui.IconButton("Warning action", yui.IconAlert()).Variant(yui.VariantDanger)
		})
	})

	a.labSection("Badges", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
			yui.Badge("GET").Tone(yui.ToneSuccess).Size(yui.SizeSM).Mono()
			yui.Badge("POST").Tone(yui.ToneWarning).Size(yui.SizeSM).Mono()
			yui.Badge("PUT").Tone(yui.ToneAccent).Size(yui.SizeSM).Mono()
			yui.Badge("DELETE").Tone(yui.ToneDanger).Size(yui.SizeSM).Mono()
			yui.Badge("200 OK").Tone(yui.ToneSuccess).Variant(yui.BadgeOutline).Mono()
			yui.Badge("404").Tone(yui.ToneWarning).Variant(yui.BadgeOutline).Mono()
			yui.Badge("500").Tone(yui.ToneDanger).Variant(yui.BadgeSolid).Mono()
			yui.Badge("18 ms").Tone(yui.ToneNeutral).Mono()
		})
	})

	a.labSection("Toggle Buttons & Groups", func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
				yui.Button(func() string {
					if a.btnActive.Get() {
						return "Pinned"
					}
					return "Pin View"
				}).Icon(func() *ui.SVG {
					if a.btnActive.Get() {
						return yui.IconStarFilled()
					}
					return yui.IconStar()
				}).Active(a.btnActive).OnClick(func() {
					a.btnActive.Set(!a.btnActive.Peek())
				})

				yui.ToggleButton(a.togBold, "Bold")
				yui.ToggleButton(a.togAlign, "").Icon(yui.IconLayoutGrid()).Label("Grid view")
				yui.GhostButton("Ghost Active").Active(a.btnActive).OnClick(func() {
					a.btnActive.Set(!a.btnActive.Peek())
				})
			})

			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12)).Children(func() {
				yui.ToggleGroup(func() {
					yui.ToggleButton(a.togBold, "B").Label("Bold")
					yui.ToggleButton(a.togItalic, "I").Label("Italic")
					yui.ToggleButton(a.togUnderline, "U").Label("Underline")
				}).Label("Text formatting")

				yui.ToggleGroup(func() {
					yui.ToggleButton(a.togBold, "List").Icon(yui.IconMenu()).Size(yui.SizeSM)
					yui.ToggleButton(a.togAlign, "Grid").Icon(yui.IconLayoutGrid()).Size(yui.SizeSM)
				}).Label("View mode").Size(yui.SizeSM)
			})
		})
	})

	a.labSection("Tags & TagGroup", func() {
		toggleTags := []string{"Go", "MyGo", "Yurui", "GPU", "Spring", "Opaque", "Desktop"}

		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
				yui.Tag("Design").Icon(yui.IconTag()).Tone(yui.ToneAccent)
				yui.Tag("Selected").Selected(a.btnActive).OnClick(func() {
					a.btnActive.Set(!a.btnActive.Peek())
				})
				yui.Tag("Success").Tone(yui.ToneSuccess).Pill()
				yui.Tag("Warning").Tone(yui.ToneWarning).Variant(yui.BadgeOutline)
				yui.Tag("Removable").Tone(yui.ToneDanger).OnClose(func() {
					yui.ShowToast("Tag", "Closed removable tag.", yui.ToneNeutral)
				})
			})

			yui.TagGroup(a.displayTags).
				Bordered(true).
				MaxVisible(5).
				Tone(yui.ToneAccent).
				EmptyText("No tags selected.").
				OnRemove(func(tag string) {
					cur := a.displayTags.Peek()
					if i := slices.Index(cur, tag); i >= 0 {
						a.displayTags.Set(append(slices.Clone(cur[:i]), cur[i+1:]...))
					}
				})

			ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(6)).Children(func() {
				ui.Text("Toggle:").Style(s.FontSize(12), s.MarginRight(2), s.Dynamic(func() s.Attr {
					return s.TextColor(theme.Current().TextSecondary)
				}))
				for _, t := range toggleTags {
					name := t
					yui.Tag(name).
						Size(yui.SizeSM).
						Variant(yui.BadgeOutline).
						Selected(func() bool {
							return slices.Contains(a.displayTags.Get(), name)
						}).
						OnClick(func() {
							cur := a.displayTags.Peek()
							if i := slices.Index(cur, name); i >= 0 {
								a.displayTags.Set(append(slices.Clone(cur[:i]), cur[i+1:]...))
							} else {
								a.displayTags.Set(append(slices.Clone(cur), name))
							}
						})
				}
			})
		})
	})

	a.labSection("Split, Copy & Hold Actions", func() {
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
					yui.ShowToast("Rollback", "Rolled back release.", yui.ToneWarning)
				})
			}).Icon(yui.IconSend()).OnClick(func() {
				yui.ShowToast("Deploy", "Deploying to production.", yui.ToneSuccess)
			})

			yui.SplitButton("Save", func(m *yui.MenuScope) {
				m.Item("Save Copy", func() { yui.ShowToast("Saved", "Saved copy.", yui.ToneNeutral) })
				m.Item("Save All", func() { yui.ShowToast("Saved", "Saved all files.", yui.ToneSuccess) })
			}).Icon(yui.IconSave()).OnClick(func() {
				yui.ShowToast("Saved", "File saved.", yui.ToneSuccess)
			})

			yui.CopyButton("go get github.com/ScaredCube/Yurui").
				Variant(yui.VariantSecondary).
				Label("Copy Install").
				OnCopy(func(_ string) {
					yui.ShowToast("Copied", "Install command copied.", yui.ToneSuccess)
				})

			yui.CopyButton("yurui-secret-token")

			yui.HoldToConfirm("Hold to Purge").
				Icon(yui.IconTrash()).
				HoldingLabel("Keep holding...").
				OnConfirm(func() {
					yui.ShowToast("Purged", "Cache cleared after hold.", yui.ToneDanger)
				})
		})
	})

	a.labSection("Avatars & Groups", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(16)).Children(func() {
			yui.Avatar("Rin Shima").Size(yui.SizeSM).Status(yui.AvatarOnline)
			yui.Avatar("Nadeshiko Kagamihara").Size(yui.SizeMD).Status(yui.AvatarAway)
			yui.Avatar("Chiaki Ogaki").Size(yui.SizeLG).Shape(yui.AvatarRounded).Status(yui.AvatarBusy)
			yui.Avatar("Workspace").Icon(yui.IconLayers()).Tone(yui.ToneAccent)

			yui.AvatarGroup([]yui.AvatarMember{
				{Name: "Rin Shima"},
				{Name: "Nadeshiko Kagamihara"},
				{Name: "Chiaki Ogaki"},
				{Name: "Aoi Inuyama"},
				{Name: "Ena Saito"},
				{Name: "Minami Toba"},
			}).Max(4)
		})
	})

	a.labSection("Keycaps", func() {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8)).Children(func() {
			yui.Kbd("Ctrl+B")
			yui.Kbd("Ctrl+Enter")
			yui.Kbd("Tab")
			yui.Kbd("Shift+Tab")
			yui.Kbd("Esc")
		})
	})
}
