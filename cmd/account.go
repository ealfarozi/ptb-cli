package cmd

import (
	"encoding/json"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

func simple(use, short, path string) *cobra.Command {
	return &cobra.Command{
		Use: use, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := client(cmd.Context())
			if err != nil {
				return err
			}
			res, err := c.Get(cmd.Context(), path, nil, api.Options{})
			if err != nil {
				return err
			}
			if path == "/me/status" {
				rememberAccountLocale(res.Data)
			}
			return ui.Render(os.Stdout, res.Data, format())
		},
	}
}

var (
	accountCmd = &cobra.Command{Use: "account", Short: i18n.T("Akun dan membership")}
	tokensCmd  = &cobra.Command{Use: "tokens", Short: i18n.T("Saldo token")}
	billingCmd = &cobra.Command{Use: "billing", Short: i18n.T("Riwayat pemakaian dan perkiraan biaya")}
	toolsCmd   = &cobra.Command{Use: "tools", Short: i18n.T("Daftar tool PTB, akses, dan tarif")}
)

var histDays, histLimit int

var billingHistoryCmd = &cobra.Command{
	Use: "history", Short: i18n.T("Riwayat pemakaian token (sama dengan Integrasi → Pemakaian token)"), Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		c, _, err := client(cmd.Context())
		if err != nil {
			return err
		}
		q := url.Values{}
		if histDays > 0 {
			q.Set("days", strconv.Itoa(histDays))
		}
		if histLimit > 0 {
			q.Set("limit", strconv.Itoa(histLimit))
		}
		res, err := c.Get(cmd.Context(), "/me/usage", q, api.Options{})
		if err != nil {
			return err
		}
		return ui.Render(os.Stdout, res.Data, format())
	},
}

var estDate string

var billingEstimateCmd = &cobra.Command{
	Use:   "estimate <TOOL> <SYMBOL>",
	Short: i18n.T("Perkiraan biaya tool berbayar tanpa memotong token"),
	Long: i18n.T(`Menampilkan perkiraan biaya dari server tanpa memotong token.
TOOL: orderflow, big-trades, book-events, auction-hub, volume-profile, done-trades, heatmap.`),
	Example: "  ptb billing estimate orderflow BBCA",
	Args:    cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, _, err := client(cmd.Context())
		if err != nil {
			return err
		}
		q := url.Values{"tool": {strings.ToLower(args[0])}, "symbol": {upper(args[1])}}
		if estDate != "" {
			q.Set("date", estDate)
		}
		res, err := c.Get(cmd.Context(), "/quote", q, api.Options{})
		if err != nil {
			return err
		}
		return ui.Render(os.Stdout, res.Data, format())
	},
}

type catalogTool struct {
	Name    string `json:"name"`
	Group   string `json:"group"`
	Title   string `json:"title"`
	Access  string `json:"access"`
	Price   string `json:"price"`
	Detail  string `json:"detail"`
	Params  string `json:"params"`
	History string `json:"history"`
	Example string `json:"example"`
	Command string `json:"command,omitempty"`
}

var accessLabel = map[string]string{"sinyal": i18n.T("Prime aktif"), "token": i18n.T("Punya token"), "account": "Prime/Lite", "member": i18n.T("Prime/Lite (gratis)")}

