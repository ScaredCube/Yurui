package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

func (a *postmanApp) renderRequestBar() {
	ui.Row().
		Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				tok := theme.Current()
				return s.Of(
					s.Background(tok.BgSurface),
					s.Padding(tok.Space.SM, tok.Space.MD),
					s.Gap(tok.Space.SM),
				)
			}),
		).
		Children(func() {
			yui.Dropdown(a.activeMethodIdx, HTTPMethods).
				Width(104).
				Mono().
				OptionColor(func(idx int) s.Color {
					return a.methodColor(theme.Current(), idx)
				})

			yui.Input(a.activeURL).
				Monospace().
				Label("Request URL").
				Placeholder("https://httpbin.org/get").
				Grow(1).
				OnChange(func() {
					cur := kvRowsToModel(a.activeParams.Peek())
					synced := SyncParamsFromURL(a.activeURL.Peek(), cur, a.nextRowID)
					a.activeParams.Set(kvRowsFromModel(synced, a.nextRowID))
				}).
				OnSubmit(func() {
					a.sendRequest()
				})

			ui.Show(a.sending, func() {
				yui.DangerButton("Cancel").OnClick(func() {
					a.cancelCurrentRequest()
				})
			}, func() {
				yui.PrimaryButton("Send").Icon(yui.IconSend()).OnClick(func() {
					a.sendRequest()
				})
			})

			yui.Button("Save").Icon(yui.IconSave()).OnClick(func() {
				a.openSaveDialog()
			})

			curlBtn := yui.IconButton("Copy as cURL", yui.IconCopy()).
				Variant(yui.VariantSecondary).
				OnClick(func() {
					curl := BuildCURLCommand(a.snapshotActiveRequest(), kvRowsToModel(a.envVars.Peek()))
					if cur := ui.Current(); cur != nil {
						cur.Clipboard().SetText(curl)
					}
					yui.ShowToast("Copied cURL", "cURL command copied to clipboard.", yui.ToneSuccess)
				})
			yui.Tooltip(curlBtn.Element(), "Copy as cURL")
		})
}

type reqTabBadgeKey struct {
	params  int
	headers int
	hasBody bool
	hasAuth bool
}

func (a *postmanApp) renderRequestPane() {
	tabKey := ui.NewMemo(func() reqTabBadgeKey {
		return reqTabBadgeKey{
			params:  enabledKVRowCount(a.activeParams.Get()),
			headers: enabledKVRowCount(a.activeHeaders.Get()),
			hasBody: a.activeBodyMode.Get() != BodyNone,
			hasAuth: AuthMode(a.activeAuthMode.Get()) != AuthNone,
		}
	})

	ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(theme.Current().BgCanvas) }),
		).
		Children(func() {
			ui.Row().
				Style(
					s.Width(s.Fill),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						tok := theme.Current()
						return s.Padding(tok.Space.SM, tok.Space.MD)
					}),
				).
				Children(func() {
					ui.DynamicOn(tabKey.Get, func(k reqTabBadgeKey) {
						paramsLabel := tabLabelWithCount("Params", k.params)
						headersLabel := tabLabelWithCount("Headers", k.headers)
						bodyLabel := "Body"
						if k.hasBody {
							bodyLabel = "Body •"
						}
						authLabel := "Auth"
						if k.hasAuth {
							authLabel = "Auth •"
						}
						yui.Tabs(a.reqTab, paramsLabel, headersLabel, bodyLabel, authLabel).Size(yui.SizeSM)
					})
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text("Send").Style(
							s.FontSize(func() float32 { return theme.Current().Type.Caption }),
							s.TextColor(func() s.Color { return theme.Current().TextDisabled }),
						)
						yui.Kbd("Ctrl+Enter")
					})
				})

			yui.Divider()

			yui.TabPanels(a.reqTab, func(page int) {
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
						switch page {
						case 0:
							a.renderParamsTab()
						case 1:
							a.renderHeadersTab()
						case 2:
							a.renderBodyTab()
						case 3:
							a.renderAuthTab()
						}
					})
			}).Fill()
		})
}

func (a *postmanApp) syncURLFromActiveParams() {
	nextURL := SyncURLFromParams(a.activeURL.Peek(), kvRowsToModel(a.activeParams.Peek()))
	a.activeURL.Set(nextURL)
}

func (a *postmanApp) renderParamsTab() {
	yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		renderKeyValueEditor(a.activeParams, "Param", "Value", "Add Param", a.nextRowID, a.syncURLFromActiveParams)
	})
}

func (a *postmanApp) renderHeadersTab() {
	yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		renderKeyValueEditor(a.activeHeaders, "Header", "Value", "Add Header", a.nextRowID, nil)
		ui.Row().Style(s.Width(s.Fill), s.PaddingTop(4), s.Justify(s.End)).Children(func() {
			yui.GhostButton("Reset Preset Headers").Size(yui.SizeSM).OnClick(func() {
				a.activeHeaders.Set(kvRowsFromModel(DefaultPresetHeaders(a.nextRowID), a.nextRowID))
			})
		})
	})
}

