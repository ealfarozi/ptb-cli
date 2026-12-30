**Bahasa / Language:** [Indonesia](README.md) · [English](README.en.md) · [繁體中文（香港）](README.zh-hk.md) · [简体中文](README.zh-cn.md) · [한국어](README.ko.md) · [日本語](README.ja.md)

# PTB CLI

```text
██████    ████████   ██████
██   ██      ██      ██   ██
██████       ██      ██████
██           ██      ██   ██
██           ██      ██   ██
██           ██      ██████
```

`ptb` reads [PaperToBillion](https://papertobillion.com) data from the terminal, scripts, and AI agents: broker summary, Broker Screener, Broker Stalker, foreign flow (Foreign Investor), picks, Net Flow, indices, stock profiles, corporate actions, all the way to Order Flow and Heatmap.

This CLI is a public client of the PTB server. All data and calculations live on the server; membership, token balance, and rates are **the same** as on the web and in the **Integrasi** (Integrations) menu (MCP).

## Install

| System | Command |
|---|---|
| macOS / Linux (Homebrew) | `brew install ealfarozi/tap/ptb` |
| Windows (Scoop) | `scoop bucket add ealfarozi https://github.com/ealfarozi/scoop-bucket` then `scoop install ptb` |
| Docker | `docker run --rm -e PTB_API_KEY ghcr.io/ealfarozi/ptb account status` |
| Windows (ZIP) | download `ptb_…_windows_amd64.zip` from [Releases](https://github.com/ealfarozi/ptb-cli/releases/latest) (WinGet package `ealfarozi.ptb`: manifest submitted to microsoft/winget-pkgs, awaiting approval) |
| Manual | download from [Releases](https://github.com/ealfarozi/ptb-cli/releases), verify against `checksums.txt` |

Verify the release signature (optional, requires [cosign](https://docs.sigstore.dev/)):

```bash
cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig \
  --certificate-identity-regexp 'https://github.com/ealfarozi/ptb-cli/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
```

## Sign in

```bash
ptb login
```

Your browser opens the PTB login page. Sign in as usual (Discord, Google, or passkey), then press **Setujui** (Approve). The session is stored in the system keychain. The CLI appears under **Integrasi → Aplikasi terhubung** (Integrations → Connected apps) and can be revoked there at any time.

**Servers, CI, or machines without a browser:** create an API key at **Integrasi → Keamanan → Buat API key** (Integrations → Security → Create API key), then:

```bash
export PTB_API_KEY=ptb_xxxxxxxx
```

Never put the API key in command arguments or a config file.

```bash
ptb whoami             # account and login source (same as `ptb auth status`)
ptb account status     # membership and access
ptb tokens balance     # token balance
ptb logout             # remove the local session + revoke it on the server
```

`ptb login`, `ptb logout`, and `ptb whoami` are the main commands; the `ptb auth login|logout|status` group is their alias.
Since v0.5.0 `ptb status` no longer exists (it used to alias `whoami` and clashed with `ptb auth status`).

### Developer mode (credits)

For the PTB Developers API (billed in credits, catalog rates, plan rate limits):

```bash
ptb login --api-key          # paste a ptbk_live_ key from the Developers Console
ptb credits                  # credit balance
ptb api /stocks/BBCA/orderflow -Q tf=5m
ptb api /market/net-flow -Q sort=net_value -Q limit=20 -o json
ptb api -X POST /quota/estimate --data @batch.json   # credit estimate, free
ptb api -X POST /batch --data @batch.json            # asks for confirmation, automatic Idempotency-Key
```

`PTB_API_KEY=ptbk_live_…` also enables developer mode. The most recent login becomes the default mode;
`--as member` or `--as developer` forces a mode. `ptb whoami` shows the active mode.

Credit rates follow the API catalog: generally 1 credit per hit/page (up to 1,000 rows); today's session trade data (trades, Order Flow, Big Trade, volume profile, auction, flow summary, pressure) 5 credits per hit; finished-session trades 4 credits per page; `/market/eod` 10 credits per page; broker summary 3 credits per hit; 304 responses are billed like full responses. Streams (`--follow`, `ptb rt`): `trades`/`orderflow`/`bigtrades`/`bookevents` 5 credits per second, `orderbook` 1 credit per second, `quote`/`index`/`picks` 1 credit per minute, `heatmap`/`market` 5 credits per minute, plus at least 1 credit per minute per channel per symbol for minutes without data while subscribed; a connection with no subscriptions closes after 15 minutes. Credit plans (Starter, Builder, Scale, Business, Enterprise) and full rates: https://developers.papertobillion.com/docs/pricing

In developer mode the Workspace data commands (see Data commands), `watchlist` (view/change), `alert`, `notifications`, `journal`, `episode`, `guide`, `screener`, and `extreme-results` call PTB API v1 (`/v1/me/*`, `/v1/guide`, `/v1/screener/brokers`, …) and are billed in Developers credits (member features 1 credit per call, refused calls 0; `guide` is free). Access still follows the key owner's membership, and data changes still ask for confirmation. `screener` in developer mode: range up to 92 days, plus `--sort`, `--order`, `--min-avg-value`, `--all-instruments`; `--extreme` is member-only.

## Data commands

Free for active Prime members:

| Command | Contents |
|---|---|
| `ptb screener --from 2026-11-01 --to 2026-11-24 --broker YP` | Broker Screener |
| `ptb broker summary BBCA --from … --to …` | Broker summary |
| `ptb broker net-position BBCA --from … --to … [--group shark]` | Daily broker net position |
| `ptb broker inventory BBCA TLKM --from … --to … [--top 5]` | Broker inventory (`BBCA,TLKM` also works) |
| `ptb broker activity AK --from … --to … [--side sell --sort value]` | Stocks most bought/sold by one broker |
| `ptb broker stalker YP --from … --to … --limit 50` | Broker Stalker (per-stock detail for one broker, same as the web) |
| `ptb broker top [--type foreign] [--days 20] [--limit 10]` | Most active brokers: largest buy + sell value over the last 1/5/20 trading days; `--type foreign` = Foreign Broker (by ownership) |
| `ptb broker foreign-list` | Foreign Broker list (securities firms classed foreign by ownership, FOREIGN_BROKER list) |
| `ptb broker price BBCA` | Daily, weekly (`--interval 1w`) or monthly (`--interval 1mo`) prices for broker analysis |
| `ptb foreign-flow --from … --to …` | Market-wide foreign flow (Foreign Investor: investor type on each trade) |
| `ptb net-flow --sort haka`, `ptb net-flow BBCA TLKM`, `ptb net-flow --days 30` | Net Flow HAKA/HAKI (aggressive buy/sell; optionally limited to stock codes); `--days 30` or `--from`/`--to` = sum of several sessions |
| `ptb picks today` / `ptb picks history --result win` | Picks |
| `ptb most-active --by value`, `ptb bubbles`, `ptb index-ptb` | Market data |
| `ptb index IHSG [--interval 1d]` | Indices |
| `ptb premarket` | Pre-opening (IEP) |
| `ptb stock ADRO --full` | Stock profile |
| `ptb corporate-action BBCA [--type BUYBACK]` | Corporate actions |
| `ptb scripless --mode top` / `ptb scripless --mode events --min-lots 100000` | Scripless |
| `ptb watchlist add BBCA TLKM` / `ptb watchlist remove BBCA` | Edit the Watchlist (same as ★ on the web, max 200 stocks); asks for confirmation |
| `ptb alert list` | Autopilot alerts, status, and quota (max 5 active) |
| `ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost` | Create an Autopilot alert (price, big_trade, close_bars, delta, giveback, foreign_net = Foreign Investor net, broker_net, thesis). Free to create, **2 tokens per triggered notification**; `--accept-cost` is required |
| `ptb alert update <ID> --pause` / `--resume --accept-cost` / `--price …` | Pause, reactivate (2 tokens per notification, `--accept-cost` required), or change parameters; asks for confirmation |
| `ptb alert delete <ID>` | Delete an alert (permanent); asks for confirmation |
| `ptb notifications list --unread` / `ptb notifications read --all` | Bell notifications and mark as read |
| `ptb journal read summary --from … --to …` | Read the trading Journal (accounts, transactions, P&L, episodes, analytics, notes, playbooks, reviews) |
| `ptb journal write create-note --data '{…}'` | Edit the Journal; always asks for confirmation (`--yes` to skip), never sends orders |
| `ptb journal thesis list` / `save` / `close <ID>` | Trading theses in the Journal; `save` and `close` ask for confirmation |
| `ptb journal profile get` / `save --style swing --risk-pct 1` | Trading profile & AI analyst persona; `save` asks for confirmation |

Free for active Prime members and Lite (including today's session):

| Command | Contents |
|---|---|
| `ptb account status`, `ptb tokens balance`, `ptb billing history` | Account, token balance, token usage history (90 days) |
| `ptb watchlist` | View your Watchlist |
| `ptb guide [feature]` | PTB feature guides (how to use, terms, token costs) |
| `ptb tools list` / `ptb tools describe <tool>` | All tools with their access and rates |
| `ptb calendar --from 2026-12-01 --to 2026-12-31` | IDX exchange calendar: trading days, holidays, session hours, T+2 settlement |
| `ptb episode get --mode chart_cut` / `ptb episode reveal <ID> naik` | Chart-reading practice quiz from historical data |
| `ptb index-flow [IHSG] --step 60` | IHSG Order Flow: aggressive buy/sell flow per time bucket plus Big Trade (`--step` 1/5/10/30 seconds for today only, or 60–3600) |

Workspace data: free for active Prime members and staff; other members (Lite) pay **1 token per call**, only when data is returned (`orderbook` is free for Prime and Lite). No confirmation; the tokens charged are shown on stderr. History has no time limit (every stored day), at most 1,000 rows per call.

| Command | Contents |
|---|---|
| `ptb quote BBCA` | Latest price: last, change, OHLC, volume, value, ARA/ARB limits |
| `ptb orderbook BBCA [--date …]` | Order book: bid/offer per price, lot queue, imbalance |
| `ptb technical BBCA` | Technical reading: trend, RSI, MACD, MA, support/resistance |
| `ptb performance BBCA --periods 1d,1w,1M` | Returns 1d, 1w, 1M, 3M, 6M, YTD |
| `ptb pressure BBCA` | Buy vs sell pressure per minute |
| `ptb compare BBCA BBRI --days 66` | Compare several stocks: price, flow, returns, technicals |
| `ptb radar market\|anomaly`, `ptb radar technical --symbols BBCA,BBRI` | Market, anomaly, and technical radar |
| `ptb rankings --by net` | Trade Flow rankings: aggression ratio, net, turnover, Big Trade |
| `ptb movers` | Top gainers and losers |
| `ptb eod --date … [--cursor …]` | EOD of all stocks for one day, paged (`meta.next_cursor` → `--cursor`) |
| `ptb quadrant --symbol BBCA` / `--broker YP` | Broker position map (Stock/Broker Quadrant) |
| `ptb sectors sectors\|rotation\|contributors\|clusters` | Sectors, sector rotation, IHSG leaders/laggards, mover clusters |
| `ptb market-action action\|flow` | Market Action (IHSG, breadth, aggression per minute) or Market Flow |
| `ptb index-activity IHSG LQ45` | Several indices at once |

Charges tokens for **today's session**. Finished sessions are free, up to 5 trading days back (`--date`); general member history has no time limit (at most 1,000 rows per call), token usage history 90 days:

| Command | Rate |
|---|---|
| `ptb orderflow BBCA` | 1 token per 1,000 unpaid trades, minimum 1 token (same as Play on the web) |
| `ptb volume-profile`, `ptb big-trades`, `ptb done-trades`, `ptb auction-hub`, `ptb book-events` (also `--date`) | same as Order Flow; already-paid trades are not billed again |
| `ptb heatmap BBCA --minutes 30` | 1 token per minute per stock |

Live data is available on trading days, 08:55–16:16 WIB. All tools and their rates: `ptb tools list`.

## Tokens: confirmation, limits, and running without prompts

Before a paid command runs, the CLI asks the server for a cost estimate and then prompts:

```text
$ ptb orderflow BBCA
ptb_get_orderflow BBCA 2026-11-25
Perkiraan biaya: 3 token · saldo 120 token
Lanjutkan? [y/N] y
…
Terpotong: 3 token · sisa 117 token
```

(Example output in Indonesian: "Estimated cost: 3 tokens · balance 120 tokens / Continue? / Charged: 3 tokens · 117 tokens left". With `--lang en` these messages appear in English.)

- `--yes` (`-y`) continues straight away without a prompt. If the estimate is not exact ("at least N tokens", e.g. Order Flow during a live session), `--yes` must be combined with `--max-tokens N`; without it the CLI refuses to run (exit code 2).
- `--max-tokens N` is a limit **enforced by the server**: if the estimate exceeds N, the request is rejected (`BUDGET_EXCEEDED`, exit code 5) before any token is charged. Without `--max-tokens`, the limit is the estimate already shown (for an "at least N" estimate, the limit is N), so the cost can never exceed what you approved; if it turns out to need more, the request is rejected without charging and you can retry with a larger `--max-tokens`.
- If a call fails after tokens were charged, the tokens are **refunded automatically** (recorded in the history).
- Network dropped and the CLI retries? Every paid call (and every `ptb api` call, GET included) carries the same `Idempotency-Key` when retried, so there is no double charge.
- Estimate without charging: `ptb billing estimate orderflow BBCA`. History: `ptb billing history`.

Non-interactive script example:

```bash
ptb orderflow BBCA --yes --max-tokens 10 --output json > bbca.json
```

## Output for scripts and AI agents

`--output json|csv|ndjson` produces clean stdout with no colors, spinners, or banners; messages go to stderr. Guide for agents: `ptb agent instructions`. Terminal summaries: `ptb help output` and `ptb help exit-codes`.

**Machine contract (stable since v0.5.0):**

- `-o json`: the `data` content of the server response as is (only re-indented; the `success` envelope is removed).
- `-o ndjson` / `-o csv`: one line per element of the largest array in `data` (or `data` itself if it is not an array). This is derived, not passthrough.
- `-o table`: for humans; its shape may change, do not parse it.
- Errors with `-o json`/`ndjson` are written to **stderr** as a single line `{"error":{"code":"…","message":"…"}}`.
  `code` is the contract: server codes are passed through as is (`NO_ACCESS`, `INSUFFICIENT_TOKENS`, `BUDGET_EXCEEDED`, …);
  local errors use `INVALID_ARGUMENT`, `AUTH_REQUIRED`, `TOKENS_REQUIRED`, `CANCELLED`, `NETWORK`, `ERROR`.
  `message` is human text (follows the display language, see [Language](#language)) and may change.

**Dates and ranges:** `--date YYYY-MM-DD` = one session; `--from`/`--to` = a range; `--days N` = shorthand for the range of
the last N calendar days up to today WIB (1–370; history has no time limit, but daily per-broker/stock data takes at most 180 days per request; cannot be combined with `--from/--to`). On the server the range is sent as
`from`/`to`, except for `ptb screener` and `ptb broker net-position` (`startDate`/`endDate`). Flags with a different meaning stay as they are:
`heatmap --minutes` (window of the last minutes), `bubbles --window`, `scripless --period`, `broker top --days 1|5|20` (trading days).

**Stock lists:** `ptb book BBCA,TLKM` is the same as `ptb book BBCA TLKM`; this also applies to `rt`, `net-flow`,
`broker inventory`, `watchlist add|remove`. `net-flow --symbols` still works as a deprecated alias (with a warning on stderr).

**Validation:** flag values are checked before the request is sent: numbers (`--limit`, `--bars`, …) and their ranges,
dates `YYYY-MM-DD`, times `HH:MM`, and fixed choices (`--tf`, `--sort`, …). Invalid = exit 2. The default and maximum
`--limit` of each command are in `ptb <command> --help`, e.g. `most-active` 50 (max 1,000), `net-flow` 20 (max 1,000),
`screener` 100 (max 500), `done-trades` 50 (max 1,000), `broker top` 8 (max 20).

| Exit code | Meaning |
|---|---|
| 0 | success |
| 1 | other general error |
| 2 | invalid argument/flag (including unknown commands or flags) |
| 3 | login required / session expired |
| 4 | no access (membership not active) |
| 5 | not enough tokens, exceeds `--max-tokens`, or a paid command needs `--yes` |
| 6 | market closed, history beyond the limit, or data not available yet |
| 7 | rate limit (120 requests/minute, 4 concurrent) or the same request is still running |
| 8 | network or server |
| 9 | reserved (unused) |
| 10 | cancelled |

## Appearance

```bash
ptb config set ui.theme light      # or dark
ptb config set ui.animations false
ptb config set ui.banner false
ptb --no-color …    ptb --plain …
ptb completion zsh > "${fpath[1]}/_ptb"   # also bash, fish, powershell
```

`NO_COLOR` is respected. The banner and animations only appear in interactive terminals.

### Language

CLI messages are available in Bahasa Indonesia, English, 繁體中文（香港）, 简体中文, 한국어, and 日本語.

```bash
ptb --lang en account status       # id | en | zh-hk | zh-cn | ko | ja
export PTB_LANG=ja                 # default language for every command
```

Order of precedence: the global flag `--lang <id|en|zh-hk|zh-cn|ko|ja>`, then the `PTB_LANG` env var, then the operating system locale; if nothing matches, Indonesian. The language does not change machine output (`-o json|csv|ndjson`) or error `code`s.

## Other

- `ptb doctor` checks the version, login, and connectivity without showing secrets.
- `ptb update` / `ptb update check` shows the latest version and the command to update.
- New-version notice: after a command finishes, ptb prints one line to stderr when a newer release exists (checked at most once per 24 hours, no account data sent; silent for json/csv/ndjson output, non-terminals, and CI). Turn it off with `ptb config set update_check false` or `PTB_NO_UPDATE_NOTIFIER=1`.
- Other profiles: `--profile kantor` or `PTB_PROFILE=kantor`.

## Development

```bash
go test ./...
go build -o ptb .
PTB_API_URL=http://localhost:8080/api/v2/mcp PTB_AUTH_URL=http://localhost:8080 ./ptb account status
```

Release: push a `vX.Y.Z` tag → GitHub Actions runs GoReleaser (multi-OS binaries, Sigstore-signed checksums, SBOM, Homebrew formula, and a WinGet manifest submission to microsoft/winget-pkgs; the WinGet package can only be installed once the manifest is approved).

Licensed under Apache-2.0. Market data remains the property of PTB and its providers; this CLI does not include any data.
