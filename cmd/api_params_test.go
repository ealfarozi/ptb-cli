package cmd

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// testdata/api_params.json is what the PTB API reads: every GET of the
// published OpenAPI with its query names, choices and bounds. The member
// routes (/data/*) read the same parameters.
type apiParam struct {
	Required bool     `json:"required,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	Min      *int     `json:"min,omitempty"`
	Max      *int     `json:"max,omitempty"`
}

func apiParams(t *testing.T) map[string]map[string]apiParam {
	t.Helper()
	b, err := os.ReadFile("testdata/api_params.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]map[string]apiParam
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if len(m) < 50 {
		t.Fatalf("only %d endpoints", len(m))
	}
	return m
}

var updateParams = flag.Bool("update-params", false, "rewrite testdata/api_params.json from PTB_SPEC_URL")

// testdata/api_params.json is the published API today. It reads the network,
// so it only runs with PTB_SPEC_URL (.github/workflows/api-sync.yml, daily): PTB_SPEC_URL=https://developers.papertobillion.com/openapi.json
func TestAPIParamsAreCurrent(t *testing.T) {
	src := os.Getenv("PTB_SPEC_URL")
	if src == "" {
		t.Skip("PTB_SPEC_URL is not set")
	}
	res, err := http.Get(src) //nolint:gosec // address set by the workflow
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	type schema struct {
		Ref     string   `json:"$ref"`
		Type    any      `json:"type"`
		Enum    []any    `json:"enum"`
		Minimum *float64 `json:"minimum"`
		Maximum *float64 `json:"maximum"`
	}
	type param struct {
		Ref      string `json:"$ref"`
		Name, In string
		Required bool
		Schema   schema
	}
	var spec struct {
		Paths      map[string]map[string]json.RawMessage
		Components struct {
			Parameters map[string]param
			Schemas    map[string]schema
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&spec); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d %v", src, res.StatusCode, err)
	}
	now := map[string]map[string]apiParam{}
	for p, ops := range spec.Paths {
		raw, ok := ops["get"]
		if !ok {
			continue
		}
		var op struct{ Parameters []param }
		if err := json.Unmarshal(raw, &op); err != nil {
			t.Fatal(p, err)
		}
		now[p] = map[string]apiParam{}
		for _, q := range op.Parameters {
			if q.Ref != "" {
				q = spec.Components.Parameters[path.Base(q.Ref)]
			}
			if q.In != "query" {
				continue
			}
			s := q.Schema
			if s.Ref != "" {
				s = spec.Components.Schemas[path.Base(s.Ref)]
			}
			a := apiParam{Required: q.Required}
			for _, e := range s.Enum {
				a.Enum = append(a.Enum, fmt.Sprint(e))
			}
			if s.Type == "integer" {
				a.Min, a.Max = whole(s.Minimum), whole(s.Maximum)
			}
			now[p][q.Name] = a
		}
	}
	if *updateParams {
		b, _ := json.MarshalIndent(now, "", " ")
		if err := os.WriteFile("testdata/api_params.json", append(b, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	old := apiParams(t)
	for p := range now {
		if !reflect.DeepEqual(now[p], old[p]) {
			t.Errorf("%s changed in the API: %s", p, diffParams(old[p], now[p]))
		}
	}
	for p := range old {
		if _, ok := now[p]; !ok {
			t.Errorf("%s is gone from the API", p)
		}
	}
	if t.Failed() {
		t.Log("update with: PTB_SPEC_URL=" + src + " go test ./cmd -run TestAPIParamsAreCurrent -update-params, then follow the other failing tests")
	}
}

func whole(f *float64) *int {
	if f == nil {
		return nil
	}
	n := int(*f)
	return &n
}

func diffParams(old, now map[string]apiParam) string {
	a, _ := json.Marshal(old)
	b, _ := json.Marshal(now)
	return string(a) + " -> " + string(b)
}

var braces = regexp.MustCompile(`\{\w+\}`)

// endpoint finds the API endpoint of a request path (fixed paths first).
func endpoint(api map[string]map[string]apiParam, target string) (string, bool) {
	if _, ok := api[target]; ok {
		return target, true
	}
	for p := range api {
		if regexp.MustCompile("^" + braces.ReplaceAllString(p, "[^/]+") + "$").MatchString(target) {
			return p, true
		}
	}
	return "", false
}

// strictServer refuses what the real API refuses: an unknown path, a missing
// required parameter, a value outside its choices or bounds. It also refuses
// a parameter the API would ignore.
func strictServer(t *testing.T, bad *[]string) *httptest.Server {
	api := apiParams(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		say := func(s string) { *bad = append(*bad, r.URL.String()+": "+s) }
		_, _ = w.Write([]byte(`{"data":{}}`))
		target := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/v1"), "/api/v2/mcp")
		p, ok := endpoint(api, strings.TrimPrefix(target, "/data"))
		if !ok {
			say("no such endpoint")
			return
		}
		q := r.URL.Query()
		for name, a := range api[p] {
			if a.Required && q.Get(name) == "" {
				say(name + " is required")
			}
		}
		for name := range q {
			a, ok := api[p][name]
			v := q.Get(name)
			n, err := strconv.Atoi(v)
			switch {
			case !ok:
				say(name + " is not read by the API")
			case len(a.Enum) > 0 && !slices.Contains(a.Enum, v):
				say(name + " must be one of " + strings.Join(a.Enum, ","))
			case (a.Min != nil || a.Max != nil) && (err != nil || (a.Min != nil && n < *a.Min) || (a.Max != nil && n > *a.Max)):
				say(name + " is out of range")
			}
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func dataCommands() []dataSpec {
	var out []dataSpec
	for _, s := range specs {
		if s.Charged || s.Tool == "ptb_get_extreme_results" {
			out = append(out, s)
		}
	}
	return out
}

// Every example in help and README of the data commands works against the API,
// for members and for developer keys. `ptb compare --days 60` did not.
func TestDataExamplesAreAcceptedByTheAPI(t *testing.T) {
	names := map[string]bool{}
	var lines []string
	for _, s := range dataCommands() {
		names[strings.Fields(s.Use)[0]] = true
		if s.Example == "" && !s.Hidden {
			t.Errorf("%s has no example", s.Use)
		}
		lines = append(lines, strings.Split(s.Example, "\n")...)
	}
	readmes, _ := filepath.Glob("../README*.md")
	if len(readmes) != 6 {
		t.Fatalf("%d READMEs", len(readmes))
	}
	for _, f := range readmes {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile("`(ptb [^`]+)`").FindAllStringSubmatch(string(b), -1) {
			lines = append(lines, m[1])
		}
	}
	var bad []string
	srv := strictServer(t, &bad)
	n := 0
	for _, l := range lines {
		l = strings.TrimSpace(l)
		f := strings.Fields(l)
		if len(f) < 2 || f[0] != "ptb" || !names[f[1]] || strings.ContainsAny(l, "<[|…") {
			continue
		}
		n++
		if err := runCLI(t, srv.URL, f[1:]...); err != nil {
			t.Errorf("%s: %v", l, err)
		}
		if err := runDevCLI(t, srv.URL, f[1:]...); err != nil {
			t.Errorf("developer mode, %s: %v", l, err)
		}
	}
	if n < 20 {
		t.Fatalf("ran only %d examples", n)
	}
	for _, b := range bad {
		t.Error(b)
	}
}

