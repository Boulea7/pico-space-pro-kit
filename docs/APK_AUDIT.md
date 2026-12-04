# APK Audit & Prefix Compare

`spacepro system apk-audit` and `spacepro system apk-compare` turn the manual
QA delivery checklist (aapt2 badging, apksigner certificates, zipalign, ELF
16 KB alignment, ZIP integrity, `packages.json` reconciliation, and per-prefix
file hashing) into deterministic, envelope-backed CLI commands. Both are
read-only, safety tier `safe`, and are exposed as MCP tools
`spacepro_system_apk_audit` and `spacepro_system_apk_compare` in the default
`mcp serve --readonly` set.

These commands target **every build/delivery round**. They complement, rather
than replace:

- `spacepro system verify-apk` — the fast local-vs-installed base APK SHA-256
  check with matched `--package`/`--apk` pairs.
- `spacepro system preflight --apk` — the PICO Store / Space Program gate
  (arm64-v8a-only ABI and 16 KB ELF) plus icon/poster checks.
- [`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md) — store packaging
  rules and the broader release checklist.

## `system apk-audit`

```bash
# Full host-side audit of one build (metadata + signer + alignment + integrity)
spacepro system apk-audit ./app-release.apk --check-signer --json

# Audit a delivery ZIP: entry hashes + packages.json / SHA256SUMS reconciliation.
# --expect-package is asserted against the package IDs declared in packages.json
# (fail-closed when packages.json is absent or invalid).
spacepro system apk-audit ./delivery-bundle.zip --expect-package org.example.app --json

# Batch a base APK plus its split APKs and compare the whole installed package
# read-only. pm path is queried once per unique package; every returned device
# path (base + splits) is hashed and matched role-by-role (base<->base,
# split<->split via the badging split='...' marker / file name).
spacepro system apk-audit --apk app.apk --apk split_config.arm64_v8a.apk \
  --match-installed -s <serial> --ndjson

# Assert the whole-file digest from CI (one digest applies to EVERY input;
# use one invocation per artifact when base and splits have different bytes)
spacepro system apk-audit ./app-release.apk --expect-sha256 <64-hex> --json

# Persist the full report next to the build (also written when device matching aborts)
spacepro system apk-audit ./app-release.apk --check-signer --out verified-apks.json --json
```

Positional paths and repeated `--apk` flags are merged, so both
`spacepro system apk-audit a.apk b.zip` and `--apk a.apk --apk b.zip` work.
ZIP entry names are normalized (`\` -> `/`, leading `/` and `./` removed,
`path.Clean`), so archives created with `zip -r bundle.zip .` (which contain
`./packages.json` and `./lib/...`) are recognized exactly like bare names.

### Checks and receipt fields

Each artifact receipt contains:

| Field | Source | Meaning |
| :--- | :--- | :--- |
| `file`, `bytes`, `sha256` | Go `crypto/sha256` | Whole-file size and digest |
| `kind` | ZIP layout | `apk` (has `AndroidManifest.xml`) or `zip` (delivery bundle) |
| `package`, `split`, `version_name`, `version_code`, `min_sdk`, `target_sdk`, `label`, `launcher_activity`, `abis` | `aapt2 dump badging` (legacy `aapt` output also parsed; label accepts both `application-label:'...'` and the build-tools 37 `application: label='...'` line) | Build identity and launch surface; `split` is the `split='...'` marker for split APKs and empty for the base APK |
| `signer` | `apksigner verify --verbose --print-certs` (only with `--check-signer`) | `scheme_v2`/`scheme_v3`/`scheme_v3_1`, normalized `cert_sha256` (no colons), `cert_dn` |
| `zipalign_16k` | `zipalign -c -P 16 4 <apk>` | 4-byte entry alignment plus 16 KiB `.so` page alignment |
| `elf_page_align` | Go `debug/elf` over every `lib/<abi>/*.so` | Every `PT_LOAD` must have `p_align >= 0x4000`; corrupt ELFs are listed separately (names normalized) |
| `archive_integrity` | `archive/zip` full read + CRC verification of every entry | `entries` count and any read/checksum failure |
| `zip_entries` | ZIP scan | Entry-level `{name, bytes, sha256, method}` for delivery ZIPs (names normalized) |
| `packages_json`, `sha256sums` | Manifest parsing | Declared-vs-actual digest reconciliation (`ok`/`mismatch`/`invalid`); `packages_json.package_ids` lists the declared package IDs used by `--expect-package` on ZIPs |
| `installed_on_device` | read-only adb with `--match-installed` | `{package, status, version_code, local_sha256, device_sha256, device_path, match, error}`; status is `matched`/`mismatch`/`not_installed`/`query_failed`/`skip` |

Every assertion is also mirrored in `checks[]` with stable IDs
(`archive_integrity`, `apk_badging`, `apk_abi`, `apk_elf_16kb`,
`zipalign_16k`, `apk_signer`, `packages_json`, `sha256sums`,
`expect_package`, `expect_sha256`, `installed_match`) and status
`ok` / `warn` / `fail` / `skip`.

### Toolchain resolution

Build-tools are resolved automatically, in root precedence order:

1. `$ANDROID_HOME` then `$ANDROID_SDK_ROOT`;
2. the platform-default SDK roots `~/Library/Android/sdk` (macOS) and
   `~/Android/Sdk` (Linux), matching the root discovery used by the
   FlClash picker;
3. `aapt2` / `apksigner` / `zipalign` on `PATH` via the runner's `LookPath`.

Within the first root that contains versioned `build-tools`, the newest
semantic version is selected first (e.g. `37.0.0` before `35.0.0`); a tool
binary missing from that directory still falls back to `PATH` per tool.

When a tool cannot be resolved, its check is recorded as `skipped` with a
remediation note — missing tooling never turns into a false audit failure.
`apksigner` is invoked with
`JAVA_TOOL_OPTIONS=--enable-native-access=ALL-UNNAMED` to suppress the JNA
restricted-access warning on newer JDKs. The parser accepts both the classic
`Signer #1 certificate ...` lines and the build-tools 37+
`V3.0 Signer: certificate ...` prefixes.

### Device comparison safety and split APKs

`--match-installed` only runs read-only shell commands through the injectable
runner: `pm path --user current <pkg>`, `dumpsys package <pkg>` (versionCode),
and `sha256sum < '<path>'` on the device — no `adb pull` of large APKs and
no install/start/settings writes. Single-quote paths are escaped with the
same `'\''` convention as `system verify-apk`.

A batch may contain several artifacts sharing one package ID (the documented
base + `split_config.*.apk` pair). The device is therefore queried **once per
unique package**: one `pm path` lists the base `sourceDir` first and every
`splitSourceDir` afterwards; `dumpsys` runs once; every returned path is
hashed; and the path list is queried a second time to detect a concurrent
package replacement (`APK_INSTALL_CHANGED`, exit 5). Each local artifact is
then matched role-by-role:

- The base artifact (badging has no `split='...'`) is compared against the
  first `pm path` line (the base path).
- A split artifact (badging `split='config.arm64_v8a'`) is mapped to its
  device split path by exact local file basename, then by the split marker as
  a substring of the device basename (`split_config.arm64_v8a.apk` contains
  `config.arm64_v8a`). Its whole-file digest is compared with that path's
  digest.
- If a split cannot be mapped unambiguously, its `installed_match` check is
  recorded as `skip` with an explicit summary (and
  `installed_on_device.status="skip"`); it is **not** reported as a mismatch
  and does not fail the gate.
- Delivery ZIP receipts receive an explicit `installed_match=skip` check
  ("Delivery ZIPs are not device-matched; audit the contained APKs
  individually") instead of being silently ignored. An APK whose badging
  yielded no package ID (aapt2 missing/failed) is likewise skipped explicitly.

The `--out` report is written and the `expect_*` checks are attached on every
terminal path, including device-resolution/transport aborts, so an agent that
scripts the artifact path still finds the report file.

### Exit codes and error codes

There are two layers of error codes; agent consumers should branch on the
Envelope-level `error.code` / process exit code first and inspect
`data.artifacts[].error.code` for per-artifact detail.

**Envelope-level process result (what the shell exit code and top-level
`error.code` report):**

| Exit | Envelope `error.code` | Meaning |
| :---: | :--- | :--- |
| `0` | — | Every receipt passed (skipped checks do not fail) |
| `2` | `APK_AUDIT_FAILED` | One or more audit assertions failed (alignment, signer, integrity, expectation, installed mismatch, manifest reconciliation). This is the gate for receipt-level failures such as `APK_AUDIT_HASH_FAILED` on one input |
| `2` | `APK_AUDIT_NO_INPUTS`, `APK_AUDIT_BAD_EXPECT_SHA256`, `INVALID_PACKAGE_NAME`, `APK_AUDIT_FILE_NOT_FOUND`, `APK_AUDIT_FILE_NOT_REGULAR` | Input/contract validation before any subprocess or adb call |
| `3` | `ADB_NOT_FOUND`, `NO_DEVICE`, `DEVICE_NOT_FOUND`, `DEVICE_OFFLINE` | Selected device cannot be resolved or the ADB transport is unreachable/closed |
| `4` | `ADB_UNAUTHORIZED`, `APK_READ_DENIED` | Device shell denied or ADB authorization missing |
| `5` | `APK_INSTALL_CHANGED` | Installed APK paths changed mid-comparison |
| `1` | `APK_AUDIT_OUT_FAILED` | The `--out` report file could not be encoded/written (a real top-level runtime error) |
| `1` | `APK_PATH_QUERY_FAILED`, `APK_HASH_FAILED`, `INVALID_DEVICE_DIGEST`, `ADB_SHELL_FAILED` | Device read failures that are not classified as offline/auth/conflict; the first such abort is returned as the top-level error after the report is finalized and `--out` is written |

Classified device errors keep their exit code even when they originate inside
the per-package match: transport closure maps to `DEVICE_OFFLINE` (exit 3),
permission/security exceptions to `APK_READ_DENIED`/`ADB_UNAUTHORIZED`
(exit 4), and path drift to `APK_INSTALL_CHANGED` (exit 5).

**Per-receipt codes (`data.artifacts[].error.code`, with the same detail
shape):**

| Receipt code | Where it is recorded | Process outcome |
| :--- | :--- | :--- |
| `APK_AUDIT_HASH_FAILED` | `artifacts[i].error` plus a `file_hash=fail` check when a path passes `stat` but cannot be opened/hashed | The receipt fails; the batch gate returns exit `2` with envelope code `APK_AUDIT_FAILED` (not exit 1) |
| `APK_AUDIT_HASH_FAILED`-style scan/open errors | `archive_integrity=fail` / receipt `error` for unreadable ZIP members | Same gate exit `2` |
| `INVALID_PACKAGE_NAME` | `installed_on_device.error` + `installed_match=fail` for badging package IDs that fail the shell-fragment charset check | Gate exit `2` (`APK_AUDIT_FAILED`) |
| `PACKAGE_NOT_INSTALLED` | `installed_on_device.status="not_installed"` + `installed_match=fail` | Gate exit `2` |
| `APK_PATH_QUERY_FAILED`, `APK_HASH_FAILED`, `INVALID_DEVICE_DIGEST` | `installed_on_device.error` on the affected group's receipts; the first classified/non-classified abort also becomes the Envelope error (see table above) | Exit `1` for plain runtime reads; `3`/`4`/`5` when classified |
| `APK_INSTALL_CHANGED` | `installed_on_device.error` on the group receipt | Envelope exit `5` |

`APK_TOOL_MISSING` exists as a defensive code inside the tool-runner's
empty-executable branch, but it cannot surface from `apk-audit`: every caller
resolves `aapt2`/`apksigner`/`zipalign` first and records a `skip` check when
the path is empty (and discards the runner error). Missing build-tools never
affect the exit code.

The structured report (including per-artifact receipts and the finalized
`expect_*` checks) is always returned in the single Envelope, even when the
command exits non-zero; with `--out` the same report is persisted to the
requested file on every terminal path.

## `system apk-compare`

```bash
# Compare the shared web assets and native libraries between two builds
spacepro system apk-compare app-buffin-7.apk app-buffin-32.apk \
  --prefix assets/spatial-web --prefix lib --json

# Compare a delivery ZIP against a reference ZIP over every entry
spacepro system apk-compare delivery-a.zip delivery-b.zip --ndjson
```

`--prefix` is repeatable and boundary-aware: `--prefix lib` matches
`lib/arm64-v8a/libcore.so` but not `library/x.so`; `--prefix assets/spatial-web`
matches the directory tree. Entry names are normalized before matching, so
`./lib/...` members from `zip -r .` are matched by `--prefix lib`. With no
`--prefix`, the whole archives are compared. For every matched entry the
command hashes the decompressed bytes in both archives and classifies them as
`same`, `changed`, `only_a`, or `only_b`.

The report contains counts (`same_count`, `changed_count`,
`only_in_a_count`, `only_in_b_count`, `difference_count`) and
`differences[]`, the first four differences sorted by name (the spec's
"list the first 4 differing files" contract). `prefixes` and `differences`
always serialize as JSON arrays (`[]` when empty, never `null`). Identical
selected content exits `0`; any difference exits `1` with
`error.code=APK_CONTENT_MISMATCH`. Missing files or non-ZIP inputs exit `2`
(`APK_COMPARE_FILE_NOT_FOUND`, `APK_COMPARE_NOT_ARCHIVE`). An explicit
`--prefix` that matches no entry in either archive (typo, renamed directory
drift, or a leading slash such as `--prefix /lib`) exits `2` with
`error.code=APK_COMPARE_NO_MATCHED_ENTRIES` and a message naming the
prefixes — a zero-selection prefix is never reported as a successful
identical comparison (`compared_entries=0, match=true`).

This is the deterministic check for the Buffin delivery pattern where two
rounds produce different whole-APK hashes but the 11 `assets/spatial-web` files
and the shared `.so` set must be byte-identical.

## Machine consumption and testing

- Every command emits the standard Envelope with `--json` (pretty) or
  `--ndjson` (one compact line); default output is passed through
  `cli.RedactValue`, masking device serials and private IPs.
- All subprocesses go through `cli.CommandRunner`; unit tests inject
  `cli.NewFakeRunner()` with exact `StubExact` command lines or a `Handler`,
  and build minimal ZIP/ELF fixtures with `archive/zip` and hand-crafted
  `PT_LOAD` headers. Parsers and scoring helpers are package-private pure
  functions with table-driven tests.
- The full tree wiring regression (`cmd/spacepro/main_test.go`) asserts both
  paths exist in `spacepro schema` and both MCP tool names are exposed.

## Planned next round

`spacepro apk freeze` (content-addressed archival: hash gate, `testzip`,
required-asset assertions, 16 KB/signature gates, `<Name>-<sha12>.apk` copy,
hard-linked canonical rotation, atomic temp+fsync+`0600` replace, and
`packages.json`/`SHA256SUMS` manifest) is specified in the APK audit design but
not implemented in this round. The `packages.json` reconciliation in
`apk-audit` already consumes the manifest shape that `freeze` will write.
