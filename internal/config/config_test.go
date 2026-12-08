package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDirHonoursPTBConfigDir(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PTB_CONFIG_DIR", d)
	if got, err := Dir(); err != nil || got != d {
		t.Fatalf("Dir() = %q %v, want %q", got, err, d)
	}
	t.Setenv("PTB_CONFIG_DIR", "")
	got, err := Dir()
	if err != nil || filepath.Base(got) != "ptb" {
		t.Fatalf("default Dir() = %q %v", got, err)
	}
}

func TestLoadMissingSaveRoundTrip(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PTB_CONFIG_DIR", d)
	f, err := Load()
	if err != nil || f.Profiles == nil || len(f.Profiles) != 0 {
		t.Fatalf("missing file: %+v %v", f, err)
	}
	f.Output = "json"
	f.SetMode("work", "developer")
	if err := f.Save(); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(d, "config.json"))
	if err != nil || (runtime.GOOS != "windows" && st.Mode().Perm() != 0o600) {
		t.Fatalf("config.json must be 0600: %v %v", st, err)
	}
	g, err := Load()
	if err != nil || g.Output != "json" || g.Profiles["work"] == nil || g.Profiles["work"].Mode != "developer" {
		t.Fatalf("round trip: %+v %v", g, err)
	}
}

func TestLoadCorruptReturnsDefaults(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PTB_CONFIG_DIR", d)
	if err := os.WriteFile(filepath.Join(d, "config.json"), []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := Load()
	if err == nil || f == nil || f.Profiles == nil {
		t.Fatalf("corrupt file must error but return usable defaults: %+v %v", f, err)
	}
}

func TestProfileDefaultsAndEnvOverrides(t *testing.T) {
	t.Setenv("PTB_API_URL", "")
	t.Setenv("PTB_AUTH_URL", "")
	t.Setenv("PTB_DEV_API_URL", "")
	f := &File{Profiles: map[string]*Profile{"x": {API: "https://stored"}}}
	p := f.Profile("default")
	if p.API != DefaultAPI || p.Issuer != DefaultIssuer || p.DevAPI != DefaultDevAPI {
		t.Fatalf("defaults: %+v", p)
	}
	if f.Profile("x").API != "https://stored" {
		t.Fatal("stored profile value ignored")
	}
	t.Setenv("PTB_API_URL", "http://a")
	t.Setenv("PTB_AUTH_URL", "http://b")
	t.Setenv("PTB_DEV_API_URL", "http://c")
	p = f.Profile("x")
	if p.API != "http://a" || p.Issuer != "http://b" || p.DevAPI != "http://c" {
		t.Fatalf("env must override stored values: %+v", p)
	}
	if f.Profiles["x"].API != "https://stored" {
		t.Fatal("env override must not be written into the stored profile")
	}
}
