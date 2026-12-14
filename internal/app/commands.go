package app

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

func newListCmd(app *cli.App) *cobra.Command {
	var (
		thirdParty bool
		filter     string
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed packages with versionName, versionCode, and install time",
		Long: "Lists packages from `pm list packages` and enriches each row with version and " +
			"install/update times parsed from a single `dumpsys package` dump. " +
			"Use --third-party for `pm list packages -3` and --filter for a case-insensitive " +
			"name substring applied locally in Go; the filter is never forwarded to the " +
			"case-sensitive `pm list packages <filter>` positional argument.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			shellCmd := BuildPackageListShell(thirdParty)
			listOut, err := client.Shell(ctx, shellCmd)
			if err != nil {
				return err
			}
			names := ParsePackageList(listOut)

			dumpOut, err := client.Shell(ctx, "dumpsys package")
			if err != nil {
				return err
			}
			details := ParsePackageDump(dumpOut)

			filterLow := strings.ToLower(strings.TrimSpace(filter))
			rows := make([]Package, 0, len(names))
			for _, p := range names {
				if filterLow != "" && !strings.Contains(strings.ToLower(p.Name), filterLow) {
					continue
				}
				if d, ok := details[p.Name]; ok {
					p.VersionName = d.VersionName
					p.VersionCode = d.VersionCode
					p.InstallTime = d.FirstInstallTime
					p.LastUpdateTime = d.LastUpdateTime
					if p.APKPath == "" {
						p.APKPath = d.BaseAPKPath
					}
				}
				rows = append(rows, p)
			}

			res := ListResult{
				ThirdParty: thirdParty,
				Filter:     strings.TrimSpace(filter),
				Total:      len(rows),
				Packages:   rows,
			}
			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				title := "Installed Packages"
				if thirdParty {
					title += " (third-party)"
				}
				cli.PrintHeader(w, title, color)
				cli.PrintKV(w, "Matched", fmt.Sprintf("%d", res.Total))
				if res.Filter != "" {
					cli.PrintKV(w, "Filter", res.Filter)
				}
				rowsOut := make([][]string, 0, len(res.Packages))
				for _, p := range res.Packages {
					vc := "-"
					if p.VersionCode > 0 {
						vc = fmt.Sprintf("%d", p.VersionCode)
					}
					vn := p.VersionName
					if vn == "" {
						vn = "-"
					}
					it := p.InstallTime
					if it == "" {
						it = "-"
					}
					rowsOut = append(rowsOut, []string{p.Name, vn, vc, it})
				}
				cli.PrintTable(w, []string{"PACKAGE", "VERSION_NAME", "VERSION_CODE", "FIRST_INSTALL"}, rowsOut)
				cli.PrintHint(w, "Use `spacepro app info <pkg> --json` for permissions, launch activity, and APK size.", color)
			})
		},
	}

	cmd.Flags().BoolVar(&thirdParty, "third-party", false, "List only third-party packages (pm list packages -3)")
	cmd.Flags().StringVar(&filter, "filter", "", "Case-insensitive substring filter on package name")
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func newInfoCmd(app *cli.App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info <pkg>",
		Short: "Show version, permission grant state, launcher activity, and APK path/size for one package",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pkg := strings.TrimSpace(args[0])
			if err := validatePackageName(pkg); err != nil {
				return err
			}
			ctx := cmd.Context()
			client, devInfo, err := resolveAppClient(cmd, app)
			if err != nil {
				return err
			}

			detail, installed, err := queryPackageDetail(ctx, client, pkg)
			if err != nil {
				return err
			}
			if !installed {
				return cli.ValidationError("PACKAGE_NOT_INSTALLED", pkg+" is not installed for the current Android user.").
					WithRemediation("Check the package name with `spacepro app list --filter <substr>`.").
					WithNextCommands("spacepro app list --json")
			}

			res := AppInfoResult{
				Package:     pkg,
				Installed:   true,
				Detail:      &detail,
				Permissions: detail.Permissions,
			}

			if detail.BaseAPKPath != "" {
				lsOut, lsErr := client.Shell(ctx, "ls -l "+shellQuote(detail.BaseAPKPath))
				if lsErr == nil {
					if files := ParseLSLong(lsOut); len(files) > 0 {
						res.APKSizeBytes = files[0].Size
						res.APKModified = files[0].Modified
					}
				}
			}

			if activity, actErr := queryLaunchActivity(ctx, client, pkg); actErr == nil {
				res.MainActivity = activity
			}

			return app.WriteResult(cmd, devInfo, res, func(w io.Writer, color bool) {
				cli.PrintHeader(w, "App Info: "+pkg, color)
				cli.PrintKV(w, "Version", fmt.Sprintf("%s (code %d)", dashIfEmpty(detail.VersionName), detail.VersionCode))
				cli.PrintKV(w, "SDK", fmt.Sprintf("min=%d target=%d", detail.MinSDK, detail.TargetSDK))
				cli.PrintKV(w, "First install", dashIfEmpty(detail.FirstInstallTime))
				cli.PrintKV(w, "Last update", dashIfEmpty(detail.LastUpdateTime))
				cli.PrintKV(w, "Main activity", dashIfEmpty(res.MainActivity))
				cli.PrintKV(w, "Base APK", dashIfEmpty(detail.BaseAPKPath))
				if res.APKSizeBytes > 0 {
					cli.PrintKV(w, "APK size", fmt.Sprintf("%d bytes (%.2f MiB, %s)", res.APKSizeBytes, float64(res.APKSizeBytes)/1024/1024, res.APKModified))
				}
				if len(detail.APKPaths) > 1 {
					cli.PrintKV(w, "Split APKs", fmt.Sprintf("%d additional", len(detail.APKPaths)-1))
				}
				granted, denied := 0, 0
				permRows := make([][]string, 0, len(res.Permissions))
				for _, p := range res.Permissions {
					if p.Granted {
						granted++
					} else {
						denied++
					}
					badge := "OK"
					if !p.Granted {
						badge = "WARN"
					}
					permRows = append(permRows, []string{cli.Badge(badge, color), p.Section, p.Name})
				}
				cli.PrintKV(w, "Permissions", fmt.Sprintf("%d granted, %d not granted", granted, denied))
				if len(permRows) > 0 {
					cli.PrintTable(w, []string{"STATE", "SECTION", "PERMISSION"}, permRows)
				}
			})
		},
	}
	cli.AnnotateReadOnly(cmd)
	return cmd
}

func dashIfEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(unknown)"
	}
	return s
}
