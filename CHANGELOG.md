# Changelog

## v0.11.0 — 2026-12-30

- `ptb net-flow --from 2026-12-01 --to 2026-12-29` atau `--days 30`: akumulasi HAKA, HAKI, lelang, dan jumlah Big Trade
  beberapa sesi per saham (maks 370 hari). Sesi hari ini ikut dihitung bila termasuk dalam rentang.

## v0.10.0 — 2026-12-30

- Filter API yang belum ada di CLI kini tersedia, dengan arti dan nilai default yang sama:
  - `ptb broker activity`: `--side`, `--sort`, `--order`, dan `--limit` sampai 1.000.
  - `ptb broker net-position`: `--brokers` dan `--group shark|retail`.
  - `ptb broker inventory`: `--mode group` dan `--top` (maks 5 saham per permintaan bila salah satunya dipakai).
  - `ptb corporate-action BBCA --type BUYBACK` atau `--stage COMPLETED`: radar aksi korporasi (merger, tender offer, right
    issue, dan lainnya) satu saham. `--limit` sampai 1.000.
  - `ptb scripless --mode events`: daftar konversi dengan `--event-type`, `--min-lots`, `--min-pct-outstanding`, `--sort`,
    `--order`, `--limit` sampai 1.000, dan `--cursor`. `--mode top` menerima `--metric pct_outstanding|value` dan `--period 7D`.
  - `ptb index IHSG --interval 1d|1m`, `ptb picks history --result win|loss|draw|open`, dan `ptb premarket --limit` sampai 1.000.
  - `ptb heatmap BBCA --date …`: `--step`, `--from-time`, dan `--to-time` untuk sesi yang sudah selesai (gratis).
- `ptb screener` untuk login member kini hanya menampilkan saham biasa, sama dengan API dan MCP. Sebelumnya waran dan right
  ikut muncul walau `--all-instruments` tidak dipakai.
- `--help` kini menyebut nilai default semua flag yang punya default di server.
- `ptb episode get`: `--mode` dan `--difficulty` tidak peka huruf besar/kecil, dan bantuannya kini menyebut khusus Prime
  (sebelumnya tertulis Prime/Lite). Di server, soal tidak lagi memuat rentang yang terkena stock split atau aksi korporasi
  lain yang mengubah harga, dan `red_flag` tingkat hard menampilkan 25 bar supaya semua red flag bisa dilihat.

## v0.9.0 — 2026-12-30

- Filter perintah Live kini sama dengan API dan MCP: `ptb big-trades` menerima `--percentile`, `--side`, `--from-time`, dan
  `--to-time`; `ptb done-trades` menerima `--min-lots`, `--price-from`, `--price-to`, `--investor`, `--sort`, dan
  `--side auction`; `ptb orderflow` menerima timeframe 1s–1D dan jam mulai/akhir; `ptb volume-profile` menerima
  `--value-area`. `--limit` dan `--bars` sampai 1.000.
- `--from-time`/`--to-time` memakai arti yang sama dengan API: inklusif, dan `10:15` berarti 10:15:00. Untuk satu menit
  penuh pakai `--to-time 10:15:59`.
- `ptb net-flow --date` dan `ptb bubbles --date` membaca sesi yang sudah selesai; keduanya juga menerima `--order` dan
  `--limit` sampai 1.000, dan `bubbles` menerima `--sort` dan `--symbols`.
- `ptb broker summary` menerima `--investor`, `--brokers`, `--side`, dan `--top`.
- `ptb foreign-flow --symbols BBCA,TLKM` menambah net harian per saham. `ptb corporate-action BBCA` kini mengikuti
  `--limit` (sebelumnya diabaikan) dan menerima `--offset`.
- Nama perintah, nama flag, dan nilai pilihannya tidak peka huruf besar/kecil: `--TF 1h`, `--order DESC`, `-o JSON`.

Perbaikan di server, berlaku juga untuk versi CLI lama:

