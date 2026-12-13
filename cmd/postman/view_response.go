package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type respStatusKey struct {
	version uint64
	hasResp bool
	sending bool
}

func (a *postmanApp) renderResponsePane() {
	ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(theme.Current().BgCanvas) }),
		).
		Children(func() {
			a.renderResponseHeaderBar()
			yui.Divider()

			ui.Column().
				Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Of(s.Padding(tok.Space.MD), s.Gap(tok.Space.SM))
					}),
				).
				Children(func() {
					ui.DynamicOn(func() respStatusKey {
						return respStatusKey{
							version: a.respVersion.Get(),
							hasResp: a.hasResp.Get(),
							sending: a.sending.Get(),
						}
					}, func(k respStatusKey) {
						if k.sending {
							ui.Column().
								Style(
									s.Width(s.Fill),
									s.Height(s.Fill),
									s.Justify(s.Center),
									s.Align(s.Center),
									s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
								).
								Children(func() {
									yui.Spinner().Size(yui.SizeLG).Label("Sending request")
									ui.Text("Sending HTTP request...").
										Style(
											s.FontWeight(s.Medium),
											s.FontSize(func() float32 { return theme.Current().Type.Body }),
											s.TextColor(func() s.Color { return theme.Current().TextPrimary }),
										)
									yui.Progress(-1.0).Tone(yui.ToneAccent).Width(220).Size(yui.SizeSM).Label("Request in progress")
									yui.Button("Cancel Request").Size(yui.SizeSM).OnClick(func() {
										a.cancelCurrentRequest()
									})
								})
							return
						}

						if !k.hasResp {
							yui.EmptyState("Ready to send", "Enter a URL above and click Send or press Ctrl+Enter.").
								Fill()
							return
						}

						resp := a.resp.Peek()
						if resp.Error != "" {
							title := "Request Failed"
							tone := yui.ToneDanger
							if resp.Cancelled {
								title = "Request Cancelled"
								tone = yui.ToneWarning
							}
							yui.Alert(title, resp.Error).Tone(tone).FillWidth()
							ui.Show(func() bool { return a.respTab.Get() == 2 }, func() {
								a.renderResponseDetails(resp)
							})
							return
						}

						yui.TabPanels(a.respTab, func(page int) {
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
								switch page {
								case 0:
									a.renderResponseBody(resp)
								case 1:
									a.renderResponseHeaders(resp)
								default:
									a.renderResponseDetails(resp)
								}
							})
						}).Fill()
					})
				})
		})
}

func (a *postmanApp) renderResponseHeaderBar() {
	headersCountKey := ui.NewMemo(func() int {
		if !a.hasResp.Get() {
			return 0
		}
		return len(a.resp.Get().Headers)
	})

	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(
					s.Padding(tok.Space.SM, tok.Space.MD),
					s.Gap(tok.Space.MD),
				)
			}),
		).
		Children(func() {
			ui.DynamicOn(headersCountKey.Get, func(n int) {
				headersLabel := "Headers"
				if n > 0 {
					headersLabel = fmt.Sprintf("Headers (%d)", n)
				}
				yui.Tabs(a.respTab, "Body", headersLabel, "Details").Size(yui.SizeSM)
			})

			ui.DynamicOn(func() respStatusKey {
				return respStatusKey{
					version: a.respVersion.Get(),
					hasResp: a.hasResp.Get(),
					sending: a.sending.Get(),
				}
			}, func(k respStatusKey) {
				if !k.hasResp || k.sending {
					return
				}
				resp := a.resp.Peek()
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					if resp.Error != "" {
						if resp.Cancelled {
							yui.Badge("CANCELLED").Size(yui.SizeSM).Tone(yui.ToneWarning).Mono()
						} else {
							yui.Badge("ERROR").Size(yui.SizeSM).Tone(yui.ToneDanger).Mono()
						}
					} else if resp.StatusCode > 0 {
						statusLabel := resp.StatusText
						if statusLabel == "" {
							statusLabel = fmt.Sprintf("%d", resp.StatusCode)
						}
						yui.Badge(statusLabel).Size(yui.SizeSM).Tone(a.statusTone(resp.StatusCode)).Mono()
					}

					if resp.Duration > 0 {
						ms := float64(resp.Duration) / float64(time.Millisecond)
						yui.Badge(fmt.Sprintf("%.0f ms", ms)).Size(yui.SizeSM).Tone(yui.ToneNeutral).Mono()
					}
					if resp.SizeBytes > 0 {
						yui.Badge(FormatByteSize(resp.SizeBytes)).Size(yui.SizeSM).Tone(yui.ToneNeutral).Mono()
					}
					if resp.IsJSON {
						ui.Show(func() bool { return a.respTab.Get() == 0 }, func() {
							lbl := ui.NewMemo(func() string {
								if a.respPretty.Get() {
									return "Pretty"
								}
								return "Raw"
							})
							yui.GhostButton(lbl).Size(yui.SizeSM).OnClick(func() {
								a.respPretty.Set(!a.respPretty.Peek())
							})
						})
					}
				})
			})
		})
}

