package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/yui"
	"github.com/ScaredCube/Yurui/theme"
)

type postmanApp struct {
	win *mygo.Window

	// Theme & preferences
	modeTab         int // 0 = Dark, 1 = Light
	paletteIndex    int
	contrastTab     int
	themeSynced     bool
	lastDark        bool
	lastBgHex       string
	timeoutSec      float64
	followRedirects bool

	// Layout splitters
	sidebarWidth  float32
	reqPaneHeight float32

	// Sidebar state
	sidebarTab  int // 0 = Collections, 1 = History
	searchQuery string
	collections []RequestDoc
	history     []HistoryEntry
	activeColID string

	// Context menu & rename dialog for collections
	ctxMenuOpen   bool
	ctxTargetIdx  int
	renameOpen    bool
	renameTarget  int
	renameValue   string

	// Active request & response
	activeReq   RequestDoc
	reqTab      int // 0 = Params, 1 = Headers, 2 = Body, 3 = Auth
	respTab     int // 0 = Body, 1 = Headers, 2 = Details
	respPretty  bool
	hasResp     bool
	resp        ResponseData
	sending     bool
	cancelReq   context.CancelFunc
	reqSeq      uint64
	rowIDSeq    uint64

	// Tables
	respHeaderTable ui.ListState

	// Environment & dialogs
	envVars         []KeyValueRow
	envDialogOpen   bool
	saveDialogOpen  bool
	saveNameInput   string
	exportOpen      bool
	exportJSONText  string
	settingsOpen    bool
	clearHistOpen   bool
}

func newPostmanApp() *postmanApp {
	app := &postmanApp{
		sidebarWidth:    260,
		reqPaneHeight:   280,
		timeoutSec:      15,
		followRedirects: true,
		respPretty:      true,
	}
	app.activeReq = NewBlankRequest("draft", app.nextRowID)
	return app
}

func (a *postmanApp) nextRowID() uint64 {
	a.rowIDSeq++
	return a.rowIDSeq
}

func (a *postmanApp) nextDocID(prefix string) string {
	a.reqSeq++
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli(), a.reqSeq)
}

func (a *postmanApp) currentContrast() theme.ContrastLevel {
	switch a.contrastTab {
	case 1:
		return theme.ContrastMedium
	case 2:
		return theme.ContrastHigh
	default:
		return theme.ContrastStandard
	}
}

func (a *postmanApp) currentTokens() theme.Tokens {
	dark := a.modeTab == 0
	presets := theme.AllPresets()
	preset := theme.PresetLavender
	if a.paletteIndex >= 0 && a.paletteIndex < len(presets) {
		preset = presets[a.paletteIndex]
	}
	return theme.Build(preset, dark, a.currentContrast())
}

func (a *postmanApp) paletteOptions() []string {
	presets := theme.AllPresets()
	opts := make([]string, len(presets))
	for i, p := range presets {
		opts[i] = p.String()
	}
	return opts
}

func (a *postmanApp) syncWindowTheme(tok theme.Tokens) {
	if a.win == nil {
		return
	}
	if !a.themeSynced || a.lastDark != tok.IsDark {
		a.lastDark = tok.IsDark
		if tok.IsDark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
	}
	bgHex := fmt.Sprintf("#%02X%02X%02X", tok.BgCanvas.R, tok.BgCanvas.G, tok.BgCanvas.B)
	if !a.themeSynced || a.lastBgHex != bgHex {
		a.lastBgHex = bgHex
		_ = a.win.SetBackgroundColor(bgHex)
	}
	a.themeSynced = true
}

func (a *postmanApp) methodColor(tok theme.Tokens, methodIdx int) ui.Color {
	switch methodIdx {
	case 0: // GET
		return tok.Success
	case 1: // POST
		return tok.Warning
	case 2, 3: // PUT, PATCH
		return tok.Accent
	case 4: // DELETE
		return tok.Danger
	default:
		return tok.TextSecondary
	}
}

