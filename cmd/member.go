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
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

// Member write commands: Alert Autopilot, notifications, theses, trading
// profile, Watchlist changes, and the quiz episodes. Routes and bodies mirror
// the PTB MCP server (mcp/src/client.ts, mcp/src/tools.ts).

const alertCostNote = "PERHATIAN: alert gratis dibuat, tetapi SETIAP notifikasi yang terpicu memotong 2 token."

// confirmChange shows what will be sent and asks before changing data.
// --yes skips; without a terminal the change needs --yes.
func confirmChange(method, path string, body []byte, question, cancelled string) error {
	ui.Notef("%s %s %s", ui.Bold(method), path, ui.Dim(string(body)))
	if flagYes {
		return nil
	}
	if !ui.IsTTY(os.Stdin) {
		return exitWith(api.ExitUsage, fmt.Errorf("perubahan ini butuh konfirmasi: tambahkan --yes"))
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
		if err := confirmChange(method, path, raw, "Simpan perubahan ini?", "dibatalkan, tidak ada yang diubah"); err != nil {
			return err
		}
	}
	c, _, err := client(cmd.Context())
	if err != nil {
		return err
	}
	res, err := c.Send(cmd.Context(), method, path, nil, raw)
	if err != nil {
		return err
	}
	return ui.Render(os.Stdout, res.Data, format())
}

func get(cmd *cobra.Command, path string, q url.Values) error {
	c, _, err := client(cmd.Context())
	if err != nil {
		return err
	}
	res, err := c.Get(cmd.Context(), path, q, api.Options{})
	if err != nil {
		return err
	}
	return ui.Render(os.Stdout, res.Data, format())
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
		return nil, exitWith(api.ExitUsage, fmt.Errorf("--data bukan objek JSON valid: %w", err))
	}
	return out, nil
}

// ── Alert Autopilot ─────────────────────────────────────────────────────────

var alertCmd = &cobra.Command{
	Use:   "alert",
	Short: "Alert Autopilot (member Prime aktif; 2 token per notifikasi terpicu)",
	Long: `Alert Autopilot milik akun ini: notifikasi lonceng + Web Push PTB, dievaluasi server tanpa AI.
Membuat, mengubah, dan menghapus gratis; ` + alertCostNote + `
Membuat atau mengaktifkan ulang wajib --accept-cost. Bukan order dan bukan saran investasi.`,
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
	set("condition", "condition", alCondition)
	set("price", "price", alPrice)
	set("tf", "tf", alTF)
	set("bars", "bars", alBars)
	set("threshold", "threshold", alThreshold)
	set("ref-price", "refPrice", alRefPrice)
	set("min-value", "minValue", alMinValue)
	set("side", "side", strings.ToUpper(alSide))
	set("days", "days", alDays)
	set("broker", "broker", upper(alBroker))
	set("mode", "mode", alMode)
	set("thesis-id", "thesisId", alThesisID)
	set("trigger", "trigger", alTrigger)
	set("note", "message", alNote)
	set("expires-days", "expiresDays", alExpires)
	if f.Changed("conditions") {
		var conds []interface{}
		if err := json.Unmarshal([]byte(alConditions), &conds); err != nil {
			return nil, exitWith(api.ExitUsage, fmt.Errorf("--conditions harus array JSON: %w", err))
		}
		b["conditions"] = conds
	}
	return b, nil
}

func addAlertFlags(c *cobra.Command) {
	f := c.Flags()
	f.StringVar(&alCondition, "condition", "", "price: crossing|crossing_up|crossing_down|greater|less; close_bars/delta: greater|less; foreign_net: flip|negative_streak; broker_net: flip_sell|flip_buy")
	f.Float64Var(&alPrice, "price", 0, "price/close_bars: level harga")
	f.StringVar(&alTF, "tf", "", "close_bars/delta: timeframe 1m, 5m, 15m, 1H")
	f.IntVar(&alBars, "bars", 0, "close_bars: N bar berturut (≤20); delta: jendela N bar (≤60)")
	f.Float64Var(&alThreshold, "threshold", 0, "delta: rasio −1..1; giveback: persen turun (mis. 5)")
	f.Float64Var(&alRefPrice, "ref-price", 0, "giveback: harga referensi (kosong = puncak sejak dibuat)")
	f.Int64Var(&alMinValue, "min-value", 0, "big_trade: nilai minimum satu order agresif (Rp, ≥ 1.000.000)")
	f.StringVar(&alSide, "side", "", "big_trade: BUY atau SELL (kosong = keduanya)")
	f.IntVar(&alDays, "days", 0, "foreign_net negative_streak: N hari (2–20)")
	f.StringVar(&alBroker, "broker", "", "broker_net: kode broker")
	f.StringVar(&alMode, "mode", "", "thesis: any atau all")
	f.StringVar(&alConditions, "conditions", "", `thesis: 1–3 kondisi EOD, JSON mis. '[{"kind":"foreign_net","condition":"flip"}]'`)
	f.StringVar(&alThesisID, "thesis-id", "", "thesis: id tesis di jurnal (opsional)")
	f.StringVar(&alTrigger, "trigger", "", "once (default) atau once_day")
	f.StringVar(&alNote, "note", "", "catatan yang ikut di notifikasi (maks 300)")
	f.IntVar(&alExpires, "expires-days", 0, "umur alert dalam hari (default dan maks 30)")
	f.BoolVar(&alAccept, "accept-cost", false, "setuju biaya 2 token per notifikasi terpicu (wajib saat create/resume)")
}

