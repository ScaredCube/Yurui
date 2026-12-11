package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/yui"
	"github.com/ScaredCube/Yurui/theme"
)

type sidebarRowMenuKey struct{}

func (a *postmanApp) renderSidebar(c *ui.Context, tok theme.Tokens) {
	ui.Column(c).
		Fill().
		Background(tok.BgSurface).
		Padding(tok.Space.SM).
		Gap(tok.Space.SM).
		Children(func() {
			yui.Tabs(c, &a.sidebarTab, "Collections", "History").Size(yui.SizeSM).FullWidth()

			ui.Row(c).FillWidth().Gap(tok.Space.XS).AlignItems(ui.Center).Children(func() {
				yui.Input(c, &a.searchQuery).
					Icon(yui.IconSearch()).
					Size(yui.SizeSM).
					Placeholder("Filter requests...").
					Label("Filter requests").
					Grow(1)

				if a.sidebarTab == 0 {
					newBtn := yui.IconButton(c, "New Request", yui.IconPlus()).
						Size(yui.SizeSM).
						Variant(yui.VariantSecondary)
					yui.Tooltip(c, newBtn.Element(), "New blank request")
					if newBtn.Clicked() {
						a.createNewRequest()
					}
				} else {
					clrBtn := yui.IconButton(c, "Clear History", yui.IconTrash()).
						Size(yui.SizeSM).
						Variant(yui.VariantGhost).
						Disabled(len(a.history) == 0)
					yui.Tooltip(c, clrBtn.Element(), "Clear session history")
					if clrBtn.Clicked() {
						a.clearHistOpen = true
					}
				}
			})

			yui.Divider(c)

			yui.TabPanels(c, a.sidebarTab, func(page int) {
				if page == 0 {
					a.renderCollectionsList(c, tok)
				} else {
					a.renderHistoryList(c, tok)
				}
			}).Fill()
		})
}

func (a *postmanApp) renderCollectionsList(c *ui.Context, tok theme.Tokens) {
	query := strings.ToLower(strings.TrimSpace(a.searchQuery))
	var indices []int
	for i, doc := range a.collections {
		if query == "" ||
			strings.Contains(strings.ToLower(doc.Name), query) ||
			strings.Contains(strings.ToLower(doc.URL), query) ||
			strings.Contains(strings.ToLower(doc.Method()), query) {
			indices = append(indices, i)
		}
	}

	if len(a.collections) == 0 {
		yui.EmptyState(c, "No saved requests", "Configure a request on the right and click Save, or start a new one.").
			Compact().
			Fill().
			Action(func() {
				if yui.Button(c, "Save Current").Size(yui.SizeSM).Clicked() {
					a.openSaveDialog()
				}
			})
		return
	}

	if len(indices) == 0 {
		yui.EmptyState(c, "No matching requests", fmt.Sprintf("Nothing in Collections matches %q.", a.searchQuery)).
			Compact().
			Fill()
		return
	}

	yui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			for _, idx := range indices {
				i := idx
				doc := a.collections[i]
				a.renderCollectionRow(c, tok, i, doc)
			}
		})
	})
}

