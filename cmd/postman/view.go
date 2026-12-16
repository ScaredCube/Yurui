package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ScaredCube/Yurui/theme"
	"github.com/ScaredCube/Yurui/yui"
)

type kvRowState struct {
	id      uint64
	enabled *ui.Signal[bool]
	key     *ui.Signal[string]
	value   *ui.Signal[string]
}

func kvRowFromModel(r KeyValueRow, nextID func() uint64) kvRowState {
	id := r.ID
	if id == 0 && nextID != nil {
		id = nextID()
	}
	return kvRowState{
		id:      id,
		enabled: ui.NewSignal(r.Enabled),
		key:     ui.NewSignal(r.Key),
		value:   ui.NewSignal(r.Value),
	}
}

func kvRowsFromModel(rows []KeyValueRow, nextID func() uint64) []kvRowState {
	out := make([]kvRowState, len(rows))
	for i, r := range rows {
		out[i] = kvRowFromModel(r, nextID)
	}
	return out
}

func kvRowsToModel(rows []kvRowState) []KeyValueRow {
	out := make([]KeyValueRow, len(rows))
	for i, r := range rows {
		out[i] = KeyValueRow{
			ID:      r.id,
			Enabled: r.enabled.Peek(),
			Key:     r.key.Peek(),
			Value:   r.value.Peek(),
		}
	}
	return out
}

type windowRef struct {
	win *mygo.Window
}

func (w *windowRef) Minimize() {
	if w != nil && w.win != nil {
		w.win.Minimize()
	}
}

func (w *windowRef) ToggleMaximize() {
	if w != nil && w.win != nil {
		w.win.ToggleMaximize()
	}
}

func (w *windowRef) IsMaximized() bool {
	if w != nil && w.win != nil {
		return w.win.IsMaximized()
	}
	return false
}

func (w *windowRef) Close() {
	if w != nil && w.win != nil {
		w.win.Close()
	}
}

type postmanApp struct {
	win       *mygo.Window
	winRef    *windowRef
	maximized *ui.Signal[bool]

	// Theme & preferences
	modeTab         *ui.Signal[int] // 0 = Dark, 1 = Light
	paletteIndex    *ui.Signal[int]
	contrastTab     *ui.Signal[int]
	themeSynced     bool
	lastDark        bool
	lastBgHex       string
	timeoutSec      *ui.Signal[float64]
	followRedirects *ui.Signal[bool]

	// Layout splitters
	sidebarWidth     *ui.Signal[float32]
	sidebarCollapsed *ui.Signal[bool]
	reqPaneHeight    *ui.Signal[float32]

	// Sidebar state
	sidebarTab  *ui.Signal[int] // 0 = Collections, 1 = History
	searchQuery *ui.Signal[string]
	collections *ui.Signal[[]RequestDoc]
	history     *ui.Signal[[]HistoryEntry]
	activeColID *ui.Signal[string]

	// Rename dialog state for collections
	renameOpen   *ui.Signal[bool]
	renameTarget int
	renameValue  *ui.Signal[string]

	// Active request signals
	activeReqID     string
	activeReqName   *ui.Signal[string]
	activeMethodIdx *ui.Signal[int]
	activeURL       *ui.Signal[string]
	activeParams    *ui.Signal[[]kvRowState]
	activeHeaders   *ui.Signal[[]kvRowState]
	activeBodyMode  *ui.Signal[BodyMode]
	activeBodyText  *ui.Signal[string]
	activeFormRows  *ui.Signal[[]kvRowState]
	activeAuthMode  *ui.Signal[int]
	activeAuthToken *ui.Signal[string]
	activeAuthUser  *ui.Signal[string]
	activeAuthPass  *ui.Signal[string]
	activeAuthKey   *ui.Signal[string]
	activeAuthVal   *ui.Signal[string]
	activeAuthAddTo *ui.Signal[int]

	// Request/response tabs & status
	reqTab      *ui.Signal[int] // 0 = Params, 1 = Headers, 2 = Body, 3 = Auth
	respTab     *ui.Signal[int] // 0 = Body, 1 = Headers, 2 = Details
	respPretty  *ui.Signal[bool]
	hasResp     *ui.Signal[bool]
	resp        *ui.Signal[ResponseData]
	respVersion *ui.Signal[uint64]
	sending     *ui.Signal[bool]
	cancelReq   context.CancelFunc
	reqSeq      uint64
	rowIDSeq    uint64

	// Tables
	selectedRespHeader *ui.Signal[string]

	// Environment & dialogs
	envVars        *ui.Signal[[]kvRowState]
	envDialogOpen  *ui.Signal[bool]
	saveDialogOpen *ui.Signal[bool]
	saveNameInput  *ui.Signal[string]
	exportOpen     *ui.Signal[bool]
	exportJSONText *ui.Signal[string]
	settingsOpen   *ui.Signal[bool]
	clearHistOpen  *ui.Signal[bool]
}

