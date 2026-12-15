package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/auth"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

const (
	modeMember    = "member"
	modeDeveloper = "developer"
)

var (
	flagAs     string
	flagAPIKey bool
	flagQuery  []string
	flagMethod string
	flagData   string
	flagIdem   string
)

// postPaths are the only POST routes of the catalog the CLI sends.
var postPaths = map[string]bool{"/batch": true, "/quota/estimate": true}

// mode decides how a command bills: --as, then a Developers PTB_API_KEY,
// then a member PTB_API_KEY, then the profile's last login.
func mode() string {
	switch flagAs {
	case modeMember, modeDeveloper:
		return flagAs
	}
	if k := strings.TrimSpace(os.Getenv("PTB_API_KEY")); k != "" {
		if auth.IsDevKey(k) {
			return modeDeveloper
		}
		return modeMember
	}
	if cfg != nil && cfg.Profile(flagProfile).Mode == modeDeveloper {
		return modeDeveloper
	}
	return modeMember
}

func devClient() (*api.DevClient, auth.Source, error) {
	key, src, err := auth.DevKey(flagProfile)
	if err != nil {
		return nil, "", exitWith(api.ExitAuth, err)
	}
	base := cfg.Profile(flagProfile).DevAPI
	if flagVerbose {
		ui.Errf("%s", ui.Dim(fmt.Sprintf("api=%s auth=%s profile=%s mode=developer", base, src, flagProfile)))
	}
	return api.NewDev(base, key, flagTimeout), src, nil
}

func errDeveloperMode() error {
	return exitWith(api.ExitUsage, i18n.New("perintah ini memakai akun member (token Play); sekarang mode developer (Kredit). "+
		"Pakai `ptb api <path>` (mis. `ptb api /stocks/BBCA/orderflow`) atau tambahkan --as member"))
}

func reportDevBilling(b api.DevBilling) {
	msg := i18n.Tf("Kredit terpakai: %d", b.CreditsCharged)
	if b.BalanceAfter != nil {
		msg += "  ·  " + i18n.Tf("saldo: %d", *b.BalanceAfter)
	}
	if b.Rule != "" {
		msg += "  ·  " + b.Rule
	}
	ui.Notef("%s", ui.Dim(msg))
}

func runDev(ctx context.Context, path string, q url.Values) error {
	return runDevReq(ctx, "GET", path, q, nil)
}

func runDevReq(ctx context.Context, method, path string, q url.Values, body []byte) error {
	c, _, err := devClient()
	if err != nil {
		return err
	}
	var res *api.DevResponse
	if method == "POST" {
		res, err = c.Post(ctx, path, q, body, flagIdem)
	} else {
		res, err = c.Get(ctx, path, q, flagIdem)
	}
	if err != nil {
		return err
	}
	if format() == ui.JSON {
		// keep billing for scripts
		b, _ := json.Marshal(res)
		return ui.Render(os.Stdout, b, format())
	}
	if err := ui.Render(os.Stdout, res.Data, format()); err != nil {
		return err
	}
	reportDevBilling(res.Billing)
	return nil
}

// readAPIKey takes the key from stdin when piped, else asks without echo.
func readAPIKey() (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", i18n.New("tidak ada API key di stdin")
		}
		return strings.TrimSpace(line), nil
	}
	fmt.Fprint(os.Stderr, i18n.T("API key PTB Developers (ptbk_live_…): "))
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return strings.TrimSpace(string(b)), err
}

func loginDeveloper(cmd *cobra.Command) error {
	key, err := readAPIKey()
	if err != nil {
		return exitWith(api.ExitUsage, err)
	}
	if !auth.IsDevKey(key) {
		return exitWith(api.ExitUsage, i18n.New("bukan API key Developers: harus diawali ptbk_live_ (buat di developers.papertobillion.com → Console → API keys)"))
	}
	c := api.NewDev(cfg.Profile(flagProfile).DevAPI, key, flagTimeout)
	res, err := c.Get(cmd.Context(), "/account", nil, "")
	if err != nil {
		return err
	}
	where, err := auth.SaveDevKey(flagProfile, key)
	if err != nil {
		return err
	}
	cfg.SetMode(flagProfile, modeDeveloper)
	if err := cfg.Save(); err != nil {
		ui.Errf("%s", ui.Caution(i18n.Tf("config tidak tersimpan: %s", err.Error())))
	}
	ui.Notef("%s", ui.OK(i18n.Tf("Mode developer aktif. Key disimpan di %s.", where)))
	var acc struct {
		Plan string `json:"plan"`
	}
	_ = json.Unmarshal(res.Data, &acc)
	if acc.Plan != "" {
		ui.Notef(i18n.T("Paket: %s  ·  tagihan: Kredit Developers"), ui.Bold(acc.Plan))
	}
	return nil
}

