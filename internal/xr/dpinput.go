package xr

import (
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// T51: structured diagnosis for the PICO dock external video inputs
// (DP_IN0 / DP_IN1, HDMI input, USB-C DP Alt). It parses signal format,
// link-training state, EDID identity/timings and a source-vs-headset
// comparison from fixture-tolerant text and binary EDID samples.
//
// Grounding: docs/MAC_THREE_DISPLAY_FIELD_REPORT.md records the only field
// session (HDMI source presenting 3840x2160@29.999 with three 128-byte
// EDID blocks, CTA VIC 94/95 only, max TMDS 340 MHz, SCDC locked/FRL 0;
// USB-C档 USB 10 Gb/s with HPD low and zero active DP lanes). The exact
// vendor sysfs/debug nodes on PICO OS 6 are 真机待验; the command collects
// standard nodes best-effort and every parser is pure and fixture-tested.

// DPInputDiagnosis is the payload for `spacepro xr dock dp-input`.
type DPInputDiagnosis struct {
	Channel          string              `json:"channel"`
	ChannelModes     map[string][]string `json:"channel_modes,omitempty"`
	Detected         bool                `json:"detected"`
	Signal           *DPSignal           `json:"signal,omitempty"`
	LinkTraining     *LinkTraining       `json:"link_training,omitempty"`
	EDID             *EDIDInfo           `json:"edid,omitempty"`
	EDIDSource       string              `json:"edid_source,omitempty"` // device-sysfs | local-file
	ExternalDisplays []string            `json:"external_displays,omitempty"`
	SourceComparison *SourceComparison   `json:"source_comparison,omitempty"`
	Recommendations  []string            `json:"recommendations,omitempty"`
	Source           string              `json:"source"`
	Note             string              `json:"note,omitempty"`
}

// DPSignal describes the incoming video format on a dock input.
type DPSignal struct {
	Channel       string  `json:"channel,omitempty"`
	Interface     string  `json:"interface"` // HDMI | DisplayPort | USB-C DP Alt | unknown
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	RefreshHz     float64 `json:"refresh_hz"`
	ColorDepth    int     `json:"color_depth,omitempty"`
	PixelClockMHz float64 `json:"pixel_clock_mhz,omitempty"`
	Interlaced    bool    `json:"interlaced,omitempty"`
	Raw           string  `json:"raw,omitempty"`
}

// LinkTraining describes DP/HDMI link training / lock state.
type LinkTraining struct {
	State        string  `json:"state"` // trained | training | failed | unknown
	LaneCount    int     `json:"lane_count,omitempty"`
	ActiveLanes  int     `json:"active_lanes,omitempty"`
	LinkRateGbps float64 `json:"link_rate_gbps,omitempty"`
	Retries      int     `json:"retries,omitempty"`
	HPD          *bool   `json:"hpd,omitempty"`
	Raw          string  `json:"raw,omitempty"`
}

// EDIDInfo is the parsed identity and preferred timing of an EDID block set.
type EDIDInfo struct {
	Blocks           int      `json:"blocks"`
	ChecksumOK       bool     `json:"checksum_ok"`
	Manufacturer     string   `json:"manufacturer,omitempty"`
	ManufacturerCode string   `json:"manufacturer_code,omitempty"`
	ProductCode      int      `json:"product_code,omitempty"`
	SerialNumber     uint32   `json:"serial_number,omitempty"`
	Version          string   `json:"version,omitempty"`
	WidthCM          int      `json:"width_cm,omitempty"`
	HeightCM         int      `json:"height_cm,omitempty"`
	DescriptorName   string   `json:"descriptor_name,omitempty"`
	NativeWidth      int      `json:"native_width,omitempty"`
	NativeHeight     int      `json:"native_height,omitempty"`
	NativeRefreshHz  float64  `json:"native_refresh_hz,omitempty"`
	HDMI             bool     `json:"hdmi,omitempty"`
	DisplayPort      bool     `json:"display_port,omitempty"`
	MaxTMDSClockMHz  int      `json:"max_tmds_clock_mhz,omitempty"`
	SupportedModes   []string `json:"supported_modes,omitempty"`
}

// SourceComparison cross-checks the source-reported timing against what the
// headset HAL / Android display stack enumerates.
type SourceComparison struct {
	SourceReportedMode string   `json:"source_reported_mode,omitempty"`
	HeadsetEnumerated  []string `json:"headset_enumerated,omitempty"`
	Match              bool     `json:"match"`
	Notes              []string `json:"notes,omitempty"`
}

var (
	reDPMode      = regexp.MustCompile(`(\d{3,5})\s*[x×]\s*(\d{3,5})\s*[@\s]\s*([0-9]+(?:\.[0-9]+)?)\s*Hz`)
	reDPChannel   = regexp.MustCompile(`(?i)(DP_IN[01]|HDMI\s*IN|HDMI|USB[- ]?C(?:\s*DP\s*Alt)?|DisplayPort(?:\s*IN)?)`)
	reDPBitDepth  = regexp.MustCompile(`(\d{1,2})\s*[- ]?\s*bit`)
	reDPPixelClk  = regexp.MustCompile(`(?i)pixel[-_ ]?(?:clock)?[=:\s]+([0-9]+(?:\.[0-9]+)?)\s*MHz`)
	reDPInterlace = regexp.MustCompile(`(?i)\binterlaced\b`)

	reLTStateValue = regexp.MustCompile(`(?i)(?:link\s*training[_\s]?state|lt[_\s]?state|link[_\s]?status|training[_\s]?state|state|status)\s*[=:]\s*([a-z_]+)`)
	reLTStateBare  = regexp.MustCompile(`(?i)link\s*training\s+(trained|training|failed|success|ok|locked|error|timeout|down)\b`)
	reLTLanes      = regexp.MustCompile(`(?i)(?:lane\s*count|lanes?|active[_\s]?lanes)[=:\s]+(\d+)`)
	reLTRate       = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*Gbps`)
	reLTRetries    = regexp.MustCompile(`(?i)retries?[=:\s]+(\d+)`)
	reLTHPD        = regexp.MustCompile(`(?i)\bHPD[=:\s]+(low|high|0|1|true|false)\b`)

	reEDIDHexBlock = regexp.MustCompile(`(?s)EDID_HEX_BEGIN\s*([0-9a-fA-F\s]+?)\s*EDID_HEX_END`)
	reEDIDMarker   = regexp.MustCompile(`EDID_FILE\s+(\S+)`)
)

// ParseDPSignal extracts the incoming signal format from a diagnostic line or
// bundle. The first WxH@Hz token wins; channel/interface and metadata are
// taken from the same line when possible.
func ParseDPSignal(raw string) *DPSignal {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	// Prefer the line that carries both a channel token and a mode.
	line := raw
	for _, l := range strings.Split(raw, "\n") {
		if reDPMode.MatchString(l) && reDPChannel.MatchString(l) {
			line = l
			break
		}
	}
	m := reDPMode.FindStringSubmatch(line)
	if len(m) != 4 {
		// Fall back to any mode in the whole bundle.
		m = reDPMode.FindStringSubmatch(raw)
		if len(m) != 4 {
			return nil
		}
		line = raw
	}
	w, _ := strconv.Atoi(m[1])
	h, _ := strconv.Atoi(m[2])
	hz, _ := strconv.ParseFloat(m[3], 64)
	sig := &DPSignal{Width: w, Height: h, RefreshHz: hz, Raw: strings.TrimSpace(line)}

	if cm := reDPChannel.FindStringSubmatch(line); len(cm) == 2 {
		tok := strings.ToLower(strings.TrimSpace(cm[1]))
		switch {
		case strings.HasPrefix(tok, "dp_in") || strings.Contains(tok, "displayport"):
			sig.Channel = strings.ToUpper(strings.ReplaceAll(tok, " ", "_"))
			sig.Interface = "DisplayPort"
		case strings.Contains(tok, "hdmi"):
			sig.Channel = "HDMI_IN"
			sig.Interface = "HDMI"
		case strings.Contains(tok, "usb"):
			sig.Channel = "USB_C"
			sig.Interface = "USB-C DP Alt"
		default:
			sig.Interface = "unknown"
		}
	} else {
		sig.Interface = "unknown"
	}
	if bm := reDPBitDepth.FindStringSubmatch(line); len(bm) == 2 {
		sig.ColorDepth, _ = strconv.Atoi(bm[1])
	}
	if pm := reDPPixelClk.FindStringSubmatch(line); len(pm) == 2 {
		sig.PixelClockMHz, _ = strconv.ParseFloat(pm[1], 64)
	}
	sig.Interlaced = reDPInterlace.MatchString(line)
	return sig
}

// ParseLinkTraining extracts link-training/lock state from diagnostic text.
func ParseLinkTraining(raw string) *LinkTraining {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	lt := &LinkTraining{State: "unknown"}
	// State extraction prefers explicit key=value forms with a known state
	// token so path names like `card0-link_status` cannot be misread.
	if sm := reLTStateValue.FindStringSubmatch(raw); len(sm) == 2 {
		lt.State = normalizeLTState(sm[1])
		if line := lineContaining(raw, sm[0]); line != "" {
			lt.Raw = line
		}
	}
	if lt.State == "unknown" {
		if sm := reLTStateBare.FindStringSubmatch(raw); len(sm) == 2 {
			lt.State = normalizeLTState(sm[1])
		}
	}
	if lt.State == "unknown" {
		low := strings.ToLower(raw)
		switch {
		case strings.Contains(low, "training failed") || strings.Contains(low, "link down"):
			lt.State = "failed"
		case strings.Contains(low, "training"):
			lt.State = "training"
		case strings.Contains(low, "trained") || strings.Contains(low, "locked"):
			lt.State = "trained"
		}
	}
	if lt.Raw == "" {
		lt.Raw = strings.TrimSpace(firstLineContaining(raw, "training", "trained", "link"))
	}
	if lm := reLTLanes.FindStringSubmatch(raw); len(lm) == 2 {
		n, _ := strconv.Atoi(lm[1])
		// The same regex may match "active lanes"; keep both when distinct.
		if strings.Contains(strings.ToLower(lm[0]), "active") {
			lt.ActiveLanes = n
		} else {
			lt.LaneCount = n
		}
	}
	// Second pass for the other lane count if only one was captured.
	if lt.LaneCount == 0 || lt.ActiveLanes == 0 {
		for _, m := range reLTLanes.FindAllStringSubmatch(raw, -1) {
			n, _ := strconv.Atoi(m[1])
			if strings.Contains(strings.ToLower(m[0]), "active") {
				lt.ActiveLanes = n
			} else if lt.LaneCount == 0 {
				lt.LaneCount = n
			}
		}
	}
	if rm := reLTRate.FindStringSubmatch(raw); len(rm) == 2 {
		lt.LinkRateGbps, _ = strconv.ParseFloat(rm[1], 64)
	}
	if tm := reLTRetries.FindStringSubmatch(raw); len(tm) == 2 {
		lt.Retries, _ = strconv.Atoi(tm[1])
	}
	if hm := reLTHPD.FindStringSubmatch(raw); len(hm) == 2 {
		v := hm[1]
		high := v == "high" || v == "1" || strings.EqualFold(v, "true")
		lt.HPD = &high
	}
	return lt
}

func firstLineContaining(raw string, needles ...string) string {
	for _, l := range strings.Split(raw, "\n") {
		low := strings.ToLower(l)
		for _, n := range needles {
			if strings.Contains(low, n) {
				return l
			}
		}
	}
	return ""
}

// lineContaining returns the first trimmed line that contains substr (case
// insensitive), used to attach the evidence line to a parsed LT state.
func lineContaining(raw, substr string) string {
	if substr == "" {
		return ""
	}
	want := strings.ToLower(substr)
	for _, l := range strings.Split(raw, "\n") {
		if strings.Contains(strings.ToLower(l), want) {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

// normalizeLTState maps vendor state words to the closed state set.
func normalizeLTState(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "trained", "success", "ok", "locked", "lock", "done":
		return "trained"
	case "training", "in_progress", "in-progress", "inprogress", "pending":
		return "training"
	case "failed", "fail", "error", "timeout", "down":
		return "failed"
	default:
		return "unknown"
	}
}

// ParseEDIDHex decodes a hex-encoded EDID block set (whitespace and 0x
// prefixes tolerated).
func ParseEDIDHex(raw string) (*EDIDInfo, error) {
	var sb strings.Builder
	for _, r := range raw {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':
			sb.WriteRune(r)
		}
	}
	hexStr := sb.String()
	if len(hexStr) == 0 {
		return nil, fmt.Errorf("empty EDID hex")
	}
	if len(hexStr)%2 != 0 {
		return nil, fmt.Errorf("EDID hex has odd length %d", len(hexStr))
	}
	data, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, fmt.Errorf("invalid EDID hex: %w", err)
	}
	return ParseEDIDBytes(data)
}

// ParseEDIDFile reads a local EDID capture: raw binary block(s) or hex text.
func ParseEDIDFile(path string) (*EDIDInfo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	trimmed := strings.TrimSpace(string(data))
	if looksLikeHexEDID(trimmed) {
		return ParseEDIDHex(trimmed)
	}
	return ParseEDIDBytes(data)
}

func looksLikeHexEDID(s string) bool {
	if len(s) < 32 {
		return false
	}
	hexChars := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':
			hexChars++
		case r == ' ' || r == '\n' || r == '\r' || r == '\t' || r == 'x' || r == 'X' || r == ':':
			continue
		default:
			return false
		}
	}
	return hexChars >= 256 // at least one 128-byte block
}

// ParseEDIDBytes parses one or more 128-byte EDID blocks. Checksum is
// verified per block; identity and the first detailed timing descriptor
// provide the preferred native mode.
func ParseEDIDBytes(data []byte) (*EDIDInfo, error) {
	if len(data) < 128 {
		return nil, fmt.Errorf("EDID data too short: %d bytes (need at least 128)", len(data))
	}
	if data[0] != 0x00 || data[1] != 0xFF || data[2] != 0xFF || data[3] != 0xFF ||
		data[4] != 0xFF || data[5] != 0xFF || data[6] != 0xFF || data[7] != 0x00 {
		return nil, fmt.Errorf("invalid EDID header magic")
	}
	blocks := len(data) / 128
	info := &EDIDInfo{Blocks: blocks, ChecksumOK: true}
	for b := 0; b < blocks; b++ {
		block := data[b*128 : (b+1)*128]
		sum := 0
		for _, x := range block {
			sum = (sum + int(x)) & 0xFF
		}
		if sum != 0 {
			info.ChecksumOK = false
		}
	}
	base := data[:128]
	info.ManufacturerCode = decodeEDIDManufacturer(base[8], base[9])
	info.Manufacturer = info.ManufacturerCode
	info.ProductCode = int(base[10]) | int(base[11])<<8
	info.SerialNumber = uint32(base[12]) | uint32(base[13])<<8 | uint32(base[14])<<16 | uint32(base[15])<<24
	info.Version = fmt.Sprintf("%d.%d", base[18], base[19])
	info.WidthCM = int(base[21])
	info.HeightCM = int(base[22])

	// Descriptors at 54, 72, 90, 108 (18 bytes each).
	for _, off := range []int{54, 72, 90, 108} {
		d := base[off : off+18]
		if d[0] == 0x00 && d[1] == 0x00 && d[2] == 0x00 {
			switch d[3] {
			case 0xFC: // monitor name
				info.DescriptorName = strings.TrimSpace(strings.Map(func(r rune) rune {
					if r >= 0x20 && r < 0x7F {
						return r
					}
					return ' '
				}, string(d[5:18])))
			case 0xFD: // range limits (ignore)
			case 0xFE: // ASCII unspecified text
				if info.DescriptorName == "" {
					info.DescriptorName = strings.TrimSpace(string(d[5:18]))
				}
			}
		}
	}

	// First detailed timing descriptor at offset 54 (if it is a DTD).
	if base[54] != 0 || base[55] != 0 {
		pixelClock10kHz := int(base[54]) | int(base[55])<<8
		pixelClockHz := float64(pixelClock10kHz) * 10000
		hActive := int(base[56]) | int(base[58]&0xF0)<<4
		hBlank := int(base[57]) | int(base[58]&0x0F)<<8
		vActive := int(base[59]) | int(base[61]&0xF0)<<4
		vBlank := int(base[60]) | int(base[61]&0x0F)<<8
		if hActive > 0 && vActive > 0 && hBlank > 0 && vBlank > 0 {
			info.NativeWidth = hActive
			info.NativeHeight = vActive
			htotal := hActive + hBlank
			vtotal := vActive + vBlank
			if htotal > 0 && vtotal > 0 {
				info.NativeRefreshHz = roundDP1(pixelClockHz / float64(htotal*vtotal))
			}
			info.SupportedModes = append(info.SupportedModes,
				fmt.Sprintf("%dx%d@%.3gHz", hActive, vActive, info.NativeRefreshHz))
		}
	}

	// Extension blocks: look for the HDMI Vendor Specific Data Block
	// (IEEE OUI 0x000C03 stored as 03 0C 00) and its max TMDS clock byte
	// (units of 5 MHz).
	for b := 1; b < blocks; b++ {
		ext := data[b*128 : (b+1)*128]
		for i := 0; i+4 < len(ext); i++ {
			if ext[i] == 0x03 && ext[i+1] == 0x0C && ext[i+2] == 0x00 {
				info.HDMI = true
				if tmdsUnits := int(ext[i+4]); tmdsUnits > 0 {
					info.MaxTMDSClockMHz = tmdsUnits * 5
				}
			}
		}
	}
	return info, nil
}

func decodeEDIDManufacturer(b0, b1 byte) string {
	c1 := 64 + ((b0 >> 2) & 0x1F)
	c2 := 64 + (((b0 & 0x03) << 3) | ((b1 >> 5) & 0x07))
	c3 := 64 + (b1 & 0x1F)
	return string([]byte{byte(c1), byte(c2), byte(c3)})
}

func roundDP1(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// ParseDPInputBundle combines the collected shell sections into a diagnosis.
func ParseDPInputBundle(raw, channel string) DPInputDiagnosis {
	diag := DPInputDiagnosis{Channel: strings.ToUpper(strings.TrimSpace(channel)), Source: "adb-shell-bundle"}
	if diag.Channel == "" {
		diag.Channel = "AUTO"
	}

	// EDID hex blocks emitted between markers.
	if m := reEDIDHexBlock.FindStringSubmatch(raw); len(m) == 2 {
		if edid, err := ParseEDIDHex(m[1]); err == nil {
			diag.EDID = edid
			diag.EDIDSource = "device-sysfs"
		}
	}
	if diag.EDID == nil {
		// Fallback: any long contiguous hex run that decodes as EDID.
		for _, tok := range regexp.MustCompile(`[0-9a-fA-F]{256,}`).FindAllString(raw, -1) {
			if edid, err := ParseEDIDHex(tok); err == nil {
				diag.EDID = edid
				diag.EDIDSource = "device-sysfs"
				break
			}
		}
	}

	diag.Signal = ParseDPSignal(raw)
	diag.LinkTraining = ParseLinkTraining(raw)

	// HAL channel enumeration (same SensorTest format as dock-status).
	diag.ChannelModes = map[string][]string{}
	seen := map[string]map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		m := reCamInfoLine.FindStringSubmatch(line)
		if len(m) < 7 {
			continue
		}
		modID, w, h, sensor := m[1], m[3], m[4], strings.TrimSpace(m[6])
		name := ""
		switch {
		case modID == "2097152" || strings.EqualFold(sensor, "DP_IN0"):
			name = "DP_IN0"
		case modID == "4194304" || strings.EqualFold(sensor, "DP_IN1"):
			name = "DP_IN1"
		}
		if name == "" {
			continue
		}
		if seen[name] == nil {
			seen[name] = map[string]bool{}
		}
		mode := w + "x" + h
		if !seen[name][mode] {
			seen[name][mode] = true
			diag.ChannelModes[name] = append(diag.ChannelModes[name], mode)
		}
	}
	for name, modes := range diag.ChannelModes {
		sort.Strings(modes)
		diag.ChannelModes[name] = modes
	}
	diag.Detected = len(diag.ChannelModes) > 0 || diag.Signal != nil

	// Android external display lines.
	for _, line := range strings.Split(raw, "\n") {
		if strings.Contains(line, "DisplayDeviceInfo{") {
			diag.ExternalDisplays = append(diag.ExternalDisplays, strings.TrimSpace(line))
		}
	}

	diag.SourceComparison = buildSourceComparison(diag)
	diag.Recommendations = BuildDPInputRecommendations(diag)
	return diag
}

func buildSourceComparison(diag DPInputDiagnosis) *SourceComparison {
	cmp := &SourceComparison{}
	if diag.Signal != nil && diag.Signal.Width > 0 {
		cmp.SourceReportedMode = fmt.Sprintf("%dx%d@%gHz", diag.Signal.Width, diag.Signal.Height, diag.Signal.RefreshHz)
	}
	if diag.EDID != nil && diag.EDID.NativeWidth > 0 {
		native := fmt.Sprintf("%dx%d@%gHz", diag.EDID.NativeWidth, diag.EDID.NativeHeight, diag.EDID.NativeRefreshHz)
		if cmp.SourceReportedMode == "" {
			cmp.SourceReportedMode = native
		}
		cmp.Notes = append(cmp.Notes, "EDID preferred timing: "+native)
	}
	for _, modes := range diag.ChannelModes {
		cmp.HeadsetEnumerated = append(cmp.HeadsetEnumerated, modes...)
	}
	if len(diag.ExternalDisplays) > 0 {
		cmp.Notes = append(cmp.Notes, fmt.Sprintf("%d Android DisplayDeviceInfo line(s) present", len(diag.ExternalDisplays)))
	}
	if cmp.SourceReportedMode != "" && len(cmp.HeadsetEnumerated) > 0 {
		// Compare resolution tokens (refresh may differ between source and HAL).
		srcRes := resolutionToken(cmp.SourceReportedMode)
		for _, m := range cmp.HeadsetEnumerated {
			if resolutionToken(m) == srcRes {
				cmp.Match = true
				break
			}
		}
		if !cmp.Match {
			cmp.Notes = append(cmp.Notes, "source resolution not seen in HAL channel modes; check dock input selection and mode negotiation")
		}
	}
	return cmp
}

func resolutionToken(mode string) string {
	m := reDPMode.FindStringSubmatch(mode)
	if len(m) == 4 {
		return m[1] + "x" + m[2]
	}
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(mode), " ", ""))
}

// BuildDPInputRecommendations turns parsed evidence into actionable, stable
// guidance. Pure so the decision matrix is unit-tested.
func BuildDPInputRecommendations(diag DPInputDiagnosis) []string {
	var recs []string
	if diag.EDID != nil && !diag.EDID.ChecksumOK {
		recs = append(recs, "EDID checksum mismatch on at least one 128-byte block: re-capture the EDID and re-seat the source cable.")
	}
	if diag.Signal == nil {
		recs = append(recs, "No active DP_IN signal parsed: verify the dock input selector (HDMI/DP/USB-C), source output, and cable; run `spacepro xr dock dp-input --json` after switching.")
	} else if diag.Signal.Height == 2160 && diag.Signal.RefreshHz > 0 && diag.Signal.RefreshHz <= 31 {
		recs = append(recs, "Source presents 4K@25/30Hz (HDMI 2.0/TMDS ~340MHz class): for 4K60/90 use HDMI 2.1, DisplayPort, or USB-C DP Alt with a certified cable and set the source output accordingly.")
	}
	if diag.LinkTraining != nil {
		switch diag.LinkTraining.State {
		case "failed":
			recs = append(recs, "Link training failed: reduce cable length/rate, reseat both ends, or try another dock input; capture the full link node output for the official follow-up.")
		case "training":
			recs = append(recs, "Link training still in progress: wait for the desktop rebuild to settle and re-run the diagnosis.")
		}
		if diag.LinkTraining.HPD != nil && !*diag.LinkTraining.HPD {
			recs = append(recs, "HPD is low: the source/dock did not assert hot-plug detect; switch the dock input or reconnect the cable.")
		}
	}
	if len(diag.ExternalDisplays) >= 3 {
		recs = append(recs, "Three external/virtual displays are enumerated; adding a fourth screen hits the known PICO Connect per-session allocation limit tracked with the official support case (see private notes / U6).")
	}
	if diag.EDID != nil && diag.EDID.MaxTMDSClockMHz > 0 && diag.EDID.MaxTMDSClockMHz <= 340 {
		recs = append(recs, fmt.Sprintf("HDMI EDID advertises max TMDS clock %d MHz (4K30 class); 4K60 requires a higher TMDS/FRL capability path.", diag.EDID.MaxTMDSClockMHz))
	}
	if len(recs) == 0 {
		recs = append(recs, "Signal, link and EDID evidence look consistent; archive the JSON receipt with the real-device acceptance record.")
	}
	return recs
}

// dpInputShellBundle is the best-effort collection script. Vendor node paths
// are standard Linux/Android locations; missing nodes are suppressed.
func dpInputShellBundle(channel string) string {
	return strings.Join([]string{
		`echo '===DPIN_CHANNELS==='; /system_ext/bin/SensorTest getcaminfo 2>/dev/null || true`,
		`echo '===DPIN_DISPLAYS==='; dumpsys display 2>/dev/null | grep -F 'DisplayDeviceInfo{' || true`,
		`echo '===DPIN_TYPEC==='; for f in /sys/class/typec/port*/data_role /sys/class/typec/port*/power_role /sys/class/typec/port*/mode /sys/class/typec/port*/usb_speed; do [ -r "$f" ] && printf '%s=%s ' "$f" "$(cat "$f" 2>/dev/null)"; done; echo`,
		`echo '===DPIN_EDID==='; for f in /sys/class/drm/card*-*/edid /sys/class/drm/card*-*/dp_edid; do [ -r "$f" ] && echo "EDID_FILE $f" && echo 'EDID_HEX_BEGIN' && (od -An -tx1 -v "$f" 2>/dev/null | tr -d ' \n'; echo) && echo 'EDID_HEX_END'; done`,
		`echo '===DPIN_LINK==='; for f in /sys/class/drm/card*-*/link_status /sys/kernel/debug/dri/*/dp_link_status; do [ -r "$f" ] && echo "LINK_FILE $f" && cat "$f" 2>/dev/null || true; done`,
		`echo '===DPIN_DONE==='`,
	}, "\n")
}

func newDockCmd(app *cli.App) *cobra.Command {
	dockCmd := cli.NewGroupCommand(
		"dock",
		"Structured PICO dock external-video input diagnosis (DP_IN / HDMI / USB-C)",
		"Parse signal format, link training, EDID and source-vs-headset mode agreement for the official PICO dock.",
	)
	dockCmd.AddCommand(newDockDPInputCmd(app))
	return dockCmd
}

func newDockDPInputCmd(app *cli.App) *cobra.Command {
	var channel, edidFile string
	cmd := &cobra.Command{
		Use:   "dp-input",
		Short: "Diagnose DP_IN/HDMI/USB-C signal format, link training, EDID and source mode agreement",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			channel = strings.ToUpper(strings.TrimSpace(channel))
			if channel == "" {
				channel = "AUTO"
			}
			if channel != "AUTO" && channel != "DP_IN0" && channel != "DP_IN1" {
				return cli.ValidationError("INVALID_DP_CHANNEL",
					fmt.Sprintf("--channel must be AUTO|DP_IN0|DP_IN1 (got %q).", channel))
			}

			var fileEDID *EDIDInfo
			if strings.TrimSpace(edidFile) != "" {
				edid, err := ParseEDIDFile(edidFile)
				if err != nil {
					return cli.ValidationError("EDID_FILE_INVALID", fmt.Sprintf("cannot parse --edid-file %s: %v", edidFile, err))
				}
				fileEDID = edid
			}

			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			raw, _ := client.Shell(ctx, dpInputShellBundle(channel))
			diag := ParseDPInputBundle(raw, channel)
			if fileEDID != nil {
				// Explicit local capture takes precedence over device nodes.
				diag.EDID = fileEDID
				diag.EDIDSource = "local-file"
			}
			diag.Source = "adb shell dock probe"
			if fileEDID != nil {
				diag.Source += " + local EDID file"
			}
			diag.Note = "Parsers are fixture-tested; vendor node paths and live values on PICO OS 6 require real-device re-check (真机待验)."

			return app.WriteResult(cmd, devInfo, diag, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PICO Dock DP-IN Diagnosis", color)
				cli.PrintKV(w, "Channel", diag.Channel)
				cli.PrintKV(w, "Detected", fmt.Sprintf("%t", diag.Detected))
				if diag.Signal != nil {
					s := diag.Signal
					cli.PrintKV(w, "Signal", fmt.Sprintf("%s %dx%d@%gHz%s", s.Interface, s.Width, s.Height, s.RefreshHz, colorSuffix(s.ColorDepth, s.PixelClockMHz, s.Interlaced)))
				} else {
					cli.PrintKV(w, "Signal", "not parsed from bundle")
				}
				if diag.LinkTraining != nil {
					lt := diag.LinkTraining
					hpd := "unknown"
					if lt.HPD != nil {
						hpd = strconv.FormatBool(*lt.HPD)
					}
					cli.PrintKV(w, "Link training", fmt.Sprintf("%s (lanes=%d active=%d rate=%gGbps retries=%d hpd=%s)",
						lt.State, lt.LaneCount, lt.ActiveLanes, lt.LinkRateGbps, lt.Retries, hpd))
				}
				if diag.EDID != nil {
					e := diag.EDID
					cli.PrintKV(w, "EDID", fmt.Sprintf("%s %s product=0x%04X blocks=%d checksum=%t source=%s",
						e.ManufacturerCode, e.DescriptorName, e.ProductCode, e.Blocks, e.ChecksumOK, diag.EDIDSource))
					if e.NativeWidth > 0 {
						cli.PrintKV(w, "EDID preferred", fmt.Sprintf("%dx%d@%gHz", e.NativeWidth, e.NativeHeight, e.NativeRefreshHz))
					}
					if e.HDMI {
						cli.PrintKV(w, "HDMI capability", fmt.Sprintf("max TMDS %d MHz", e.MaxTMDSClockMHz))
					}
				}
				if diag.SourceComparison != nil {
					cli.PrintKV(w, "Source vs headset", fmt.Sprintf("match=%t source=%s enumerated=%v",
						diag.SourceComparison.Match, diag.SourceComparison.SourceReportedMode, diag.SourceComparison.HeadsetEnumerated))
				}
				if len(diag.ExternalDisplays) > 0 {
					cli.PrintKV(w, "Android displays", strconv.Itoa(len(diag.ExternalDisplays)))
				}
				cli.PrintHeader(w, "Recommendations", color)
				for i, r := range diag.Recommendations {
					fmt.Fprintf(w, "  %d. %s\n", i+1, r)
				}
				cli.PrintHint(w, diag.Note, color)
			})
		},
	}
	cmd.Flags().StringVar(&channel, "channel", "AUTO", "Target dock channel: AUTO | DP_IN0 | DP_IN1")
	cmd.Flags().StringVar(&edidFile, "edid-file", "", "Optional local EDID capture (raw 128-byte blocks or hex text) for offline parsing")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func colorSuffix(depth int, clk float64, interlaced bool) string {
	var parts []string
	if depth > 0 {
		parts = append(parts, strconv.Itoa(depth)+"bit")
	}
	if clk > 0 {
		parts = append(parts, fmt.Sprintf("pixelclk=%gMHz", clk))
	}
	if interlaced {
		parts = append(parts, "interlaced")
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, ", ") + ")"
}
