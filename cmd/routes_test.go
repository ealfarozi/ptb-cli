package cmd

import (
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
)

var updateRoutes = flag.Bool("update-routes", false, "rewrite testdata/routes.txt")

// routeRuns are command lines that together call every member route of the
// CLI. Every command must appear here or in noMemberRoute.
func routeRuns() []string {
	runs := strings.Split(strings.TrimSpace(`
whoami
account status
billing history
billing estimate orderflow BBCA
tokens balance
tools list
doctor
alert list
alert create price BBCA --condition crossing_up --price 9000 --accept-cost
alert update id1 --pause --yes
alert delete id1 --yes
notifications list
notifications read --all
watchlist
watchlist add BBCA --yes
watchlist remove BBCA --yes
calendar --days 30
episode get --mode chart_cut
episode reveal id1 naik
journal thesis list
journal thesis save --symbol BBCA --reason uji --yes
journal thesis save --id id1 --version 2 --reason uji --yes
journal thesis close id1 --version 3 --status closed --yes
journal profile get
journal profile save --style swing --yes
book BBCA
rt BBCA
rt BBCA --big --yes
broker-stalker YP
broker stalker YP
broker foreign-list
broker activity YP
broker inventory BBCA
broker inventory BBCA --brokers YP
broker net-position BBCA --days 5
broker price BBCA
broker summary BBCA
broker top
screener --days 5
foreign-flow
stock BBCA
stock BBCA --full
index
index IHSG
index-flow
index-ptb
extreme-results
premarket
picks today
picks history
scripless
scripless BBCA
scripless BBCA --mode history
scripless --mode top
corporate-action
corporate-action BBCA
most-active
bubbles
net-flow
orderflow BBCA
big-trades BBCA
book-events BBCA
auction-hub BBCA
heatmap BBCA
done-trades BBCA
volume-profile BBCA
quote BBCA
orderbook BBCA
technical BBCA
performance BBCA
pressure BBCA
compare BBCA BBRI
radar market
radar anomaly
radar technical --symbols BBCA
rankings
movers
eod
quadrant --symbol BBCA
quadrant --broker YP
sectors sectors
sectors rotation
sectors contributors
sectors clusters
market-action action
market-action flow
index-activity`), "\n")
	list := strings.Join(strings.Fields(strings.SplitN(journalReadCmd.Long, ":", 2)[1]), " ")
	for _, r := range regexp.MustCompile(`[a-z]+(-[a-z]+)*`).FindAllString(regexp.MustCompile(`\([^)]*\)`).ReplaceAllString(list, ""), -1) {
		runs = append(runs, "journal read "+r+" --id id1 --date 2026-12-11")
	}
	for a := range journalWrites {
		runs = append(runs, "journal write "+a+" --id id1 --date 2026-12-11 --data {} --yes")
	}
	return runs
}

// noMemberRoute: local commands, sign-in, the public guide and developer keys.
var noMemberRoute = map[string]bool{}

func init() {
	for _, c := range []string{"", "agent instructions", "api", "auth login", "auth logout", "auth status", "login", "logout", "config get",
		"config list", "config reset", "config set", "credits", "guide", "tools describe", "update", "update check", "version"} {
		noMemberRoute[strings.TrimSpace("ptb "+c)] = true
	}
}

// testdata/routes.txt is every member route the CLI calls, recorded from the
// commands themselves. The backend's CI reads this file from the main branch
// and fails when the server does not serve one of them, so it must never be
// edited by hand: go test ./cmd -run TestRoutesFile -update-routes
func TestRoutesFile(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.Method+" "+routePattern(r.URL.Path)] = true
		mu.Unlock()
		if strings.HasPrefix(r.URL.Path, "/stream/") {
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusForbidden) // ends the follow command at once
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"free":true,"exact":true}}`))
	}))
	t.Cleanup(srv.Close)

	ran := map[string]bool{}
	for _, line := range routeRuns() {
		args := strings.Fields(line)
		c, _, err := rootCmd.Find(args)
		if err != nil {
			t.Errorf("%s: %v", line, err)
			continue
		}
		ran[c.CommandPath()] = true
		// The follow commands end with the 403 of the sample server.
		if err := runCLI(t, srv.URL, args...); err != nil && args[0] != "rt" && args[0] != "book" {
			t.Errorf("%s: %v", line, err)
		}
	}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		p := c.CommandPath()
		if p == "ptb help" || p == "ptb completion" { // cobra's own
			return
		}
		if c.Runnable() && !ran[p] && !noMemberRoute[p] {
			t.Errorf("%s is new: add it to routeRuns, or to noMemberRoute when it calls no member route", p)
		}
		for _, s := range c.Commands() {
			walk(s)
		}
	}
	walk(rootCmd)

	var l []string
	for r := range seen {
		l = append(l, r)
	}
	sort.Strings(l)
	got := strings.Join(l, "\n") + "\n"
	const file = "testdata/routes.txt"
	if *updateRoutes {
		if err := os.WriteFile(file, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(want), "\r\n", "\n") != got {
		t.Errorf("%s is not what the CLI calls. Run: go test ./cmd -run TestRoutesFile -update-routes\n%s", file, got)
	}
}

// routePattern replaces the sample arguments of routeRuns.
func routePattern(p string) string {
	seg := strings.Split(p, "/")
	for i, s := range seg {
		switch s {
		case "BBCA", "YP", "IHSG", "COMPOSITE", "id1", "2026-12-11":
			seg[i] = ":x"
		}
	}
	return strings.Join(seg, "/")
}
