package fxembed

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStatusID(t *testing.T) {
	ok := map[string]string{
		"20":                            "20",
		"https://x.com/jack/status/20":  "20",
		"https://x.com/jack/status/20/": "20",
		"https://twitter.com/a/status/123456?s=20":    "123456",
		"fxtwitter.com/i/statuses/999":                "999",
		"https://x.com/a/status/12345678901234567890": "12345678901234567890",
	}
	for in, want := range ok {
		if got, err := StatusID(in); err != nil || got != want {
			t.Errorf("StatusID(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "1", "abc", "https://x.com/jack", "https://x.com/a/status/20xyz", "https://x.com/a/status/123456789012345678901"} {
		if _, err := StatusID(in); err == nil {
			t.Errorf("StatusID(%q) expected error", in)
		}
	}
}

func TestHandle(t *testing.T) {
	ok := map[string]string{
		"jack":                     "jack",
		"@jack":                    "jack",
		"id:12":                    "id:12",
		"https://x.com/jack":       "jack",
		"https://x.com/jack/media": "jack",
	}
	for in, want := range ok {
		if got, err := Handle(in); err != nil || got != want {
			t.Errorf("Handle(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "a/b", "way_too_long_handle_x", "../2/trends", "ſ", "user\u212A", "id:123456789012345678901"} {
		if _, err := Handle(in); err == nil {
			t.Errorf("Handle(%q) expected error", in)
		}
	}
}

func TestPrune(t *testing.T) {
	in := map[string]any{
		"text":     "hi",
		"raw_text": map[string]any{"facets": []any{}},
		"x":        nil,
		"list":     []any{map[string]any{"banner_url": "u", "keep": 1.0}},
	}
	Prune(in)
	if _, ok := in["raw_text"]; ok {
		t.Error("raw_text not pruned")
	}
	if _, ok := in["x"]; ok {
		t.Error("null not pruned")
	}
	item := in["list"].([]any)[0].(map[string]any)
	if _, ok := item["banner_url"]; ok || item["keep"] != 1.0 {
		t.Errorf("nested prune wrong: %v", item)
	}
}

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/base/2/status/20":
			if r.URL.Query().Get("lang") != "en" {
				t.Errorf("missing lang: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"code":200,"status":{"id":"20"}}`))
		case "/base/2/status/404":
			_, _ = w.Write([]byte(`{"code":404,"message":"NOT_FOUND"}`)) // HTTP 200, code 404
		case "/base/2/empty":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("<html>"))
		}
	}))
	defer srv.Close()

	c, err := New(srv.URL+"/base/", "test", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	out, err := c.Get(ctx, "status/20", map[string][]string{"lang": {"en"}})
	if err != nil || out["status"].(map[string]any)["id"] != "20" {
		t.Fatalf("ok case: %v %v", out, err)
	}

	var apiErr *APIError
	if _, err := c.Get(ctx, "status/404", nil); !errors.As(err, &apiErr) || apiErr.Code != 404 {
		t.Errorf("embedded code: %v", err)
	}
	if out, err := c.Get(ctx, "empty", nil); err != nil || out["code"] != 204 {
		t.Errorf("204: %v %v", out, err)
	}
	if _, err := c.Get(ctx, "bad", nil); !errors.As(err, &apiErr) || apiErr.Code != 502 {
		t.Errorf("non-json: %v", err)
	}
}

func TestNewRejectsBadURL(t *testing.T) {
	for _, u := range []string{"", "ftp://x", "not a url", "https://"} {
		if _, err := New(u, "", time.Second); err == nil {
			t.Errorf("New(%q) expected error", u)
		}
	}
}
