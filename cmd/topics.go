package cmd

import (
	"github.com/spf13/cobra"

	"github.com/ealfarozi/ptb-cli/internal/i18n"
)

// Help topics: commands without Run show up under "Additional help topics"
// and are read with `ptb help <topic>`.

var exitCodesTopic = &cobra.Command{
	Use:   "exit-codes",
	Short: i18n.T("Arti kode keluar (exit code) ptb untuk skrip"),
	Long: i18n.T(`Kode keluar ptb stabil dan aman dipakai di skrip:

  0   berhasil
  1   galat lain
  2   pemakaian salah: argumen/flag tidak valid (INVALID_ARGUMENT)
  3   belum login atau sesi kedaluwarsa (AUTH_REQUIRED)
  4   akun tidak punya akses ke fitur ini (NO_ACCESS, MEMBERSHIP_INACTIVE, ADMIN_ONLY)
  5   token/kredit tidak cukup, melebihi --max-tokens, atau perintah berbayar butuh --yes
  6   pasar tutup, batas riwayat, atau tidak ada data (MARKET_CLOSED, HISTORY_LIMIT, NO_DATA)
  7   dibatasi laju atau permintaan yang sama masih berjalan (RATE_LIMITED); coba lagi nanti
  8   jaringan atau server PTB bermasalah (NETWORK); aman diulang
  9   dicadangkan (tidak dipakai)
  10  dibatalkan (Ctrl+C atau menjawab "tidak" di konfirmasi)

Lihat juga: ptb help output`),
}

var outputTopic = &cobra.Command{
	Use:   "output",
	Short: i18n.T("Kontrak output mesin: -o json/ndjson dan format galat"),
	Long: i18n.T(`Output untuk skrip dan agen AI:

  -o json     isi "data" dari jawaban server apa adanya (hanya diindentasi), ke stdout.
  -o ndjson   satu objek JSON per baris: baris dari larik terbesar di "data"
              (atau "data" itu sendiri bila bukan larik), ke stdout.
  -o csv      baris yang sama dengan ndjson, sebagai CSV.
  -o table    tampilan manusia (bawaan); bentuknya boleh berubah, jangan di-parse.

Galat dengan -o json/ndjson ditulis ke stderr sebagai satu baris:

  {"error":{"code":"NO_ACCESS","message":"..."}}

"code" adalah kontrak yang stabil (dari server, atau dari CLI untuk galat lokal:
INVALID_ARGUMENT, AUTH_REQUIRED, TOKENS_REQUIRED, CANCELLED, NETWORK, ERROR).
"message" teks untuk manusia (Bahasa Indonesia) dan bisa berubah; jangan dicocokkan.
Pesan informasi (perkiraan biaya, token terpotong) selalu ke stderr; --quiet mematikannya.

Tanggal: --date = satu sesi, --from/--to = rentang, --days N = N hari kalender
terakhir s.d. hari ini WIB (mengisi --from/--to). Daftar saham boleh BBCA,TLKM
atau BBCA TLKM. Lihat juga: ptb help exit-codes`),
}

func init() {
	rootCmd.AddCommand(exitCodesTopic, outputTopic)
}
