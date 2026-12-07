# x-mcp

Go MCP server (official `modelcontextprotocol/go-sdk`) wrapping the FxEmbed v2 API.

- Toolchain via `mise` (`mise.toml`); tasks: `build`, `test`, `lint`.
- `cmd/` cobra+viper CLI (env prefix `X_MCP_`). Logs go to stderr — stdout is the stdio transport.
- `internal/fxembed/` HTTP client, ID/handle parsing, response pruning.
- `internal/tools/` MCP tool registration. Keep tool descriptions short.
- API spec: `https://api.fxtwitter.com/2/openapi.json`. Endpoints marked "unavailable" (search, quotes, typeahead) are intentionally not exposed.
- Commit and push to `main` often. CI (`.github/workflows/ci.yml`) tests, then publishes a multi-arch image to `ghcr.io/denysvitali/x-mcp` (`edge` on main, semver on `v*` tags).