func newPostmanApp() *postmanApp {
	app := &postmanApp{
		maximized:          ui.NewSignal(false),
		modeTab:            ui.NewSignal(0),
		paletteIndex:       ui.NewSignal(0),
		contrastTab:        ui.NewSignal(0),
		timeoutSec:         ui.NewSignal(15.0),
		followRedirects:    ui.NewSignal(true),
		sidebarWidth:       ui.NewSignal[float32](260),
		sidebarCollapsed:   ui.NewSignal(false),
		reqPaneHeight:      ui.NewSignal[float32](280),
		sidebarTab:         ui.NewSignal(0),
		searchQuery:        ui.NewSignal(""),
		collections:        ui.NewSignalFunc([]RequestDoc(nil), nil),
		history:            ui.NewSignalFunc([]HistoryEntry(nil), nil),
		activeColID:        ui.NewSignal(""),
		renameOpen:         ui.NewSignal(false),
		renameValue:        ui.NewSignal(""),
		activeReqName:      ui.NewSignal(""),
		activeMethodIdx:    ui.NewSignal(0),
		activeURL:          ui.NewSignal(""),
		activeParams:       ui.NewSignalFunc([]kvRowState(nil), nil),
		activeHeaders:      ui.NewSignalFunc([]kvRowState(nil), nil),
		activeBodyMode:     ui.NewSignal(BodyNone),
		activeBodyText:     ui.NewSignal(""),
		activeFormRows:     ui.NewSignalFunc([]kvRowState(nil), nil),
		activeAuthMode:     ui.NewSignal(int(AuthNone)),
		activeAuthToken:    ui.NewSignal(""),
		activeAuthUser:     ui.NewSignal(""),
		activeAuthPass:     ui.NewSignal(""),
		activeAuthKey:      ui.NewSignal(""),
		activeAuthVal:      ui.NewSignal(""),
		activeAuthAddTo:    ui.NewSignal(0),
		reqTab:             ui.NewSignal(0),
		respTab:            ui.NewSignal(0),
		respPretty:         ui.NewSignal(true),
		hasResp:            ui.NewSignal(false),
		resp:               ui.NewSignalFunc(ResponseData{}, nil),
		respVersion:        ui.NewSignal[uint64](0),
		sending:            ui.NewSignal(false),
		selectedRespHeader: ui.NewSignal(""),
		envVars:            ui.NewSignalFunc([]kvRowState(nil), nil),
		envDialogOpen:      ui.NewSignal(false),
		saveDialogOpen:     ui.NewSignal(false),
		saveNameInput:      ui.NewSignal(""),
		exportOpen:         ui.NewSignal(false),
		exportJSONText:     ui.NewSignal(""),
		settingsOpen:       ui.NewSignal(false),
		clearHistOpen:      ui.NewSignal(false),
	}
	blank := NewBlankRequest("draft", app.nextRowID)
	app.loadRequest(blank, false)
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

func (a *postmanApp) snapshotActiveRequest() RequestDoc {
	return RequestDoc{
		ID:        a.activeReqID,
		Name:      a.activeReqName.Peek(),
		MethodIdx: a.activeMethodIdx.Peek(),
		URL:       a.activeURL.Peek(),
		Params:    kvRowsToModel(a.activeParams.Peek()),
		Headers:   kvRowsToModel(a.activeHeaders.Peek()),
		BodyMode:  a.activeBodyMode.Peek(),
		BodyText:  a.activeBodyText.Peek(),
		FormRows:  kvRowsToModel(a.activeFormRows.Peek()),
		Auth: AuthConfig{
			Mode:     AuthMode(a.activeAuthMode.Peek()),
			Token:    a.activeAuthToken.Peek(),
			Username: a.activeAuthUser.Peek(),
			Password: a.activeAuthPass.Peek(),
			APIKey:   a.activeAuthKey.Peek(),
			APIValue: a.activeAuthVal.Peek(),
			AddTo:    a.activeAuthAddTo.Peek(),
		},
	}
}

func (a *postmanApp) currentContrast() theme.ContrastLevel {
	switch a.contrastTab.Get() {
	case 1:
		return theme.ContrastMedium
	case 2:
		return theme.ContrastHigh
	default:
		return theme.ContrastStandard
	}
}

func (a *postmanApp) computeTokens() theme.Tokens {
	dark := a.modeTab.Get() == 0
	presets := theme.AllPresets()
	idx := a.paletteIndex.Get()
	preset := theme.PresetLavender
	if idx >= 0 && idx < len(presets) {
		preset = presets[idx]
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

func (a *postmanApp) methodColor(tok theme.Tokens, methodIdx int) s.Color {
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

func (a *postmanApp) sendRequest() {
	if a.sending.Peek() {
		return
	}
	if strings.TrimSpace(a.activeURL.Peek()) == "" {
		yui.ShowToast("URL Required", "Enter a request URL before sending.", yui.ToneWarning)
		return
	}

	reqSnapshot := a.snapshotActiveRequest()
	envSnapshot := kvRowsToModel(a.envVars.Peek())
	opts := ExecuteOptions{
		TimeoutSec:      int(a.timeoutSec.Peek()),
		FollowRedirects: a.followRedirects.Peek(),
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.cancelReq = cancel
	a.sending.Set(true)

	win := a.win
	go func() {
		defer cancel()
		resp := ExecuteRequest(ctx, reqSnapshot, envSnapshot, opts)
		if win == nil {
			return
		}
		win.Update(func() {
			a.sending.Set(false)
			a.cancelReq = nil
			a.resp.Set(resp)
			a.hasResp.Set(true)
			a.respPretty.Set(resp.IsJSON)
			a.respVersion.Set(a.respVersion.Peek() + 1)

			entry := HistoryEntry{
				ID:         a.nextDocID("hist"),
				Timestamp:  time.Now(),
				Request:    reqSnapshot,
				StatusCode: resp.StatusCode,
				Duration:   resp.Duration,
				Error:      resp.Error,
			}
			hist := a.history.Peek()
			updated := make([]HistoryEntry, 0, len(hist)+1)
			updated = append(updated, entry)
			updated = append(updated, hist...)
			if len(updated) > 50 {
				updated = updated[:50]
			}
			a.history.Set(updated)
		})
	}()
}

func (a *postmanApp) cancelCurrentRequest() {
	if a.sending.Peek() && a.cancelReq != nil {
		a.cancelReq()
	}
}

func (a *postmanApp) openSaveDialog() {
	name := strings.TrimSpace(a.activeReqName.Peek())
	if name == "" || name == "Untitled Request" {
		if u := strings.TrimSpace(a.activeURL.Peek()); u != "" {
			name = u
		} else {
			name = "New Request"
		}
	}
	a.saveNameInput.Set(name)
	a.saveDialogOpen.Set(true)
}

func (a *postmanApp) saveActiveToCollections(name string) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		trimmed = "Untitled Request"
	}
	a.activeReqName.Set(trimmed)

	snap := a.snapshotActiveRequest()
	cols := a.collections.Peek()
	activeCol := a.activeColID.Peek()
	for i := range cols {
		if cols[i].ID == activeCol && activeCol != "" {
			next := append([]RequestDoc(nil), cols...)
			next[i] = snap
			a.collections.Set(next)
			yui.ShowToast("Request Updated", fmt.Sprintf("Saved changes to %q.", trimmed), yui.ToneSuccess)
			return
		}
	}

	doc := snap.Clone()
	doc.ID = a.nextDocID("req")
	a.activeReqID = doc.ID
	a.activeColID.Set(doc.ID)
	next := append([]RequestDoc(nil), cols...)
	next = append(next, doc)
	a.collections.Set(next)
	yui.ShowToast("Request Saved", fmt.Sprintf("Added %q to Collections.", trimmed), yui.ToneSuccess)
}

func (a *postmanApp) createNewRequest() {
	a.activeColID.Set("")
	a.loadRequest(NewBlankRequest(a.nextDocID("draft"), a.nextRowID), false)
	a.hasResp.Set(false)
	a.respVersion.Set(a.respVersion.Peek() + 1)
}

func (a *postmanApp) loadRequest(doc RequestDoc, fromCollection bool) {
	cp := doc.Clone()
	a.activeReqID = cp.ID
	a.activeReqName.Set(cp.Name)
	a.activeMethodIdx.Set(cp.MethodIdx)
	a.activeURL.Set(cp.URL)
	a.activeParams.Set(kvRowsFromModel(cp.Params, a.nextRowID))
	a.activeHeaders.Set(kvRowsFromModel(cp.Headers, a.nextRowID))
	a.activeBodyMode.Set(cp.BodyMode)
	a.activeBodyText.Set(cp.BodyText)
	a.activeFormRows.Set(kvRowsFromModel(cp.FormRows, a.nextRowID))
	a.activeAuthMode.Set(int(cp.Auth.Mode))
	a.activeAuthToken.Set(cp.Auth.Token)
	a.activeAuthUser.Set(cp.Auth.Username)
	a.activeAuthPass.Set(cp.Auth.Password)
	a.activeAuthKey.Set(cp.Auth.APIKey)
	a.activeAuthVal.Set(cp.Auth.APIValue)
	a.activeAuthAddTo.Set(cp.Auth.AddTo)
	if fromCollection {
		a.activeColID.Set(cp.ID)
	} else {
		a.activeColID.Set("")
	}
}

func (a *postmanApp) openExportDialog() {
	activeCopy := a.snapshotActiveRequest()
	out, err := BuildExportJSON(&activeCopy, a.collections.Peek(), kvRowsToModel(a.envVars.Peek()))
	if err != nil {
		yui.ShowToast("Export Failed", err.Error(), yui.ToneDanger)
		return
	}
	a.exportJSONText.Set(out)
	a.exportOpen.Set(true)
}

func (a *postmanApp) view() {
	tokensMemo := ui.NewMemo(func() theme.Tokens { return a.computeTokens() })
	initTok := tokensMemo.Peek()
	// Root-scoped theme registration so cleanup belongs strictly to the window lifecycle.
	theme.Apply(initTok)
	a.syncWindowTheme(initTok)
	ui.Watch(tokensMemo.Get, func(tok, _ theme.Tokens) {
		theme.Apply(tok)
		a.syncWindowTheme(tok)
	})

	ui.Shortcut(ui.Ctrl, ui.KeyEnter, func() {
		a.sendRequest()
	})
	ui.Shortcut(ui.Ctrl, ui.KeyS, func() {
		a.openSaveDialog()
	})
	ui.Shortcut(ui.Ctrl, ui.KeyB, func() {
		a.sidebarCollapsed.Set(!a.sidebarCollapsed.Peek())
	})

	ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(theme.Current().BgCanvas) }),
		).
		Children(func() {
			a.renderTitleBar()

			yui.Split(a.sidebarWidth, func() {
				a.renderSidebar()
			}, func() {
				a.renderWorkbench()
			}).Limits(210, 420).Reset(260).Collapsed(a.sidebarCollapsed).Fill()

			a.renderDialogs()
			yui.ToastViewport()
		})
}

