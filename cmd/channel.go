package cmd

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

// Member data tools (Workspace widgets) and developer-mode routing of the
// member features. Paths and query names mirror the PTB MCP server
// (mcp/src/datatools.ts for members at /api/v2/mcp/data/*, mcp/src/devtools.ts
// for /v1). The server decides access and billing: free for live Prime and
// staff, 1 token a call for other members (only when data is returned),
// the order book free for Prime and Lite. The charge comes back in the
// X-PTB-Tokens-Charged header.

var (
	reSymbol = regexp.MustCompile(`^[A-Za-z0-9]{2,12}$`)
	reBroker = regexp.MustCompile(`^[A-Za-z0-9]{2,4}$`)
	reID     = regexp.MustCompile(`^[A-Za-z0-9_.\-]{1,64}$`)
)

// validID rejects anything that is not a plain id segment, so a path
// parameter can never climb out of its route ("..", "/", "?", "%2F").
func validID(what, v string) error {
	if !reID.MatchString(v) || strings.Trim(v, ".") == "" {
		return i18n.Errorf("%s tidak valid: %q", what, v)
	}
	return nil
}

func checkSymbol(a []string, q url.Values) error {
	if len(a) > 0 && !reSymbol.MatchString(strings.TrimSpace(a[0])) {
		return i18n.Errorf("kode saham tidak valid: %s", a[0])
	}
	return nil
}

func checkEnumArg(vals ...string) func([]string, url.Values) error {
	return func(a []string, q url.Values) error {
		if len(a) > 0 {
			if v, ok := foldChoice(a[0], vals); ok {
				a[0] = v // Technical → technical, for the path built from it
				return nil
			}
			return i18n.Errorf("pilihan tidak dikenal %q; pilih: %s", a[0], strings.Join(vals, ", "))
		}
		return nil
	}
}

// checkRadar: the technical radar reads a list of stocks, so an empty list is
// refused here instead of after a request.
func checkRadar(a []string, q url.Values) error {
	if err := checkEnumArg("market", "anomaly", "technical")(a, q); err != nil {
		return err
	}
	if len(a) > 0 && a[0] == "technical" && q.Get("symbols") == "" {
		return i18n.New("radar technical butuh --symbols, mis. --symbols BBCA,BBRI")
	}
	return nil
}

// dataRoute builds the member path (/data + p) and the v1 path (p) from one
// template; {symbol} is the first positional arg, {arg} the raw first arg.
func dataRoute(tpl string) (func([]string, url.Values) string, func([]string, url.Values) string) {
	build := func(a []string, q url.Values) string {
		p := tpl
		if len(a) > 0 {
			p = strings.ReplaceAll(p, "{symbol}", url.PathEscape(upper(a[0])))
			v := url.PathEscape(a[0])
			if tpl == "/indices/ihsg/{view}" && a[0] == "rotation" {
				v = "sectors/rotation"
			}
			p = strings.ReplaceAll(p, "{view}", v)
		}
		return p
	}
	return func(a []string, q url.Values) string { return "/data" + build(a, q) }, build
}

// quadrantPath: --symbol = brokers in one stock, --broker = one broker in all stocks.
func quadrantPath(prefix string) func([]string, url.Values) string {
	return func(a []string, q url.Values) string {
		s, b := upper(q.Get("symbol")), upper(q.Get("broker"))
		q.Del("symbol")
		q.Del("broker")
		if s != "" {
			return prefix + "/stocks/" + url.PathEscape(s) + "/brokers/quadrant"
		}
		return prefix + "/brokers/" + url.PathEscape(b) + "/quadrant"
	}
}

func checkQuadrant(a []string, q url.Values) error {
	s, b := q.Get("symbol"), q.Get("broker")
	if (s == "") == (b == "") {
		return i18n.New("isi salah satu: --symbol ATAU --broker")
	}
	if s != "" && !reSymbol.MatchString(s) {
		return i18n.Errorf("kode saham tidak valid: %s", s)
	}
	if b != "" && !reBroker.MatchString(b) {
		return i18n.Errorf("kode broker tidak valid: %s", b)
	}
	return nil
}

var dataCost = i18n.T("\n\nGratis untuk member Prime aktif dan staf; member lain (Lite) 1 token per panggilan, hanya bila datanya ada.\nToken yang terpotong tampil di stderr. Mode developer: Kredit Developers sesuai katalog API.")

func dataSpecFor(use, tool, tpl, short, example string, nargs int, flags []flagSpec, check func([]string, url.Values) error) dataSpec {
	p, d := dataRoute(tpl)
	return dataSpec{Use: use, Tool: tool, Short: short, Long: short + "." + dataCost, Example: example,
		NArgs: nargs, Flags: flags, Path: p, Dev: d, Charged: true, Check: check}
}

