package cmd

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

// Member write commands: Alert Autopilot, notifications, theses, trading
// profile, Watchlist changes, and the quiz episodes. Routes and bodies mirror
// the PTB MCP server (mcp/src/client.ts, mcp/src/tools.ts).

var alertCostNote = i18n.T("PERHATIAN: alert gratis dibuat, tetapi SETIAP notifikasi yang terpicu memotong 2 token.")

// confirmChange shows what will be sent and asks before changing data.
// --yes skips; without a terminal the change needs --yes.
func confirmChange(method, path string, body []byte, question, cancelled string) error {
	ui.Notef("%s %s %s", ui.Bold(method), path, ui.Dim(string(body)))
	if flagYes {
		return nil
	}
	if !ui.IsTTY(os.Stdin) {
		return exitWith(api.ExitUsage, i18n.Errorf("perubahan ini butuh konfirmasi: tambahkan --yes"))
	}
	fmt.Fprintf(os.Stderr, "%s [y/N] ", question)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "ya" && a != "yes" {
		return exitWith(api.ExitCancelled, errors.New(cancelled))
	}
	return nil
}

// send runs a mutating call (optionally after confirmation) and renders it.
func send(cmd *cobra.Command, method, path string, body interface{}, confirm bool) error {
	var raw []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return exitWith(api.ExitUsage, err)
		}
		raw = b
	}
	if confirm {
		if err := confirmChange(method, path, raw, i18n.T("Simpan perubahan ini?"), i18n.T("dibatalkan, tidak ada yang diubah")); err != nil {
			return err
		}
	}
	data, err := memberCall(cmd.Context(), method, path, nil, raw)
	if err != nil {
		return err
	}
	return renderData(data)
}

func get(cmd *cobra.Command, path string, q url.Values) error {
	data, err := memberCall(cmd.Context(), "GET", path, q, nil)
	if err != nil {
		return err
	}
	return renderData(data)
}

// readJSON parses --data '<JSON>' or --data @file.json into an object.
func readJSON(raw string) (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if raw == "" {
		return out, nil
	}
	if strings.HasPrefix(raw, "@") {
		b, err := os.ReadFile(raw[1:])
		if err != nil {
			return nil, exitWith(api.ExitUsage, err)
		}
		raw = string(b)
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, exitWith(api.ExitUsage, i18n.Errorf("--data bukan objek JSON valid: %w", err))
	}
	return out, nil
}

// ── Alert Autopilot ─────────────────────────────────────────────────────────

var alertCmd = &cobra.Command{
	Use:   "alert",
	Short: i18n.T("Alert Autopilot (member Prime aktif; 2 token per notifikasi terpicu)"),
	Long: i18n.T("Alert Autopilot milik akun ini: notifikasi lonceng + Web Push PTB, dievaluasi server tanpa AI.") + "\n" +
		i18n.T("Membuat, mengubah, dan menghapus gratis;") + " " + alertCostNote + "\n" +
		i18n.T("Membuat atau mengaktifkan ulang wajib --accept-cost. Bukan order dan bukan saran investasi."),
}

var (
	alAll, alAccept, alPause, alResume                  bool
	alSymbol, alCondition, alTF, alSide, alBroker       string
	alMode, alConditions, alThesisID, alTrigger, alNote string
	alPrice, alThreshold, alRefPrice                    float64
	alBars, alDays, alExpires                           int
	alMinValue                                          int64
)

// alertBody collects the alert fields that were set on the command line
// (note → message, as the MCP server sends it).
func alertBody(cmd *cobra.Command) (map[string]interface{}, error) {
	b := map[string]interface{}{}
	f := cmd.Flags()
	set := func(name, key string, v interface{}) {
		if f.Changed(name) {
			b[key] = v
		}
	}
	set("condition", "condition", strings.ToLower(alCondition))
	set("price", "price", alPrice)
	if strings.EqualFold(alTF, "1h") {
		alTF = "1H"
	} else {
		alTF = strings.ToLower(alTF)
	}
	set("tf", "tf", alTF)
	set("bars", "bars", alBars)
	set("threshold", "threshold", alThreshold)
	set("ref-price", "refPrice", alRefPrice)
	set("min-value", "minValue", alMinValue)
	set("side", "side", strings.ToUpper(alSide))
	set("days", "days", alDays)
	set("broker", "broker", upper(alBroker))
	set("mode", "mode", strings.ToLower(alMode))
	set("thesis-id", "thesisId", alThesisID)
	set("trigger", "trigger", strings.ToLower(alTrigger))
	set("note", "message", alNote)
	set("expires-days", "expiresDays", alExpires)
	if f.Changed("conditions") {
		var conds []interface{}
		if err := json.Unmarshal([]byte(alConditions), &conds); err != nil {
			return nil, exitWith(api.ExitUsage, i18n.Errorf("--conditions harus array JSON: %w", err))
		}
		b["conditions"] = conds
	}
	return b, nil
}

