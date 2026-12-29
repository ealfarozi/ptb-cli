package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ealfarozi/ptb-cli/internal/api"
	"github.com/ealfarozi/ptb-cli/internal/i18n"
	"github.com/ealfarozi/ptb-cli/internal/ui"
)

// Journal: same routes as the MCP tools ptb_journal_read / ptb_journal_write
// (server allows active Prime members; access code `sinyal`).

var journalCmd = &cobra.Command{
	Use:   "journal",
	Short: i18n.T("Jurnal trading PTB (member Prime aktif)"),
}

var jFrom, jTo, jAccounts, jStatus, jDim, jType, jWeek, jID, jDate, jData string
var jVoid bool

func jPath(resource string) (string, error) {
	need := func(v, what string) error {
		if v == "" {
			return i18n.Errorf("--%s wajib untuk %s", what, resource)
		}
		return nil
	}
	switch resource {
	case "accounts", "summary", "episodes", "analytics", "daily", "notes", "playbooks", "reviews":
		return "/journal/" + resource, nil
	case "events":
		return "/journal/events", nil
	case "event-audit":
		return "/journal/events/" + url.PathEscape(jID) + "/audit", need(jID, "id")
	case "episode-checks":
		return "/journal/episodes/" + url.PathEscape(jID) + "/checks", need(jID, "id")
	case "daily-day":
		return "/journal/daily/" + url.PathEscape(jDate), need(jDate, "date")
	case "reviews-weekly":
		return "/journal/reviews/weekly", nil
	case "formula-catalog":
		return "/journal/formula/catalog", nil
	case "scan-access":
		return "/journal/formula/scan-access", nil
	}
	return "", i18n.Errorf("resource tidak dikenal %q", resource)
}

var journalReadCmd = &cobra.Command{
	Use:   "read <RESOURCE>",
	Short: i18n.T("Baca Jurnal"),
	Long: i18n.T(`RESOURCE: accounts, events, event-audit (--id), summary, episodes, episode-checks (--id),
analytics, daily, daily-day (--date), notes, playbooks, reviews, reviews-weekly, formula-catalog, scan-access.`),
	Example: "  ptb journal read summary --from 2026-11-01 --to 2026-11-30\n  ptb journal read analytics --dim playbook",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkJournalIDs(); err != nil {
			return err
		}
		path, err := jPath(args[0])
		if err != nil {
			return exitWith(api.ExitUsage, err)
		}
		q := url.Values{}
		for k, v := range map[string]string{"from": jFrom, "to": jTo, "accounts": jAccounts, "status": jStatus, "dim": jDim, "type": jType, "week": jWeek} {
			if v != "" {
				q.Set(k, v)
			}
		}
		if jVoid {
			q.Set("void", "true")
		}
		data, err := memberCall(cmd.Context(), "GET", path, q, nil)
		if err != nil {
			return err
		}
		return renderData(data)
	},
}

// checkJournalIDs keeps --id and --date plain path segments.
func checkJournalIDs() error {
	if jID != "" {
		if err := validID("--id", jID); err != nil {
			return exitWith(api.ExitUsage, err)
		}
	}
	if jDate != "" {
		if err := validID("--date", jDate); err != nil {
			return exitWith(api.ExitUsage, err)
		}
	}
	return nil
}

type jWrite struct {
	method string
	path   func(id, date string) string
	needID bool
}

var journalWrites = map[string]jWrite{
	"create-account":   {"POST", func(_, _ string) string { return "/journal/accounts" }, false},
	"update-account":   {"PUT", func(id, _ string) string { return "/journal/accounts/" + id }, true},
	"delete-account":   {"DELETE", func(id, _ string) string { return "/journal/accounts/" + id }, true},
	"create-event":     {"POST", func(_, _ string) string { return "/journal/events" }, false},
	"update-event":     {"PUT", func(id, _ string) string { return "/journal/events/" + id }, true},
	"void-event":       {"POST", func(id, _ string) string { return "/journal/events/" + id + "/void" }, true},
	"save-daily":       {"PUT", func(_, d string) string { return "/journal/daily/" + d }, false},
	"create-note":      {"POST", func(_, _ string) string { return "/journal/notes" }, false},
	"update-note":      {"PUT", func(id, _ string) string { return "/journal/notes/" + id }, true},
	"delete-note":      {"DELETE", func(id, _ string) string { return "/journal/notes/" + id }, true},
	"create-playbook":  {"POST", func(_, _ string) string { return "/journal/playbooks" }, false},
	"update-playbook":  {"PUT", func(id, _ string) string { return "/journal/playbooks/" + id }, true},
	"delete-playbook":  {"DELETE", func(id, _ string) string { return "/journal/playbooks/" + id }, true},
	"save-review":      {"PUT", func(_, _ string) string { return "/journal/reviews" }, false},
	"validate-formula": {"POST", func(_, _ string) string { return "/journal/formula/validate" }, false},
	"eval-formula":     {"POST", func(_, _ string) string { return "/journal/formula/eval" }, false},
	"scan-playbook":    {"POST", func(id, _ string) string { return "/journal/playbooks/" + id + "/scan" }, true},
}

