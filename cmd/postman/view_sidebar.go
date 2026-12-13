package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/motion"
	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type indexedCollection struct {
	idx int
	doc RequestDoc
}

func (a *postmanApp) renderSidebar() {
	ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(func() s.Color { return theme.Current().BgSurface }),
			s.Padding(func() float32 { return theme.Current().Space.SM }),
			s.Gap(func() float32 { return theme.Current().Space.SM }),
		).
		Children(func() {
			yui.Tabs(a.sidebarTab, "Collections", "History").Size(yui.SizeSM).FullWidth()

			ui.Row().
				Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.XS) }),
				).
				Children(func() {
					yui.Input(a.searchQuery).
						Icon(yui.IconSearch()).
						Size(yui.SizeSM).
						Placeholder("Filter requests...").
						Label("Filter requests").
						Grow(1)

					ui.Show(func() bool { return a.sidebarTab.Get() == 0 }, func() {
						newBtn := yui.IconButton("New Request", yui.IconPlus()).
							Size(yui.SizeSM).
							Variant(yui.VariantSecondary).
							OnClick(func() { a.createNewRequest() })
						yui.Tooltip(newBtn.Element(), "New blank request")
					}, func() {
						clrBtn := yui.IconButton("Clear History", yui.IconTrash()).
							Size(yui.SizeSM).
							Variant(yui.VariantGhost).
							Disabled(func() bool { return len(a.history.Get()) == 0 }).
							OnClick(func() { a.clearHistOpen.Set(true) })
						yui.Tooltip(clrBtn.Element(), "Clear session history")
					})
				})

			yui.Divider()

			yui.TabPanels(a.sidebarTab, func(page int) {
				if page == 0 {
					a.renderCollectionsList()
				} else {
					a.renderHistoryList()
				}
			}).Fill()
		})
}

func (a *postmanApp) renderCollectionsList() {
	filtered := ui.NewMemoFunc(func() []indexedCollection {
		cols := a.collections.Get()
		query := strings.ToLower(strings.TrimSpace(a.searchQuery.Get()))
		var out []indexedCollection
		for i, doc := range cols {
			if query == "" ||
				strings.Contains(strings.ToLower(doc.Name), query) ||
				strings.Contains(strings.ToLower(doc.URL), query) ||
				strings.Contains(strings.ToLower(doc.Method()), query) {
				out = append(out, indexedCollection{idx: i, doc: doc})
			}
		}
		return out
	}, nil)

	ui.Show(func() bool { return len(a.collections.Get()) == 0 }, func() {
		yui.EmptyState("No saved requests", "Configure a request on the right and click Save, or start a new one.").
			Compact().
			Fill().
			Action(func() {
				yui.Button("Save Current").Size(yui.SizeSM).OnClick(func() {
					a.openSaveDialog()
				})
			})
	}, func() {
		ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
			emptyDesc := ui.NewMemo(func() string {
				return fmt.Sprintf("Nothing in Collections matches %q.", a.searchQuery.Get())
			})
			yui.EmptyState("No matching requests", emptyDesc).
				Compact().
				Fill()
		}, func() {
			yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.For(filtered, func(item indexedCollection) string {
						return item.doc.ID
					}, func(item indexedCollection) {
						a.renderCollectionRow(item.idx, item.doc)
					})
				})
			})
		})
	})
}

