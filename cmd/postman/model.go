package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// HTTPMethod lists all supported request methods in display order.
var HTTPMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

// BodyMode selects the request body editor mode.
type BodyMode int

const (
	BodyNone BodyMode = iota
	BodyJSON
	BodyRaw
	BodyForm
)

// AuthMode selects the request authentication scheme.
type AuthMode int

const (
	AuthNone AuthMode = iota
	AuthBearer
	AuthBasic
	AuthAPIKey
)

// KeyValueRow represents a single checkable key/value row in Params, Headers, Form, or Env.
type KeyValueRow struct {
	ID      uint64 `json:"-"`
	Enabled bool   `json:"enabled"`
	Key     string `json:"key"`
	Value   string `json:"value"`
}

// AuthConfig holds authentication parameters for a request.
type AuthConfig struct {
	Mode      AuthMode `json:"mode"`
	Token     string   `json:"token,omitempty"`
	Username  string   `json:"username,omitempty"`
	Password  string   `json:"password,omitempty"`
	APIKey    string   `json:"apiKey,omitempty"`
	APIValue  string   `json:"apiValue,omitempty"`
	AddTo     int      `json:"addTo,omitempty"` // 0 = Header, 1 = Query
}

// RequestDoc describes an editable HTTP request.
type RequestDoc struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	MethodIdx  int           `json:"methodIdx"`
	URL        string        `json:"url"`
	Params     []KeyValueRow `json:"params,omitempty"`
	Headers    []KeyValueRow `json:"headers,omitempty"`
	BodyMode   BodyMode      `json:"bodyMode"`
	BodyText   string        `json:"bodyText,omitempty"`
	FormRows   []KeyValueRow `json:"formRows,omitempty"`
	Auth       AuthConfig    `json:"auth"`
}

// DefaultPresetHeaders returns common HTTP headers pre-populated for new requests.
func DefaultPresetHeaders(nextID func() uint64) []KeyValueRow {
	alloc := func() uint64 {
		if nextID != nil {
			return nextID()
		}
		return 0
	}
	return []KeyValueRow{
		{ID: alloc(), Enabled: true, Key: "Accept", Value: "application/json, */*;q=0.8"},
		{ID: alloc(), Enabled: true, Key: "User-Agent", Value: "Yurui-Postman/1.0"},
		{ID: alloc(), Enabled: true, Key: "Cache-Control", Value: "no-cache"},
		{ID: alloc(), Enabled: false, Key: "Accept-Language", Value: "zh-CN,zh;q=0.9,en;q=0.8"},
		{ID: alloc(), Enabled: false, Key: "X-Request-ID", Value: "{{requestId}}"},
	}
}

// NewBlankRequest creates an empty draft request with default preset headers.
func NewBlankRequest(id string, nextID func() uint64) RequestDoc {
	return RequestDoc{
		ID:        id,
		Name:      "Untitled Request",
		MethodIdx: 0,
		Headers:   DefaultPresetHeaders(nextID),
		BodyMode:  BodyNone,
	}
}

// Method returns the HTTP method string (e.g. "GET").
func (r *RequestDoc) Method() string {
	if r.MethodIdx >= 0 && r.MethodIdx < len(HTTPMethods) {
		return HTTPMethods[r.MethodIdx]
	}
	return "GET"
}

// Clone makes a deep copy of RequestDoc with independent slices.
func (r *RequestDoc) Clone() RequestDoc {
	cp := *r
	cp.Params = append([]KeyValueRow(nil), r.Params...)
	cp.Headers = append([]KeyValueRow(nil), r.Headers...)
	cp.FormRows = append([]KeyValueRow(nil), r.FormRows...)
	return cp
}

// HeaderEntry is a single flattened response or request header row.
type HeaderEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// ResponseData stores the result of an executed HTTP request.
type ResponseData struct {
	StatusCode     int           `json:"statusCode"`
	StatusText     string        `json:"statusText"`
	Duration       time.Duration `json:"duration"`
	SizeBytes      int           `json:"sizeBytes"`
	Headers        []HeaderEntry `json:"headers,omitempty"`
	RawBody        string        `json:"rawBody"`
	PrettyBody     string        `json:"prettyBody"`
	ContentType    string        `json:"contentType"`
	IsJSON         bool          `json:"isJSON"`
	FinalURL       string        `json:"finalURL"`
	SentMethod     string        `json:"sentMethod"`
	SentHeaders    []HeaderEntry `json:"sentHeaders,omitempty"`
	Error          string        `json:"error,omitempty"`
	Cancelled      bool          `json:"cancelled,omitempty"`
	ReceivedAt     time.Time     `json:"receivedAt"`
}

// HistoryEntry records a sent request and its response summary.
type HistoryEntry struct {
	ID         string       `json:"id"`
	Timestamp  time.Time    `json:"timestamp"`
	Request    RequestDoc   `json:"request"`
	StatusCode int          `json:"statusCode"`
	Duration   time.Duration `json:"duration"`
	Error      string       `json:"error,omitempty"`
}

