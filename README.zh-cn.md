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

`ptb` 让你在终端、脚本和 AI agent 中读取 [PaperToBillion](https://papertobillion.com) 的数据：broker summary、Broker Screener、Broker Stalker、foreign flow（Foreign Investor 流向）、picks、Net Flow、指数、股票资料、公司行动，直到 Order Flow 和 Heatmap。

此 CLI 是 PTB 服务器的公开客户端。所有数据和计算都在服务器上；会员资格、token 余额和收费与网页版及 **Integrasi**（集成）菜单（MCP）**完全相同**。

## 安装

| 系统 | 命令 |
|---|---|
| macOS / Linux (Homebrew) | `brew install ealfarozi/tap/ptb` |
| Windows (Scoop) | `scoop bucket add ealfarozi https://github.com/ealfarozi/scoop-bucket` 然后 `scoop install ptb` |
| Docker | `docker run --rm -e PTB_API_KEY ghcr.io/ealfarozi/ptb account status` |
| Windows (ZIP) | 从 [Releases](https://github.com/ealfarozi/ptb-cli/releases/latest) 下载 `ptb_…_windows_amd64.zip`（WinGet 包 `ealfarozi.ptb`：manifest 已提交至 microsoft/winget-pkgs，等待审批） |
| 手动 | 从 [Releases](https://github.com/ealfarozi/ptb-cli/releases) 下载，并与 `checksums.txt` 核对 |

验证发布签名（可选，需要 [cosign](https://docs.sigstore.dev/)）：

```bash
cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig \
  --certificate-identity-regexp 'https://github.com/ealfarozi/ptb-cli/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
```

## 登录

```bash
ptb login
```

浏览器会打开 PTB 登录页面。照常登录（Discord、Google 或 passkey），然后点击 **Setujui**（批准）。会话保存在系统 keychain 中。CLI 会显示在 **Integrasi → Aplikasi terhubung**（集成 → 已连接的应用），可以随时在那里撤销。

**服务器、CI 或没有浏览器的电脑：**在 **Integrasi → Keamanan → Buat API key**（集成 → 安全 → 创建 API key）创建 API key，然后：

```bash
export PTB_API_KEY=ptb_xxxxxxxx
```

切勿把 API key 写在命令参数或配置文件中。

```bash
ptb whoami             # 账户和登录来源（等同 `ptb auth status`）
ptb account status     # 会员资格和访问权限
ptb tokens balance     # token 余额
ptb logout             # 删除本地会话 + 在服务器撤销
```

`ptb login`、`ptb logout` 和 `ptb whoami` 是主要命令；`ptb auth login|logout|status` 组是它们的别名。
自 v0.5.0 起 `ptb status` 已移除（以前是 `whoami` 的别名，与 `ptb auth status` 冲突）。

### 开发者模式（积分）

用于 PTB Developers API（按积分计费、按目录收费、按套餐限速）：

```bash
ptb login --api-key          # 粘贴 Developers Console 的 ptbk_live_ key
ptb credits                  # 积分余额
ptb api /stocks/BBCA/orderflow -Q tf=5m
ptb api /market/net-flow -Q sort=net_value -Q limit=20 -o json
ptb api -X POST /quota/estimate --data @batch.json   # 积分估算，免费
ptb api -X POST /batch --data @batch.json            # 会要求确认，自动 Idempotency-Key
```

`PTB_API_KEY=ptbk_live_…` 也会启用开发者模式。最近一次登录会成为默认模式；
`--as member` 或 `--as developer` 可强制指定模式。`ptb whoami` 会显示当前模式。

积分费率以 API 目录为准：一般每次/每页 1 积分（最多 1,000 行）；今日交易时段的成交数据（trades、Order Flow、Big Trade、volume profile、auction、flow summary、pressure）每次 5 积分；已结束交易时段的成交每页 4 积分；`/market/eod` 每页 10 积分；broker summary 每次 3 积分；304 响应与完整响应同样计费。数据流（`--follow`、`ptb rt`）：`trades`/`orderflow`/`bigtrades`/`bookevents` 每秒 5 积分，`orderbook` 每秒 1 积分，`quote`/`index`/`picks` 每分钟 1 积分，`heatmap`/`market` 每分钟 5 积分；订阅期间没有数据的分钟也按每个频道每只股票每分钟至少 1 积分计费；没有订阅的连接 15 分钟后关闭。积分套餐（Starter、Builder、Scale、Business、Enterprise）与完整费率：https://developers.papertobillion.com/docs/pricing

开发者模式下，Workspace 数据命令、`watchlist`（查看/修改）、`alert`、`notifications`、`journal`、`episode`、`guide`、`screener` 和 `extreme-results` 会调用 PTB API v1（`/v1/me/*`、`/v1/guide`、`/v1/screener/brokers` 等），按 Developers 点数计费（会员功能每次 1 点，被拒调用 0；`guide` 免费）。访问权限仍按 key 所有者的会员资格，修改数据仍需确认。开发者模式的 `screener`：范围最多 92 天，另有 `--sort`、`--order`、`--min-avg-value`、`--all-instruments`；`--extreme` 仅限会员。

## 数据命令

有效 Prime 会员免费：

| 命令 | 内容 |
|---|---|
| `ptb screener --from 2026-11-01 --to 2026-11-24 --broker YP` | Broker Screener |
| `ptb broker summary BBCA --from … --to …` | Broker summary |
| `ptb broker net-position BBCA --from … --to … [--group shark]` | 每日 broker 净持仓 |
| `ptb broker inventory BBCA TLKM --from … --to … [--top 5]` | Broker inventory（也可用 `BBCA,TLKM`） |
| `ptb broker activity AK --from … --to … [--side sell --sort value]` | 单个 broker 买入/卖出最多的股票 |
| `ptb broker stalker YP --from … --to … --limit 50` | Broker Stalker（单个 broker 的个股明细，与网页版相同） |
| `ptb broker top [--type foreign] [--days 20] [--limit 10]` | 最活跃 broker：最近 1/5/20 个交易日买入 + 卖出金额最大；`--type foreign` = Foreign Broker（按股权归属） |
| `ptb broker foreign-list` | Foreign Broker 列表（按股权归属认定的外资券商，FOREIGN_BROKER 名单） |
| `ptb broker price BBCA` | 用于 broker 分析的日线、周线（`--interval 1w`）或月线（`--interval 1mo`）价格 |
| `ptb foreign-flow --from … --to …` | 全市场外资流向（Foreign Investor：每笔成交的投资者类型） |
| `ptb net-flow --sort haka`, `ptb net-flow BBCA TLKM`, `ptb net-flow --days 30` | Net Flow HAKA/HAKI（主动买入/主动卖出；可选只限指定股票代码）；`--days 30` 或 `--from`/`--to` = 多个交易日累计 |
| `ptb picks today` / `ptb picks history --result win` | Picks |
| `ptb most-active --by value`, `ptb bubbles`, `ptb index-ptb` | 市场数据 |
| `ptb index IHSG [--interval 1d]` | 指数 |
| `ptb premarket` | 开盘前集合竞价（IEP） |
| `ptb stock ADRO --full` | 股票资料 |
| `ptb corporate-action BBCA [--type BUYBACK]` | 公司行动 |
| `ptb scripless --mode top` / `ptb scripless --mode events --min-lots 100000` | Scripless |
| `ptb watchlist add BBCA TLKM` / `ptb watchlist remove BBCA` | 修改 Watchlist（等同网页上的 ★，最多 200 只股票）；会要求确认 |
| `ptb alert list` | Autopilot alert 列表、状态和配额（最多 5 个启用中） |
| `ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost` | 创建 Autopilot alert（price、big_trade、close_bars、delta、giveback、foreign_net = Foreign Investor 净额、broker_net、thesis）。创建免费，**每次触发通知收取 2 token**；必须加 `--accept-cost` |
| `ptb alert update <ID> --pause` / `--resume --accept-cost` / `--price …` | 暂停、重新启用（每次通知 2 token，必须加 `--accept-cost`）或修改参数；会要求确认 |
| `ptb alert delete <ID>` | 删除 alert（永久）；会要求确认 |
| `ptb notifications list --unread` / `ptb notifications read --all` | 铃铛通知和标记为已读 |
| `ptb journal read summary --from … --to …` | 读取交易 Journal（账户、交易、盈亏、episode、分析、笔记、playbook、复盘） |
| `ptb journal write create-note --data '{…}'` | 修改 Journal；始终要求确认（用 `--yes` 跳过），不会下单 |
| `ptb journal thesis list` / `save` / `close <ID>` | Journal 中的交易论点；`save` 和 `close` 会要求确认 |
| `ptb journal profile get` / `save --style swing --risk-pct 1` | 交易档案和 AI 分析师角色；`save` 会要求确认 |

有效 Prime 会员和 Lite 免费（包括今日时段）：

| 命令 | 内容 |
|---|---|
| `ptb account status`, `ptb tokens balance`, `ptb billing history` | 账户、token 余额、token 使用记录（90 天） |
| `ptb watchlist` | 查看你的 Watchlist |
| `ptb guide [功能]` | PTB 功能指南（用法、术语、token 费用） |
| `ptb tools list` / `ptb tools describe <tool>` | 所有工具及其访问权限和收费 |
| `ptb calendar --from 2026-12-01 --to 2026-12-31` | 印尼证券交易所（IDX）交易日历：交易日、假期、时段、T+2 交收 |
| `ptb episode get --mode chart_cut` / `ptb episode reveal <ID> naik` | 用历史数据练习读图的问答 |
| `ptb index-flow [IHSG] --step 60` | IHSG Order Flow：按时间区间统计的主动买入/卖出流向，加上 Big Trade（`--step` 1/5/10/30 秒仅限今日，或 60–3600） |

Workspace 数据：有效 Prime 会员及员工免费；其他会员（Lite）**每次调用 1 token**，仅在返回数据时扣除（`orderbook` 对 Prime 和 Lite 免费）。无需确认；扣除的 token 显示在 stderr。历史数据无时间限制（所有已存储的日期），每次调用最多 1,000 行。

| 命令 | 内容 |
|---|---|
| `ptb quote BBCA` | 最新价格：last、涨跌、OHLC、成交量、成交额、ARA/ARB 涨跌停 |
| `ptb orderbook BBCA [--date …]` | Order book：各价位 bid/offer、排队手数、imbalance |
| `ptb technical BBCA` | 技术解读：趋势、RSI、MACD、MA、支撑/阻力 |
| `ptb performance BBCA --periods 1d,1w,1M` | 收益 1d、1w、1M、3M、6M、YTD |
| `ptb pressure BBCA` | 每分钟买卖压力 |
| `ptb compare BBCA BBRI --days 66` | 比较多只股票：价格、资金流、收益、技术 |
| `ptb radar market\|anomaly`, `ptb radar technical --symbols BBCA,BBRI` | 市场、异常和技术雷达 |
| `ptb rankings --by net` | Trade Flow 排名：主动比率、净额、成交额、Big Trade |
| `ptb movers` | 涨幅榜和跌幅榜 |
| `ptb eod --date … [--cursor …]` | 单日全部股票 EOD，分页（`meta.next_cursor` → `--cursor`） |
| `ptb quadrant --symbol BBCA` / `--broker YP` | 券商持仓图（Stock/Broker Quadrant） |
| `ptb sectors sectors\|rotation\|contributors\|clusters` | 板块、板块轮动、IHSG 拉动/拖累股、mover clusters |
| `ptb market-action action\|flow` | Market Action（IHSG、涨跌家数、每分钟主动力度）或 Market Flow |
| `ptb index-activity IHSG LQ45` | 一次查看多个指数 |

**今日时段**会扣 token。已结束的时段免费，最多可回溯 5 个交易日（`--date`）；一般会员历史数据无时间限制（每次调用最多 1,000 行），token 使用记录 90 天：

| 命令 | 收费 |
|---|---|
| `ptb orderflow BBCA` | 每 1,000 笔未付费成交 1 token，最少 1 token（与网页版 Play 相同） |
| `ptb volume-profile`, `ptb big-trades`, `ptb done-trades`, `ptb auction-hub`, `ptb book-events`（也支持 `--date`） | 与 Order Flow 相同；已付费的成交不会再收费 |
| `ptb heatmap BBCA --minutes 30` | 每只股票每分钟 1 token |

实时数据在交易日 08:55–16:16 WIB 提供。所有工具和收费：`ptb tools list`。

## Token：确认、上限和免询问运行

付费命令运行前，CLI 会向服务器请求费用估算，然后询问：

```text
$ ptb orderflow BBCA
ptb_get_orderflow BBCA 2026-11-25
Perkiraan biaya: 3 token · saldo 120 token
Lanjutkan? [y/N] y
…
Terpotong: 3 token · sisa 117 token
```

（以上为印尼文输出示例：“估算费用：3 token · 余额 120 token／继续？／已扣：3 token · 剩余 117 token”。使用 `--lang zh-cn` 时这些消息会以简体中文显示。）

- `--yes`（`-y`）直接继续而不询问。如果估算不确定（“最少 N token”，例如交易时段进行中的 Order Flow），`--yes` 必须同时加上 `--max-tokens N`；否则 CLI 拒绝运行（退出码 2）。
- `--max-tokens N` 是**由服务器强制执行**的上限：如果估算超过 N，请求会在扣 token 前被拒绝（`BUDGET_EXCEEDED`，退出码 5）。没有 `--max-tokens` 时，上限就是已显示的估算数字（“最少 N”的估算上限为 N），因此费用不会超过你同意的金额；如果实际需要更多，请求会被拒绝且不扣 token，你可以用更大的 `--max-tokens` 重试。
- 如果扣 token 后调用失败，token 会**自动退还**（记录在历史中）。
- 网络中断后 CLI 重试？每个付费调用（以及每个 `ptb api` 调用，包括 GET）重试时都会带同一个 `Idempotency-Key`，所以不会重复扣费。
- 只估算不扣费：`ptb billing estimate orderflow BBCA`。记录：`ptb billing history`。

非交互脚本示例：

```bash
ptb orderflow BBCA --yes --max-tokens 10 --output json > bbca.json
```

## 供脚本和 AI agent 使用的输出

`--output json|csv|ndjson` 会产生干净的 stdout，没有颜色、spinner 或 banner；消息写到 stderr。Agent 指南：`ptb agent instructions`。终端摘要：`ptb help output` 和 `ptb help exit-codes`。

**机器契约（自 v0.5.0 起稳定）：**

- `-o json`：原样输出服务器响应中的 `data`（只重新缩进；去掉 `success` 外层）。
- `-o ndjson` / `-o csv`：`data` 中最大数组的每个元素一行（如果 `data` 不是数组则为 `data` 本身）。这是派生输出，不是原样透传。
- `-o table`：供人阅读；格式可能变化，请勿解析。
- 使用 `-o json`/`ndjson` 时，错误会以单行 `{"error":{"code":"…","message":"…"}}` 写到 **stderr**。
  `code` 是契约：服务器代码原样透传（`NO_ACCESS`、`INSUFFICIENT_TOKENS`、`BUDGET_EXCEEDED`、…）；
  本地错误使用 `INVALID_ARGUMENT`、`AUTH_REQUIRED`、`TOKENS_REQUIRED`、`CANCELLED`、`NETWORK`、`ERROR`。
  `message` 是供人阅读的文本（跟随显示语言，见[语言](#语言)），可能会变化。

**日期和范围：**`--date YYYY-MM-DD` = 单个时段；`--from`/`--to` = 范围；`--days N` = 截至今日（WIB）最近
N 个自然日范围的简写（1–370；历史数据无时间限制，但按经纪商/股票的每日数据每次请求最多 180 天；不能与 `--from/--to` 同时使用）。范围以 `from`/`to` 发送到服务器，
但 `ptb screener` 和 `ptb broker net-position` 除外（`startDate`/`endDate`）。含义不同的 flag 保持不变：
`heatmap --minutes`（最近几分钟的窗口）、`bubbles --window`、`scripless --period`、`broker top --days 1|5|20`（交易日）。

**股票列表：**`ptb book BBCA,TLKM` 等同 `ptb book BBCA TLKM`；也适用于 `rt`、`net-flow`、
`broker inventory`、`watchlist add|remove`。`net-flow --symbols` 仍可作为已弃用的别名使用（stderr 会显示警告）。

**校验：**flag 的值会在发送请求前检查：数字（`--limit`、`--bars`、…）及其范围、
日期 `YYYY-MM-DD`、时间 `HH:MM`，以及固定选项（`--tf`、`--sort`、…）。错误 = exit 2。各命令 `--limit` 的
默认值和上限见 `ptb <命令> --help`，例如 `most-active` 50（最多 1,000）、`net-flow` 20（最多 1,000）、
`screener` 100（最多 500）、`done-trades` 50（最多 1,000）、`broker top` 8（最多 20）。

| 退出码 | 含义 |
|---|---|
| 0 | 成功 |
| 1 | 其他一般错误 |
| 2 | 参数/flag 错误（包括未知命令或 flag） |
| 3 | 需要登录 / 会话已过期 |
| 4 | 没有访问权限（会员资格未启用） |
| 5 | token 不足、超过 `--max-tokens`，或付费命令需要 `--yes` |
| 6 | 已收盘、历史超出上限，或数据尚未提供 |
| 7 | 速率限制（每分钟 120 个请求，同时 4 个）或相同请求仍在运行 |
| 8 | 网络或服务器 |
| 9 | 保留（未使用） |
| 10 | 已取消 |

## 外观

```bash
ptb config set ui.theme light      # 或 dark
ptb config set ui.animations false
ptb config set ui.banner false
ptb --no-color …    ptb --plain …
ptb completion zsh > "${fpath[1]}/_ptb"   # 也支持 bash、fish、powershell
```

遵循 `NO_COLOR`。Banner 和动画只在交互式终端中出现。

### 语言

CLI 消息提供 Bahasa Indonesia、English、繁體中文（香港）、简体中文、한국어和日本語。

```bash
ptb --lang en account status       # id | en | zh-hk | zh-cn | ko | ja
export PTB_LANG=ja                 # 所有命令的默认语言
```

优先顺序：全局 flag `--lang <id|en|zh-hk|zh-cn|ko|ja>`，然后是环境变量 `PTB_LANG`，再然后是操作系统 locale；如果都不匹配，则使用印尼语。语言不会改变机器输出（`-o json|csv|ndjson`）或错误 `code`。

## 其他

- `ptb doctor` 检查版本、登录和连接，不会显示机密信息。
- `ptb update` / `ptb update check` 显示最新版本和更新命令。
- 新版本提示：命令完成后，如有更新的版本，ptb 会在 stderr 输出一行提示（每 24 小时最多检查一次，不发送账户数据；json/csv/ndjson 输出、非终端和 CI 下不显示）。可用 `ptb config set update_check false` 或 `PTB_NO_UPDATE_NOTIFIER=1` 关闭。
- 其他 profile：`--profile kantor` 或 `PTB_PROFILE=kantor`。

## 开发

```bash
go test ./...
go build -o ptb .
PTB_API_URL=http://localhost:8080/api/v2/mcp PTB_AUTH_URL=http://localhost:8080 ./ptb account status
```

发布：push `vX.Y.Z` tag → GitHub Actions 运行 GoReleaser（多平台二进制文件、Sigstore 签名的 checksum、SBOM、Homebrew formula，并向 microsoft/winget-pkgs 提交 WinGet manifest；manifest 获批后才能安装 WinGet 包）。

采用 Apache-2.0 许可。市场数据仍归 PTB 及其供应商所有；此 CLI 不包含任何数据。