func addAlertFlags(c *cobra.Command) {
	f := c.Flags()
	f.StringVar(&alCondition, "condition", "", i18n.T("price: crossing|crossing_up|crossing_down|greater|less; close_bars/delta: greater|less; foreign_net (Foreign Investor): flip|negative_streak; broker_net: flip_sell|flip_buy"))
	f.Float64Var(&alPrice, "price", 0, i18n.T("price/close_bars: level harga"))
	f.StringVar(&alTF, "tf", "", i18n.T("close_bars/delta: timeframe 1m, 5m, 15m, 1H"))
	f.IntVar(&alBars, "bars", 0, i18n.T("close_bars: N bar berturut (≤20); delta: jendela N bar (≤60)"))
	f.Float64Var(&alThreshold, "threshold", 0, i18n.T("delta: rasio −1..1; giveback: persen turun (mis. 5)"))
	f.Float64Var(&alRefPrice, "ref-price", 0, i18n.T("giveback: harga referensi (kosong = puncak sejak dibuat)"))
	f.Int64Var(&alMinValue, "min-value", 0, i18n.T("big_trade: nilai minimum satu order agresif (Rp, ≥ 1.000.000)"))
	f.StringVar(&alSide, "side", "", i18n.T("big_trade: BUY atau SELL (kosong = keduanya)"))
	f.IntVar(&alDays, "days", 0, i18n.T("foreign_net (Foreign Investor) negative_streak: N hari (2–20)"))
	f.StringVar(&alBroker, "broker", "", i18n.T("broker_net: kode broker"))
	f.StringVar(&alMode, "mode", "", i18n.T("thesis: any atau all"))
	f.StringVar(&alConditions, "conditions", "", i18n.T(`thesis: 1–3 kondisi EOD, JSON mis. '[{"kind":"foreign_net","condition":"flip"}]'`))
	f.StringVar(&alThesisID, "thesis-id", "", i18n.T("thesis: id tesis di jurnal (opsional)"))
	f.StringVar(&alTrigger, "trigger", "", i18n.T("once (default) atau once_day"))
	f.StringVar(&alNote, "note", "", i18n.T("catatan yang ikut di notifikasi (maks 300)"))
	f.IntVar(&alExpires, "expires-days", 0, i18n.T("umur alert dalam hari (default dan maks 30)"))
	f.BoolVar(&alAccept, "accept-cost", false, i18n.T("setuju biaya 2 token per notifikasi terpicu (wajib saat create/resume)"))
}

var alertListCmd = &cobra.Command{
	Use: "list", Short: i18n.T("Daftar alert, status, dan kuota (gratis)"), Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		q := url.Values{}
		if !alAll {
			q.Set("autopilot", "1")
		}
		if alSymbol != "" {
			q.Set("symbol", upper(alSymbol))
		}
		return get(cmd, "/alerts", q)
	},
}

var alertKinds = "price, big_trade, close_bars, delta, giveback, foreign_net, broker_net, thesis"

var alertCreateCmd = &cobra.Command{
	Use:   "create <KIND> <SYMBOL>",
	Short: i18n.T("Buat alert Autopilot (wajib --accept-cost; 2 token per notifikasi)"),
	Long: "KIND: " + alertKinds + ".\n" + i18n.T("Intraday: price, big_trade, close_bars, delta, giveback. EOD (dicek setelah data akhir hari): foreign_net (net Foreign Investor), broker_net, thesis.") + "\n" +
		alertCostNote + " " + i18n.T("Maks 5 alert Autopilot aktif."),
	Example: "  ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost\n" +
		"  ptb alert create big_trade TLKM --min-value 5000000000 --side BUY --accept-cost\n" +
		"  ptb alert create foreign_net ADRO --condition negative_streak --days 3 --accept-cost",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		kind := strings.ToLower(args[0])
		if !strings.Contains(", "+alertKinds+",", ", "+kind+",") {
			return exitWith(api.ExitUsage, i18n.Errorf("KIND tidak dikenal %q; pilih: %s", kind, alertKinds))
		}
		ui.Notef("%s", ui.Warn(alertCostNote))
		if !alAccept {
			return exitWith(api.ExitUsage, i18n.New("tambahkan --accept-cost untuk menyetujui biaya 2 token per notifikasi terpicu"))
		}
		b, err := alertBody(cmd)
		if err != nil {
			return err
		}
		b["kind"], b["symbol"], b["acceptCost"] = kind, upper(args[1]), true
		return send(cmd, "POST", "/alerts", b, false)
	},
}

