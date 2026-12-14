package apple

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

// EncodeOSCMessage encodes a spec-compliant OSC 1.0 message packet in pure Go.
// Supported argument types: int32, int, float32, string, bool.
//
// OSC 1.0 wire layout:
//   - Address pattern (must begin with '/'), NUL-terminated and 4-byte padded
//   - Type tag string (begins with ','), NUL-terminated and 4-byte padded
//   - Packed big-endian arguments (int32: 4B, float32: 4B IEEE-754, string: NUL-padded 4B, bool: 0B)
func EncodeOSCMessage(address string, args ...any) ([]byte, error) {
	if !strings.HasPrefix(address, "/") || strings.ContainsAny(address, " \t\r\n\x00") {
		return nil, fmt.Errorf("invalid OSC address %q: must start with '/' and contain no whitespace or NUL", address)
	}

	var typeTags strings.Builder
	typeTags.WriteByte(',')
	var argBuf bytes.Buffer

	for _, a := range args {
		switch v := a.(type) {
		case int32:
			typeTags.WriteByte('i')
			_ = binary.Write(&argBuf, binary.BigEndian, v)
		case int:
			typeTags.WriteByte('i')
			_ = binary.Write(&argBuf, binary.BigEndian, int32(v))
		case float32:
			typeTags.WriteByte('f')
			_ = binary.Write(&argBuf, binary.BigEndian, math.Float32bits(v))
		case string:
			if strings.ContainsRune(v, 0) {
				return nil, fmt.Errorf("OSC string argument must not contain NUL bytes")
			}
			typeTags.WriteByte('s')
			writeOSCString(&argBuf, v)
		case bool:
			if v {
				typeTags.WriteByte('T')
			} else {
				typeTags.WriteByte('F')
			}
		default:
			return nil, fmt.Errorf("unsupported OSC argument type %T", a)
		}
	}

	var pkt bytes.Buffer
	writeOSCString(&pkt, address)
	writeOSCString(&pkt, typeTags.String())
	pkt.Write(argBuf.Bytes())
	return pkt.Bytes(), nil
}

// writeOSCString writes s followed by 1..4 NUL bytes so the written length is a multiple of 4.
func writeOSCString(buf *bytes.Buffer, s string) {
	buf.WriteString(s)
	pad := 4 - (len(s) % 4)
	for i := 0; i < pad; i++ {
		buf.WriteByte(0)
	}
}

// BuildVRChatHeartRateOSCPackets constructs the two standard VRChat OSC heart-rate packets:
//   - /avatar/parameters/HeartRate      (int32 BPM)
//   - /avatar/parameters/HeartRateFloat (float32 normalized BPM / 255.0)
func BuildVRChatHeartRateOSCPackets(bpm int) ([][]byte, error) {
	if bpm < 25 || bpm > 240 {
		return nil, fmt.Errorf("bpm %d out of supported range 25..240", bpm)
	}
	intPkt, err := EncodeOSCMessage("/avatar/parameters/HeartRate", int32(bpm))
	if err != nil {
		return nil, err
	}
	norm := float32(bpm) / 255.0
	floatPkt, err := EncodeOSCMessage("/avatar/parameters/HeartRateFloat", norm)
	if err != nil {
		return nil, err
	}
	return [][]byte{intPkt, floatPkt}, nil
}
