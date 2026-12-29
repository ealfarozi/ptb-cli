package cmd

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

var updateWrites = flag.Bool("update-writes", false, "rewrite testdata/writes.json")

// writeRuns is one member's session of changes, by flags and by --data. The
// ids are samples: a run that creates a record names the one it stands for,
// and the backend puts the real id in its place.
var writeRuns = []struct {
	Save string
	Args []string
}{
	{"aaaaaaaaaaaaaaaaaaaaaaa1", []string{"journal", "write", "create-account", "--data", `{"label":"Utama","broker":"XL","buyFeePct":0.15,"sellFeePct":0.25}`}},
	{"aaaaaaaaaaaaaaaaaaaaaaa2", []string{"journal", "write", "create-event", "--data", `{"accountId":"aaaaaaaaaaaaaaaaaaaaaaa1","kind":"BUY","symbol":"BBCA","date":"2026-12-02","shares":1000,"price":6000,"note":"Entry"}`}},
	{"", []string{"journal", "write", "save-daily", "--date", "2026-12-02", "--data", `{"plan":"Tunggu 6.000","mood":"Tenang"}`}},
	{"aaaaaaaaaaaaaaaaaaaaaaa3", []string{"journal", "thesis", "save", "--symbol", "bbca", "--title", "Rebound", "--reason", "Akumulasi asing", "--review-date", "2027-01-15"}},
	{"", []string{"journal", "thesis", "save", "--id", "aaaaaaaaaaaaaaaaaaaaaaa3", "--version", "1", "--data", `{"invalidation":[{"kind":"price_close","op":"below","value":8800}]}`}},
	{"", []string{"journal", "thesis", "close", "aaaaaaaaaaaaaaaaaaaaaaa3", "--version", "2", "--status", "invalidated"}},
	{"", []string{"journal", "profile", "save", "--style", "swing", "--horizon", "1-4 minggu", "--risk-pct", "1", "--fee-buy-pct", "0.15", "--fee-sell-pct", "0.25", "--max-positions", "5", "--tone", "singkat", "--rule", "jangan averaging down"}},
	{"", []string{"watchlist", "add", "bbca", "tlkm"}},
	{"", []string{"watchlist", "remove", "tlkm"}},
	{"aaaaaaaaaaaaaaaaaaaaaaa4", []string{"alert", "create", "price", "bbca", "--condition", "crossing_up", "--price", "6500", "--trigger", "once_day", "--note", "Resisten", "--expires-days", "7", "--accept-cost"}},
	{"", []string{"alert", "update", "aaaaaaaaaaaaaaaaaaaaaaa4", "--price", "6600"}},
	{"", []string{"alert", "update", "aaaaaaaaaaaaaaaaaaaaaaa4", "--pause"}},
	{"", []string{"alert", "update", "aaaaaaaaaaaaaaaaaaaaaaa4", "--resume", "--accept-cost"}},
	{"", []string{"alert", "delete", "aaaaaaaaaaaaaaaaaaaaaaa4"}},
	{"aaaaaaaaaaaaaaaaaaaaaaa5", []string{"alert", "create", "big_trade", "bbca", "--min-value", "5000000000", "--side", "BUY", "--accept-cost"}},
	{"", []string{"alert", "delete", "aaaaaaaaaaaaaaaaaaaaaaa5"}},
	{"", []string{"alert", "create", "close_bars", "bbca", "--condition", "less", "--price", "5800", "--tf", "15m", "--bars", "3", "--accept-cost"}},
	{"", []string{"alert", "create", "delta", "bbca", "--condition", "greater", "--tf", "5m", "--bars", "12", "--threshold", "0.35", "--accept-cost"}},
	{"aaaaaaaaaaaaaaaaaaaaaaa6", []string{"alert", "create", "giveback", "bbca", "--threshold", "5", "--ref-price", "6500", "--accept-cost"}},
	{"", []string{"alert", "delete", "aaaaaaaaaaaaaaaaaaaaaaa6"}},
	{"", []string{"alert", "create", "foreign_net", "bbca", "--condition", "negative_streak", "--days", "3", "--accept-cost"}},
	{"", []string{"alert", "create", "broker_net", "bbca", "--condition", "flip_sell", "--broker", "AK", "--accept-cost"}},
	{"", []string{"alert", "create", "thesis", "bbca", "--mode", "all", "--thesis-id", "aaaaaaaaaaaaaaaaaaaaaaa3", "--conditions", `[{"kind":"foreign_net","condition":"flip"}]`, "--accept-cost"}},
	{"", []string{"notifications", "read", "--all"}},
}

var regexpFlag = regexp.MustCompile(`--[a-z-]+`)

type writeStep struct {
	Run  string `json:"run"`
	Save string `json:"save,omitempty"`
	Sent struct {
		Method string          `json:"method"`
		Path   string          `json:"path"`
		Body   json.RawMessage `json:"body,omitempty"`
	} `json:"sent"`
}

// testdata/writes.json is what those commands really send. The backend's CI
// reads it from the main branch, sends it to its real handlers and checks
// that every field is stored, so it must never be edited by hand:
// go test ./cmd -run TestWritesFile -update-writes
func TestWritesFile(t *testing.T) {
	var last writeStep
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			last.Sent.Method, last.Sent.Path = r.Method, r.URL.Path
			b, _ := io.ReadAll(r.Body)
			last.Sent.Body = bytes.TrimSpace(b)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
	}))
	t.Cleanup(srv.Close)

	used := map[string]bool{}
	var out bytes.Buffer
	for i, r := range writeRuns {
		last = writeStep{Run: strings.Join(r.Args, " "), Save: r.Save}
		c, _, err := rootCmd.Find(r.Args)
		if err != nil {
			t.Fatal(err)
		}
		if err := runCLI(t, srv.URL, append(append([]string{}, r.Args...), "--yes")...); err != nil {
			t.Fatalf("%s: %v", last.Run, err)
		}
		for _, a := range r.Args {
			if strings.HasPrefix(a, "--") {
				used[c.CommandPath()+" "+a] = true
			}
		}
		var line bytes.Buffer
		enc := json.NewEncoder(&line)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(last); err != nil {
			t.Fatal(err)
		}
		out.WriteString(map[bool]string{true: "[\n", false: ",\n"}[i == 0])
		out.Write(bytes.TrimSpace(line.Bytes()))
	}
	out.WriteString("\n]\n")

	// Every flag that fills a body is in the file.
	for _, cmd := range []string{"alert create", "journal thesis save", "journal profile save"} {
		c, _, err := rootCmd.Find(strings.Fields(cmd))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(c.LocalNonPersistentFlags().FlagUsages(), "\n") {
			if f := regexpFlag.FindString(l); f != "" && f != "--help" && !used[c.CommandPath()+" "+f] {
				t.Errorf("ptb %s %s is not in writeRuns", cmd, f)
			}
		}
	}

	const file = "testdata/writes.json"
	if *updateWrites {
		if err := os.WriteFile(file, out.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != out.String() {
		t.Errorf("%s is not what the CLI sends. Run: go test ./cmd -run TestWritesFile -update-writes", file)
	}
}
