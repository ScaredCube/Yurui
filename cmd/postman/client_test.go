package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestSubstituteVars(t *testing.T) {
	vars := []KeyValueRow{
		{Enabled: true, Key: "host", Value: "https://api.example.com"},
		{Enabled: false, Key: "token", Value: "ignored"},
		{Enabled: true, Key: "ver", Value: "v2"},
	}

	got := SubstituteVars("{{host}}/{{ver}}/users?t={{token}}", vars)
	want := "https://api.example.com/v2/users?t={{token}}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSyncParamsAndURLRoundTrip(t *testing.T) {
	var seq uint64
	nextID := func() uint64 {
		seq++
		return seq
	}

	existing := []KeyValueRow{
		{ID: 100, Enabled: false, Key: "debug", Value: "1"},
	}
	params := SyncParamsFromURL("https://example.com/search?q=mygo&page=2", existing, nextID)
	if len(params) != 3 {
		t.Fatalf("expected 3 rows (2 enabled + 1 disabled), got %d", len(params))
	}
	if params[0].Key != "q" || params[0].Value != "mygo" || !params[0].Enabled {
		t.Fatalf("unexpected first param: %+v", params[0])
	}
	if params[2].Key != "debug" || params[2].Enabled {
		t.Fatalf("expected disabled row preserved at end, got %+v", params[2])
	}

	rebuilt := SyncURLFromParams("https://example.com/search?old=1", params)
	if rebuilt != "https://example.com/search?q=mygo&page=2" {
		t.Fatalf("unexpected rebuilt URL: %q", rebuilt)
	}

	// Preserve {{var}} braces in URL query.
	withVar := SyncURLFromParams("https://example.com/items", []KeyValueRow{
		{Enabled: true, Key: "token", Value: "{{apiToken}}"},
	})
	if withVar != "https://example.com/items?token={{apiToken}}" {
		t.Fatalf("expected {{apiToken}} preserved, got %q", withVar)
	}
}

func TestExecuteRequestJSONAndCancel(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/echo":
			body, _ := io.ReadAll(r.Body)
			payload, _ := json.Marshal(map[string]any{
				"method": r.Method,
				"query":  r.URL.Query().Get("q"),
				"auth":   r.Header.Get("Authorization"),
				"body":   string(body),
			})
			hdr := make(http.Header)
			hdr.Set("Content-Type", "application/json")
			return &http.Response{
				StatusCode: http.StatusCreated,
				Status:     "201 Created",
				Header:     hdr,
				Body:       io.NopCloser(bytes.NewReader(payload)),
				Request:    r,
			}, nil
		case "/slow":
			select {
			case <-r.Context().Done():
				return nil, r.Context().Err()
			case <-time.After(2 * time.Second):
				return &http.Response{
					StatusCode: http.StatusOK,
					Status:     "200 OK",
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    r,
				}, nil
			}
		default:
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Status:     "404 Not Found",
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    r,
			}, nil
		}
	})

	vars := []KeyValueRow{
		{Enabled: true, Key: "base", Value: "https://api.example.com"},
		{Enabled: true, Key: "tok", Value: "secret-123"},
	}

	req := RequestDoc{
		MethodIdx: 1, // POST
		URL:       "{{base}}/echo?q=hello",
		BodyMode:  BodyJSON,
		BodyText:  `{"name":"mygo"}`,
		Auth: AuthConfig{
			Mode:  AuthBearer,
			Token: "{{tok}}",
		},
	}

	resp := ExecuteRequest(context.Background(), req, vars, ExecuteOptions{
		TimeoutSec:      5,
		FollowRedirects: true,
		Transport:       transport,
	})
	if resp.Error != "" {
		t.Fatalf("unexpected request error: %s", resp.Error)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("got status %d, want 201", resp.StatusCode)
	}
	if !resp.IsJSON {
		t.Fatalf("expected JSON response, got raw=%q", resp.RawBody)
	}
	if !strings.Contains(resp.PrettyBody, `"method": "POST"`) ||
		!strings.Contains(resp.PrettyBody, `"query": "hello"`) ||
		!strings.Contains(resp.PrettyBody, `"auth": "Bearer secret-123"`) {
		t.Fatalf("unexpected response body: %s", resp.PrettyBody)
	}

	// Verify cancellation.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	slowResp := ExecuteRequest(ctx, RequestDoc{
		MethodIdx: 0,
		URL:       "https://api.example.com/slow",
	}, nil, ExecuteOptions{TimeoutSec: 5, Transport: transport})
	if !slowResp.Cancelled || slowResp.Error == "" {
		t.Fatalf("expected cancelled response, got %+v", slowResp)
	}
}

