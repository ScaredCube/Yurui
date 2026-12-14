package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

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
