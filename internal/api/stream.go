package api

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/ealfarozi/ptb-cli/internal/i18n"

	"github.com/gorilla/websocket"

	"github.com/ealfarozi/ptb-cli/internal/version"
)

// SSEEvent is one Server-Sent Event of a member follow stream.
type SSEEvent struct {
	Event string // "" for a plain message, "end" when the server closed it
	Data  json.RawMessage
}

// Stream opens a member follow stream (GET path, text/event-stream) and calls
// on for every event until the server ends it, on returns an error, or ctx is
// cancelled. A refusal before the stream opens comes back as *Error, exactly
// like a normal call. The server bills (and stops) the stream; the CLI never
// decides what is paid.
func (c *Client) Stream(ctx context.Context, path string, q url.Values, on func(SSEEvent) error) error {
	u := c.Base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Bearer)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("User-Agent", "ptb-cli/"+version.Version)
	req.Header.Set(i18n.Header, i18n.Lang())
	// No overall timeout: the stream lives as long as the member keeps it.
	res, err := (&http.Client{Transport: c.HTTP.Transport}).Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return &Error{Code: "NETWORK", Message: i18n.Tf("tidak bisa terhubung ke PTB: %s", err.Error())}
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		return decodeErr(res)
	}
	return readSSE(res.Body, on)
}

func readSSE(r io.Reader, on func(SSEEvent) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var ev SSEEvent
	var data strings.Builder
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "":
			if data.Len() > 0 {
				ev.Data = json.RawMessage(data.String())
				if err := on(ev); err != nil {
					return err
				}
			}
			ev, data = SSEEvent{}, strings.Builder{}
		case strings.HasPrefix(line, "event:"):
			ev.Event = strings.TrimSpace(line[6:])
		case strings.HasPrefix(line, "data:"):
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(strings.TrimPrefix(line[5:], " "))
		}
	}
	return sc.Err()
}

// decodeErr reads a JSON refusal ({success:false,error:{code,message}}).
func decodeErr(res *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	var v struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &v) == nil && v.Error.Code != "" {
		return &Error{Status: res.StatusCode, Code: v.Error.Code, Message: v.Error.Message}
	}
	return &Error{Status: res.StatusCode, Message: i18n.Tf("PTB menjawab %d", res.StatusCode)}
}

// DevStream is a PTB Developers WebSocket (/v1/stream), billed in Kredit by
// the server for every second/minute a channel delivers data.
type DevStream struct {
	ws *websocket.Conn
}

// Stream opens /v1/stream with the key in the Authorization header (never in
// the URL).
func (c *DevClient) Stream(ctx context.Context) (*DevStream, error) {
	u := c.Base + "/stream"
	switch {
	case strings.HasPrefix(u, "https://"):
		u = "wss://" + u[len("https://"):]
	case strings.HasPrefix(u, "http://"):
		u = "ws://" + u[len("http://"):]
	}
	h := http.Header{}
	h.Set("Authorization", "Bearer "+c.Key)
	h.Set("User-Agent", "ptb-cli/"+version.Version)
	h.Set(i18n.Header, i18n.Lang())
	ws, res, err := websocket.DefaultDialer.DialContext(ctx, u, h)
	if err != nil {
		if res != nil {
			defer res.Body.Close()
			return nil, decodeDevErr(res)
		}
		return nil, &Error{Code: "NETWORK", Message: i18n.Tf("tidak bisa terhubung ke PTB: %s", err.Error())}
	}
	return &DevStream{ws: ws}, nil
}

func decodeDevErr(res *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	var v struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &v) == nil && v.Error.Code != "" {
		return &Error{Status: res.StatusCode, Code: strings.ToUpper(v.Error.Code), Message: v.Error.Message}
	}
	return &Error{Status: res.StatusCode, Message: i18n.Tf("PTB menjawab %d", res.StatusCode)}
}

// Send writes one control message ({op, channel, symbols, …}).
func (s *DevStream) Send(v any) error { return s.ws.WriteJSON(v) }

// Next reads the next message.
func (s *DevStream) Next() (map[string]any, error) {
	var m map[string]any
	if err := s.ws.ReadJSON(&m); err != nil {
		return nil, err
	}
	return m, nil
}

// Close ends the connection: the server stops billing at once.
func (s *DevStream) Close() error {
	_ = s.ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	return s.ws.Close()
}
