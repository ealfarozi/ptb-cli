package cmd

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

// Flag value types, validated client-side before any request is sent.
const (
	tString = ""     // free text
	tInt    = "int"  // integer within [Min, Max] (Max 0 = no upper bound)
	tDate   = "date" // YYYY-MM-DD
	tTime   = "time" // HH:MM (WIB)
	tEnum   = "enum" // one of Enum (ignores case)
	tNumber = "number"
)

// flagSpec maps a CLI flag to a query parameter.
type flagSpec struct {
	Name       string // CLI flag
	Query      string // query parameter ("" = same as Name)
	Usage      string
	Bool       bool
	Fixed      string // always sent with this value
	Type       string // tString, tInt, tDate, tTime, tEnum, tNumber
	Enum       []string
	Min, Max   int
	Default    string // server default, shown in help
	Required   bool   // range flags: --from/--to (or --days) must be given
	Deprecated string // hidden synonym: still works, prints a one-line warning with this hint
}

// dataSpec is one data command. Paths and parameters mirror the PTB MCP
// server (mcp/src/client.ts) so CLI and MCP read exactly the same data.
type dataSpec struct {
	Use     string // e.g. "orderflow <SYMBOL>"
	Parent  string // "" = top level, else a group command name
	Short   string
	Long    string
	Example string
	Tool    string // MCP tool name (for `ptb tools describe`)
	Path    func(args []string, q url.Values) string
	NArgs   int // required positional args
	OptArgs int // optional positional args
	Flags   []flagSpec
	Paid    string // quote tool id when the call may charge tokens
	Hidden  bool   // not listed in help (admin-only); still runs
	// Symbols, when set, makes the positional args a symbol list sent as this
	// query parameter: `BBCA,TLKM` and `BBCA TLKM` are the same.
	Symbols string
	// Dev, when set, is the PTB API v1 path for developer mode (Kredit); the
	// command then runs with a ptbk_live_ key instead of refusing.
	Dev func(args []string, q url.Values) string
	// Charged: the server bills at most 1 token a call and reports it in the
	// X-PTB-Tokens-Charged header (member data tools, no quote/confirm).
	Charged bool
	// Check validates positional args and the built query before any request.
	Check func(args []string, q url.Values) error
}

func upper(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// Date flags. The contract: --date = one session, --from/--to = a range,
// --days N = shorthand for the last N calendar days ending today (WIB).
// The range always maps explicitly to the query names the backend reads:
// from/to (most endpoints) or startDate/endDate (screener, net-position).
var dateFlag = flagSpec{Name: "date", Type: tDate, Usage: i18n.T("tanggal sesi YYYY-MM-DD (kosong = hari ini/terbaru)")}

func rangeFlags(fromQ, toQ string, required bool) []flagSpec {
	req := ""
	if required {
		req = i18n.T(" (wajib, atau pakai --days)")
	}
	return []flagSpec{
		{Name: "from", Query: fromQ, Type: tDate, Required: required, Usage: i18n.T("tanggal awal YYYY-MM-DD") + req},
		{Name: "to", Query: toQ, Type: tDate, Required: required, Usage: i18n.T("tanggal akhir YYYY-MM-DD") + req},
	}
}

var fromTo = rangeFlags("from", "to", false)
var fromToReq = rangeFlags("from", "to", true)
var startEndReq = rangeFlags("startDate", "endDate", true)

func limitF(def string, max int) flagSpec {
	return flagSpec{Name: "limit", Type: tInt, Min: 1, Max: max, Default: def, Usage: i18n.T("jumlah baris")}
}

func enumF(name, usage, def string, vals ...string) flagSpec {
	return flagSpec{Name: name, Type: tEnum, Enum: vals, Default: def, Usage: usage}
}

func with(fs []flagSpec, more ...flagSpec) []flagSpec {
	return append(append([]flagSpec{}, fs...), more...)
}

// help returns the usage string with type, range, and default appended.
func (f flagSpec) help() string {
	u := f.Usage
	var extra []string
	switch f.Type {
	case tEnum:
		extra = append(extra, strings.Join(f.Enum, "|"))
	case tInt:
		switch {
		case f.Max > 0:
			extra = append(extra, fmt.Sprintf("%d–%d", f.Min, f.Max))
		default:
			extra = append(extra, fmt.Sprintf("≥ %d", f.Min))
		}
	}
	if f.Default != "" {
		extra = append(extra, "default "+f.Default)
	}
	if len(extra) > 0 {
		u += " (" + strings.Join(extra, ", ") + ")"
	}
	return u
}

// canonical spells a choice the way the server does (choices ignore case).
func (f flagSpec) canonical(v string) string {
	if f.Type == tEnum {
		for _, e := range f.Enum {
			if strings.EqualFold(v, e) {
				return e
			}
		}
	}
	return v
}

// validate checks one flag value; errors are usage errors (exit 2).
func (f flagSpec) validate(v string) error {
	switch f.Type {
	case tInt:
		n, err := strconv.Atoi(v)
		if err != nil {
			return i18n.Errorf("--%s harus bilangan bulat, bukan %q", f.Name, v)
		}
		if n < f.Min || (f.Max > 0 && n > f.Max) {
			if f.Max > 0 {
				return i18n.Errorf("--%s harus %d–%d, bukan %d", f.Name, f.Min, f.Max, n)
			}
			return i18n.Errorf("--%s minimal %d, bukan %d", f.Name, f.Min, n)
		}
	case tNumber:
		if n, err := strconv.ParseFloat(v, 64); err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return i18n.Errorf("--%s harus angka, bukan %q", f.Name, v)
		}
	case tDate:
		if _, err := time.Parse("2006-01-02", v); err != nil {
			return i18n.Errorf("--%s harus tanggal YYYY-MM-DD, bukan %q", f.Name, v)
		}
	case tTime:
		_, err := time.Parse("15:04", v)
		ok := err == nil && len(v) == 5
		if !ok && f.Name != "slot" { // clock windows take seconds too, like the API
			_, err = time.Parse("15:04:05", v)
			ok = err == nil && len(v) == 8
		}
		if !ok {
			return i18n.Errorf("--%s harus jam HH:MM, bukan %q", f.Name, v)
		}
	case tEnum:
		for _, e := range f.Enum {
			if strings.EqualFold(v, e) {
				return nil
			}
		}
		return i18n.Errorf("--%s harus salah satu dari %s, bukan %q", f.Name, strings.Join(f.Enum, ", "), v)
	}
	return nil
}

