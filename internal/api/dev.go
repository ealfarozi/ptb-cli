package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ealfarozi/ptb-cli/internal/version"
)

// DevResponse is one PTB Developers API (/v1) answer.
type DevResponse struct {
	Data    json.RawMessage `json:"data"`
	Meta    json.RawMessage `json:"meta,omitempty"`
	Billing DevBilling      `json:"billing"`
}

// DevBilling is billed in Kredit, not PTB tokens.
type DevBilling struct {
	Unit           string `json:"unit"`
	CreditsCharged int64  `json:"credits_charged"`
	BalanceAfter   *int64 `json:"balance_after,omitempty"`
	Rule           string `json:"rule,omitempty"`
}

// DevClient calls the PTB Developers API with a ptbk_live_ key.
type DevClient struct {
	Base string
	Key  string
	HTTP *http.Client
}

func NewDev(base, key string, timeout time.Duration) *DevClient {
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return &DevClient{Base: strings.TrimRight(base, "/"), Key: key, HTTP: &http.Client{Timeout: timeout}}
}

// Get calls a GET path of the catalog (relative to /v1).
func (c *DevClient) Get(ctx context.Context, path string, q url.Values) (*DevResponse, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = strings.TrimPrefix(path, "/v1")
	u := c.Base + path
	if enc := q.Encode(); enc != "" {
		u += "?" + enc
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, &Error{Code: "INVALID_ARGUMENT", Message: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "ptb-cli/"+version.Version)
	res, err := c.HTTP.Do(req)
	if err != nil {
		var nerr net.Error
		msg := "tidak bisa menghubungi PTB API: " + err.Error()
		if errors.As(err, &nerr) && nerr.Timeout() {
			msg = "PTB API tidak menjawab (timeout)"
		}
		return nil, &Error{Code: "NETWORK", Message: msg}
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return nil, &Error{Code: "NETWORK", Message: err.Error()}
	}
	var env struct {
		DevResponse
		Error *struct{ Code, Message string } `json:"error"`
	}
	_ = json.Unmarshal(raw, &env)
	if res.StatusCode >= 400 {
		e := &Error{Status: res.StatusCode, Message: http.StatusText(res.StatusCode)}
		if env.Error != nil {
			e.Code, e.Message = strings.ToUpper(env.Error.Code), env.Error.Message
		}
		switch {
		case res.StatusCode == http.StatusUnauthorized:
			e.Code = "AUTH_REQUIRED"
		case e.Code == "INSUFFICIENT_CREDITS":
			e.Code = "INSUFFICIENT_TOKENS" // same exit code (5)
		}
		return nil, e
	}
	out := env.DevResponse
	out.Billing.Unit = "kredit"
	return &out, nil
}
