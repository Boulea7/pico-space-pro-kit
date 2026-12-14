package system

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/Boulea7/pico-space-pro-kit/internal/adb"
	"github.com/Boulea7/pico-space-pro-kit/internal/cli"
)

type apkVersion struct {
	Code string `json:"code"`
	Name string `json:"name,omitempty"`
}

type apkLauncher struct {
	Status    string `json:"status"`
	Component string `json:"component,omitempty"`
}

var apkClassName = regexp.MustCompile(`^\.?[[:alpha:]_$][[:alnum:]_.$]*$`)

func parseAPKUser(value string) (int, error) {
	id, err := strconv.ParseUint(value, 10, 31)
	if err != nil || strconv.FormatUint(id, 10) != value {
		return 0, cli.ValidationError("INVALID_ANDROID_USER", "Select a nonnegative Android user ID or current.")
	}
	return int(id), nil
}

func resolveAPKUser(ctx context.Context, client *adb.Client, user string) (int, error) {
	if user != "current" {
		return parseAPKUser(user)
	}
	result, err := client.ShellResult(ctx, "am get-current-user")
	if err != nil || result.Stderr != "" {
		return 0, apkReadError(result, err, "APK_USER_QUERY_FAILED", "Could not determine the foreground Android user.")
	}
	id, err := parseAPKUser(result.Stdout)
	if err != nil {
		return 0, cli.RuntimeError("APK_USER_QUERY_FAILED", "Android returned an invalid current user ID.", nil)
	}
	return id, nil
}

func installedAPKEntry(ctx context.Context, client *adb.Client, pkg, user string) (*apkVersion, *apkLauncher, error) {
	dump, err := client.ShellResult(ctx, "dumpsys package "+pkg)
	if err != nil || dump.Stderr != "" {
		return nil, nil, apkReadError(dump, err, "APK_VERSION_QUERY_FAILED", "Could not read the installed package version.")
	}
	version := installedPackageVersion(dump.Stdout, pkg)
	if version == nil {
		return nil, nil, apkReadError(dump, nil, "APK_VERSION_UNAVAILABLE", "Android did not report the installed package's version code.")
	}
	res, err := client.ShellResult(ctx, "cmd package resolve-activity --brief --user "+user+" -a android.intent.action.MAIN -c android.intent.category.LAUNCHER -p "+pkg)
	if res.Stderr == "" && (res.ExitCode == 0 || res.ExitCode == 1) && res.Stdout == "No activity found" {
		return version, &apkLauncher{Status: "absent"}, cli.ConflictError("APK_LAUNCHER_MISSING", "No MAIN/LAUNCHER activity resolved for this Android user.", "For a service-only APK, use the --package/--apk form to verify its bytes.")
	}
	if err != nil || res.Stderr != "" {
		return version, nil, apkReadError(res, err, "APK_LAUNCHER_QUERY_FAILED", "Android could not resolve the package's launcher.")
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		component := strings.TrimSpace(line)
		owner, class, ok := strings.Cut(component, "/")
		if ok && owner == pkg && apkClassName.MatchString(class) {
			return version, &apkLauncher{Status: "resolved", Component: component}, nil
		}
		if owner == "android" && (class == "com.android.internal.app.ResolverActivity" || class == ".ResolverActivity") {
			return version, &apkLauncher{Status: "system_chooser"}, cli.ConflictError("APK_LAUNCHER_AMBIGUOUS", "Android resolved a system chooser instead of a specific launcher component.", "Inspect this package's launcher activities for the selected user.")
		}
	}
	return version, nil, apkReadError(res, nil, "APK_LAUNCHER_UNRECOGNIZED", "Android did not return a launcher component owned by the package.")
}

// A filtered dumpsys can include a second, hidden copy of an updated system
// package. Read only the named package in the active Packages section.
func installedPackageVersion(dump, pkg string) *apkVersion {
	var v apkVersion
	active, matched := false, false
	for _, line := range strings.Split(dump, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "Packages:" {
			active, matched = true, false
			continue
		}
		if !active || trimmed == "" {
			continue
		}
		if len(line) > 0 && !unicode.IsSpace(rune(line[0])) {
			break
		}
		if strings.HasPrefix(trimmed, "Package [") {
			if matched {
				break
			}
			matched = strings.HasPrefix(trimmed, "Package ["+pkg+"]")
			continue
		}
		if !matched {
			continue
		}
		if rest, ok := strings.CutPrefix(trimmed, "versionCode="); ok {
			fields := strings.Fields(rest)
			if len(fields) > 0 {
				if _, err := strconv.ParseUint(fields[0], 10, 64); err == nil {
					v.Code = fields[0]
				}
			}
		}
		if rest, ok := strings.CutPrefix(trimmed, "versionName="); ok && rest != "null" && len(rest) <= 256 && strings.IndexFunc(rest, unicode.IsControl) < 0 {
			v.Name = rest
		}
	}
	if v.Code == "" {
		return nil
	}
	return &v
}
