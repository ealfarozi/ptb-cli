package cmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ealfarozi/ptb-cli/internal/config"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
)

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.6.2", "0.6.1", true}, {"v0.7.0", "0.6.9", true}, {"1.0.0", "v0.99.99", true},
		{"0.6.1", "0.6.1", false}, {"0.6.0", "0.6.1", false}, {"0.10.0", "0.9.0", true},
		{"0.6.1", "0.6.1-rc1", true}, {"0.6.1-rc1", "0.6.1", false}, {"garbage", "0.6.1", false},
		{"0.6.2", "dev", false},
	}
	for _, c := range cases {
		if got := newerVersion(c.a, c.b); got != c.want {
			t.Errorf("newerVersion(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
	for _, v := range []string{"", "dev", "(devel)", "v", "abc"} {
		if !isDevVersion(v) {
			t.Errorf("isDevVersion(%q) should be true", v)
		}
	}
	if isDevVersion("v0.6.1") {
		t.Error("v0.6.1 is not dev")
	}
}

func newTestNotifier(t *testing.T, now time.Time, fetch func(context.Context) (string, error)) (*updateNotifier, *int) {
	calls := 0
	n := &updateNotifier{dir: t.TempDir(), now: func() time.Time { return now }, current: "0.6.1",
		fetch: func(ctx context.Context) (string, error) { calls++; return fetch(ctx) }}
	return n, &calls
}

func waitMsg(n *updateNotifier) string {
	// Wait for the background fetch in tests, then read like the real path.
	v := <-n.result
	n.result <- v
	return n.message()
}

func TestUpdateNotifierCache(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	ok := func(context.Context) (string, error) { return "v0.6.2", nil }

	// No cache: fetch, print, cache written.
	n, calls := newTestNotifier(t, now, ok)
	n.start(context.Background())
	msg := waitMsg(n)
	if *calls != 1 || !strings.Contains(msg, "0.6.2") || !strings.Contains(msg, "0.6.1") {
		t.Fatalf("calls=%d msg=%q", *calls, msg)
	}
	c, found := n.readCache()
	if !found || c.Latest != "0.6.2" || !c.CheckedAt.Equal(now) {
		t.Fatalf("cache=%+v found=%v", c, found)
	}

	// Fresh cache (< 24h): no fetch.
	n.now = func() time.Time { return now.Add(23 * time.Hour) }
	*calls = 0
	n.start(context.Background())
	if msg := n.message(); *calls != 0 || msg == "" {
		t.Fatalf("fresh cache: calls=%d msg=%q", *calls, msg)
	}

	// Stale cache (>= 24h): fetch again.
	n.now = func() time.Time { return now.Add(25 * time.Hour) }
	n.start(context.Background())
	waitMsg(n)
	if *calls != 1 {
		t.Fatalf("stale cache: calls=%d", *calls)
	}

	// Up to date: no message.
	n2, _ := newTestNotifier(t, now, func(context.Context) (string, error) { return "0.6.1", nil })
	n2.start(context.Background())
	if msg := waitMsg(n2); msg != "" {
		t.Fatalf("same version printed %q", msg)
	}

	// Error: silent, attempt recorded so next run within 24h does not refetch.
	n3, calls3 := newTestNotifier(t, now, func(context.Context) (string, error) { return "", errors.New("offline") })
	n3.start(context.Background())
	if msg := waitMsg(n3); msg != "" {
		t.Fatalf("error printed %q", msg)
	}
	n3.start(context.Background())
	if *calls3 != 1 {
		t.Fatalf("error retried within 24h: %d", *calls3)
	}
}

func TestUpdateNotifierNotReady(t *testing.T) {
	block := make(chan struct{})
	n, _ := newTestNotifier(t, time.Now(), func(ctx context.Context) (string, error) {
		<-block
		return "9.9.9", nil
	})
	n.start(context.Background())
	if msg := n.message(); msg != "" {
		t.Fatalf("slow fetch should not print, got %q", msg)
	}
	close(block)
	<-n.result // let the fetch finish writing its cache before TempDir cleanup
}

func TestNoticeAllowed(t *testing.T) {
	f := false
	tr := true
	env := func(k, v string) func(string) string {
		return func(s string) string {
			if s == k {
				return v
			}
			return ""
		}
	}
	base := noticeEnv{getenv: env("", ""), tty: true, output: "table", cfg: &config.File{}, cmdPath: "ptb quote"}
	if !noticeAllowed(base) {
		t.Fatal("base should allow")
	}
	on := base
	on.cfg = &config.File{UpdateCheck: &tr}
	if !noticeAllowed(on) {
		t.Fatal("update_check=true should allow")
	}
	mods := map[string]func(e *noticeEnv){
		"json":       func(e *noticeEnv) { e.output = "json" },
		"csv":        func(e *noticeEnv) { e.output = "csv" },
		"ndjson":     func(e *noticeEnv) { e.output = "ndjson" },
		"notty":      func(e *noticeEnv) { e.tty = false },
		"CI":         func(e *noticeEnv) { e.getenv = env("CI", "true") },
		"envoff":     func(e *noticeEnv) { e.getenv = env("PTB_NO_UPDATE_NOTIFIER", "1") },
		"config":     func(e *noticeEnv) { e.cfg = &config.File{UpdateCheck: &f} },
		"update":     func(e *noticeEnv) { e.cmdPath = "ptb update" },
		"updchk":     func(e *noticeEnv) { e.cmdPath = "ptb update check" },
		"version":    func(e *noticeEnv) { e.cmdPath = "ptb version" },
		"config cmd": func(e *noticeEnv) { e.cmdPath = "ptb config set update_check false" },
		"completion": func(e *noticeEnv) { e.cmdPath = "ptb completion zsh" },
		"help":       func(e *noticeEnv) { e.cmdPath = "ptb help" },
		"complete":   func(e *noticeEnv) { e.cmdPath = "ptb __complete" },
		"gotest":     func(e *noticeEnv) { e.underTest = true },
	}
	for name, m := range mods {
		e := base
		m(&e)
		if noticeAllowed(e) {
			t.Errorf("%s: should be silent", name)
		}
	}
}

func TestPrintUpdateNotice(t *testing.T) {
	n, _ := newTestNotifier(t, time.Now(), func(context.Context) (string, error) { return "1.0.0", nil })
	n.start(context.Background())
	v := <-n.result
	n.result <- v
	pendingNotice = n
	var buf bytes.Buffer
	printUpdateNotice(&buf)
	if !strings.Contains(buf.String(), "1.0.0") || strings.Count(buf.String(), "\n") != 1 {
		t.Fatalf("got %q", buf.String())
	}
	if pendingNotice != nil {
		t.Fatal("pending not cleared")
	}
	buf.Reset()
	printUpdateNotice(&buf)
	if buf.Len() != 0 {
		t.Fatal("printed twice")
	}
	for _, l := range []string{"en", "zh-hk", "zh-cn", "ko", "ja"} {
		if _, ok := i18n.Catalog(l)["Versi baru %s tersedia (terpasang %s). Perbarui: %s"]; !ok {
			t.Errorf("notice missing in %s catalog", l)
		}
	}
}

func TestNoticeSilentUnderGoTest(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PTB_CONFIG_DIR", dir)
	startUpdateNotice(rootCmd)
	if pendingNotice != nil {
		t.Fatal("notice must not start under go test")
	}
	if _, err := os.Stat(filepath.Join(dir, updateCacheFile)); err == nil {
		t.Fatal("cache written under go test")
	}
}