var dataToolSpecs = func() []dataSpec {
	lim := limitF("", 1000)
	out := []dataSpec{
		dataSpecFor("orderbook <SYMBOL>", "ptb_get_orderbook", "/stocks/{symbol}/orderbook",
			i18n.T("Order book satu saham: bid/offer per harga, antrian lot, OHLC, imbalance (gratis untuk Prime dan Lite)"),
			"  ptb orderbook BBCA\n  ptb orderbook BBCA --date 2026-12-12", 1,
			[]flagSpec{dateFlag, {Name: "depth", Type: tInt, Min: 1, Max: 10, Default: "10", Usage: i18n.T("level per sisi")}}, checkSymbol),
		dataSpecFor("quote <SYMBOL>", "ptb_get_quote", "/stocks/{symbol}/quote",
			i18n.T("Harga terkini satu saham: last, perubahan, OHLC, volume, nilai, batas ARA/ARB"),
			"  ptb quote BBCA", 1, nil, checkSymbol),
		dataSpecFor("technical <SYMBOL>", "ptb_get_technical", "/stocks/{symbol}/technical",
			i18n.T("Bacaan teknikal satu saham: tren, RSI, MACD, MA, support/resistance"),
			"  ptb technical BBCA\n  ptb technical BBCA --rsi-period 21 --sma 20,50,100", 1,
			[]flagSpec{dateFlag, {Name: "rsi-period", Query: "rsi_period", Type: tInt, Min: 2, Max: 100, Default: "14", Usage: i18n.T("periode RSI")},
				{Name: "macd", Usage: i18n.T("MACD fast,slow,signal, mis. 12,26,9")},
				{Name: "sma", Usage: i18n.T("periode SMA dipisah koma, mis. 20,50")},
				{Name: "ema", Usage: i18n.T("periode EMA dipisah koma, mis. 20")},
				{Name: "series", Bool: true, Usage: i18n.T("sertakan deret harian")},
				{Name: "lookback", Type: tInt, Min: 10, Max: 250, Default: "120", Usage: i18n.T("jumlah sesi di deret")}}, checkSymbol),
		dataSpecFor("performance <SYMBOL>", "ptb_get_performance", "/stocks/{symbol}/performance",
			i18n.T("Return harga satu saham: 1d, 1w, 1M, 3M, 6M, YTD"),
			"  ptb performance BBCA --periods 1d,1w,1m", 1,
			[]flagSpec{dateFlag, {Name: "periods", Usage: i18n.T("periode dipisah koma, mis. 1d,1w,1m")}}, checkSymbol),
		dataSpecFor("pressure <SYMBOL>", "ptb_get_pressure", "/stocks/{symbol}/pressure",
			i18n.T("Tekanan beli vs jual satu saham hari itu dan per menit"),
			"  ptb pressure BBCA --interval 5m", 1,
			[]flagSpec{dateFlag, enumF("interval", i18n.T("lebar interval"), "1m", "1m", "5m", "15m"), lim, {Name: "cursor", Usage: i18n.T("lanjutan halaman (meta.next_cursor)")}}, checkSymbol),
		dataSpecFor("compare <SYMBOL...>", "ptb_compare", "/compare",
			i18n.T("Bandingkan beberapa saham: harga, flow, return, teknikal, fase"),
			"  ptb compare BBCA BBRI BMRI --days 66", 1,
			[]flagSpec{enumF("days", i18n.T("jendela data dalam hari bursa"), "66", "22", "66", "132")}, nil),
		dataSpecFor("radar <market|anomaly|technical>", "ptb_get_radar", "/radar/{view}",
			i18n.T("Radar pasar: market (akumulasi/distribusi agresif, momentum, Big Trade), anomaly, technical"),
			"  ptb radar market --tab acc\n  ptb radar anomaly --date 2026-12-12\n  ptb radar technical --symbols BBCA,BBRI --date 2026-12-12", 1,
			[]flagSpec{dateFlag, {Name: "symbols", Usage: i18n.T("khusus technical (wajib): kode saham dipisah koma, maks 50")}, {Name: "tab", Usage: i18n.T("tab radar, mis. acc (market) atau updist (anomaly)")},
				{Name: "rsi-period", Query: "rsi_period", Type: tInt, Min: 2, Max: 100, Default: "14", Usage: i18n.T("periode RSI")},
				{Name: "min-ratio", Query: "min_ratio", Usage: i18n.T("rasio agresi minimal (market, anomaly)")},
				{Name: "min-change-pct", Query: "min_change_pct", Usage: i18n.T("perubahan harga minimal dalam % (market tab mom, anomaly)")},
				{Name: "min-turnover", Query: "min_turnover", Type: tInt, Min: 0, Usage: i18n.T("turnover minimal (Rp)")}, lim},
			checkRadar),
		dataSpecFor("rankings", "ptb_get_trade_flow_rankings", "/rankings/trade-flow",
			i18n.T("Peringkat saham menurut rasio agresi, net, turnover, Big Trade"),
			"  ptb rankings --by net --limit 20", 0,
			[]flagSpec{dateFlag, {Name: "by", Usage: i18n.T("urutan, mis. ratio, net, turnover")}, enumF("order", i18n.T("arah urutan"), "", "asc", "desc"), {Name: "min-turnover", Query: "min_turnover", Type: tInt, Min: 0, Usage: i18n.T("turnover minimal (Rp)")}, lim}, nil),
		dataSpecFor("movers", "ptb_get_movers", "/market/movers",
			i18n.T("Top gainers dan losers berdampingan"),
			"  ptb movers --limit 10\n  ptb movers --type gainer --min-value 10000000000", 0,
			[]flagSpec{dateFlag, enumF("type", i18n.T("jenis daftar"), "both", "gainer", "loser", "both"), {Name: "min-value", Query: "min_value", Type: tInt, Min: 0, Usage: i18n.T("nilai transaksi minimal (Rp)")}, limitF("15", 200)}, nil),
		dataSpecFor("eod", "ptb_get_eod", "/market/eod",
			i18n.T("Data penutupan (EOD) semua saham satu hari: OHLC, volume, nilai, frekuensi, beli/jual Foreign Investor; berhalaman"),
			"  ptb eod --date 2026-12-12 --sort value --order desc --limit 100\n  ptb eod --cursor <meta.next_cursor>", 0,
			[]flagSpec{dateFlag, {Name: "sort", Usage: i18n.T("urut menurut kolom, mis. value atau code")}, enumF("order", i18n.T("arah urutan"), "", "asc", "desc"), lim,
				{Name: "cursor", Usage: i18n.T("lanjutan halaman (meta.next_cursor)")}, {Name: "fields", Usage: i18n.T("kolom dipisah koma, mis. code,close")},
				enumF("board", i18n.T("papan perdagangan"), "RG", "RG", "NG", "TN"), {Name: "symbols", Usage: i18n.T("kode saham dipisah koma")}}, nil),
		dataSpecFor("sectors <sectors|rotation|contributors|clusters>", "ptb_get_sectors", "/indices/ihsg/{view}",
			i18n.T("Sektor dan IHSG: sectors, rotation, contributors (pendorong/penekan IHSG), clusters"),
			"  ptb sectors sectors\n  ptb sectors contributors --date 2026-12-12", 1,
			[]flagSpec{dateFlag, enumF("sort", i18n.T("urutan"), "points", "points", "change_pct", "weight", "turnover", "pressure"), enumF("order", i18n.T("arah urutan"), "", "asc", "desc"), {Name: "min-turnover", Query: "min_turnover", Type: tInt, Min: 0, Usage: i18n.T("turnover minimal (Rp)")},
				{Name: "sector", Usage: i18n.T("filter nama sektor (contributors)")}, {Name: "per-sector", Query: "per_sector", Type: tInt, Min: 1, Max: 50, Default: "12", Usage: i18n.T("saham per sektor (clusters)")}, lim},
			checkEnumArg("sectors", "rotation", "contributors", "clusters")),
		dataSpecFor("market-action <action|flow>", "ptb_get_market_action", "/market/{view}",
			i18n.T("Gambaran pasar: action (IHSG, breadth, tekanan agresi per menit) atau flow (net agresi, net Foreign Investor)"),
			"  ptb market-action action --interval 5m\n  ptb market-action flow", 1,
			[]flagSpec{dateFlag, {Name: "interval", Usage: i18n.T("interval untuk action, mis. 5m")}}, checkEnumArg("action", "flow")),
		dataSpecFor("index-activity [CODE...]", "ptb_get_index_activity", "/indices/activity",
			i18n.T("Beberapa indeks sekaligus: level, %, nilai, naik/turun"),
			"  ptb index-activity IHSG LQ45", 0, []flagSpec{dateFlag, {Name: "cursor", Usage: i18n.T("lanjutan halaman (meta.next_cursor)")}}, nil),
	}
	for i := range out {
		switch out[i].Tool {
		case "ptb_compare":
			out[i].Symbols = "symbols"
		case "ptb_get_index_activity":
			out[i].Symbols = "codes"
		}
	}
	q := dataSpec{Use: "quadrant", Tool: "ptb_get_quadrant",
		Short:   i18n.T("Peta posisi broker: --symbol = tiap broker di satu saham, --broker = satu broker di semua saham"),
		Example: "  ptb quadrant --symbol BBCA --days 30\n  ptb quadrant --broker YP --from 2026-11-01 --to 2026-12-12",
		Flags: with([]flagSpec{{Name: "symbol", Usage: i18n.T("kode saham")}, {Name: "broker", Usage: i18n.T("kode broker")},
			enumF("period", i18n.T("periode relatif; --from/--to menggantikannya"), "1m", "1d", "5d", "1m", "3m", "6m", "ytd", "1y"), enumF("who", i18n.T("kelompok broker (dengan --symbol)"), "", "all", "shark", "retail"), {Name: "top", Type: tInt, Min: 1, Max: 200, Default: "50", Usage: i18n.T("jumlah baris, urut net terbesar")}, enumF("board", i18n.T("papan perdagangan"), "RG", "RG")}, fromTo...),
		Path: quadrantPath("/data"), Dev: quadrantPath(""), Charged: true, Check: checkQuadrant}
	q.Long = q.Short + "." + dataCost
	return append(out, q)
}()

