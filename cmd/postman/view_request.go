package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/yui"
	"github.com/ScaredCube/Yurui/theme"
)

func (a *postmanApp) renderRequestBar(c *ui.Context, tok theme.Tokens) {
	ui.Row(c).
		FillWidth().
		Background(tok.BgSurface).
		Padding(tok.Space.SM, tok.Space.MD).
		Gap(tok.Space.SM).
		AlignItems(ui.Center).
		Children(func() {
			yui.Dropdown(c, &a.activeReq.MethodIdx, HTTPMethods).
				Width(104).
				Mono().
				OptionColor(func(idx int) ui.Color {
					return a.methodColor(tok, idx)
				})

			urlInput := yui.Input(c, &a.activeReq.URL).
				Monospace().
				Label("Request URL").
				Placeholder("https://httpbin.org/get").
				Grow(1)
			if urlInput.Changed() {
				a.activeReq.Params = SyncParamsFromURL(a.activeReq.URL, a.activeReq.Params, a.nextRowID)
			}
			if urlInput.Submitted() {
				a.sendRequest(c)
			}

			if a.sending {
				if yui.DangerButton(c, "Cancel").Clicked() {
					a.cancelCurrentRequest()
				}
			} else {
				if yui.PrimaryButton(c, "Send").Icon(yui.IconSend()).Clicked() {
					a.sendRequest(c)
				}
			}

			if yui.Button(c, "Save").Icon(yui.IconSave()).Clicked() {
				a.openSaveDialog()
			}

			curlBtn := yui.IconButton(c, "Copy as cURL", yui.IconCopy()).
				Variant(yui.VariantSecondary)
			yui.Tooltip(c, curlBtn.Element(), "Copy as cURL")
			if curlBtn.Clicked() {
				curl := BuildCURLCommand(a.activeReq, a.envVars)
				c.Services().WriteClipboard(curl)
				yui.ShowToast(c, "Copied cURL", "cURL command copied to clipboard.", yui.ToneSuccess)
			}
		})
}

func (a *postmanApp) renderRequestPane(c *ui.Context, tok theme.Tokens) {
	paramsLabel := tabLabelWithCount("Params", enabledRowCount(a.activeReq.Params))
	headersLabel := tabLabelWithCount("Headers", enabledRowCount(a.activeReq.Headers))
	bodyLabel := "Body"
	if a.activeReq.BodyMode != BodyNone {
		bodyLabel = "Body •"
	}
	authLabel := "Auth"
	if a.activeReq.Auth.Mode != AuthNone {
		authLabel = "Auth •"
	}

	ui.Column(c).Fill().Background(tok.BgCanvas).Children(func() {
		ui.Row(c).
			FillWidth().
			Padding(tok.Space.SM, tok.Space.MD).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Children(func() {
				yui.Tabs(c, &a.reqTab, paramsLabel, headersLabel, bodyLabel, authLabel).Size(yui.SizeSM)
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Send").FontSize(tok.Type.Caption).TextColor(tok.TextDisabled)
					yui.Kbd(c, "Ctrl+Enter")
				})
			})

		yui.Divider(c)

		yui.TabPanels(c, a.reqTab, func(page int) {
			ui.Column(c).Fill().Padding(tok.Space.MD).Gap(tok.Space.SM).Children(func() {
				switch page {
				case 0:
					a.renderParamsTab(c)
				case 1:
					a.renderHeadersTab(c)
				case 2:
					a.renderBodyTab(c, tok)
				case 3:
					a.renderAuthTab(c, tok)
				}
			})
		}).Fill()
	})
}

func (a *postmanApp) renderParamsTab(c *ui.Context) {
	yui.Scroll(c).Fill().Children(func() {
		changed := renderKeyValueEditor(c, &a.activeReq.Params, "Param", "Value", "Add Param", a.nextRowID)
		if changed {
			a.activeReq.URL = SyncURLFromParams(a.activeReq.URL, a.activeReq.Params)
		}
	})
}

func (a *postmanApp) renderHeadersTab(c *ui.Context) {
	yui.Scroll(c).Fill().Children(func() {
		renderKeyValueEditor(c, &a.activeReq.Headers, "Header", "Value", "Add Header", a.nextRowID)
		ui.Row(c).FillWidth().PaddingTop(4).Justify(ui.End).Children(func() {
			if yui.GhostButton(c, "Reset Preset Headers").Size(yui.SizeSM).Clicked() {
				a.activeReq.Headers = DefaultPresetHeaders(a.nextRowID)
			}
		})
	})
}

func (a *postmanApp) renderBodyTab(c *ui.Context, tok theme.Tokens) {
	ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
		yui.RadioGroup(c, func() {
			yui.Radio(c, &a.activeReq.BodyMode, BodyNone).Size(yui.SizeSM).Label("None")
			yui.Radio(c, &a.activeReq.BodyMode, BodyJSON).Size(yui.SizeSM).Label("JSON")
			yui.Radio(c, &a.activeReq.BodyMode, BodyRaw).Size(yui.SizeSM).Label("Raw")
			yui.Radio(c, &a.activeReq.BodyMode, BodyForm).Size(yui.SizeSM).Label("Form URL-Encoded")
		}).Row().Label("Body Mode")

		if a.activeReq.BodyMode == BodyJSON {
			if yui.GhostButton(c, "Format JSON").Size(yui.SizeSM).Clicked() {
				if formatted, ok := FormatJSONPretty(a.activeReq.BodyText); ok {
					a.activeReq.BodyText = formatted
				} else {
					yui.ShowToast(c, "Invalid JSON", "Unable to format body as JSON.", yui.ToneWarning)
				}
			}
		}
	})

	switch a.activeReq.BodyMode {
	case BodyNone:
		yui.EmptyState(c, "No Request Body", "Select JSON, Raw, or Form URL-Encoded above to attach a payload.").
			Compact().
			Fill()
	case BodyJSON:
		yui.CodeEditor(c, &a.activeReq.BodyText, yui.LangJSON).
			Title("application/json").
			Placeholder("{\n  \"key\": \"value\"\n}").
			Fill()
	case BodyRaw:
		yui.CodeEditor(c, &a.activeReq.BodyText, yui.LangPlain).
			Title("text/plain").
			Placeholder("Enter raw request body...").
			Fill()
	case BodyForm:
		yui.Scroll(c).Fill().Children(func() {
			renderKeyValueEditor(c, &a.activeReq.FormRows, "Field", "Value", "Add Field", a.nextRowID)
		})
	}
}

