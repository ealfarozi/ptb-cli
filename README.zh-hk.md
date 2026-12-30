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

`ptb` 讓你在終端機、腳本及 AI agent 中讀取 [PaperToBillion](https://papertobillion.com) 的數據：broker summary、Broker Screener、Broker Stalker、foreign flow（Foreign Investor 流向）、picks、Net Flow、指數、股票資料、公司行動，以至 Order Flow 及 Heatmap。

此 CLI 是 PTB 伺服器的公開客戶端。所有數據及計算都在伺服器上；會籍、token 餘額及收費與網頁版和 **Integrasi**（整合）選單（MCP）**完全相同**。

## 安裝

| 系統 | 指令 |
|---|---|
| macOS / Linux (Homebrew) | `brew install ealfarozi/tap/ptb` |
| Windows (Scoop) | `scoop bucket add ealfarozi https://github.com/ealfarozi/scoop-bucket` 然後 `scoop install ptb` |
| Docker | `docker run --rm -e PTB_API_KEY ghcr.io/ealfarozi/ptb account status` |
| Windows (ZIP) | 從 [Releases](https://github.com/ealfarozi/ptb-cli/releases/latest) 下載 `ptb_…_windows_amd64.zip`（WinGet 套件 `ealfarozi.ptb`：manifest 已提交至 microsoft/winget-pkgs，等待審批） |
| 手動 | 從 [Releases](https://github.com/ealfarozi/ptb-cli/releases) 下載，並與 `checksums.txt` 核對 |

驗證發佈簽署（可選，需要 [cosign](https://docs.sigstore.dev/)）：

```bash
cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig \
  --certificate-identity-regexp 'https://github.com/ealfarozi/ptb-cli/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
```

## 登入

```bash
ptb login
```

瀏覽器會開啟 PTB 登入頁面。照常登入（Discord、Google 或 passkey），然後按 **Setujui**（批准）。工作階段會儲存在系統 keychain 中。CLI 會顯示在 **Integrasi → Aplikasi terhubung**（整合 → 已連接的應用程式），可隨時在該處撤銷。

**伺服器、CI 或沒有瀏覽器的電腦：**在 **Integrasi → Keamanan → Buat API key**（整合 → 安全 → 建立 API key）建立 API key，然後：

```bash
export PTB_API_KEY=ptb_xxxxxxxx
```

切勿把 API key 寫在指令參數或設定檔中。

```bash
ptb whoami             # 帳戶及登入來源（等同 `ptb auth status`）
ptb account status     # 會籍及存取權限
ptb tokens balance     # token 餘額
ptb logout             # 刪除本機工作階段 + 在伺服器撤銷
```

`ptb login`、`ptb logout` 及 `ptb whoami` 是主要指令；`ptb auth login|logout|status` 群組是它們的別名。
自 v0.5.0 起 `ptb status` 已移除（以前是 `whoami` 的別名，與 `ptb auth status` 衝突）。

### 開發者模式（積分）

用於 PTB Developers API（以積分計費、按目錄收費、按方案限速）：

```bash
ptb login --api-key          # 貼上 Developers Console 的 ptbk_live_ key
ptb credits                  # 積分餘額
ptb api /stocks/BBCA/orderflow -Q tf=5m
ptb api /market/net-flow -Q sort=net_value -Q limit=20 -o json
ptb api -X POST /quota/estimate --data @batch.json   # 積分估算，免費
ptb api -X POST /batch --data @batch.json            # 會要求確認，自動 Idempotency-Key
```

`PTB_API_KEY=ptbk_live_…` 亦會啟用開發者模式。最近一次登入會成為預設模式；
`--as member` 或 `--as developer` 可強制指定模式。`ptb whoami` 會顯示目前的模式。

積分收費以 API 目錄為準：一般每次/每頁 1 積分（最多 1,000 行）；今日交易時段的成交數據（trades、Order Flow、Big Trade、volume profile、auction、flow summary、pressure）每次 5 積分；已結束交易時段的成交每頁 4 積分；`/market/eod` 每頁 10 積分；broker summary 每次 3 積分；304 回應與完整回應同樣收費。數據流（`--follow`、`ptb rt`）：`trades`/`orderflow`/`bigtrades`/`bookevents` 每秒 5 積分，`orderbook` 每秒 1 積分，`quote`/`index`/`picks` 每分鐘 1 積分，`heatmap`/`market` 每分鐘 5 積分；訂閱期間沒有數據的分鐘亦按每個頻道每隻股票每分鐘最少 1 積分收費；沒有訂閱的連線 15 分鐘後關閉。積分套餐（Starter、Builder、Scale、Business、Enterprise）及完整收費：https://developers.papertobillion.com/docs/pricing

開發者模式下，Workspace 數據指令、`watchlist`（查看/修改）、`alert`、`notifications`、`journal`、`episode`、`guide`、`screener` 及 `extreme-results` 會呼叫 PTB API v1（`/v1/me/*`、`/v1/guide`、`/v1/screener/brokers` 等），以 Developers 點數計費（會員功能每次 1 點，被拒呼叫 0；`guide` 免費）。存取權仍按 key 擁有人的會籍，修改數據仍需確認。開發者模式的 `screener`：範圍最多 92 日，另有 `--sort`、`--order`、`--min-avg-value`、`--all-instruments`；`--extreme` 只限會員。

## 數據指令

有效 Prime 會員免費：

| 指令 | 內容 |
|---|---|
| `ptb screener --from 2026-11-01 --to 2026-11-24 --broker YP` | Broker Screener |
| `ptb broker summary BBCA --from … --to …` | Broker summary |
| `ptb broker net-position BBCA --from … --to … [--group shark]` | 每日 broker 淨持倉 |
| `ptb broker inventory BBCA TLKM --from … --to … [--top 5]` | Broker inventory（亦可用 `BBCA,TLKM`） |
| `ptb broker activity AK --from … --to … [--side sell --sort value]` | 單一 broker 買入/賣出最多的股票 |
| `ptb broker stalker YP --from … --to … --limit 50` | Broker Stalker（單一 broker 的個股明細，與網頁版相同） |
| `ptb broker top [--type foreign] [--days 20] [--limit 10]` | 最活躍 broker：最近 1/5/20 個交易日買入 + 賣出金額最大；`--type foreign` = Foreign Broker（按股權歸屬） |
| `ptb broker foreign-list` | Foreign Broker 列表（按股權歸屬認定的外資券商，FOREIGN_BROKER 名單） |
| `ptb broker price BBCA` | 供 broker 分析用的每日、每週（`--interval 1w`）或每月（`--interval 1mo`）價格 |
| `ptb foreign-flow --from … --to …` | 全市場外資流向（Foreign Investor：每宗成交的投資者類型） |
| `ptb net-flow --sort haka`, `ptb net-flow BBCA TLKM`, `ptb net-flow --days 30` | Net Flow HAKA/HAKI（主動買入/主動賣出；可選擇只限指定股票代號）；`--days 30` 或 `--from`/`--to` = 多個交易日累計 |
| `ptb picks today` / `ptb picks history --result win` | Picks |
| `ptb most-active --by value`, `ptb bubbles`, `ptb index-ptb` | 市場數據 |
| `ptb index IHSG [--interval 1d]` | 指數 |
| `ptb premarket` | 開市前競價（IEP） |
| `ptb stock ADRO --full` | 股票資料 |
| `ptb corporate-action BBCA [--type BUYBACK]` | 公司行動 |
| `ptb scripless --mode top` / `ptb scripless --mode events --min-lots 100000` | Scripless |
| `ptb watchlist add BBCA TLKM` / `ptb watchlist remove BBCA` | 修改 Watchlist（等同網頁上的 ★，最多 200 隻股票）；會要求確認 |
| `ptb alert list` | Autopilot alert 列表、狀態及配額（最多 5 個啟用中） |
| `ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost` | 建立 Autopilot alert（price、big_trade、close_bars、delta、giveback、foreign_net = Foreign Investor 淨額、broker_net、thesis）。建立免費，**每次觸發通知收取 2 token**；必須加 `--accept-cost` |
| `ptb alert update <ID> --pause` / `--resume --accept-cost` / `--price …` | 暫停、重新啟用（每次通知 2 token，必須加 `--accept-cost`）或修改參數；會要求確認 |
| `ptb alert delete <ID>` | 刪除 alert（永久）；會要求確認 |
| `ptb notifications list --unread` / `ptb notifications read --all` | 鈴鐺通知及標記為已讀 |
| `ptb journal read summary --from … --to …` | 讀取交易 Journal（帳戶、交易、損益、episode、分析、筆記、playbook、檢討） |
| `ptb journal write create-note --data '{…}'` | 修改 Journal；一定會要求確認（用 `--yes` 略過），不會發出交易指令 |
| `ptb journal thesis list` / `save` / `close <ID>` | Journal 中的交易論點；`save` 及 `close` 會要求確認 |
| `ptb journal profile get` / `save --style swing --risk-pct 1` | 交易資料及 AI 分析師角色；`save` 會要求確認 |

有效 Prime 會員及 Lite 免費（包括今日時段）：

| 指令 | 內容 |
|---|---|
| `ptb account status`, `ptb tokens balance`, `ptb billing history` | 帳戶、token 餘額、token 使用記錄（90 日） |
| `ptb watchlist` | 查看你的 Watchlist |
| `ptb guide [功能]` | PTB 功能指南（用法、術語、token 費用） |
| `ptb tools list` / `ptb tools describe <tool>` | 所有工具及其存取權限和收費 |
| `ptb calendar --from 2026-12-01 --to 2026-12-31` | 印尼證券交易所（IDX）交易日曆：交易日、假期、時段、T+2 交收 |
| `ptb episode get --mode chart_cut` / `ptb episode reveal <ID> naik` | 以歷史數據練習讀圖的問答 |
| `ptb index-flow [IHSG] --step 60` | IHSG Order Flow：按時間區間統計的主動買入/賣出流向，加上 Big Trade（`--step` 1/5/10/30 秒只限今日，或 60–3600） |

Workspace 數據：有效 Prime 會員及職員免費；其他會員（Lite）**每次呼叫 1 token**，只在有數據時扣除（`orderbook` 對 Prime 及 Lite 免費）。毋須確認；扣除的 token 顯示於 stderr。歷史數據沒有時間限制（所有已儲存的日子），每次呼叫最多 1,000 行。

| 指令 | 內容 |
|---|---|
| `ptb quote BBCA` | 最新價格：last、變動、OHLC、成交量、成交額、ARA/ARB 上下限 |
| `ptb orderbook BBCA [--date …]` | Order book：各價位 bid/offer、排隊手數、imbalance |
| `ptb technical BBCA` | 技術解讀：趨勢、RSI、MACD、MA、支持/阻力 |
| `ptb performance BBCA --periods 1d,1w,1M` | 回報 1d、1w、1M、3M、6M、YTD |
| `ptb pressure BBCA` | 每分鐘買賣壓力 |
| `ptb compare BBCA BBRI --days 66` | 比較多隻股票：價格、資金流、回報、技術 |
| `ptb radar market\|anomaly`, `ptb radar technical --symbols BBCA,BBRI` | 市場、異常及技術雷達 |
| `ptb rankings --by net` | Trade Flow 排名：主動比率、淨額、成交額、Big Trade |
| `ptb movers` | 升幅及跌幅榜 |
| `ptb eod --date … [--cursor …]` | 單日全部股票 EOD，分頁（`meta.next_cursor` → `--cursor`） |
| `ptb quadrant --symbol BBCA` / `--broker YP` | 券商持倉圖（Stock/Broker Quadrant） |
| `ptb sectors sectors\|rotation\|contributors\|clusters` | 板塊、板塊輪動、IHSG 推動/拖累股、mover clusters |
| `ptb market-action action\|flow` | Market Action（IHSG、漲跌家數、每分鐘主動力度）或 Market Flow |
| `ptb index-activity IHSG LQ45` | 一次查看多個指數 |

**今日時段**會扣 token。已結束的時段免費，最多可回溯 5 個交易日（`--date`）；一般會員歷史數據沒有時間限制（每次呼叫最多 1,000 行），token 使用記錄 90 日：

| 指令 | 收費 |
|---|---|
| `ptb orderflow BBCA` | 每 1,000 筆未付費成交 1 token，最少 1 token（與網頁版 Play 相同） |
| `ptb volume-profile`, `ptb big-trades`, `ptb done-trades`, `ptb auction-hub`, `ptb book-events`（亦支援 `--date`） | 與 Order Flow 相同；已付費的成交不會再收費 |
| `ptb heatmap BBCA --minutes 30` | 每隻股票每分鐘 1 token |

即時數據於交易日 08:55–16:16 WIB 提供。所有工具及收費：`ptb tools list`。

## Token：確認、上限及免詢問執行

付費指令執行前，CLI 會向伺服器索取費用估算，然後詢問：

```text
$ ptb orderflow BBCA
ptb_get_orderflow BBCA 2026-11-25
Perkiraan biaya: 3 token · saldo 120 token
Lanjutkan? [y/N] y
…
Terpotong: 3 token · sisa 117 token
```

（以上為印尼文輸出範例：「估算費用：3 token · 餘額 120 token／繼續？／已扣：3 token · 剩餘 117 token」。使用 `--lang zh-hk` 時這些訊息會以繁體中文顯示。）

- `--yes`（`-y`）會直接繼續而不詢問。若估算未能確定（「最少 N token」，例如交易時段進行中的 Order Flow），`--yes` 必須同時加上 `--max-tokens N`；否則 CLI 拒絕執行（退出碼 2）。
- `--max-tokens N` 是**由伺服器執行**的上限：若估算超過 N，請求會在扣 token 前被拒絕（`BUDGET_EXCEEDED`，退出碼 5）。沒有 `--max-tokens` 時，上限就是已顯示的估算數字（「最少 N」的估算上限為 N），因此費用不會超過你同意的金額；若實際需要更多，請求會被拒絕且不扣 token，你可以用更大的 `--max-tokens` 重試。
- 若扣 token 後呼叫失敗，token 會**自動退還**（記錄在歷史中）。
- 網絡中斷後 CLI 重試？每個付費呼叫（以及每個 `ptb api` 呼叫，包括 GET）重試時都會帶同一個 `Idempotency-Key`，所以不會重複扣費。
- 只估算不扣費：`ptb billing estimate orderflow BBCA`。記錄：`ptb billing history`。

免互動腳本範例：

```bash
ptb orderflow BBCA --yes --max-tokens 10 --output json > bbca.json
```

## 供腳本及 AI agent 使用的輸出

`--output json|csv|ndjson` 會產生乾淨的 stdout，沒有顏色、spinner 或 banner；訊息會寫到 stderr。Agent 指南：`ptb agent instructions`。終端機摘要：`ptb help output` 及 `ptb help exit-codes`。

**機器合約（自 v0.5.0 起穩定）：**

- `-o json`：原樣輸出伺服器回應中的 `data`（只重新縮排；移除 `success` 外層）。
- `-o ndjson` / `-o csv`：`data` 中最大陣列的每個元素一行（若 `data` 不是陣列則為 `data` 本身）。這是衍生輸出，並非原樣傳遞。
- `-o table`：供人閱讀；格式可能改變，請勿解析。
- 使用 `-o json`/`ndjson` 時，錯誤會以單行 `{"error":{"code":"…","message":"…"}}` 寫到 **stderr**。
  `code` 是合約：伺服器代碼原樣傳遞（`NO_ACCESS`、`INSUFFICIENT_TOKENS`、`BUDGET_EXCEEDED`、…）；
  本機錯誤使用 `INVALID_ARGUMENT`、`AUTH_REQUIRED`、`TOKENS_REQUIRED`、`CANCELLED`、`NETWORK`、`ERROR`。
  `message` 是供人閱讀的文字（跟隨顯示語言，見[語言](#語言)），可能會改變。

**日期及範圍：**`--date YYYY-MM-DD` = 單一時段；`--from`/`--to` = 範圍；`--days N` = 截至今日（WIB）最近
N 個曆日範圍的簡寫（1–370；歷史數據沒有時間限制，但按經紀商/股票的每日數據每次請求最多 180 日；不可與 `--from/--to` 同用）。範圍會以 `from`/`to` 傳送到伺服器，
但 `ptb screener` 及 `ptb broker net-position` 除外（`startDate`/`endDate`）。意思不同的 flag 維持不變：
`heatmap --minutes`（最近幾分鐘的窗口）、`bubbles --window`、`scripless --period`、`broker top --days 1|5|20`（交易日）。

**股票列表：**`ptb book BBCA,TLKM` 等同 `ptb book BBCA TLKM`；亦適用於 `rt`、`net-flow`、
`broker inventory`、`watchlist add|remove`。`net-flow --symbols` 仍可作為已棄用的別名使用（stderr 會顯示警告）。

**驗證：**flag 的值會在傳送請求前檢查：數字（`--limit`、`--bars`、…）及其範圍、
日期 `YYYY-MM-DD`、時間 `HH:MM`，以及固定選項（`--tf`、`--sort`、…）。錯誤 = exit 2。各指令 `--limit` 的
預設值及上限見 `ptb <指令> --help`，例如 `most-active` 50（最多 1,000）、`net-flow` 20（最多 1,000）、
`screener` 100（最多 500）、`done-trades` 50（最多 1,000）、`broker top` 8（最多 20）。

| 退出碼 | 意思 |
|---|---|
| 0 | 成功 |
| 1 | 其他一般錯誤 |
| 2 | 參數/flag 錯誤（包括未知指令或 flag） |
| 3 | 需要登入 / 工作階段已過期 |
| 4 | 沒有存取權限（會籍未啟用） |
| 5 | token 不足、超過 `--max-tokens`，或付費指令需要 `--yes` |
| 6 | 已收市、歷史超出上限，或數據尚未提供 |
| 7 | 速率限制（每分鐘 120 個請求，同時 4 個）或相同請求仍在執行 |
| 8 | 網絡或伺服器 |
| 9 | 保留（未使用） |
| 10 | 已取消 |

## 外觀

```bash
ptb config set ui.theme light      # 或 dark
ptb config set ui.animations false
ptb config set ui.banner false
ptb --no-color …    ptb --plain …
ptb completion zsh > "${fpath[1]}/_ptb"   # 亦支援 bash、fish、powershell
```

會遵從 `NO_COLOR`。Banner 及動畫只會在互動式終端機中出現。

### 語言

CLI 訊息提供 Bahasa Indonesia、English、繁體中文（香港）、简体中文、한국어及日本語。

```bash
ptb --lang en account status       # id | en | zh-hk | zh-cn | ko | ja
export PTB_LANG=ja                 # 所有指令的預設語言
```

優先次序：全域 flag `--lang <id|en|zh-hk|zh-cn|ko|ja>`，然後是環境變數 `PTB_LANG`，再然後是作業系統 locale；若都不符合，則使用印尼文。語言不會改變機器輸出（`-o json|csv|ndjson`）或錯誤 `code`。

## 其他

- `ptb doctor` 檢查版本、登入及連線，不會顯示機密資料。
- `ptb update` / `ptb update check` 顯示最新版本及更新指令。
- 新版本提示：指令完成後，如有較新版本，ptb 會在 stderr 顯示一行提示（每 24 小時最多檢查一次，不傳送帳戶資料；json/csv/ndjson 輸出、非終端機及 CI 下不顯示）。可用 `ptb config set update_check false` 或 `PTB_NO_UPDATE_NOTIFIER=1` 關閉。
- 其他 profile：`--profile kantor` 或 `PTB_PROFILE=kantor`。

## 開發

```bash
go test ./...
go build -o ptb .
PTB_API_URL=http://localhost:8080/api/v2/mcp PTB_AUTH_URL=http://localhost:8080 ./ptb account status
```

發佈：push `vX.Y.Z` tag → GitHub Actions 執行 GoReleaser（多平台二進位檔、Sigstore 簽署的 checksum、SBOM、Homebrew formula，並向 microsoft/winget-pkgs 提交 WinGet manifest；manifest 獲批後才可安裝 WinGet 套件）。

以 Apache-2.0 授權。市場數據仍屬 PTB 及其供應商所有；此 CLI 不包含任何數據。
