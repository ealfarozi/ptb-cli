package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/auth"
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
)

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
	return exitWith(api.ExitUsage, errors.New("perintah ini memakai akun member (token Play); sekarang mode developer (Kredit). "+
		"Pakai `ptb api <path>` (mis. `ptb api /stocks/BBCA/orderflow`) atau tambahkan --as member"))
}

func reportDevBilling(b api.DevBilling) {
	msg := fmt.Sprintf("Kredit terpakai: %d", b.CreditsCharged)
	if b.BalanceAfter != nil {
		msg += fmt.Sprintf("  ·  saldo: %d", *b.BalanceAfter)
	}
	if b.Rule != "" {
		msg += "  ·  " + b.Rule
	}
	ui.Notef("%s", ui.Dim(msg))
}

func runDev(ctx context.Context, path string, q url.Values) error {
	c, _, err := devClient()
	if err != nil {
		return err
	}
	res, err := c.Get(ctx, path, q)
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
			return "", errors.New("tidak ada API key di stdin")
		}
		return strings.TrimSpace(line), nil
	}
	fmt.Fprint(os.Stderr, "API key PTB Developers (ptbk_live_…): ")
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
		return exitWith(api.ExitUsage, errors.New("bukan API key Developers: harus diawali ptbk_live_ (buat di developers.papertobillion.com → Console → API keys)"))
	}
	c := api.NewDev(cfg.Profile(flagProfile).DevAPI, key, flagTimeout)
	res, err := c.Get(cmd.Context(), "/account", nil)
	if err != nil {
		return err
	}
	where, err := auth.SaveDevKey(flagProfile, key)
	if err != nil {
		return err
	}
	cfg.SetMode(flagProfile, modeDeveloper)
	if err := cfg.Save(); err != nil {
		ui.Errf("%s", ui.Caution("config tidak tersimpan: "+err.Error()))
	}
	ui.Notef("%s", ui.OK("Mode developer aktif. Key disimpan di "+where+"."))
	var acc struct {
		Plan string `json:"plan"`
	}
	_ = json.Unmarshal(res.Data, &acc)
	if acc.Plan != "" {
		ui.Notef("Paket: %s  ·  tagihan: Kredit Developers", ui.Bold(acc.Plan))
	}
	return nil
}

var apiCmd = &cobra.Command{
	Use:   "api <path>",
	Short: "Panggil endpoint GET PTB Developers API (mode developer, Kredit)",
	Long: `Memanggil endpoint GET di katalog PTB API v1 dengan API key Developers (ptbk_live_).
Tagihan memakai Kredit Developers sesuai katalog; sesi yang sudah selesai juga ditagih.

Contoh:
  ptb api /stocks/BBCA/orderflow -Q tf=5m -Q date=2026-11-27
  ptb api /market/net-flow -Q sort=net_value -Q limit=20
  ptb api /account/balance`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]
		if strings.Contains(path, "..") || strings.HasPrefix(strings.TrimPrefix(path, "/v1"), "/stream") {
			return exitWith(api.ExitUsage, errors.New("path tidak valid (WebSocket /stream tidak lewat CLI)"))
		}
		q := url.Values{}
		for _, kv := range flagQuery {
			k, v, ok := strings.Cut(kv, "=")
			if !ok || k == "" {
				return exitWith(api.ExitUsage, fmt.Errorf("-Q harus key=value: %q", kv))
			}
			q.Add(k, v)
		}
		return runDev(cmd.Context(), path, q)
	},
}

var creditsCmd = &cobra.Command{
	Use:   "credits",
	Short: "Saldo Kredit Developers (mode developer, gratis)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runDev(cmd.Context(), "/account/balance", nil)
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagAs, "as", "", "paksa mode: member (token Play) atau developer (Kredit)")
	loginCmd.Flags().BoolVar(&flagAPIKey, "api-key", false, "login mode developer dengan API key ptbk_live_ (dibaca dari stdin atau prompt)")
	apiCmd.Flags().StringArrayVarP(&flagQuery, "query", "Q", nil, "parameter query key=value (boleh berulang)")
	rootCmd.AddCommand(apiCmd, creditsCmd)
}
