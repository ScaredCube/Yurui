package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// PreparedRequest is the resolved, ready-to-send HTTP request payload.
type PreparedRequest struct {
	Method  string
	URL     string
	Headers http.Header
	Body    string
}

// PrepareRequest resolves environment variables, query parameters, auth headers, and body.
func PrepareRequest(req RequestDoc, vars []KeyValueRow) (*PreparedRequest, error) {
	rawURL := strings.TrimSpace(SubstituteVars(req.URL, vars))
	if rawURL == "" {
		return nil, errors.New("request URL is empty")
	}
	if !strings.Contains(rawURL, "://") {
		rawURL = "http://" + rawURL
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Host == "" {
		return nil, errors.New("URL must include a host (e.g. https://api.example.com)")
	}

	headers := make(http.Header)
	for _, h := range req.Headers {
		if !h.Enabled {
			continue
		}
		k := strings.TrimSpace(SubstituteVars(h.Key, vars))
		if k == "" {
			continue
		}
		v := SubstituteVars(h.Value, vars)
		headers.Add(k, v)
	}

	// Apply Auth configuration if not explicitly overridden by user headers.
	switch req.Auth.Mode {
	case AuthBearer:
		tok := strings.TrimSpace(SubstituteVars(req.Auth.Token, vars))
		if tok != "" && headers.Get("Authorization") == "" {
			headers.Set("Authorization", "Bearer "+tok)
		}
	case AuthBasic:
		user := SubstituteVars(req.Auth.Username, vars)
		pass := SubstituteVars(req.Auth.Password, vars)
		if (user != "" || pass != "") && headers.Get("Authorization") == "" {
			cred := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
			headers.Set("Authorization", "Basic "+cred)
		}
	case AuthAPIKey:
		k := strings.TrimSpace(SubstituteVars(req.Auth.APIKey, vars))
		v := SubstituteVars(req.Auth.APIValue, vars)
		if k != "" {
			if req.Auth.AddTo == 1 {
				q := parsed.Query()
				q.Set(k, v)
				parsed.RawQuery = q.Encode()
			} else if headers.Get(k) == "" {
				headers.Set(k, v)
			}
		}
	}

	// Build body according to BodyMode.
	body := ""
	switch req.BodyMode {
	case BodyJSON:
		body = SubstituteVars(req.BodyText, vars)
		if headers.Get("Content-Type") == "" && strings.TrimSpace(body) != "" {
			headers.Set("Content-Type", "application/json")
		}
	case BodyRaw:
		body = SubstituteVars(req.BodyText, vars)
		if headers.Get("Content-Type") == "" && strings.TrimSpace(body) != "" {
			headers.Set("Content-Type", "text/plain; charset=utf-8")
		}
	case BodyForm:
		form := url.Values{}
		for _, row := range req.FormRows {
			if !row.Enabled {
				continue
			}
			k := strings.TrimSpace(SubstituteVars(row.Key, vars))
			if k == "" {
				continue
			}
			form.Add(k, SubstituteVars(row.Value, vars))
		}
		body = form.Encode()
		if headers.Get("Content-Type") == "" {
			headers.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}

	return &PreparedRequest{
		Method:  req.Method(),
		URL:     parsed.String(),
		Headers: headers,
		Body:    body,
	}, nil
}

// ExecuteOptions configures HTTP execution behavior.
type ExecuteOptions struct {
	TimeoutSec      int
	FollowRedirects bool
	Transport       http.RoundTripper
}

// ExecuteRequest performs an HTTP request synchronously using ctx and returns ResponseData.
func ExecuteRequest(ctx context.Context, req RequestDoc, vars []KeyValueRow, opts ExecuteOptions) ResponseData {
	started := time.Now()
	prep, err := PrepareRequest(req, vars)
	if err != nil {
		return ResponseData{
			Error:      err.Error(),
			SentMethod: req.Method(),
			ReceivedAt: time.Now(),
		}
	}

	timeout := time.Duration(opts.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}

	httpClient := &http.Client{
		Timeout:   timeout,
		Transport: opts.Transport,
	}
	if !opts.FollowRedirects {
		httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	var bodyReader io.Reader
	if prep.Body != "" {
		bodyReader = strings.NewReader(prep.Body)
	}

	httpReq, err := http.NewRequestWithContext(ctx, prep.Method, prep.URL, bodyReader)
	if err != nil {
		return ResponseData{
			Error:      err.Error(),
			FinalURL:   prep.URL,
			SentMethod: prep.Method,
			ReceivedAt: time.Now(),
		}
	}
	httpReq.Header = prep.Headers.Clone()

	sentHeaders := flattenHeaders(httpReq.Header)

	resp, err := httpClient.Do(httpReq)
	elapsed := time.Since(started)
	if err != nil {
		cancelled := errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled)
		return ResponseData{
			Duration:    elapsed,
			FinalURL:    prep.URL,
			SentMethod:  prep.Method,
			SentHeaders: sentHeaders,
			Error:       err.Error(),
			Cancelled:   cancelled,
			ReceivedAt:  time.Now(),
		}
	}
	defer resp.Body.Close()

	// Cap body read at 10 MB so huge responses don't freeze the UI.
	const maxBodyBytes = 10 * 1024 * 1024
	rawBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	elapsed = time.Since(started)
	if readErr != nil {
		return ResponseData{
			StatusCode:  resp.StatusCode,
			StatusText:  resp.Status,
			Duration:    elapsed,
			FinalURL:    resp.Request.URL.String(),
			SentMethod:  prep.Method,
			SentHeaders: sentHeaders,
			Headers:     flattenHeaders(resp.Header),
			Error:       readErr.Error(),
			ReceivedAt:  time.Now(),
		}
	}

	rawStr := string(rawBytes)
	pretty, isJSON := FormatJSONPretty(rawStr)
	if !isJSON {
		pretty = rawStr
	}

	return ResponseData{
		StatusCode:  resp.StatusCode,
		StatusText:  resp.Status,
		Duration:    elapsed,
		SizeBytes:   len(rawBytes),
		Headers:     flattenHeaders(resp.Header),
		RawBody:     rawStr,
		PrettyBody:  pretty,
		ContentType: resp.Header.Get("Content-Type"),
		IsJSON:      isJSON,
		FinalURL:    resp.Request.URL.String(),
		SentMethod:  prep.Method,
		SentHeaders: sentHeaders,
		ReceivedAt:  time.Now(),
	}
}

func flattenHeaders(h http.Header) []HeaderEntry {
	if len(h) == 0 {
		return nil
	}
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]HeaderEntry, 0, len(keys))
	for _, k := range keys {
		for _, v := range h[k] {
			out = append(out, HeaderEntry{Key: k, Value: v})
		}
	}
	return out
}
