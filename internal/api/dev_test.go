package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
)

func TestDevClientBillingAndErrors(t *testing.T) {
	var seen string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("Authorization") + " " + r.URL.String()
		if r.URL.Path == "/v1/stocks/BBCA/orderflow" {
			w.Write([]byte(`{"data":[{"close":1}],"meta":{"returned":1},"billing":{"credits_charged":5,"balance_after":95,"rule":"x"}}`))
			return
		}
		w.WriteHeader(402)
		w.Write([]byte(`{"error":{"code":"insufficient_credits","message":"Saldo Kredit tidak cukup"}}`))
	}))
	defer srv.Close()
	c := NewDev(srv.URL+"/v1", "ptbk_live_x", 0)
	res, err := c.Get(context.Background(), "/v1/stocks/BBCA/orderflow", url.Values{"tf": {"5m"}}, "")
	if err != nil || res.Billing.CreditsCharged != 5 || res.Billing.Unit != "kredit" || *res.Billing.BalanceAfter != 95 {
		t.Fatalf("%v %+v", err, res)
	}
	if seen != "Bearer ptbk_live_x /v1/stocks/BBCA/orderflow?tf=5m" {
		t.Fatal(seen)
	}
	_, err = c.Get(context.Background(), "/stocks/BBCA/technical", nil, "")
	if ExitCode(err) != ExitTokens {
		t.Fatalf("insufficient credits must exit 5: %v", err)
	}
}

func TestDevGetSendsKeyReusedOnRetry(t *testing.T) {
	var mu sync.Mutex
	var keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		n := len(keys)
		mu.Unlock()
		if n == 1 {
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close() // network failure
			return
		}
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer srv.Close()
	c := NewDev(srv.URL+"/v1", "ptbk_live_x", 0)
	if _, err := c.Get(context.Background(), "/market/net-flow", nil, ""); err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 || keys[0] == "" || keys[0] != keys[1] {
		t.Fatalf("keys %v", keys)
	}
	if _, err := c.Get(context.Background(), "/market/net-flow", nil, "mine"); err != nil || keys[2] != "mine" {
		t.Fatalf("%v %v", err, keys)
	}
}
