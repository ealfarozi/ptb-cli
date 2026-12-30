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
- `cmd/testdata/api_params.json` lists what each API endpoint reads. `api-sync.yml` compares it with the published API
  daily; `cmd/api_params_test.go` then checks every flag, choice, bound, help and README example.
  Update: `PTB_SPEC_URL=https://developers.papertobillion.com/openapi.json go test ./cmd -run TestAPIParamsAreCurrent -update-params`.
- `cmd/testdata/routes.txt` is recorded from the commands (`go test ./cmd -run TestRoutesFile -update-routes`), never
  edited by hand. The backend's CI reads it from `main` and fails when the server does not serve a route.
- `cmd/testdata/tools.json` lists every data command's parameters, recorded from `specs`
  (`go test ./cmd -run TestToolsFile -update-tools`). The backend's CI compares it with the MCP tools.
