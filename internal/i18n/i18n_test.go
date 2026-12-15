package i18n

import "testing"

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"id": "id", "id_ID.UTF-8": "id", "in_ID": "id", "en": "en", "en_US.UTF-8": "en", "EN-gb": "en",
		"zh_HK.UTF-8": "zh-hk", "zh_TW": "zh-hk", "zh-Hant": "zh-hk", "zh_MO": "zh-hk", "zh-hk": "zh-hk",
		"zh_CN.UTF-8": "zh-cn", "zh": "zh-cn", "zh-Hans": "zh-cn", "zh_SG": "zh-cn", "zh-cn": "zh-cn",
		"ko_KR.UTF-8": "ko", "ko": "ko", "ja_JP.UTF-8": "ja", "ja": "ja",
		"": "", "C": "", "POSIX": "", "C.UTF-8": "", "fr_FR.UTF-8": "", "de": "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolveOrder(t *testing.T) {
	all := Sources{
		Args: []string{"orderflow", "--lang", "ja", "BBCA"}, Env: "ko", Config: "zh-cn",
		AccountLocale: "zh-hk", OS: []string{"en_US.UTF-8"},
	}
	steps := []struct {
		name string
		drop func(*Sources)
		want string
	}{
		{"flag", func(*Sources) {}, "ja"},
		{"env", func(s *Sources) { s.Args = []string{"orderflow"} }, "ko"},
		{"config", func(s *Sources) { s.Env = "" }, "zh-cn"},
		{"account", func(s *Sources) { s.Config = "" }, "zh-hk"},
		{"os", func(s *Sources) { s.AccountLocale = "" }, "en"},
		{"default", func(s *Sources) { s.OS = nil }, "id"},
	}
	s := all
	for _, st := range steps {
		st.drop(&s)
		if got := Resolve(s); got != st.want {
			t.Errorf("%s: Resolve = %q, want %q", st.name, got, st.want)
		}
	}
}

func TestResolveSkipsUnknown(t *testing.T) {
	if got := Resolve(Sources{Args: []string{"--lang=xx"}, Env: "fr", Config: "ko"}); got != "ko" {
		t.Errorf("got %q, want ko", got)
	}
	if got := Resolve(Sources{Args: []string{"--lang=zh_TW"}}); got != "zh-hk" {
		t.Errorf("--lang=zh_TW: got %q", got)
	}
	if got := Resolve(Sources{Args: []string{"--", "--lang", "ja"}}); got != "id" {
		t.Errorf("after --: got %q", got)
	}
}

func TestResolveOSLocalePrecedence(t *testing.T) {
	// LC_ALL wins over LC_MESSAGES and LANG; unset variables are skipped.
	if got := Resolve(Sources{OS: []string{"", "ja_JP.UTF-8", "en_US.UTF-8"}}); got != "ja" {
		t.Errorf("LC_MESSAGES: got %q", got)
	}
	if got := Resolve(Sources{OS: []string{"ko_KR.UTF-8", "ja_JP.UTF-8", "en_US"}}); got != "ko" {
		t.Errorf("LC_ALL: got %q", got)
	}
	// A set but unsupported LC_ALL (C) means the default, not LANG.
	if got := Resolve(Sources{OS: []string{"C", "", "ja_JP.UTF-8"}}); got != "id" {
		t.Errorf("LC_ALL=C: got %q", got)
	}
}

func TestFallback(t *testing.T) {
	loadOnce.Do(load)
	old := catalogs
	defer func() { catalogs = old; SetLang("id") }()
	catalogs = map[string]map[string]string{"en": {"a": "A-en", "b": "B-en"}, "ja": {"a": "A-ja"}}
	SetLang("ja")
	if got := T("a"); got != "A-ja" {
		t.Errorf("locale: %q", got)
	}
	if got := T("b"); got != "B-en" {
		t.Errorf("en fallback: %q", got)
	}
	if got := T("c"); got != "c" {
		t.Errorf("id fallback: %q", got)
	}
	SetLang("id")
	if got := T("a"); got != "a" {
		t.Errorf("id: %q", got)
	}
}
