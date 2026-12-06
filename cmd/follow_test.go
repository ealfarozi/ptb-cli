package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// bigServer: probe prices 3 tokens at start; the stream sends one Big Trade
// and ends with the given reason.
func bigServer(t *testing.T, seen *[]string, reason string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r.URL.Path+"?"+r.URL.RawQuery)
		if r.URL.Query().Get("probe") == "1" {
			w.Write([]byte(`{"success":true,"data":{"start":3,"perSecond":1,"free":false,"catchUp":2}}`))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"k\":\"billing\",\"billing\":{\"charged\":3,\"total\":3}}\n\n")
		fmt.Fprint(w, "data: {\"s\":\"BBCA\",\"k\":\"big\",\"p99\":500000000,\"t\":[[1765000000000,9800,6000,1]]}\n\n")
		fmt.Fprintf(w, "event: end\ndata: {\"reason\":%q,\"total\":10}\n\n", reason)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRTBigNeedsMaxTokens(t *testing.T) {
	var seen []string
	srv := bigServer(t, &seen, "BUDGET_EXCEEDED")
	if err := runCLI(t, srv.URL, "rt", "bbca", "--big", "--yes"); err == nil {
		t.Fatal("paid stream without --max-tokens must be refused")
	}
	for _, s := range seen {
		if !strings.Contains(s, "probe=1") {
			t.Fatalf("only the free probe may run without a cap, got %v", seen)
		}
	}
}

func TestRTBigSendsCapAndStopsAtBudget(t *testing.T) {
	var seen []string
	srv := bigServer(t, &seen, "BUDGET_EXCEEDED")
	if err := runCLI(t, srv.URL, "rt", "BBCA", "--big", "--yes", "--max-tokens", "10"); err != nil {
		t.Fatalf("budget end is a normal stop: %v", err)
	}
	if len(seen) != 2 || !strings.Contains(seen[1], "max_tokens=10") || !strings.Contains(seen[1], "symbols=BBCA") {
		t.Fatalf("stream must carry max_tokens: %v", seen)
	}
}

func TestRTBigCapBelowStartRefused(t *testing.T) {
	var seen []string
	srv := bigServer(t, &seen, "")
	if err := runCLI(t, srv.URL, "rt", "BBCA", "--big", "--yes", "--max-tokens", "2"); err == nil || len(seen) != 1 {
		t.Fatalf("start 3 > cap 2 must stop before the stream: %v %v", err, seen)
	}
}

func TestRTBigNoTokensExit(t *testing.T) {
	var seen []string
	srv := bigServer(t, &seen, "INSUFFICIENT_TOKENS")
	err := runCLI(t, srv.URL, "rt", "BBCA", "--big", "--yes", "--max-tokens", "50")
	var ee *exitError
	if err == nil || !errorsAs(err, &ee) || ee.code != 5 {
		t.Fatalf("want exit 5 (tokens), got %v", err)
	}
}

func TestBookSnapshotFree(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path+"?"+r.URL.RawQuery)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"s\":\"BBCA\",\"k\":\"book\",\"b\":[[9800,10,2]],\"o\":[[9825,5,1]],\"last\":9800}\n\n")
		fmt.Fprint(w, "data: {\"s\":\"TLKM\",\"k\":\"denied\"}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done() // a follow stream never ends by itself: the snapshot must return on its own
	}))
	t.Cleanup(srv.Close)
	done := make(chan error, 1)
	go func() { done <- runCLI(t, srv.URL, "book", "BBCA,TLKM") }()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(seen) != 1 || !strings.HasPrefix(seen[0], "/stream/book?symbols=BBCA%2CTLKM") {
		t.Fatalf("book: %v", seen)
	}
}

func TestParseSymbols(t *testing.T) {
	if s, err := parseSymbols([]string{"bbca, tlkm", "BBCA"}); err != nil || strings.Join(s, ",") != "BBCA,TLKM" {
		t.Fatalf("%v %v", s, err)
	}
	if _, err := parseSymbols([]string{"BB-CA"}); err == nil {
		t.Fatal("invalid code accepted")
	}
	if _, err := parseSymbols([]string{"A,B,C,D,E,F,G,H,I,J,K"}); err == nil {
		t.Fatal("11 symbols accepted")
	}
}

func errorsAs(err error, target **exitError) bool {
	for err != nil {
		if e, ok := err.(*exitError); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