- `ptb journal write` dan `ptb journal thesis save --id` kini boleh mengirim sebagian field; field lain tetap seperti
  semula. Harga, fee, dan jumlah uang di `--data` boleh angka atau teks.
- Transaksi `DIVIDEND` menyimpan kode sahamnya.
- `delete-note` untuk catatan yang belum di Sampah kini menjelaskan caranya (`update-note` dengan `"trashed": true`).

## v0.8.0 — 2026-12-29

- `ptb radar technical` kini bisa dipakai: isi `--symbols BBCA,BBRI` (maks 50). Sebelumnya selalu ditolak server.
- `ptb compare --days` hanya menerima 22, 66, atau 132, sama dengan API; contoh lama `--days 60` diperbaiki.
- `ptb quote` dan `ptb market-action` untuk login member sudah kembali menampilkan data (perbaikan di server, berlaku
  juga untuk versi CLI lama).
- Opsi perintah data disamakan dengan API: `technical` (`--rsi-period`, `--macd`, `--sma`, `--ema`, `--series`,
  `--lookback`), `orderbook --depth`, `pressure` (`--interval`, `--limit`, `--cursor`), `performance --date`, `movers`
  (`--type`, `--min-value`), `eod` (`--board`, `--symbols`), `radar` (`--min-ratio`, `--min-turnover`,
  `--min-change-pct`), `rankings` (`--order`, `--min-turnover`), `sectors` (`--sort`, `--order`, `--sector`, `--limit`,
  `--per-sector`, `--min-turnover`), `quadrant` (`--period`, `--who`, `--top`), `index-activity --cursor`.
- Pilihan tidak lagi peka huruf besar/kecil (mis. `--by NET`, `ptb radar MARKET`). Opsi yang tidak berlaku untuk
  tampilan yang dipilih ditolak dengan pesan jelas, tidak diabaikan.
- `ptb journal read reviews-weekly --week 2026-W48` kini diterima server (sebelumnya selalu ditolak), dan bantuan
  `--dim` mencantumkan semua dimensi: symbol, account, playbook, weekday, hour, holding, month, tag, mistake.

## v0.7.1 — 2026-12-22

- Hanya dokumentasi. README 6 bahasa (bagian Mode developer) kini memuat tarif Kredit yang berlaku: umumnya 1 Kredit
  per hit/halaman, data trade sesi hari ini 5 Kredit per hit, trade sesi selesai 4 Kredit per halaman, `/market/eod` 10,
  broker summary 3, respons 304 ditagih seperti respons penuh, tarif stream per detik/menit, minimal 1 Kredit per menit
  per channel per saham saat tanpa data, koneksi tanpa langganan ditutup setelah 15 menit, nama paket Starter/Builder/
  Scale/Business/Enterprise, dan tautan https://developers.papertobillion.com/docs/pricing.

## v0.7.0 — 2026-12-21

- Label asing di help, contoh, dan README 6 bahasa kini menyebut dasar datanya: **Foreign Investor** (tipe investor di
  tiap transaksi: `ptb foreign-flow`, kolom asing `ptb eod`, alert/thesis `foreign_net`, contoh jurnal/episode) dan
  **Foreign Broker** (daftar FOREIGN_BROKER, sekuritas asing menurut kepemilikan: `ptb broker foreign-list`,
  `ptb broker top --type foreign`). README ja tidak lagi menyebut daftar broker sebagai "外国人投資家系". Nama flag dan
  nilainya tidak berubah.

## v0.6.2 — 2026-12-17

- Pemberitahuan versi baru otomatis: setelah perintah selesai, bila ada rilis yang lebih baru, ptb menulis satu baris
  ke stderr berisi versi terbaru, versi terpasang, dan perintah pembaruannya (Homebrew, Scoop, WinGet, Docker, atau unduhan).
  Cek ke GitHub paling sering sekali per 24 jam (hasil disimpan di `update-check.json` di folder config), berjalan di
  latar belakang tanpa memperlambat perintah, dan tanpa mengirim data akun. Diam saat output `json`/`csv`/`ndjson`,
  stdout/stderr bukan terminal, `CI` diset, serta untuk `ptb update`, `ptb version`, `completion`, dan `help`.
