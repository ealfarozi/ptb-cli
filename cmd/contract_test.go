package cmd

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var update = flag.Bool("update", false, "rewrite testdata/*.golden")

func golden(t *testing.T, name, got string) {
	t.Helper()
	p := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("%v (run `go test ./cmd -update`)", err)
	}
	if string(want) != got {
		t.Fatalf("%s differs; review and run `go test ./cmd -update`.\n--- got ---\n%s", p, got)
	}
}

// The command tree and every flag is the public scripting contract: any
// change shows up in this golden file and must be deliberate.
func TestCommandTreeGolden(t *testing.T) {
	var b strings.Builder
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Name() == "completion" || c.Name() == "help" {
			return
		}
		line := c.CommandPath()
		if c.Hidden {
			line += " [hidden]"
		}
		if len(c.Aliases) > 0 {
			line += " aliases=" + strings.Join(c.Aliases, ",")
		}
		if !c.Runnable() {
			line += " [group]"
		}
		fmt.Fprintf(&b, "%s  # %s\n", line, c.Use)
		fs := c.LocalNonPersistentFlags()
		if c == rootCmd {
			fs = c.PersistentFlags()
		}
		fs.VisitAll(func(f *pflag.Flag) {
			if f.Name == "help" {
				return // added lazily by cobra once a command has run (test order)
			}
			sh := ""
			if f.Shorthand != "" {
				sh = " -" + f.Shorthand
			}
			hid := ""
			if f.Hidden {
				hid = " [hidden]"
			}
			def := f.DefValue
			if f.Name == "profile" {
				def = "default" // PTB_PROFILE may be set in the environment
			}
			fmt.Fprintf(&b, "    --%s%s %s=%q%s  %s\n", f.Name, sh, f.Value.Type(), def, hid, f.Usage)
		})
		for _, s := range c.Commands() {
			walk(s)
		}
	}
	walk(rootCmd)
	golden(t, "commands.golden", b.String())
}

func TestExtremeResultsHiddenButRunnable(t *testing.T) {
	c, _, err := rootCmd.Find([]string{"extreme-results"})
	if err != nil || !c.Hidden || !c.Runnable() {
		t.Fatalf("extreme-results must be hidden and runnable: %v %v", c, err)
	}
}

func TestWhoamiHasNoStatusAlias(t *testing.T) {
	c, _, _ := rootCmd.Find([]string{"status"})
	if c != rootCmd {
		t.Fatalf("`ptb status` must not resolve (was a whoami alias): %s", c.CommandPath())
	}
	for _, p := range [][]string{{"auth", "status"}, {"auth", "login"}, {"auth", "logout"}, {"whoami"}, {"login"}, {"logout"}, {"notif"}, {"running-trade"}} {
		if c, _, err := rootCmd.Find(p); err != nil || c == rootCmd {
			t.Fatalf("%v must resolve", p)
		}
	}
}

// ── exit codes and the json error envelope ─────────────────────────────────

func runExec(t *testing.T, srvURL string, args ...string) (int, string) {
	t.Helper()
	resetFlags(rootCmd)
	t.Setenv("PTB_CONFIG_DIR", t.TempDir())
	t.Setenv("PTB_API_URL", srvURL)
	t.Setenv("PTB_API_KEY", "ptb_testkey")
	t.Setenv("NO_COLOR", "1")
	var stderr bytes.Buffer
	rootCmd.SetErr(&stderr)
	defer rootCmd.SetErr(nil)
	code := execute(context.Background(), args, &stderr)
	return code, stderr.String()
}

func TestExecuteExitCodesAndEnvelope(t *testing.T) {
	status := map[string]struct {
		http int
		body string
	}{
		"/market/most-active": {403, `{"success":false,"error":{"code":"NO_ACCESS","message":"butuh Prime"}}`},
		"/market/net-flow":    {402, `{"success":false,"error":{"code":"INSUFFICIENT_TOKENS","message":"saldo kurang"}}`},
		"/market/bubbles":     {429, `{"success":false,"error":"pelan-pelan"}`},
		"/picks/today":        {401, `{"success":false,"error":"x"}`},
		"/index-ptb/active":   {404, `{"success":false,"error":{"code":"NO_DATA","message":"kosong"}}`},
		"/watchlist":          {500, `{"success":false,"error":{"code":"INTERNAL","message":"down"}}`},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, ok := status[r.URL.Path]
		if !ok {
			s = status["/watchlist"]
		}
		w.WriteHeader(s.http)
		_, _ = w.Write([]byte(s.body))
	}))
	defer srv.Close()
	var out strings.Builder
	for _, args := range [][]string{
		{"most-active"},
		{"net-flow"},
		{"bubbles"},
		{"picks", "today"},
		{"index-ptb"},
		{"watchlist"},
		{"most-active", "--limit", "abc"},
		{"most-active", "--limit", "999"},
		{"broker", "summary"},
		{"most-active", "--bogus"},
		{"nope"},
		{"calendar"},
		{"orderflow", "BBCA", "--date", "24-11-2026"},
	} {
		code, j := runExec(t, srv.URL, append(args, "-o", "json")...)
		fmt.Fprintf(&out, "%s\nexit=%d %s", strings.Join(args, " "), code, j)
		if code != 0 && !strings.HasPrefix(j, `{"error":{"code":"`) {
			t.Fatalf("%v: not an envelope: %q", args, j)
		}
	}
	golden(t, "errors.golden", out.String())
}

