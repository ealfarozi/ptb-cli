# Agent notes — ptb-cli

- The CLI is a thin client of the PTB member API `/api/v2/mcp/*` (same REST API the PTB MCP server
  uses). Never add analytics, pricing or entitlement logic here; the server decides.
- Data commands live in `cmd/data.go` (`specs`). Paths and query names must match the MCP server
  (`mcp/src/client.ts` in the backend repo). `cmd/data_test.go` guards them.
- Member data tools (`cmd/channel.go`, `/data/*`) mirror `mcp/src/datatools.ts`: no quote/confirm, the server
  charges at most 1 token and reports it in `X-PTB-Tokens-Charged` (shown on stderr). `dataSpec.Dev` is the `/v1`
  path used in developer mode; member features map to `/v1/me/*` via `devMemberPath` (`mcp/src/devtools.ts`).
- Path parameters (IDs, dates, symbols, brokers) are validated before any request (`validID`, `reSymbol`); never
  build a route from unchecked input. `cmd/channel_test.go` guards routes, validation, and confirmations.
- Paid commands: quote (`GET /quote`) → confirm (or `--yes`) → call with `max_tokens` and an
  `Idempotency-Key` → report `billing` on stderr. Keep stdout clean for `--output json|csv|ndjson`.
- Never print or log tokens or API keys. Secrets live in the OS keychain (`internal/auth`).
- `go test ./...` must pass on Linux, macOS and Windows (see `.github/workflows/ci.yml`).
- `cmd/testdata/api_params.json` lists what each API endpoint reads (from the published OpenAPI). When the API changes,
  update it in the same work: `cmd/api_params_test.go` then checks every flag, choice, bound, help and README example.
- Every member route the CLI calls is also listed in the backend repo (`cmd/api/testdata/cli_routes.txt`), whose CI
  fails when the server stops serving one. Add new routes there too.
