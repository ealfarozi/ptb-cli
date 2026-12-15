package cmd

// follow.go — Workspace widgets in the terminal: `ptb book` (Order Book) and
// `ptb rt` (Running Trade, `--big` for Big Trade). The server bills; the CLI
// only asks first and shows what was charged:
//
//   - member (token Play): Order Book and Running Trade are free for Prime and
//     Lite, like the Workspace. Big Trade pays 1 token a second plus 1 per
//     1,000 trades of the day at start, charged by the server before the data
//     of that second is sent; --max-tokens is required and enforced there.
//   - developer (Kredit): /v1/stream, every second/minute that delivers data
//     at the API tariff. The CLI closes the connection when --max-tokens
//     (read as Kredit) is reached; closing stops the server's meter.

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

var (
	flagFollow  bool
	flagBig     bool
	flagBacklog int
	flagDepth   int
)

const maxFollowSymbols = 10

func parseSymbols(args []string) ([]string, error) { return parseSymbolList(args, maxFollowSymbols) }

// parseSymbolList accepts comma-separated and variadic symbols alike
// (`BBCA,TLKM` == `BBCA TLKM`), uppercases and de-duplicates them.
// max 0 = no limit (the server enforces its own).
func parseSymbolList(args []string, max int) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, a := range args {
		for _, s := range strings.Split(a, ",") {
			s = strings.ToUpper(strings.TrimSpace(s))
			if s == "" || seen[s] {
				continue
			}
			for _, r := range s {
				if (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
					return nil, i18n.Errorf("kode saham tidak valid: %s", s)
				}
			}
			seen[s] = true
			out = append(out, s)
		}
	}
	if len(out) == 0 || (max > 0 && len(out) > max) {
		if max == 0 {
			return nil, i18n.Errorf("isi minimal 1 kode saham, mis. BBCA atau BBCA,TLKM")
		}
		return nil, i18n.Errorf("isi 1 sampai %d kode saham, mis. BBCA atau BBCA,TLKM", max)
	}
	return out, nil
}

// askYes asks on a terminal; without one the paid command needs --yes.
func askYes(question string) error {
	if flagYes {
		return nil
	}
	if !ui.IsTTY(os.Stdin) {
		return exitWith(api.ExitTokens, i18n.New("perintah ini berbayar dan butuh konfirmasi: tambahkan --yes dan --max-tokens N"))
	}
	fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "ya", "yes":
		return nil
	}
	return exitWith(api.ExitCancelled, i18n.New("dibatalkan, tidak ada biaya"))
}

// endErr maps the server's end-of-stream reason to an error and exit code.
func endErr(reason string, total int64, unit string) error {
	spent := " " + i18n.Tf("(terpakai %d %s)", total, unit)
	switch reason {
	case "BUDGET_EXCEEDED":
		ui.Notef("%s", ui.Dim(i18n.T("Batas --max-tokens tercapai, stream dihentikan server")+spent))
		return nil
	case "INSUFFICIENT_TOKENS":
		return exitWith(api.ExitTokens, &api.Error{Code: reason, Message: i18n.Tf("token Play habis, stream dihentikan%s. Top up di papertobillion.com/account/tokens/top-up", spent)})
	case "PLAY_REQUIRED":
		return exitWith(api.ExitEntitlement, &api.Error{Code: reason, Message: i18n.T("akses Live saham ini berakhir") + spent})
	case "":
		return nil
	}
	return exitWith(api.ExitNetwork, &api.Error{Code: reason, Message: i18n.T("stream dihentikan server") + spent})
}

// ── output ───────────────────────────────────────────────────────────────

func emitJSON(v any) {
	b, _ := json.Marshal(v)
	fmt.Println(string(b))
}

func structured() bool { return format() != ui.Table }

func sideMark(side int64) string {
	switch side {
	case 1:
		return ui.Good("B")
	case -1:
		return ui.Bad("S")
	}
	return ui.Dim("·")
}

func tradeLine(sym string, at time.Time, price, lots, side int64, big bool) string {
	val := price * lots * 100
	mark := " "
	if big {
		mark = ui.Warn("★")
	}
	return fmt.Sprintf("%s %s %-6s %8s %10s %s  %s", mark, at.Format("15:04:05"), sym, ui.Group(price), ui.Group(lots), sideMark(side), ui.Dim("Rp"+ui.Group(val)))
}

type bookState struct {
	bid, offer [][3]int64 // price, lots, orders
	last       int64
	ok         bool
	denied     bool
}