func (a *postmanApp) renderTitleBar() {
	subtitle := ui.NewMemo(func() string {
		if a.activeColID.Get() == "" {
			if u := strings.TrimSpace(a.activeURL.Get()); u != "" {
				return u
			}
		}
		return a.activeReqName.Get()
	})

	envLabel := ui.NewMemo(func() string {
		enabledEnv := 0
		for _, v := range a.envVars.Get() {
			if v.enabled.Get() && strings.TrimSpace(v.key.Get()) != "" {
				enabledEnv++
			}
		}
		if enabledEnv > 0 {
			return fmt.Sprintf("Env (%d)", enabledEnv)
		}
		return "Env"
	})

	timeoutLabel := ui.NewMemo(func() string {
		return fmt.Sprintf("%.0fs", a.timeoutSec.Get())
	})

	var winCtrl yui.WindowController
	if a.winRef != nil {
		winCtrl = a.winRef
	}

	yui.TitleBar("Postman", subtitle, winCtrl).
		Maximized(a.maximized).
		BorderBottom(true).
		Icon(func() {
			ui.Box().
				Style(
					s.Width(18),
					s.Height(18),
					s.Radius(5),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr { return s.Background(theme.Current().Accent) }),
				).
				Children(func() {
					ui.Text("P").
						Style(
							s.MaxLines(1),
							s.FontSize(11),
							s.FontWeight(s.Bold),
							s.Dynamic(func() s.Attr { return s.TextColor(theme.Current().AccentText) }),
						)
				})
		}).
		Trailing(func() {
			sidebarBtn := yui.IconButton("Toggle sidebar", func() *ui.SVG {
				if a.sidebarCollapsed.Get() {
					return yui.IconPanelLeftOpen()
				}
				return yui.IconPanelLeftClose()
			}).Size(yui.SizeSM).OnClick(func() {
				a.sidebarCollapsed.Set(!a.sidebarCollapsed.Peek())
			})
			yui.Tooltip(sidebarBtn.Element(), "Toggle sidebar (Ctrl+B)")

			yui.GhostButton(envLabel).Size(yui.SizeSM).OnClick(func() {
				a.envDialogOpen.Set(true)
			})
			yui.GhostButton("Export JSON").Icon(yui.IconDownload()).Size(yui.SizeSM).OnClick(func() {
				a.openExportDialog()
			})
			modeBtn := yui.GhostButton("Theme").Size(yui.SizeSM).OnClick(func() {
				a.settingsOpen.Set(!a.settingsOpen.Peek())
			})
			yui.Popover(modeBtn.Element(), a.settingsOpen, func(p *yui.PopoverScope) {
				p.Width(280).Frosted()
				ui.Text("Appearance & Client").Style(
					s.FontWeight(s.Semibold),
					s.FontSize(func() float32 { return theme.Current().Type.Body }),
					s.TextColor(func() s.Color { return theme.Current().TextPrimary }),
				)
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
					ui.Text("Mode").Style(
						s.FontSize(func() float32 { return theme.Current().Type.Caption }),
						s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
					)
					yui.Tabs(a.modeTab, "Dark", "Light").Size(yui.SizeSM)
				})
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
					ui.Text("Palette").Style(
						s.FontSize(func() float32 { return theme.Current().Type.Caption }),
						s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
					)
					yui.Dropdown(a.paletteIndex, a.paletteOptions()).Size(yui.SizeSM).Width(150)
				})
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
					ui.Text("Contrast").Style(
						s.FontSize(func() float32 { return theme.Current().Type.Caption }),
						s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
					)
					yui.Tabs(a.contrastTab, "Std", "Med", "High").Size(yui.SizeSM)
				})
				yui.Divider()
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text("Request Timeout").Style(
							s.FontSize(func() float32 { return theme.Current().Type.Caption }),
							s.TextColor(func() s.Color { return theme.Current().TextSecondary }),
						)
						ui.Text(timeoutLabel).Style(
							s.FontSize(func() float32 { return theme.Current().Type.Caption }),
							s.TextColor(func() s.Color { return theme.Current().TextPrimary }),
						)
					})
					yui.StepSlider(a.timeoutSec, 3, 60, 1).Label("Request Timeout").FillWidth()
				})
				yui.Switch(a.followRedirects, "Follow HTTP Redirects").Size(yui.SizeSM)
			}, ui.Placement{Side: ui.SideBottom, Align: s.End})
		})
}

