package adb

import (
	"context"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// WiFiStatus keeps the top-level Android telemetry separate from the affiliated links.
type WiFiStatus struct {
	Connected            bool      `json:"connected"`
	IPv4                 string    `json:"ipv4,omitempty"`
	Standard             string    `json:"standard,omitempty"`
	Band                 string    `json:"band"`
	BandSource           string    `json:"band_source"`
	FrequencyMHz         int       `json:"frequency_mhz,omitempty"`
	LinkSpeedMbps        int       `json:"link_speed_mbps,omitempty"`
	RSSI                 int       `json:"rssi,omitempty"`
	ReportedFrequencyMHz int       `json:"reported_frequency_mhz,omitempty"`
	ReportedLinkMbps     *int      `json:"reported_link_speed_mbps,omitempty"`
	ReportedRxPHYMbps    *int      `json:"reported_rx_phy_mbps,omitempty"`
	ReportedTxPHYMbps    *int      `json:"reported_tx_phy_mbps,omitempty"`
	AffiliatedMLOLinks   []MLOLink `json:"affiliated_mlo_links,omitempty"`
}

// MLOLink contains only radio measurements. Android reports -1 for an unknown PHY rate.
type MLOLink struct {
	State        string `json:"state"`
	Band         string `json:"band"`
	Channel      int    `json:"channel,omitempty"`
	FrequencyMHz int    `json:"frequency_mhz,omitempty"`
	RxPHYMbps    *int   `json:"rx_phy_mbps"`
	TxPHYMbps    *int   `json:"tx_phy_mbps"`
	RSSIDBm      *int   `json:"rssi_dbm,omitempty"`
}

var (
	quotedSSID    = regexp.MustCompile(`"(?:\\.|[^"\\\n])*"`)
	disconnected  = regexp.MustCompile(`(?im)^\s*wifi is (?:disabled|not connected|disconnected)\s*$`)
	standardField = regexp.MustCompile(`(?i)\bwi-?fi standard:\s*(11[a-z]{1,2}|legacy)\b`)
	mloBlock      = regexp.MustCompile(`(?i)\bMloLink\s*\{([^{}]*)\}`)
	stateField    = regexp.MustCompile(`(?i)\bstate\s*[:=]\s*(?:MLO_LINK_STATE_)?(ACTIVE|IDLE|UNASSOCIATED|INVALID)\b`)
	bandField     = regexp.MustCompile(`(?i)\b(2\.4|5|6)\s*GHz\b`)
	channelField  = regexp.MustCompile(`(?i)\bchannel\s*[:=]\s*(\d+)\b`)
	freqField     = regexp.MustCompile(`(?i)\bfrequency\s*[:=]\s*(\d+)\s*(?:MHz\b|[,}]|$)`)
	rssiField     = regexp.MustCompile(`(?i)\bRSSI\s*[:=]\s*(-?\d+)\b`)
	speedField    = regexp.MustCompile(`(?i)\b(Max Supported\s+)?(?:(Rx|Tx)\s+)?Link speed\s*[:=]\s*(-?\d+)\s*Mbps\b`)
)

// WiFiStatus reads the primary connection. Some builds expose MLO only in the current
// mWifiInfo record. Skip historical snapshots and ambiguous concurrent connections.
func (c *Client) WiFiStatus(ctx context.Context) (WiFiStatus, error) {
	ip, err := c.Shell(ctx, `ip -4 -o addr show wlan0 2>/dev/null | awk '{split($4,a,"/"); print a[1]; exit}'`)
	if err != nil {
		return WiFiStatus{}, wifiReadError(err)
	}
	out, err := c.Shell(ctx, `cmd wifi status 2>/dev/null || true`)
	if err != nil {
		return WiFiStatus{}, wifiReadError(err)
	}
	out = primaryWiFiStatus(out)
	ws := ParseWiFiStatus(ip, out)
	if disconnected.MatchString(out) || len(ws.AffiliatedMLOLinks) > 0 || (ws.ReportedFrequencyMHz > 0 && ws.Standard != "11be") {
		return ws, nil
	}

	current, err := c.Shell(ctx, `dumpsys wifi 2>/dev/null | awk '/^[[:space:]]*mWifiInfo[[:space:]:=]+SSID:/ && /Supplicant state: COMPLETED/ {info=$0; n++} END {if (n==1) print info}'`)
	if err != nil {
		return ws, wifiReadError(err)
	}
	later := ParseWiFiStatus(ip, current)
	if len(later.AffiliatedMLOLinks) > 0 || (ws.ReportedFrequencyMHz == 0 && later.ReportedFrequencyMHz > 0) {
		return later, nil
	}
	return ws, nil
}

func primaryWiFiStatus(out string) string {
	// A root ADB session lists every client interface. NetworkCapabilities also
	// repeats its WifiInfo, which would otherwise duplicate the affiliated links.
	sections := strings.Split(out, "==== ClientModeManager instance:")
	if len(sections) == 1 {
		return out
	}
	for _, section := range sections[1:] {
		header, body, _ := strings.Cut(section, "\n")
		if len(sections) == 2 || strings.Contains(header, "ROLE_CLIENT_PRIMARY") {
			body, _, _ = strings.Cut(body, "\nNetworkCapabilities:")
			return body
		}
	}
	return ""
}

func wifiReadError(err error) error {
	// A failed shell read can include a partial WifiInfo record in its error text.
	safe := *cli.AsCLIError(err)
	safe.Detail.Message = "Could not read the headset Wi-Fi status over ADB."
	return &safe
}

// ParseWiFiStatus accepts one current Android connection record. Never retain the raw
// record: it contains network identifiers and the AP and station MAC for each link.
func ParseWiFiStatus(ipv4, statusOut string) WiFiStatus {
	ws := WiFiStatus{IPv4: strings.TrimSpace(ipv4), Band: "unknown", BandSource: "unavailable"}
	text := quotedSSID.ReplaceAllString(statusOut, `""`)
	if disconnected.MatchString(text) {
		return ws
	}
	ws.Connected = ws.IPv4 != "" || strings.Contains(strings.ToLower(text), "wifi is connected to ") ||
		strings.Contains(text, "Supplicant state: COMPLETED")

	// The top-level frequency and speeds can be stale even when Android prints them
	// next to the current affiliated links. Parse each scope independently.
	main := mloBlock.ReplaceAllString(text, "")
	if match := standardField.FindStringSubmatch(main); match != nil {
		ws.Standard = strings.ToLower(match[1])
	}
	ws.ReportedFrequencyMHz = radioFrequency(main)
	speed, rx, tx := phyRates(main)
	ws.ReportedLinkMbps, ws.ReportedRxPHYMbps, ws.ReportedTxPHYMbps = speed, rx, tx
	for _, match := range mloBlock.FindAllStringSubmatch(text, -1) {
		ws.AffiliatedMLOLinks = append(ws.AffiliatedMLOLinks, parseMLOLink(match[1]))
	}
	if len(ws.AffiliatedMLOLinks) > 0 {
		ws.useActiveMLO()
		return ws
	}

	ws.FrequencyMHz = ws.ReportedFrequencyMHz
	ws.Band = ParseWiFiBand(ws.FrequencyMHz)
	if ws.Band != "unknown" {
		ws.BandSource = "reported_frequency"
	}
	if speed != nil {
		ws.LinkSpeedMbps = *speed
	} else if tx != nil {
		ws.LinkSpeedMbps = *tx
	}
	if rssi := signalDBm(main); rssi != nil {
		ws.RSSI = *rssi
	}
	return ws
}

func parseMLOLink(record string) MLOLink {
	link := MLOLink{State: "UNKNOWN", Band: "unknown", RSSIDBm: signalDBm(record)}
	if match := stateField.FindStringSubmatch(record); match != nil {
		link.State = strings.ToUpper(match[1])
	}
	if channel := intField(channelField, record); channel != nil {
		link.Channel = *channel
	}
	link.FrequencyMHz = radioFrequency(record)
	if match := bandField.FindStringSubmatch(record); match != nil {
		fromChannel := channelFrequency(match[1]+"GHz", link.Channel)
		switch {
		case link.FrequencyMHz == 0:
			link.FrequencyMHz = fromChannel
		case fromChannel != 0 && fromChannel != link.FrequencyMHz:
			// Conflicting per-link fields do not establish a band.
			link.FrequencyMHz = 0
		}
	}
	link.Band = ParseWiFiBand(link.FrequencyMHz)
	_, link.RxPHYMbps, link.TxPHYMbps = phyRates(record)
	return link
}

func (l MLOLink) displayOrder() int {
	if l.State != "ACTIVE" {
		return 2
	}
	if (l.RxPHYMbps != nil && *l.RxPHYMbps > 0) || (l.TxPHYMbps != nil && *l.TxPHYMbps > 0) {
		return 0
	}
	return 1
}

func (ws *WiFiStatus) useActiveMLO() {
	links := ws.AffiliatedMLOLinks
	sort.SliceStable(links, func(i, j int) bool { return links[i].displayOrder() < links[j].displayOrder() })
	if links[0].State != "ACTIVE" {
		return
	}
	ws.BandSource = "active_mlo"
	bands := make(map[string]bool)
	for _, link := range links {
		if link.State == "ACTIVE" {
			bands[link.Band] = true
		}
	}
	switch {
	case bands["unknown"]:
		ws.Band = "unknown"
	case len(bands) > 1:
		ws.Band = "mixed"
	default:
		ws.Band = links[0].Band
	}

	// Existing callers accept one frequency and speed. Populate them only for a
	// single active link or the only active link reporting a positive PHY rate.
	// All links (including genuine zeroes) remain available individually.
	if ws.Band == "unknown" || ws.Band == "mixed" || (len(links) > 1 && links[0].displayOrder() == links[1].displayOrder()) {
		return
	}
	link := links[0]
	ws.FrequencyMHz = link.FrequencyMHz
	if link.TxPHYMbps != nil {
		ws.LinkSpeedMbps = *link.TxPHYMbps
	}
	if link.RSSIDBm != nil {
		ws.RSSI = *link.RSSIDBm
	}
}

func intField(field *regexp.Regexp, text string) *int {
	match := field.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	n, err := strconv.Atoi(match[1])
	if err != nil {
		return nil
	}
	return &n
}

func signalDBm(text string) *int {
	n := intField(rssiField, text)
	if n == nil || *n <= -127 || *n > 0 {
		return nil
	}
	return n
}

func phyRates(text string) (speed, rx, tx *int) {
	for _, match := range speedField.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(match[3])
		if match[1] != "" || err != nil || n < 0 {
			continue
		}
		switch strings.ToLower(match[2]) {
		case "rx":
			rx = &n
		case "tx":
			tx = &n
		default:
			speed = &n
		}
	}
	return
}

