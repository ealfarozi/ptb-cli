package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type seenReq struct {
	Method, Path, Query, Idem string
	Body                      map[string]interface{}
}

// resetFlags clears values and Changed state left by an earlier Execute.
func resetFlags(c *cobra.Command) {
	reset := func(f *pflag.Flag) {
		if sv, ok := f.Value.(pflag.SliceValue); ok {
			_ = sv.Replace(nil)
		} else {
			_ = f.Value.Set(f.DefValue)
		}
		f.Changed = false
	}
	c.Flags().VisitAll(reset)
	c.PersistentFlags().VisitAll(reset)
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}

// runCLI executes ptb against a mock member API and returns the requests.
func runCLI(t *testing.T, srvURL string, args ...string) error {
	t.Helper()
	resetFlags(rootCmd)
	t.Setenv("PTB_CONFIG_DIR", t.TempDir())
	t.Setenv("PTB_API_URL", srvURL)
	t.Setenv("PTB_DEV_API_URL", srvURL+"/v1")
	t.Setenv("PTB_API_KEY", "ptb_testkey")
	t.Setenv("NO_COLOR", "1")
	rootCmd.SetArgs(append(args, "--output", "json"))
	return rootCmd.Execute()
}

func mockServer(t *testing.T, out *[]seenReq) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := seenReq{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Idem: r.Header.Get("Idempotency-Key")}
		b, _ := io.ReadAll(r.Body)
		if len(b) > 0 {
			_ = json.Unmarshal(b, &s.Body)
		}
		*out = append(*out, s)
		if r.URL.Path == "/journal/profile" && r.Method == "GET" {
			w.Write([]byte(`{"success":true,"data":{"style":"swing","riskPct":1,"updatedAt":"x"}}`))
			return
		}
		w.Write([]byte(`{"success":true,"data":{"ok":true}}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAlertCommands(t *testing.T) {
	var seen []seenReq
	srv := mockServer(t, &seen)
	if err := runCLI(t, srv.URL, "alert", "create", "price", "bbca", "--price", "9000"); err == nil || len(seen) != 0 {
		t.Fatalf("create without --accept-cost must fail before any call: %v %v", err, seen)
	}
	if err := runCLI(t, srv.URL, "alert", "create", "price", "bbca", "--condition", "crossing_up", "--price", "9000", "--note", "tembus", "--accept-cost"); err != nil {
		t.Fatal(err)
	}
	s := seen[0]
	if s.Method != "POST" || s.Path != "/alerts" || s.Body["kind"] != "price" || s.Body["symbol"] != "BBCA" ||
		s.Body["acceptCost"] != true || s.Body["price"] != 9000.0 || s.Body["message"] != "tembus" || s.Body["bars"] != nil {
		t.Fatalf("create %+v", s)
	}
	if err := runCLI(t, srv.URL, "alert", "update", "a1", "--resume"); err == nil {
		t.Fatal("resume without --accept-cost must fail")
	}
	if err := runCLI(t, srv.URL, "alert", "update", "a1", "--resume", "--accept-cost", "--yes"); err != nil {
		t.Fatal(err)
	}
	s = seen[len(seen)-1]
	if s.Method != "PATCH" || s.Path != "/alerts/a1" || s.Body["action"] != "resume" || s.Body["acceptCost"] != true {
		t.Fatalf("update %+v", s)
	}
	if err := runCLI(t, srv.URL, "alert", "delete", "a1"); err == nil {
		t.Fatal("delete without a terminal needs --yes")
	}
	if err := runCLI(t, srv.URL, "alert", "delete", "a1", "--yes"); err != nil || seen[len(seen)-1].Method != "DELETE" {
		t.Fatalf("delete %v %+v", err, seen)
	}
	if err := runCLI(t, srv.URL, "alert", "list", "--symbol", "bbca"); err != nil || seen[len(seen)-1].Query != "autopilot=1&symbol=BBCA" {
		t.Fatalf("list %v %+v", err, seen[len(seen)-1])
	}
}

func TestNotificationsAndWatchlist(t *testing.T) {
	var seen []seenReq
	srv := mockServer(t, &seen)
	if err := runCLI(t, srv.URL, "notifications", "list", "--limit", "5", "--unread"); err != nil || seen[0].Path != "/me/notifications" || seen[0].Query != "limit=5&unreadOnly=true" {
		t.Fatalf("%v %+v", err, seen)
	}
	if err := runCLI(t, srv.URL, "notifications", "read", "--all"); err != nil || seen[1].Body["all"] != true {
		t.Fatalf("%v %+v", err, seen)
	}
	if err := runCLI(t, srv.URL, "watchlist", "add", "bbca,tlkm", "--yes"); err != nil {
		t.Fatal(err)
	}
	s := seen[2]
	if s.Method != "POST" || s.Path != "/me/watchlist" || s.Body["action"] != "add" || len(s.Body["symbols"].([]interface{})) != 2 {
		t.Fatalf("%+v", s)
	}
	if err := runCLI(t, srv.URL, "watchlist", "remove", "BBCA1", "--yes"); err == nil {
		t.Fatal("invalid symbol accepted")
	}
}

func TestThesisProfileEpisodeCalendar(t *testing.T) {
	var seen []seenReq
	srv := mockServer(t, &seen)
	if err := runCLI(t, srv.URL, "journal", "thesis", "save", "--symbol", "bbca", "--reason", "akumulasi"); err == nil {
		t.Fatal("thesis save without --yes and without a terminal must refuse")
	}
	if err := runCLI(t, srv.URL, "journal", "thesis", "save", "--symbol", "bbca", "--reason", "akumulasi", "--yes"); err != nil || seen[0].Method != "POST" || seen[0].Path != "/journal/theses" || seen[0].Body["symbol"] != "BBCA" {
		t.Fatalf("%v %+v", err, seen)
	}
	if err := runCLI(t, srv.URL, "journal", "thesis", "save", "--id", "t1", "--reason", "x", "--yes"); err == nil {
		t.Fatal("edit without --version accepted")
	}
	if err := runCLI(t, srv.URL, "journal", "thesis", "close", "t1", "--version", "2", "--yes"); err != nil {
		t.Fatal(err)
	}
	s := seen[len(seen)-1]
	if s.Path != "/journal/theses/t1/close" || s.Body["status"] != "closed" || s.Body["version"] != 2.0 {
		t.Fatalf("%+v", s)
	}
	if err := runCLI(t, srv.URL, "journal", "thesis", "list"); err != nil || seen[len(seen)-1].Query != "" {
		t.Fatalf("list must not send a default status: %v %+v", err, seen[len(seen)-1])
	}
	if err := runCLI(t, srv.URL, "journal", "profile", "save", "--risk-pct", "2", "--rule", "a", "--rule", "b", "--yes"); err != nil {
		t.Fatal(err)
	}
	s = seen[len(seen)-1]
	if s.Method != "PUT" || s.Body["style"] != "swing" || s.Body["riskPct"] != 2.0 || s.Body["updatedAt"] != nil || len(s.Body["analystRules"].([]interface{})) != 2 {
		t.Fatalf("profile must merge with the current one: %+v", s)
	}
	if err := runCLI(t, srv.URL, "episode", "get", "--mode", "blind"); err != nil || seen[len(seen)-1].Path != "/episodes" || seen[len(seen)-1].Body["mode"] != "blind" {
		t.Fatalf("%v %+v", err, seen[len(seen)-1])
	}
	if err := runCLI(t, srv.URL, "episode", "get", "--mode", "Red_Flag", "--difficulty", "HARD", "--symbol", "bbca"); err != nil ||
		seen[len(seen)-1].Body["mode"] != "red_flag" || seen[len(seen)-1].Body["difficulty"] != "hard" || seen[len(seen)-1].Body["symbol"] != "BBCA" {
		t.Fatalf("choices ignore case: %v %+v", err, seen[len(seen)-1])
	}
	if err := runCLI(t, srv.URL, "episode", "reveal", "ep1", "naik", "--reason", "MA20"); err != nil || seen[len(seen)-1].Path != "/episodes/ep1/reveal" || seen[len(seen)-1].Body["choice"] != "naik" {
		t.Fatalf("%v %+v", err, seen[len(seen)-1])
	}
	if err := runCLI(t, srv.URL, "calendar", "--from", "2026-12-01", "--to", "2026-12-31"); err != nil || seen[len(seen)-1].Path != "/calendar" {
		t.Fatalf("%v %+v", err, seen[len(seen)-1])
	}
}

// A finished session of book-events is free: no quote, no idempotency key.
func TestBookEventsPastDateIsFree(t *testing.T) {
	var seen []seenReq
	srv := mockServer(t, &seen)
	if err := runCLI(t, srv.URL, "book-events", "bbca", "--date", "2026-12-01"); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 1 || seen[0].Path != "/live/book-events/BBCA" || !strings.Contains(seen[0].Query, "date=2026-12-01") || seen[0].Idem != "" {
		t.Fatalf("%+v", seen)
	}
}

func TestAPIPost(t *testing.T) {
	var seen []seenReq
	srv := mockServer(t, &seen)
	t.Setenv("PTB_API_KEY", "ptbk_live_x")
	run := func(args ...string) error {
		resetFlags(rootCmd)
		t.Setenv("PTB_CONFIG_DIR", t.TempDir())
		t.Setenv("PTB_DEV_API_URL", srv.URL+"/v1")
		rootCmd.SetArgs(append(args, "--output", "json"))
		return rootCmd.Execute()
	}
	body := `{"items":[{"id":"a","path":"/market/eod"}]}`
	if err := run("api", "-X", "POST", "/quota/estimate", "--data", body); err != nil || seen[0].Method != "POST" || seen[0].Path != "/v1/quota/estimate" || seen[0].Idem != "" {
		t.Fatalf("%v %+v", err, seen)
	}
	if err := run("api", "-X", "POST", "/batch", "--data", body); err == nil {
		t.Fatal("batch without --yes and without a terminal must refuse")
	}
	if err := run("api", "-X", "POST", "/v1/batch", "--data", body, "--yes"); err != nil || seen[1].Path != "/v1/batch" || seen[1].Idem == "" {
		t.Fatalf("batch must carry an Idempotency-Key: %v %+v", err, seen)
	}
	if err := run("api", "-X", "POST", "/stocks/BBCA/orderflow", "--data", body); err == nil {
		t.Fatal("POST outside /batch and /quota/estimate accepted")
	}
	if err := run("api", "-X", "POST", "/batch", "--data", "nope", "--yes"); err == nil {
		t.Fatal("invalid JSON accepted")
	}
}
