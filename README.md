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

`ptb` membaca data [PaperToBillion](https://papertobillion.com) dari terminal, skrip, dan agen AI: broker summary, Broker Screener, Broker Stalker, foreign flow (Foreign Investor), picks, Net Flow, indeks, profil saham, aksi korporasi, sampai Order Flow dan Heatmap.

CLI ini klien publik dari server PTB. Semua data dan perhitungan ada di server; membership, saldo token, dan tarifnya **sama** dengan web dan menu **Integrasi** (MCP).

## Instalasi

| Sistem | Perintah |
|---|---|
| macOS / Linux (Homebrew) | `brew install ealfarozi/tap/ptb` |
| Windows (Scoop) | `scoop bucket add ealfarozi https://github.com/ealfarozi/scoop-bucket` lalu `scoop install ptb` |
| Docker | `docker run --rm -e PTB_API_KEY ghcr.io/ealfarozi/ptb account status` |
| Windows (ZIP) | unduh `ptb_…_windows_amd64.zip` dari [Releases](https://github.com/ealfarozi/ptb-cli/releases/latest) (paket WinGet `ealfarozi.ptb`: manifest sudah diajukan ke microsoft/winget-pkgs, menunggu persetujuan) |
| Manual | unduh dari [Releases](https://github.com/ealfarozi/ptb-cli/releases), cocokkan `checksums.txt` |

Verifikasi tanda tangan rilis (opsional, butuh [cosign](https://docs.sigstore.dev/)):

```bash
cosign verify-blob --certificate checksums.txt.pem --signature checksums.txt.sig \
  --certificate-identity-regexp 'https://github.com/ealfarozi/ptb-cli/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
```

## Masuk

```bash
ptb login
```

Browser membuka halaman login PTB. Login seperti biasa (Discord, Google, atau passkey), lalu tekan **Setujui**. Sesi disimpan di keychain sistem. CLI tampil di **Integrasi → Aplikasi terhubung** dan bisa dicabut dari sana kapan saja.

**Server, CI, atau komputer tanpa browser:** buat API key di **Integrasi → Keamanan → Buat API key**, lalu:

```bash
export PTB_API_KEY=ptb_xxxxxxxx
```

Jangan tulis API key di argumen perintah atau file config.

```bash
ptb whoami             # akun dan sumber login (sama dengan `ptb auth status`)
ptb account status     # membership dan akses
ptb tokens balance     # saldo token
ptb logout             # hapus sesi lokal + cabut di server
```

`ptb login`, `ptb logout`, dan `ptb whoami` adalah perintah utama; grup `ptb auth login|logout|status` adalah aliasnya.
Sejak v0.5.0 `ptb status` tidak ada lagi (dulu alias `whoami`, bentrok dengan `ptb auth status`).

### Mode developer (Kredit)

Untuk PTB Developers API (tagihan Kredit, tarif katalog, rate limit paket):

```bash
ptb login --api-key          # tempel key ptbk_live_ dari Console Developers
ptb credits                  # saldo Kredit
ptb api /stocks/BBCA/orderflow -Q tf=5m
ptb api /market/net-flow -Q sort=net_value -Q limit=20 -o json
ptb api -X POST /quota/estimate --data @batch.json   # perkiraan Kredit, gratis
ptb api -X POST /batch --data @batch.json            # minta konfirmasi, Idempotency-Key otomatis
```

`PTB_API_KEY=ptbk_live_…` juga mengaktifkan mode developer. Login terakhir menjadi mode bawaan;
`--as member` atau `--as developer` memaksa mode. `ptb whoami` menampilkan mode yang aktif.

Tarif Kredit mengikuti katalog API: umumnya 1 Kredit per hit/halaman (maks 1.000 baris); data trade sesi hari ini (trades, Order Flow, Big Trade, volume profile, auction, flow summary, pressure) 5 Kredit per hit; trade sesi selesai 4 Kredit per halaman; `/market/eod` 10 Kredit per halaman; broker summary 3 Kredit per hit; respons 304 ditagih seperti respons penuh. Stream (`--follow`, `ptb rt`): `trades`/`orderflow`/`bigtrades`/`bookevents` 5 Kredit per detik, `orderbook` 1 Kredit per detik, `quote`/`index`/`picks` 1 Kredit per menit, `heatmap`/`market` 5 Kredit per menit, plus minimal 1 Kredit per menit per channel per saham untuk menit tanpa data selama berlangganan; koneksi tanpa langganan ditutup setelah 15 menit. Paket Kredit (Starter, Builder, Scale, Business, Enterprise) dan tarif lengkap: https://developers.papertobillion.com/docs/pricing

Dengan mode developer, perintah data Workspace (bagian Perintah data), `watchlist` (lihat/ubah), `alert`, `notifications`, `journal`, `episode`, `guide`, `screener`, dan `extreme-results` memanggil PTB API v1 (`/v1/me/*`, `/v1/guide`, `/v1/screener/brokers`, …) dan ditagih Kredit Developers (fitur member 1 Kredit per panggilan, panggilan yang ditolak 0; `guide` gratis). Akses tetap mengikuti membership pemilik key, dan perubahan data tetap minta konfirmasi. `screener` di mode developer: rentang maks 92 hari, plus `--sort`, `--order`, `--min-avg-value`, `--all-instruments`; `--extreme` hanya untuk member.

## Perintah data

Gratis untuk member Prime aktif:

| Perintah | Isi |
|---|---|
| `ptb screener --from 2026-11-01 --to 2026-11-24 --broker YP` | Broker Screener |
| `ptb broker summary BBCA --from … --to …` | Broker summary |
| `ptb broker net-position BBCA --from … --to … [--group shark]` | Posisi bersih broker per hari |
| `ptb broker inventory BBCA TLKM --from … --to … [--top 5]` | Inventory broker (`BBCA,TLKM` juga boleh) |
| `ptb broker activity AK --from … --to … [--side sell --sort value]` | Saham yang paling dibeli/dijual satu broker |
| `ptb broker stalker YP --from … --to … --limit 50` | Broker Stalker (detail saham satu broker, sama dengan web) |
| `ptb broker top [--type foreign] [--days 20] [--limit 10]` | Broker teraktif: nilai beli + jual terbesar 1/5/20 hari bursa terakhir; `--type foreign` = Foreign Broker (menurut kepemilikan) |
| `ptb broker foreign-list` | Daftar Foreign Broker (sekuritas asing menurut kepemilikan, daftar FOREIGN_BROKER) |
| `ptb broker price BBCA` | Harga harian, mingguan (`--interval 1w`) atau bulanan (`--interval 1mo`) untuk analisa broker |
| `ptb foreign-flow --from … --to …` | Foreign flow seluruh pasar (Foreign Investor: tipe investor di tiap transaksi) |
| `ptb net-flow --sort haka`, `ptb net-flow BBCA TLKM`, `ptb net-flow --days 30` | Net Flow HAKA/HAKI (opsional dibatasi ke kode saham); `--days 30` atau `--from`/`--to` = akumulasi beberapa sesi |
| `ptb picks today` / `ptb picks history --result win` | Picks |
| `ptb most-active --by value`, `ptb bubbles`, `ptb index-ptb` | Data pasar |
| `ptb index IHSG [--interval 1d]` | Indeks |
| `ptb premarket` | Pre-opening (IEP) |
| `ptb stock ADRO --full` | Profil saham |
| `ptb corporate-action BBCA [--type BUYBACK]` | Aksi korporasi |
| `ptb scripless --mode top` / `ptb scripless --mode events --min-lots 100000` | Scripless |
| `ptb watchlist add BBCA TLKM` / `ptb watchlist remove BBCA` | Ubah Watchlist (sama dengan ★ di web, maks 200 saham); minta konfirmasi |
| `ptb alert list` | Daftar alert Autopilot, status, dan kuota (maks 5 aktif) |
| `ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost` | Buat alert Autopilot (price, big_trade, close_bars, delta, giveback, foreign_net = net Foreign Investor, broker_net, thesis). Gratis dibuat, **2 token per notifikasi terpicu**; wajib `--accept-cost` |
| `ptb alert update <ID> --pause` / `--resume --accept-cost` / `--price …` | Jeda, aktifkan lagi (2 token per notifikasi, wajib `--accept-cost`), atau ubah parameter; minta konfirmasi |
| `ptb alert delete <ID>` | Hapus alert (permanen); minta konfirmasi |
| `ptb notifications list --unread` / `ptb notifications read --all` | Notifikasi lonceng dan tandai dibaca |
| `ptb episode get --mode chart_cut` / `ptb episode reveal <ID> naik` | Kuis latihan membaca chart dari data historis (khusus Prime) |
| `ptb journal read summary --from … --to …` | Baca Jurnal trading (akun, transaksi, P&L, episode, analitik, catatan, playbook, review) |
| `ptb journal write create-note --data '{…}'` | Ubah Jurnal; selalu minta konfirmasi (`--yes` untuk lewati), tidak mengirim order |
| `ptb journal thesis list` / `save` / `close <ID>` | Tesis trading di Jurnal; `save` dan `close` minta konfirmasi |
| `ptb journal profile get` / `save --style swing --risk-pct 1` | Profil trading & persona analis AI; `save` minta konfirmasi |

Gratis untuk member Prime aktif dan Lite (termasuk sesi hari ini):

| Perintah | Isi |
|---|---|
| `ptb account status`, `ptb tokens balance`, `ptb billing history` | Akun, saldo token, riwayat pemakaian token (90 hari) |
| `ptb watchlist` | Lihat Watchlist kamu |
| `ptb guide [fitur]` | Panduan fitur PTB (cara pakai, istilah, biaya token) |
| `ptb tools list` / `ptb tools describe <tool>` | Semua tool dengan akses dan tarifnya |
| `ptb calendar --from 2026-12-01 --to 2026-12-31` | Kalender bursa BEI: hari bursa, libur, jam sesi, settlement T+2 |
| `ptb index-flow [IHSG] --step 60` | Order Flow IHSG: aliran beli/jual agresif per bucket waktu plus Big Trade (`--step` 1/5/10/30 detik khusus hari ini, atau 60–3600) |

Data Workspace: gratis untuk member Prime aktif dan staf; member lain (Lite) **1 token per panggilan**, hanya bila datanya ada (`orderbook` gratis untuk Prime dan Lite). Tanpa konfirmasi; token yang terpotong tampil di stderr. Histori tanpa batas waktu (semua hari yang tersimpan), maks 1.000 baris per panggilan.

| Perintah | Isi |
|---|---|
| `ptb quote BBCA` | Harga terkini: last, perubahan, OHLC, volume, nilai, batas ARA/ARB |
| `ptb orderbook BBCA [--date …]` | Order book: bid/offer per harga, antrian lot, imbalance |
| `ptb technical BBCA` | Bacaan teknikal: tren, RSI, MACD, MA, support/resistance |
| `ptb performance BBCA --periods 1d,1w,1M` | Return 1d, 1w, 1M, 3M, 6M, YTD |
| `ptb pressure BBCA` | Tekanan beli vs jual per menit |
| `ptb compare BBCA BBRI --days 66` | Bandingkan beberapa saham: harga, flow, return, teknikal |
| `ptb radar market\|anomaly`, `ptb radar technical --symbols BBCA,BBRI` | Radar pasar, anomali, dan teknikal |
| `ptb rankings --by net` | Peringkat Trade Flow: rasio agresi, net, turnover, Big Trade |
| `ptb movers` | Top gainers dan losers |
| `ptb eod --date … [--cursor …]` | EOD semua saham satu hari, berhalaman (`meta.next_cursor` → `--cursor`) |
| `ptb quadrant --symbol BBCA` / `--broker YP` | Peta posisi broker (Stock/Broker Quadrant) |
| `ptb sectors sectors\|rotation\|contributors\|clusters` | Sektor, rotasi sektor, pendorong/penekan IHSG, mover clusters |
| `ptb market-action action\|flow` | Market Action (IHSG, breadth, agresi per menit) atau Market Flow |
| `ptb index-activity IHSG LQ45` | Beberapa indeks sekaligus |

Memotong token untuk **sesi hari ini**. Sesi yang sudah selesai gratis, maksimal 5 hari bursa ke belakang (`--date`); histori umum member tanpa batas waktu (maks 1.000 baris per panggilan), riwayat pemakaian token 90 hari:

| Perintah | Tarif |
|---|---|
| `ptb orderflow BBCA` | 1 token per 1.000 transaksi yang belum dibayar, minimal 1 token (sama dengan Play di web) |
| `ptb volume-profile`, `ptb big-trades`, `ptb done-trades`, `ptb auction-hub`, `ptb book-events` (juga `--date`) | sama dengan Order Flow; transaksi yang sudah dibayar tidak ditagih lagi |
| `ptb heatmap BBCA --minutes 30` | 1 token per menit per saham |

Data live tersedia di hari bursa, 08:55–16:16 WIB. Semua tool dan tarifnya: `ptb tools list`.

## Token: konfirmasi, batas, dan jalan tanpa tanya

Sebelum perintah berbayar jalan, CLI meminta perkiraan biaya ke server lalu bertanya:

```text
$ ptb orderflow BBCA
ptb_get_orderflow BBCA 2026-11-25
Perkiraan biaya: 3 token · saldo 120 token
Lanjutkan? [y/N] y
…
Terpotong: 3 token · sisa 117 token
```

- `--yes` (`-y`) langsung lanjut tanpa pertanyaan. Kalau perkiraannya belum pasti ("minimal N token", mis. Order Flow saat sesi berjalan), `--yes` wajib disertai `--max-tokens N`; tanpa itu CLI menolak jalan (kode keluar 2).
- `--max-tokens N` adalah batas yang **ditegakkan server**: kalau perkiraannya lebih dari N, permintaan ditolak (`BUDGET_EXCEEDED`, kode keluar 5) sebelum token dipotong. Tanpa `--max-tokens`, batasnya angka perkiraan yang sudah tampil (untuk perkiraan "minimal N", batasnya N), jadi biaya tidak bisa melebihi yang kamu setujui; kalau ternyata butuh lebih, permintaan ditolak tanpa potong token dan kamu bisa ulangi dengan `--max-tokens` yang lebih besar.
- Kalau panggilan gagal setelah token terpotong, token **dikembalikan otomatis** (tercatat di riwayat).
- Jaringan putus lalu CLI mengulang? Setiap panggilan berbayar (dan setiap panggilan `ptb api`, GET juga) membawa `Idempotency-Key` yang sama saat diulang, jadi tidak ada potong dobel.
- Perkiraan tanpa memotong: `ptb billing estimate orderflow BBCA`. Riwayat: `ptb billing history`.

Contoh skrip tanpa interaksi:

```bash
ptb orderflow BBCA --yes --max-tokens 10 --output json > bbca.json
```

## Output untuk skrip dan agen AI

`--output json|csv|ndjson` menghasilkan stdout yang bersih tanpa warna, spinner, atau banner; pesan ada di stderr. Panduan untuk agen: `ptb agent instructions`. Ringkasan di terminal: `ptb help output` dan `ptb help exit-codes`.

**Kontrak mesin (stabil sejak v0.5.0):**

- `-o json`: isi `data` dari jawaban server apa adanya (hanya diindentasi ulang; amplop `success` dilepas).
- `-o ndjson` / `-o csv`: satu baris per elemen larik terbesar di `data` (atau `data` itu sendiri bila bukan larik). Ini turunan, bukan passthrough.
- `-o table`: untuk manusia; bentuknya boleh berubah, jangan di-parse.
- Galat dengan `-o json`/`ndjson` ditulis ke **stderr** sebagai satu baris `{"error":{"code":"…","message":"…"}}`.
  `code` adalah kontrak: kode dari server diteruskan apa adanya (`NO_ACCESS`, `INSUFFICIENT_TOKENS`, `BUDGET_EXCEEDED`, …);
  galat lokal memakai `INVALID_ARGUMENT`, `AUTH_REQUIRED`, `TOKENS_REQUIRED`, `CANCELLED`, `NETWORK`, `ERROR`.
  `message` teks manusia (mengikuti bahasa tampilan, lihat [Bahasa](#bahasa)) dan bisa berubah.

**Tanggal dan rentang:** `--date YYYY-MM-DD` = satu sesi; `--from`/`--to` = rentang; `--days N` = singkatan rentang
N hari kalender terakhir s.d. hari ini WIB (1–370; histori tanpa batas waktu, tapi data harian per broker/saham maks 180 hari per permintaan; tidak bisa digabung dengan `--from/--to`). Di server rentang dikirim sebagai
`from`/`to`, kecuali `ptb screener` dan `ptb broker net-position` (`startDate`/`endDate`). Flag yang artinya lain tetap:
`heatmap --minutes` (jendela menit terakhir), `bubbles --window`, `scripless --period`, `broker top --days 1|5|20` (hari bursa).

**Daftar saham:** `ptb book BBCA,TLKM` sama dengan `ptb book BBCA TLKM`; berlaku juga untuk `rt`, `net-flow`,
`broker inventory`, `watchlist add|remove`. `net-flow --symbols` masih jalan sebagai alias usang (ada peringatan di stderr).

**Validasi:** nilai flag diperiksa sebelum permintaan dikirim: angka (`--limit`, `--bars`, …) dengan rentangnya,
tanggal `YYYY-MM-DD`, jam `HH:MM`, dan pilihan tetap (`--tf`, `--sort`, …). Salah = exit 2. Default dan batas
`--limit` tiap perintah ada di `ptb <perintah> --help`, mis. `most-active` 50 (maks 1.000), `net-flow` 20 (maks 1.000),
`screener` 100 (maks 500), `done-trades` 50 (maks 1.000), `broker top` 8 (maks 20).

| Kode keluar | Arti |
|---|---|
| 0 | berhasil |
| 1 | galat umum lainnya |
| 2 | argumen/flag salah (termasuk perintah atau flag tak dikenal) |
| 3 | perlu login / sesi kedaluwarsa |
| 4 | tidak punya akses (membership tidak aktif) |
| 5 | token tidak cukup, melebihi `--max-tokens`, atau perintah berbayar butuh `--yes` |
| 6 | pasar tutup, riwayat lewat batas, atau data belum ada |
| 7 | rate limit (120 permintaan/menit, 4 sekaligus) atau permintaan yang sama masih berjalan |
| 8 | jaringan atau server |
| 9 | dicadangkan (tidak dipakai) |
| 10 | dibatalkan |

## Tampilan

```bash
ptb config set ui.theme light      # atau dark
ptb config set ui.animations false
ptb config set ui.banner false
ptb --no-color …    ptb --plain …
ptb completion zsh > "${fpath[1]}/_ptb"   # juga bash, fish, powershell
```

`NO_COLOR` dihormati. Banner dan animasi hanya muncul di terminal interaktif.

### Bahasa

Pesan CLI tersedia dalam Bahasa Indonesia, English, 繁體中文（香港）, 简体中文, 한국어, dan 日本語.

```bash
ptb --lang en account status       # id | en | zh-hk | zh-cn | ko | ja
export PTB_LANG=ja                 # bahasa bawaan untuk semua perintah
```

Urutannya: flag global `--lang <id|en|zh-hk|zh-cn|ko|ja>`, lalu env `PTB_LANG`, lalu locale sistem operasi; kalau tidak ada yang cocok, Bahasa Indonesia. Bahasa tidak mengubah output mesin (`-o json|csv|ndjson`) maupun `code` galat.

## Lainnya

- `ptb doctor` memeriksa versi, login, dan koneksi tanpa menampilkan rahasia.
- `ptb update` / `ptb update check` menampilkan versi terbaru dan perintah pembaruannya.
- Pemberitahuan versi baru: setelah perintah selesai, ptb menulis satu baris di stderr bila ada rilis baru (cek maks sekali per 24 jam, tanpa data akun; diam untuk output json/csv/ndjson, non-terminal, dan CI). Matikan dengan `ptb config set update_check false` atau `PTB_NO_UPDATE_NOTIFIER=1`.
- Profil lain: `--profile kantor` atau `PTB_PROFILE=kantor`.

## Pengembangan

```bash
go test ./...
go build -o ptb .
PTB_API_URL=http://localhost:8080/api/v2/mcp PTB_AUTH_URL=http://localhost:8080 ./ptb account status
```

Rilis: push tag `vX.Y.Z` → GitHub Actions menjalankan GoReleaser (biner multi-OS, checksum bertanda tangan Sigstore, SBOM, formula Homebrew, dan pengajuan manifest WinGet ke microsoft/winget-pkgs; paket WinGet baru bisa dipasang setelah manifest disetujui).

Lisensi Apache-2.0. Data pasar tetap milik PTB dan penyedianya; CLI ini tidak menyertakan data.