var paidNote = i18n.T("\n\nBERBAYAR untuk sesi hari ini: 1 token per 1.000 transaksi yang belum dibayar, minimal 1 token\n(sama dengan Play di web). Sesi yang sudah selesai (--date, maks 5 hari bursa\nke belakang) gratis. CLI menampilkan perkiraan\nbiaya dan meminta konfirmasi; pakai --yes untuk langsung lanjut dan --max-tokens sebagai batas\n(wajib bersama --yes bila perkiraannya belum pasti).")

var specs = append([]dataSpec{
	// Market (free for live Prime members)
	{Use: "most-active", Short: i18n.T("Saham teraktif (default sesi terbaru, --date untuk hari lampau)"), Tool: "ptb_get_most_active",
		Flags: []flagSpec{dateFlag, enumF("by", i18n.T("urutan"), "value", "value", "volume", "freq", "gainer", "loser"), limitF("50", 1000)},
		Path:  func(a []string, q url.Values) string { return "/market/most-active" }},
	{Use: "bubbles", Short: i18n.T("Market Bubbles: seluruh saham dalam satu peta"), Tool: "ptb_get_bubbles",
		Example: "  ptb bubbles --window 5m\n  ptb bubbles --date 2026-12-12 --sort change_pct --limit 20",
		Flags: []flagSpec{enumF("window", i18n.T("jendela waktu, mis. 1D (bukan rentang tanggal)"), "1D", "1D", "1s", "5s", "10s", "30s", "1m", "3m", "5m", "15m", "30m", "1H", "5D", "20D"), dateFlag,
			enumF("sort", i18n.T("urutan"), "value", "value", "change_pct", "delta_value", "delta_pct", "rvol", "symbol"), enumF("order", i18n.T("arah urutan"), "desc", "asc", "desc"),
			{Name: "symbols", Usage: i18n.T("kode saham dipisah koma")}, limitF("1000", 1000)},
		Path: func(a []string, q url.Values) string { return "/market/bubbles" }},
	{Use: "net-flow [SYMBOL...]", Short: i18n.T("Net Flow: HAKA/HAKI dan Big Trade per saham (opsional batasi ke kode saham)"), Tool: "ptb_get_net_flow", Symbols: "symbols",
		Long:    i18n.T("Tanpa tanggal: sesi hari ini (live). --date: satu sesi yang sudah selesai. --from/--to atau --days: akumulasi\nHAKA, HAKI, lelang, dan jumlah Big Trade semua sesi dalam rentang (maks 370 hari); perubahan harga dihitung\ndari penutupan sebelum sesi pertama. missingSessions = sesi yang datanya belum siap sehingga belum ikut dihitung."),
		Example: "  ptb net-flow --sort haka --limit 10\n  ptb net-flow BBCA TLKM\n  ptb net-flow --date 2026-12-12\n  ptb net-flow --from 2026-12-01 --to 2026-12-29\n  ptb net-flow BBCA --days 30",
		Flags: with([]flagSpec{enumF("sort", i18n.T("urutan"), "net", "net", "net_sell", "haka", "haki", "big_buy", "big_sell", "value", "change_pct", "symbol"), enumF("order", i18n.T("arah urutan"), "desc", "asc", "desc"), dateFlag, limitF("20", 1000),
			{Name: "symbols", Usage: i18n.T("kode saham dipisah koma"), Deprecated: "pakai argumen: ptb net-flow BBCA TLKM"}}, fromTo...),
		Path: func(a []string, q url.Values) string { return "/market/net-flow" }},
	{Use: "index-ptb", Short: i18n.T("Index PTB aktif"), Tool: "ptb_get_index_ptb",
		Path: func(a []string, q url.Values) string { return "/index-ptb/active" }},
	{Use: "index [CODE]", Short: i18n.T("Indeks (IHSG, LQ45, …); tanpa kode = daftar indeks"), Tool: "ptb_get_index", OptArgs: 1,
		Example: "  ptb index IHSG --interval 1d --days 90\n  ptb index IHSG --interval 1m --date 2026-12-29",
		Flags:   with([]flagSpec{dateFlag, enumF("interval", i18n.T("1d = candle harian saja, 1m = per menit satu sesi saja; kosong = keduanya"), "", "1d", "1m")}, fromTo...),
		Check: func(a []string, q url.Values) error {
			if len(a) == 0 && q.Has("interval") {
				return i18n.Errorf("--interval butuh kode indeks, mis. ptb index IHSG --interval 1d")
			}
			return nil
		},
		Path: func(a []string, q url.Values) string {
			if len(a) == 0 {
				q.Del("from")
				q.Del("to")
				return "/indices"
			}
			return "/indices/" + url.PathEscape(upper(a[0]))
		}},
	{Use: "index-flow [CODE]", Short: i18n.T("Aliran dana anggota indeks per menit (IHSG)"), Tool: "ptb_get_index_flow", OptArgs: 1,
		Flags: []flagSpec{dateFlag, enumF("step", i18n.T("lebar bucket detik; 1–30 khusus hari ini"), "60", "1", "5", "10", "30", "60", "180", "300", "900", "1800", "3600")},
		Path: func(a []string, q url.Values) string {
			code := "IHSG"
			if len(a) > 0 {
				code = upper(a[0])
			}
			return "/indices/" + url.PathEscape(code) + "/flow"
		}},
	{Use: "premarket", Short: i18n.T("Pre-opening: harga teoritis (IEP) dan auction"), Tool: "ptb_get_premarket_auction",
		Flags: []flagSpec{dateFlag, {Name: "slot", Type: tTime, Usage: i18n.T("slot waktu HH:MM, mis. 08:59")}, limitF("10", 1000)},
		Path:  func(a []string, q url.Values) string { return "/premarket-auction" }},
	{Use: "foreign-flow", Short: i18n.T("Foreign flow seluruh pasar (Foreign Investor: tipe investor di tiap transaksi)"), Tool: "ptb_get_foreign_flow",
		Example: "  ptb foreign-flow --days 30\n  ptb foreign-flow --symbols BBCA,TLKM",
		Flags:   with(fromTo, flagSpec{Name: "symbols", Usage: i18n.T("tambahkan net harian per saham (kode dipisah koma, maks 20)")}),
		Path:    func(a []string, q url.Values) string { return "/foreign-flow/snapshot" }},
	{Use: "today", Parent: "picks", Short: i18n.T("Picks hari ini"), Tool: "ptb_get_picks_today",
		Path: func(a []string, q url.Values) string { return "/picks/today" }},
	{Use: "history", Parent: "picks", Short: i18n.T("Riwayat picks"), Tool: "ptb_get_picks_history",
		Example: "  ptb picks history --days 30 --result win",
		Flags:   with(fromTo, enumF("result", i18n.T("hasil pick; open = belum dinilai"), "all", "all", "win", "loss", "draw", "open")),
		Path:    func(a []string, q url.Values) string { return "/picks/history" }},
	{Use: "stock <SYMBOL>", Short: i18n.T("Profil saham"), Tool: "ptb_get_stock_profile", NArgs: 1,
		Flags: []flagSpec{{Name: "full", Bool: true, Usage: i18n.T("data lengkap (pemegang saham >1%, statistik, teknikal, foreign flow Foreign Investor)")}},
		Path: func(a []string, q url.Values) string {
			full := q.Get("full") == "true"
			q.Del("full")
			if full {
				return "/stocks/" + url.PathEscape(upper(a[0])) + "/full"
			}
			return "/stocks/" + url.PathEscape(upper(a[0]))
		}},
	{Use: "corporate-action [SYMBOL]", Short: i18n.T("Aksi korporasi; tanpa kode = feed terbaru seluruh pasar"), Tool: "ptb_get_corporate_actions", OptArgs: 1,
		Example: "  ptb corporate-action\n  ptb corporate-action BBCA --limit 50 --offset 50\n  ptb corporate-action BBCA --type BUYBACK",
		Flags: []flagSpec{{Name: "type", Usage: i18n.T("dengan SYMBOL: radar aksi korporasi menurut jenis, mis. RIGHT_ISSUE, TENDER_OFFER, BUYBACK")},
			{Name: "stage", Usage: i18n.T("dengan SYMBOL: radar aksi korporasi menurut tahap, mis. PLANNED, RUPS_APPROVED, COMPLETED")},
			{Name: "limit", Type: tInt, Min: 1, Max: 1000, Usage: i18n.T("jumlah baris (kosong: feed 100, satu saham 30, dengan --type/--stage 1.000)")}, {Name: "offset", Type: tInt, Usage: i18n.T("dengan SYMBOL: lewati sekian aksi korporasi (isi nextOffset)")}},
		Check: func(a []string, q url.Values) error {
			if !q.Has("type") && !q.Has("stage") {
				return nil
			}
			if len(a) == 0 {
				return i18n.Errorf("--type dan --stage butuh kode saham, mis. ptb corporate-action BBCA --type BUYBACK")
			}
			if q.Has("offset") {
				return i18n.Errorf("--offset tidak bisa digabung dengan --type/--stage: semua hasil sudah dalam satu jawaban")
			}
			return nil
		},
		Path: func(a []string, q url.Values) string {
			if len(a) > 0 {
				return "/corporate-action/symbol/" + url.PathEscape(upper(a[0]))
			}
			return "/corporate-action/feed"
		}},
	{Use: "scripless [TICKER]", Short: i18n.T("Scripless: ringkasan, ranking, atau rincian satu saham"), Tool: "ptb_get_scripless", OptArgs: 1,
		Example: "  ptb scripless --mode top --period 30D\n  ptb scripless --mode events --days 30 --min-lots 100000 --sort lot\n  ptb scripless BBCA --mode events",
		Flags: with([]flagSpec{enumF("mode", i18n.T("tampilan; events = daftar konversi dengan filter"), "summary", "summary", "top", "ticker", "history", "events"), enumF("metric", i18n.T("untuk top"), "lot", "lot", "frequency", "pct_outstanding", "value"),
			enumF("period", i18n.T("untuk top (jendela, bukan rentang tanggal)"), "7D", "1D", "7D", "30D", "3M", "6M", "YTD")}, append(fromTo,
			flagSpec{Name: "event-type", Query: "event_type", Usage: i18n.T("untuk events: jenis event persis")}, flagSpec{Name: "min-lots", Query: "min_lots", Type: tInt, Usage: i18n.T("untuk events: lot minimum")},
			flagSpec{Name: "min-pct-outstanding", Query: "min_pct_outstanding", Type: tNumber, Usage: i18n.T("untuk events: % saham beredar minimum (0–100)")},
			enumF("sort", i18n.T("untuk events: kolom urutan"), "date", "date", "lot", "pct_outstanding", "value"), enumF("order", i18n.T("untuk events: arah urutan"), "desc", "asc", "desc"),
			flagSpec{Name: "limit", Type: tInt, Min: 1, Max: 1000, Usage: i18n.T("jumlah baris (kosong: events 1.000, history 180, top 20; top maks 100)")},
			flagSpec{Name: "cursor", Usage: i18n.T("untuk events: isi meta.next_cursor halaman sebelumnya")})...),
		Check: func(a []string, q url.Values) error {
			if q.Get("mode") == "events" {
				return nil
			}
			for _, k := range []string{"event_type", "min_lots", "min_pct_outstanding", "sort", "order", "cursor"} {
				if q.Has(k) {
					return i18n.Errorf("--%s hanya untuk --mode events", strings.ReplaceAll(k, "_", "-"))
				}
			}
			return nil
		},
		Path: func(a []string, q url.Values) string {
			mode := q.Get("mode")
			q.Del("mode")
			if mode == "" && len(a) > 0 {
				mode = "ticker"
			}
			t := ""
			if len(a) > 0 {
				t = url.PathEscape(upper(a[0]))
			}
			switch mode {
			case "events":
				q.Set("view", "events")
				if t != "" {
					return "/scripless/ticker/" + t + "/history"
				}
			case "top":
				return "/scripless/top"
			case "ticker":
				return "/scripless/ticker/" + t
			case "history":
				return "/scripless/ticker/" + t + "/history"
			}
			return "/scripless/summary"
		}},
	{Use: "watchlist", Short: i18n.T("Watchlist kamu (bintang di web; lihat: Prime/Lite, ubah: Prime)"), Tool: "ptb_get_watchlist",
		Path: func(a []string, q url.Values) string { return "/me/watchlist" },
		Dev:  func(a []string, q url.Values) string { return "/me/watchlist" }},
	{Use: "calendar", Short: i18n.T("Kalender bursa BEI: hari bursa, libur, jam sesi, settlement (Prime/Lite, gratis)"), Tool: "ptb_get_calendar",
		Long:    i18n.T("Kalender bursa BEI: hari bursa, libur, jam sesi, settlement (Prime/Lite, gratis). Rentang maks 370 hari."),
		Example: "  ptb calendar --from 2026-12-01 --to 2026-12-31\n  ptb calendar --days 30",
		Flags:   fromToReq,
		Path:    func(a []string, q url.Values) string { return "/calendar" }},
	{Use: "extreme-results", Short: i18n.T("Kalender extreme results (khusus admin)"), Tool: "ptb_get_extreme_results", Hidden: true,
		Flags: []flagSpec{{Name: "year", Type: tInt, Min: 2020, Max: 2100, Usage: i18n.T("tahun kalender")}, {Name: "month", Type: tInt, Min: 1, Max: 12, Usage: i18n.T("bulan kalender")}},
		Path:  func(a []string, q url.Values) string { return "/extreme-results/calendar" },
		Dev:   func(a []string, q url.Values) string { return "/reference/extreme-results" }},

	// Broker (free for live Prime members)
	{Use: "screener", Short: i18n.T("Broker Screener (shark screener)"), Tool: "get_shark_screener",
		Example: "  ptb screener --from 2026-11-01 --to 2026-11-24 --broker YP",
		Flags: with(startEndReq,
			flagSpec{Name: "broker", Query: "brokerCode", Usage: i18n.T("filter kode broker")}, flagSpec{Name: "extreme", Query: "isUsingExtremeList", Bool: true, Usage: i18n.T("hanya saham extreme list")},
			flagSpec{Name: "page", Type: tInt, Min: 1, Default: "1", Usage: i18n.T("halaman")}, limitF("100", 500),
			enumF("sort", i18n.T("urutan"), "diffValue", "diffValue", "relativeValue", "symbol"), flagSpec{Name: "order", Query: "dir", Type: tEnum, Enum: []string{"asc", "desc"}, Default: "desc", Usage: i18n.T("arah urutan")},
			flagSpec{Name: "min-avg-value", Query: "minAvgValue", Type: tInt, Min: 0, Usage: i18n.T("nilai beli rata-rata harian minimum broker teratas (Rp; 0 = tanpa batas)")},
			flagSpec{Name: "all-instruments", Query: "all_instruments", Bool: true, Usage: i18n.T("ikut waran, right, dan instrumen lain (default hanya saham biasa)")}),
		Check: screenerCheck, Path: screenerPath, Dev: screenerDev},
	{Use: "summary <SYMBOL>", Parent: "broker", Short: i18n.T("Broker summary satu saham"), Tool: "get_broker_summary", NArgs: 1,
		Example: "  ptb broker summary BBCA --days 30\n  ptb broker summary BBCA --days 30 --investor foreign --top 10",
		Flags: with(fromTo, enumF("investor", i18n.T("tipe investor (bukan Foreign Broker)"), "all", "all", "foreign", "domestic"), flagSpec{Name: "brokers", Usage: i18n.T("kode broker dipisah koma")},
			enumF("side", i18n.T("hanya net buyer (buy) atau net seller (sell)"), "both", "both", "buy", "sell"), flagSpec{Name: "top", Type: tInt, Min: 0, Max: 200, Default: "0", Usage: i18n.T("jumlah broker per sisi (0 = semua)")}),
		Path: func(a []string, q url.Values) string {
			q.Set("symbol", upper(a[0]))
			return "/broker-inventory/summary"
		}},
	{Use: "net-position <SYMBOL>", Parent: "broker", Short: i18n.T("Posisi bersih broker per hari"), Tool: "get_broker_net_position", NArgs: 1,
		Example: "  ptb broker net-position BBCA --days 30 --group shark\n  ptb broker net-position BBCA --days 30 --brokers YP,AK",
		Flags: with(startEndReq, flagSpec{Name: "brokers", Usage: i18n.T("kode broker dipisah koma")},
			enumF("group", i18n.T("kelompok broker: shark (broker besar) atau retail (broker ritel)"), "all", "all", "shark", "retail")),
		Path: func(a []string, q url.Values) string {
			q.Set("symbol", upper(a[0]))
			return "/broker-inventory/timeseries"
		}},
	{Use: "inventory <SYMBOL...>", Parent: "broker", Short: i18n.T("Inventory broker (BBCA,TLKM atau BBCA TLKM)"), Tool: "get_inventory_chart", NArgs: 1, Symbols: "symbols",
		Example: "  ptb broker inventory BBCA --days 30 --top 5\n  ptb broker inventory BBCA --days 30 --mode group",
		Flags: with(fromTo, flagSpec{Name: "brokers", Usage: i18n.T("kode broker dipisah koma")},
			enumF("mode", i18n.T("kurva per broker, atau per kelompok shark dan retail (dengan --mode/--top maks 5 saham)"), "broker", "broker", "group"),
			flagSpec{Name: "top", Type: tInt, Min: 1, Max: 50, Usage: i18n.T("hanya sekian net buyer dan net seller terbesar (kosong: semua broker, atau 5 dengan --mode)")}),
		Path: func(a []string, q url.Values) string { return "/broker-inventory/chart" }},
	{Use: "price <SYMBOL>", Parent: "broker", Short: i18n.T("Harga harian, mingguan, atau bulanan untuk analisa broker"), Tool: "get_price_chart", NArgs: 1,
		Example: "  ptb broker price BBCA\n  ptb broker price BBCA --interval 1w --from 2026-01-01",
		Flags:   with(fromTo, enumF("interval", i18n.T("1d harian, 1w mingguan, 1mo bulanan"), "1d", "1d", "1w", "1mo")),
		Path: func(a []string, q url.Values) string {
			q.Set("symbol", upper(a[0]))
			return "/broker-inventory/price-chart"
		}},
	{Use: "foreign-list", Parent: "broker", Short: i18n.T("Daftar Foreign Broker (sekuritas asing menurut kepemilikan, daftar FOREIGN_BROKER)"), Tool: "get_foreign_brokers",
		Path: func(a []string, q url.Values) string { return "/config/foreign-brokers" }},
	{Use: "top", Parent: "broker", Short: i18n.T("Broker teraktif: nilai transaksi (beli + jual) terbesar 1/5/20 hari bursa terakhir"), Tool: "ptb_get_top_brokers",
		Example: "  ptb broker top\n  ptb broker top --type foreign --days 20 --limit 10",
		Flags: []flagSpec{enumF("type", i18n.T("jenis broker (foreign = Foreign Broker menurut kepemilikan)"), "all", "all", "foreign", "domestic"),
			enumF("days", i18n.T("hari BURSA terakhir (jendela ranking, bukan rentang --from/--to)"), "5", "1", "5", "20"), limitF("8", 20)},
		Path: func(a []string, q url.Values) string { return "/broker-stalker/top" }},
	{Use: "activity <BROKER>", Parent: "broker", Short: i18n.T("Saham yang paling dibeli/dijual satu broker"), Tool: "ptb_get_broker_activity", NArgs: 1,
		Example: "  ptb broker activity YP --days 30\n  ptb broker activity YP --days 30 --side sell --sort value --limit 100",
		Flags: with(fromTo, enumF("side", i18n.T("hanya saham net beli (buy) atau net jual (sell)"), "both", "both", "buy", "sell"), enumF("sort", i18n.T("urutan; value = beli + jual"), "net", "net", "buy", "sell", "value"),
			enumF("order", i18n.T("arah urutan"), "desc", "asc", "desc"), limitF("10", 1000)),
		Path: func(a []string, q url.Values) string { q.Set("broker", upper(a[0])); return "/broker-activity" }},
	{Use: "stalker <BROKER>", Parent: "broker", Short: i18n.T("Broker Stalker: saham yang dibeli/dijual satu broker (sama dengan halaman Stalker web)"), Tool: "get_broker_stalker", NArgs: 1,
		Example: "  ptb broker stalker YP --from 2026-11-01 --to 2026-11-30 --limit 50",
		Flags:   with(fromTo, flagSpec{Name: "limit", Type: tInt, Min: 1, Default: "20", Usage: i18n.T("jumlah baris saham pada detail broker (web memakai 300)")}),
		Path:    func(a []string, q url.Values) string { q.Set("brokerCode", upper(a[0])); return "/broker-stalker/data" }},

	// Paid live tools
	{Use: "orderflow <SYMBOL>", Short: i18n.T("Order Flow: delta, CVD, dan bar terakhir"), Tool: "ptb_get_orderflow", NArgs: 1, Paid: "orderflow",
		Long: i18n.T("Ringkasan Order Flow satu sesi: delta, CVD, VWAP, POC per bar.") + paidNote, Example: "  ptb orderflow BBCA --tf 5m\n  ptb orderflow BBCA --date 2026-11-24   # sesi selesai, gratis",
		Flags: []flagSpec{dateFlag, enumF("tf", i18n.T("timeframe"), "5m", "1s", "5s", "10s", "30s", "1m", "3m", "5m", "15m", "30m", "1H", "1D"), {Name: "bars", Type: tInt, Min: 1, Max: 1000, Default: "48", Usage: i18n.T("jumlah bar terakhir")},
			{Name: "from-time", Query: "fromTime", Type: tTime, Usage: i18n.T("jam mulai HH:MM WIB")}, {Name: "to-time", Query: "toTime", Type: tTime, Usage: i18n.T("jam akhir HH:MM WIB")}},
		Path: live("orderflow")},
	{Use: "big-trades <SYMBOL>", Short: i18n.T("Big Trade: order terbesar"), Tool: "ptb_get_big_trades", NArgs: 1, Paid: "big-trades", Long: i18n.T("Order terbesar satu sesi.") + paidNote,
		Flags: []flagSpec{dateFlag, enumF("percentile", i18n.T("ambang Big Trade (persentil sesi)"), "99", "80", "90", "95", "99"), {Name: "min-value", Query: "minValue", Type: tInt, Usage: i18n.T("nilai minimum (Rp)")},
			enumF("side", i18n.T("sisi agresor"), "all", "all", "buy", "sell"), {Name: "from-time", Query: "fromTime", Type: tTime, Usage: i18n.T("jam mulai HH:MM WIB")}, {Name: "to-time", Query: "toTime", Type: tTime, Usage: i18n.T("jam akhir HH:MM WIB")}, limitF("30", 1000)}, Path: live("big-trades")},
	{Use: "book-events <SYMBOL>", Short: i18n.T("Wall yang dicabut/diserap di order book"), Tool: "ptb_get_book_events", NArgs: 1, Paid: "book-events", Long: i18n.T("Wall di order book yang dicabut atau diserap: harga, sisi, lot, waktu.") + paidNote,
		Example: i18n.T("  ptb book-events BBCA\n  ptb book-events BBCA --date 2026-12-02   # sesi selesai, gratis"),
		Flags:   []flagSpec{dateFlag, enumF("percentile", i18n.T("ukuran wall minimum"), "90", "80", "90", "95", "99"), {Name: "min-drop", Query: "minDrop", Type: tEnum, Enum: []string{"30", "50", "70"}, Default: "50", Usage: i18n.T("penurunan wall minimum %")}}, Path: live("book-events")},
	{Use: "auction-hub <SYMBOL>", Short: i18n.T("Auction Hub: pre-opening dan pre-closing"), Tool: "ptb_get_auction_hub", NArgs: 1, Paid: "auction-hub", Long: i18n.T("Lelang pembukaan dan penutupan.") + paidNote,
		Flags: []flagSpec{dateFlag}, Path: live("auction-hub")},
	{Use: "volume-profile <SYMBOL>", Short: i18n.T("Volume Profile: POC, value area, HVN/LVN"), Tool: "ptb_get_volume_profile", NArgs: 1, Paid: "volume-profile", Long: i18n.T("Volume pada tiap harga.") + paidNote,
		Flags: []flagSpec{dateFlag, {Name: "from-time", Query: "fromTime", Type: tTime, Usage: i18n.T("jam mulai HH:MM WIB")}, {Name: "to-time", Query: "toTime", Type: tTime, Usage: i18n.T("jam akhir HH:MM WIB")},
			{Name: "value-area", Query: "valueArea", Type: tNumber, Default: "0.7", Usage: i18n.T("porsi value area, 0.5 sampai 1")}}, Path: live("volume-profile")},
	{Use: "done-trades <SYMBOL>", Short: i18n.T("Done trade (running trade) dengan broker"), Tool: "ptb_get_done_trades", NArgs: 1, Paid: "done-trades", Long: i18n.T("Transaksi terbaru beserta broker.") + paidNote,
		Flags: []flagSpec{dateFlag, {Name: "broker", Usage: i18n.T("kode broker")}, enumF("side", i18n.T("sisi agresor"), "all", "all", "buy", "sell", "auction"), {Name: "from-time", Query: "fromTime", Type: tTime, Usage: i18n.T("jam mulai HH:MM WIB")},
			{Name: "to-time", Query: "toTime", Type: tTime, Usage: i18n.T("jam akhir HH:MM WIB")}, {Name: "min-value", Query: "minValue", Type: tInt, Usage: i18n.T("nilai minimum (Rp)")}, {Name: "min-lots", Query: "minLots", Type: tInt, Usage: i18n.T("lot minimum per transaksi")},
			{Name: "price-from", Query: "priceFrom", Type: tInt, Usage: i18n.T("harga terendah (Rp)")}, {Name: "price-to", Query: "priceTo", Type: tInt, Usage: i18n.T("harga tertinggi (Rp)")},
			enumF("investor", i18n.T("tipe investor (bukan Foreign Broker)"), "all", "all", "foreign", "domestic"), enumF("sort", i18n.T("urutan"), "time_desc", "time_desc", "time_asc"), limitF("50", 1000),
			{Name: "offset", Type: tInt, Usage: i18n.T("lewati sekian transaksi (isi nextOffset untuk halaman berikutnya)")}},
		Path: live("done-trades")},
	{Use: "heatmap <SYMBOL>", Short: i18n.T("Heatmap order book per menit"), Tool: "ptb_get_heatmap", NArgs: 1, Paid: "heatmap",
		Long: i18n.T("Order book beberapa menit terakhir.\n\nBERBAYAR untuk hari ini: 1 token per menit per saham; menit yang sudah dibayar tidak ditagih lagi.\nHari yang sudah selesai (--date) gratis. Pakai --yes untuk langsung lanjut."),
		Flags: []flagSpec{dateFlag, {Name: "minutes", Type: tInt, Min: 1, Max: 120, Default: "30", Usage: i18n.T("menit terakhir sebelum sekarang (jendela, bukan rentang tanggal)")}, {Name: "depth", Type: tInt, Min: 1, Max: 10, Default: "5", Usage: i18n.T("level bid/ask")},
			{Name: "step", Type: tInt, Min: 1, Max: 3600, Default: "60", Usage: i18n.T("sesi selesai (--date): lebar kolom dalam detik")},
			{Name: "from-time", Query: "fromTime", Type: tTime, Usage: i18n.T("sesi selesai (--date): jam mulai HH:MM WIB")}, {Name: "to-time", Query: "toTime", Type: tTime, Usage: i18n.T("sesi selesai (--date): jam akhir HH:MM WIB")}},
		Example: "  ptb heatmap BBCA --minutes 30\n  ptb heatmap BBCA --date 2026-12-29 --from-time 09:00 --to-time 10:00 --step 300",
		Check: func(a []string, q url.Values) error {
			if !q.Has("step") && !q.Has("fromTime") && !q.Has("toTime") {
				return nil
			}
			if d := q.Get("date"); d == "" || d == wibToday() {
				return i18n.Errorf("--step, --from-time, dan --to-time butuh --date sesi yang sudah selesai; untuk hari ini pakai --minutes")
			}
			if q.Has("minutes") {
				return i18n.Errorf("pilih salah satu: --minutes, atau --step/--from-time/--to-time")
			}
			return nil
		}, Path: live("heatmap")},
}, dataToolSpecs...)

