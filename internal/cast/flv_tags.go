package cast

import (
	"encoding/binary"
	"errors"
	"io"
	"strconv"
)

// FLVTagScan is the bounded result of walking an FLV byte stream tag by tag.
// A valid FLV header alone is not evidence of video: the scan must reach a
// complete coded video tag (sequence header / keyframe / inter frame).
type FLVTagScan struct {
	ValidHeader     bool   `json:"valid_header"`
	BytesRead       int64  `json:"bytes_read"`
	Tags            int    `json:"tags"`
	ScriptTags      int    `json:"script_tags"`
	AudioTags       int    `json:"audio_tags"`
	VideoTags       int    `json:"video_tags"`
	CodedVideoTags  int    `json:"coded_video_tags"`
	FirstVideoCodec string `json:"first_video_codec,omitempty"`
	// Status is one of: flv_header_ok | video_packet | no_video_packet |
	// not_flv | invalid_flv | incomplete_flv | read_failed.
	Status string `json:"status"`
}

// ScanFLVTags walks at most limit bytes of an FLV stream and validates tag
// boundaries. It stops as soon as a coded video tag is found (Status
// "video_packet"); callers that need full counts pass a large limit.
func ScanFLVTags(r io.Reader, limit int64) (*FLVTagScan, error) {
	s := &FLVTagScan{Status: "no_video_packet"}
	limited := &io.LimitedReader{R: r, N: limit}

	var header [9]byte
	if _, err := io.ReadFull(limited, header[:3]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			s.BytesRead = limit - limited.N
			s.Status = "incomplete_flv"
			return s, nil
		}
		return s, err
	}
	if string(header[:3]) != "FLV" {
		s.BytesRead = limit - limited.N
		s.Status = "not_flv"
		return s, nil
	}
	if _, err := io.ReadFull(limited, header[3:]); err != nil {
		s.BytesRead = limit - limited.N
		s.Status = "incomplete_flv"
		return s, nil
	}
	offset := binary.BigEndian.Uint32(header[5:])
	if header[3] != 1 || header[4]&^byte(5) != 0 || offset < 9 {
		s.BytesRead = limit - limited.N
		s.Status = "invalid_flv"
		return s, nil
	}
	if _, err := io.CopyN(io.Discard, limited, int64(offset)-9); err != nil {
		s.BytesRead = limit - limited.N
		s.Status = "incomplete_flv"
		return s, nil
	}
	var prev [4]byte
	if _, err := io.ReadFull(limited, prev[:]); err != nil {
		s.BytesRead = limit - limited.N
		s.Status = "incomplete_flv"
		return s, nil
	}
	if binary.BigEndian.Uint32(prev[:]) != 0 {
		s.BytesRead = limit - limited.N
		s.Status = "invalid_flv"
		return s, nil
	}
	s.ValidHeader = true
	s.Status = "flv_header_ok"

	var tag [11]byte
	var prefix [8]byte
	for {
		if _, err := io.ReadFull(limited, tag[:]); err != nil {
			s.BytesRead = limit - limited.N
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				if s.CodedVideoTags > 0 {
					s.Status = "video_packet"
				} else if s.Tags > 0 {
					s.Status = "no_video_packet"
				} else {
					s.Status = "incomplete_flv"
				}
				return s, nil
			}
			return s, err
		}
		dataSize := int64(tag[1])<<16 | int64(tag[2])<<8 | int64(tag[3])
		// TagType in 0..18 range (8 audio, 9 video, 18 script); filter bits
		// and reserved timestamp bytes must be zero.
		if tag[0]&0xc0 != 0 || tag[8] != 0 || tag[9] != 0 || tag[10] != 0 ||
			(tag[0] != 8 && tag[0] != 9 && tag[0] != 18) {
			s.BytesRead = limit - limited.N
			s.Status = "invalid_flv"
			return s, nil
		}
		s.Tags++
		remaining := dataSize
		coded := false
		if tag[0] == 18 {
			s.ScriptTags++
		} else if tag[0] == 8 {
			s.AudioTags++
		} else if tag[0] == 9 {
			s.VideoTags++
			if dataSize > 0 {
				n := min(int64(len(prefix)), dataSize)
				if _, err := io.ReadFull(limited, prefix[:n]); err != nil {
					s.BytesRead = limit - limited.N
					s.Status = "incomplete_flv"
					return s, nil
				}
				coded = codedFLVVideo(prefix[:n], dataSize)
				if coded {
					s.CodedVideoTags++
					if s.FirstVideoCodec == "" {
						s.FirstVideoCodec = flvVideoCodecName(prefix[:n])
					}
				}
				remaining -= n
			}
		}
		if remaining > 0 {
			if _, err := io.CopyN(io.Discard, limited, remaining); err != nil {
				s.BytesRead = limit - limited.N
				s.Status = "incomplete_flv"
				return s, nil
			}
		}
		if _, err := io.ReadFull(limited, prev[:]); err != nil {
			s.BytesRead = limit - limited.N
			s.Status = "incomplete_flv"
			return s, nil
		}
		if binary.BigEndian.Uint32(prev[:]) != uint32(11+dataSize) {
			s.BytesRead = limit - limited.N
			s.Status = "invalid_flv"
			return s, nil
		}
		if coded {
			s.Status = "video_packet"
			s.BytesRead = limit - limited.N
			return s, nil
		}
	}
}

func flvVideoCodecName(prefix []byte) string {
	if len(prefix) == 0 {
		return "unknown"
	}
	if prefix[0]&0x80 != 0 && len(prefix) >= 5 {
		return "enhanced:" + string(prefix[1:5])
	}
	switch prefix[0] & 15 {
	case 2:
		return "sorenson-h263"
	case 3:
		return "screen-video"
	case 4:
		return "vp6"
	case 5:
		return "vp6-alpha"
	case 6:
		return "screen-video-v2"
	case 7:
		return "avc/h264"
	case 12:
		return "hevc/h265"
	default:
		return "codec-" + strconv.Itoa(int(prefix[0]&15))
	}
}