var alertUpdateCmd = &cobra.Command{
	Use:     "update <ID>",
	Short:   i18n.T("Jeda, aktifkan lagi (wajib --accept-cost), atau ubah parameter alert"),
	Long:    i18n.T("Field yang diisi menggantikan yang lama. --resume menghitung ulang umur alert dan wajib --accept-cost.\n") + alertCostNote,
	Example: "  ptb alert update 674a… --pause\n  ptb alert update 674a… --resume --accept-cost\n  ptb alert update 674a… --price 9100",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if alPause && alResume {
			return exitWith(api.ExitUsage, i18n.New("pilih salah satu: --pause atau --resume"))
		}
		b, err := alertBody(cmd)
		if err != nil {
			return err
		}
		if alPause {
			b["action"] = "pause"
		}
		if alResume {
			ui.Notef("%s", ui.Warn(alertCostNote))
			if !alAccept {
				return exitWith(api.ExitUsage, i18n.New("--resume wajib --accept-cost (2 token per notifikasi terpicu)"))
			}
			b["action"], b["acceptCost"] = "resume", true
		}
		if len(b) == 0 {
			return exitWith(api.ExitUsage, i18n.New("tidak ada yang diubah: isi --pause, --resume, atau field alert"))
		}
		if err := validID("ID", args[0]); err != nil {
			return exitWith(api.ExitUsage, err)
		}
		return send(cmd, "PATCH", "/alerts/"+url.PathEscape(args[0]), b, true)
	},
}

var alertDeleteCmd = &cobra.Command{
	Use: "delete <ID>", Short: i18n.T("Hapus alert (permanen; minta konfirmasi)"), Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validID("ID", args[0]); err != nil {
			return exitWith(api.ExitUsage, err)
		}
		return send(cmd, "DELETE", "/alerts/"+url.PathEscape(args[0]), nil, true)
	},
}

// ── Notifications ───────────────────────────────────────────────────────────

var (
	ntLimit         int
	ntUnread, ntAll bool
)

var notificationsCmd = &cobra.Command{
	Use:     "notifications",
	Aliases: []string{"notif"},
	Short:   i18n.T("Notifikasi PTB kamu (lonceng) — member Prime aktif, gratis"),
}

var notificationsListCmd = &cobra.Command{
	Use: "list", Short: i18n.T("Notifikasi terbaru dan jumlah belum dibaca"), Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		q := url.Values{}
		if ntLimit > 0 {
			q.Set("limit", strconv.Itoa(ntLimit))
		}
		if ntUnread {
			q.Set("unreadOnly", "true")
		}
		return get(cmd, "/me/notifications", q)
	},
}

var notificationsReadCmd = &cobra.Command{
	Use: "read [ID...]", Short: i18n.T("Tandai notifikasi sudah dibaca (ID tertentu atau --all)"),
	Example: "  ptb notifications read 674a… 674b…\n  ptb notifications read --all",
	RunE: func(cmd *cobra.Command, args []string) error {
		if ntAll {
			return send(cmd, "POST", "/me/notifications/read", map[string]interface{}{"all": true}, false)
		}
		if len(args) == 0 {
			return exitWith(api.ExitUsage, i18n.New("isi ID notifikasi atau --all"))
		}
		if len(args) > 100 {
			return exitWith(api.ExitUsage, i18n.New("maksimal 100 ID sekaligus"))
		}
		return send(cmd, "POST", "/me/notifications/read", map[string]interface{}{"ids": args}, false)
	},
}

// ── Theses & trading profile (Jurnal) ───────────────────────────────────────

var (
	thStatus, thCloseStatus, thID, thSymbol, thTitle, thReason, thReview, thData string
	thVersion                                                                    int
)

var thesisCmd = &cobra.Command{Use: "thesis", Short: i18n.T("Tesis trading di Jurnal (member Prime aktif)")}

var thesisListCmd = &cobra.Command{
	Use: "list", Short: i18n.T("Daftar tesis (gratis)"), Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		q := url.Values{}
		if thStatus != "" {
			q.Set("status", thStatus)
		}
		return get(cmd, "/journal/theses", q)
	},
}