func renderBooks(syms []string, books map[string]*bookState, depth int, clear bool) {
	var b strings.Builder
	if clear {
		b.WriteString("\033[H\033[2J")
	}
	for _, s := range syms {
		st := books[s]
		switch {
		case st == nil || (!st.ok && !st.denied):
			fmt.Fprintf(&b, "%s  %s\n\n", ui.Bold(s), ui.Dim(i18n.T("menunggu data…")))
			continue
		case st.denied:
			fmt.Fprintf(&b, "%s  %s\n\n", ui.Bold(s), ui.Warn(i18n.T("tidak bisa dilihat dengan akun ini (perlu Prime/Lite atau Play)")))
			continue
		}
		if len(st.bid) == 0 && len(st.offer) == 0 {
			fmt.Fprintf(&b, "%s  %s\n\n", ui.Bold(s), ui.Dim(i18n.T("belum ada antrean (pasar tutup atau belum dibuka)")))
			continue
		}
		fmt.Fprintf(&b, "%s  %s\n", ui.Bold(s), ui.Group(st.last))
		fmt.Fprintf(&b, "  %10s %8s %6s │ %-6s %-8s %-10s\n", "LOT BID", "BID", "FREQ", "OFFER", "", "LOT OFFER")
		for i := 0; i < depth; i++ {
			var l, r string
			if i < len(st.bid) {
				x := st.bid[i]
				l = fmt.Sprintf("  %10s %8s %6s", ui.Group(x[1]), ui.Good(fmt.Sprintf("%8s", ui.Group(x[0]))), ui.Dim(ui.Group(x[2])))
			} else {
				l = fmt.Sprintf("  %10s %8s %6s", "", "", "")
			}
			if i < len(st.offer) {
				x := st.offer[i]
				r = fmt.Sprintf(" %s %-8s %-10s", ui.Bad(fmt.Sprintf("%-6s", ui.Group(x[0]))), ui.Dim(ui.Group(x[2])), ui.Group(x[1]))
			}
			b.WriteString(l + " │" + r + "\n")
		}
		b.WriteString("\n")
	}
	fmt.Print(b.String())
}

// ── member streams ───────────────────────────────────────────────────────

type domMsg struct {
	S string     `json:"s"`
	K string     `json:"k"`
	B [][3]int64 `json:"b"`
	O [][3]int64 `json:"o"`
	// side update
	IsBid bool       `json:"isBid"`
	L     [][3]int64 `json:"l"`
	Last  int64      `json:"last"`
	T     [][4]int64 `json:"t"`
	P99   int64      `json:"p99"`
	Bill  *struct {
		Charged int64 `json:"charged"`
		Total   int64 `json:"total"`
		Free    bool  `json:"free"`
		CatchUp int64 `json:"catchUp"`
	} `json:"billing"`
}

func runMemberBook(cmd *cobra.Command, syms []string, trades bool) error {
	c, _, err := client(cmd.Context())
	if err != nil {
		return err
	}
	books := map[string]*bookState{}
	for _, s := range syms {
		books[s] = &bookState{}
	}
	follow := flagFollow || trades
	tty := ui.IsTTY(os.Stdout) && !structured()
	lastDraw := time.Time{}
	q := url.Values{"symbols": {strings.Join(syms, ",")}}
	if !trades && !flagQuiet {
		ui.Notef("%s", ui.Dim(i18n.T("Order Book: gratis untuk Prime dan Lite (sama dengan Workspace). Ctrl+C untuk berhenti.")))
	} else if !flagQuiet {
		ui.Notef("%s", ui.Dim(i18n.T("Running Trade: gratis untuk Prime dan Lite (sama dengan Workspace). Ctrl+C untuk berhenti.")))
	}
	errDone := errors.New("done")
	err = c.Stream(cmd.Context(), "/stream/book", q, func(ev api.SSEEvent) error {
		if ev.Event == "end" {
			var e struct{ Reason string }
			_ = json.Unmarshal(ev.Data, &e)
			return endErr(e.Reason, 0, "token")
		}
		var m domMsg
		if json.Unmarshal(ev.Data, &m) != nil || m.S == "" {
			return nil
		}
		st := books[m.S]
		if st == nil {
			return nil
		}
		switch m.K {
		case "denied":
			st.denied = true
		case "book":
			st.bid, st.offer, st.ok = m.B, m.O, true
			if m.Last > 0 {
				st.last = m.Last
			}
		case "side":
			if m.IsBid {
				st.bid = m.L
			} else {
				st.offer = m.L
			}
		case "trades":
			if len(m.T) > 0 {
				st.last = m.T[len(m.T)-1][1]
			}
			if trades {
				for _, t := range m.T {
					if structured() {
						emitJSON(map[string]any{"symbol": m.S, "time": time.UnixMilli(t[0]).Format(time.RFC3339Nano), "price": t[1], "lots": t[2], "side": t[3], "value": t[1] * t[2] * 100})
					} else {
						fmt.Println(tradeLine(m.S, time.UnixMilli(t[0]), t[1], t[2], t[3], false))
					}
				}
			}
		default:
			return nil
		}
		if trades {
			return nil
		}
		if structured() && (m.K == "book" || m.K == "side" || m.K == "denied") {
			emitJSON(map[string]any{"symbol": m.S, "bid": st.bid, "offer": st.offer, "last": st.last, "denied": st.denied})
		}
		if !follow {
			for _, s := range syms {
				if b := books[s]; !b.ok && !b.denied {
					return nil
				}
			}
			if !structured() {
				renderBooks(syms, books, flagDepth, false)
			}
			return errDone
		}
		if tty && time.Since(lastDraw) > 250*time.Millisecond {
			renderBooks(syms, books, flagDepth, true)
			lastDraw = time.Now()
		}
		return nil
	})
	if errors.Is(err, errDone) || cmd.Context().Err() != nil {
		return nil
	}
	return err
}

