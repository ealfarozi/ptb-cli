// Package i18n holds the message catalog of the CLI. Indonesian is the source
// language: every message key is the Indonesian text itself, and
// locales/<code>.json maps it to en, zh-hk, zh-cn, ko and ja. A missing
// translation falls back to English, then to the Indonesian key.
//
// The language is decided once, when the package initialises (before any
// command or error text is built), in this order: --lang, PTB_LANG, the
// config value `lang`, the account's saved locale, the OS locale
// (LC_ALL, LC_MESSAGES, LANG), else Indonesian.
package i18n

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Header carries the language on every request to PTB so server messages match.
const Header = "X-PTB-Lang"

// Default is the language when nothing else decides.
const Default = "id"

// Supported lists the language codes, Indonesian first.
var Supported = []string{"id", "en", "zh-hk", "zh-cn", "ko", "ja"}

//go:embed locales/*.json
var files embed.FS

var (
	loadOnce sync.Once
	catalogs map[string]map[string]string
	lang     = Default
)

func load() {
	catalogs = map[string]map[string]string{}
	for _, code := range Supported[1:] {
		b, err := files.ReadFile("locales/" + code + ".json")
		if err != nil {
			continue
		}
		m := map[string]string{}
		if json.Unmarshal(b, &m) == nil {
			catalogs[code] = m
		}
	}
}

// Catalog returns the translations of one language (nil for id).
func Catalog(code string) map[string]string {
	loadOnce.Do(load)
	return catalogs[code]
}

// Lang is the language of this run.
func Lang() string { return lang }

// SetLang changes the language (tests; unknown codes are ignored).
func SetLang(code string) {
	if c := Normalize(code); c != "" {
		lang = c
	}
}

// T translates an Indonesian message key: locale → en → id.
func T(key string) string {
	return translate(lang, key)
}

func translate(code, key string) string {
	if code == "id" {
		return key
	}
	if v := Catalog(code)[key]; v != "" {
		return v
	}
	if v := Catalog("en")[key]; v != "" {
		return v
	}
	return key
}

// Tf translates a format key and fills it in.
func Tf(format string, a ...interface{}) string { return fmt.Sprintf(T(format), a...) }

// Errorf is fmt.Errorf with a translated format (%w works).
func Errorf(format string, a ...interface{}) error { return fmt.Errorf(T(format), a...) }

// New is errors.New with a translated text.
func New(text string) error { return errors.New(T(text)) }

// Normalize maps a language or locale ("en_US.UTF-8", "zh_TW", "ja-JP",
// "zh-Hant") to a supported code, or "" when it is none of them.
func Normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, ".@"); i >= 0 {
		s = s[:i]
	}
	s = strings.ReplaceAll(s, "_", "-")
	switch s {
	case "", "c", "posix":
		return ""
	}
	parts := strings.Split(s, "-")
	switch parts[0] {
	case "id", "in":
		return "id"
	case "en":
		return "en"
	case "ko":
		return "ko"
	case "ja":
		return "ja"
	case "zh":
		for _, p := range parts[1:] {
			switch p {
			case "hk", "tw", "mo", "hant":
				return "zh-hk"
			}
		}
		return "zh-cn"
	}
	return ""
}

// Sources are the inputs of Resolve, highest priority first.
type Sources struct {
	Args          []string // command-line args (for --lang)
	Env           string   // PTB_LANG
	Config        string   // config value `lang`
	AccountLocale string   // locale saved on the PTB account
	OS            []string // LC_ALL, LC_MESSAGES, LANG (in that order)
}

// Resolve picks the language: the first source that names a supported one.
func Resolve(s Sources) string {
	if c := Normalize(FlagValue(s.Args)); c != "" {
		return c
	}
	for _, v := range []string{s.Env, s.Config, s.AccountLocale} {
		if c := Normalize(v); c != "" {
			return c
		}
	}
	for _, v := range s.OS {
		if strings.TrimSpace(v) == "" {
			continue
		}
		// The first OS variable that is set decides, as in POSIX.
		if c := Normalize(v); c != "" {
			return c
		}
		break
	}
	return Default
}

// FlagValue finds --lang in raw args ("" when absent).
func FlagValue(args []string) string {
	for i, a := range args {
		switch {
		case a == "--":
			return ""
		case a == "--lang" && i+1 < len(args):
			return args[i+1]
		case strings.HasPrefix(a, "--lang="):
			return strings.TrimPrefix(a, "--lang=")
		}
	}
	return ""
}

// savedConfig reads lang and account_locale from config.json (same location
// as package config, which cannot be imported here).
func savedConfig() (cfgLang, account string) {
	dir := os.Getenv("PTB_CONFIG_DIR")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", ""
		}
		dir = filepath.Join(base, "ptb")
	}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return "", ""
	}
	var v struct {
		Lang          string `json:"lang"`
		AccountLocale string `json:"account_locale"`
	}
	_ = json.Unmarshal(b, &v)
	return v.Lang, v.AccountLocale
}

func init() {
	if testing.Testing() {
		// Tests are deterministic: Indonesian unless a test calls SetLang.
		return
	}
	cl, al := savedConfig()
	lang = Resolve(Sources{
		Args: os.Args[1:], Env: os.Getenv("PTB_LANG"), Config: cl, AccountLocale: al,
		OS: []string{os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG")},
	})
}
