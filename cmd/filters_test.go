package cmd

import (
	"strings"
	"testing"
)

// The API filters reach the server under the names it reads, and a filter that
// would be ignored is refused before anything is sent.
func TestAPIFilterFlags(t *testing.T) {
	var got []seenReq
	srv := mockServer(t, &got)
	defer srv.Close()
	for line, want := range map[string]string{
		"screener --from 2026-12-01 --to 2026-12-05":                                               "/broker-inventory/results?endDate=2026-12-05&startDate=2026-12-01&stocksOnly=true",
		"broker activity yp --days 5 --SIDE Sell --sort VALUE --order asc --limit 1000":            "/broker-activity?.*side=sell&sort=value",
		"broker net-position BBCA --days 5 --brokers YP --group Shark":                             "/broker-inventory/timeseries?brokers=YP&endDate",
		"broker inventory BBCA TLKM --days 5 --mode GROUP --top 3":                                 "/broker-inventory/chart?.*mode=group&symbols=BBCA%2CTLKM&to=.*&top=3",
		"corporate-action bbca --type BUYBACK --limit 1000":                                        "/corporate-action/symbol/BBCA?limit=1000&type=BUYBACK",
		"scripless --mode Events --min-lots 5 --min-pct-outstanding 1.5 --sort lot --event-type x": "/scripless/summary?event_type=x&min_lots=5&min_pct_outstanding=1.5&sort=lot&view=events",
		"scripless bbca --mode events --cursor abC":                                                "/scripless/ticker/BBCA/history?cursor=abC&view=events",
		"scripless --mode top --metric value --period 7d":                                          "/scripless/top?metric=value&period=7D",
		"index IHSG --interval 1M":                                                                 "/indices/IHSG?interval=1m",
		"picks history --result WIN":                                                               "/picks/history?result=win",
		"premarket --limit 1000":                                                                   "/premarket-auction?limit=1000",
		"heatmap BBCA --date 2026-12-01 --step 300 --from-time 09:00 --to-time 10:00:30":           "/live/heatmap/BBCA?date=2026-12-01&fromTime=09%3A00&step=300&toTime=10%3A00%3A30",
	} {
		got = nil
		if err := runCLI(t, srv.URL, strings.Fields(line)...); err != nil || len(got) != 1 {
			t.Errorf("%s: %v, %d requests", line, err, len(got))
			continue
		}
		have, at := got[0].Path+"?"+got[0].Query, 0
		for _, part := range strings.Split(want, ".*") {
			i := strings.Index(have[at:], part)
			if i < 0 {
				t.Errorf("%s: sent %s, want %s", line, have, want)
				break
			}
			at += i + len(part)
		}
	}
	for _, line := range []string{
		"corporate-action --type BUYBACK", "corporate-action BBCA --stage PLANNED --offset 5", "index --interval 1d", "index IHSG --interval 5m",
		"scripless --mode top --min-lots 5", "scripless BBCA --sort lot", "picks history --result lost", "broker activity YP --side both --limit 1001",
		"heatmap BBCA --step 60 --yes", "heatmap BBCA --date 2026-12-01 --step 60 --minutes 5", "heatmap BBCA --date 2026-12-01 --step 3601",
	} {
		got = nil
		if err := runCLI(t, srv.URL, strings.Fields(line)...); err == nil || len(got) != 0 {
			t.Errorf("%s must be refused before a request: %v, %d requests", line, err, len(got))
		}
	}
}