var alertListCmd = &cobra.Command{
	Use: "list", Short: "Daftar alert, status, dan kuota (gratis)", Args: cobra.NoArgs,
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
	Short: "Buat alert Autopilot (wajib --accept-cost; 2 token per notifikasi)",
	Long: "KIND: " + alertKinds + ".\nIntraday: price, big_trade, close_bars, delta, giveback. EOD (dicek setelah data akhir hari): foreign_net, broker_net, thesis.\n" +
		alertCostNote + " Maks 5 alert Autopilot aktif.",
	Example: "  ptb alert create price BBCA --condition crossing_up --price 9000 --accept-cost\n" +
		"  ptb alert create big_trade TLKM --min-value 5000000000 --side BUY --accept-cost\n" +
		"  ptb alert create foreign_net ADRO --condition negative_streak --days 3 --accept-cost",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		kind := strings.ToLower(args[0])
		if !strings.Contains(", "+alertKinds+",", ", "+kind+",") {
			return exitWith(api.ExitUsage, fmt.Errorf("KIND tidak dikenal %q; pilih: %s", kind, alertKinds))
		}
		ui.Notef("%s", ui.Warn(alertCostNote))
		if !alAccept {
			return exitWith(api.ExitUsage, errors.New("tambahkan --accept-cost untuk menyetujui biaya 2 token per notifikasi terpicu"))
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
	Short:   "Jeda, aktifkan lagi (wajib --accept-cost), atau ubah parameter alert",
	Long:    "Field yang diisi menggantikan yang lama. --resume menghitung ulang umur alert dan wajib --accept-cost.\n" + alertCostNote,
	Example: "  ptb alert update 674a… --pause\n  ptb alert update 674a… --resume --accept-cost\n  ptb alert update 674a… --price 9100",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if alPause && alResume {
			return exitWith(api.ExitUsage, errors.New("pilih salah satu: --pause atau --resume"))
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
				return exitWith(api.ExitUsage, errors.New("--resume wajib --accept-cost (2 token per notifikasi terpicu)"))
			}
			b["action"], b["acceptCost"] = "resume", true
		}
		if len(b) == 0 {
			return exitWith(api.ExitUsage, errors.New("tidak ada yang diubah: isi --pause, --resume, atau field alert"))
		}
		return send(cmd, "PATCH", "/alerts/"+url.PathEscape(args[0]), b, true)
	},
}

var alertDeleteCmd = &cobra.Command{
	Use: "delete <ID>", Short: "Hapus alert (permanen; minta konfirmasi)", Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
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
	Short:   "Notifikasi PTB kamu (lonceng) — member Prime aktif, gratis",
}

var notificationsListCmd = &cobra.Command{
	Use: "list", Short: "Notifikasi terbaru dan jumlah belum dibaca", Args: cobra.NoArgs,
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
	Use: "read [ID...]", Short: "Tandai notifikasi sudah dibaca (ID tertentu atau --all)",
	Example: "  ptb notifications read 674a… 674b…\n  ptb notifications read --all",
	RunE: func(cmd *cobra.Command, args []string) error {
		if ntAll {
			return send(cmd, "POST", "/me/notifications/read", map[string]interface{}{"all": true}, false)
		}
		if len(args) == 0 {
			return exitWith(api.ExitUsage, errors.New("isi ID notifikasi atau --all"))
		}
		if len(args) > 100 {
			return exitWith(api.ExitUsage, errors.New("maksimal 100 ID sekaligus"))
		}
		return send(cmd, "POST", "/me/notifications/read", map[string]interface{}{"ids": args}, false)
	},
}

// ── Theses & trading profile (Jurnal) ───────────────────────────────────────

var (
	thStatus, thCloseStatus, thID, thSymbol, thTitle, thReason, thReview, thData string
	thVersion                                                                    int
)

var thesisCmd = &cobra.Command{Use: "thesis", Short: "Tesis trading di Jurnal (member Prime aktif)"}