var thesisSaveCmd = &cobra.Command{
	Use:   "save",
	Short: i18n.T("Simpan tesis baru, atau ubah tesis open (--id + --version); minta konfirmasi"),
	Long: i18n.T(`Isi lewat flag dan/atau --data '<JSON>' (field: symbol, title, reason, invalidation[], reviewDate,
eventIds[], episodeId, playbookId). Flag menimpa --data. Tidak mengirim order.`),
	Example: i18n.T(`  ptb journal thesis save --symbol BBCA --reason "Akumulasi Foreign Investor 5 hari" --review-date 2026-12-20`) + "\n" +
		`  ptb journal thesis save --id 674a… --version 2 --data '{"invalidation":[{"kind":"price_close","op":"below","value":8800}]}'`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		b, err := readJSON(thData)
		if err != nil {
			return err
		}
		f := cmd.Flags()
		if f.Changed("symbol") {
			b["symbol"] = upper(thSymbol)
		}
		if f.Changed("title") {
			b["title"] = thTitle
		}
		if f.Changed("reason") {
			b["reason"] = thReason
		}
		if f.Changed("review-date") {
			b["reviewDate"] = thReview
		}
		if f.Changed("version") {
			b["version"] = thVersion
		}
		delete(b, "id")
		if thID == "" {
			if b["symbol"] == nil || b["reason"] == nil {
				return exitWith(api.ExitUsage, i18n.New("tesis baru butuh --symbol dan --reason"))
			}
			return send(cmd, "POST", "/journal/theses", b, true)
		}
		if b["version"] == nil {
			return exitWith(api.ExitUsage, i18n.New("--version wajib saat mengubah tesis (lihat `ptb journal thesis list`)"))
		}
		if err := validID("--id", thID); err != nil {
			return exitWith(api.ExitUsage, err)
		}
		return send(cmd, "PUT", "/journal/theses/"+url.PathEscape(thID), b, true)
	},
}

var thesisCloseCmd = &cobra.Command{
	Use: "close <ID>", Short: i18n.T("Tutup tesis open: closed atau invalidated (tidak bisa dibuka lagi); minta konfirmasi"),
	Example: i18n.T(`  ptb journal thesis close 674a… --version 3 --status invalidated --reason "Close di bawah 8.800"`),
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("version") {
			return exitWith(api.ExitUsage, i18n.New("--version wajib (lihat `ptb journal thesis list`)"))
		}
		st := thCloseStatus
		if st == "" {
			st = "closed"
		}
		if st != "closed" && st != "invalidated" {
			return exitWith(api.ExitUsage, i18n.New("--status: closed atau invalidated"))
		}
		b := map[string]interface{}{"version": thVersion, "status": st}
		if thReason != "" {
			b["reason"] = thReason
		}
		if err := validID("ID", args[0]); err != nil {
			return exitWith(api.ExitUsage, err)
		}
		return send(cmd, "POST", "/journal/theses/"+url.PathEscape(args[0])+"/close", b, true)
	},
}

var (
	pfStyle, pfHorizon, pfTone  string
	pfRisk, pfFeeBuy, pfFeeSell float64
	pfMaxPos                    int
	pfRules                     []string
)

var profileCmd = &cobra.Command{Use: "profile", Short: i18n.T("Profil trading & persona analis (member Prime aktif)")}

var profileGetCmd = &cobra.Command{
	Use: "get", Short: i18n.T("Lihat profil trading (gratis)"), Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error { return get(cmd, "/journal/profile", nil) },
}

var profileSaveCmd = &cobra.Command{
	Use:     "save",
	Short:   i18n.T("Ubah profil trading; hanya field yang diisi yang berubah; minta konfirmasi"),
	Example: i18n.T(`  ptb journal profile save --style swing --risk-pct 1 --rule "jangan sarankan averaging down"`),
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		f := cmd.Flags()
		patch := map[string]interface{}{}
		set := func(name, key string, v interface{}) {
			if f.Changed(name) {
				patch[key] = v
			}
		}
		set("style", "style", pfStyle)
		set("horizon", "horizon", pfHorizon)
		set("risk-pct", "riskPct", pfRisk)
		set("fee-buy-pct", "feeBuyPct", pfFeeBuy)
		set("fee-sell-pct", "feeSellPct", pfFeeSell)
		set("max-positions", "maxPositions", pfMaxPos)
		set("tone", "analystTone", pfTone)
		set("rule", "analystRules", pfRules)
		if len(patch) == 0 {
			return exitWith(api.ExitUsage, i18n.New("tidak ada yang diubah; lihat `ptb journal profile save --help`"))
		}
		cur, err := memberCall(cmd.Context(), "GET", "/journal/profile", nil, nil)
		if err != nil {
			return err
		}
		base := map[string]interface{}{}
		_ = json.Unmarshal(cur, &base)
		if base == nil {
			base = map[string]interface{}{}
		}
		delete(base, "updatedAt")
		for k, v := range patch {
			base[k] = v
		}
		return send(cmd, "PUT", "/journal/profile", base, true)
	},
}

