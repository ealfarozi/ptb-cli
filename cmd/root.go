// Package cmd defines the ptb commands.
package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/auth"
	"github.com/ealfarozi/ptb-cli/internal/config"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
	"github.com/ealfarozi/ptb-cli/internal/version"
)

// Global flags.
var (
	flagProfile      string
	flagOutput       string
	flagNoColor      bool
	flagPlain        bool
	flagNoAnimations bool
	flagNoBanner     bool
	flagTimeout      time.Duration
	flagMaxTokens    int64
	flagYes          bool
	flagQuiet        bool
	flagVerbose      bool
	flagLang         string
)

// exitError carries an exit code to main.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string { return e.err.Error() }
func (e *exitError) Unwrap() error { return e.err }

func exitWith(code int, err error) error { return &exitError{code: code, err: err} }

var cfg *config.File

var rootCmd = &cobra.Command{
	Use:   "ptb",
	Short: i18n.T("PaperToBillion CLI — data PTB dari terminal, skrip, dan agen AI"),
	Long: i18n.T(`PTB CLI membaca data PTB (broker flow, foreign flow Foreign Investor, picks, Order Flow, Heatmap, dan lainnya)
langsung dari terminal. Membership, saldo token, dan tarifnya sama dengan web dan menu Integrasi.

Mulai:  ptb login   lalu   ptb account status`),
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return setup(cmd)
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		if !ui.IsTTY(os.Stdout) {
			return cmd.Help()
		}
		return home(cmd)
	},
}

func setup(cmd *cobra.Command) error {
	var err error
	cfg, err = config.Load()
	if err != nil {
		ui.Errf("%s", ui.Caution(i18n.Tf("config tidak terbaca, memakai bawaan: %s", err.Error())))
	}
	if flagOutput == "" {
		flagOutput = cfg.Output
	}
	if flagOutput == "" {
		flagOutput = "table"
	}
	if flagLang != "" && i18n.Normalize(flagLang) == "" {
		return exitWith(api.ExitUsage, i18n.Errorf("--lang tidak dikenal %q: pilih %s", flagLang, strings.Join(i18n.Supported, ", ")))
	}
	flagOutput = strings.ToLower(strings.TrimSpace(flagOutput))
	if _, err := ui.ParseFormat(flagOutput); err != nil {
		return exitWith(api.ExitUsage, err)
	}
	tty := ui.IsTTY(os.Stdout)
	structured := flagOutput != "table"
	color := tty && !flagNoColor && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && !structured
	if cfg.UI.Color != nil && !*cfg.UI.Color {
		color = false
	}
	anim := tty && color && !flagNoAnimations && !flagPlain && os.Getenv("CI") == ""
	if cfg.UI.Animations != nil && !*cfg.UI.Animations {
		anim = false
	}
	banner := tty && !flagNoBanner && !structured
	if cfg.UI.Banner != nil && !*cfg.UI.Banner {
		banner = false
	}
	ui.S = ui.Settings{Color: color, Animations: anim, Banner: banner, Plain: flagPlain, Light: cfg.UI.Theme == "light", Quiet: flagQuiet}
	startUpdateNotice(cmd)
	return nil
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return execute(ctx, os.Args[1:], os.Stderr)
}

// execute runs rootCmd with args and reports the error on w: the json
// envelope with -o json/ndjson, else a human line.
func execute(ctx context.Context, args []string, w io.Writer) int {
	rootCmd.SetArgs(args)
	err := rootCmd.ExecuteContext(ctx)
	if err == nil {
		printUpdateNotice(w)
		return 0
	}
	pendingNotice = nil
	if flagOutput == "" {
		// Parsing stopped before -o was read (unknown command/flag).
		flagOutput = outputFromArgs(args)
	}
	code := exitCodeOf(ctx, err)
	reportError(w, err, code)
	return code
}

func exitCodeOf(ctx context.Context, err error) int {
	var ee *exitError
	switch {
	case errors.As(err, &ee):
		return ee.code
	case errors.Is(err, auth.ErrNotLoggedIn):
		return api.ExitAuth
	case api.ExitCode(err) != api.ExitGeneric:
		return api.ExitCode(err)
	case ctx.Err() != nil:
		return api.ExitCancelled
	case isCobraUsage(err):
		return api.ExitUsage
	}
	return api.ExitGeneric
}

// outputFromArgs finds -o/--output in raw args.
func outputFromArgs(args []string) string {
	for i, a := range args {
		switch {
		case (a == "-o" || a == "--output") && i+1 < len(args):
			return args[i+1]
		case strings.HasPrefix(a, "--output="):
			return strings.TrimPrefix(a, "--output=")
		case strings.HasPrefix(a, "-o") && len(a) > 2:
			return strings.TrimPrefix(strings.TrimPrefix(a, "-o"), "=")
		}
	}
	return ""
}

// isCobraUsage recognises cobra's own (English) usage errors.
func isCobraUsage(err error) bool {
	m := err.Error()
	for _, p := range []string{"unknown command", "unknown flag", "unknown shorthand flag", "flag needs an argument", "invalid argument", "accepts ", "requires at least", "requires at most", "required flag"} {
		if strings.HasPrefix(m, p) {
			return true
		}
	}
	return false
}

