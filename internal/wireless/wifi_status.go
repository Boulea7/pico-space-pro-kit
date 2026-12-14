package wireless

import (
	"fmt"
	"io"
	"strconv"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func printWiFiStatus(w io.Writer, ws adb.WiFiStatus) {
	if ws.Standard != "" {
		cli.PrintKV(w, "Wi-Fi standard", ws.Standard)
	}
	switch ws.BandSource {
	case "active_mlo":
		cli.PrintKV(w, "Wi-Fi band", ws.Band+" (active MLO links)")
	case "reported_frequency":
		cli.PrintKV(w, "Wi-Fi band", fmt.Sprintf("%s (Android summary, %d MHz)", ws.Band, ws.ReportedFrequencyMHz))
	default:
		cli.PrintKV(w, "Wi-Fi band", "unknown (no active band identified)")
	}
	if len(ws.AffiliatedMLOLinks) > 0 {
		var rows [][]string
		for _, link := range ws.AffiliatedMLOLinks {
			rows = append(rows, []string{
				link.State, link.Band, positiveValue(link.Channel), positiveValue(link.FrequencyMHz),
				radioValue(link.RxPHYMbps), radioValue(link.TxPHYMbps), radioValue(link.RSSIDBm),
			})
		}
		cli.PrintTable(w, []string{"STATE", "BAND", "CHANNEL", "MHz", "RX PHY (Mbps)", "TX PHY (Mbps)", "RSSI (dBm)"}, rows)
		if ws.ReportedFrequencyMHz > 0 {
			cli.PrintKV(w, "Android summary", fmt.Sprintf("%d MHz", ws.ReportedFrequencyMHz))
		}
		return
	}
	cli.PrintKV(w, "RX / TX PHY (Mbps)", radioValue(ws.ReportedRxPHYMbps)+" / "+radioValue(ws.ReportedTxPHYMbps))
	if ws.ReportedTxPHYMbps == nil && ws.ReportedLinkMbps != nil {
		cli.PrintKV(w, "Reported link (Mbps)", radioValue(ws.ReportedLinkMbps))
	}
	if ws.RSSI != 0 {
		cli.PrintKV(w, "RSSI (dBm)", strconv.Itoa(ws.RSSI))
	}
}

func radioValue(value *int) string {
	if value == nil {
		return "n/a"
	}
	return strconv.Itoa(*value)
}

func positiveValue(value int) string {
	if value <= 0 {
		return "n/a"
	}
	return strconv.Itoa(value)
}