func (a *postmanApp) renderAuthTab(c *ui.Context, tok theme.Tokens) {
	yui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().MaxWidth(480).Gap(tok.Space.MD).Children(func() {
			authIdx := int(a.activeReq.Auth.Mode)
			yui.Field(c, "Auth Type", "Automatically injects Authorization or API key credentials", false, func() {
				if yui.Dropdown(c, &authIdx, []string{"No Auth", "Bearer Token", "Basic Auth", "API Key"}).Width(220).Changed() {
					a.activeReq.Auth.Mode = AuthMode(authIdx)
				}
			})

			switch a.activeReq.Auth.Mode {
			case AuthNone:
				yui.Alert(c, "No Authentication", "This request will be sent without injected auth headers.").
					Tone(yui.ToneNeutral).
					FillWidth()
			case AuthBearer:
				yui.Field(c, "Token", "Sent as Authorization: Bearer <token>", false, func() {
					yui.Input(c, &a.activeReq.Auth.Token).
						Monospace().
						Placeholder("eyJhbGciOi... or {{token}}").
						Label("Bearer Token").
						FillWidth()
				})
			case AuthBasic:
				yui.Field(c, "Username", "", false, func() {
					yui.Input(c, &a.activeReq.Auth.Username).
						Placeholder("username").
						Label("Basic Username").
						FillWidth()
				})
				yui.Field(c, "Password", "", false, func() {
					yui.Input(c, &a.activeReq.Auth.Password).
						Password().
						Placeholder("password").
						Label("Basic Password").
						FillWidth()
				})
			case AuthAPIKey:
				yui.Field(c, "Key Name", "", false, func() {
					yui.Input(c, &a.activeReq.Auth.APIKey).
						Monospace().
						Placeholder("X-API-Key").
						Label("API Key Name").
						FillWidth()
				})
				yui.Field(c, "Value", "", false, func() {
					yui.Input(c, &a.activeReq.Auth.APIValue).
						Monospace().
						Placeholder("secret-key or {{apiKey}}").
						Label("API Key Value").
						FillWidth()
				})
				yui.Field(c, "Add To", "", false, func() {
					yui.Dropdown(c, &a.activeReq.Auth.AddTo, []string{"Header", "Query Params"}).Width(180)
				})
			}
		})
	})
}

func renderKeyValueEditor(
	c *ui.Context,
	rows *[]KeyValueRow,
	keyTitle, valTitle, addLabel string,
	nextID func() uint64,
) bool {
	if rows == nil {
		return false
	}
	changed := false
	deleteIdx := -1
	addClicked := false

	// Ensure every row has a stable non-zero key.
	for i := range *rows {
		if (*rows)[i].ID == 0 && nextID != nil {
			(*rows)[i].ID = nextID()
		}
	}

	cols := []yui.EditColumn{
		{Title: keyTitle, Grow: 1, MinWidth: 100},
		{Title: valTitle, Grow: 1.4, MinWidth: 120},
	}

	yui.EditTable(c, cols, len(*rows), func(row int) yui.EditRowMeta {
		return yui.EditRowMeta{
			Key:     (*rows)[row].ID,
			Enabled: &(*rows)[row].Enabled,
			OnDelete: func() {
				deleteIdx = row
			},
		}
	}, func(row, col int) {
		r := &(*rows)[row]
		switch col {
		case 0:
			in := yui.InlineInput(c, &r.Key).
				Monospace().
				Placeholder(keyTitle).
				Label(fmt.Sprintf("%s %d", keyTitle, row+1))
			if in.Changed() {
				changed = true
			}
		case 1:
			in := yui.InlineInput(c, &r.Value).
				Monospace().
				Placeholder(valTitle).
				Label(fmt.Sprintf("%s %d", valTitle, row+1))
			if in.Changed() {
				changed = true
			}
		}
	}).AddAction(addLabel, func() {
		addClicked = true
	})

	if deleteIdx >= 0 && deleteIdx < len(*rows) {
		*rows = append((*rows)[:deleteIdx], (*rows)[deleteIdx+1:]...)
		changed = true
	}
	if addClicked {
		id := uint64(0)
		if nextID != nil {
			id = nextID()
		}
		*rows = append(*rows, KeyValueRow{
			ID:      id,
			Enabled: true,
		})
		changed = true
	}
	return changed
}

func enabledRowCount(rows []KeyValueRow) int {
	n := 0
	for _, r := range rows {
		if r.Enabled && (strings.TrimSpace(r.Key) != "" || strings.TrimSpace(r.Value) != "") {
			n++
		}
	}
	return n
}

func tabLabelWithCount(base string, count int) string {
	if count <= 0 {
		return base
	}
	return fmt.Sprintf("%s (%d)", base, count)
}
