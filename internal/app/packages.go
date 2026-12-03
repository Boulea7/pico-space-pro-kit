package app

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

// Package is one row of `spacepro app list`.
type Package struct {
	Name           string `json:"package"`
	VersionName    string `json:"version_name,omitempty"`
	VersionCode    int64  `json:"version_code,omitempty"`
	InstallTime    string `json:"install_time,omitempty"` // firstInstallTime
	LastUpdateTime string `json:"last_update_time,omitempty"`
	APKPath        string `json:"apk_path,omitempty"`
}

// PermissionState is one declared/runtime permission and its grant state.
type PermissionState struct {
	Name    string `json:"permission"`
	Granted bool   `json:"granted"`
	Section string `json:"section"` // install | runtime
}

// PackageDetail is the parsed `dumpsys package <pkg>` + `pm path` view.
type PackageDetail struct {
	Name             string            `json:"package"`
	Installed        bool              `json:"installed"`
	VersionName      string            `json:"version_name,omitempty"`
	VersionCode      int64             `json:"version_code,omitempty"`
	MinSDK           int               `json:"min_sdk,omitempty"`
	TargetSDK        int               `json:"target_sdk,omitempty"`
	FirstInstallTime string            `json:"first_install_time,omitempty"`
	LastUpdateTime   string            `json:"last_update_time,omitempty"`
	CodePath         string            `json:"code_path,omitempty"`
	BaseAPKPath      string            `json:"base_apk_path,omitempty"`
	APKPaths         []string          `json:"apk_paths,omitempty"`
	Stopped          bool              `json:"stopped"`
	Debuggable       bool              `json:"debuggable,omitempty"`
	Permissions      []PermissionState `json:"permissions"`
}

// ListResult is the structured payload for `spacepro app list`.
type ListResult struct {
	ThirdParty bool      `json:"third_party"`
	Filter     string    `json:"filter,omitempty"`
	Total      int       `json:"total"`
	Packages   []Package `json:"packages"`
}

// AppInfoResult is the structured payload for `spacepro app info <pkg>`.
type AppInfoResult struct {
	Package      string            `json:"package"`
	Installed    bool              `json:"installed"`
	Detail       *PackageDetail    `json:"detail,omitempty"`
	MainActivity string            `json:"main_activity,omitempty"`
	APKSizeBytes int64             `json:"apk_size_bytes,omitempty"`
	APKModified  string            `json:"apk_modified,omitempty"`
	Permissions  []PermissionState `json:"permissions"`
}

