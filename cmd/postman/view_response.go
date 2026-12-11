package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/yui"
	"github.com/ScaredCube/Yurui/theme"
)

func (a *postmanApp) renderResponsePane(c *ui.Context, tok theme.Tokens) {
	ui.Column(c).Fill().Background(tok.BgCanvas).Children(func() {
		a.renderResponseHeaderBar(c, tok)
		yui.Divider(c)

		ui.Column(c).Fill().Padding(tok.Space.MD).Gap(tok.Space.SM).Children(func() {
			if a.sending {
				ui.Column(c).Fill().Center().Gap(tok.Space.MD).Children(func() {
					yui.Spinner(c).Size(yui.SizeLG).Label("Sending request")
					ui.Text(c, "Sending HTTP request...").
						FontSize(tok.Type.Body).
						FontWeight(500).
						TextColor(tok.TextPrimary)
					yui.Progress(c, -1).Tone(yui.ToneAccent).Width(220).Size(yui.SizeSM).Label("Request in progress")
					if yui.Button(c, "Cancel Request").Size(yui.SizeSM).Clicked() {
						a.cancelCurrentRequest()
					}
				})
				return
			}

			if !a.hasResp {
				yui.EmptyState(c, "Ready to send", "Enter a URL above and click Send or press Ctrl+Enter.").
					Fill()
				return
			}

			if a.resp.Error != "" {
				title := "Request Failed"
				tone := yui.ToneDanger
				if a.resp.Cancelled {
					title = "Request Cancelled"
					tone = yui.ToneWarning
				}
				yui.Alert(c, title, a.resp.Error).Tone(tone).FillWidth()
				if a.respTab == 2 {
					a.renderResponseDetails(c, tok)
				}
				return
			}

			yui.TabPanels(c, a.respTab, func(page int) {
				ui.Column(c).Fill().Children(func() {
					switch page {
					case 0:
						a.renderResponseBody(c)
					case 1:
						a.renderResponseHeaders(c, tok)
					default:
						a.renderResponseDetails(c, tok)
					}
				})
			}).Fill()
		})
	})
}

func (a *postmanApp) renderResponseHeaderBar(c *ui.Context, tok theme.Tokens) {
	headersLabel := "Headers"
	if a.hasResp && len(a.resp.Headers) > 0 {
		headersLabel = fmt.Sprintf("Headers (%d)", len(a.resp.Headers))
	}

	ui.Row(c).
		FillWidth().
		Padding(tok.Space.SM, tok.Space.MD).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Gap(tok.Space.MD).
		Children(func() {
			yui.Tabs(c, &a.respTab, "Body", headersLabel, "Details").Size(yui.SizeSM)

			if a.hasResp && !a.sending {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if a.resp.Error != "" {
						if a.resp.Cancelled {
							yui.Badge(c, "CANCELLED").Size(yui.SizeSM).Tone(yui.ToneWarning).Mono()
						} else {
							yui.Badge(c, "ERROR").Size(yui.SizeSM).Tone(yui.ToneDanger).Mono()
						}
					} else if a.resp.StatusCode > 0 {
						statusLabel := a.resp.StatusText
						if statusLabel == "" {
							statusLabel = fmt.Sprintf("%d", a.resp.StatusCode)
						}
						yui.Badge(c, statusLabel).Size(yui.SizeSM).Tone(a.statusTone(a.resp.StatusCode)).Mono()
					}

					if a.resp.Duration > 0 {
						ms := float64(a.resp.Duration) / float64(time.Millisecond)
						yui.Badge(c, fmt.Sprintf("%.0f ms", ms)).Size(yui.SizeSM).Tone(yui.ToneNeutral).Mono()
					}
					if a.resp.SizeBytes > 0 {
						yui.Badge(c, FormatByteSize(a.resp.SizeBytes)).Size(yui.SizeSM).Tone(yui.ToneNeutral).Mono()
					}
					if a.respTab == 0 && a.resp.IsJSON {
						lbl := "Pretty"
						if !a.respPretty {
							lbl = "Raw"
						}
						if yui.GhostButton(c, lbl).Size(yui.SizeSM).Clicked() {
							a.respPretty = !a.respPretty
						}
					}
				})
			}
		})
}