func runMemberBig(cmd *cobra.Command, syms []string) error {
	c, _, err := client(cmd.Context())
	if err != nil {
		return err
	}
	q := url.Values{"symbols": {strings.Join(syms, ",")}}
	pq := url.Values{"symbols": q["symbols"], "probe": {"1"}}
	res, err := c.Get(cmd.Context(), "/stream/bigtrades", pq, api.Options{})
	if err != nil {
		return err
	}
	var quote struct {
		Start     int64 `json:"start"`
		PerSecond int64 `json:"perSecond"`
		Free      bool  `json:"free"`
		CatchUp   int64 `json:"catchUp"`
	}
	_ = json.Unmarshal(res.Data, &quote)
	if quote.Free {
		ui.Notef("%s", ui.Dim(i18n.T("Big Trade gratis untuk akun ini (staf, atau semua saham sedang di-Play di Order Flow).")))
	} else {
		ui.Notef("%s %s", ui.Bold("Big Trade (Running Trade)"), strings.Join(syms, ","))
		ui.Notef(i18n.T("Biaya: %s di awal (%d data hari ini + 1 detik pertama), lalu %s selama stream terbuka"),
			ui.Warn(i18n.Tf("%d token", quote.Start)), quote.CatchUp, ui.Warn(i18n.T("1 token/detik")))
		if flagMaxTokens <= 0 {
			return exitWith(api.ExitUsage, i18n.Errorf("stream berbayar wajib memakai --max-tokens N sebagai batas biaya (mis. --max-tokens %d ≈ %d menit)", quote.Start+300, 5))
		}
		if flagMaxTokens < quote.Start {
			return exitWith(api.ExitTokens, &api.Error{Code: "BUDGET_EXCEEDED", Message: i18n.Tf("biaya awal %d token melebihi --max-tokens %d", quote.Start, flagMaxTokens)})
		}
		secs := flagMaxTokens - quote.Start + 1
		ui.Notef(i18n.T("Batas: %d token, ditegakkan server: stream berhenti sendiri setelah ±%s"), flagMaxTokens, (time.Duration(secs) * time.Second).String())
		if err := askYes(i18n.T("Mulai stream Big Trade?")); err != nil {
			return err
		}
		q.Set("max_tokens", fmt.Sprint(flagMaxTokens))
	}
	var total int64
	err = c.Stream(cmd.Context(), "/stream/bigtrades", q, func(ev api.SSEEvent) error {
		if ev.Event == "end" {
			var e struct {
				Reason string
				Total  int64
			}
			_ = json.Unmarshal(ev.Data, &e)
			return endErr(e.Reason, e.Total, "token")
		}
		var m domMsg
		if json.Unmarshal(ev.Data, &m) != nil {
			return nil
		}
		switch m.K {
		case "billing":
			if m.Bill != nil {
				total = m.Bill.Total
				if m.Bill.CatchUp > 0 || (flagVerbose && m.Bill.Charged > 0) {
					ui.Notef("%s", ui.Dim(i18n.Tf("Terpotong %d token · total %d", m.Bill.Charged, m.Bill.Total)))
				}
			}
		case "p99":
			if !structured() && !flagQuiet {
				if m.P99 > 0 {
					ui.Notef("%s", ui.Dim(i18n.Tf("%s: Big Trade ≥ Rp%s (p99 hari ini)", m.S, ui.Group(m.P99))))
				} else {
					ui.Notef("%s", ui.Dim(i18n.Tf("%s: batas p99 belum terbentuk, Big Trade muncul setelah ada transaksi", m.S)))
				}
			}
		case "big":
			for _, t := range m.T {
				if structured() {
					emitJSON(map[string]any{"symbol": m.S, "time": time.UnixMilli(t[0]).Format(time.RFC3339Nano), "price": t[1], "lots": t[2], "side": t[3], "value": t[1] * t[2] * 100, "min_value": m.P99})
				} else {
					fmt.Println(tradeLine(m.S, time.UnixMilli(t[0]), t[1], t[2], t[3], true))
				}
			}
		}
		return nil
	})
	if cmd.Context().Err() != nil {
		err = nil
	}
	if !quote.Free && !flagQuiet {
		ui.Notef("%s", ui.Dim(i18n.Tf("Total terpotong: %d token", total)))
	}
	return err
}