func TestBuildExportJSONAndCURL(t *testing.T) {
	req := RequestDoc{
		ID:        "r1",
		Name:      "List Users",
		MethodIdx: 0,
		URL:       "https://api.example.com/users",
		Headers: []KeyValueRow{
			{Enabled: true, Key: "Accept", Value: "application/json"},
		},
	}

	curl := BuildCURLCommand(req, nil)
	if !strings.Contains(curl, "curl -X GET") || !strings.Contains(curl, "Accept: application/json") {
		t.Fatalf("unexpected curl output: %s", curl)
	}

	exported, err := BuildExportJSON(&req, []RequestDoc{req}, nil)
	if err != nil {
		t.Fatalf("BuildExportJSON failed: %v", err)
	}
	var parsed WorkspaceExport
	if err := json.Unmarshal([]byte(exported), &parsed); err != nil {
		t.Fatalf("exported JSON is invalid: %v", err)
	}
	if len(parsed.Collections) != 1 || parsed.Collections[0].Name != "List Users" {
		t.Fatalf("unexpected exported collections: %+v", parsed.Collections)
	}
}

func TestPostmanEmptyViewRendersCleanly(t *testing.T) {
	app := newPostmanApp()
	req := app.snapshotActiveRequest()
	if len(req.Headers) != 5 {
		t.Fatalf("expected 5 default preset headers, got %d", len(req.Headers))
	}
	if req.Headers[0].Key != "Accept" || !req.Headers[0].Enabled {
		t.Fatalf("unexpected first preset header: %+v", req.Headers[0])
	}
	tester := ui.NewTester(app.view, 1180, 760)
	defer tester.Close()
	tester.Frame()
	if !tester.HasText("No saved requests") {
		t.Fatalf("expected empty collections message in initial view")
	}
	if !tester.HasText("Ready to send") {
		t.Fatalf("expected empty response message in initial view")
	}
	if !tester.HasText("Headers (3)") {
		t.Fatalf("expected Headers (3) tab label reflecting 3 enabled preset headers")
	}
	if u := tester.Untracked(); len(u) > 0 {
		t.Fatalf("unexpected untracked reads: %v", u)
	}
	if se := tester.StaticEffects(); len(se) > 0 {
		t.Fatalf("unexpected static effects: %v", se)
	}
	if ow := tester.OwnedWrites(); len(ow) > 0 {
		t.Fatalf("unexpected owned writes: %v", ow)
	}
}

func TestEnvDialogOpenAndClose(t *testing.T) {
	app := newPostmanApp()
	tester := ui.NewTester(app.view, 1180, 760)
	defer tester.Close()
	tester.Frame()

	if err := tester.Click("Env"); err != nil {
		t.Fatalf("click Env: %v", err)
	}
	tester.Frame()
	if !app.envDialogOpen.Peek() {
		t.Fatalf("expected envDialogOpen to be true")
	}
	tester.Advance(300 * time.Millisecond)

	if err := tester.Click("Done"); err != nil {
		t.Fatalf("click Done: %v", err)
	}
	tester.Frame()
	tester.Advance(300 * time.Millisecond)
	tester.Frame()
	if u := tester.Untracked(); len(u) > 0 {
		t.Fatalf("unexpected untracked reads: %v", u)
	}
	if se := tester.StaticEffects(); len(se) > 0 {
		t.Fatalf("unexpected static effects: %v", se)
	}
	if ow := tester.OwnedWrites(); len(ow) > 0 {
		t.Fatalf("unexpected owned writes: %v", ow)
	}
}

func TestTabPanelsSwitchSmoothly(t *testing.T) {
	app := newPostmanApp()
	tester := ui.NewTester(app.view, 1180, 760)
	defer tester.Close()
	tester.Frame()

	// Switch sidebar tab: Collections -> History -> Collections
	if err := tester.Click("History"); err != nil {
		t.Fatalf("click History: %v", err)
	}
	tester.Frame()
	tester.Advance(150 * time.Millisecond)
	tester.Frame()
	if !tester.HasText("No history yet") {
		t.Fatalf("expected History empty state after switching tab")
	}

	// Switch request tabs: Params -> Headers (3) -> Body -> Auth
	for _, tab := range []string{"Headers (3)", "Body", "Auth"} {
		if err := tester.Click(tab); err != nil {
			t.Fatalf("click %s: %v", tab, err)
		}
		tester.Frame()
		tester.Advance(150 * time.Millisecond)
		tester.Frame()
	}
	if !tester.HasText("No Authentication") {
		t.Fatalf("expected Auth tab content after switching")
	}
	if u := tester.Untracked(); len(u) > 0 {
		t.Fatalf("unexpected untracked reads: %v", u)
	}
	if se := tester.StaticEffects(); len(se) > 0 {
		t.Fatalf("unexpected static effects: %v", se)
	}
	if ow := tester.OwnedWrites(); len(ow) > 0 {
		t.Fatalf("unexpected owned writes: %v", ow)
	}
}