func (a *postmanApp) renderResponseBody(c *ui.Context) {
	body := a.resp.RawBody
	lang := yui.LangPlain
	if a.resp.IsJSON && a.respPretty {
		body = a.resp.PrettyBody
		lang = yui.LangJSON
	} else if a.resp.IsJSON {
		lang = yui.LangJSON
	}

	if body == "" {
		yui.EmptyState(c, "Empty Response Body", "The server returned 0 bytes in the response body.").
			Compact().
			Fill()
		return
	}

	title := a.resp.ContentType
	if title == "" {
		title = "Response Body"
	}
	yui.CodeView(c, body, lang).
		Title(title).
		Fill()
}

func (a *postmanApp) renderResponseHeaders(c *ui.Context, tok theme.Tokens) {
	if len(a.resp.Headers) == 0 {
		yui.EmptyState(c, "No Response Headers", "The server returned no headers.").Compact().Fill()
		return
	}

	cols := []ui.TableColumn{
		{Title: "Header", Width: 240, MinWidth: 120},
		{Title: "Value", MinWidth: 160},
	}

	yui.Table(c, &a.respHeaderTable, cols, len(a.resp.Headers), func(row, col int) {
		h := a.resp.Headers[row]
		switch col {
		case 0:
			ui.Text(c, h.Key).SingleLine().Font("monospace").FontSize(tok.Type.Caption).TextColor(tok.TextPrimary)
		case 1:
			ui.Text(c, h.Value).SingleLine().Font("monospace").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
		}
	}).RowMenu(func(m *yui.MenuScope, row int) {
		if row < 0 || row >= len(a.resp.Headers) {
			return
		}
		h := a.resp.Headers[row]
		m.Item("Copy Header Name", func() {
			c.WriteClipboard(h.Key)
			yui.ShowToast(c, "Copied", h.Key, yui.ToneSuccess)
		})
		m.Item("Copy Header Value", func() {
			c.WriteClipboard(h.Value)
			yui.ShowToast(c, "Copied Value", h.Key, yui.ToneSuccess)
		})
		m.Separator()
		m.Item("Copy Name: Value", func() {
			c.WriteClipboard(fmt.Sprintf("%s: %s", h.Key, h.Value))
			yui.ShowToast(c, "Copied Header", h.Key, yui.ToneSuccess)
		})
	}).Fill()
}

func (a *postmanApp) renderResponseDetails(c *ui.Context, tok theme.Tokens) {
	yui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Gap(tok.Space.MD).Children(func() {
			yui.Card(c).FillWidth().Children(func() {
				yui.CardHeader(c, "Request Summary", "Resolved target URL and metadata")
				detailRow(c, tok, "Method", a.resp.SentMethod)
				detailRow(c, tok, "Final URL", a.resp.FinalURL)
				detailRow(c, tok, "Duration", a.resp.Duration.Round(time.Millisecond).String())
				detailRow(c, tok, "Response Size", FormatByteSize(a.resp.SizeBytes))
				if !a.resp.ReceivedAt.IsZero() {
					detailRow(c, tok, "Timestamp", a.resp.ReceivedAt.Format("2006-01-02 15:04:05"))
				}
			})

			if len(a.resp.SentHeaders) > 0 {
				yui.Card(c).FillWidth().Children(func() {
					yui.CardHeader(c, "Sent Headers", "Headers transmitted after variable & auth resolution")
					for _, h := range a.resp.SentHeaders {
						detailRow(c, tok, h.Key, h.Value)
					}
				})
			}
		})
	})
}

func detailRow(c *ui.Context, tok theme.Tokens, label, value string) {
	ui.Row(c).FillWidth().Gap(tok.Space.MD).AlignItems(ui.Start).Children(func() {
		ui.Text(c, label).
			Width(140).
			Shrink(0).
			Font("monospace").
			FontSize(tok.Type.Caption).
			FontWeight(600).
			TextColor(tok.TextSecondary)
		ui.Text(c, value).
			Grow(1).
			Font("monospace").
			FontSize(tok.Type.Caption).
			TextColor(tok.TextPrimary)
	})
}
