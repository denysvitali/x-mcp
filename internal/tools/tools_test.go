package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denysvitali/x-mcp/internal/fxembed"
)

func TestTools(t *testing.T) {
	var gotURL string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		_, _ = w.Write([]byte(`{"code":200,"status":{"id":"20","raw_text":{}}}`))
	}))
	defer api.Close()

	fx, err := fxembed.New(api.URL, "test", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "x-mcp", Version: "test"}, nil)
	Register(srv, fx)

	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()

	tl, err := cs.ListTools(ctx, nil)
	if err != nil || len(tl.Tools) != 8 {
		t.Fatalf("list tools: %d %v", len(tl.Tools), err)
	}

	cases := []struct {
		tool string
		args map[string]any
		url  string
	}{
		{"get_post", map[string]any{"post": "https://x.com/jack/status/20", "lang": "it"}, "/2/status/20?lang=it"},
		{"get_thread", map[string]any{"post": "20"}, "/2/thread/20"},
		{"get_replies", map[string]any{"post": "20", "sort": "recency"}, "/2/conversation/20?ranking_mode=recency"},
		{"list_reposters", map[string]any{"post": "https://x.com/jack/status/20", "count": 5, "cursor": "abc"}, "/2/status/20/reposts?count=5&cursor=abc"},
		{"get_user", map[string]any{"handle": "@jack", "about": true}, "/2/profile/jack?about_account=1"},
		{"list_user_posts", map[string]any{"handle": "jack", "kind": "media", "count": 5, "with_replies": true}, "/2/profile/jack/media?count=5"},
		{"list_user_posts", map[string]any{"handle": "jack", "count": 2, "with_replies": true, "since": 1700000000.5}, "/2/profile/jack/statuses?count=2&since=1700000000.5&with_replies=1"},
		{"list_user_connections", map[string]any{"handle": "jack", "direction": "following"}, "/2/profile/jack/following"},
		{"get_trends", map[string]any{}, "/2/trends"},
	}
	for _, c := range cases {
		gotURL = ""
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
		if err != nil || res.IsError {
			t.Errorf("%s: %v %+v", c.tool, err, res)
			continue
		}
		if gotURL != c.url {
			t.Errorf("%s: url %q, want %q", c.tool, gotURL, c.url)
		}
		txt := res.Content[0].(*mcp.TextContent).Text
		if !json.Valid([]byte(txt)) {
			t.Errorf("%s: invalid JSON: %s", c.tool, txt)
		}
		if strings.Contains(txt, "raw_text") {
			t.Errorf("%s: not pruned: %s", c.tool, txt)
		}
	}

	errCases := []struct {
		tool string
		args map[string]any
	}{
		{"get_post", map[string]any{"post": "not-an-id"}},
		{"list_user_connections", map[string]any{"handle": "jack", "direction": "x"}},
		{"list_user_connections", map[string]any{"handle": "bad handle", "direction": "following"}},
		{"list_user_posts", map[string]any{"handle": "jack", "kind": "videos"}},
	}
	for _, c := range errCases {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: c.tool, Arguments: c.args})
		if err != nil || !res.IsError {
			t.Errorf("%s %v: expected tool error, got %v %+v", c.tool, c.args, err, res)
		}
	}
}