func (a *postmanApp) renderCollectionRow(idx int, doc RequestDoc) {
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	menuOpen := ui.NewSignal(false)

	row := ui.ButtonBase().
		Key(doc.ID).
		Style(
			s.Width(s.Fill),
			s.Padding(8, 8),
			s.Cursor(s.CursorPointer),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				selected := a.activeColID.Get() != "" && a.activeColID.Get() == doc.ID
				bg := s.Transparent
				border := s.Transparent
				if selected {
					bg = tok.BgElevated
					border = tok.BorderStrong
				} else if pressed.Get() {
					bg = tok.BgPressed
				} else if hovered.Get() {
					bg = tok.BgHover
				}
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(border),
				)
			}),
		).
		OnHover(func(h bool) { hovered.Set(h) }).
		OnPress(func(p bool) { pressed.Set(p) }).
		OnClick(func() { a.loadRequest(doc, true) }).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.DynamicOn(func() s.Color { return a.methodColor(theme.Current(), doc.MethodIdx) }, func(col s.Color) {
						yui.Badge(doc.Method()).
							Size(yui.SizeSM).
							Mono().
							Color(col)
					})
					ui.Text(doc.Name).
						Style(
							s.MaxLines(1),
							s.FontWeight(s.Medium),
							s.Grow(1),
							s.FontSize(func() float32 { return theme.Current().Type.Body }),
							s.TextColor(func() s.Color { return theme.Current().TextPrimary }),
						)
				})
				urlText := strings.TrimSpace(doc.URL)
				if urlText == "" {
					urlText = "No URL"
				}
				ui.Text(urlText).
					Style(
						s.MaxLines(1),
						s.Font("monospace"),
						s.FontSize(11),
						s.Width(s.Fill),
						s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
					)
			})
		})

	yui.ContextMenu(row, menuOpen, func(m *yui.MenuScope) {
		m.ItemIcon(yui.IconPlay(), "Open Request", func() {
			a.loadRequest(doc, true)
		})
		m.ItemIcon(yui.IconCopy(), "Duplicate", func() {
			cp := doc.Clone()
			cp.ID = a.nextDocID("req")
			cp.Name = doc.Name + " Copy"
			cols := a.collections.Peek()
			next := append([]RequestDoc(nil), cols...)
			next = append(next, cp)
			a.collections.Set(next)
			yui.ShowToast("Duplicated", fmt.Sprintf("Created %q.", cp.Name), yui.ToneNeutral)
		})
		m.ItemIcon(yui.IconEdit(), "Rename", func() {
			a.renameTarget = idx
			a.renameValue.Set(doc.Name)
			a.renameOpen.Set(true)
		})
		m.ItemIcon(yui.IconCopy(), "Copy as cURL", func() {
			curl := BuildCURLCommand(doc, kvRowsToModel(a.envVars.Peek()))
			if cur := ui.Current(); cur != nil {
				cur.Clipboard().SetText(curl)
			}
			yui.ShowToast("Copied cURL", "Request copied as cURL command.", yui.ToneSuccess)
		})
		m.Separator()
		m.DangerItemIcon(yui.IconTrash(), "Delete", func() {
			cols := a.collections.Peek()
			if idx >= 0 && idx < len(cols) {
				removed := cols[idx]
				next := make([]RequestDoc, 0, len(cols)-1)
				next = append(next, cols[:idx]...)
				next = append(next, cols[idx+1:]...)
				a.collections.Set(next)
				if a.activeColID.Peek() == removed.ID {
					a.activeColID.Set("")
				}
				yui.ShowToastAction("Request Deleted", fmt.Sprintf("Removed %q.", removed.Name), yui.ToneDanger, "Undo", func() {
					curCols := a.collections.Peek()
					restored := make([]RequestDoc, 0, len(curCols)+1)
					if idx <= len(curCols) {
						restored = append(restored, curCols[:idx]...)
						restored = append(restored, removed)
						restored = append(restored, curCols[idx:]...)
					} else {
						restored = append(restored, curCols...)
						restored = append(restored, removed)
					}
					a.collections.Set(restored)
				})
			}
		})
	})
}

func (a *postmanApp) renderHistoryList() {
	filtered := ui.NewMemoFunc(func() []HistoryEntry {
		hist := a.history.Get()
		query := strings.ToLower(strings.TrimSpace(a.searchQuery.Get()))
		var out []HistoryEntry
		for _, h := range hist {
			if query == "" ||
				strings.Contains(strings.ToLower(h.Request.URL), query) ||
				strings.Contains(strings.ToLower(h.Request.Method()), query) {
				out = append(out, h)
			}
		}
		return out
	}, nil)

	ui.Show(func() bool { return len(a.history.Get()) == 0 }, func() {
		yui.EmptyState("No history yet", "Requests you send will be logged here for quick replay.").
			Compact().
			Fill()
	}, func() {
		ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
			emptyDesc := ui.NewMemo(func() string {
				return fmt.Sprintf("No history entries match %q.", a.searchQuery.Get())
			})
			yui.EmptyState("No matching history", emptyDesc).
				Compact().
				Fill()
		}, func() {
			yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.For(filtered, func(entry HistoryEntry) string {
						return entry.ID
					}, func(entry HistoryEntry) {
						a.renderHistoryRow(entry)
					})
				})
			})
		})
	})
}

func (a *postmanApp) renderHistoryRow(entry HistoryEntry) {
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)

	ui.ButtonBase().
		Key(entry.ID).
		Style(
			s.Width(s.Fill),
			s.Padding(8, 8),
			s.Cursor(s.CursorPointer),
			motion.ColorTransition(),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				bg := s.Transparent
				if pressed.Get() {
					bg = tok.BgPressed
				} else if hovered.Get() {
					bg = tok.BgHover
				}
				return s.Of(s.Radius(tok.Radius.Control), s.Background(bg))
			}),
		).
		OnHover(func(h bool) { hovered.Set(h) }).
		OnPress(func(p bool) { pressed.Set(p) }).
		OnClick(func() { a.loadRequest(entry.Request, false) }).
		Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.DynamicOn(func() s.Color { return a.methodColor(theme.Current(), entry.Request.MethodIdx) }, func(col s.Color) {
							yui.Badge(entry.Request.Method()).
								Size(yui.SizeSM).
								Mono().
								Color(col)
						})
						if entry.Error != "" {
							yui.Badge("ERR").Size(yui.SizeSM).Tone(yui.ToneDanger).Mono()
						} else if entry.StatusCode > 0 {
							yui.Badge(fmt.Sprintf("%d", entry.StatusCode)).
								Size(yui.SizeSM).
								Tone(a.statusTone(entry.StatusCode)).
								Mono()
						}
					})
					ui.Text(entry.Timestamp.Format("15:04:05")).
						Style(
							s.MaxLines(1),
							s.Font("monospace"),
							s.FontSize(10.5),
							s.TextColor(func() s.Color { return theme.Current().TextDisabled }),
						)
				})
				ui.Text(entry.Request.URL).
					Style(
						s.MaxLines(1),
						s.Font("monospace"),
						s.FontSize(11),
						s.Width(s.Fill),
						s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
					)
			})
		})
}
