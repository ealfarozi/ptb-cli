package i18n

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// keyFuncs are the calls whose first argument is a message key.
var keyFuncs = map[string]bool{"T": true, "Tf": true, "Errorf": true, "New": true}

// literal returns the value of a string literal or a + chain of them.
func literal(e ast.Expr) (string, bool) {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(v.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if v.Op != token.ADD {
			return "", false
		}
		a, ok1 := literal(v.X)
		b, ok2 := literal(v.Y)
		return a + b, ok1 && ok2
	case *ast.ParenExpr:
		return literal(v.X)
	}
	return "", false
}

// sourceKeys scans the module's Go files (tests excluded) for i18n calls.
func sourceKeys(t *testing.T) map[string]string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{}
	fset := token.NewFileSet()
	err = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == ".claude" || info.Name() == "testdata" || info.Name() == "dist") {
			return filepath.SkipDir
		}
		if info.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !keyFuncs[sel.Sel.Name] {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != "i18n" {
				return true
			}
			s, ok := literal(call.Args[0])
			if !ok {
				t.Errorf("%s: i18n.%s needs a string literal key", fset.Position(call.Pos()), sel.Sel.Name)
				return true
			}
			keys[s] = fset.Position(call.Pos()).String()
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return keys
}

var verbRe = regexp.MustCompile(`%[-+#0]*(\d+|\*)?(\.\d+)?[a-zA-Z%]`)

func verbs(s string) string { return strings.Join(verbRe.FindAllString(s, -1), " ") }

// TestCatalogParity: every key used in the code exists in all locales, with
// the same fmt placeholders, and no locale carries keys the code no longer uses.
func TestCatalogParity(t *testing.T) {
	keys := sourceKeys(t)
	if len(keys) < 100 {
		t.Fatalf("only %d keys found; scanner broken?", len(keys))
	}
	if out := os.Getenv("I18N_DUMP"); out != "" {
		list := make([]string, 0, len(keys))
		for k := range keys {
			list = append(list, k)
		}
		sort.Strings(list)
		b, _ := json.MarshalIndent(list, "", "  ")
		_ = os.WriteFile(out, b, 0o600)
	}
	for _, code := range Supported[1:] {
		cat := Catalog(code)
		if cat == nil {
			t.Errorf("%s: catalog missing", code)
			continue
		}
		for k, where := range keys {
			v, ok := cat[k]
			switch {
			case !ok || strings.TrimSpace(v) == "":
				t.Errorf("%s: missing %q (%s)", code, k, where)
			case verbs(v) != verbs(k):
				t.Errorf("%s: placeholders differ for %q: %q vs %q", code, k, verbs(v), verbs(k))
			}
		}
		for k := range cat {
			if _, ok := keys[k]; !ok {
				t.Errorf("%s: unused key %q", code, k)
			}
		}
	}
}

// TestNoProviderNames: translations never name data providers or the old
// package name.
func TestNoForbiddenWords(t *testing.T) {
	for _, code := range Supported[1:] {
		for k, v := range Catalog(code) {
			for _, w := range []string{"ANTARA", "Invezgo", "Sinyal"} {
				if strings.Contains(v, w) && !strings.Contains(k, w) {
					t.Errorf("%s: %q contains %q", code, k, w)
				}
			}
		}
	}
}
