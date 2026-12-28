package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// captureStd runs f with stdout and stderr redirected and returns both.
func captureStd(t *testing.T, f func()) (string, string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	ro, wo, _ := os.Pipe()
	re, we, _ := os.Pipe()
	os.Stdout, os.Stderr = wo, we
	outC, errC := make(chan string), make(chan string)
	go func() { b, _ := io.ReadAll(ro); outC <- string(b) }()
	go func() { b, _ := io.ReadAll(re); errC <- string(b) }()
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()
	f()
	_ = wo.Close()
	_ = we.Close()
	return <-outC, <-errC
}

// dataServer answers like the member data routes ({data, meta} without the
// success wrapper, charge in X-PTB-Tokens-Charged) and the /v1 API.
func dataServer(t *testing.T, out *[]seenReq) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := seenReq{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Idem: r.Header.Get("Idempotency-Key")}
		b, _ := io.ReadAll(r.Body)
		if len(b) > 0 {
			_ = json.Unmarshal(b, &s.Body)
		}
		*out = append(*out, s)
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			w.Header().Set("X-PTB-Credits-Charged", "1")
			_, _ = w.Write([]byte(`{"data":{"ok":true},"billing":{"unit":"kredit","credits_charged":1,"balance_after":99}}`))
			return
		}
		w.Header().Set("X-PTB-Tokens-Charged", "1")
		_, _ = w.Write([]byte(`{"data":[{"code":"BBCA"}],"meta":{"next_cursor":"c2"},"billing":{"unit":"kredit","credits_charged":0}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// runDevCLI is runCLI with a Developers key (developer mode, /v1).
func runDevCLI(t *testing.T, srvURL string, args ...string) error {
	t.Helper()
	resetFlags(rootCmd)
	t.Setenv("PTB_CONFIG_DIR", t.TempDir())
	t.Setenv("PTB_API_URL", srvURL)
	t.Setenv("PTB_DEV_API_URL", srvURL+"/v1")
	t.Setenv("PTB_API_KEY", "ptbk_live_secretvalue")
	t.Setenv("NO_COLOR", "1")
	rootCmd.SetArgs(append(args, "--output", "json"))
	return rootCmd.Execute()
}

// Paths and query names of the 14 data tools, member (/data) and developer (/v1).
func TestDataToolRoutes(t *testing.T) {
	cases := []struct {
		args               []string
		member, dev, query string
	}{
		{[]string{"orderbook", "bbca", "--date", "2026-12-12"}, "/data/stocks/BBCA/orderbook", "/v1/stocks/BBCA/orderbook", "date=2026-12-12"},
		{[]string{"quote", "bbca"}, "/data/stocks/BBCA/quote", "/v1/stocks/BBCA/quote", ""},
		{[]string{"technical", "BBCA", "--date", "2026-12-12"}, "/data/stocks/BBCA/technical", "/v1/stocks/BBCA/technical", "date=2026-12-12"},
		{[]string{"performance", "BBCA", "--periods", "1d,1w"}, "/data/stocks/BBCA/performance", "/v1/stocks/BBCA/performance", "periods=1d%2C1w"},
		{[]string{"pressure", "BBCA"}, "/data/stocks/BBCA/pressure", "/v1/stocks/BBCA/pressure", ""},
		{[]string{"compare", "bbca", "bbri,bmri", "--days", "66"}, "/data/compare", "/v1/compare", "days=66&symbols=BBCA%2CBBRI%2CBMRI"},
		{[]string{"radar", "market", "--tab", "acc", "--limit", "5"}, "/data/radar/market", "/v1/radar/market", "limit=5&tab=acc"},
		{[]string{"radar", "technical", "--symbols", "BBCA,BBRI", "--date", "2026-12-12"}, "/data/radar/technical", "/v1/radar/technical", "date=2026-12-12&symbols=BBCA%2CBBRI"},
		{[]string{"technical", "BBCA", "--rsi-period", "21", "--series"}, "/data/stocks/BBCA/technical", "/v1/stocks/BBCA/technical", "rsi_period=21&series=true"},
		{[]string{"radar", "anomaly", "--min-ratio", "0.2", "--min-turnover", "1000"}, "/data/radar/anomaly", "/v1/radar/anomaly", "min_ratio=0.2&min_turnover=1000"},
		{[]string{"movers", "--type", "gainer", "--min-value", "5"}, "/data/market/movers", "/v1/market/movers", "min_value=5&type=gainer"},
		{[]string{"sectors", "clusters", "--per-sector", "5"}, "/data/indices/ihsg/clusters", "/v1/indices/ihsg/clusters", "per_sector=5"},
		{[]string{"quadrant", "--symbol", "bbca", "--who", "shark", "--period", "3m"}, "/data/stocks/BBCA/brokers/quadrant", "/v1/stocks/BBCA/brokers/quadrant", "period=3m&who=shark"},
		{[]string{"rankings", "--by", "net"}, "/data/rankings/trade-flow", "/v1/rankings/trade-flow", "by=net"},
		{[]string{"movers", "--limit", "10"}, "/data/market/movers", "/v1/market/movers", "limit=10"},
		{[]string{"eod", "--sort", "value", "--order", "desc", "--cursor", "c1", "--fields", "code,close"}, "/data/market/eod", "/v1/market/eod", "cursor=c1&fields=code%2Cclose&order=desc&sort=value"},
		{[]string{"quadrant", "--symbol", "bbca", "--from", "2026-12-01", "--to", "2026-12-12"}, "/data/stocks/BBCA/brokers/quadrant", "/v1/stocks/BBCA/brokers/quadrant", "from=2026-12-01&to=2026-12-12"},
		{[]string{"quadrant", "--broker", "yp"}, "/data/brokers/YP/quadrant", "/v1/brokers/YP/quadrant", ""},
		{[]string{"sectors", "rotation"}, "/data/indices/ihsg/sectors/rotation", "/v1/indices/ihsg/sectors/rotation", ""},
		{[]string{"sectors", "contributors"}, "/data/indices/ihsg/contributors", "/v1/indices/ihsg/contributors", ""},
		{[]string{"market-action", "action", "--interval", "5m"}, "/data/market/action", "/v1/market/action", "interval=5m"},
		{[]string{"market-action", "flow"}, "/data/market/flow", "/v1/market/flow", ""},
		{[]string{"index-activity", "IHSG", "LQ45"}, "/data/indices/activity", "/v1/indices/activity", "codes=IHSG%2CLQ45"},
	}
	for _, c := range cases {
		var seen []seenReq
		srv := dataServer(t, &seen)
		if err := runCLI(t, srv.URL, c.args...); err != nil || len(seen) != 1 {
			t.Fatalf("%v: %v %+v", c.args, err, seen)
		}
		if seen[0].Method != "GET" || seen[0].Path != c.member || seen[0].Query != c.query {
			t.Fatalf("member %v: %+v, want %s?%s", c.args, seen[0], c.member, c.query)
		}
		if err := runDevCLI(t, srv.URL, c.args...); err != nil || len(seen) != 2 {
			t.Fatalf("dev %v: %v %+v", c.args, err, seen)
		}
		if seen[1].Path != c.dev || seen[1].Query != c.query {
			t.Fatalf("dev %v: %+v, want %s?%s", c.args, seen[1], c.dev, c.query)
		}
	}
}

// Data tools are not the quote→confirm flow: one GET, the header's charge on
// stderr, the next page hinted, stdout only data, never the key.
func TestDataToolReportsChargeNotKey(t *testing.T) {
	var seen []seenReq
	srv := dataServer(t, &seen)
	stdout, stderr := captureStd(t, func() {
		if err := runCLI(t, srv.URL, "eod"); err != nil {
			t.Error(err)
		}
	})
	if len(seen) != 1 || seen[0].Path == "/quote" {
		t.Fatalf("one data call, no quote: %+v", seen)
	}
	if !strings.Contains(stderr, "Token terpotong: 1") || !strings.Contains(stderr, "--cursor c2") {
		t.Fatalf("stderr %q", stderr)
	}
	if strings.Contains(stdout, "billing") || strings.Contains(stdout, "Token") || !strings.Contains(stdout, "BBCA") {
		t.Fatalf("stdout must be data only: %q", stdout)
	}
	stdout, stderr = captureStd(t, func() {
		_ = runDevCLI(t, srv.URL, "--verbose", "quote", "BBCA")
	})
	if strings.Contains(stderr+stdout, "secretvalue") || !strings.Contains(stdout, "credits_charged") {
		t.Fatalf("dev output must carry Kredit billing and never the key: %q %q", stdout, stderr)
	}
}

// Bad path parameters are refused before any request: no traversal, no
// injection of another route or query.
func TestPathParamsValidated(t *testing.T) {
	var seen []seenReq
	srv := dataServer(t, &seen)
	bad := [][]string{
		{"quote", "../me"},
		{"quote", "BB/CA"},
		{"orderbook", "BBCA?x=1"},
		{"technical", "%2e%2e"},
		{"radar", "../../admin"},
		{"radar", "bogus"},
		{"radar", "technical"},
		{"compare", "BBCA", "BBRI", "--days", "60"},
		{"movers", "--limit", "500"},
		{"sectors", "x/../../y"},
		{"market-action", "eod"},
		{"quadrant"},
		{"quadrant", "--symbol", "BBCA", "--broker", "YP"},
		{"quadrant", "--broker", "../x"},
		{"quadrant", "--symbol", "BB/CA"},
		{"compare", "BB/CA"},
		{"index-activity", "../x"},
		{"screener", "--days", "30", "--broker", "Y/P"},
		{"alert", "delete", "..", "--yes"},
		{"alert", "update", "../x", "--pause", "--yes"},
		{"episode", "reveal", "..", "naik"},
		{"journal", "read", "event-audit", "--id", "../../x"},
		{"journal", "read", "daily-day", "--date", ".."},
		{"journal", "write", "delete-note", "--id", "a/b", "--yes"},
		{"journal", "thesis", "close", "..", "--version", "1", "--yes"},
	}
	for _, args := range bad {
		if err := runCLI(t, srv.URL, args...); err == nil {
			t.Fatalf("%v accepted", args)
		}
		if err := runDevCLI(t, srv.URL, args...); err == nil {
			t.Fatalf("dev %v accepted", args)
		}
	}
	if len(seen) != 0 {
		t.Fatalf("requests sent for invalid input: %+v", seen)
	}
	for _, id := range []string{"..", ".", "a/b", "a?b", "", strings.Repeat("a", 65)} {
		if validID("ID", id) == nil {
			t.Fatalf("validID(%q) accepted", id)
		}
	}
	for _, id := range []string{"674a1b", "ep_123", "a.b-c"} {
		if validID("ID", id) != nil {
			t.Fatalf("validID(%q) refused", id)
		}
	}
}

// Developer mode reaches the /v1 member routes instead of refusing; writes
// keep their confirmation.
func TestDeveloperModeMemberFeatures(t *testing.T) {
	var seen []seenReq
	srv := dataServer(t, &seen)
	ok := []struct {
		args                []string
		method, path, query string
	}{
		{[]string{"watchlist"}, "GET", "/v1/me/watchlist", ""},
		{[]string{"watchlist", "add", "bbca", "--yes"}, "POST", "/v1/me/watchlist", ""},
		{[]string{"alert", "list", "--symbol", "bbca"}, "GET", "/v1/me/alerts", "autopilot=1&symbol=BBCA"},
		{[]string{"alert", "create", "price", "bbca", "--price", "9000", "--accept-cost"}, "POST", "/v1/me/alerts", ""},
		{[]string{"alert", "update", "a1", "--pause", "--yes"}, "PATCH", "/v1/me/alerts/a1", ""},
		{[]string{"alert", "delete", "a1", "--yes"}, "DELETE", "/v1/me/alerts/a1", ""},
		{[]string{"notifications", "list", "--limit", "5"}, "GET", "/v1/me/notifications", "limit=5"},
		{[]string{"notifications", "read", "--all"}, "POST", "/v1/me/notifications/read", ""},
		{[]string{"journal", "read", "summary", "--from", "2026-12-01"}, "GET", "/v1/me/journal/summary", "from=2026-12-01"},
		{[]string{"journal", "write", "create-note", "--data", `{"title":"x"}`, "--yes"}, "POST", "/v1/me/journal/notes", ""},
		{[]string{"journal", "thesis", "list"}, "GET", "/v1/me/journal/theses", ""},
		{[]string{"episode", "get", "--mode", "blind"}, "POST", "/v1/me/episodes", ""},
		{[]string{"episode", "reveal", "ep_1", "naik"}, "POST", "/v1/me/episodes/ep_1/reveal", ""},
		{[]string{"guide", "net-flow"}, "GET", "/v1/guide", "feature=net-flow&locale=id"},
		{[]string{"extreme-results", "--year", "2026"}, "GET", "/v1/reference/extreme-results", "year=2026"},
		{[]string{"screener", "--from", "2026-11-01", "--to", "2026-11-30", "--broker", "yp", "--order", "asc", "--min-avg-value", "0", "--all-instruments"},
			"GET", "/v1/screener/brokers", "all_instruments=true&broker=yp&from=2026-11-01&min_avg_value=0&order=asc&to=2026-11-30"},
	}
	for _, c := range ok {
		n := len(seen)
		if err := runDevCLI(t, srv.URL, c.args...); err != nil || len(seen) != n+1 {
			t.Fatalf("%v: %v %+v", c.args, err, seen[n:])
		}
		s := seen[n]
		if s.Method != c.method || s.Path != c.path || (c.query != "" && s.Query != c.query) {
			t.Fatalf("%v: %+v, want %s %s?%s", c.args, s, c.method, c.path, c.query)
		}
		if s.Method != "GET" && s.Idem == "" {
			t.Fatalf("%v: write without Idempotency-Key", c.args)
		}
	}
	// Writes still ask first: without --yes and without a terminal, nothing is sent.
	n := len(seen)
	for _, args := range [][]string{
		{"alert", "delete", "a1"},
		{"alert", "update", "a1", "--pause"},
		{"watchlist", "remove", "BBCA"},
		{"journal", "write", "delete-note", "--id", "n1"},
		{"journal", "thesis", "close", "t1", "--version", "2"},
		{"alert", "create", "price", "BBCA", "--price", "9000"}, // no --accept-cost
	} {
		if err := runDevCLI(t, srv.URL, args...); err == nil {
			t.Fatalf("%v ran without confirmation", args)
		}
	}
	if len(seen) != n {
		t.Fatalf("unconfirmed writes were sent: %+v", seen[n:])
	}
	// The member screener keeps its own query names and never sends the v1-only flag.
	if err := runCLI(t, srv.URL, "screener", "--from", "2026-11-01", "--to", "2026-11-30", "--order", "asc", "--all-instruments"); err != nil {
		t.Fatal(err)
	}
	q, _ := url.ParseQuery(seen[len(seen)-1].Query)
	if seen[len(seen)-1].Path != "/broker-inventory/results" || q.Get("startDate") != "2026-11-01" || q.Get("dir") != "asc" || q.Has("all_instruments") {
		t.Fatalf("member screener %+v", seen[len(seen)-1])
	}
	// --extreme has no v1 equivalent: refused, not silently dropped.
	if err := runDevCLI(t, srv.URL, "screener", "--days", "30", "--extreme"); err == nil {
		t.Fatal("--extreme must be refused in developer mode")
	}
	// Paid live commands still refuse in developer mode (use `ptb api`).
	if err := runDevCLI(t, srv.URL, "orderflow", "BBCA"); err == nil {
		t.Fatal("orderflow must refuse in developer mode")
	}
}
