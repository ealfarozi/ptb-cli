package auth

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/ealfarozi/ptb-cli/internal/i18n"

	"github.com/zalando/go-keyring"

	"github.com/ealfarozi/ptb-cli/internal/config"
)

// DevKeyPrefix starts every PTB Developers API key (Kredit, /v1).
const DevKeyPrefix = "ptbk_live_"

// SourceDevKey / SourceDevStored say where a Developers key came from.
const (
	SourceDevKey    Source = "PTB_API_KEY (developer)"
	SourceDevStored Source = "ptb login --api-key"
)

// ErrNoDevKey: developer mode without a key.
var ErrNoDevKey = i18n.New("mode developer belum login: jalankan `ptb login --api-key` atau set PTB_API_KEY=ptbk_live_…")

func IsDevKey(k string) bool { return strings.HasPrefix(strings.TrimSpace(k), DevKeyPrefix) }

func devAccount(profile string) string { return profile + "#developer" }

func devFallback(profile string) (string, error) {
	d, err := config.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "credentials-"+profile+"-developer"), nil
}

// SaveDevKey keeps the key in the keychain, or a 0600 file without one.
func SaveDevKey(profile, key string) (where string, err error) {
	if err = keyring.Set(keyringService, devAccount(profile), key); err == nil {
		return "keychain", nil
	}
	p, perr := devFallback(profile)
	if perr != nil {
		return "", perr
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return "", err
	}
	return p, os.WriteFile(p, []byte(key), 0o600)
}

// DevKey returns the Developers key: PTB_API_KEY when it is one, else the stored key.
func DevKey(profile string) (string, Source, error) {
	if k := strings.TrimSpace(os.Getenv("PTB_API_KEY")); IsDevKey(k) {
		return k, SourceDevKey, nil
	}
	if v, err := keyring.Get(keyringService, devAccount(profile)); err == nil && IsDevKey(v) {
		return v, SourceDevStored, nil
	}
	if p, err := devFallback(profile); err == nil {
		if b, err := os.ReadFile(p); err == nil && IsDevKey(string(b)) {
			return strings.TrimSpace(string(b)), SourceDevStored, nil
		}
	}
	return "", "", ErrNoDevKey
}

// DeleteDevKey forgets the stored key (the key itself stays valid until revoked in the console).
func DeleteDevKey(profile string) bool {
	ok := keyring.Delete(keyringService, devAccount(profile)) == nil
	if p, err := devFallback(profile); err == nil && os.Remove(p) == nil {
		ok = true
	}
	return ok
}