var journalWriteCmd = &cobra.Command{
	Use:   "write <ACTION>",
	Short: i18n.T("Ubah Jurnal (selalu minta konfirmasi; --yes untuk lewati)"),
	Long: i18n.T(`ACTION: create-account, update-account, delete-account, create-event, update-event, void-event,
save-daily (--date), create-note, update-note, delete-note, create-playbook, update-playbook,
delete-playbook, save-review, validate-formula, eval-formula, scan-playbook.
Isi perubahan lewat --data '<JSON>' (atau --data @file.json). Tidak mengirim order ke broker.`),
	Example: i18n.T(`  ptb journal write create-note --data '{"title":"Evaluasi","body":"…"}'`),
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		w, ok := journalWrites[args[0]]
		if !ok {
			return exitWith(api.ExitUsage, i18n.Errorf("action tidak dikenal %q; lihat `ptb journal write --help`", args[0]))
		}
		if w.needID && jID == "" {
			return exitWith(api.ExitUsage, i18n.Errorf("--id wajib untuk %s", args[0]))
		}
		if args[0] == "save-daily" && jDate == "" {
			return exitWith(api.ExitUsage, i18n.Errorf("--date wajib untuk save-daily"))
		}
		var body []byte
		if jData != "" {
			raw := jData
			if strings.HasPrefix(raw, "@") {
				b, err := os.ReadFile(raw[1:])
				if err != nil {
					return exitWith(api.ExitUsage, err)
				}
				raw = string(b)
			}
			var v interface{}
			if err := json.Unmarshal([]byte(raw), &v); err != nil {
				return exitWith(api.ExitUsage, i18n.Errorf("--data bukan JSON valid: %w", err))
			}
			body = []byte(raw)
		} else if w.method != "DELETE" {
			body = []byte("{}")
		}
		if err := checkJournalIDs(); err != nil {
			return err
		}
		path := w.path(url.PathEscape(jID), url.PathEscape(jDate))
		ui.Notef("%s %s %s", ui.Bold(w.method), path, ui.Dim(string(body)))
		if !flagYes {
			if !ui.IsTTY(os.Stdin) {
				return exitWith(api.ExitUsage, i18n.Errorf("perubahan Jurnal butuh konfirmasi: tambahkan --yes"))
			}
			fmt.Fprint(os.Stderr, i18n.T("Simpan perubahan ini?")+" [y/N] ")
			line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "ya" && a != "yes" {
				return exitWith(api.ExitCancelled, i18n.Errorf("dibatalkan, Jurnal tidak diubah"))
			}
		}
		data, err := memberCall(cmd.Context(), w.method, path, nil, body)
		if err != nil {
			return err
		}
		return renderData(data)
	},
}

func init() {
	f := journalReadCmd.Flags()
	f.StringVar(&jFrom, "from", "", i18n.T("awal rentang YYYY-MM-DD"))
	f.StringVar(&jTo, "to", "", i18n.T("akhir rentang YYYY-MM-DD"))
	f.StringVar(&jAccounts, "accounts", "", i18n.T("ID akun dipisah koma"))
	f.StringVar(&jStatus, "status", "", i18n.T("episodes: open / closed"))
	f.StringVar(&jDim, "dim", "", i18n.T("analytics: symbol, account, playbook, weekday, hour, holding, month, tag, mistake"))
	f.StringVar(&jType, "type", "", i18n.T("reviews: jenis review"))
	f.StringVar(&jWeek, "week", "", i18n.T("reviews-weekly: mis. 2026-W48"))
	f.StringVar(&jID, "id", "", i18n.T("ID event/episode"))
	f.StringVar(&jDate, "date", "", i18n.T("YYYY-MM-DD untuk daily-day"))
	f.BoolVar(&jVoid, "void", false, i18n.T("events: ikut tampilkan event yang dibatalkan"))
	wf := journalWriteCmd.Flags()
	wf.StringVar(&jID, "id", "", i18n.T("ID akun/event/catatan/playbook"))
	wf.StringVar(&jDate, "date", "", i18n.T("YYYY-MM-DD untuk save-daily"))
	wf.StringVar(&jData, "data", "", i18n.T("isi JSON, atau @file.json"))
	journalCmd.AddCommand(journalReadCmd, journalWriteCmd)
	rootCmd.AddCommand(journalCmd)
}
