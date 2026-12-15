package cmd

import (
	"net/url"
	"strings"
	"testing"
)

// Every data command must map to an MCP tool and build the same path as the
// PTB MCP server (mcp/src/client.ts).
func TestSpecPaths(t *testing.T) {
	want := map[string]string{
		"ptb_get_orderflow":         "/live/orderflow/BBCA",
		"ptb_get_heatmap":           "/live/heatmap/BBCA",
		"get_broker_summary":        "/broker-inventory/summary",
		"get_broker_stalker":        "/broker-stalker/data",
		"ptb_get_stock_profile":     "/stocks/BBCA",
		"ptb_get_corporate_actions": "/corporate-action/symbol/BBCA",
		"ptb_get_index_flow":        "/indices/BBCA/flow",
		"ptb_get_scripless":         "/scripless/ticker/BBCA",
		"ptb_get_calendar":          "/calendar",
		"ptb_get_book_events":       "/live/book-events/BBCA",
		"ptb_get_top_brokers":       "/broker-stalker/top",
		// member data tools (mcp/src/datatools.ts): /api/v2/mcp/data/*
		"ptb_get_orderbook":           "/data/stocks/BBCA/orderbook",
		"ptb_get_quote":               "/data/stocks/BBCA/quote",
		"ptb_get_technical":           "/data/stocks/BBCA/technical",
		"ptb_get_performance":         "/data/stocks/BBCA/performance",
		"ptb_get_pressure":            "/data/stocks/BBCA/pressure",
		"ptb_compare":                 "/data/compare",
		"ptb_get_trade_flow_rankings": "/data/rankings/trade-flow",
		"ptb_get_movers":              "/data/market/movers",
		"ptb_get_eod":                 "/data/market/eod",
		"ptb_get_index_activity":      "/data/indices/activity",
	}
	seen := map[string]bool{}
	for _, s := range specs {
		if s.Tool == "" || seen[s.Tool] {
			t.Fatalf("spec %q: missing or duplicate tool %q", s.Use, s.Tool)
		}
		seen[s.Tool] = true
		if strings.Contains(s.Tool, "broker_flow") {
			t.Fatal("Broker Flow was removed from MCP and must not be in the CLI")
		}
		if p, ok := want[s.Tool]; ok {
			args := []string{}
			if s.NArgs+s.OptArgs > 0 {
				args = []string{"bbca"}
			}
			if got := s.Path(args, url.Values{}); got != p {
				t.Fatalf("%s: path %s, want %s", s.Tool, got, p)
			}
		}
		if s.Paid != "" && s.NArgs != 1 {
			t.Fatalf("paid tool %s must take a symbol", s.Tool)
		}
	}
	if len(seen) != 46 {
		t.Fatalf("%d data commands, want 46 (every member MCP read tool except the 3 account ones, plus the 14 data tools)", len(seen))
	}
}

func TestStockFullAndBrokerQuery(t *testing.T) {
	for _, s := range specs {
		switch s.Tool {
		case "ptb_get_stock_profile":
			q := url.Values{"full": {"true"}}
			if p := s.Path([]string{"adro"}, q); p != "/stocks/ADRO/full" || q.Get("full") != "" {
				t.Fatalf("full: %s %v", p, q)
			}
		case "get_broker_stalker":
			q := url.Values{}
			s.Path([]string{"yp"}, q)
			if q.Get("brokerCode") != "YP" || q.Has("brokers") || q.Has("useNet") {
				t.Fatalf("stalker query %v", q)
			}
			for _, f := range s.Flags {
				if f.Query == "topN" || f.Query == "useNet" {
					t.Fatalf("stalker flag %+v: the web sends limit, not topN/useNet", f)
				}
			}
		case "ptb_get_top_brokers":
			names := []string{}
			for _, f := range s.Flags {
				names = append(names, f.Name)
			}
			if strings.Join(names, ",") != "type,days,limit" {
				t.Fatalf("broker top flags %v: the backend reads type, days and limit", names)
			}
		case "ptb_get_most_active":
			names := []string{}
			for _, f := range s.Flags {
				names = append(names, f.Name)
			}
			if strings.Join(names, ",") != "date,by,limit" {
				t.Fatalf("most-active flags %v: the backend reads date, by and limit", names)
			}
		}
	}
}

// Every access level the server catalog uses must have a label for `ptb tools list`.
func TestAccessLabels(t *testing.T) {
	for _, a := range []string{"sinyal", "token", "account", "member"} {
		if accessLabel[a] == "" {
			t.Errorf("accessLabel[%q] kosong", a)
		}
	}
}