var thesisListCmd = &cobra.Command{
	Use: "list", Short: "Daftar tesis (gratis)", Args: cobra.NoArgs,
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
	Short: "Simpan tesis baru, atau ubah tesis open (--id + --version); minta konfirmasi",
	Long: `Isi lewat flag dan/atau --data '<JSON>' (field: symbol, title, reason, invalidation[], reviewDate,
eventIds[], episodeId, playbookId). Flag menimpa --data. Tidak mengirim order.`,
	Example: `  ptb journal thesis save --symbol BBCA --reason "Akumulasi asing 5 hari" --review-date 2026-12-20
  ptb journal thesis save --id 674a… --version 2 --data '{"invalidation":[{"kind":"price_close","op":"below","value":8800}]}'`,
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
				return exitWith(api.ExitUsage, errors.New("tesis baru butuh --symbol dan --reason"))
			}
			return send(cmd, "POST", "/journal/theses", b, true)
		}
		if b["version"] == nil {
			return exitWith(api.ExitUsage, errors.New("--version wajib saat mengubah tesis (lihat `ptb journal thesis list`)"))
		}
		return send(cmd, "PUT", "/journal/theses/"+url.PathEscape(thID), b, true)
	},
}

var thesisCloseCmd = &cobra.Command{
	Use: "close <ID>", Short: "Tutup tesis open: closed atau invalidated (tidak bisa dibuka lagi); minta konfirmasi",
	Example: `  ptb journal thesis close 674a… --version 3 --status invalidated --reason "Close di bawah 8.800"`,
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cmd.Flags().Changed("version") {
			return exitWith(api.ExitUsage, errors.New("--version wajib (lihat `ptb journal thesis list`)"))
		}
		st := thCloseStatus
		if st == "" {
			st = "closed"
		}
		if st != "closed" && st != "invalidated" {
			return exitWith(api.ExitUsage, errors.New("--status: closed atau invalidated"))
		}
		b := map[string]interface{}{"version": thVersion, "status": st}
		if thReason != "" {
			b["reason"] = thReason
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

var profileCmd = &cobra.Command{Use: "profile", Short: "Profil trading & persona analis (member Prime aktif)"}

var profileGetCmd = &cobra.Command{
	Use: "get", Short: "Lihat profil trading (gratis)", Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error { return get(cmd, "/journal/profile", nil) },
}

var profileSaveCmd = &cobra.Command{
	Use:     "save",
	Short:   "Ubah profil trading; hanya field yang diisi yang berubah; minta konfirmasi",
	Example: `  ptb journal profile save --style swing --risk-pct 1 --rule "jangan sarankan averaging down"`,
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
			return exitWith(api.ExitUsage, errors.New("tidak ada yang diubah; lihat `ptb journal profile save --help`"))
		}
		c, _, err := client(cmd.Context())
		if err != nil {
			return err
		}
		cur, err := c.Get(cmd.Context(), "/journal/profile", nil, api.Options{})
		if err != nil {
			return err
		}
		base := map[string]interface{}{}
		_ = json.Unmarshal(cur.Data, &base)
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
	verb := map[string]string{"add": "Tambah", "remove": "Hapus"}[action]
	return &cobra.Command{
		Use:     action + " <SYMBOL...>",
		Short:   verb + " saham di Watchlist (member Prime aktif; minta konfirmasi)",
		Example: "  ptb watchlist " + action + " BBCA TLKM",
		Args:    cobra.RangeArgs(1, 50),
		RunE: func(cmd *cobra.Command, args []string) error {
			syms := []string{}
			for _, a := range args {
				for _, s := range strings.Split(a, ",") {
					s = upper(s)
					if len(s) != 4 || strings.Trim(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
						return exitWith(api.ExitUsage, fmt.Errorf("kode saham tidak valid %q (4 huruf)", s))
					}
					syms = append(syms, s)
				}
			}
			if len(syms) > 50 {
				return exitWith(api.ExitUsage, errors.New("maksimal 50 saham sekaligus"))
			}
			return send(cmd, "POST", "/me/watchlist", map[string]interface{}{"action": action, "symbols": syms}, true)
		},
	}
}

// ── Quiz episodes ───────────────────────────────────────────────────────────

var epMode, epSymbol, epDifficulty, epReason string

var episodeCmd = &cobra.Command{
	Use:   "episode",
	Short: "Kuis latihan membaca chart dari data historis (Prime/Lite, gratis)",
}

var episodeGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Mulai episode kuis: data sampai cutoff + pertanyaan",
	Long: `--mode: chart_cut (tebak arah setelah cutoff), breakout, red_flag, blind (kode & tanggal disamarkan).
Jawab dengan ` + "`ptb episode reveal <EPISODE_ID> <PILIHAN>`" + `. Bukan saran investasi.`,
	Example: "  ptb episode get --mode chart_cut --difficulty medium",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		switch epMode {
		case "chart_cut", "breakout", "red_flag", "blind":
		default:
			return exitWith(api.ExitUsage, errors.New("--mode wajib: chart_cut, breakout, red_flag, atau blind"))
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
	Short:   "Buka jawaban episode (sekali per episode) dan nilai prosesnya",
	Example: `  ptb episode reveal ep_123 naik --reason "di atas MA20, asing net beli"`,
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		b := map[string]interface{}{"choice": args[1]}
		if epReason != "" {
			b["reason"] = epReason
		}
		return send(cmd, "POST", "/episodes/"+url.PathEscape(args[0])+"/reveal", b, false)
	},
}

