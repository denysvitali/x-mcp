// Package fxembed is a minimal client for the FxEmbed (FxTwitter) v2 API.
package fxembed

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

// DefaultBaseURL is the public FxTwitter API instance.
const DefaultBaseURL = "https://api.fxtwitter.com"

// maxBody caps response size to protect against misbehaving instances.
const maxBody = 16 << 20

// Client talks to an FxEmbed-compatible API instance.
type Client struct {
	baseURL   *url.URL
	http      *http.Client
	userAgent string
}

// New builds a client for the given base URL (e.g. https://api.fxtwitter.com).
func New(baseURL, userAgent string, timeout time.Duration) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("invalid base url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return nil, fmt.Errorf("invalid base url %q: need http(s)://host", baseURL)
	}
	return &Client{baseURL: u, http: &http.Client{Timeout: timeout}, userAgent: userAgent}, nil
}

// APIError is returned when the API reports a non-2xx code.
type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("fxembed: %d %s", e.Code, e.Message) }

// Get performs GET {base}/2/{path}?{query}, checks the embedded `code` field
// and returns the decoded JSON body.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	u := c.baseURL.JoinPath("2", path)
	u.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", u.Redacted(), err)
	}
	defer func() { _ = resp.Body.Close() }()
	log.WithFields(log.Fields{"url": u.Redacted(), "status": resp.StatusCode, "took": time.Since(start)}).Debug("fxembed request")

	// 204: nothing new (e.g. `since` with no newer posts).
	if resp.StatusCode == http.StatusNoContent {
		return map[string]any{"code": 204, "results": []any{}}, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if len(body) > maxBody {
		return nil, fmt.Errorf("response exceeds %d bytes", maxBody)
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, &APIError{Code: resp.StatusCode, Message: "non-JSON response: " + snippet(body)}
	}
	if out == nil {
		return nil, &APIError{Code: resp.StatusCode, Message: "empty response"}
	}

	code := resp.StatusCode
	if c, ok := out["code"].(float64); ok && resp.StatusCode >= 200 && resp.StatusCode <= 299 {
		code = int(c)
	}
	if code < 200 || code > 299 {
		msg, _ := out["message"].(string)
		if msg == "" {
			msg = http.StatusText(code)
		}
		return nil, &APIError{Code: code, Message: msg}
	}
	return out, nil
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "") + "…"
	}
	return s
}
