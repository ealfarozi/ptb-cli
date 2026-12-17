package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ealfarozi/ptb-cli/internal/config"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
	"github.com/ealfarozi/ptb-cli/internal/version"
	"github.com/spf13/cobra"
)

// Automatic new-version notice: at most one GitHub check per 24 hours,
// cached next to config.json; the fetch runs in the background and is shown
// only if it finished before the command did. Errors are silent.

const (
	updateCacheFile    = "update-check.json"
	updateCheckEvery   = 24 * time.Hour
	updateFetchTimeout = 1500 * time.Millisecond
)

type updateCache struct {
	CheckedAt time.Time `json:"checkedAt"`
	Latest    string    `json:"latest"`
}

type updateNotifier struct {
	dir     string
	now     func() time.Time
	fetch   func(ctx context.Context) (string, error)
	current string
	result  chan string // buffered(1): latest version once known
}

// pendingNotice is set by setup when a notice may be shown for this run.
var pendingNotice *updateNotifier

// noticeEnv holds what decides whether the notice may run, for tests.
type noticeEnv struct {
	getenv    func(string) string
	tty       bool // stdout and stderr are terminals
	output    string
	cfg       *config.File
	cmdPath   string
	underTest bool
}

func noticeAllowed(e noticeEnv) bool {
	if e.underTest || !e.tty {
		return false
	}
	if e.getenv("CI") != "" || e.getenv("PTB_NO_UPDATE_NOTIFIER") != "" {
		return false
	}
	if e.output != "" && e.output != "table" {
		return false
	}
	if e.cfg != nil && e.cfg.UpdateCheck != nil && !*e.cfg.UpdateCheck {
		return false
	}
	parts := strings.Fields(e.cmdPath)
	if len(parts) > 1 {
		switch parts[1] {
		case "update", "version", "completion", "help", "config", "__complete", "__completeNoDesc":
			return false
		}
	}
	return true
}

// startUpdateNotice decides and, if allowed, kicks off the check.
func startUpdateNotice(cmd *cobra.Command) {
	pendingNotice = nil
	e := noticeEnv{
		getenv: os.Getenv, tty: ui.IsTTY(os.Stdout) && ui.IsTTY(os.Stderr),
		output: flagOutput, cfg: cfg, cmdPath: cmd.CommandPath(), underTest: testing.Testing(),
	}
	if !noticeAllowed(e) || isDevVersion(version.Version) {
		return
	}
	dir, err := config.Dir()
	if err != nil {
		return
	}
	n := &updateNotifier{dir: dir, now: time.Now, current: version.Version,
		fetch: func(ctx context.Context) (string, error) {
			v, _, err := latestReleaseCtx(ctx, updateFetchTimeout)
			return v, err
		}}
	n.start(context.Background())
	pendingNotice = n
}

// start uses a fresh cache at once, else fetches in a goroutine.
func (n *updateNotifier) start(ctx context.Context) {
	n.result = make(chan string, 1)
	c, ok := n.readCache()
	if ok && n.now().Sub(c.CheckedAt) < updateCheckEvery && n.now().Sub(c.CheckedAt) >= 0 {
		n.result <- c.Latest
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(ctx, updateFetchTimeout)
		defer cancel()
		latest, err := n.fetch(ctx)
		if err != nil {
			// Remember the attempt so an offline machine is not retried every run.
			n.writeCache(updateCache{CheckedAt: n.now(), Latest: c.Latest})
			n.result <- ""
			return
		}
		latest = strings.TrimPrefix(strings.TrimSpace(latest), "v")
		n.writeCache(updateCache{CheckedAt: n.now(), Latest: latest})
		n.result <- latest
	}()
}

// message returns the notice line if a newer version is already known.
func (n *updateNotifier) message() string {
	select {
	case latest := <-n.result:
		if latest != "" && newerVersion(latest, n.current) {
			return i18n.Tf("Versi baru %s tersedia (terpasang %s). Perbarui: %s",
				latest, strings.TrimPrefix(n.current, "v"), installMethod())
		}
	default:
	}
	return ""
}

func (n *updateNotifier) readCache() (updateCache, bool) {
	var c updateCache
	b, err := os.ReadFile(filepath.Join(n.dir, updateCacheFile))
	if err != nil || json.Unmarshal(b, &c) != nil {
		return updateCache{}, false
	}
	return c, true
}

func (n *updateNotifier) writeCache(c updateCache) {
	if os.MkdirAll(n.dir, 0o700) != nil {
		return
	}
	b, _ := json.Marshal(c)
	_ = os.WriteFile(filepath.Join(n.dir, updateCacheFile), b, 0o600)
}

// printUpdateNotice writes the notice (if any) to w after the command.
func printUpdateNotice(w io.Writer) {
	n := pendingNotice
	pendingNotice = nil
	if n == nil {
		return
	}
	if msg := n.message(); msg != "" {
		fmt.Fprintln(w, ui.Info(msg))
	}
}

func isDevVersion(v string) bool {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if v == "" || v == "dev" || v == "(devel)" {
		return true
	}
	_, ok := parseSemver(v)
	return !ok
}

// parseSemver reads MAJOR.MINOR.PATCH[-pre][+build]; pre is kept as a flag.
func parseSemver(v string) ([4]int, bool) {
	var out [4]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	out[3] = 1 // 1 = release, 0 = pre-release (sorts lower)
	if i := strings.IndexByte(v, '-'); i >= 0 {
		v, out[3] = v[:i], 0
	}
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// newerVersion reports whether a is newer than b.
func newerVersion(a, b string) bool {
	x, ok1 := parseSemver(a)
	y, ok2 := parseSemver(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
