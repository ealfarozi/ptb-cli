package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/auth"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
	"github.com/ealfarozi/ptb-cli/internal/version"
)

func openBrowser(u string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", u)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	return c.Start()
}

var flagNoBrowser bool

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: i18n.T("Masuk lewat halaman login PTB di browser"),
	Long: i18n.T(`Membuka halaman login PTB di browser. Login seperti biasa (Discord, Google, atau passkey),
lalu tekan Setujui. CLI menyimpan sesi di keychain sistem dan tampil di menu
Integrasi → Aplikasi terhubung, tempat kamu bisa mencabutnya kapan saja.

Untuk server/CI tanpa browser: buat API key di Integrasi → Keamanan lalu set PTB_API_KEY.

Mode developer (Kredit PTB Developers): ptb login --api-key, lalu tempel key ptbk_live_
(atau set PTB_API_KEY=ptbk_live_…). Login terakhir menjadi mode bawaan; --as member|developer memaksa mode.`),
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagAPIKey {
			return loginDeveloper(cmd)
		}
		ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Minute)
		defer cancel()
		prof := cfg.Profile(flagProfile)
		if ui.S.Banner {
			ui.PrintBanner(os.Stderr, version.Version, version.Channel)
			fmt.Fprintln(os.Stderr)
		}
		clientID := prof.ClientID
		if clientID == "" {
			id, err := auth.Register(ctx, prof.Issuer)
			if err != nil {
				return exitWith(api.ExitNetwork, err)
			}
			clientID = id
			cfg.SetClientID(flagProfile, id)
			if err := cfg.Save(); err != nil {
				ui.Errf("%s", ui.Caution(i18n.Tf("config tidak tersimpan: %s", err.Error())))
			}
		}
		sess, err := auth.Login(ctx, prof.Issuer, clientID, func(u string) {
			ui.Notef(i18n.T("Membuka halaman login aman di browser…"))
			if flagNoBrowser || openBrowser(u) != nil {
				ui.Errf(i18n.T("Buka URL ini di browser:\n\n  %s\n"), u)
			}
			ui.Notef("%s", ui.Dim(i18n.T("Menunggu persetujuan di papertobillion.com (Ctrl+C untuk batal)")))
		})
		if err != nil && prof.ClientID != "" && ctx.Err() == nil {
			// The stored client may be gone on the server: forget it so the
			// next `ptb login` registers a fresh one.
			cfg.SetClientID(flagProfile, "")
			_ = cfg.Save()
			err = errors.New(err.Error() + i18n.T(" (coba `ptb login` sekali lagi)"))
		}
		if err != nil {
			return exitWith(api.ExitAuth, err)
		}
		where, err := auth.Save(flagProfile, sess)
		if err != nil {
			return err
		}
		ui.Notef("%s", ui.OK(i18n.Tf("Berhasil masuk. Sesi disimpan di %s.", where)))
		cfg.SetMode(flagProfile, modeMember)
		_ = cfg.Save()
		c := api.New(prof.API, sess.AccessToken, flagTimeout)
		if res, err := c.Get(ctx, "/me/status", nil, api.Options{}); err == nil {
			rememberAccountLocale(res.Data)
			printStatusLine(res.Data)
		}
		return nil
	},
}

func printStatusLine(data json.RawMessage) {
	var s map[string]interface{}
	if json.Unmarshal(data, &s) != nil {
		return
	}
	name, _ := s["username"].(string)
	if name == "" {
		name, _ = s["name"].(string)
	}
	tier, _ := s["tier"].(string)
	ui.Notef(i18n.T("Akun: %s  ·  akses: %s"), ui.Bold(name), tier)
}

