package mac

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const streamTailBytes = 16 << 20 // per file; current and immediately preceding rotation

type streamEvent struct {
	at       time.Time
	kind     string
	token    uint64 // full SDK token; only its low 32 bits match the current CG ID
	request  string
	object   string // process and encoder object, used only in memory
	interval int
	frames   int
}

type streamSource struct {
	Status     string `json:"status"`
	Since      string `json:"since,omitempty"`
	recognized bool
}

// Ignore a truncated first line and the unfinished append at the end. An open file
// descriptor pins a rotation; duplicate records are harmless during timestamp replay.
func readStreamSource(ctx context.Context, dir, stem string, loc *time.Location, parse func(string) []streamEvent) ([]streamEvent, streamSource) {
	var events []streamEvent
	var earliest time.Time
	var read, incomplete bool
	for _, suffix := range []string{".1.log", ".log"} {
		f, err := os.Open(filepath.Join(dir, stem+suffix))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			incomplete = true
			continue
		}
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			f.Close()
			incomplete = true
			continue
		}
		start := max(int64(0), info.Size()-streamTailBytes)
		input := bufio.NewReaderSize(io.NewSectionReader(f, start, info.Size()-start), 128<<10)
		skip := start != 0
		for ctx.Err() == nil {
			line, err := input.ReadSlice('\n')
			if err == bufio.ErrBufferFull {
				skip = true
				continue
			}
			if err != nil {
				incomplete = incomplete || err != io.EOF
				break
			}
			if !skip {
				if at, ok := streamLogTime(line, loc); ok {
					if earliest.IsZero() || at.Before(earliest) {
						earliest = at
					}
					if bytes.Contains(line, []byte("DisplayStreaming")) || bytes.Contains(line, []byte("DesktopStreamingStatisticsEvent")) ||
						bytes.Contains(line, []byte("AddVirtualDisplay")) ||
						bytes.Contains(line, []byte("video_stream_encoder.cpp:")) || bytes.Contains(line, []byte("NotifyConnectionDisconnected:")) {
						for _, e := range parse(string(line)) {
							e.at = at
							events = append(events, e)
						}
					}
				}
			}
			skip = false
		}
		f.Close()
		read = true
	}
	source := streamSource{Status: "unavailable"}
	for _, event := range events {
		if event.token != 0 || event.kind == "stop_all" || event.kind == "disconnected" || strings.HasPrefix(event.kind, "add_") {
			source.recognized = true
			break
		}
	}
	if read {
		source.Status = "read"
		if !source.recognized {
			source.Status = "no_recognized_events"
		}
		if incomplete || ctx.Err() != nil {
			source.Status = "partial"
		}
	}
	if !earliest.IsZero() {
		source.Since = earliest.Format(time.RFC3339)
	}
	return events, source
}

func streamLogTime(line []byte, loc *time.Location) (time.Time, bool) {
	const layout = "2006-01-02 15:04:05.000"
	if len(line) < len(layout)+2 || line[0] != '[' || line[len(layout)+1] != ']' {
		return time.Time{}, false
	}
	at, err := time.ParseInLocation(layout, string(line[1:len(layout)+1]), loc)
	return at, err == nil
}

// The protobuf text precedes json_str in SDK requests. Only the explicitly
// named JSON payload is valid input; the surrounding line can contain identities.
func sdkPayload(line string, out any) bool {
	_, raw, ok := strings.Cut(line, "json_str=")
	return ok && json.NewDecoder(strings.NewReader(raw)).Decode(out) == nil
}

func sdkDisplayToken(s string) uint64 {
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil || uint32(n) == 0 || s != strconv.FormatUint(n, 10) {
		return 0
	}
	return n
}

func sdkStreamEvents(line string) []streamEvent {
	var events []streamEvent
	switch {
	case strings.Contains(line, "NotifyReceiveEvent: receive event AddVirtualDisplayRequest,"):
		var payload struct {
			Request string `json:"request_id"`
		}
		if sdkPayload(line, &payload) && payload.Request != "" {
			return []streamEvent{{kind: "add_requested", request: payload.Request}}
		}
	case strings.Contains(line, " AddVirtualDisplay: no more than 3"):
		return []streamEvent{{kind: "add_limit_three"}}
	case strings.Contains(line, "SendJsonEvent: send event AddVirtualDisplayResponse {"):
		request, result := responseRequest.FindStringSubmatch(line), responseResult.FindStringSubmatch(line)
		if request != nil && result != nil {
			kind := "add_unknown"
			if responseFailure.MatchString(result[1]) {
				kind = "add_failed"
			} else if responseSuccess.MatchString(result[1]) {
				kind = "add_accepted"
			}
			return []streamEvent{{kind: kind, request: request[1]}}
		}
	case strings.Contains(line, "NotifyReceiveEvent: receive event StartDisplayStreamingRequest,"):
		var payload struct {
			Request string `json:"request_id"`
			Params  []struct {
				ID string `json:"display_id"`
			} `json:"streaming_params"`
		}
		if sdkPayload(line, &payload) && payload.Request != "" {
			for _, param := range payload.Params {
				events = append(events, streamEvent{kind: "requested", token: sdkDisplayToken(param.ID), request: payload.Request})
			}
		}
	case strings.Contains(line, "NotifyReceiveEvent: receive event StopDisplayStreamingRequest,"):
		var payload struct {
			All bool     `json:"stop_all_flag"`
			IDs []string `json:"display_ids"`
		}
		if sdkPayload(line, &payload) {
			if payload.All {
				return []streamEvent{{kind: "stop_all"}}
			}
			for _, id := range payload.IDs {
				events = append(events, streamEvent{kind: "stop_requested", token: sdkDisplayToken(id)})
			}
		}
	case strings.Contains(line, "SendJsonEvent: send event StartDisplayStreamingResponse {"):
		return sdkStartResponse(line)
	case strings.Contains(line, "NotifyReceiveEvent: receive event UpdateDesktopStreamingStatisticsEvent,"):
		var payload struct {
			Content string `json:"content_type"`
			Stats   []struct {
				Description string `json:"description"`
			} `json:"video_stream_stats"`
		}
		if sdkPayload(line, &payload) && payload.Content == "kStreamingContentDesktop" {
			for _, row := range payload.Stats {
				b, err := base64.StdEncoding.DecodeString(row.Description)
				if err == nil {
					// The SDK base64-encodes a decimal C string, including its trailing NUL.
					events = append(events, streamEvent{kind: "desktop_stats", token: sdkDisplayToken(strings.TrimSuffix(string(b), "\x00"))})
				}
			}
		}
	}
	return events
}

