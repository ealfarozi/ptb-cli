package cmd

import (
	"strings"
	"testing"
)

func TestUnknownLangIsUsageError(t *testing.T) {
	code, j := runExec(t, "http://127.0.0.1:1", "--lang", "xx", "most-active", "-o", "json")
	if code != 2 || !strings.Contains(j, `"code":"INVALID_ARGUMENT"`) || !strings.Contains(j, "--lang") {
		t.Fatalf("exit=%d %s", code, j)
	}
}

func TestKnownLangAccepted(t *testing.T) {
	code, j := runExec(t, "http://127.0.0.1:1", "--lang", "zh-hk", "most-active", "--limit", "abc", "-o", "json")
	if code != 2 || !strings.Contains(j, "--limit") {
		t.Fatalf("exit=%d %s", code, j)
	}
}