func commandFor(tool string) string {
	for _, s := range specs {
		if s.Tool == tool {
			use := strings.Fields(s.Use)[0]
			if s.Parent != "" {
				use = s.Parent + " " + use
			}
			return "ptb " + use
		}
	}
	switch tool {
	case "ptb_get_account_status":
		return "ptb account status"
	case "ptb_get_wallet_balance":
		return "ptb tokens balance"
	case "ptb_get_usage_history":
		return "ptb billing history"
	case "ptb_get_guide":
		return "ptb guide"
	case "ptb_alert_list":
		return "ptb alert list"
	case "ptb_alert_create":
		return "ptb alert create"
	case "ptb_alert_update":
		return "ptb alert update"
	case "ptb_alert_delete":
		return "ptb alert delete"
	case "ptb_get_notifications":
		return "ptb notifications list"
	case "ptb_mark_notifications_read":
		return "ptb notifications read"
	case "ptb_journal_read":
		return "ptb journal read"
	case "ptb_journal_write":
		return "ptb journal write"
	case "ptb_thesis_list":
		return "ptb journal thesis list"
	case "ptb_thesis_save":
		return "ptb journal thesis save"
	case "ptb_thesis_close":
		return "ptb journal thesis close"
	case "ptb_profile_get":
		return "ptb journal profile get"
	case "ptb_profile_save":
		return "ptb journal profile save"
	case "ptb_watchlist_update":
		return "ptb watchlist add|remove"
	case "ptb_episode_get":
		return "ptb episode get"
	case "ptb_episode_reveal":
		return "ptb episode reveal"
	}
	return ""
}

func loadCatalog(cmd *cobra.Command) ([]catalogTool, error) {
	c, _, err := client(cmd.Context())
	if err != nil {
		return nil, err
	}
	res, err := c.Get(cmd.Context(), "/tools", nil, api.Options{})
	if err != nil {
		return nil, err
	}
	var out struct {
		Tools []catalogTool `json:"tools"`
	}
	if err := json.Unmarshal(res.Data, &out); err != nil {
		return nil, err
	}
	for i := range out.Tools {
		out.Tools[i].Command = commandFor(out.Tools[i].Name)
	}
	return out.Tools, nil
}

var toolsListCmd = &cobra.Command{
	Use: "list", Short: i18n.T("Semua tool dengan akses dan tarifnya (Prime/Lite)"), Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		tools, err := loadCatalog(cmd)
		if err != nil {
			return err
		}
		if format() != ui.Table {
			b, _ := json.Marshal(tools)
			return ui.Render(os.Stdout, b, format())
		}
		rows := make([]map[string]string, 0, len(tools))
		for _, t := range tools {
			rows = append(rows, map[string]string{"1 " + i18n.T("perintah"): t.Command, "2 " + i18n.T("judul"): t.Title, "3 " + i18n.T("akses"): accessLabel[t.Access], "4 " + i18n.T("tarif"): t.Price})
		}
		b, _ := json.Marshal(rows)
		return ui.Render(os.Stdout, b, ui.Table)
	},
}

var toolsDescribeCmd = &cobra.Command{
	Use: "describe <TOOL|PERINTAH>", Short: i18n.T("Detail satu tool: isi, parameter, tarif, contoh"), Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		want := strings.Join(args, " ")
		tools, err := loadCatalog(cmd)
		if err != nil {
			return err
		}
		for _, t := range tools {
			if t.Name == want || t.Command == want || t.Command == "ptb "+want {
				b, _ := json.Marshal(t)
				return ui.Render(os.Stdout, b, format())
			}
		}
		return exitWith(api.ExitUsage, i18n.Errorf("tool %q tidak ada; lihat `ptb tools list`", want))
	},
}

func init() {
	accountCmd.AddCommand(simple("status", i18n.T("Status akun, membership, dan akses tool"), "/me/status"))
	tokensCmd.AddCommand(simple("balance", i18n.T("Saldo token, token yang akan kedaluwarsa, dan link top up"), "/me/wallet"))
	billingHistoryCmd.Flags().IntVar(&histDays, "days", 0, i18n.T("rentang hari ke belakang (1–90, default 7)"))
	billingHistoryCmd.Flags().IntVar(&histLimit, "limit", 0, i18n.T("jumlah baris (1–100, default 30)"))
	billingEstimateCmd.Flags().StringVar(&estDate, "date", "", i18n.T("tanggal YYYY-MM-DD (kosong = hari ini)"))
	billingCmd.AddCommand(billingHistoryCmd, billingEstimateCmd)
	toolsCmd.AddCommand(toolsListCmd, toolsDescribeCmd)
	rootCmd.AddCommand(accountCmd, tokensCmd, billingCmd, toolsCmd)
}