// errorCodes is the stable `code` for errors that did not come from the
// server (which sends its own code, passed through unchanged).
var errorCodes = map[int]string{
	api.ExitGeneric:     "ERROR",
	api.ExitUsage:       "INVALID_ARGUMENT",
	api.ExitAuth:        "AUTH_REQUIRED",
	api.ExitEntitlement: "NO_ACCESS",
	api.ExitTokens:      "TOKENS_REQUIRED",
	api.ExitMarket:      "NO_DATA",
	api.ExitRateLimit:   "RATE_LIMITED",
	api.ExitNetwork:     "NETWORK",
	api.ExitCancelled:   "CANCELLED",
}

// reportError writes the error. With -o json/ndjson it is one line
// {"error":{"code":"…","message":"…"}}: code is the stable contract, message
// is human text (in the chosen language, see --lang) and may change.
func reportError(w io.Writer, err error, exit int) {
	if flagOutput == "json" || flagOutput == "ndjson" {
		e := struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}{Code: errorCodes[exit], Message: err.Error()}
		var ae *api.Error
		if errors.As(err, &ae) {
			if ae.Code != "" {
				e.Code = ae.Code
			}
			e.Message = ae.Message
		}
		if e.Code == "" {
			e.Code = "ERROR"
		}
		b, _ := json.Marshal(map[string]any{"error": e})
		_, _ = fmt.Fprintln(w, string(b))
		return
	}
	_, _ = fmt.Fprintln(w, ui.Fail(err.Error()))
}

func init() {
	// command and flag names in any case: ptb Broker Summary BBCA --FROM ...
	cobra.EnableCaseInsensitive = true
	rootCmd.SetGlobalNormalizationFunc(func(_ *pflag.FlagSet, name string) pflag.NormalizedName {
		return pflag.NormalizedName(strings.ToLower(name))
	})
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&flagProfile, "profile", envOr("PTB_PROFILE", "default"), i18n.T("profil akun"))
	pf.StringVarP(&flagOutput, "output", "o", "", i18n.T("format output: table, json, csv, ndjson"))
	pf.BoolVar(&flagNoColor, "no-color", false, i18n.T("tanpa warna"))
	pf.BoolVar(&flagPlain, "plain", false, i18n.T("teks polos tanpa glyph khusus dan animasi"))
	pf.BoolVar(&flagNoAnimations, "no-animations", false, i18n.T("tanpa animasi"))
	pf.BoolVar(&flagNoBanner, "no-banner", false, i18n.T("tanpa banner PTB"))
	pf.DurationVar(&flagTimeout, "timeout", 60*time.Second, i18n.T("batas waktu per permintaan"))
	pf.Int64Var(&flagMaxTokens, "max-tokens", 0, i18n.T("batas token per perintah, ditegakkan server (0 = tanpa batas)"))
	pf.BoolVarP(&flagYes, "yes", "y", false, i18n.T("langsung lanjutkan perintah berbayar tanpa konfirmasi"))
	pf.BoolVarP(&flagQuiet, "quiet", "q", false, i18n.T("tanpa pesan informasi di stderr"))
	pf.BoolVar(&flagVerbose, "verbose", false, i18n.T("tampilkan detail permintaan di stderr"))
	pf.StringVar(&flagLang, "lang", "", i18n.T("bahasa pesan: id, en, zh-hk, zh-cn, ko, ja (juga PTB_LANG atau ptb config set lang)"))
	rootCmd.Version = version.Version
	rootCmd.SetVersionTemplate(version.String() + "\n")
	rootCmd.SetHelpCommandGroupID("")
	rootCmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error { return exitWith(api.ExitUsage, err) })
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// client returns an authenticated API client for the current profile.
func client(ctx context.Context) (*api.Client, auth.Source, error) {
	if mode() == modeDeveloper {
		return nil, "", errDeveloperMode()
	}
	prof := cfg.Profile(flagProfile)
	bearer, src, err := auth.Bearer(ctx, flagProfile, prof)
	if err != nil {
		return nil, "", exitWith(api.ExitAuth, err)
	}
	if flagVerbose {
		ui.Errf("%s", ui.Dim(fmt.Sprintf("api=%s auth=%s profile=%s", prof.API, src, flagProfile)))
	}
	return api.New(prof.API, bearer, flagTimeout), src, nil
}

func format() ui.Format {
	f, _ := ui.ParseFormat(flagOutput)
	return f
}

// rememberAccountLocale keeps the locale saved on the PTB account (field
// "locale" of the account status) in the config, so later runs use it when
// --lang, PTB_LANG and config lang are not set. It never changes this run.
func rememberAccountLocale(data json.RawMessage) {
	var v struct {
		Locale string `json:"locale"`
	}
	if json.Unmarshal(data, &v) != nil || cfg == nil {
		return
	}
	code := i18n.Normalize(v.Locale)
	if code == "" || code == cfg.AccountLocale {
		return
	}
	cfg.AccountLocale = code
	_ = cfg.Save()
}
