package cast

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

const (
	flvCheckTimeout = 4 * time.Second
	flvCheckBytes   = 2 << 20
)

type flvCheckResult struct {
	Source      string `json:"source"`
	Status      string `json:"status"`
	HTTPStatus  int    `json:"http_status,omitempty"`
	ValidHeader bool   `json:"valid_flv_header"`
	BytesRead   int64  `json:"bytes_read"`
}

func newFLVCheckCmd(app *cli.App, hooks Hooks) *cobra.Command {
	var idleURL, sample string
	cmd := &cobra.Command{
		Use:   "flv-check",
		Short: "Check an idle HTTP source or existing FLV sample for a complete coded video tag",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if (idleURL == "") == (sample == "") {
				return cli.ValidationError("FLV_CHECK_SOURCE", "Choose one source: --idle-url for an unused HTTP stream, or --sample for an existing local FLV file.")
			}
			report := flvCheckResult{Source: "sample", Status: "not_checked"}
			if idleURL != "" {
				u, err := url.Parse(idleURL)
				if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
					return cli.ValidationError("FLV_CHECK_URL", "Expected an absolute HTTP or HTTPS media URL.")
				}
				report.Source = "http"
			}
			if !app.Options.DryRun {
				ctx, cancel := context.WithTimeout(cmd.Context(), flvCheckTimeout)
				defer cancel()
				if idleURL != "" {
					report.checkHTTP(ctx, hooks.httpClient(), idleURL)
				} else if err := report.checkSample(ctx, sample); err != nil {
					return err
				}
			}
			render := func(w io.Writer, color bool) {
				cli.PrintHeader(w, "PicoCast media check", color)
				if report.HTTPStatus != 0 {
					cli.PrintKV(w, "HTTP", fmt.Sprint(report.HTTPStatus))
				}
				if report.ValidHeader {
					cli.PrintKV(w, "FLV header", "valid")
				}
				cli.PrintKV(w, "Media", strings.ReplaceAll(report.Status, "_", " "))
				cli.PrintKV(w, "Bytes read", fmt.Sprint(report.BytesRead))
			}
			if !app.Options.DryRun && report.Status != "video_packet" {
				err := cli.RuntimeError("FLV_VIDEO_UNCONFIRMED", "The probe did not find a complete coded video tag within its limits.", nil)
				return app.WriteFailedResult(cmd, nil, report, err, render)
			}
			return app.WriteResult(cmd, nil, report, render)
		},
	}
	cmd.Flags().StringVar(&idleURL, "idle-url", "", "Media URL with no active viewer; issue one bounded GET")
	cmd.Flags().StringVar(&sample, "sample", "", "Read an existing local FLV file without opening a stream")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func (r *flvCheckResult) checkHTTP(ctx context.Context, client *http.Client, target string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		r.Status = "request_failed"
		return
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Close = true
	// An idle media URL may redirect to a session page. Report its own status.
	oneRequest := &http.Client{
		Transport:     client.Transport,
		Timeout:       client.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := oneRequest.Do(req)
	if err != nil {
		r.Status = flvReadFailure(ctx, err, "request_failed")
		return
	}
	defer resp.Body.Close()
	r.HTTPStatus = resp.StatusCode
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		r.Status = "http_error"
		return
	}
	r.checkBody(ctx, resp.Body)
}

func (r *flvCheckResult) checkSample(ctx context.Context, path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return cli.RuntimeError("FLV_SAMPLE_READ", "Could not access the FLV sample.", err)
	}
	if !info.Mode().IsRegular() {
		return cli.ValidationError("FLV_SAMPLE_TYPE", "Choose an existing regular FLV file.")
	}
	f, err := os.Open(path)
	if err != nil {
		return cli.RuntimeError("FLV_SAMPLE_READ", "Could not open the FLV sample.", err)
	}
	defer f.Close()
	stop := context.AfterFunc(ctx, func() { _ = f.Close() })
	defer stop()
	r.checkBody(ctx, f)
	return nil
}