// Screener: the member route reads startDate/endDate/brokerCode; /v1 reads
// from/to/broker/order/min_avg_value/all_instruments.
func screenerCheck(a []string, q url.Values) error {
	if b := q.Get("brokerCode"); b != "" && !reBroker.MatchString(b) {
		return i18n.Errorf("kode broker tidak valid: %s", b)
	}
	if mode() == modeDeveloper && q.Get("isUsingExtremeList") != "" {
		return i18n.New("--extreme tidak tersedia di mode developer")
	}
	return nil
}

func screenerPath(a []string, q url.Values) string {
	q.Del("all_instruments")
	return "/broker-inventory/results"
}

func screenerDev(a []string, q url.Values) string {
	for from, to := range map[string]string{"startDate": "from", "endDate": "to", "brokerCode": "broker", "dir": "order", "minAvgValue": "min_avg_value"} {
		if v := q.Get(from); v != "" {
			q.Set(to, v)
		}
		q.Del(from)
	}
	return "/screener/brokers"
}

// reportCharged prints the X-PTB-Tokens-Charged header and the next page.
func reportCharged(res *api.Response) {
	if flagQuiet {
		return
	}
	if res.TokensCharged != nil {
		ui.Notef("%s", ui.Dim(i18n.Tf("Token terpotong: %d", *res.TokensCharged)))
	}
	var m struct {
		NextCursor string `json:"next_cursor"`
	}
	if len(res.Meta) > 0 && json.Unmarshal(res.Meta, &m) == nil && m.NextCursor != "" {
		ui.Notef("%s", ui.Dim(i18n.Tf("Halaman berikutnya: --cursor %s", m.NextCursor)))
	}
}