// ── flags, ranges, symbols ──────────────────────────────────────────────────

func specFor(t *testing.T, tool string) (dataSpec, *cobra.Command) {
	t.Helper()
	for _, s := range specs {
		if s.Tool == tool {
			return s, buildDataCmd(s)
		}
	}
	t.Fatalf("no spec %s", tool)
	return dataSpec{}, nil
}

func query(t *testing.T, tool string, args ...string) (url.Values, string, error) {
	t.Helper()
	s, c := specFor(t, tool)
	var stderr bytes.Buffer
	c.SetErr(&stderr)
	if err := c.ParseFlags(args); err != nil {
		return nil, "", err
	}
	_, q, err := buildQuery(c, s, c.Flags().Args())
	return q, stderr.String(), err
}

func TestRangeMappingIsExplicit(t *testing.T) {
	want := map[string][2]string{
		"get_shark_screener":      {"startDate", "endDate"},
		"get_broker_net_position": {"startDate", "endDate"},
		"get_broker_summary":      {"from", "to"},
		"get_inventory_chart":     {"from", "to"},
		"get_price_chart":         {"from", "to"},
		"get_broker_stalker":      {"from", "to"},
		"ptb_get_broker_activity": {"from", "to"},
		"ptb_get_foreign_flow":    {"from", "to"},
		"ptb_get_picks_history":   {"from", "to"},
		"ptb_get_calendar":        {"from", "to"},
		"ptb_get_scripless":       {"from", "to"},
		"ptb_get_index":           {"from", "to"},
		"ptb_get_quadrant":        {"from", "to"},
		"ptb_get_net_flow":        {"from", "to"},
	}
	n := 0
	for _, s := range specs {
		if !s.hasRange() {
			continue
		}
		n++
		w, ok := want[s.Tool]
		if !ok {
			t.Fatalf("%s has --from/--to but no expected mapping in this test", s.Tool)
		}
		if s.flag("from").Query != w[0] || s.flag("to").Query != w[1] {
			t.Fatalf("%s maps to %s/%s, want %v", s.Tool, s.flag("from").Query, s.flag("to").Query, w)
		}
		if s.flag("from").Type != tDate || s.flag("to").Type != tDate {
			t.Fatalf("%s: range flags must be dates", s.Tool)
		}
	}
	if n != len(want) {
		t.Fatalf("%d range commands, want %d", n, len(want))
	}
}

func TestDaysShorthand(t *testing.T) {
	old := wibNow
	wibNow = func() time.Time { return time.Date(2026, 12, 8, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600)) }
	defer func() { wibNow = old }()
	q, _, err := query(t, "get_shark_screener", "--days", "7")
	if err != nil || q.Get("startDate") != "2026-12-02" || q.Get("endDate") != "2026-12-08" {
		t.Fatalf("%v %v", q, err)
	}
	q, _, err = query(t, "get_broker_summary", "--days", "1")
	if err != nil || q.Get("from") != "2026-12-08" || q.Get("to") != "2026-12-08" {
		t.Fatalf("%v %v", q, err)
	}
	if _, _, err := query(t, "get_broker_summary", "--days", "5", "--from", "2026-12-01"); err == nil {
		t.Fatal("--days with --from accepted")
	}
	if _, _, err := query(t, "get_broker_summary", "--days", "0"); err == nil {
		t.Fatal("--days 0 accepted")
	}
	// broker top keeps its own --days (trading days enum), no range shorthand.
	q, _, err = query(t, "ptb_get_top_brokers", "--days", "20")
	if err != nil || q.Get("days") != "20" || q.Get("from") != "" {
		t.Fatalf("broker top --days: %v %v", q, err)
	}
	if _, _, err := query(t, "ptb_get_top_brokers", "--days", "7"); err == nil {
		t.Fatal("broker top --days 7 accepted")
	}
}