func (a *postmanApp) statusTone(code int) yui.Tone {
	switch {
	case code >= 200 && code < 300:
		return yui.ToneSuccess
	case code >= 300 && code < 400:
		return yui.ToneAccent
	case code >= 400 && code < 500:
		return yui.ToneWarning
	case code >= 500:
		return yui.ToneDanger
	default:
		return yui.ToneNeutral
	}
}

func (a *postmanApp) sendRequest(c *ui.Context) {
	if a.sending {
		return
	}
	if strings.TrimSpace(a.activeReq.URL) == "" {
		yui.ShowToast(c, "URL Required", "Enter a request URL before sending.", yui.ToneWarning)
		return
	}

	reqSnapshot := a.activeReq.Clone()
	envSnapshot := append([]KeyValueRow(nil), a.envVars...)
	opts := ExecuteOptions{
		TimeoutSec:      int(a.timeoutSec),
		FollowRedirects: a.followRedirects,
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.cancelReq = cancel
	a.sending = true

	win := a.win
	go func() {
		defer cancel()
		resp := ExecuteRequest(ctx, reqSnapshot, envSnapshot, opts)
		if win == nil {
			return
		}
		win.Update(func() {
			a.sending = false
			a.cancelReq = nil
			a.resp = resp
			a.hasResp = true
			a.respPretty = resp.IsJSON

			entry := HistoryEntry{
				ID:         a.nextDocID("hist"),
				Timestamp:  time.Now(),
				Request:    reqSnapshot,
				StatusCode: resp.StatusCode,
				Duration:   resp.Duration,
				Error:      resp.Error,
			}
			a.history = append([]HistoryEntry{entry}, a.history...)
			if len(a.history) > 50 {
				a.history = a.history[:50]
			}
		})
	}()
}

func (a *postmanApp) cancelCurrentRequest() {
	if a.sending && a.cancelReq != nil {
		a.cancelReq()
	}
}

func (a *postmanApp) openSaveDialog() {
	name := strings.TrimSpace(a.activeReq.Name)
	if name == "" || name == "Untitled Request" {
		if u := strings.TrimSpace(a.activeReq.URL); u != "" {
			name = u
		} else {
			name = "New Request"
		}
	}
	a.saveNameInput = name
	a.saveDialogOpen = true
}

func (a *postmanApp) saveActiveToCollections(c *ui.Context, name string) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		trimmed = "Untitled Request"
	}
	a.activeReq.Name = trimmed

	// Update existing item if activeColID matches; otherwise append a new entry.
	for i := range a.collections {
		if a.collections[i].ID == a.activeColID && a.activeColID != "" {
			a.collections[i] = a.activeReq.Clone()
			yui.ShowToast(c, "Request Updated", fmt.Sprintf("Saved changes to %q.", trimmed), yui.ToneSuccess)
			return
		}
	}

	doc := a.activeReq.Clone()
	doc.ID = a.nextDocID("req")
	a.activeReq.ID = doc.ID
	a.activeColID = doc.ID
	a.collections = append(a.collections, doc)
	yui.ShowToast(c, "Request Saved", fmt.Sprintf("Added %q to Collections.", trimmed), yui.ToneSuccess)
}

func (a *postmanApp) createNewRequest() {
	a.activeColID = ""
	a.activeReq = NewBlankRequest(a.nextDocID("draft"), a.nextRowID)
	a.hasResp = false
}

func (a *postmanApp) loadRequest(doc RequestDoc, fromCollection bool) {
	a.activeReq = doc.Clone()
	if fromCollection {
		a.activeColID = doc.ID
	} else {
		a.activeColID = ""
	}
}

func (a *postmanApp) openExportDialog(c *ui.Context) {
	activeCopy := a.activeReq.Clone()
	out, err := BuildExportJSON(&activeCopy, a.collections, a.envVars)
	if err != nil {
		yui.ShowToast(c, "Export Failed", err.Error(), yui.ToneDanger)
		return
	}
	a.exportJSONText = out
	a.exportOpen = true
}