// ── Watchlist changes ───────────────────────────────────────────────────────

func watchlistChange(action string) *cobra.Command {
	short := i18n.T("Tambah saham di Watchlist (member Prime aktif; minta konfirmasi)")
	if action == "remove" {
		short = i18n.T("Hapus saham di Watchlist (member Prime aktif; minta konfirmasi)")
	}
	return &cobra.Command{
		Use:     action + " <SYMBOL...>",
		Short:   short,
		Example: "  ptb watchlist " + action + " BBCA TLKM",
		Args:    cobra.RangeArgs(1, 50),
		RunE: func(cmd *cobra.Command, args []string) error {
			syms := []string{}
			for _, a := range args {
				for _, s := range strings.Split(a, ",") {
					s = upper(s)
					if len(s) != 4 || strings.Trim(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
						return exitWith(api.ExitUsage, i18n.Errorf("kode saham tidak valid %q (4 huruf)", s))
					}
					syms = append(syms, s)
				}
			}
			if len(syms) > 50 {
				return exitWith(api.ExitUsage, i18n.New("maksimal 50 saham sekaligus"))
			}
			return send(cmd, "POST", "/me/watchlist", map[string]interface{}{"action": action, "symbols": syms}, true)
		},
	}
}

// ── Quiz episodes ───────────────────────────────────────────────────────────

var epMode, epSymbol, epDifficulty, epReason string

var episodeCmd = &cobra.Command{
	Use:   "episode",
	Short: i18n.T("Kuis latihan membaca chart dari data historis (khusus Prime, gratis)"),
}

var episodeGetCmd = &cobra.Command{
	Use:     "get",
	Short:   i18n.T("Mulai episode kuis: data sampai cutoff + pertanyaan"),
	Long:    i18n.T("--mode: chart_cut (tebak arah setelah cutoff), breakout, red_flag, blind (kode & tanggal disamarkan).\nJawab dengan `ptb episode reveal <EPISODE_ID> <PILIHAN>`. Bukan saran investasi."),
	Example: "  ptb episode get --mode chart_cut --difficulty medium",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		epMode, epDifficulty = strings.ToLower(strings.TrimSpace(epMode)), strings.ToLower(strings.TrimSpace(epDifficulty))
		switch epMode {
		case "chart_cut", "breakout", "red_flag", "blind":
		default:
			return exitWith(api.ExitUsage, i18n.New("--mode wajib: chart_cut, breakout, red_flag, atau blind"))
		}
		b := map[string]interface{}{"mode": epMode}
		if epSymbol != "" {
			b["symbol"] = upper(epSymbol)
		}
		if epDifficulty != "" {
			b["difficulty"] = epDifficulty
		}
		return send(cmd, "POST", "/episodes", b, false)
	},
}

var episodeRevealCmd = &cobra.Command{
	Use:     "reveal <EPISODE_ID> <PILIHAN>",
	Short:   i18n.T("Buka jawaban episode (sekali per episode) dan nilai prosesnya"),
	Example: i18n.T(`  ptb episode reveal ep_123 naik --reason "di atas MA20, Foreign Investor net beli"`),
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		b := map[string]interface{}{"choice": args[1]}
		if epReason != "" {
			b["reason"] = epReason
		}
		if err := validID("EPISODE_ID", args[0]); err != nil {
			return exitWith(api.ExitUsage, err)
		}
		return send(cmd, "POST", "/episodes/"+url.PathEscape(args[0])+"/reveal", b, false)
	},
}

