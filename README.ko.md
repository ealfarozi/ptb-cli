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

`ptb`는 터미널, 스크립트, AI agent에서 [PaperToBillion](https://papertobillion.com) 데이터를 읽습니다: broker summary, Broker Screener, Broker Stalker, foreign flow(Foreign Investor 수급), picks, Net Flow, 지수, 종목 프로필, 기업 행위부터 Order Flow와 Heatmap까지.

이 CLI는 PTB 서버의 공개 클라이언트입니다. 모든 데이터와 계산은 서버에 있으며, 멤버십, token 잔액, 요금은 웹 및 **Integrasi**(연동) 메뉴(MCP)와 **동일**합니다.

## 설치

| 시스템 | 명령 |
|---|---|
| macOS / Linux (Homebrew) | `brew install ealfarozi/tap/ptb` |
| Windows (Scoop) | `scoop bucket add ealfarozi https://github.com/ealfarozi/scoop-bucket` 후 `scoop install ptb` |
| Docker | `docker run --rm -e PTB_API_KEY ghcr.io/ealfarozi/ptb account status` |
| Windows (ZIP) | [Releases](https://github.com/ealfarozi/ptb-cli/releases/latest)에서 `ptb_…_windows_amd64.zip` 다운로드 (WinGet 패키지 `ealfarozi.ptb`: manifest를 microsoft/winget-pkgs에 제출했으며 승인 대기 중) |
| 수동 | [Releases](https://github.com/ealfarozi/ptb-cli/releases)에서 다운로드 후 `checksums.txt`와 대조 |

릴리스 서명 검증(선택, [cosign](https://docs.sigstore.dev/) 필요):

```bash
cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig \
  --certificate-identity-regexp 'https://github.com/ealfarozi/ptb-cli/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
```

## 로그인

```bash
ptb login
```

브라우저가 PTB 로그인 페이지를 엽니다. 평소처럼 로그인(Discord, Google 또는 passkey)한 뒤 **Setujui**(승인)를 누르세요. 세션은 시스템 keychain에 저장됩니다. CLI는 **Integrasi → Aplikasi terhubung**(연동 → 연결된 앱)에 표시되며 언제든 그곳에서 해제할 수 있습니다.

**서버, CI 또는 브라우저가 없는 컴퓨터:** **Integrasi → Keamanan → Buat API key**(연동 → 보안 → API key 만들기)에서 API key를 만든 뒤:

```bash
export PTB_API_KEY=ptb_xxxxxxxx
```

API key를 명령 인수나 설정 파일에 쓰지 마세요.

```bash
ptb whoami             # 계정과 로그인 출처 (`ptb auth status`와 동일)
ptb account status     # 멤버십과 접근 권한
ptb tokens balance     # token 잔액
ptb logout             # 로컬 세션 삭제 + 서버에서 해제
```

`ptb login`, `ptb logout`, `ptb whoami`가 주 명령이며, `ptb auth login|logout|status` 그룹은 그 별칭입니다.
v0.5.0부터 `ptb status`는 없어졌습니다(이전에는 `whoami`의 별칭이었으나 `ptb auth status`와 충돌).

### 개발자 모드 (크레딧)

PTB Developers API용(크레딧 과금, 카탈로그 요금, 플랜별 rate limit):

```bash
ptb login --api-key          # Developers Console의 ptbk_live_ key 붙여넣기
ptb credits                  # 크레딧 잔액
ptb api /stocks/BBCA/orderflow -Q tf=5m
ptb api /market/net-flow -Q sort=net_value -Q limit=20 -o json
ptb api -X POST /quota/estimate --data @batch.json   # 크레딧 추정, 무료
ptb api -X POST /batch --data @batch.json            # 확인을 요청함, Idempotency-Key 자동
```

`PTB_API_KEY=ptbk_live_…`도 개발자 모드를 켭니다. 마지막 로그인이 기본 모드가 되며,
`--as member` 또는 `--as developer`로 모드를 강제할 수 있습니다. `ptb whoami`는 활성 모드를 보여 줍니다.

크레딧 요금은 API 카탈로그를 따릅니다: 보통 호출/페이지당 1 크레딧(최대 1,000행), 오늘 세션의 체결 데이터(trades, Order Flow, Big Trade, volume profile, auction, flow summary, pressure)는 호출당 5 크레딧, 종료된 세션의 체결은 페이지당 4 크레딧, `/market/eod`는 페이지당 10 크레딧, broker summary는 호출당 3 크레딧이며 304 응답도 일반 응답과 동일하게 과금됩니다. 스트림(`--follow`, `ptb rt`): `trades`/`orderflow`/`bigtrades`/`bookevents` 초당 5 크레딧, `orderbook` 초당 1 크레딧, `quote`/`index`/`picks` 분당 1 크레딧, `heatmap`/`market` 분당 5 크레딧, 구독 중 데이터가 없는 분에도 채널·종목별 분당 최소 1 크레딧. 구독이 없는 연결은 15분 후 종료됩니다. 크레딧 플랜(Starter, Builder, Scale, Business, Enterprise)과 전체 요금: https://developers.papertobillion.com/docs/pricing

개발자 모드에서는 Workspace 데이터 명령, `watchlist`(조회/변경), `alert`, `notifications`, `journal`, `episode`, `guide`, `screener`, `extreme-results`가 PTB API v1(`/v1/me/*`, `/v1/guide`, `/v1/screener/brokers` 등)을 호출하며 Developers 크레딧으로 과금됩니다(회원 기능은 호출당 1 크레딧, 거부된 호출 0, `guide`는 무료). 접근 권한은 여전히 key 소유자의 멤버십을 따르며, 데이터 변경은 여전히 확인을 요청합니다. 개발자 모드의 `screener`: 범위 최대 92일, `--sort`, `--order`, `--min-avg-value`, `--all-instruments` 추가; `--extreme`은 회원 전용.

## 데이터 명령

활성 Prime 멤버 무료:

| 명령 | 내용 |
|---|---|
| `ptb screener --from 2026-11-01 --to 2026-11-24 --broker YP` | Broker Screener |
| `ptb broker summary BBCA --from … --to …` | Broker summary |
| `ptb broker net-position BBCA --from … --to … [--group shark]` | 일별 broker 순포지션 |
| `ptb broker inventory BBCA TLKM --from … --to … [--top 5]` | Broker inventory (`BBCA,TLKM`도 가능) |
| `ptb broker activity AK --from … --to … [--side sell --sort value]` | 한 broker가 가장 많이 매수/매도한 종목 |
| `ptb broker stalker YP --from … --to … --limit 50` | Broker Stalker (한 broker의 종목별 상세, 웹과 동일) |
| `ptb broker top [--type foreign] [--days 20] [--limit 10]` | 가장 활발한 broker: 최근 1/5/20 거래일 매수 + 매도 금액 최대; `--type foreign` = Foreign Broker(소유 기준) |
| `ptb broker foreign-list` | Foreign Broker 목록(소유 기준 외국계 증권사, FOREIGN_BROKER 목록) |
| `ptb broker price BBCA` | broker 분석용 일간·주간(`--interval 1w`)·월간(`--interval 1mo`) 가격 |
| `ptb foreign-flow --from … --to …` | 시장 전체 외국인 수급(Foreign Investor: 각 체결의 투자자 유형) |
| `ptb net-flow --sort haka`, `ptb net-flow BBCA TLKM`, `ptb net-flow --days 30` | Net Flow HAKA/HAKI (공격적 매수/공격적 매도; 선택적으로 종목 코드 제한); `--days 30` 또는 `--from`/`--to` = 여러 세션 합산 |
| `ptb picks today` / `ptb picks history --result win` | Picks |
| `ptb most-active --by value`, `ptb bubbles`, `ptb index-ptb` | 시장 데이터 |
| `ptb index IHSG [--interval 1d]` | 지수 |
| `ptb premarket` | 장전 동시호가 (IEP) |
| `ptb stock ADRO --full` | 종목 프로필 |
| `ptb corporate-action BBCA [--type BUYBACK]` | 기업 행위 |
| `ptb scripless --mode top` / `ptb scripless --mode events --min-lots 100000` | Scripless |
| `ptb watchlist add BBCA TLKM` / `ptb watchlist remove BBCA` | Watchlist 변경 (웹의 ★과 동일, 최대 200종목); 확인을 요청함 |
| `ptb alert list` | Autopilot alert 목록, 상태, 할당량 (최대 5개 활성) |
| `ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost` | Autopilot alert 생성 (price, big_trade, close_bars, delta, giveback, foreign_net = Foreign Investor 순매수, broker_net, thesis). 생성은 무료, **알림이 발생할 때마다 2 token**; `--accept-cost` 필수 |
| `ptb alert update <ID> --pause` / `--resume --accept-cost` / `--price …` | 일시 중지, 재활성화(알림당 2 token, `--accept-cost` 필수) 또는 파라미터 변경; 확인을 요청함 |
| `ptb alert delete <ID>` | alert 삭제 (영구); 확인을 요청함 |
| `ptb notifications list --unread` / `ptb notifications read --all` | 벨 알림 및 읽음 표시 |
| `ptb journal read summary --from … --to …` | 트레이딩 Journal 읽기 (계좌, 거래, 손익, episode, 분석, 노트, playbook, 리뷰) |
| `ptb journal write create-note --data '{…}'` | Journal 변경; 항상 확인을 요청함(`--yes`로 건너뜀), 주문은 보내지 않음 |
| `ptb journal thesis list` / `save` / `close <ID>` | Journal의 트레이딩 논거; `save`와 `close`는 확인을 요청함 |
| `ptb journal profile get` / `save --style swing --risk-pct 1` | 트레이딩 프로필 & AI 애널리스트 페르소나; `save`는 확인을 요청함 |

활성 Prime 멤버와 Lite 무료(오늘 세션 포함):

| 명령 | 내용 |
|---|---|
| `ptb account status`, `ptb tokens balance`, `ptb billing history` | 계정, token 잔액, token 사용 내역 (90일) |
| `ptb watchlist` | 내 Watchlist 보기 |
| `ptb guide [기능]` | PTB 기능 가이드 (사용법, 용어, token 비용) |
| `ptb tools list` / `ptb tools describe <tool>` | 모든 도구와 접근 권한 및 요금 |
| `ptb calendar --from 2026-12-01 --to 2026-12-31` | 인도네시아 증권거래소(IDX) 거래 캘린더: 거래일, 휴장일, 세션 시간, T+2 결제 |
| `ptb episode get --mode chart_cut` / `ptb episode reveal <ID> naik` | 과거 데이터로 차트 읽기를 연습하는 퀴즈 |
| `ptb index-flow [IHSG] --step 60` | IHSG Order Flow: 시간 구간별 공격적 매수/매도 흐름과 Big Trade (`--step` 1/5/10/30초는 오늘만, 또는 60–3600) |

Workspace 데이터: 활성 Prime 회원과 스태프는 무료, 다른 회원(Lite)은 **호출당 1 token**이며 데이터가 반환될 때만 차감됩니다(`orderbook`은 Prime과 Lite 무료). 확인 없이 실행되며 차감된 token은 stderr에 표시됩니다. 기록 기간 제한 없음(저장된 모든 날), 호출당 최대 1,000행.

| 명령 | 내용 |
|---|---|
| `ptb quote BBCA` | 현재가: last, 변동, OHLC, 거래량, 거래대금, ARA/ARB 한도 |
| `ptb orderbook BBCA [--date …]` | Order book: 가격별 bid/offer, 대기 lot, imbalance |
| `ptb technical BBCA` | 기술적 분석: 추세, RSI, MACD, MA, 지지/저항 |
| `ptb performance BBCA --periods 1d,1w,1M` | 수익률 1d, 1w, 1M, 3M, 6M, YTD |
| `ptb pressure BBCA` | 분당 매수 대 매도 압력 |
| `ptb compare BBCA BBRI --days 66` | 여러 종목 비교: 가격, 흐름, 수익률, 기술 지표 |
| `ptb radar market\|anomaly`, `ptb radar technical --symbols BBCA,BBRI` | 시장, 이상 징후, 기술 레이더 |
| `ptb rankings --by net` | Trade Flow 순위: 공격 비율, 순매수, 거래대금, Big Trade |
| `ptb movers` | 상승/하락 상위 종목 |
| `ptb eod --date … [--cursor …]` | 하루 전체 종목 EOD, 페이지 단위 (`meta.next_cursor` → `--cursor`) |
| `ptb quadrant --symbol BBCA` / `--broker YP` | 브로커 포지션 맵 (Stock/Broker Quadrant) |
| `ptb sectors sectors\|rotation\|contributors\|clusters` | 섹터, 섹터 로테이션, IHSG 견인/압박 종목, mover clusters |
| `ptb market-action action\|flow` | Market Action (IHSG, 등락 종목 수, 분당 공격 강도) 또는 Market Flow |
| `ptb index-activity IHSG LQ45` | 여러 지수를 한 번에 |

**오늘 세션**에는 token이 차감됩니다. 종료된 세션은 무료이며 최대 5거래일 전까지(`--date`); 일반 멤버 히스토리는 기간 제한이 없으며(호출당 최대 1,000행), token 사용 내역은 90일입니다:

| 명령 | 요금 |
|---|---|
| `ptb orderflow BBCA` | 미결제 체결 1,000건당 1 token, 최소 1 token (웹의 Play와 동일) |
| `ptb volume-profile`, `ptb big-trades`, `ptb done-trades`, `ptb auction-hub`, `ptb book-events` (`--date`도 지원) | Order Flow와 동일; 이미 결제된 체결은 다시 청구되지 않음 |
| `ptb heatmap BBCA --minutes 30` | 종목당 분당 1 token |

실시간 데이터는 거래일 08:55–16:16 WIB에 제공됩니다. 모든 도구와 요금: `ptb tools list`.

## Token: 확인, 한도, 묻지 않고 실행

유료 명령이 실행되기 전에 CLI는 서버에 비용 추정을 요청한 뒤 묻습니다:

```text
$ ptb orderflow BBCA
ptb_get_orderflow BBCA 2026-11-25
Perkiraan biaya: 3 token · saldo 120 token
Lanjutkan? [y/N] y
…
Terpotong: 3 token · sisa 117 token
```

(위는 인도네시아어 출력 예시입니다: "예상 비용: 3 token · 잔액 120 token / 계속할까요? / 차감됨: 3 token · 남은 117 token". `--lang ko`를 쓰면 이 메시지가 한국어로 표시됩니다.)

- `--yes`(`-y`)는 묻지 않고 바로 진행합니다. 추정이 확정되지 않은 경우("최소 N token", 예: 세션 진행 중의 Order Flow) `--yes`에는 반드시 `--max-tokens N`을 함께 지정해야 하며, 없으면 CLI가 실행을 거부합니다(종료 코드 2).
- `--max-tokens N`은 **서버가 강제하는** 한도입니다: 추정이 N을 넘으면 token이 차감되기 전에 요청이 거부됩니다(`BUDGET_EXCEEDED`, 종료 코드 5). `--max-tokens`가 없으면 이미 표시된 추정치가 한도가 되므로("최소 N" 추정이면 한도는 N) 비용이 승인한 금액을 넘을 수 없습니다. 더 필요하다면 token 차감 없이 요청이 거부되고, 더 큰 `--max-tokens`로 다시 시도할 수 있습니다.
- token이 차감된 뒤 호출이 실패하면 token은 **자동으로 환불**됩니다(내역에 기록됨).
- 네트워크가 끊겨 CLI가 재시도하나요? 모든 유료 호출(그리고 GET을 포함한 모든 `ptb api` 호출)은 재시도 시 같은 `Idempotency-Key`를 보내므로 이중 차감이 없습니다.
- 차감 없이 추정만: `ptb billing estimate orderflow BBCA`. 내역: `ptb billing history`.

비대화형 스크립트 예:

```bash
ptb orderflow BBCA --yes --max-tokens 10 --output json > bbca.json
```

## 스크립트와 AI agent용 출력

`--output json|csv|ndjson`은 색상, spinner, banner 없는 깨끗한 stdout을 만들며, 메시지는 stderr로 갑니다. agent용 가이드: `ptb agent instructions`. 터미널 요약: `ptb help output`과 `ptb help exit-codes`.

**머신 계약 (v0.5.0부터 안정):**

- `-o json`: 서버 응답의 `data`를 그대로 출력합니다(들여쓰기만 다시 하며 `success` 봉투는 제거).
- `-o ndjson` / `-o csv`: `data` 안의 가장 큰 배열의 요소마다 한 줄(배열이 아니면 `data` 자체). 이는 파생 출력이며 그대로 전달하는 것이 아닙니다.
- `-o table`: 사람용이며 형식이 바뀔 수 있으니 파싱하지 마세요.
- `-o json`/`ndjson`에서 오류는 **stderr**에 한 줄 `{"error":{"code":"…","message":"…"}}`로 기록됩니다.
  `code`가 계약입니다: 서버 코드는 그대로 전달되며(`NO_ACCESS`, `INSUFFICIENT_TOKENS`, `BUDGET_EXCEEDED`, …),
  로컬 오류는 `INVALID_ARGUMENT`, `AUTH_REQUIRED`, `TOKENS_REQUIRED`, `CANCELLED`, `NETWORK`, `ERROR`를 씁니다.
  `message`는 사람용 텍스트(표시 언어를 따름, [언어](#언어) 참고)이며 바뀔 수 있습니다.

**날짜와 범위:** `--date YYYY-MM-DD` = 한 세션; `--from`/`--to` = 범위; `--days N` = 오늘(WIB)까지 최근
N 역일 범위의 축약형(1–370; 히스토리 기간 제한은 없지만 브로커/종목별 일별 데이터는 요청당 최대 180일; `--from/--to`와 함께 쓸 수 없음). 서버에는 범위가 `from`/`to`로 전송되며,
`ptb screener`와 `ptb broker net-position`만 예외입니다(`startDate`/`endDate`). 의미가 다른 flag는 그대로입니다:
`heatmap --minutes`(최근 몇 분의 창), `bubbles --window`, `scripless --period`, `broker top --days 1|5|20`(거래일).

**종목 목록:** `ptb book BBCA,TLKM`은 `ptb book BBCA TLKM`과 같습니다. `rt`, `net-flow`,
`broker inventory`, `watchlist add|remove`에도 적용됩니다. `net-flow --symbols`는 폐기 예정 별칭으로 계속 동작합니다(stderr에 경고).

**검증:** flag 값은 요청을 보내기 전에 검사됩니다: 숫자(`--limit`, `--bars`, …)와 그 범위,
날짜 `YYYY-MM-DD`, 시간 `HH:MM`, 고정 선택지(`--tf`, `--sort`, …). 잘못되면 exit 2. 명령별 `--limit`의 기본값과
상한은 `ptb <명령> --help`에 있습니다. 예: `most-active` 50(최대 1,000), `net-flow` 20(최대 1,000),
`screener` 100(최대 500), `done-trades` 50(최대 1,000), `broker top` 8(최대 20).

| 종료 코드 | 의미 |
|---|---|
| 0 | 성공 |
| 1 | 기타 일반 오류 |
| 2 | 잘못된 인수/flag (알 수 없는 명령이나 flag 포함) |
| 3 | 로그인 필요 / 세션 만료 |
| 4 | 접근 권한 없음 (멤버십 비활성) |
| 5 | token 부족, `--max-tokens` 초과, 또는 유료 명령에 `--yes` 필요 |
| 6 | 장 마감, 히스토리 한도 초과, 또는 데이터 미제공 |
| 7 | rate limit (분당 120 요청, 동시 4개) 또는 같은 요청이 아직 실행 중 |
| 8 | 네트워크 또는 서버 |
| 9 | 예약됨 (미사용) |
| 10 | 취소됨 |

## 화면

```bash
ptb config set ui.theme light      # 또는 dark
ptb config set ui.animations false
ptb config set ui.banner false
ptb --no-color …    ptb --plain …
ptb completion zsh > "${fpath[1]}/_ptb"   # bash, fish, powershell도 지원
```

`NO_COLOR`를 따릅니다. banner와 애니메이션은 대화형 터미널에서만 나타납니다.

### 언어

CLI 메시지는 Bahasa Indonesia, English, 繁體中文（香港）, 简体中文, 한국어, 日本語로 제공됩니다.

```bash
ptb --lang en account status       # id | en | zh-hk | zh-cn | ko | ja
export PTB_LANG=ja                 # 모든 명령의 기본 언어
```

우선순위: 전역 flag `--lang <id|en|zh-hk|zh-cn|ko|ja>`, 다음은 환경 변수 `PTB_LANG`, 그다음은 운영체제 locale이며, 어느 것도 맞지 않으면 인도네시아어입니다. 언어는 머신 출력(`-o json|csv|ndjson`)이나 오류 `code`를 바꾸지 않습니다.

## 기타

- `ptb doctor`는 비밀 정보를 보여 주지 않고 버전, 로그인, 연결을 점검합니다.
- `ptb update` / `ptb update check`는 최신 버전과 업데이트 명령을 보여 줍니다.
- 새 버전 알림: 명령이 끝난 뒤 더 새로운 릴리스가 있으면 ptb가 stderr에 한 줄을 출력합니다(24시간에 최대 한 번 확인, 계정 데이터 전송 없음; json/csv/ndjson 출력, 터미널이 아닌 환경, CI에서는 표시하지 않음). `ptb config set update_check false` 또는 `PTB_NO_UPDATE_NOTIFIER=1`로 끌 수 있습니다.
- 다른 프로필: `--profile kantor` 또는 `PTB_PROFILE=kantor`.

## 개발

```bash
go test ./...
go build -o ptb .
PTB_API_URL=http://localhost:8080/api/v2/mcp PTB_AUTH_URL=http://localhost:8080 ./ptb account status
```

릴리스: `vX.Y.Z` tag push → GitHub Actions가 GoReleaser를 실행합니다(멀티 OS 바이너리, Sigstore 서명 checksum, SBOM, Homebrew formula, 그리고 microsoft/winget-pkgs에 WinGet manifest 제출; WinGet 패키지는 manifest가 승인된 후에 설치할 수 있음).

Apache-2.0 라이선스. 시장 데이터는 PTB와 그 제공자의 소유이며, 이 CLI에는 데이터가 포함되어 있지 않습니다.