// ── developer mode for member features ─────────────────────────────────────

// devMemberPath maps a member route to its PTB API v1 route (the key owner's
// own data). ok=false: the route has no v1 equivalent.
func devMemberPath(p string) (string, bool) {
	switch {
	case p == "/alerts" || strings.HasPrefix(p, "/alerts/"):
		return "/me" + p, true
	case p == "/episodes" || strings.HasPrefix(p, "/episodes/"):
		return "/me" + p, true
	case strings.HasPrefix(p, "/journal/"):
		return "/me" + p, true
	case p == "/me/watchlist", p == "/me/notifications", p == "/me/notifications/read":
		return p, true
	}
	return "", false
}

// memberCall runs one member-feature call in the current mode and returns the
// data. Developer mode calls /v1 with the key and reports Kredit on stderr.
func memberCall(ctx context.Context, method, path string, q url.Values, body []byte) (json.RawMessage, error) {
	if mode() == modeDeveloper {
		dp, ok := devMemberPath(path)
		if !ok {
			return nil, errDeveloperMode()
		}
		c, _, err := devClient()
		if err != nil {
			return nil, err
		}
		var res *api.DevResponse
		if method == "GET" {
			res, err = c.Get(ctx, dp, q, "")
		} else {
			res, err = c.Do(ctx, method, dp, q, body, api.NewIdempotencyKey())
		}
		if err != nil {
			return nil, err
		}
		reportDevBilling(res.Billing)
		return res.Data, nil
	}
	c, _, err := client(ctx)
	if err != nil {
		return nil, err
	}
	var res *api.Response
	if method == "GET" {
		res, err = c.Get(ctx, path, q, api.Options{})
	} else {
		res, err = c.Send(ctx, method, path, q, body)
	}
	if err != nil {
		return nil, err
	}
	return res.Data, nil
}

func renderData(data json.RawMessage) error { return ui.Render(os.Stdout, data, format()) }