- Matikan dengan `ptb config set update_check false` atau env `PTB_NO_UPDATE_NOTIFIER=1`.

## v0.6.1 — 2026-12-16

- Histori member tanpa batas waktu (semua hari yang tersimpan, maks 1.000 baris per panggilan); teks `--days` dan README 6 bahasa diperbarui. Data harian per broker/saham tetap maks 180 hari per permintaan.

## v0.6.0 — 2026-12-16

- Data Workspace untuk member (sama dengan tool MCP `/api/v2/mcp/data/*`): `ptb quote`, `ptb orderbook`, `ptb technical`,
  `ptb performance`, `ptb pressure`, `ptb compare`, `ptb radar market|anomaly|technical`, `ptb rankings`, `ptb movers`,
  `ptb eod` (berhalaman, `--cursor`), `ptb quadrant --symbol|--broker`, `ptb sectors sectors|rotation|contributors|clusters`,
  `ptb market-action action|flow`, `ptb index-activity`. Gratis untuk Prime aktif dan staf; member lain 1 token per
  panggilan bila datanya ada (`orderbook` gratis untuk Prime dan Lite). Bukan alur perkiraan→konfirmasi: token yang
  terpotong (header `X-PTB-Tokens-Charged`) tampil di stderr. Server yang memutuskan akses dan biaya.
- Mode developer (key `ptbk_live_`): perintah di atas memanggil path `/v1` yang sama; `watchlist` (lihat/ubah), `alert`,
  `notifications`, `journal`, `episode`, `guide`, `screener` (`/v1/screener/brokers`, rentang maks 92 hari, plus
  `--sort`, `--order`, `--min-avg-value`, `--all-instruments`), dan `extreme-results` kini jalan dengan Kredit Developers,
  tidak lagi ditolak. Perintah yang mengubah data tetap minta konfirmasi dan mengirim `Idempotency-Key`.
  `screener --extreme` ditolak di mode developer (tidak ada padanannya). Perintah Play berbayar tetap lewat `ptb api`.
- `ptb screener` (member) mendapat `--sort`, `--order`, `--min-avg-value`.
- Keamanan: ID dan tanggal di path (`alert update/delete`, `episode reveal`, `journal --id/--date`, `journal thesis`)
  dan kode saham/broker divalidasi sebelum ada permintaan, sehingga `..`, `/`, atau `?` tidak bisa mengubah route (exit 2).

- Bahasa: semua teks CLI (bantuan, konfirmasi biaya, galat, pesan login dan keluar) kini tersedia dalam id, en,
  zh-hk, zh-cn, ko, dan ja. Urutan pilihan: flag global `--lang <kode>`, env `PTB_LANG`, `ptb config set lang <kode>`,
  locale akun yang tersimpan dari `account status`/`whoami`/`login`, locale OS (`LC_ALL`, `LC_MESSAGES`, `LANG`;
  zh_HK/zh_TW → zh-hk, zh_CN/zh → zh-cn), lalu Bahasa Indonesia. Teks yang belum diterjemahkan jatuh ke en, lalu id.
  Nama perintah, flag, kunci JSON, kode galat `code`, dan exit code tidak berubah; hanya `message` yang ikut bahasa.
  Bahasa dikirim ke server sebagai header `X-PTB-Lang`. `--lang` tidak dikenal ditolak (exit 2).

## v0.5.0 — 2026-12-09

Menetapkan kontrak skrip sebelum 1.0. Ringkasan: `ptb help output`, `ptb help exit-codes`.

