// Package tools registers the FxEmbed-backed MCP tools.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denysvitali/x-mcp/internal/fxembed"
)

const (
	kindStatuses = "statuses"
	kindMedia    = "media"
	kindArticles = "articles"

	directionFollowers = "followers"
	directionFollowing = "following"
)

type postIn struct {
	Post string `json:"post" jsonschema:"post ID or URL"`
	Lang string `json:"lang,omitempty" jsonschema:"translate to this ISO 639-1 language (e.g. en)"`
}

type conversationIn struct {
	postIn

	Sort   string `json:"sort,omitempty" jsonschema:"reply ranking: likes (default) or recency"`
	Cursor string `json:"cursor,omitempty" jsonschema:"pagination cursor (cursor.bottom of previous page)"`
}

type repostsIn struct {
	Post   string `json:"post" jsonschema:"post ID or URL"`
	Count  int    `json:"count,omitempty" jsonschema:"page size, 1-100"`
	Cursor string `json:"cursor,omitempty" jsonschema:"pagination cursor"`
}

type profileIn struct {
	Handle string `json:"handle" jsonschema:"username, @username, id:<numeric id> or profile URL"`
	About  bool   `json:"about,omitempty" jsonschema:"include About Account info (country, join date, username changes)"`
}

type userPostsIn struct {
	Handle      string  `json:"handle" jsonschema:"username, @username, id:<numeric id> or profile URL"`
	Kind        string  `json:"kind,omitempty" jsonschema:"statuses (default), media or articles"`
	Count       int     `json:"count,omitempty" jsonschema:"page size, 1-100"`
	Cursor      string  `json:"cursor,omitempty" jsonschema:"pagination cursor"`
	WithReplies bool    `json:"with_replies,omitempty" jsonschema:"include replies (statuses only)"`
	Since       float64 `json:"since,omitempty" jsonschema:"only posts newer than this unix timestamp (statuses only)"`
	Lang        string  `json:"lang,omitempty" jsonschema:"translate to this ISO 639-1 language"`
}

type usersIn struct {
	Handle    string `json:"handle" jsonschema:"username, @username, id:<numeric id> or profile URL"`
	Direction string `json:"direction" jsonschema:"followers or following"`
	Count     int    `json:"count,omitempty" jsonschema:"page size, 1-100"`
	Cursor    string `json:"cursor,omitempty" jsonschema:"pagination cursor"`
}

type trendsIn struct {
	Count int `json:"count,omitempty" jsonschema:"number of trends, 1-50"`
}

// Register adds all tools to the server.
func Register(s *mcp.Server, c *fxembed.Client) {
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(true)}

	addTool(s, ro, "get_post", "Get a single X/Twitter post with author, stats, media, quote and poll.",
		func(ctx context.Context, in postIn) (*mcp.CallToolResult, any, error) {
			return postCall(ctx, c, in.Post, "status", "", langQuery(in.Lang))
		})

	addTool(s, ro, "get_thread", "Get the author's self-reply thread containing a post, unrolled in order.",
		func(ctx context.Context, in postIn) (*mcp.CallToolResult, any, error) {
			return postCall(ctx, c, in.Post, "thread", "", langQuery(in.Lang))
		})

	addTool(s, ro, "get_replies", "Get a post's thread plus replies from other users. Paginated.",
		func(ctx context.Context, in conversationIn) (*mcp.CallToolResult, any, error) {
			return postCall(ctx, c, in.Post, "conversation", "",
				q("lang", in.Lang, "ranking_mode", in.Sort, "cursor", in.Cursor))
		})

	addTool(s, ro, "list_reposters", "List users who reposted a post. Paginated.",
		func(ctx context.Context, in repostsIn) (*mcp.CallToolResult, any, error) {
			return postCall(ctx, c, in.Post, "status", "/reposts", pageQuery(in.Count, in.Cursor))
		})

	addTool(s, ro, "get_user", "Get an X/Twitter user profile (bio, counts, verification).",
		func(ctx context.Context, in profileIn) (*mcp.CallToolResult, any, error) {
			return userCall(ctx, c, in.Handle, "", q("about_account", btoa(in.About)))
		})

	addTool(s, ro, "list_user_posts", "List a user's recent posts, media posts or articles. Paginated.",
		func(ctx context.Context, in userPostsIn) (*mcp.CallToolResult, any, error) {
			kind := in.Kind
			if kind == "" {
				kind = kindStatuses
			}
			if kind != kindStatuses && kind != kindMedia && kind != kindArticles {
				return nil, nil, errors.New("kind must be statuses, media or articles")
			}
			v := q("count", itoa(in.Count), "cursor", in.Cursor, "lang", in.Lang)
			if kind == kindStatuses {
				if in.WithReplies {
					v.Set("with_replies", "1")
				}
				if in.Since > 0 {
					v.Set("since", strconv.FormatFloat(in.Since, 'f', -1, 64))
				}
			}
			return userCall(ctx, c, in.Handle, "/"+kind, v)
		})

	addTool(s, ro, "list_user_connections", "List a user's followers or followed accounts. Paginated.",
		func(ctx context.Context, in usersIn) (*mcp.CallToolResult, any, error) {
			if in.Direction != directionFollowers && in.Direction != directionFollowing {
				return nil, nil, errors.New("direction must be followers or following")
			}
			return userCall(ctx, c, in.Handle, "/"+in.Direction, pageQuery(in.Count, in.Cursor))
		})

	addTool(s, ro, "get_trends", "Get currently trending topics on X.",
		func(ctx context.Context, in trendsIn) (*mcp.CallToolResult, any, error) {
			return call(ctx, c, "trends", q("count", itoa(in.Count)))
		})
}

// addTool registers a handler, hiding the MCP closure boilerplate.
func addTool[T any](s *mcp.Server, ro *mcp.ToolAnnotations, name, desc string, h func(context.Context, T) (*mcp.CallToolResult, any, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc, Annotations: ro},
		func(ctx context.Context, _ *mcp.CallToolRequest, in T) (*mcp.CallToolResult, any, error) {
			return h(ctx, in)
		})
}

// postCall resolves a post reference and fetches {prefix}/{id}{suffix}.
func postCall(ctx context.Context, c *fxembed.Client, post, prefix, suffix string, v url.Values) (*mcp.CallToolResult, any, error) {
	id, err := fxembed.StatusID(post)
	if err != nil {
		return nil, nil, err
	}
	return call(ctx, c, prefix+"/"+id+suffix, v)
}

// userCall resolves a handle reference and fetches profile/{handle}{suffix}.
func userCall(ctx context.Context, c *fxembed.Client, handle, suffix string, v url.Values) (*mcp.CallToolResult, any, error) {
	h, err := fxembed.Handle(handle)
	if err != nil {
		return nil, nil, err
	}
	return call(ctx, c, "profile/"+h+suffix, v)
}

// call fetches, prunes and returns compact JSON as text content.
func call(ctx context.Context, c *fxembed.Client, path string, v url.Values) (*mcp.CallToolResult, any, error) {
	data, err := c.Get(ctx, path, v)
	if err != nil {
		return nil, nil, err
	}
	b, err := json.Marshal(fxembed.Prune(data))
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
}
