package xr

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// OpenXRProbeResult is the structured payload for `spacepro xr openxr-probe`.
type OpenXRProbeResult struct {
	ActiveRuntimeManifest string              `json:"active_runtime_manifest,omitempty"`
	RuntimePackages       map[string]string   `json:"runtime_packages"`
	ExtensionCount        int                 `json:"extension_count"`
	Extensions            []string            `json:"extensions"`
	Categories            map[string][]string `json:"categories"`
	Filter                string              `json:"filter,omitempty"`
}

func newOpenXRProbeCmd(app *cli.App) *cobra.Command {
	var (
		filter string
		full   bool
	)
	cmd := &cobra.Command{
		Use:   "openxr-probe",
		Short: "Inspect PICO Space Pro OpenXR loader manifest, runtime package versions, and extensions",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, dev, err := adb.NewClient(app.Runner, app.DeviceSerial()).ResolveClient(ctx)
			if err != nil {
				return err
			}
			devInfo := adb.ToDeviceInfo(dev, "")
			app.SetLastDevice(devInfo)

			manifest, _ := client.Shell(ctx, `cat /vendor/etc/openxr/1/active_runtime.json 2>/dev/null || true`)
			pkgOut, _ := client.Shell(ctx, `for pkg in com.pico.xr.openxr_runtime com.pico.spatial.runtime com.pico.mrservice com.pico.xr.runtime.ext com.pico.guardian; do ver="$(dumpsys package "$pkg" 2>/dev/null | grep -m1 'versionName=' | sed 's/.*versionName=//' | tr -d '\r')"; printf '%s=%s\n' "$pkg" "${ver:-not_installed}"; done`)
			extOut, _ := client.Shell(ctx, `unzip -p /product/priv-app/XRRuntime/XRRuntime.apk "lib/arm64-v8a/libpxrruntime.so" 2>/dev/null | strings | grep -E "^XR_(KHR|EXT|EXTX|FB|META|ANDROID|BD|PICO|QCOM|MSFT|ML|EPIC|ALMALENCE)_[a-z][a-z0-9_]*$" | sort -u || true`)

			pkgs := map[string]string{}
			for _, line := range strings.Split(pkgOut, "\n") {
				if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok && k != "" {
					pkgs[k] = v
				}
			}

			var exts []string
			filterUpper := strings.ToUpper(strings.TrimSpace(filter))
			for _, line := range strings.Split(extOut, "\n") {
				e := strings.TrimSpace(line)
				if e == "" {
					continue
				}
				if filterUpper != "" && !strings.Contains(strings.ToUpper(e), filterUpper) {
					continue
				}
				exts = append(exts, e)
			}
			sort.Strings(exts)

			cats := categorizeExtensions(exts)
			res := OpenXRProbeResult{
				ActiveRuntimeManifest: manifest,
				RuntimePackages:       pkgs,
				ExtensionCount:        len(exts),
				Extensions:            exts,
				Categories:            cats,
				Filter:                filter,
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "OpenXR Runtime Probe", color)
				keys := make([]string, 0, len(res.RuntimePackages))
				for k := range res.RuntimePackages {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, k := range keys {
					cli.PrintKV(w, k, res.RuntimePackages[k])
				}
				cli.PrintKV(w, "Extensions Found", fmt.Sprintf("%d", res.ExtensionCount))
				catNames := []string{"passthrough_vst", "spatial_mesh_depth", "anchors_objects", "hand_eye_face_body", "spatial_ml_render"}
				rows := make([][]string, 0, len(catNames))
				for _, c := range catNames {
					list := res.Categories[c]
					sample := "(none)"
					if len(list) > 0 {
						n := min(3, len(list))
						sample = strings.Join(list[:n], ", ")
					}
					rows = append(rows, []string{c, fmt.Sprintf("%d", len(list)), sample})
				}
				cli.PrintTable(w, []string{"CATEGORY", "COUNT", "SAMPLE EXTENSIONS"}, rows)
				if full && len(res.Extensions) > 0 {
					fmt.Fprintln(w, "\nAll matched extensions:")
					for _, e := range res.Extensions {
						fmt.Fprintf(w, "  %s\n", e)
					}
				}
			})
		},
	}

	cmd.Flags().StringVar(&filter, "filter", "", "Filter extensions by substring (e.g. XR_PICO_)")
	cmd.Flags().BoolVar(&full, "full", false, "Print full list of extensions in human mode")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func categorizeExtensions(exts []string) map[string][]string {
	cats := map[string][]string{
		"passthrough_vst":    {},
		"spatial_mesh_depth": {},
		"anchors_objects":    {},
		"hand_eye_face_body": {},
		"spatial_ml_render":  {},
	}
	for _, e := range exts {
		switch {
		case strings.Contains(e, "passthrough") || strings.Contains(e, "seethrough") || strings.Contains(e, "vst") || strings.Contains(e, "camera_image"):
			cats["passthrough_vst"] = append(cats["passthrough_vst"], e)
		case strings.Contains(e, "depth") || strings.Contains(e, "mesh") || strings.Contains(e, "plane") || strings.Contains(e, "scene"):
			cats["spatial_mesh_depth"] = append(cats["spatial_mesh_depth"], e)
		case strings.Contains(e, "anchor") || strings.Contains(e, "persistence") || strings.Contains(e, "object_tracking") || strings.Contains(e, "image_tracking") || strings.Contains(e, "entity"):
			cats["anchors_objects"] = append(cats["anchors_objects"], e)
		case strings.Contains(e, "hand_") || strings.Contains(e, "eye_") || strings.Contains(e, "facial") || strings.Contains(e, "body_tracking") || strings.Contains(e, "ipd"):
			cats["hand_eye_face_body"] = append(cats["hand_eye_face_body"], e)
		case strings.Contains(e, "secure_mixed_reality") || strings.Contains(e, "readback_tensor") || strings.Contains(e, "foveation") || strings.Contains(e, "refresh_rate") || strings.Contains(e, "space_warp"):
			cats["spatial_ml_render"] = append(cats["spatial_ml_render"], e)
		}
	}
	return cats
}