- `ptb extreme-results` disembunyikan dari bantuan dan daftar perintah (khusus admin; tetap berjalan untuk admin).
- **Berubah:** `ptb status` dihapus (dulu alias `whoami`, bentrok dengan `ptb auth status`). Pakai `ptb whoami` atau `ptb auth status`.
- `ptb auth login|logout|status` kini lengkap sebagai grup alias dari `ptb login`, `ptb logout`, `ptb whoami`.
- Tanggal: `--date` (satu sesi), `--from/--to` (rentang), dan baru `--days N` (N hari kalender terakhir) di semua perintah
  yang punya `--from/--to`. Pemetaan ke `from/to` atau `startDate/endDate` kini eksplisit.
- Daftar saham: `ptb net-flow BBCA TLKM` dan `ptb broker inventory BBCA TLKM` (koma juga boleh).
  `net-flow --symbols` jadi alias tersembunyi yang mencetak peringatan usang.
- Validasi flag di sisi CLI: angka + rentang, tanggal `YYYY-MM-DD`, jam `HH:MM`, pilihan tetap. Help menampilkan tipe,
  rentang, dan default (mis. `--limit int (1–200, default 50)`).
- **Berubah:** galat pemakaian (perintah/flag tak dikenal, jumlah argumen salah) kini exit 2, dulu 1.
  `calendar`, `screener`, `broker net-position` tanpa rentang ditolak di CLI (exit 2) sebelum memanggil server.
- Envelope galat json selalu punya `code`; galat lokal memakai `INVALID_ARGUMENT`, `AUTH_REQUIRED`, `TOKENS_REQUIRED`,
  `CANCELLED`, `NETWORK`, `ERROR`. Juga untuk perintah/flag tak dikenal dengan `-o json`.
- Tes: golden pohon perintah (`cmd/testdata/commands.golden`), golden galat/exit code, config, auth.

## v0.4.1 — 2026-12-08

- `ptb broker top [--type all|foreign|domestic] [--days 1|5|20] [--limit 1-20]`: broker teraktif (nilai beli + jual
  terbesar), sama dengan web dan tool MCP `ptb_get_top_brokers`. Gratis untuk Prime. Mode developer:
  `ptb api GET /brokers/top` (1 Kredit per hit).

## v0.4.0 — 2026-12-07

- Widget Workspace di terminal:
  - `ptb book BBCA,TLKM [--follow]`: Order Book. Gratis untuk Prime dan Lite (sama dengan Workspace).
  - `ptb rt BBCA,TLKM`: Running Trade live, gratis untuk Prime dan Lite.
  - `ptb rt BBCA --big --max-tokens N`: Big Trade (≥ p99 hari ini). Biaya awal 1 token per 1.000 transaksi
    hari ini, lalu 1 token/detik, ditagih server sebelum data dikirim. Wajib `--max-tokens`; stream berhenti
    sendiri di batas itu atau saat token habis.
  - Mode developer (`--as developer` / key `ptbk_live_`): lewat WebSocket `/v1/stream` dengan tarif Kredit
    API. Stream berbayar wajib `--max-tokens` (dibaca sebagai Kredit), dan koneksi ditutup saat batas tercapai.

## v0.3.1 — 2026-12-04

- Biaya live yang belum pasti kini dibatasi angka perkiraan minimal (`max_tokens`); `--yes` tanpa `--max-tokens` ditolak bila perkiraan belum pasti.
- `ptb api` mengirim `Idempotency-Key` juga untuk GET, dipakai ulang saat retry.
- README: `ptb extreme-results` ditandai khusus admin.

## v0.3.0 — 2026-12-04
- Selaras dengan MCP member PTB. Perintah baru:
  - `ptb alert list|create|update|delete` (Alert Autopilot, Prime): create dan `update --resume` wajib
    `--accept-cost` — gratis dibuat, 2 token per notifikasi terpicu; update/delete minta konfirmasi.
  - `ptb notifications list|read` (Prime).
  - `ptb journal thesis list|save|close` dan `ptb journal profile get|save` (Prime); perubahan minta konfirmasi.
  - `ptb watchlist add|remove` (Prime, minta konfirmasi).
  - `ptb calendar` dan `ptb episode get|reveal` (Prime/Lite, gratis).
  - `ptb api -X POST --data` untuk `/batch` (konfirmasi + Idempotency-Key otomatis) dan `/quota/estimate`.