func (a *postmanApp) renderCollectionRow(c *ui.Context, tok theme.Tokens, idx int, doc RequestDoc) {
	isSelected := a.activeColID != "" && a.activeColID == doc.ID
	row := ui.ButtonBase(c).
		Key(doc.ID).
		FillWidth().
		Padding(8, 8).
		Radius(tok.Radius.Control).
		Cursor(ui.CursorPointer).
		Transition(motion.ColorTransition())

	bg := ui.Transparent
	border := ui.Transparent
	if isSelected {
		bg = tok.BgElevated
		border = tok.BorderStrong
	} else if row.Pressed() {
		bg = tok.BgPressed
	} else if row.Hovered() {
		bg = tok.BgHover
	}
	row.Background(bg).Border(1, border)

	row.Children(func() {
		ui.Column(c).FillWidth().Gap(3).Children(func() {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				yui.Badge(c, doc.Method()).
					Size(yui.SizeSM).
					Mono().
					Color(a.methodColor(tok, doc.MethodIdx))
				ui.Text(c, doc.Name).
					SingleLine().
					FontSize(tok.Type.Body).
					FontWeight(500).
					TextColor(tok.TextPrimary).
					Grow(1)
			})
			urlText := strings.TrimSpace(doc.URL)
			if urlText == "" {
				urlText = "No URL"
			}
			ui.Text(c, urlText).
				SingleLine().
				Font("monospace").
				FontSize(11).
				TextColor(tok.TextSecondary).
				FillWidth()
		})
	})

	if row.Clicked() {
		a.loadRequest(doc, true)
	}

	menuOpen := ui.Local(row, sidebarRowMenuKey{}, func() bool { return false })
	yui.ContextMenu(c, row, menuOpen, func(m *yui.MenuScope) {
		m.ItemIcon(yui.IconPlay(), "Open Request", func() {
			a.loadRequest(doc, true)
		})
		m.ItemIcon(yui.IconCopy(), "Duplicate", func() {
			cp := doc.Clone()
			cp.ID = a.nextDocID("req")
			cp.Name = doc.Name + " Copy"
			a.collections = append(a.collections, cp)
			yui.ShowToast(c, "Duplicated", fmt.Sprintf("Created %q.", cp.Name), yui.ToneNeutral)
		})
		m.ItemIcon(yui.IconEdit(), "Rename", func() {
			a.renameTarget = idx
			a.renameValue = doc.Name
			a.renameOpen = true
		})
		m.ItemIcon(yui.IconCopy(), "Copy as cURL", func() {
			curl := BuildCURLCommand(doc, a.envVars)
			c.Services().WriteClipboard(curl)
			yui.ShowToast(c, "Copied cURL", "Request copied as cURL command.", yui.ToneSuccess)
		})
		m.Separator()
		m.DangerItemIcon(yui.IconTrash(), "Delete", func() {
			if idx >= 0 && idx < len(a.collections) {
				removed := a.collections[idx]
				a.collections = append(a.collections[:idx], a.collections[idx+1:]...)
				if a.activeColID == removed.ID {
					a.activeColID = ""
				}
				yui.ShowToastAction(c, "Request Deleted", fmt.Sprintf("Removed %q.", removed.Name), yui.ToneDanger, "Undo", func() {
					if idx <= len(a.collections) {
						a.collections = append(a.collections[:idx], append([]RequestDoc{removed}, a.collections[idx:]...)...)
					} else {
						a.collections = append(a.collections, removed)
					}
				})
			}
		})
	})
}

func (a *postmanApp) renderHistoryList(c *ui.Context, tok theme.Tokens) {
	if len(a.history) == 0 {
		yui.EmptyState(c, "No history yet", "Requests you send will be logged here for quick replay.").
			Compact().
			Fill()
		return
	}

	query := strings.ToLower(strings.TrimSpace(a.searchQuery))
	var entries []HistoryEntry
	for _, h := range a.history {
		if query == "" ||
			strings.Contains(strings.ToLower(h.Request.URL), query) ||
			strings.Contains(strings.ToLower(h.Request.Method()), query) {
			entries = append(entries, h)
		}
	}

	if len(entries) == 0 {
		yui.EmptyState(c, "No matching history", fmt.Sprintf("No history entries match %q.", a.searchQuery)).
			Compact().
			Fill()
		return
	}

	yui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			for _, h := range entries {
				entry := h
				row := ui.ButtonBase(c).
					Key(entry.ID).
					FillWidth().
					Padding(8, 8).
					Radius(tok.Radius.Control).
					Cursor(ui.CursorPointer).
					Transition(motion.ColorTransition())

				bg := ui.Transparent
				if row.Pressed() {
					bg = tok.BgPressed
				} else if row.Hovered() {
					bg = tok.BgHover
				}
				row.Background(bg)

				row.Children(func() {
					ui.Column(c).FillWidth().Gap(3).Children(func() {
						ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(6).Children(func() {
							ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
								yui.Badge(c, entry.Request.Method()).
									Size(yui.SizeSM).
									Mono().
									Color(a.methodColor(tok, entry.Request.MethodIdx))
								if entry.Error != "" {
									yui.Badge(c, "ERR").Size(yui.SizeSM).Tone(yui.ToneDanger).Mono()
								} else if entry.StatusCode > 0 {
									yui.Badge(c, fmt.Sprintf("%d", entry.StatusCode)).
										Size(yui.SizeSM).
										Tone(a.statusTone(entry.StatusCode)).
										Mono()
								}
							})
							ui.Text(c, entry.Timestamp.Format("15:04:05")).
								SingleLine().
								Font("monospace").
								FontSize(10.5).
								TextColor(tok.TextDisabled)
						})
						ui.Text(c, entry.Request.URL).
							SingleLine().
							Font("monospace").
							FontSize(11).
							TextColor(tok.TextSecondary).
							FillWidth()
					})
				})

				if row.Clicked() {
					a.loadRequest(entry.Request, false)
				}
			}
		})
	})
}