func init() {
	alertListCmd.Flags().BoolVar(&alAll, "all", false, "termasuk alert chart Order Flow (default hanya Autopilot)")
	alertListCmd.Flags().StringVar(&alSymbol, "symbol", "", "filter kode saham")
	addAlertFlags(alertCreateCmd)
	addAlertFlags(alertUpdateCmd)
	alertUpdateCmd.Flags().BoolVar(&alPause, "pause", false, "jeda alert")
	alertUpdateCmd.Flags().BoolVar(&alResume, "resume", false, "aktifkan lagi (wajib --accept-cost)")
	alertCmd.AddCommand(alertListCmd, alertCreateCmd, alertUpdateCmd, alertDeleteCmd)

	notificationsListCmd.Flags().IntVar(&ntLimit, "limit", 0, "jumlah notifikasi (default 20, maks 100)")
	notificationsListCmd.Flags().BoolVar(&ntUnread, "unread", false, "hanya yang belum dibaca")
	notificationsReadCmd.Flags().BoolVar(&ntAll, "all", false, "tandai semua dibaca")
	notificationsCmd.AddCommand(notificationsListCmd, notificationsReadCmd)

	thesisListCmd.Flags().StringVar(&thStatus, "status", "", "open, closed, atau invalidated (kosong = semua)")
	sf := thesisSaveCmd.Flags()
	sf.StringVar(&thID, "id", "", "id tesis yang diubah (kosong = tesis baru)")
	sf.IntVar(&thVersion, "version", 0, "version terakhir (wajib saat mengubah)")
	sf.StringVar(&thSymbol, "symbol", "", "kode saham")
	sf.StringVar(&thTitle, "title", "", "judul (maks 120)")
	sf.StringVar(&thReason, "reason", "", "alasan / isi tesis")
	sf.StringVar(&thReview, "review-date", "", "tanggal review YYYY-MM-DD")
	sf.StringVar(&thData, "data", "", "isi JSON tambahan, atau @file.json")
	cf := thesisCloseCmd.Flags()
	cf.IntVar(&thVersion, "version", 0, "version terakhir (wajib)")
	cf.StringVar(&thCloseStatus, "status", "closed", "closed atau invalidated")
	cf.StringVar(&thReason, "reason", "", "alasan penutupan / pelajaran")
	thesisCmd.AddCommand(thesisListCmd, thesisSaveCmd, thesisCloseCmd)

	pf := profileSaveCmd.Flags()
	pf.StringVar(&pfStyle, "style", "", "scalping, intraday, swing, position, investing")
	pf.StringVar(&pfHorizon, "horizon", "", `mis. "1-4 minggu"`)
	pf.Float64Var(&pfRisk, "risk-pct", 0, "risiko default per trade, % modal")
	pf.Float64Var(&pfFeeBuy, "fee-buy-pct", 0, "fee beli, %")
	pf.Float64Var(&pfFeeSell, "fee-sell-pct", 0, "fee jual, %")
	pf.IntVar(&pfMaxPos, "max-positions", 0, "jumlah posisi maksimal")
	pf.StringVar(&pfTone, "tone", "", "gaya bahasa analis AI")
	pf.StringArrayVar(&pfRules, "rule", nil, "aturan untuk analis AI (boleh berulang; menggantikan daftar lama)")
	profileCmd.AddCommand(profileGetCmd, profileSaveCmd)
	journalCmd.AddCommand(thesisCmd, profileCmd)

	episodeGetCmd.Flags().StringVar(&epMode, "mode", "", "chart_cut, breakout, red_flag, blind (wajib)")
	episodeGetCmd.Flags().StringVar(&epSymbol, "symbol", "", "kode saham (kosong = acak dari saham likuid)")
	episodeGetCmd.Flags().StringVar(&epDifficulty, "difficulty", "", "easy, medium (default), hard")
	episodeRevealCmd.Flags().StringVar(&epReason, "reason", "", "alasan pilihanmu (dipakai menilai proses)")
	episodeCmd.AddCommand(episodeGetCmd, episodeRevealCmd)

	rootCmd.AddCommand(alertCmd, notificationsCmd, episodeCmd)
	for _, c := range rootCmd.Commands() {
		if c.Name() == "watchlist" {
			c.AddCommand(watchlistChange("add"), watchlistChange("remove"))
		}
	}
}