var apiCmd = &cobra.Command{
	Use:   "api <path>",
	Short: i18n.T("Panggil endpoint PTB Developers API (mode developer, Kredit)"),
	Long: i18n.T(`Memanggil endpoint di katalog PTB API v1 dengan API key Developers (ptbk_live_).
Tagihan memakai Kredit Developers sesuai katalog; sesi yang sudah selesai juga ditagih.

POST (-X POST --data '<JSON>' atau --data @file.json) hanya untuk /batch dan /quota/estimate.
/quota/estimate gratis (perkiraan Kredit). /batch memotong Kredit: CLI meminta konfirmasi
(--yes untuk lewati). Setiap panggilan, GET juga, membawa Idempotency-Key (otomatis, atau
--idempotency-key) yang dipakai ulang saat retry, sehingga pengulangan saat jaringan putus
tidak menagih dua kali.

Contoh:
  ptb api /stocks/BBCA/orderflow -Q tf=5m -Q date=2026-11-27
  ptb api /market/net-flow -Q sort=net_value -Q limit=20
  ptb api /account/balance
  ptb api -X POST /quota/estimate --data '{"items":[{"id":"a","path":"/market/eod","params":{"date":"2026-11-27"}}]}'
  ptb api -X POST /batch --data @batch.json --yes`),
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]
		if strings.Contains(path, "..") || strings.HasPrefix(strings.TrimPrefix(path, "/v1"), "/stream") {
			return exitWith(api.ExitUsage, i18n.New("path tidak valid (WebSocket /stream tidak lewat CLI)"))
		}
		q := url.Values{}
		for _, kv := range flagQuery {
			k, v, ok := strings.Cut(kv, "=")
			if !ok || k == "" {
				return exitWith(api.ExitUsage, i18n.Errorf("-Q harus key=value: %q", kv))
			}
			q.Add(k, v)
		}
		method := strings.ToUpper(flagMethod)
		switch method {
		case "", "GET":
			if flagData != "" {
				return exitWith(api.ExitUsage, i18n.New("--data hanya untuk -X POST"))
			}
			return runDev(cmd.Context(), path, q)
		case "POST":
		default:
			return exitWith(api.ExitUsage, i18n.Errorf("metode %q tidak didukung (GET atau POST)", flagMethod))
		}
		clean := "/" + strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(path, "/"), "v1"), "/")
		if !postPaths[clean] {
			return exitWith(api.ExitUsage, i18n.New("POST hanya untuk /batch dan /quota/estimate"))
		}
		raw := flagData
		if strings.HasPrefix(raw, "@") {
			b, err := os.ReadFile(raw[1:])
			if err != nil {
				return exitWith(api.ExitUsage, err)
			}
			raw = string(b)
		}
		var v map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return exitWith(api.ExitUsage, i18n.Errorf("--data wajib objek JSON valid: %w", err))
		}
		if clean == "/batch" {
			if flagIdem == "" {
				flagIdem = api.NewIdempotencyKey()
			}
			if err := confirmChange("POST", "/v1/batch", []byte(raw), i18n.T("Batch ini memotong Kredit Developers. Lanjutkan?"), i18n.T("dibatalkan, tidak ada Kredit yang dipotong")); err != nil {
				return err
			}
		}
		return runDevReq(cmd.Context(), "POST", clean, q, []byte(raw))
	},
}

var creditsCmd = &cobra.Command{
	Use:   "credits",
	Short: i18n.T("Saldo Kredit Developers (mode developer, gratis)"),
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDev(cmd.Context(), "/account/balance", nil)
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagAs, "as", "", i18n.T("paksa mode: member (token Play) atau developer (Kredit)"))
	loginCmd.Flags().BoolVar(&flagAPIKey, "api-key", false, i18n.T("login mode developer dengan API key ptbk_live_ (dibaca dari stdin atau prompt)"))
	apiCmd.Flags().StringArrayVarP(&flagQuery, "query", "Q", nil, i18n.T("parameter query key=value (boleh berulang)"))
	apiCmd.Flags().StringVarP(&flagMethod, "method", "X", "GET", i18n.T("GET atau POST (POST hanya /batch dan /quota/estimate)"))
	apiCmd.Flags().StringVar(&flagData, "data", "", i18n.T("body JSON untuk POST, atau @file.json"))
	apiCmd.Flags().StringVar(&flagIdem, "idempotency-key", "", i18n.T("Idempotency-Key (default otomatis untuk GET dan /batch; dipakai ulang saat retry)"))
	rootCmd.AddCommand(apiCmd, creditsCmd)
}