func radioFrequency(text string) int {
	if f := intField(freqField, text); f != nil && ParseWiFiBand(*f) != "unknown" {
		return *f
	}
	return 0
}

// Android ScanResult uses overlapping channel numbers for different bands. The
// special 2.4 GHz channel 14 and 6 GHz channel 2 do not follow the 5 MHz grid.
func channelFrequency(band string, channel int) int {
	switch {
	case band == "2.4GHz" && channel == 14:
		return 2484
	case band == "2.4GHz" && channel >= 1 && channel <= 13:
		return 2407 + 5*channel
	case band == "5GHz" && channel >= 32 && channel <= 177:
		return 5000 + 5*channel
	case band == "6GHz" && channel == 2:
		return 5935
	case band == "6GHz" && channel >= 1 && channel <= 233:
		return 5950 + 5*channel
	default:
		return 0
	}
}

// ParseWiFiBand classifies a reported center frequency in MHz.
func ParseWiFiBand(mhz int) string {
	switch {
	case mhz == 2484 || (mhz >= 2412 && mhz <= 2472 && (mhz-2412)%5 == 0):
		return "2.4GHz"
	case mhz >= 5160 && mhz <= 5885 && mhz%5 == 0:
		return "5GHz"
	case mhz == 5935 || (mhz >= 5955 && mhz <= 7115 && mhz%5 == 0):
		return "6GHz"
	default:
		return "unknown"
	}
}