func (a *postmanApp) renderResponseBody(resp ResponseData) {
	bodyText := ui.NewMemo(func() string {
		if resp.IsJSON && a.respPretty.Get() {
			return resp.PrettyBody
		}
		return resp.RawBody
	})
	lang := yui.LangPlain
	if resp.IsJSON {
		lang = yui.LangJSON
	}

	ui.Show(func() bool { return bodyText.Get() == "" }, func() {
		yui.EmptyState("Empty Response Body", "The server returned 0 bytes in the response body.").
			Compact().
			Fill()
	}, func() {
		title := resp.ContentType
		if title == "" {
			title = "Response Body"
		}
		yui.CodeView(bodyText, lang).
			Title(title).
			Fill()
	})
}

func (a *postmanApp) renderResponseHeaders(resp ResponseData) {
	if len(resp.Headers) == 0 {
		yui.EmptyState("No Response Headers", "The server returned no headers.").Compact().Fill()
		return
	}

	cols := []ui.TableColumn{
		{Title: "Header", Width: 240, MinWidth: 120},
		{Title: "Value", MinWidth: 160},
	}

	yui.Table(resp.Headers, func(h HeaderEntry) string { return h.Key }, cols, func(h HeaderEntry, col int) {
		switch col {
		case 0:
			ui.Text(h.Key).Style(
				s.MaxLines(1),
				s.Font("monospace"),
				s.FontSize(func() float32 { return theme.Current().Type.Caption }),
				s.TextColor(func() s.Color { return theme.Current().TextPrimary }),
			)
		case 1:
			ui.Text(h.Value).Style(
				s.MaxLines(1),
				s.Font("monospace"),
				s.FontSize(func() float32 { return theme.Current().Type.Caption }),
				s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
			)
		}
	}).
		Select(a.selectedRespHeader).
		RowMenu(func(m *yui.MenuScope, h HeaderEntry) {
			m.Item("Copy Header Name", func() {
				if cur := ui.Current(); cur != nil {
					cur.Clipboard().SetText(h.Key)
				}
				yui.ShowToast("Copied", h.Key, yui.ToneSuccess)
			})
			m.Item("Copy Header Value", func() {
				if cur := ui.Current(); cur != nil {
					cur.Clipboard().SetText(h.Value)
				}
				yui.ShowToast("Copied Value", h.Key, yui.ToneSuccess)
			})
			m.Separator()
			m.Item("Copy Name: Value", func() {
				if cur := ui.Current(); cur != nil {
					cur.Clipboard().SetText(fmt.Sprintf("%s: %s", h.Key, h.Value))
				}
				yui.ShowToast("Copied Header", h.Key, yui.ToneSuccess)
			})
		}).Fill()
}

func (a *postmanApp) renderResponseDetails(resp ResponseData) {
	yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().
			Style(
				s.Width(s.Fill),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
			).
			Children(func() {
				yui.Card().FillWidth().Children(func() {
					yui.CardHeader("Request Summary", "Resolved target URL and metadata")
					detailRow("Method", resp.SentMethod)
					detailRow("Final URL", resp.FinalURL)
					detailRow("Duration", resp.Duration.Round(time.Millisecond).String())
					detailRow("Response Size", FormatByteSize(resp.SizeBytes))
					if !resp.ReceivedAt.IsZero() {
						detailRow("Timestamp", resp.ReceivedAt.Format("2006-01-02 15:04:05"))
					}
				})

				if len(resp.SentHeaders) > 0 {
					yui.Card().FillWidth().Children(func() {
						yui.CardHeader("Sent Headers", "Headers transmitted after variable & auth resolution")
						for _, h := range resp.SentHeaders {
							detailRow(h.Key, h.Value)
						}
					})
				}
			})
	})
}

func detailRow(label, value string) {
	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Align(s.Start),
			s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
		).
		Children(func() {
			ui.Text(label).Style(
				s.Width(140),
				s.Shrink(0),
				s.Font("monospace"),
				s.FontWeight(s.Semibold),
				s.FontSize(func() float32 { return theme.Current().Type.Caption }),
				s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
			)
			ui.Text(value).Style(
				s.Grow(1),
				s.Font("monospace"),
				s.FontSize(func() float32 { return theme.Current().Type.Caption }),
				s.TextColor(func() s.Color { return theme.Current().TextPrimary }),
			)
		})
}