var flagAllDevices bool

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: i18n.T("Keluar: hapus sesi di komputer ini dan cabut di server"),
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		prof := cfg.Profile(flagProfile)
		s, err := auth.Load(flagProfile)
		if err != nil {
			ui.Notef(i18n.T("Tidak ada sesi tersimpan untuk profil %q."), flagProfile)
		} else {
			if s.RefreshToken != "" {
				issuer := s.Issuer
				if issuer == "" {
					issuer = prof.Issuer
				}
				if rerr := auth.Revoke(cmd.Context(), issuer, s.ClientID, s.RefreshToken); rerr != nil {
					ui.Errf("%s", ui.Caution(i18n.Tf("pencabutan di server gagal (%s); sesi lokal tetap dihapus. Cabut manual di Integrasi → Aplikasi terhubung.", rerr.Error())))
				}
			}
			auth.Delete(flagProfile)
			ui.Notef("%s", ui.OK(i18n.Tf("Keluar dari profil %s.", flagProfile)))
		}
		if auth.DeleteDevKey(flagProfile) {
			ui.Notef("%s", ui.OK(i18n.T("API key Developers dihapus dari komputer ini (cabut key-nya di Console bila perlu).")))
		}
		if flagAllDevices {
			ui.Notef(i18n.T("Untuk mencabut semua perangkat dan aplikasi, buka %s/ai-mcp?tab=apps"), "https://papertobillion.com")
		}
		if os.Getenv("PTB_API_KEY") != "" {
			ui.Notef("%s", ui.Caution(i18n.T("PTB_API_KEY masih di-set di environment; hapus atau cabut key-nya di Integrasi → Keamanan.")))
		}
		return nil
	},
}

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: i18n.T("Akun yang sedang dipakai dan sumber login"),
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if mode() == modeDeveloper {
			dc, src, err := devClient()
			if err != nil {
				return err
			}
			res, err := dc.Get(cmd.Context(), "/account", nil, "")
			if err != nil {
				return err
			}
			if format() == ui.Table {
				fmt.Printf("%s  %s\n", ui.Dim("mode   "), "developer (Kredit)")
				fmt.Printf("%s  %s\n", ui.Dim("login  "), string(src))
				fmt.Printf("%s  %s\n\n", ui.Dim(label7(i18n.T("profil"))), flagProfile)
			}
			return ui.Render(os.Stdout, res.Data, format())
		}
		c, src, err := client(cmd.Context())
		if err != nil {
			return err
		}
		if format() == ui.Table {
			fmt.Printf("%s  %s\n", ui.Dim("mode   "), "member (token Play)")
		}
		res, err := c.Get(cmd.Context(), "/me/status", nil, api.Options{})
		if err != nil {
			return err
		}
		rememberAccountLocale(res.Data)
		if format() == ui.Table {
			fmt.Printf("%s  %s\n", ui.Dim("login  "), string(src))
			fmt.Printf("%s  %s\n", ui.Dim(label7(i18n.T("profil"))), flagProfile)
			if s, err := auth.Load(flagProfile); err == nil && src == auth.SourceOAuth {
				fmt.Printf("%s  %s\n", ui.Dim(label7(i18n.T("berlaku"))), s.Expiry.Local().Format("2006-01-02 15:04"))
			}
			fmt.Println()
		}
		return ui.Render(os.Stdout, res.Data, format())
	},
}

// authCmd groups the same commands as aliases: `ptb login`/`ptb logout`/
// `ptb whoami` are primary; `ptb auth login|logout|status` do the same.
var authCmd = &cobra.Command{Use: "auth", Short: i18n.T("Login, logout, dan status sesi (alias dari ptb login, ptb logout, ptb whoami)")}

func init() {
	loginCmd.Flags().BoolVar(&flagNoBrowser, "no-browser", false, i18n.T("jangan buka browser otomatis; tampilkan URL saja"))
	logoutCmd.Flags().BoolVar(&flagAllDevices, "all-devices", false, i18n.T("tampilkan cara mencabut semua perangkat"))
	// Copies share the flag sets (already created above), so flags added
	// later (e.g. login --api-key in dev.go) appear on both.
	authLogin, authLogout, authStatus := *loginCmd, *logoutCmd, *whoamiCmd
	authStatus.Use = "status"
	authCmd.AddCommand(&authLogin, &authLogout, &authStatus)
	rootCmd.AddCommand(loginCmd, logoutCmd, whoamiCmd, authCmd)
}

// home is `ptb` without arguments on a terminal.
func home(cmd *cobra.Command) error {
	if ui.S.Banner {
		ui.PrintBanner(os.Stdout, version.Version, version.Channel)
		fmt.Println()
	}
	if _, err := auth.Load(flagProfile); err != nil && os.Getenv("PTB_API_KEY") == "" {
		fmt.Println("Belum login.  " + ui.Bold("ptb login") + ui.Dim(i18n.T("  — masuk lewat browser")))
	} else {
		fmt.Println(ui.Good("✓") + " " + i18n.Tf("Sudah login (profil %s)", flagProfile))
	}
	fmt.Println()
	rows := [][2]string{
		{"ptb account status", i18n.T("membership dan akses")},
		{"ptb tokens balance", i18n.T("saldo token")},
		{"ptb tools list", i18n.T("semua tool dan tarifnya")},
		{"ptb broker summary BBCA", i18n.T("broker summary (gratis, Prime)")},
		{"ptb orderflow BBCA", i18n.T("Order Flow (token untuk sesi hari ini)")},
		{"ptb help", i18n.T("semua perintah")},
	}
	for _, r := range rows {
		fmt.Printf("  %-26s %s\n", ui.Info(r[0]), ui.Dim(r[1]))
	}
	return nil
}

// label7 pads a whoami label to the width of the fixed "mode   " labels.
func label7(s string) string {
	if n := utf8.RuneCountInString(s); n < 7 {
		return s + strings.Repeat(" ", 7-n)
	}
	return s
}