// Each data command offers exactly what its endpoint reads: a missing flag
// makes data unreachable (`ptb radar technical` lacked the required symbols),
// an extra one is refused or ignored by the server.
func TestDataFlagsMatchTheAPI(t *testing.T) {
	api := apiParams(t)
	// before_seq pages the running session by trade; the CLI pages by cursor.
	skip := map[string]bool{"before_seq": true}
	views := map[string][]string{
		"ptb_get_radar":         {"market", "anomaly", "technical"},
		"ptb_get_sectors":       {"sectors", "rotation", "contributors", "clusters"},
		"ptb_get_market_action": {"action", "flow"},
		"ptb_get_quadrant":      {"symbol", "broker"},
	}
	for _, s := range dataCommands() {
		vs := views[s.Tool]
		if vs == nil {
			vs = []string{"BBCA"}
		}
		for _, v := range vs {
			args, base := []string{v}, url.Values{}
			if s.Tool == "ptb_get_quadrant" {
				args, base = nil, url.Values{v: {"YP"}}
			}
			pq := url.Values{}
			for k := range base {
				pq.Set(k, base.Get(k))
			}
			p, ok := endpoint(api, s.Dev(args, pq))
			if !ok {
				t.Errorf("%s %s: no endpoint", s.Tool, v)
				continue
			}
			want := api[p]
			flags := map[string]flagSpec{}
			for _, f := range s.Flags {
				name := f.Query
				if name == "" {
					name = f.Name
				}
				flags[name] = f
			}
			if s.Symbols != "" {
				flags[s.Symbols] = flagSpec{Name: s.Symbols}
			}
			for name, a := range want {
				f, ok := flags[name]
				if skip[name] {
					continue
				}
				if !ok {
					t.Errorf("%s %s: no flag for %s", s.Tool, v, name)
					continue
				}
				for _, e := range a.Enum {
					if f.validate(e) != nil {
						t.Errorf("%s %s: --%s refuses %s", s.Tool, v, f.Name, e)
					}
				}
				if len(a.Enum) > 0 && f.Type != tEnum {
					t.Errorf("%s: --%s must list its choices", s.Tool, f.Name)
				}
				if a.Min != nil && (f.Type != tInt || f.Min != *a.Min) || a.Max != nil && f.Max != *a.Max {
					t.Errorf("%s %s: --%s range differs from the API", s.Tool, v, f.Name)
				}
			}
			for name := range flags {
				if _, ok := want[name]; ok || base.Has(name) || s.Check == nil || (s.Tool == "ptb_get_quadrant" && (name == "symbol" || name == "broker")) {
					if !ok && s.Check == nil {
						t.Errorf("%s: the API does not read %s", s.Tool, name)
					}
					continue
				}
				q := url.Values{name: {"1"}}
				for k := range base {
					q.Set(k, base.Get(k))
				}
				if s.Check(args, q) == nil {
					t.Errorf("%s %s accepts %s, which the API does not read", s.Tool, v, name)
				}
			}
		}
	}
}

// Choices ignore case, like the API, and reach the server in its spelling.
func TestChoicesIgnoreCase(t *testing.T) {
	var bad []string
	srv := strictServer(t, &bad)
	for _, a := range [][]string{
		{"rankings", "--by", "NET", "--order", "Desc"}, {"radar", "MARKET", "--tab", "ACC"}, {"quadrant", "--symbol", "bbca", "--period", "YTD"},
		{"market-action", "Action", "--interval", "5M"}, {"eod", "--board", "rg"}, {"radar", "technical", "--symbols", "bbca,bbri"},
	} {
		if err := runCLI(t, srv.URL, a...); err != nil {
			t.Errorf("%v: %v", a, err)
		}
	}
	for _, b := range bad {
		t.Error(b)
	}
	for _, a := range [][]string{{"radar", "technical"}, {"radar", "market", "--symbols", "BBCA"}, {"compare", "BBCA", "BBRI", "--days", "60"},
		{"quadrant", "--broker", "YP", "--who", "shark"}, {"movers", "--min-value", "NaN"}, {"radar", "technical", "--symbols", "BB/CA"}} {
		if err := runCLI(t, srv.URL, a...); err == nil {
			t.Errorf("%v accepted", a)
		}
	}
}
