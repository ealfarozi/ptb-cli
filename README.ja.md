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

`ptb` は、ターミナル、スクリプト、AI agent から [PaperToBillion](https://papertobillion.com) のデータを読み取ります：broker summary、Broker Screener、Broker Stalker、foreign flow（Foreign Investor の資金フロー）、picks、Net Flow、指数、銘柄プロフィール、コーポレートアクション、さらに Order Flow と Heatmap まで。

この CLI は PTB サーバーの公開クライアントです。すべてのデータと計算はサーバー側にあり、メンバーシップ、token 残高、料金は Web 版および **Integrasi**（連携）メニュー（MCP）と**同じ**です。

## インストール

| システム | コマンド |
|---|---|
| macOS / Linux (Homebrew) | `brew install ealfarozi/tap/ptb` |
| Windows (Scoop) | `scoop bucket add ealfarozi https://github.com/ealfarozi/scoop-bucket` の後 `scoop install ptb` |
| Docker | `docker run --rm -e PTB_API_KEY ghcr.io/ealfarozi/ptb account status` |
| Windows (ZIP) | [Releases](https://github.com/ealfarozi/ptb-cli/releases/latest) から `ptb_…_windows_amd64.zip` をダウンロード（WinGet パッケージ `ealfarozi.ptb`：manifest を microsoft/winget-pkgs に提出済み、承認待ち） |
| 手動 | [Releases](https://github.com/ealfarozi/ptb-cli/releases) からダウンロードし、`checksums.txt` と照合 |

リリース署名の検証（任意、[cosign](https://docs.sigstore.dev/) が必要）：

```bash
cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig \
  --certificate-identity-regexp 'https://github.com/ealfarozi/ptb-cli/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
```

## ログイン

```bash
ptb login
```

ブラウザで PTB のログインページが開きます。いつも通りログイン（Discord、Google、または passkey）し、**Setujui**（承認）を押してください。セッションはシステムの keychain に保存されます。CLI は **Integrasi → Aplikasi terhubung**（連携 → 接続済みアプリ）に表示され、いつでもそこから取り消せます。

**サーバー、CI、ブラウザのないコンピューター：** **Integrasi → Keamanan → Buat API key**（連携 → セキュリティ → API key を作成）で API key を作成し、次を実行します：

```bash
export PTB_API_KEY=ptb_xxxxxxxx
```

API key をコマンド引数や設定ファイルに書かないでください。

```bash
ptb whoami             # アカウントとログイン元（`ptb auth status` と同じ）
ptb account status     # メンバーシップとアクセス権
ptb tokens balance     # token 残高
ptb logout             # ローカルセッションを削除 + サーバーで取り消し
```

`ptb login`、`ptb logout`、`ptb whoami` がメインのコマンドで、`ptb auth login|logout|status` グループはそのエイリアスです。
v0.5.0 以降、`ptb status` はなくなりました（以前は `whoami` のエイリアスで、`ptb auth status` と衝突していました）。

### デベロッパーモード（クレジット）

PTB Developers API 用（クレジット課金、カタログ料金、プランごとの rate limit）：

```bash
ptb login --api-key          # Developers Console の ptbk_live_ key を貼り付け
ptb credits                  # クレジット残高
ptb api /stocks/BBCA/orderflow -Q tf=5m
ptb api /market/net-flow -Q sort=net_value -Q limit=20 -o json
ptb api -X POST /quota/estimate --data @batch.json   # クレジット見積もり、無料
ptb api -X POST /batch --data @batch.json            # 確認を求める、Idempotency-Key は自動
```

`PTB_API_KEY=ptbk_live_…` でもデベロッパーモードが有効になります。最後のログインがデフォルトのモードになり、
`--as member` または `--as developer` でモードを強制できます。`ptb whoami` は有効なモードを表示します。

クレジット料金は API カタログに従います：通常は 1 回/1 ページ 1 クレジット（最大 1,000 行）、本日のセッションの約定データ（trades、Order Flow、Big Trade、volume profile、auction、flow summary、pressure）は 1 回 5 クレジット、終了したセッションの約定は 1 ページ 4 クレジット、`/market/eod` は 1 ページ 10 クレジット、broker summary は 1 回 3 クレジット、304 レスポンスも通常どおり課金されます。ストリーム（`--follow`、`ptb rt`）：`trades`/`orderflow`/`bigtrades`/`bookevents` は毎秒 5 クレジット、`orderbook` は毎秒 1 クレジット、`quote`/`index`/`picks` は毎分 1 クレジット、`heatmap`/`market` は毎分 5 クレジット。購読中はデータのない分もチャネル・銘柄ごとに毎分最低 1 クレジット。購読のない接続は 15 分後に切断されます。クレジットプラン（Starter、Builder、Scale、Business、Enterprise）と料金一覧：https://developers.papertobillion.com/docs/pricing

デベロッパーモードでは、Workspace データコマンド、`watchlist`（表示/変更）、`alert`、`notifications`、`journal`、`episode`、`guide`、`screener`、`extreme-results` が PTB API v1（`/v1/me/*`、`/v1/guide`、`/v1/screener/brokers` など）を呼び出し、Developers クレジットで課金されます（会員機能は 1 回 1 クレジット、拒否された呼び出しは 0、`guide` は無料）。アクセスは引き続き key 所有者のメンバーシップに従い、データの変更は引き続き確認を求めます。デベロッパーモードの `screener`：範囲は最大 92 日、`--sort`、`--order`、`--min-avg-value`、`--all-instruments` を追加；`--extreme` は会員のみ。

## データコマンド

有効な Prime メンバーは無料：

| コマンド | 内容 |
|---|---|
| `ptb screener --from 2026-11-01 --to 2026-11-24 --broker YP` | Broker Screener |
| `ptb broker summary BBCA --from … --to …` | Broker summary |
| `ptb broker net-position BBCA --from … --to … [--group shark]` | broker の日次ネットポジション |
| `ptb broker inventory BBCA TLKM --from … --to … [--top 5]` | Broker inventory（`BBCA,TLKM` も可） |
| `ptb broker activity AK --from … --to … [--side sell --sort value]` | 1 つの broker が最も多く買った/売った銘柄 |
| `ptb broker stalker YP --from … --to … --limit 50` | Broker Stalker（1 つの broker の銘柄別詳細、Web と同じ） |
| `ptb broker top [--type foreign] [--days 20] [--limit 10]` | 最も活発な broker：直近 1/5/20 営業日の買い + 売り金額が最大。`--type foreign` = Foreign Broker（所有者基準） |
| `ptb broker foreign-list` | Foreign Broker の一覧（所有者基準で外資系とされる証券会社、FOREIGN_BROKER リスト） |
| `ptb broker price BBCA` | broker 分析用の日次・週次（`--interval 1w`）・月次（`--interval 1mo`）価格 |
| `ptb foreign-flow --from … --to …` | 市場全体の外国人投資家フロー（Foreign Investor：各約定の投資家区分） |
| `ptb net-flow --sort haka`, `ptb net-flow BBCA TLKM`, `ptb net-flow --days 30` | Net Flow HAKA/HAKI（積極的買い/積極的売り。任意で銘柄コードに限定）。`--days 30` または `--from`/`--to` = 複数セッションの合計 |
| `ptb picks today` / `ptb picks history --result win` | Picks |
| `ptb most-active --by value`, `ptb bubbles`, `ptb index-ptb` | 市場データ |
| `ptb index IHSG [--interval 1d]` | 指数 |
| `ptb premarket` | 寄付き前（IEP） |
| `ptb stock ADRO --full` | 銘柄プロフィール |
| `ptb corporate-action BBCA [--type BUYBACK]` | コーポレートアクション |
| `ptb scripless --mode top` / `ptb scripless --mode events --min-lots 100000` | Scripless |
| `ptb watchlist add BBCA TLKM` / `ptb watchlist remove BBCA` | Watchlist の変更（Web の ★ と同じ、最大 200 銘柄）。確認を求める |
| `ptb alert list` | Autopilot alert の一覧、状態、枠（有効は最大 5 件） |
| `ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost` | Autopilot alert を作成（price、big_trade、close_bars、delta、giveback、foreign_net = Foreign Investor ネット、broker_net、thesis）。作成は無料、**通知が発生するたびに 2 token**。`--accept-cost` が必須 |
| `ptb alert update <ID> --pause` / `--resume --accept-cost` / `--price …` | 一時停止、再有効化（通知ごとに 2 token、`--accept-cost` 必須）、またはパラメータ変更。確認を求める |
| `ptb alert delete <ID>` | alert を削除（完全削除）。確認を求める |
| `ptb notifications list --unread` / `ptb notifications read --all` | ベル通知と既読化 |
| `ptb journal read summary --from … --to …` | トレード Journal を読む（口座、取引、損益、episode、分析、メモ、playbook、レビュー） |
| `ptb journal write create-note --data '{…}'` | Journal を変更。常に確認を求める（`--yes` でスキップ）、注文は送信しない |
| `ptb journal thesis list` / `save` / `close <ID>` | Journal のトレード仮説。`save` と `close` は確認を求める |
| `ptb journal profile get` / `save --style swing --risk-pct 1` | トレードプロフィールと AI アナリストのペルソナ。`save` は確認を求める |

有効な Prime メンバーと Lite は無料（本日のセッションを含む）：

| コマンド | 内容 |
|---|---|
| `ptb account status`, `ptb tokens balance`, `ptb billing history` | アカウント、token 残高、token 利用履歴（90 日） |
| `ptb watchlist` | 自分の Watchlist を見る |
| `ptb guide [機能]` | PTB 機能ガイド（使い方、用語、token コスト） |
| `ptb tools list` / `ptb tools describe <tool>` | すべてのツールとアクセス権・料金 |
| `ptb calendar --from 2026-12-01 --to 2026-12-31` | インドネシア証券取引所（IDX）の取引カレンダー：営業日、休場日、セッション時間、T+2 決済 |
| `ptb episode get --mode chart_cut` / `ptb episode reveal <ID> naik` | 過去データでチャートの読み方を練習するクイズ |
| `ptb index-flow [IHSG] --step 60` | IHSG Order Flow：時間区間ごとの積極的買い/売りのフローと Big Trade（`--step` 1/5/10/30 秒は本日のみ、または 60–3600） |

Workspace データ：有効な Prime 会員とスタッフは無料、その他の会員（Lite）は**1 回の呼び出しにつき 1 token**で、データが返されたときのみ差し引かれます（`orderbook` は Prime と Lite は無料）。確認なしで実行され、差し引かれた token は stderr に表示されます。履歴に期間の上限はなく（保存済みの全日）、1 回最大 1,000 行。

| コマンド | 内容 |
|---|---|
| `ptb quote BBCA` | 現在値：last、変化、OHLC、出来高、売買代金、ARA/ARB 値幅制限 |
| `ptb orderbook BBCA [--date …]` | Order book：価格ごとの bid/offer、待機ロット、imbalance |
| `ptb technical BBCA` | テクニカル分析：トレンド、RSI、MACD、MA、サポート/レジスタンス |
| `ptb performance BBCA --periods 1d,1w,1M` | リターン 1d、1w、1M、3M、6M、YTD |
| `ptb pressure BBCA` | 1 分ごとの買い対売りの圧力 |
| `ptb compare BBCA BBRI --days 66` | 複数銘柄を比較：価格、フロー、リターン、テクニカル |
| `ptb radar market\|anomaly`, `ptb radar technical --symbols BBCA,BBRI` | マーケット、アノマリー、テクニカルのレーダー |
| `ptb rankings --by net` | Trade Flow ランキング：アグレッシブ比率、ネット、売買代金、Big Trade |
| `ptb movers` | 値上がり・値下がり上位 |
| `ptb eod --date … [--cursor …]` | 1 日分の全銘柄 EOD、ページ単位（`meta.next_cursor` → `--cursor`） |
| `ptb quadrant --symbol BBCA` / `--broker YP` | ブローカーのポジションマップ（Stock/Broker Quadrant） |
| `ptb sectors sectors\|rotation\|contributors\|clusters` | セクター、セクターローテーション、IHSG の牽引/押し下げ銘柄、mover clusters |
| `ptb market-action action\|flow` | Market Action（IHSG、騰落数、1 分ごとのアグレッシブ度）または Market Flow |
| `ptb index-activity IHSG LQ45` | 複数の指数を一度に |

**本日のセッション**では token を消費します。終了したセッションは無料で、最大 5 営業日前まで（`--date`）。一般メンバーの履歴に期間の上限はなく（1 回最大 1,000 行）、token 利用履歴は 90 日です：

| コマンド | 料金 |
|---|---|
| `ptb orderflow BBCA` | 未払いの約定 1,000 件ごとに 1 token、最低 1 token（Web の Play と同じ） |
| `ptb volume-profile`, `ptb big-trades`, `ptb done-trades`, `ptb auction-hub`, `ptb book-events`（`--date` も可） | Order Flow と同じ。支払い済みの約定は再課金されない |
| `ptb heatmap BBCA --minutes 30` | 銘柄ごとに 1 分あたり 1 token |

リアルタイムデータは営業日の 08:55–16:16 WIB に提供されます。すべてのツールと料金：`ptb tools list`。

## Token：確認、上限、確認なしでの実行

有料コマンドを実行する前に、CLI はサーバーにコスト見積もりを問い合わせてから確認します：

```text
$ ptb orderflow BBCA
ptb_get_orderflow BBCA 2026-11-25
Perkiraan biaya: 3 token · saldo 120 token
Lanjutkan? [y/N] y
…
Terpotong: 3 token · sisa 117 token
```

（上はインドネシア語の出力例です：「見積もり：3 token · 残高 120 token／続行しますか？／消費：3 token · 残り 117 token」。`--lang ja` を使うとこれらのメッセージは日本語で表示されます。）

- `--yes`（`-y`）は確認なしでそのまま続行します。見積もりが確定していない場合（「最低 N token」、例：セッション中の Order Flow）、`--yes` には `--max-tokens N` の指定が必須で、ないと CLI は実行を拒否します（終了コード 2）。
- `--max-tokens N` は**サーバーが強制する**上限です：見積もりが N を超えると、token が消費される前にリクエストが拒否されます（`BUDGET_EXCEEDED`、終了コード 5）。`--max-tokens` がない場合は、表示済みの見積もりが上限になる（「最低 N」の見積もりなら上限は N）ため、承認した額を超えることはありません。さらに必要な場合は token を消費せずにリクエストが拒否されるので、より大きな `--max-tokens` で再実行できます。
- token 消費後に呼び出しが失敗した場合、token は**自動で返金**されます（履歴に記録）。
- ネットワークが切れて CLI がリトライした場合は？すべての有料呼び出し（および GET を含むすべての `ptb api` 呼び出し）は、リトライ時に同じ `Idempotency-Key` を送るため、二重課金はありません。
- 消費せずに見積もるだけ：`ptb billing estimate orderflow BBCA`。履歴：`ptb billing history`。

非対話スクリプトの例：

```bash
ptb orderflow BBCA --yes --max-tokens 10 --output json > bbca.json
```

## スクリプトと AI agent 向けの出力

`--output json|csv|ndjson` は色、spinner、banner のないクリーンな stdout を出力し、メッセージは stderr に出ます。agent 向けガイド：`ptb agent instructions`。ターミナルでの要約：`ptb help output` と `ptb help exit-codes`。

**マシン契約（v0.5.0 以降安定）：**

- `-o json`：サーバー応答の `data` をそのまま出力（インデントし直すだけで、`success` のエンベロープは除去）。
- `-o ndjson` / `-o csv`：`data` 内の最大の配列の要素ごとに 1 行（配列でなければ `data` 自体）。これは派生出力で、パススルーではありません。
- `-o table`：人間向け。形式は変わる可能性があるため、パースしないでください。
- `-o json`/`ndjson` でのエラーは、**stderr** に 1 行の `{"error":{"code":"…","message":"…"}}` として書き出されます。
  `code` が契約です：サーバーのコードはそのまま渡され（`NO_ACCESS`、`INSUFFICIENT_TOKENS`、`BUDGET_EXCEEDED`、…）、
  ローカルのエラーは `INVALID_ARGUMENT`、`AUTH_REQUIRED`、`TOKENS_REQUIRED`、`CANCELLED`、`NETWORK`、`ERROR` を使います。
  `message` は人間向けのテキスト（表示言語に従う。[言語](#言語)を参照）で、変わることがあります。

**日付と範囲：**`--date YYYY-MM-DD` = 1 セッション、`--from`/`--to` = 範囲、`--days N` = 本日（WIB）までの直近
N 暦日の範囲の省略形（1–370。履歴に期間の上限はありませんが、ブローカー/銘柄ごとの日次データは 1 リクエスト最大 180 日。`--from/--to` とは併用不可）。サーバーには範囲が `from`/`to` として送られますが、
`ptb screener` と `ptb broker net-position` は例外です（`startDate`/`endDate`）。意味の異なる flag はそのままです：
`heatmap --minutes`（直近数分のウィンドウ）、`bubbles --window`、`scripless --period`、`broker top --days 1|5|20`（営業日）。

**銘柄リスト：**`ptb book BBCA,TLKM` は `ptb book BBCA TLKM` と同じです。`rt`、`net-flow`、
`broker inventory`、`watchlist add|remove` にも当てはまります。`net-flow --symbols` は非推奨のエイリアスとして引き続き動作します（stderr に警告）。

**検証：**flag の値はリクエスト送信前にチェックされます：数値（`--limit`、`--bars`、…）とその範囲、
日付 `YYYY-MM-DD`、時刻 `HH:MM`、固定の選択肢（`--tf`、`--sort`、…）。不正なら exit 2。各コマンドの `--limit` の
デフォルトと上限は `ptb <コマンド> --help` にあります。例：`most-active` 50（最大 1,000）、`net-flow` 20（最大 1,000）、
`screener` 100（最大 500）、`done-trades` 50（最大 1,000）、`broker top` 8（最大 20）。

| 終了コード | 意味 |
|---|---|
| 0 | 成功 |
| 1 | その他の一般的なエラー |
| 2 | 引数/flag の誤り（未知のコマンドや flag を含む） |
| 3 | ログインが必要 / セッション期限切れ |
| 4 | アクセス権なし（メンバーシップが無効） |
| 5 | token 不足、`--max-tokens` 超過、または有料コマンドに `--yes` が必要 |
| 6 | 市場が閉まっている、履歴が上限を超えている、またはデータがまだない |
| 7 | rate limit（1 分あたり 120 リクエスト、同時 4 件）または同じリクエストがまだ実行中 |
| 8 | ネットワークまたはサーバー |
| 9 | 予約（未使用） |
| 10 | キャンセル |

## 表示

```bash
ptb config set ui.theme light      # または dark
ptb config set ui.animations false
ptb config set ui.banner false
ptb --no-color …    ptb --plain …
ptb completion zsh > "${fpath[1]}/_ptb"   # bash、fish、powershell も対応
```

`NO_COLOR` を尊重します。banner とアニメーションは対話型ターミナルでのみ表示されます。

### 言語

CLI のメッセージは Bahasa Indonesia、English、繁體中文（香港）、简体中文、한국어、日本語で利用できます。

```bash
ptb --lang en account status       # id | en | zh-hk | zh-cn | ko | ja
export PTB_LANG=ja                 # すべてのコマンドのデフォルト言語
```

優先順位：グローバル flag `--lang <id|en|zh-hk|zh-cn|ko|ja>`、次に環境変数 `PTB_LANG`、次に OS のロケール。どれにも一致しなければインドネシア語です。言語はマシン出力（`-o json|csv|ndjson`）やエラーの `code` を変えません。

## その他

- `ptb doctor` は秘密情報を表示せずに、バージョン、ログイン、接続を確認します。
- `ptb update` / `ptb update check` は最新バージョンと更新コマンドを表示します。
- 新バージョンの通知: コマンド終了後、より新しいリリースがあれば ptb が stderr に 1 行表示します（確認は 24 時間に最大 1 回、アカウント情報は送信しません。json/csv/ndjson 出力、端末以外、CI では表示しません）。`ptb config set update_check false` または `PTB_NO_UPDATE_NOTIFIER=1` で無効にできます。
- 別のプロフィール：`--profile kantor` または `PTB_PROFILE=kantor`。

## 開発

```bash
go test ./...
go build -o ptb .
PTB_API_URL=http://localhost:8080/api/v2/mcp PTB_AUTH_URL=http://localhost:8080 ./ptb account status
```

リリース：`vX.Y.Z` tag を push → GitHub Actions が GoReleaser を実行します（マルチ OS バイナリ、Sigstore 署名付き checksum、SBOM、Homebrew formula、microsoft/winget-pkgs への WinGet manifest 提出。WinGet パッケージは manifest の承認後にインストール可能になります）。

Apache-2.0 ライセンス。市場データは PTB およびその提供元に帰属し、この CLI にはデータは含まれていません。
