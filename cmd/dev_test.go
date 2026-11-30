package cmd

import (
	"testing"

	"github.com/ealfarozi/ptb-cli/internal/config"
)

func TestModeResolution(t *testing.T) {
	t.Setenv("PTB_CONFIG_DIR", t.TempDir())
	cfg = &config.File{Profiles: map[string]*config.Profile{}}
	flagProfile, flagAs = "default", ""
	t.Setenv("PTB_API_KEY", "")
	if mode() != modeMember {
		t.Fatal("default is member")
	}
	cfg.SetMode("default", modeDeveloper)
	if mode() != modeDeveloper {
		t.Fatal("last login decides")
	}
	t.Setenv("PTB_API_KEY", "ptb_abc")
	if mode() != modeMember {
		t.Fatal("a member key in env wins over the last login")
	}
	t.Setenv("PTB_API_KEY", "ptbk_live_abc")
	cfg.SetMode("default", modeMember)
	if mode() != modeDeveloper {
		t.Fatal("a developer key in env means developer")
	}
	flagAs = modeMember
	if mode() != modeMember {
		t.Fatal("--as wins")
	}
	flagAs = ""
	if _, _, err := client(nil); err == nil {
		t.Fatal("member commands refuse in developer mode")
	}
}
