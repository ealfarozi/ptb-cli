package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/ealfarozi/ptb-cli/internal/config"
)

func setup(t *testing.T) *config.Profile {
	t.Helper()
	keyring.MockInit()
	t.Setenv("PTB_CONFIG_DIR", t.TempDir())
	t.Setenv("PTB_API_KEY", "")
	return (&config.File{Profiles: map[string]*config.Profile{}}).Profile("default")
}

func TestBearerNotLoggedIn(t *testing.T) {
	prof := setup(t)
	if _, _, err := Bearer(context.Background(), "default", prof); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("want ErrNotLoggedIn, got %v", err)
	}
}

func TestBearerPrecedence(t *testing.T) {
	prof := setup(t)
	if _, err := Save("default", &Session{AccessToken: "stored", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	tok, src, err := Bearer(context.Background(), "default", prof)
	if err != nil || tok != "stored" || src != SourceOAuth {
		t.Fatalf("stored session: %q %q %v", tok, src, err)
	}
	// A member key in PTB_API_KEY wins over the stored session.
	t.Setenv("PTB_API_KEY", "  ptb_member  ")
	tok, src, err = Bearer(context.Background(), "default", prof)
	if err != nil || tok != "ptb_member" || src != SourceAPIKey {
		t.Fatalf("PTB_API_KEY: %q %q %v", tok, src, err)
	}
	// A Developers key is not a member bearer: fall back to the session.
	t.Setenv("PTB_API_KEY", DevKeyPrefix+"x")
	tok, src, err = Bearer(context.Background(), "default", prof)
	if err != nil || tok != "stored" || src != SourceOAuth {
		t.Fatalf("dev key must not be used as member bearer: %q %q %v", tok, src, err)
	}
}

func TestBearerExpiredWithoutRefresh(t *testing.T) {
	prof := setup(t)
	if _, err := Save("default", &Session{AccessToken: "old", Expiry: time.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Bearer(context.Background(), "default", prof); err == nil {
		t.Fatal("expired session without refresh token accepted")
	}
}

func TestProfilesAreSeparate(t *testing.T) {
	prof := setup(t)
	if _, err := Save("work", &Session{AccessToken: "w", Expiry: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Bearer(context.Background(), "default", prof); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("profile default must not see profile work: %v", err)
	}
	Delete("work")
	if _, err := Load("work"); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("Delete: %v", err)
	}
}

func TestDevKeyPrecedence(t *testing.T) {
	setup(t)
	if _, _, err := DevKey("default"); !errors.Is(err, ErrNoDevKey) {
		t.Fatalf("want ErrNoDevKey, got %v", err)
	}
	if _, err := SaveDevKey("default", DevKeyPrefix+"stored"); err != nil {
		t.Fatal(err)
	}
	k, src, err := DevKey("default")
	if err != nil || k != DevKeyPrefix+"stored" || src != SourceDevStored {
		t.Fatalf("stored: %q %q %v", k, src, err)
	}
	t.Setenv("PTB_API_KEY", DevKeyPrefix+"env")
	k, src, err = DevKey("default")
	if err != nil || k != DevKeyPrefix+"env" || src != SourceDevKey {
		t.Fatalf("env: %q %q %v", k, src, err)
	}
	// A member key in PTB_API_KEY does not shadow the stored Developers key.
	t.Setenv("PTB_API_KEY", "ptb_member")
	if k, _, _ := DevKey("default"); k != DevKeyPrefix+"stored" {
		t.Fatalf("member key leaked into developer mode: %q", k)
	}
}
