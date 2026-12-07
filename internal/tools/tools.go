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
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: ptr(true)}
	add := func(name, desc string) *mcp.Tool {
		return &mcp.Tool{Name: name, Description: desc, Annotations: ro}
	}

	mcp.AddTool(s, add("get_post", "Get a single X/Twitter post with author, stats, media, quote and poll."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in postIn) (*mcp.CallToolResult, any, error) {
			id, err := fxembed.StatusID(in.Post)
			if err != nil {
				return nil, nil, err
			}
			return call(ctx, c, "status/"+id, q("lang", in.Lang))
		})

	mcp.AddTool(s, add("get_thread", "Get the author's self-reply thread containing a post, unrolled in order."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in postIn) (*mcp.CallToolResult, any, error) {
			id, err := fxembed.StatusID(in.Post)
			if err != nil {
				return nil, nil, err
			}
			return call(ctx, c, "thread/"+id, q("lang", in.Lang))
		})

	mcp.AddTool(s, add("get_replies", "Get a post's thread plus replies from other users. Paginated."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in conversationIn) (*mcp.CallToolResult, any, error) {
			id, err := fxembed.StatusID(in.Post)
			if err != nil {
				return nil, nil, err
			}
			return call(ctx, c, "conversation/"+id, q("lang", in.Lang, "ranking_mode", in.Sort, "cursor", in.Cursor))
		})

	mcp.AddTool(s, add("list_reposters", "List users who reposted a post. Paginated."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in repostsIn) (*mcp.CallToolResult, any, error) {
			id, err := fxembed.StatusID(in.Post)
			if err != nil {
				return nil, nil, err
			}
			return call(ctx, c, "status/"+id+"/reposts", q("count", itoa(in.Count), "cursor", in.Cursor))
		})

	mcp.AddTool(s, add("get_user", "Get an X/Twitter user profile (bio, counts, verification)."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in profileIn) (*mcp.CallToolResult, any, error) {
			h, err := fxembed.Handle(in.Handle)
			if err != nil {
				return nil, nil, err
			}
			return call(ctx, c, "profile/"+h, q("about_account", btoa(in.About)))
		})

	mcp.AddTool(s, add("list_user_posts", "List a user's recent posts, media posts or articles. Paginated."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in userPostsIn) (*mcp.CallToolResult, any, error) {
			h, err := fxembed.Handle(in.Handle)
			if err != nil {
				return nil, nil, err
			}
			kind := in.Kind
			if kind == "" {
				kind = "statuses"
			}
			if kind != "statuses" && kind != "media" && kind != "articles" {
				return nil, nil, errors.New("kind must be statuses, media or articles")
			}
			v := q("count", itoa(in.Count), "cursor", in.Cursor, "lang", in.Lang)
			if kind == "statuses" {
				v = merge(v, q("with_replies", btoa(in.WithReplies)))
				if in.Since > 0 {
					v.Set("since", strconv.FormatFloat(in.Since, 'f', -1, 64))
				}
			}
			return call(ctx, c, "profile/"+h+"/"+kind, v)
		})

	mcp.AddTool(s, add("list_user_connections", "List a user's followers or followed accounts. Paginated."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in usersIn) (*mcp.CallToolResult, any, error) {
			h, err := fxembed.Handle(in.Handle)
			if err != nil {
				return nil, nil, err
			}
			if in.Direction != "followers" && in.Direction != "following" {
				return nil, nil, errors.New("direction must be followers or following")
			}
			return call(ctx, c, "profile/"+h+"/"+in.Direction, q("count", itoa(in.Count), "cursor", in.Cursor))
		})

	mcp.AddTool(s, add("get_trends", "Get currently trending topics on X."),
		func(ctx context.Context, _ *mcp.CallToolRequest, in trendsIn) (*mcp.CallToolResult, any, error) {
			return call(ctx, c, "trends", q("count", itoa(in.Count)))
		})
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