func (a *postmanApp) view(c *ui.Context) {
	tok := a.currentTokens()
	theme.Apply(c, tok)
	a.syncWindowTheme(tok)

	root := ui.Column(c).Fill().Background(tok.BgCanvas)
	root.OnShortcut(ui.Ctrl, ui.KeyEnter, func() {
		a.sendRequest(c)
	})
	root.OnShortcut(ui.Ctrl, ui.KeyS, func() {
		a.openSaveDialog()
	})

	root.Children(func() {
		a.renderTitleBar(c, tok)

		yui.Split(c, &a.sidebarWidth, func() {
			a.renderSidebar(c, tok)
		}, func() {
			a.renderWorkbench(c, tok)
		}).Limits(210, 420).Reset(260).Fill()

		a.renderDialogs(c, tok)
		yui.ToastViewport(c)
	})
}

func (a *postmanApp) renderTitleBar(c *ui.Context, tok theme.Tokens) {
	subtitle := a.activeReq.Name
	if a.activeColID == "" && strings.TrimSpace(a.activeReq.URL) != "" {
		subtitle = a.activeReq.URL
	}

	yui.TitleBar(c, "Postman", subtitle, a.win).
		BorderBottom(true).
		Icon(func() {
			ui.Box(c).Size(18, 18).Radius(5).Background(tok.Accent).Center().Children(func() {
				ui.Text(c, "P").SingleLine().FontSize(11).FontWeight(700).TextColor(tok.AccentText)
			})
		}).
		Trailing(func() {
			enabledEnv := 0
			for _, v := range a.envVars {
				if v.Enabled && strings.TrimSpace(v.Key) != "" {
					enabledEnv++
				}
			}
			envLabel := "Env"
			if enabledEnv > 0 {
				envLabel = fmt.Sprintf("Env (%d)", enabledEnv)
			}
			if yui.GhostButton(c, envLabel).Size(yui.SizeSM).Clicked() {
				a.envDialogOpen = true
			}
			if yui.GhostButton(c, "Export JSON").Icon(yui.IconDownload()).Size(yui.SizeSM).Clicked() {
				a.openExportDialog(c)
			}
			modeBtn := yui.GhostButton(c, "Theme").Size(yui.SizeSM)
			if modeBtn.Clicked() {
				a.settingsOpen = !a.settingsOpen
			}
			yui.Popover(c, modeBtn.Element(), &a.settingsOpen, func(p *yui.PopoverScope) {
				p.Width(280).Frosted()
				ui.Text(c, "Appearance & Client").FontSize(tok.Type.Body).FontWeight(600).TextColor(tok.TextPrimary)
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Mode").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					yui.Tabs(c, &a.modeTab, "Dark", "Light").Size(yui.SizeSM)
				})
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Palette").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					yui.Dropdown(c, &a.paletteIndex, a.paletteOptions()).Size(yui.SizeSM).Width(150)
				})
				ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "Contrast").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
					yui.Tabs(c, &a.contrastTab, "Std", "Med", "High").Size(yui.SizeSM)
				})
				yui.Divider(c)
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, "Request Timeout").FontSize(tok.Type.Caption).TextColor(tok.TextSecondary)
						ui.Text(c, fmt.Sprintf("%.0fs", a.timeoutSec)).FontSize(tok.Type.Caption).TextColor(tok.TextPrimary)
					})
					yui.Slider(c, &a.timeoutSec, 3, 60).Step(1).Label("Request Timeout").FillWidth()
				})
				yui.Switch(c, &a.followRedirects).Size(yui.SizeSM).Label("Follow HTTP Redirects")
			})
		})
}

func (a *postmanApp) renderWorkbench(c *ui.Context, tok theme.Tokens) {
	ui.Column(c).Fill().Background(tok.BgCanvas).Children(func() {
		a.renderRequestBar(c, tok)
		yui.Divider(c)
		yui.SplitVertical(c, &a.reqPaneHeight, func() {
			a.renderRequestPane(c, tok)
		}, func() {
			a.renderResponsePane(c, tok)
		}).Limits(160, 560).Reset(280).Fill()
	})
}

