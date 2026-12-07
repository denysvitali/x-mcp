# x-mcp 🐦

MCP server for X/Twitter, backed by the [FxEmbed API](https://docs.fxembed.com/api/introduction/). No X account or API key needed.

## Tools

| Tool | What it does |
|---|---|
| `get_post` | Single post (ID or URL) |
| `get_thread` | Author's self-thread, unrolled |
| `get_replies` | Thread + replies (paginated) |
| `list_reposters` | Who reposted a post |
| `get_user` | User profile |
| `list_user_posts` | User's posts / media / articles |
| `list_user_connections` | Followers / following |
| `get_trends` | Trending topics |

Responses are the FxEmbed JSON with noisy fields (`raw_text`, nulls, …) stripped. Paginated tools return `cursor.bottom`; pass it back as `cursor`.

## Install

```sh
go install github.com/denysvitali/x-mcp@latest
```

Or via Docker (`linux/amd64`, `linux/arm64`):

```sh
docker run -i --rm ghcr.io/denysvitali/x-mcp:edge
```

Claude Code:

```sh
claude mcp add x -- x-mcp
# or
claude mcp add x -- docker run -i --rm ghcr.io/denysvitali/x-mcp:edge
```

Tags: `edge` (main), `X.Y.Z` / `X.Y` (git tags `vX.Y.Z`), `sha-…`.

## Config

Flags, env (`X_MCP_*`) or `~/.config/x-mcp/config.yaml`:

```yaml
base-url: https://api.fxtwitter.com   # any FxEmbed instance
timeout: 30s
log-level: info
http: ""                              # e.g. ":8080" to serve Streamable HTTP instead of stdio
```

In HTTP mode, `/healthz` returns `200 ok` for probes.

e.g. `X_MCP_BASE_URL=https://my-fx.example.com x-mcp`

## Dev

```sh
mise install && mise run test && mise run lint
```
