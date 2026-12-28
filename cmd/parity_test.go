package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/ealfarozi/ptb-cli/internal/ui"
)

type apiParam struct {
	Enum    []any    `json:"enum"`
	Minimum *float64 `json:"minimum"`
	Maximum *float64 `json:"maximum"`
}

func apiParams(t *testing.T) map[string]map[string]apiParam {
	t.Helper()
	raw, err := os.ReadFile("testdata/api-params.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]map[string]apiParam
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// apiPathsOf: the endpoints a data command reads, one per positional choice.
var apiPathsOf = map[string][]string{
	"ptb_get_radar":         {"/radar/market", "/radar/anomaly", "/radar/technical"},
	"ptb_get_sectors":       {"/indices/ihsg/sectors", "/indices/ihsg/sectors/rotation", "/indices/ihsg/contributors", "/indices/ihsg/clusters"},
	"ptb_get_market_action": {"/market/action", "/market/flow"},
	"ptb_get_quadrant":      {"/stocks/{symbol}/brokers/quadrant", "/brokers/{code}/quadrant"},
	"ptb_get_net_flow":      nil, "ptb_get_bubbles": nil, "get_broker_summary": nil,
}

// One contract for every channel: a data command offers what the API reads,
// with the same choices and limits. Refresh with scripts/api-params.py.
func TestDataCommandsMatchAPI(t *testing.T) {
	api := apiParams(t)
	check := func(s dataSpec, paths []string, notInCLI ...string) {
		want := map[string]apiParam{}
		for _, p := range paths {
			if api[p] == nil {
				t.Fatalf("%s: %s is not in the API", s.Tool, p)
			}
			for k, v := range api[p] {
				if old, ok := want[k]; ok && len(old.Enum) > 0 {
					v.Enum = append(append([]any{}, old.Enum...), v.Enum...)
				}
				want[k] = v
			}
		}
		have := map[string]flagSpec{}
		if s.Symbols != "" {
			have[s.Symbols] = flagSpec{Name: s.Symbols}
		}
		for _, f := range s.Flags {
			q := f.Query
			if q == "" {
				q = f.Name
			}
			have[q] = f
		}
		if s.Tool == "ptb_get_quadrant" { // they pick the path
			delete(have, "symbol")
			delete(have, "broker")
		}
		for _, k := range notInCLI {
			delete(want, k)
		}
		for k, f := range have {
			p, ok := want[k]
			if !ok {
				t.Errorf("%s --%s: the API does not read %q", s.Use, f.Name, k)
				continue
			}
			allowed := map[string]bool{}
			for _, v := range p.Enum {
				allowed[fmt.Sprint(v)] = true
			}
			for _, v := range f.Enum {
				if len(allowed) > 0 && !allowed[v] {
					t.Errorf("%s --%s=%s: refused by the API", s.Use, f.Name, v)
				}
				delete(allowed, v)
			}
			if f.Type == tEnum && len(allowed) > 0 {
				t.Errorf("%s --%s: missing choices %v", s.Use, f.Name, allowed)
			}
			if p.Maximum != nil && f.Type == tInt && f.Max != int(*p.Maximum) {
				t.Errorf("%s --%s: max %d, API %v", s.Use, f.Name, f.Max, *p.Maximum)
			}
		}
		var miss []string
		for k := range want {
			if _, ok := have[k]; !ok {
				miss = append(miss, k)
			}
		}
		sort.Strings(miss)
		if len(miss) > 0 {
			t.Errorf("%s: no flag for %v", s.Use, miss)
		}
	}
	for _, s := range dataToolSpecs {
		paths := apiPathsOf[s.Tool]
		if paths == nil {
			tpl := s.Dev([]string{"SYMB"}, map[string][]string{})
			paths = []string{strings.Replace(tpl, "SYMB", "{symbol}", 1)}
		}
		// before_seq walks today's trades and is billed in Kredit: `ptb api` only
		check(s, paths, "before_seq")
	}
}

// Names and fixed choices are case-insensitive, like the API.
func TestFlagsIgnoreCase(t *testing.T) {
	if v := enumF("tf", "", "", "1m", "1H").fold("1h"); v != "1H" {
		t.Fatal(v)
	}
	for _, all := range [][]dataSpec{specs, dataToolSpecs} {
		for _, s := range all {
			for _, f := range s.Flags {
				for _, v := range f.Enum {
					for _, o := range []string{strings.ToUpper(v), strings.ToLower(v)} {
						if got := f.fold(o); got != v {
							t.Errorf("%s --%s %s → %s", s.Use, f.Name, o, got)
						}
					}
				}
			}
		}
	}
	args := []string{"Technical"}
	if err := checkEnumArg("market", "technical")(args, nil); err != nil || args[0] != "technical" {
		t.Fatal(err, args)
	}
	c, _, err := rootCmd.Find([]string{"Broker", "SUMMARY"})
	if err != nil || c.Name() != "summary" {
		t.Fatalf("command names: %v %v", c, err)
	}
	if c.Flags().Lookup("INVESTOR") == nil || c.Flags().Lookup("From") == nil {
		t.Fatal("flag names must ignore case")
	}
	if _, err := ui.ParseFormat("JSON"); err != nil {
		t.Fatal(err)
	}
}