func live(kind string) func([]string, url.Values) string {
	return func(a []string, q url.Values) string { return "/live/" + kind + "/" + url.PathEscape(upper(a[0])) }
}

func wibToday() string {
	return wibNow().Format("2006-01-02")
}

// wibNow is replaceable in tests.
var wibNow = func() time.Time { return time.Now().In(time.FixedZone("WIB", 7*3600)) }

// hasRange reports whether a spec takes --from/--to (and so gets --days).
func (s dataSpec) hasRange() bool {
	n := 0
	for _, f := range s.Flags {
		if f.Name == "from" || f.Name == "to" {
			n++
		}
		if f.Name == "days" {
			return false // own meaning (e.g. broker top: trading days)
		}
	}
	return n == 2
}

func (s dataSpec) flag(name string) flagSpec {
	for _, f := range s.Flags {
		if f.Name == name {
			return f
		}
	}
	return flagSpec{}
}

func usageErr(err error) error { return exitWith(api.ExitUsage, err) }

// buildQuery validates flags and args and builds the query. It never touches
// the network, so every usage error is caught before a request (or a charge).
func buildQuery(cmd *cobra.Command, s dataSpec, args []string) ([]string, url.Values, error) {
	q := url.Values{}
	fl := cmd.Flags()
	for _, f := range s.Flags {
		name := f.Query
		if name == "" {
			name = f.Name
		}
		if f.Fixed != "" {
			q.Set(name, f.Fixed)
			continue
		}
		if f.Bool {
			if v, _ := fl.GetBool(f.Name); v {
				q.Set(name, "true")
			}
			continue
		}
		v := strings.TrimSpace(fl.Lookup(f.Name).Value.String())
		if v == "" {
			continue
		}
		if f.Deprecated != "" {
			_, _ = fmt.Fprintln(cmd.ErrOrStderr(), i18n.Tf("peringatan: --%s usang dan akan dihapus; %s", f.Name, f.Deprecated))
		}
		if err := f.validate(v); err != nil {
			return nil, nil, usageErr(err)
		}
		q.Set(name, f.canonical(v))
	}
	if s.hasRange() {
		fromQ, toQ := s.flag("from").Query, s.flag("to").Query
		if days := fl.Lookup("days").Value.String(); days != "" {
			if q.Get(fromQ) != "" || q.Get(toQ) != "" {
				return nil, nil, usageErr(i18n.Errorf("--days tidak bisa digabung dengan --from/--to"))
			}
			df := flagSpec{Name: "days", Type: tInt, Min: 1, Max: 370}
			if err := df.validate(days); err != nil {
				return nil, nil, usageErr(err)
			}
			n, _ := strconv.Atoi(days)
			now := wibNow()
			q.Set(fromQ, now.AddDate(0, 0, -(n-1)).Format("2006-01-02"))
			q.Set(toQ, now.Format("2006-01-02"))
		}
		if f, t := q.Get(fromQ), q.Get(toQ); f != "" && t != "" && f > t {
			return nil, nil, usageErr(i18n.Errorf("--from (%s) setelah --to (%s)", f, t))
		}
		if s.flag("from").Required && (q.Get(fromQ) == "" || q.Get(toQ) == "") {
			return nil, nil, usageErr(i18n.Errorf("isi --from dan --to (YYYY-MM-DD), atau --days N"))
		}
	}
	if s.Check != nil {
		if err := s.Check(args, q); err != nil {
			return nil, nil, usageErr(err)
		}
	}
	if s.Symbols != "" {
		list := args
		if old := q.Get(s.Symbols); old != "" {
			list = append(append([]string{}, args...), old)
		}
		if len(list) > 0 {
			syms, err := parseSymbolList(list, 0)
			if err != nil {
				return nil, nil, usageErr(err)
			}
			q.Set(s.Symbols, strings.Join(syms, ","))
		}
		args = nil
	}
	return args, q, nil
}

