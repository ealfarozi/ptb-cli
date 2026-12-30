package cmd

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"testing"

	"github.com/ealfarozi/ptb-cli/internal/ui"
)

var updateTools = flag.Bool("update-tools", false, "rewrite testdata/tools.json")

type recordedParam struct {
	Flag    string   `json:"flag,omitempty"` // empty: a positional argument
	Type    string   `json:"type,omitempty"`
	Enum    []string `json:"enum,omitempty"`
	Min     int      `json:"min,omitempty"`
	Max     int      `json:"max,omitempty"`
	Default string   `json:"default,omitempty"`
}

// testdata/tools.json lists, for every data command, the MCP tool it mirrors
// and the parameters it sends. The backend's CI compares it with the tools
// (mcp/test/cli.test.ts there), so a filter, choice, bound or default that
// differs between the CLI and MCP fails. Recorded, never edited:
// go test ./cmd -run TestToolsFile -update-tools
func TestToolsFile(t *testing.T) {
	type command struct {
		Use    string                   `json:"use"`
		Tool   string                   `json:"tool"`
		Params map[string]recordedParam `json:"params"`
	}
	var out []command
	for _, s := range specs {
		c := command{Use: s.Use, Tool: s.Tool, Params: map[string]recordedParam{}}
		if s.Parent != "" {
			c.Use = s.Parent + " " + s.Use
		}
		if s.Tool == "" {
			t.Errorf("%s has no MCP tool", c.Use)
		}
		if s.Symbols != "" {
			c.Params[s.Symbols] = recordedParam{}
		}
		for _, f := range s.Flags {
			if f.Deprecated != "" {
				continue
			}
			name := f.Query
			if name == "" {
				name = f.Name
			}
			typ := f.Type
			if f.Bool {
				typ = "bool"
			}
			c.Params[name] = recordedParam{Flag: f.Name, Type: typ, Enum: f.Enum, Min: f.Min, Max: f.Max, Default: f.Default}
		}
		out = append(out, c)
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(out); err != nil {
		t.Fatal(err)
	}
	const file = "testdata/tools.json"
	if *updateTools {
		if err := os.WriteFile(file, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	old, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(old, []byte("\r\n"), []byte("\n")), b.Bytes()) {
		t.Errorf("%s is not what the commands offer. Run: go test ./cmd -run TestToolsFile -update-tools", file)
	}
}

// Command, flag and format names ignore case, like the API's parameters.
func TestNamesIgnoreCase(t *testing.T) {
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