func flvReadFailure(ctx context.Context, err error, fallback string) string {
	var netErr net.Error
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()):
		return "timeout"
	case errors.Is(ctx.Err(), context.Canceled):
		return "canceled"
	default:
		return fallback
	}
}

func (r *flvCheckResult) checkBody(ctx context.Context, body io.Reader) {
	limited := &io.LimitedReader{R: body, N: flvCheckBytes}
	status, err := r.scanFLV(limited)
	r.BytesRead = flvCheckBytes - limited.N
	r.Status = status
	if limited.N == 0 && (err != nil || status == "no_video_packet") {
		r.Status = "byte_limit"
	} else if err != nil {
		fallback := "read_failed"
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			fallback = "incomplete_flv"
		}
		r.Status = flvReadFailure(ctx, err, fallback)
	}
}

// scanFLV validates tag boundaries and discards the payload. A codec sequence
// header, end marker or partial video tag is insufficient evidence of video.
func (report *flvCheckResult) scanFLV(r io.Reader) (string, error) {
	var header [9]byte
	if _, err := io.ReadFull(r, header[:3]); err != nil {
		return "", err
	}
	if string(header[:3]) != "FLV" {
		return "not_flv", nil
	}
	if _, err := io.ReadFull(r, header[3:]); err != nil {
		return "", err
	}
	offset := binary.BigEndian.Uint32(header[5:])
	if header[3] != 1 || header[4]&^byte(5) != 0 || offset < 9 {
		return "invalid_flv", nil
	}
	if _, err := io.CopyN(io.Discard, r, int64(offset)-9); err != nil {
		return "", err
	}
	var prev [4]byte
	if _, err := io.ReadFull(r, prev[:]); err != nil {
		return "", err
	}
	if binary.BigEndian.Uint32(prev[:]) != 0 {
		return "invalid_flv", nil
	}
	report.ValidHeader = true
	var tag [11]byte
	var prefix [8]byte
	for {
		if _, err := io.ReadFull(r, tag[:]); err != nil {
			if err == io.EOF {
				return "no_video_packet", nil
			}
			return "", err
		}
		dataSize := int64(tag[1])<<16 | int64(tag[2])<<8 | int64(tag[3])
		if tag[0]&0xc0 != 0 || tag[8] != 0 || tag[9] != 0 || tag[10] != 0 {
			return "invalid_flv", nil
		}
		remaining := dataSize
		coded := false
		if tag[0] == 9 && dataSize > 0 {
			n := min(int64(len(prefix)), dataSize)
			if _, err := io.ReadFull(r, prefix[:n]); err != nil {
				return "", err
			}
			coded = codedFLVVideo(prefix[:n], dataSize)
			remaining -= n
		}
		if _, err := io.CopyN(io.Discard, r, remaining); err != nil {
			return "", err
		}
		if _, err := io.ReadFull(r, prev[:]); err != nil {
			return "", err
		}
		if binary.BigEndian.Uint32(prev[:]) != uint32(11+dataSize) {
			return "invalid_flv", nil
		}
		if coded {
			return "video_packet", nil
		}
	}
}

func codedFLVVideo(prefix []byte, size int64) bool {
	frame := (prefix[0] >> 4) & 7
	if frame < 1 || frame > 4 {
		return false
	}
	code := prefix[0] & 15
	if prefix[0]&0x80 != 0 {
		// Enhanced FLV: packet type + FourCC, with a composition time in
		// CodedFrames for AVC/HEVC/VVC. CodedFramesX has no composition time.
		if len(prefix) < 5 {
			return false
		}
		switch string(prefix[1:5]) {
		case "avc1", "hvc1", "vvc1":
			return (code == 1 && size > 8) || (code == 3 && size > 5)
		case "av01", "vp09":
			return (code == 1 || code == 3) && size > 5
		}
		return false
	}
	switch code {
	case 7, 12: // AVC and legacy HEVC use a packet type and composition time.
		return size > 5 && prefix[1] == 1
	case 2, 3, 4, 5, 6: // Legacy FLV codecs carry coded data directly.
		return size > 1
	}
	return false
}