func TestFlagValidation(t *testing.T) {
	bad := [][]string{
		{"ptb_get_most_active", "--limit", "x"},
		{"ptb_get_most_active", "--limit", "0"},
		{"ptb_get_most_active", "--limit", "1001"},
		{"ptb_get_most_active", "--by", "price"},
		{"ptb_get_most_active", "--date", "2026/12/01"},
		{"ptb_get_volume_profile", "--from-time", "9"},
		{"ptb_get_done_trades", "--offset", "-1"},
		{"ptb_get_heatmap", "--minutes", "121"},
		{"get_broker_summary", "--from", "2026-12-05", "--to", "2026-12-01"},
		{"get_shark_screener"},
		{"ptb_get_calendar", "--from", "2026-12-01"},
	}
	for _, b := range bad {
		if _, _, err := query(t, b[0], b[1:]...); err == nil || exitCodeOf(context.Background(), err) != 2 {
			t.Fatalf("%v: want usage error (exit 2), got %v", b, err)
		}
	}
	good := [][]string{
		{"ptb_get_most_active", "--limit", "200", "--by", "gainer", "--date", "2026-12-01"},
		{"ptb_get_volume_profile", "--from-time", "09:00", "--to-time", "11:30"},
		{"ptb_get_heatmap", "--minutes", "120", "--depth", "10"},
		{"get_shark_screener", "--from", "2026-11-01", "--to", "2026-11-24", "--page", "2"},
		{"get_broker_stalker", "--limit", "300"},
	}
	for _, g := range good {
		if _, _, err := query(t, g[0], g[1:]...); err != nil {
			t.Fatalf("%v: %v", g, err)
		}
	}
}

func TestSymbolLists(t *testing.T) {
	q, _, err := query(t, "get_inventory_chart", "bbca,tlkm", "ADRO", "bbca")
	if err != nil || q.Get("symbols") != "BBCA,TLKM,ADRO" {
		t.Fatalf("%v %v", q, err)
	}
	q, _, err = query(t, "ptb_get_net_flow", "BBCA", "TLKM")
	if err != nil || q.Get("symbols") != "BBCA,TLKM" {
		t.Fatalf("%v %v", q, err)
	}
	q, _, err = query(t, "ptb_get_net_flow")
	if err != nil || q.Has("symbols") {
		t.Fatalf("no symbols: %v %v", q, err)
	}
	if _, _, err := query(t, "get_inventory_chart", "BB-CA"); err == nil {
		t.Fatal("invalid symbol accepted")
	}
	a, _ := parseSymbols([]string{"bbca,tlkm"})
	b, _ := parseSymbols([]string{"BBCA", "TLKM"})
	if strings.Join(a, ",") != "BBCA,TLKM" || strings.Join(a, ",") != strings.Join(b, ",") {
		t.Fatalf("book/rt: %v != %v", a, b)
	}
	if _, err := parseSymbols(strings.Split("A,B,C,D,E,F,G,H,I,J,K", ",")); err == nil {
		t.Fatal("book/rt over 10 symbols accepted")
	}
	if _, err := parseSymbolList([]string{","}, 0); err == nil {
		t.Fatal("empty list accepted")
	}
}

func TestDeprecatedAliasWarns(t *testing.T) {
	q, warn, err := query(t, "ptb_get_net_flow", "--symbols", "bbca,tlkm")
	if err != nil || q.Get("symbols") != "BBCA,TLKM" {
		t.Fatalf("%v %v", q, err)
	}
	if strings.Count(warn, "\n") != 1 || !strings.Contains(warn, "--symbols usang") {
		t.Fatalf("want one-line warning, got %q", warn)
	}
	_, c := specFor(t, "ptb_get_net_flow")
	if f := c.Flags().Lookup("symbols"); f == nil || !f.Hidden {
		t.Fatal("--symbols must stay as a hidden alias")
	}
	q, _, _ = query(t, "ptb_get_net_flow", "ADRO", "--symbols", "BBCA")
	if q.Get("symbols") != "ADRO,BBCA" {
		t.Fatalf("args and --symbols must merge: %v", q)
	}
	if _, warn, _ := query(t, "ptb_get_net_flow", "BBCA"); warn != "" {
		t.Fatalf("no warning expected: %q", warn)
	}
}

func TestEnvOrForProfile(t *testing.T) {
	t.Setenv("PTB_PROFILE", "")
	if envOr("PTB_PROFILE", "default") != "default" {
		t.Fatal("empty PTB_PROFILE must fall back")
	}
	t.Setenv("PTB_PROFILE", "work")
	if envOr("PTB_PROFILE", "default") != "work" {
		t.Fatal("PTB_PROFILE ignored")
	}
}

func TestOutputFromArgs(t *testing.T) {
	for in, want := range map[string]string{"x -o json": "json", "x --output ndjson": "ndjson", "x --output=json": "json", "x -ojson": "json", "x": ""} {
		if got := outputFromArgs(strings.Fields(in)); got != want {
			t.Fatalf("%q: %q want %q", in, got, want)
		}
	}
}