- `ptb book-events --date`: sesi yang sudah selesai gratis (dulu hanya sesi hari ini).
- Label akses `account` di `ptb tools list` kini "Prime/Lite". README: batas sesi selesai 5 hari bursa,
  perintah Prime/Lite dipisah dari yang khusus Prime.

## v0.2.2 — 2026-12-03
- Dokumentasi dan teks bantuan disesuaikan dengan akses server saat ini: Jurnal terbuka untuk member Prime aktif,
  `ptb index-flow` gratis untuk Prime dan Lite, `ptb extreme-results` khusus admin.
- `ptb index-flow --step`: teks bantuan menyebut 1/5/10/30 detik (khusus hari ini) atau 60–3600.
- `ptb tools list` menampilkan label akses "Prime/Lite (gratis)" untuk tool berakses member.
- README: menambahkan `ptb broker price`, `ptb auth status`, kode keluar 1; status WinGet ditulis apa adanya
  (manifest sudah diajukan, menunggu persetujuan).

## v0.2.1 — 2026-12-02
- `ptb broker stalker` kini meminta data seperti halaman Stalker web (`brokerCode`, tanpa `useNet=true`),
  sehingga detail per saham ikut tampil; `--limit` = jumlah baris detail (dulu `topN`).
- `ptb screener --broker` benar-benar memfilter (server sebelumnya mengabaikan `brokerCode`).
- `ptb most-active`: `--date` kini benar-benar dipakai (server dulu selalu memberi sesi terbaru), ditambah `--by`
  (value, volume, freq, gainer, loser) dan `--limit`.
- `ptb journal read events --void` kini menampilkan event yang dibatalkan (server menerima `void=true`).
- `ptb stock`: `net_foreign_chart` berisi net asing Rupiah; persentase ada di `net_foreign_ratio_chart`.

## v0.2.0 — 2026-11-30
- Mode developer (Kredit PTB Developers): `ptb login --api-key` (key `ptbk_live_` dari stdin atau prompt tanpa echo,
  disimpan di keychain) atau `PTB_API_KEY=ptbk_live_…`.
- `ptb api <path> -Q key=value`: endpoint GET mana pun di katalog PTB API v1; billing Kredit tampil di stderr
  (output json menyertakan `billing`). `ptb credits`: saldo Kredit.
- Login terakhir menjadi mode bawaan; `--as member|developer` memaksa mode. `ptb whoami` menampilkan mode.
- Perintah data member menolak dengan petunjuk saat mode developer; `ptb logout` juga menghapus key developer lokal.

## v0.1.4 — 2026-11-27
- `ptb guide [fitur]`: panduan Help Center sesuai akses akun (sama dengan tool MCP ptb_get_guide).
- `ptb journal read|write`: Jurnal trading (khusus admin dan akun internal, dibatasi server).
- Judul kolom tabel tanpa awalan angka.

## v0.1.3 — 2026-11-25
- Distribusi WinGet: manifest `ealfarozi.ptb` diajukan otomatis ke microsoft/winget-pkgs.

## v0.1.2 — 2026-11-25
- `ptb update` mengenali pemasangan lewat Scoop dan Docker.
- Formula Homebrew dan manifest Scoop kini diperbarui otomatis oleh rilis.

## v0.1.1 — 2026-11-25
- Distribusi baru: Scoop (`ealfarozi/scoop-bucket`) dan image Docker `ghcr.io/ealfarozi/ptb` (linux/amd64, linux/arm64).

## v0.1.0 — 2026-11-25
- Rilis pertama: login browser (OAuth PKCE) dan PTB_API_KEY, akun/saldo/riwayat, 30 perintah data
  (semua tool member MCP), konfirmasi biaya dengan `--yes` dan `--max-tokens` yang ditegakkan
  server, Idempotency-Key, refund otomatis, output table/json/csv/ndjson, banner PTB, config,
  doctor, update check, completion.