// ── developer stream (Kredit) ────────────────────────────────────────────

// devRates mirrors the published WS tariff (Kredit per second per symbol),
// shown before asking; the server bills, this is only the quote.
var devRates = map[string]int64{"orderbook": 1, "trades": 5, "bigtrades": 5}

func runDevStream(cmd *cobra.Command, channel string, syms []string) error {
	dc, _, err := devClient()
	if err != nil {
		return err
	}
	rate := devRates[channel] * int64(len(syms))
	ui.Notef(i18n.T("%s %s · mode developer (Kredit)"), ui.Bold("/v1/stream "+channel), strings.Join(syms, ","))
	extra := ""
	if channel != "orderbook" {
		extra = i18n.T(" + data awal 5 Kredit per 1.000 trade")
	}
	ui.Notef(i18n.T("Biaya: %s selama data mengalir%s"), ui.Warn(i18n.Tf("%d Kredit/detik", rate)), extra)
	if flagMaxTokens <= 0 && (flagYes || flagFollow || channel != "orderbook") {
		return exitWith(api.ExitUsage, i18n.New("stream berbayar wajib memakai --max-tokens N (dibaca sebagai Kredit) sebagai batas biaya"))
	}
	if flagMaxTokens > 0 {
		ui.Notef(i18n.T("Batas: %d Kredit: koneksi ditutup saat tercapai (server berhenti menagih begitu koneksi tutup)"), flagMaxTokens)
	}
	if err := askYes(i18n.T("Mulai stream?")); err != nil {
		return err
	}
	ws, err := dc.Stream(cmd.Context())
	if err != nil {
		return err
	}
	defer ws.Close()
	go func() {
		<-cmd.Context().Done()
		_ = ws.Close()
	}()
	sub := map[string]any{"op": "subscribe", "channel": channel, "symbols": syms}
	if channel == "trades" {
		sub["backlog"] = flagBacklog
	}
	if err := ws.Send(sub); err != nil {
		return err
	}
	var total int64
	books := map[string]*bookState{}
	for _, s := range syms {
		books[s] = &bookState{}
	}
	tty := ui.IsTTY(os.Stdout) && !structured()
	lastDraw := time.Time{}
	defer func() {
		if !flagQuiet {
			ui.Notef("%s", ui.Dim(i18n.Tf("Total Kredit terpotong: %d", total)))
		}
	}()
	for {
		m, err := ws.Next()
		if err != nil {
			if cmd.Context().Err() != nil {
				return nil
			}
			return &api.Error{Code: "NETWORK", Message: i18n.Tf("koneksi stream terputus: %s", err.Error())}
		}
		switch m["type"] {
		case "error":
			code, _ := m["code"].(string)
			msg, _ := m["message"].(string)
			e := &api.Error{Code: strings.ToUpper(code), Message: msg}
			if code == "insufficient_credits" || code == "daily_cap_reached" {
				return exitWith(api.ExitTokens, e)
			}
			return e
		case "billing":
			n, _ := m["credits_charged"].(float64)
			total += int64(n)
			if flagVerbose {
				ui.Notef("%s", ui.Dim(i18n.Tf("Kredit terpotong %d · total %d", int64(n), total)))
			}
			if flagMaxTokens > 0 && total >= flagMaxTokens {
				ui.Notef("%s", ui.Dim(i18n.T("Batas --max-tokens tercapai, koneksi ditutup")))
				return nil
			}
		case "event", "snapshot":
			if structured() {
				emitJSON(m)
				continue
			}
			sym, _ := m["symbol"].(string)
			data, _ := m["data"].(map[string]any)
			switch channel {
			case "orderbook":
				st := books[sym]
				if st == nil || data == nil {
					continue
				}
				lv, _ := data["levels"].([]any)
				rows := make([][3]int64, 0, len(lv))
				for _, x := range lv {
					r, _ := x.(map[string]any)
					p, _ := r["price"].(float64)
					l, _ := r["lots"].(float64)
					o, _ := r["orders"].(float64)
					rows = append(rows, [3]int64{int64(p), int64(l), int64(o)})
				}
				if data["side"] == "bid" {
					st.bid = rows
				} else {
					st.offer = rows
				}
				st.ok = len(st.bid) > 0 && len(st.offer) > 0
				if !flagFollow && allBooks(syms, books) {
					renderBooks(syms, books, flagDepth, false)
					return nil
				}
				if flagFollow && tty && time.Since(lastDraw) > 250*time.Millisecond {
					renderBooks(syms, books, flagDepth, true)
					lastDraw = time.Now()
				}
			default:
				rows := []map[string]any{data}
				if m["type"] == "snapshot" {
					rows = nil
					if tr, ok := data["trades"].([]any); ok {
						for _, x := range tr {
							if r, ok := x.(map[string]any); ok {
								rows = append(rows, r)
							}
						}
					}
				}
				at, _ := time.Parse("2006-01-02T15:04:05.000-07:00", fmt.Sprint(m["time"]))
				for _, r := range rows {
					p, _ := r["price"].(float64)
					l, _ := r["lots"].(float64)
					side := int64(0)
					switch r["side"] {
					case "buy", "BUY", "B":
						side = 1
					case "sell", "SELL", "S":
						side = -1
					}
					fmt.Println(tradeLine(sym, at, int64(p), int64(l), side, channel == "bigtrades"))
				}
			}
		}
	}
}