func (a *postmanApp) renderBodyTab() {
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
		yui.RadioGroup(func() {
			yui.Radio(a.activeBodyMode, BodyNone, "None").Size(yui.SizeSM)
			yui.Radio(a.activeBodyMode, BodyJSON, "JSON").Size(yui.SizeSM)
			yui.Radio(a.activeBodyMode, BodyRaw, "Raw").Size(yui.SizeSM)
			yui.Radio(a.activeBodyMode, BodyForm, "Form URL-Encoded").Size(yui.SizeSM)
		}).Row().Label("Body Mode")

		ui.Show(func() bool { return a.activeBodyMode.Get() == BodyJSON }, func() {
			yui.GhostButton("Format JSON").Size(yui.SizeSM).OnClick(func() {
				if formatted, ok := FormatJSONPretty(a.activeBodyText.Peek()); ok {
					a.activeBodyText.Set(formatted)
				} else {
					yui.ShowToast("Invalid JSON", "Unable to format body as JSON.", yui.ToneWarning)
				}
			})
		})
	})

	ui.DynamicOn(a.activeBodyMode.Get, func(mode BodyMode) {
		switch mode {
		case BodyNone:
			yui.EmptyState("No Request Body", "Select JSON, Raw, or Form URL-Encoded above to attach a payload.").
				Compact().
				Fill()
		case BodyJSON:
			yui.CodeEditor(a.activeBodyText, yui.LangJSON).
				Title("application/json").
				Placeholder("{\n  \"key\": \"value\"\n}").
				Fill()
		case BodyRaw:
			yui.CodeEditor(a.activeBodyText, yui.LangPlain).
				Title("text/plain").
				Placeholder("Enter raw request body...").
				Fill()
		case BodyForm:
			yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				renderKeyValueEditor(a.activeFormRows, "Field", "Value", "Add Field", a.nextRowID, nil)
			})
		}
	})
}

func (a *postmanApp) renderAuthTab() {
	yui.Scroll().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().
			Style(
				s.Width(s.Fill),
				s.MaxWidth(480),
				s.Dynamic(func() s.Attr { return s.Gap(theme.Current().Space.MD) }),
			).
			Children(func() {
				yui.Field("Auth Type", "Automatically injects Authorization or API key credentials", false, func() {
					yui.Dropdown(a.activeAuthMode, []string{"No Auth", "Bearer Token", "Basic Auth", "API Key"}).Width(220)
				})

				ui.DynamicOn(func() AuthMode { return AuthMode(a.activeAuthMode.Get()) }, func(mode AuthMode) {
					switch mode {
					case AuthNone:
						yui.Alert("No Authentication", "This request will be sent without injected auth headers.").
							Tone(yui.ToneNeutral).
							FillWidth()
					case AuthBearer:
						yui.Field("Token", "Sent as Authorization: Bearer <token>", false, func() {
							yui.Input(a.activeAuthToken).
								Monospace().
								Placeholder("eyJhbGciOi... or {{token}}").
								Label("Bearer Token").
								FillWidth()
						})
					case AuthBasic:
						yui.Field("Username", "", false, func() {
							yui.Input(a.activeAuthUser).
								Placeholder("username").
								Label("Basic Username").
								FillWidth()
						})
						yui.Field("Password", "", false, func() {
							yui.Input(a.activeAuthPass).
								Password().
								Placeholder("password").
								Label("Basic Password").
								FillWidth()
						})
					case AuthAPIKey:
						yui.Field("Key Name", "", false, func() {
							yui.Input(a.activeAuthKey).
								Monospace().
								Placeholder("X-API-Key").
								Label("API Key Name").
								FillWidth()
						})
						yui.Field("Value", "", false, func() {
							yui.Input(a.activeAuthVal).
								Monospace().
								Placeholder("secret-key or {{apiKey}}").
								Label("API Key Value").
								FillWidth()
						})
						yui.Field("Add To", "", false, func() {
							yui.Dropdown(a.activeAuthAddTo, []string{"Header", "Query Params"}).Width(180)
						})
					}
				})
			})
	})
}

func renderKeyValueEditor(
	rows *ui.Signal[[]kvRowState],
	keyTitle, valTitle, addLabel string,
	nextID func() uint64,
	onMutate func(),
) *yui.EditTableEl {
	if rows == nil {
		return nil
	}

	cols := []yui.EditColumn{
		{Title: keyTitle, Grow: 1, MinWidth: 100},
		{Title: valTitle, Grow: 1.4, MinWidth: 120},
	}

	return yui.EditTable(rows, func(r kvRowState) uint64 { return r.id }, cols, func(r kvRowState) yui.EditRowMeta {
		if onMutate != nil {
			ui.Watch(r.enabled.Get, func(_, _ bool) {
				onMutate()
			})
		}
		return yui.EditRowMeta{
			Key:     r.id,
			Enabled: r.enabled,
			OnDelete: func() {
				cur := rows.Peek()
				next := make([]kvRowState, 0, len(cur))
				for _, item := range cur {
					if item.id != r.id {
						next = append(next, item)
					}
				}
				rows.Set(next)
				if onMutate != nil {
					onMutate()
				}
			},
		}
	}, func(r kvRowState, col int) {
		switch col {
		case 0:
			in := yui.InlineInput(r.key).
				Monospace().
				Placeholder(keyTitle).
				Label(keyTitle)
			if onMutate != nil {
				in.OnChange(onMutate)
			}
		case 1:
			in := yui.InlineInput(r.value).
				Monospace().
				Placeholder(valTitle).
				Label(valTitle)
			if onMutate != nil {
				in.OnChange(onMutate)
			}
		}
	}).AddAction(addLabel, func() {
		id := uint64(0)
		if nextID != nil {
			id = nextID()
		}
		cur := rows.Peek()
		next := make([]kvRowState, 0, len(cur)+1)
		next = append(next, cur...)
		next = append(next, kvRowState{
			id:      id,
			enabled: ui.NewSignal(true),
			key:     ui.NewSignal(""),
			value:   ui.NewSignal(""),
		})
		rows.Set(next)
		if onMutate != nil {
			onMutate()
		}
	})
}

func enabledKVRowCount(rows []kvRowState) int {
	n := 0
	for _, r := range rows {
		if r.enabled.Get() && (strings.TrimSpace(r.key.Get()) != "" || strings.TrimSpace(r.value.Get()) != "") {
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