var (
	pkgListLineRe    = regexp.MustCompile(`^package:(?:(.+)=)?([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)*)$`)
	pkgBlockRe       = regexp.MustCompile(`^Package \[([^\]]+)\]`)
	versionCodeRe    = regexp.MustCompile(`versionCode=(\d+)`)
	minSDKRe         = regexp.MustCompile(`minSdk=(\d+)`)
	targetSDKRe      = regexp.MustCompile(`targetSdk=(\d+)`)
	grantLineRe      = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+): granted=(true|false)`)
	userStateRe      = regexp.MustCompile(`\b(installed|stopped)=(true|false)\b`)
	componentLineRe  = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+/[A-Za-z0-9_.$]+)$`)
	componentValidRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z][A-Za-z0-9_]*)+/[A-Za-z0-9_.$]+$`)
)

// BuildPackageListShell builds the `pm list packages` shell fragment.
// thirdParty adds -3 (third-party packages only). The --filter substring is
// intentionally NOT forwarded to pm: pm's positional filter is case-sensitive,
// while the command contract promises case-insensitive matching. Filtering is
// done Go-side in newListCmd after ParsePackageList.
func BuildPackageListShell(thirdParty bool) string {
	var b strings.Builder
	b.WriteString("pm list packages")
	if thirdParty {
		b.WriteString(" -3")
	}
	return b.String()
}

// ComposeComponent combines an APK badging `launchable-activity` class name
// (the aapt2 field is an Activity class, never a `pkg/class` component) with
// the APK package id into a valid Android component. Accepted class shapes:
//   - already a component (`pkg/Class`): validated and returned verbatim;
//   - `.RelativeClass`: `pkg` + class (e.g. `pkg/.MainActivity`);
//   - a dotted fully-qualified class different from pkg (aapt2 common shape,
//     e.g. `persona.spacepro.platform.LaunchActivity` with
//     `com.example.persona.spacepro`): `pkg` + "/" + class (no inserted `/.`);
//   - a short unqualified class (`MainActivity`): `pkg` + "/." + class.
//
// It returns "" when the result is not a legal component; callers then mark
// the launch step as resolved-after-install instead of emitting an empty `-n`.
func ComposeComponent(pkg, launchClass string) string {
	class := strings.TrimSpace(launchClass)
	if class == "" || strings.TrimSpace(pkg) == "" {
		return ""
	}
	var component string
	switch {
	case strings.Contains(class, "/"):
		component = class
	case strings.HasPrefix(class, "."):
		component = strings.TrimSpace(pkg) + "/" + class
	case strings.Contains(class, ".") && class != strings.TrimSpace(pkg):
		component = strings.TrimSpace(pkg) + "/" + class
	default:
		component = strings.TrimSpace(pkg) + "/." + class
	}
	if componentValidRe.MatchString(component) {
		return component
	}
	return ""
}

// ParsePackageList parses `pm list packages` output. It accepts plain lines
// (`package:com.example.app`), `-f` lines (`package:/path/base.apk=com.example.app`),
// and the identical line shape produced by -s/-3/-u filtered invocations.
func ParsePackageList(output string) []Package {
	var out []Package
	for _, raw := range strings.Split(strings.ReplaceAll(output, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		m := pkgListLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		p := Package{Name: m[2]}
		if m[1] != "" {
			p.APKPath = m[1]
		}
		out = append(out, p)
	}
	if out == nil {
		out = []Package{}
	}
	return out
}

// cleanDumpValue normalizes literal null/<null> dump values to empty strings.
func cleanDumpValue(s string) string {
	s = strings.TrimSpace(s)
	if s == "null" || s == "<null>" {
		return ""
	}
	return s
}

// ParsePackageDump parses a full `dumpsys package` dump into per-package details.
func ParsePackageDump(output string) map[string]PackageDetail {
	result := map[string]PackageDetail{}
	var current *PackageDetail
	section := ""

	flush := func() {
		if current != nil && current.Name != "" {
			if current.Permissions == nil {
				current.Permissions = []PermissionState{}
			}
			result[current.Name] = *current
		}
	}

	for _, raw := range strings.Split(strings.ReplaceAll(output, "\r", ""), "\n") {
		line := strings.TrimRight(raw, "\n")
		trimmed := strings.TrimSpace(line)

		if m := pkgBlockRe.FindStringSubmatch(trimmed); m != nil {
			flush()
			name := strings.TrimSpace(m[1])
			d := PackageDetail{Name: name, Installed: true, Permissions: []PermissionState{}}
			current = &d
			section = ""
			continue
		}
		if current == nil {
			continue
		}

		switch {
		case strings.HasSuffix(trimmed, "permissions:") && (strings.HasPrefix(trimmed, "install permissions") || strings.HasPrefix(trimmed, "runtime permissions")):
			if strings.HasPrefix(trimmed, "runtime") {
				section = "runtime"
			} else {
				section = "install"
			}
		case strings.HasPrefix(trimmed, "codePath="):
			current.CodePath = strings.TrimSpace(strings.TrimPrefix(trimmed, "codePath="))
		case strings.HasPrefix(trimmed, "versionName="):
			current.VersionName = cleanDumpValue(strings.TrimPrefix(trimmed, "versionName="))
		case strings.HasPrefix(trimmed, "lastUpdateTime="):
			current.LastUpdateTime = strings.TrimSpace(strings.TrimPrefix(trimmed, "lastUpdateTime="))
		case strings.HasPrefix(trimmed, "firstInstallTime="):
			current.FirstInstallTime = strings.TrimSpace(strings.TrimPrefix(trimmed, "firstInstallTime="))
		case strings.Contains(trimmed, "versionCode="):
			if m := versionCodeRe.FindStringSubmatch(trimmed); m != nil {
				current.VersionCode, _ = strconv.ParseInt(m[1], 10, 64)
			}
			if m := minSDKRe.FindStringSubmatch(trimmed); m != nil {
				current.MinSDK, _ = strconv.Atoi(m[1])
			}
			if m := targetSDKRe.FindStringSubmatch(trimmed); m != nil {
				current.TargetSDK, _ = strconv.Atoi(m[1])
			}
		}

		if strings.Contains(trimmed, "pkgFlags=[") && strings.Contains(trimmed, "DEBUGGABLE") {
			current.Debuggable = true
		}

		if strings.HasPrefix(trimmed, "User ") {
			for _, m := range userStateRe.FindAllStringSubmatch(trimmed, -1) {
				switch m[1] {
				case "installed":
					current.Installed = m[2] == "true"
				case "stopped":
					current.Stopped = m[2] == "true"
				}
			}
		}

		if section != "" {
			if m := grantLineRe.FindStringSubmatch(trimmed); m != nil {
				current.Permissions = append(current.Permissions, PermissionState{
					Name:    m[1],
					Granted: m[2] == "true",
					Section: section,
				})
			}
		}
	}
	flush()
	return result
}

// ParseResolveActivity extracts the `pkg/.Activity` component from
// `cmd package resolve-activity --brief <pkg>` output.
func ParseResolveActivity(output string) string {
	for _, raw := range strings.Split(strings.ReplaceAll(output, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if m := componentLineRe.FindStringSubmatch(line); m != nil {
			return m[1]
		}
	}
	return ""
}

// LSFile is one parsed `ls -l` entry.
type LSFile struct {
	Path     string `json:"path"`
	Size     int64  `json:"size_bytes"`
	Modified string `json:"modified,omitempty"`
}

var lsLineRe = regexp.MustCompile(`^([-dlbcsp][rwxstST-]{9})\s+(\d+)\s+(\S+)\s+(\S+)\s+(\d+)\s+(.+?)\s+(/\S.*)$`)

// ParseLSLong parses toybox `ls -l` output lines.
func ParseLSLong(output string) []LSFile {
	var out []LSFile
	for _, raw := range strings.Split(strings.ReplaceAll(output, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "total ") {
			continue
		}
		m := lsLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		size, _ := strconv.ParseInt(m[5], 10, 64)
		out = append(out, LSFile{Path: m[7], Size: size, Modified: strings.TrimSpace(m[6])})
	}
	if out == nil {
		out = []LSFile{}
	}
	return out
}

// NormalizeComponent turns a user-supplied activity into a `pkg/activity`
// component. Accepted forms: `pkg/.MainActivity` (verbatim with slash),
// `.MainActivity` and `MainActivity` (relative to pkg -> `pkg/.MainActivity`),
// or a dotted relative class such as `platform.LaunchActivity`.
func NormalizeComponent(pkg, activity string) (string, error) {
	a := strings.TrimSpace(activity)
	if a == "" {
		return "", cli.ValidationError("INVALID_ACTIVITY", "Activity name cannot be empty.")
	}
	var component string
	if strings.Contains(a, "/") {
		component = a
	} else if strings.HasPrefix(a, ".") {
		component = pkg + "/" + a
	} else {
		component = pkg + "/." + a
	}
	if !componentValidRe.MatchString(component) {
		return "", cli.ValidationError("INVALID_ACTIVITY", "Activity component is not a valid Android component: "+activity)
	}
	return component, nil
}

// queryPMPaths returns the installed APK paths for pkg (base first, then splits).
// A missing package yields an empty slice with nil error (pm path exits 1 with
// no output on Android).
func queryPMPaths(ctx context.Context, client *adb.Client, pkg string) ([]string, error) {
	res, err := client.ShellResult(ctx, "pm path "+pkg)
	if res.ExitCode == 1 && strings.TrimSpace(res.Stdout) == "" && strings.TrimSpace(res.Stderr) == "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, line := range strings.Split(res.Stdout, "\n") {
		if p, ok := strings.CutPrefix(strings.TrimSpace(line), "package:"); ok {
			p = strings.TrimSpace(p)
			if p != "" {
				paths = append(paths, p)
			}
		}
	}
	return paths, nil
}

// queryPackageDetail reads pm path + dumpsys for one package.
func queryPackageDetail(ctx context.Context, client *adb.Client, pkg string) (PackageDetail, bool, error) {
	paths, err := queryPMPaths(ctx, client, pkg)
	if err != nil {
		return PackageDetail{}, false, err
	}
	if len(paths) == 0 {
		return PackageDetail{Name: pkg, Installed: false, Permissions: []PermissionState{}}, false, nil
	}
	out, err := client.Shell(ctx, "dumpsys package "+pkg)
	if err != nil {
		return PackageDetail{Name: pkg, Installed: true, APKPaths: paths, BaseAPKPath: paths[0]}, true, err
	}
	details := ParsePackageDump(out)
	d, ok := details[pkg]
	if !ok {
		d = PackageDetail{Name: pkg, Installed: true, Permissions: []PermissionState{}}
	}
	d.Installed = true
	d.APKPaths = paths
	d.BaseAPKPath = paths[0]
	return d, true, nil
}

// queryLaunchActivity resolves the default launcher component for pkg.
func queryLaunchActivity(ctx context.Context, client *adb.Client, pkg string) (string, error) {
	out, err := client.Shell(ctx, "cmd package resolve-activity --brief "+pkg)
	if err != nil {
		return "", err
	}
	return ParseResolveActivity(out), nil
}

// permissionGrantMap indexes parsed permission states by name.
func permissionGrantMap(d PackageDetail) map[string]bool {
	m := map[string]bool{}
	for _, p := range d.Permissions {
		m[p.Name] = p.Granted
	}
	return m
}