func (a *postmanApp) renderWorkbench() {
	ui.Column().
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Dynamic(func() s.Attr { return s.Background(theme.Current().BgCanvas) }),
		).
		Children(func() {
			a.renderRequestBar()
			yui.Divider()
			yui.SplitVertical(a.reqPaneHeight, func() {
				a.renderRequestPane()
			}, func() {
				a.renderResponsePane()
			}).Limits(160, 560).Reset(280).Fill()
		})
}

func (a *postmanApp) renderDialogs() {
	// 1. Save Request Dialog
	yui.Dialog(a.saveDialogOpen, func(d *yui.DialogScope) {
		d.Width(400)
		d.Header("Save Request", "Store this request in the workspace collection.")
		d.Body(func() {
			yui.Field("Request Name", "", false, func() {
				yui.Input(a.saveNameInput).
					Label("Request Name").
					Placeholder("e.g. Get User Profile").
					FillWidth().
					OnSubmit(func() {
						a.saveActiveToCollections(a.saveNameInput.Peek())
						d.Close()
					})
			})
		})
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.PrimaryButton("Save").OnClick(func() {
				a.saveActiveToCollections(a.saveNameInput.Peek())
				d.Close()
			})
		})
	})

	// 2. Rename Request Dialog
	yui.Dialog(a.renameOpen, func(d *yui.DialogScope) {
		d.Width(380)
		d.Header("Rename Request", "Update the display name in Collections.")
		applyRename := func() {
			cols := a.collections.Peek()
			if a.renameTarget >= 0 && a.renameTarget < len(cols) {
				if trimmed := strings.TrimSpace(a.renameValue.Peek()); trimmed != "" {
					next := append([]RequestDoc(nil), cols...)
					next[a.renameTarget].Name = trimmed
					if next[a.renameTarget].ID == a.activeColID.Peek() {
						a.activeReqName.Set(trimmed)
					}
					a.collections.Set(next)
				}
			}
			d.Close()
		}
		d.Body(func() {
			yui.Field("Name", "", false, func() {
				yui.Input(a.renameValue).
					Label("Name").
					FillWidth().
					OnSubmit(applyRename)
			})
		})
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.PrimaryButton("Rename").OnClick(applyRename)
		})
	})

	// 3. Environment Variables Dialog
	yui.Dialog(a.envDialogOpen, func(d *yui.DialogScope) {
		d.Width(540)
		d.Header("Environment Variables", "Use {{variable}} syntax in URL, Params, Headers, Body, or Auth.")
		d.Body(func() {
			renderKeyValueEditor(a.envVars, "Variable", "Value", "Add Variable", a.nextRowID, nil).MaxHeight(220)
		})
		d.Footer(func() {
			yui.PrimaryButton("Done").OnClick(d.Close)
		})
	})

	// 4. Export JSON Dialog
	yui.Dialog(a.exportOpen, func(d *yui.DialogScope) {
		d.Width(620)
		d.Header("Export Workspace JSON", "Includes current draft, saved collections, and environment variables.")
		d.Body(func() {
			yui.CodeView(a.exportJSONText, yui.LangJSON).
				Title("postman-workspace.json").
				Height(320).
				FillWidth()
		})
		d.Footer(func() {
			yui.Button("Copy JSON").OnClick(func() {
				if cur := ui.Current(); cur != nil {
					cur.Clipboard().SetText(a.exportJSONText.Peek())
				}
				yui.ShowToast("Copied", "Workspace JSON copied to clipboard.", yui.ToneSuccess)
			})
			yui.PrimaryButton("Close").OnClick(d.Close)
		})
	})

	// 5. Confirm Clear History Dialog
	yui.Dialog(a.clearHistOpen, func(d *yui.DialogScope) {
		d.Width(380)
		d.Header("Clear Request History?", "All recorded request history entries in this session will be removed.")
		d.Footer(func() {
			yui.Button("Cancel").OnClick(d.Close)
			yui.DangerButton("Clear History").OnClick(func() {
				a.history.Set(nil)
				d.Close()
				yui.ShowToast("History Cleared", "All history entries removed.", yui.ToneNeutral)
			})
		})
	})
}