// typedValue is a string flag whose help shows its type (int, date, …);
// validation happens in buildQuery so errors share one format and exit code.
type typedValue struct{ v, typ string }

func (t *typedValue) String() string     { return t.v }
func (t *typedValue) Set(v string) error { t.v = v; return nil }
func (t *typedValue) Type() string {
	if t.typ == tString {
		return "string"
	}
	return t.typ
}

func buildDataCmd(s dataSpec) *cobra.Command {
	argsCheck := cobra.RangeArgs(s.NArgs, s.NArgs+s.OptArgs)
	if s.Symbols != "" {
		argsCheck = cobra.MinimumNArgs(s.NArgs)
	}
	c := &cobra.Command{
		Use: s.Use, Short: s.Short, Long: s.Long, Example: s.Example, Hidden: s.Hidden,
		Args: func(cmd *cobra.Command, args []string) error {
			if err := argsCheck(cmd, args); err != nil {
				return usageErr(err)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			rest, q, err := buildQuery(cmd, s, args)
			if err != nil {
				return err
			}
			if mode() == modeDeveloper && s.Dev != nil {
				return runDev(cmd.Context(), s.Dev(rest, q), q)
			}
			path := s.Path(rest, q)
			return runData(cmd.Context(), s, args, path, q)
		},
	}
	if s.Long == "" {
		c.Long = s.Short + "."
	}
	for _, f := range s.Flags {
		if f.Fixed != "" {
			continue
		}
		if f.Bool {
			c.Flags().Bool(f.Name, false, f.help())
		} else {
			c.Flags().Var(&typedValue{typ: f.Type}, f.Name, f.help())
		}
		if f.Deprecated != "" {
			_ = c.Flags().MarkHidden(f.Name)
		}
	}
	if s.hasRange() {
		c.Flags().Var(&typedValue{typ: tInt}, "days", i18n.T("singkatan rentang: N hari kalender terakhir s.d. hari ini WIB, mengisi --from/--to (1–370; histori tanpa batas waktu, tapi data harian per broker/saham maks 180 hari per permintaan)"))
	}
	return c
}

func runData(ctx context.Context, s dataSpec, args []string, path string, q url.Values) error {
	c, _, err := client(ctx)
	if err != nil {
		return err
	}
	opts := api.Options{}
	date := q.Get("date")
	if s.Paid != "" && (date == "" || date == wibToday()) {
		if opts, err = confirmPaid(ctx, c, s, upper(args[0]), date); err != nil {
			return err
		}
	}
	res, err := c.Get(ctx, path, q, opts)
	if err != nil {
		return err
	}
	if err := ui.Render(os.Stdout, res.Data, format()); err != nil {
		return err
	}
	if s.Paid != "" {
		reportBilling(res)
	}
	if s.Charged {
		reportCharged(res)
	}
	return nil
}

// confirmPaid shows the server quote and asks before a paid call. --yes skips
// the question; --max-tokens is sent to the server as a hard ceiling. Without
// --max-tokens the quoted amount (exact, or the minimum estimate when not
// exact) becomes the ceiling, so a confirmed call can never cost more than
// what was shown. --yes with an inexact quote requires --max-tokens.
func confirmPaid(ctx context.Context, c *api.Client, s dataSpec, symbol, date string) (api.Options, error) {
	opts := api.Options{IdempotencyKey: api.NewIdempotencyKey(), MaxTokens: flagMaxTokens}
	q, err := c.Quote(ctx, s.Paid, symbol, date)
	if err != nil {
		return opts, err
	}
	if q.Free || (q.EstimatedTokens == 0 && q.Exact) {
		if q.Free {
			ui.Notef("%s", ui.Dim(i18n.T("Akun ini tidak dikenai token.")))
		} else {
			ui.Notef("%s", ui.Dim(i18n.T("Sudah dibayar sebelumnya: 0 token.")))
		}
		return opts, nil
	}
	est := i18n.Tf("%d token", q.EstimatedTokens)
	switch {
	case s.Paid == "heatmap":
		est = i18n.Tf("maksimal %d token (menit yang sedang berjalan)", q.EstimatedTokens)
	case !q.Exact:
		est = i18n.Tf("minimal %d token (jumlah transaksi baru pasti saat dibuka)", q.EstimatedTokens)
	}
	bal := ""
	if q.Balance != nil {
		bal = " · " + i18n.Tf("saldo %s token", ui.Group(*q.Balance))
	}
	ui.Notef("%s %s %s", ui.Bold(s.Tool), symbol, ui.Dim(q.Date))
	ui.Notef(i18n.T("Perkiraan biaya: %s%s"), ui.Warn(est), bal)
	if flagMaxTokens > 0 {
		ui.Notef(i18n.T("Batas (--max-tokens): %d token, ditegakkan server"), flagMaxTokens)
		if q.EstimatedTokens > flagMaxTokens {
			return opts, exitWith(api.ExitTokens, &api.Error{Code: "BUDGET_EXCEEDED", Message: i18n.Tf("perkiraan %d token melebihi --max-tokens %d", q.EstimatedTokens, flagMaxTokens)})
		}
	} else {
		if !q.Exact && flagYes {
			return opts, exitWith(api.ExitUsage, i18n.Errorf("perkiraan biaya belum pasti (minimal %d token), jadi --yes wajib disertai --max-tokens N sebagai batas biaya", q.EstimatedTokens))
		}
		// Exact or not, the amount shown becomes the server-enforced ceiling:
		// a confirmed call can never cost more than what the member approved.
		opts.MaxTokens = q.EstimatedTokens
		if !q.Exact {
			ui.Notef("%s", ui.Dim(i18n.Tf("Batas biaya: %d token, ditegakkan server. Kalau ternyata lebih, permintaan ditolak tanpa potong token; ulangi dengan --max-tokens N.", q.EstimatedTokens)))
		}
	}
	if q.Balance != nil && *q.Balance < q.EstimatedTokens {
		return opts, exitWith(api.ExitTokens, &api.Error{Code: "INSUFFICIENT_TOKENS", Message: i18n.Tf("saldo %d token, butuh %d. Top up di papertobillion.com/account/tokens/top-up", *q.Balance, q.EstimatedTokens)})
	}
	if flagYes {
		return opts, nil
	}
	if !ui.IsTTY(os.Stdin) {
		return opts, exitWith(api.ExitTokens, i18n.Errorf("perintah ini memotong token dan butuh konfirmasi: tambahkan --yes dan --max-tokens N untuk menjalankan tanpa tanya"))
	}
	fmt.Fprint(os.Stderr, i18n.T("Lanjutkan?")+" [y/N] ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "ya", "yes":
		return opts, nil
	}
	return opts, exitWith(api.ExitCancelled, i18n.Errorf("dibatalkan, tidak ada token yang dipotong"))
}

func reportBilling(res *api.Response) {
	b := api.BillingOf(res.Data)
	if b == nil || flagQuiet {
		return
	}
	msg := i18n.Tf("Terpotong: %d token", b.ChargedTokens)
	if b.Free {
		msg = i18n.T("Gratis untuk akun ini")
	}
	if b.BalanceAfter != nil {
		msg += " · " + i18n.Tf("sisa %s token", ui.Group(*b.BalanceAfter))
	}
	if b.Refunded > 0 {
		msg += " · " + i18n.Tf("dikembalikan %d token", b.Refunded)
	}
	if res.Replayed {
		msg += " · " + i18n.T("jawaban ulang tanpa potong lagi")
	}
	ui.Notef("%s", ui.Dim(msg))
}

func init() {
	groups := map[string]*cobra.Command{
		"broker": {Use: "broker", Short: i18n.T("Data broker: summary, posisi, inventory, activity, stalker, top")},
		"picks":  {Use: "picks", Short: i18n.T("Picks PTB")},
	}
	for _, g := range groups {
		rootCmd.AddCommand(g)
	}
	for _, s := range specs {
		c := buildDataCmd(s)
		if s.Parent != "" {
			groups[s.Parent].AddCommand(c)
		} else {
			rootCmd.AddCommand(c)
		}
	}
	// Spec-familiar alias: `ptb broker-stalker YP` = `ptb broker stalker YP`.
	for _, s := range specs {
		if s.Tool == "get_broker_stalker" {
			alias := buildDataCmd(s)
			alias.Use = "broker-stalker <BROKER>"
			alias.Hidden = true
			rootCmd.AddCommand(alias)
		}
	}
}