var responseRequest = regexp.MustCompile(`\brequest_id:\s*"([^"\\]{1,128})"`)
var responseDisplay = regexp.MustCompile(`^\s*\{\s*display_id:\s*"([0-9]+)"`)
var responseResult = regexp.MustCompile(`\bresult\s*\{([^{}]*)\}`)
var responseReason = regexp.MustCompile(`\breason\s*\{([^{}]*)\}`)
var responseSuccess = regexp.MustCompile(`^\s*(?:(?:result_)?code:\s*0\s+)?description:\s*"Success"\s*$`)
var responseFailure = regexp.MustCompile(`\b(?:(?:result_)?code:\s*-?[1-9][0-9]*\b|description:\s*"(?:Failed|Failure|Error)")`)

func sdkStartResponse(line string) []streamEvent {
	parts := strings.Split(line, " streaming_params ")
	request := responseRequest.FindStringSubmatch(parts[0])
	result := responseResult.FindStringSubmatch(parts[0])
	if request == nil || result == nil {
		return nil
	}
	var events []streamEvent
	for _, part := range parts[1:] {
		id := responseDisplay.FindStringSubmatch(part)
		reason := responseReason.FindStringSubmatch(part)
		if id == nil {
			continue
		}
		kind := "response_unknown"
		if responseFailure.MatchString(result[1]) || (reason != nil && responseFailure.MatchString(reason[1])) {
			kind = "failed"
		} else if reason != nil && responseSuccess.MatchString(result[1]) && responseSuccess.MatchString(reason[1]) {
			kind = "accepted"
		}
		events = append(events, streamEvent{kind: kind, token: sdkDisplayToken(id[1]), request: request[1]})
	}
	return events
}

var encoderProcess = regexp.MustCompile(`\[([0-9]+)\|0x[0-9a-fA-F]+\]video_stream_encoder\.cpp:`)
var encoderObject = regexp.MustCompile(`\bthis\s*=\s*(0x[0-9a-fA-F]+)\b`)
var encoderDisplay = regexp.MustCompile(`\bdisplay_id\s*[:=]\s*([0-9]+)(?:[,}\s]|$)`)
var encoderInterval = regexp.MustCompile(`\binterval_ms=([0-9]+)\b`)
var encoderFrames = regexp.MustCompile(`\bframe_count=([0-9]+)\b`)

func encoderStreamEvents(line string) []streamEvent {
	if strings.Contains(line, "peer_service_manager.cpp:") && strings.Contains(line, " NotifyConnectionDisconnected:") {
		return []streamEvent{{kind: "disconnected"}}
	}
	bind := strings.Contains(line, " OnFrame:") && strings.Contains(line, "display_id")
	callback := strings.Contains(line, " LogEncodeCallbackStats: video_info_encoder ")
	if !bind && !callback {
		return nil
	}
	pid, ptr := encoderProcess.FindStringSubmatch(line), encoderObject.FindStringSubmatch(line)
	if pid == nil || ptr == nil {
		return nil
	}
	e := streamEvent{object: pid[1] + "/" + ptr[1]}
	if bind {
		id := encoderDisplay.FindStringSubmatch(line)
		if id == nil {
			return nil
		}
		e.kind, e.token = "bind", sdkDisplayToken(id[1])
	} else {
		ms, frames := encoderInterval.FindStringSubmatch(line), encoderFrames.FindStringSubmatch(line)
		if ms == nil || frames == nil {
			return nil
		}
		e.kind = "encoded"
		e.interval, _ = strconv.Atoi(ms[1])
		e.frames, _ = strconv.Atoi(frames[1])
		if e.interval <= 0 || e.interval > 30000 || e.frames < 0 || e.frames > 100000 {
			return nil
		}
	}
	return []streamEvent{e}
}

func orderedStreamEvents(events []streamEvent) []streamEvent {
	slices.SortStableFunc(events, func(a, b streamEvent) int { return a.at.Compare(b.at) })
	return slices.Compact(events)
}
