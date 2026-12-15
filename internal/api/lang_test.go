package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ealfarozi/ptb-cli/internal/i18n"
)

// The chosen language travels as X-PTB-Lang on member and Developers calls,
// so server messages come back in the same language.
func TestRequestsCarryLanguageHeader(t *testing.T) {
	defer i18n.SetLang("id")
	i18n.SetLang("ko")
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get(i18n.Header))
		_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
	}))
	defer srv.Close()
	if _, err := New(srv.URL, "tok", 0).Get(context.Background(), "/me/status", nil, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDev(srv.URL, "ptbk_live_x", 0).Get(context.Background(), "/account", nil, ""); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "ko" || got[1] != "ko" {
		t.Fatalf("X-PTB-Lang = %v, want [ko ko]", got)
	}
}