func init() {
	alertListCmd.Flags().BoolVar(&alAll, "all", false, i18n.T("termasuk alert chart Order Flow (default hanya Autopilot)"))
	alertListCmd.Flags().StringVar(&alSymbol, "symbol", "", i18n.T("filter kode saham"))
	addAlertFlags(alertCreateCmd)
	addAlertFlags(alertUpdateCmd)
	alertUpdateCmd.Flags().BoolVar(&alPause, "pause", false, i18n.T("jeda alert"))
	alertUpdateCmd.Flags().BoolVar(&alResume, "resume", false, i18n.T("aktifkan lagi (wajib --accept-cost)"))
	alertCmd.AddCommand(alertListCmd, alertCreateCmd, alertUpdateCmd, alertDeleteCmd)

	notificationsListCmd.Flags().IntVar(&ntLimit, "limit", 0, i18n.T("jumlah notifikasi (default 20, maks 100)"))
	notificationsListCmd.Flags().BoolVar(&ntUnread, "unread", false, i18n.T("hanya yang belum dibaca"))
	notificationsReadCmd.Flags().BoolVar(&ntAll, "all", false, i18n.T("tandai semua dibaca"))
	notificationsCmd.AddCommand(notificationsListCmd, notificationsReadCmd)

	thesisListCmd.Flags().StringVar(&thStatus, "status", "", i18n.T("open, closed, atau invalidated (kosong = semua)"))
	sf := thesisSaveCmd.Flags()
	sf.StringVar(&thID, "id", "", i18n.T("id tesis yang diubah (kosong = tesis baru)"))
	sf.IntVar(&thVersion, "version", 0, i18n.T("version terakhir (wajib saat mengubah)"))
	sf.StringVar(&thSymbol, "symbol", "", i18n.T("kode saham"))
	sf.StringVar(&thTitle, "title", "", i18n.T("judul (maks 120)"))
	sf.StringVar(&thReason, "reason", "", i18n.T("alasan / isi tesis"))
	sf.StringVar(&thReview, "review-date", "", i18n.T("tanggal review YYYY-MM-DD"))
	sf.StringVar(&thData, "data", "", i18n.T("isi JSON tambahan, atau @file.json"))
	cf := thesisCloseCmd.Flags()
	cf.IntVar(&thVersion, "version", 0, i18n.T("version terakhir (wajib)"))
	cf.StringVar(&thCloseStatus, "status", "closed", i18n.T("closed atau invalidated"))
	cf.StringVar(&thReason, "reason", "", i18n.T("alasan penutupan / pelajaran"))
	thesisCmd.AddCommand(thesisListCmd, thesisSaveCmd, thesisCloseCmd)

	pf := profileSaveCmd.Flags()
	pf.StringVar(&pfStyle, "style", "", i18n.T("scalping, intraday, swing, position, investing"))
	pf.StringVar(&pfHorizon, "horizon", "", i18n.T(`mis. "1-4 minggu"`))
	pf.Float64Var(&pfRisk, "risk-pct", 0, i18n.T("risiko default per trade, % modal"))
	pf.Float64Var(&pfFeeBuy, "fee-buy-pct", 0, i18n.T("fee beli, %"))
	pf.Float64Var(&pfFeeSell, "fee-sell-pct", 0, i18n.T("fee jual, %"))
	pf.IntVar(&pfMaxPos, "max-positions", 0, i18n.T("jumlah posisi maksimal"))
	pf.StringVar(&pfTone, "tone", "", i18n.T("gaya bahasa analis AI"))
	pf.StringArrayVar(&pfRules, "rule", nil, i18n.T("aturan untuk analis AI (boleh berulang; menggantikan daftar lama)"))
	profileCmd.AddCommand(profileGetCmd, profileSaveCmd)
	journalCmd.AddCommand(thesisCmd, profileCmd)

	episodeGetCmd.Flags().StringVar(&epMode, "mode", "", i18n.T("chart_cut, breakout, red_flag, blind (wajib)"))
	episodeGetCmd.Flags().StringVar(&epSymbol, "symbol", "", i18n.T("kode saham (kosong = acak dari saham likuid)"))
	episodeGetCmd.Flags().StringVar(&epDifficulty, "difficulty", "", i18n.T("easy, medium (default), hard"))
	episodeRevealCmd.Flags().StringVar(&epReason, "reason", "", i18n.T("alasan pilihanmu (dipakai menilai proses)"))
	episodeCmd.AddCommand(episodeGetCmd, episodeRevealCmd)

	rootCmd.AddCommand(alertCmd, notificationsCmd, episodeCmd)
	for _, c := range rootCmd.Commands() {
		if c.Name() == "watchlist" {
			c.AddCommand(watchlistChange("add"), watchlistChange("remove"))
		}
	}
}