// WorkspaceExport is the JSON schema used when exporting requests/collections/environments.
type WorkspaceExport struct {
	Version     string        `json:"version"`
	ExportedAt  time.Time     `json:"exportedAt"`
	Active      *RequestDoc   `json:"activeRequest,omitempty"`
	Collections []RequestDoc  `json:"collections"`
	Environment []KeyValueRow `json:"environment,omitempty"`
}

// BuildExportJSON serializes the workspace (or current request) to pretty-printed JSON.
func BuildExportJSON(active *RequestDoc, collections []RequestDoc, env []KeyValueRow) (string, error) {
	payload := WorkspaceExport{
		Version:     "1.0",
		ExportedAt:  time.Now(),
		Active:      active,
		Collections: collections,
		Environment: env,
	}
	if payload.Collections == nil {
		payload.Collections = []RequestDoc{}
	}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// SubstituteVars replaces {{key}} placeholders using enabled environment variables.
func SubstituteVars(input string, vars []KeyValueRow) string {
	if input == "" || !strings.Contains(input, "{{") {
		return input
	}
	out := input
	for _, v := range vars {
		if !v.Enabled || strings.TrimSpace(v.Key) == "" {
			continue
		}
		out = strings.ReplaceAll(out, "{{"+v.Key+"}}", v.Value)
	}
	return out
}

// SyncParamsFromURL parses query parameters from rawURL and merges them with existing
// disabled rows while updating enabled rows to reflect the URL's query string.
func SyncParamsFromURL(rawURL string, existing []KeyValueRow, nextID func() uint64) []KeyValueRow {
	var disabled []KeyValueRow
	for _, row := range existing {
		if !row.Enabled {
			disabled = append(disabled, row)
		}
	}

	idx := strings.IndexByte(rawURL, '?')
	if idx < 0 {
		return disabled
	}
	rawQuery := rawURL[idx+1:]
	if frag := strings.IndexByte(rawQuery, '#'); frag >= 0 {
		rawQuery = rawQuery[:frag]
	}
	if rawQuery == "" {
		return disabled
	}

	parts := strings.Split(rawQuery, "&")
	out := make([]KeyValueRow, 0, len(parts)+len(disabled))
	for _, p := range parts {
		if p == "" {
			continue
		}
		k, v, hasEq := strings.Cut(p, "=")
		dk, err1 := url.QueryUnescape(k)
		if err1 == nil {
			k = dk
		}
		dv := v
		if hasEq {
			if unesc, err2 := url.QueryUnescape(v); err2 == nil {
				dv = unesc
			}
		}
		id := uint64(0)
		if nextID != nil {
			id = nextID()
		}
		out = append(out, KeyValueRow{
			ID:      id,
			Enabled: true,
			Key:     k,
			Value:   dv,
		})
	}
	return append(out, disabled...)
}

// SyncURLFromParams rebuilds the query string of rawURL from enabled rows in params.
func SyncURLFromParams(rawURL string, params []KeyValueRow) string {
	base := rawURL
	fragment := ""
	if hashIdx := strings.IndexByte(base, '#'); hashIdx >= 0 {
		fragment = base[hashIdx:]
		base = base[:hashIdx]
	}
	if qIdx := strings.IndexByte(base, '?'); qIdx >= 0 {
		base = base[:qIdx]
	}

	var pairs []string
	for _, p := range params {
		if !p.Enabled {
			continue
		}
		k := strings.TrimSpace(p.Key)
		if k == "" && p.Value == "" {
			continue
		}
		// Keep {{var}} tokens readable instead of percent-encoding braces.
		pairs = append(pairs, encodeQueryComponentPreserveVars(k)+"="+encodeQueryComponentPreserveVars(p.Value))
	}

	if len(pairs) == 0 {
		return base + fragment
	}
	return base + "?" + strings.Join(pairs, "&") + fragment
}

func encodeQueryComponentPreserveVars(s string) string {
	if strings.Contains(s, "{{") && strings.Contains(s, "}}") {
		return s
	}
	return url.QueryEscape(s)
}

// FormatJSONPretty formats valid JSON with 2-space indentation.
func FormatJSONPretty(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return raw, false
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(trimmed), "", "  "); err != nil {
		return raw, false
	}
	return buf.String(), true
}

// FormatByteSize formats byte counts into human-readable units (B, KB, MB).
func FormatByteSize(n int) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024.0)
	default:
		return fmt.Sprintf("%.2f MB", float64(n)/(1024.0*1024.0))
	}
}

// BuildCURLCommand generates a reproducible curl command for the given request and env vars.
func BuildCURLCommand(req RequestDoc, vars []KeyValueRow) string {
	resolved, err := PrepareRequest(req, vars)
	if err != nil {
		return fmt.Sprintf("curl -X %s %q", req.Method(), SubstituteVars(strings.TrimSpace(req.URL), vars))
	}
	var parts []string
	parts = append(parts, "curl", "-X", resolved.Method, shellQuote(resolved.URL))

	keys := make([]string, 0, len(resolved.Headers))
	for k := range resolved.Headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, val := range resolved.Headers[k] {
			parts = append(parts, "-H", shellQuote(k+": "+val))
		}
	}
	if resolved.Body != "" {
		parts = append(parts, "--data-raw", shellQuote(resolved.Body))
	}
	return strings.Join(parts, " ")
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}