func (a *postmanApp) renderDialogs(c *ui.Context, tok theme.Tokens) {
	// 1. Save Request Dialog
	yui.Dialog(c, &a.saveDialogOpen, func(d *yui.DialogScope) {
		d.Width(400)
		d.Header("Save Request", "Store this request in the workspace collection.")
		d.Body(func() {
			yui.Field(c, "Request Name", "", false, func() {
				in := yui.Input(c, &a.saveNameInput).
					Label("Request Name").
					Placeholder("e.g. Get User Profile").
					FillWidth()
				if in.Submitted() {
					a.saveActiveToCollections(c, a.saveNameInput)
					d.Close()
				}
			})
		})
		d.Footer(func() {
			if yui.Button(c, "Cancel").Clicked() {
				d.Close()
			}
			if yui.PrimaryButton(c, "Save").Clicked() {
				a.saveActiveToCollections(c, a.saveNameInput)
				d.Close()
			}
		})
	})

	// 2. Rename Request Dialog
	yui.Dialog(c, &a.renameOpen, func(d *yui.DialogScope) {
		d.Width(380)
		d.Header("Rename Request", "Update the display name in Collections.")
		d.Body(func() {
			yui.Field(c, "Name", "", false, func() {
				in := yui.Input(c, &a.renameValue).Label("Name").FillWidth()
				if in.Submitted() && a.renameTarget >= 0 && a.renameTarget < len(a.collections) {
					if trimmed := strings.TrimSpace(a.renameValue); trimmed != "" {
						a.collections[a.renameTarget].Name = trimmed
						if a.collections[a.renameTarget].ID == a.activeColID {
							a.activeReq.Name = trimmed
						}
					}
					d.Close()
				}
			})
		})
		d.Footer(func() {
			if yui.Button(c, "Cancel").Clicked() {
				d.Close()
			}
			if yui.PrimaryButton(c, "Rename").Clicked() {
				if a.renameTarget >= 0 && a.renameTarget < len(a.collections) {
					if trimmed := strings.TrimSpace(a.renameValue); trimmed != "" {
						a.collections[a.renameTarget].Name = trimmed
						if a.collections[a.renameTarget].ID == a.activeColID {
							a.activeReq.Name = trimmed
						}
					}
				}
				d.Close()
			}
		})
	})

	// 3. Environment Variables Dialog
	yui.Dialog(c, &a.envDialogOpen, func(d *yui.DialogScope) {
		d.Width(540)
		d.Header("Environment Variables", "Use {{variable}} syntax in URL, Params, Headers, Body, or Auth.")
		d.Body(func() {
			renderKeyValueEditor(c, &a.envVars, "Variable", "Value", "Add Variable", a.nextRowID)
		})
		d.Footer(func() {
			if yui.PrimaryButton(c, "Done").Clicked() {
				d.Close()
			}
		})
	})

	// 4. Export JSON Dialog
	yui.Dialog(c, &a.exportOpen, func(d *yui.DialogScope) {
		d.Width(620)
		d.Header("Export Workspace JSON", "Includes current draft, saved collections, and environment variables.")
		d.Body(func() {
			yui.CodeView(c, a.exportJSONText, yui.LangJSON).
				Title("postman-workspace.json").
				Height(320).
				FillWidth()
		})
		d.Footer(func() {
			if yui.Button(c, "Copy JSON").Clicked() {
				c.Services().WriteClipboard(a.exportJSONText)
				yui.ShowToast(c, "Copied", "Workspace JSON copied to clipboard.", yui.ToneSuccess)
			}
			if yui.PrimaryButton(c, "Close").Clicked() {
				d.Close()
			}
		})
	})

	// 5. Confirm Clear History Dialog
	yui.Dialog(c, &a.clearHistOpen, func(d *yui.DialogScope) {
		d.Width(380)
		d.Header("Clear Request History?", "All recorded request history entries in this session will be removed.")
		d.Footer(func() {
			if yui.Button(c, "Cancel").Clicked() {
				d.Close()
			}
			if yui.DangerButton(c, "Clear History").Clicked() {
				a.history = nil
				d.Close()
				yui.ShowToast(c, "History Cleared", "All history entries removed.", yui.ToneNeutral)
			}
		})
	})
}