func allBooks(syms []string, books map[string]*bookState) bool {
	for _, s := range syms {
		if !books[s].ok {
			return false
		}
	}
	return true
}

// ── commands ─────────────────────────────────────────────────────────────

var bookCmd = &cobra.Command{
	Use:   "book <SYMBOL...>",
	Short: i18n.T("Order Book seperti widget Workspace (--follow untuk live)"),
	Long: i18n.T(`Order Book bid/offer per saham, seperti widget Workspace.

Member: gratis untuk Prime dan Lite (tier lain perlu Play saham itu).
Developer (Kredit): 1 Kredit/detik per saham selama data mengalir; --follow wajib --max-tokens.

Contoh:
  ptb book BBCA
  ptb book BBCA,TLKM --follow`),
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		syms, err := parseSymbols(args)
		if err != nil {
			return exitWith(api.ExitUsage, err)
		}
		if mode() == modeDeveloper {
			return runDevStream(cmd, "orderbook", syms)
		}
		return runMemberBook(cmd, syms, false)
	},
}

var rtCmd = &cobra.Command{
	Use:     "rt <SYMBOL...>",
	Aliases: []string{"running-trade"},
	Short:   i18n.T("Running Trade live (--big untuk Big Trade berbayar)"),
	Long: i18n.T(`Running Trade live seperti widget Workspace, sampai Ctrl+C.

Member:
  ptb rt BBCA,TLKM                      gratis untuk Prime dan Lite
  ptb rt BBCA --big --max-tokens 120    Big Trade (≥ p99 hari ini): biaya awal 1 token per 1.000
                                        transaksi hari ini + 1 token/detik, ditagih server sebelum
                                        data dikirim; berhenti sendiri di --max-tokens
Developer (Kredit): trades/bigtrades 5 Kredit/detik per saham + data awal; wajib --max-tokens.`),
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		syms, err := parseSymbols(args)
		if err != nil {
			return exitWith(api.ExitUsage, err)
		}
		if mode() == modeDeveloper {
			ch := "trades"
			if flagBig {
				ch = "bigtrades"
			}
			return runDevStream(cmd, ch, syms)
		}
		if flagBig {
			return runMemberBig(cmd, syms)
		}
		return runMemberBook(cmd, syms, true)
	},
}

func init() {
	bookCmd.Flags().BoolVarP(&flagFollow, "follow", "f", false, i18n.T("terus perbarui sampai Ctrl+C"))
	bookCmd.Flags().IntVar(&flagDepth, "depth", 5, i18n.T("jumlah level harga per sisi (maks 10)"))
	rtCmd.Flags().BoolVar(&flagBig, "big", false, i18n.T("hanya Big Trade (≥ p99), berbayar"))
	rtCmd.Flags().IntVar(&flagBacklog, "backlog", 20, i18n.T("developer: jumlah trade terakhir saat mulai (ditagih 5 Kredit/1.000)"))
	rootCmd.AddCommand(bookCmd, rtCmd)
}
