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

# Audit a delivery ZIP: entry hashes + packages.json / SHA256SUMS reconciliation
spacepro system apk-audit ./delivery-bundle.zip --expect-package org.example.app --json

# Batch several artifacts, compare against the installed base APK read-only
spacepro system apk-audit --apk app.apk --apk split_config.arm64_v8a.apk \
  --match-installed -s <serial> --ndjson

# Assert the whole-file digest from CI
spacepro system apk-audit ./app-release.apk --expect-sha256 <64-hex> --json

# Persist the full report next to the build
spacepro system apk-audit ./app-release.apk --check-signer --out verified-apks.json --json
```

Positional paths and repeated `--apk` flags are merged, so both
`spacepro system apk-audit a.apk b.zip` and `--apk a.apk --apk b.zip` work.

### Checks and receipt fields

Each artifact receipt contains:

| Field | Source | Meaning |
| :--- | :--- | :--- |
| `file`, `bytes`, `sha256` | Go `crypto/sha256` | Whole-file size and digest |
| `kind` | ZIP layout | `apk` (has `AndroidManifest.xml`) or `zip` (delivery bundle) |
| `package`, `version_name`, `version_code`, `min_sdk`, `target_sdk`, `label`, `launcher_activity`, `abis` | `aapt2 dump badging` (legacy `aapt` output also parsed) | Build identity and launch surface |
| `signer` | `apksigner verify --verbose --print-certs` (only with `--check-signer`) | `scheme_v2`/`scheme_v3`/`scheme_v3_1`, normalized `cert_sha256` (no colons), `cert_dn` |
| `zipalign_16k` | `zipalign -c -P 16 4 <apk>` | 4-byte entry alignment plus 16 KiB `.so` page alignment |
| `elf_page_align` | Go `debug/elf` over every `lib/<abi>/*.so` | Every `PT_LOAD` must have `p_align >= 0x4000`; corrupt ELFs are listed separately |
| `archive_integrity` | `archive/zip` full read + CRC verification of every entry | `entries` count and any read/checksum failure |
| `zip_entries` | ZIP scan | Entry-level `{name, bytes, sha256, method}` for delivery ZIPs |
| `packages_json`, `sha256sums` | Manifest parsing | Declared-vs-actual digest reconciliation (`ok`/`mismatch`/`invalid`) |
| `installed_on_device` | read-only adb with `--match-installed` | `{package, version_code, local_sha256, device_sha256, match, status}` |

Every assertion is also mirrored in `checks[]` with stable IDs
(`archive_integrity`, `apk_badging`, `apk_abi`, `apk_elf_16kb`,
`zipalign_16k`, `apk_signer`, `packages_json`, `sha256sums`,
`expect_package`, `expect_sha256`, `installed_match`) and status
`ok` / `warn` / `fail` / `skip`.

### Toolchain resolution

Build-tools are resolved automatically:

1. `$ANDROID_HOME/build-tools/<version>` (or `$ANDROID_SDK_ROOT`), newest
   semantic version first (e.g. `37.0.0` before `35.0.0`);
2. `aapt2` / `apksigner` / `zipalign` on `PATH` via the runner's `LookPath`.

When a tool cannot be resolved, its check is recorded as `skipped` with a
remediation note — missing tooling never turns into a false audit failure.
`apksigner` is invoked with
`JAVA_TOOL_OPTIONS=--enable-native-access=ALL-UNNAMED` to suppress the JNA
restricted-access warning on newer JDKs. The parser accepts both the classic
`Signer #1 certificate ...` lines and the build-tools 37+
`V3.0 Signer: certificate ...` prefixes.

### Device comparison safety

`--match-installed` only runs read-only shell commands through the injectable
runner: `pm path --user current <pkg>`, `dumpsys package <pkg>` (versionCode),
and `sha256sum < '<base.apk>'` on the device — no `adb pull` of large APKs and
no install/start/settings writes. Single-quote paths are escaped with the
same `'\''` convention as `system verify-apk`. The path list is queried twice
to detect a concurrent package replacement (`APK_INSTALL_CHANGED`, exit 5).

### Exit codes

| Code | Error code(s) | Meaning |
| :---: | :--- | :--- |
| `0` | — | Every receipt passed (skipped checks do not fail) |
| `2` | `APK_AUDIT_FAILED` | One or more audit assertions failed (alignment, signer, integrity, expectation, installed mismatch, manifest reconciliation) |
| `2` | `APK_AUDIT_NO_INPUTS`, `APK_AUDIT_BAD_EXPECT_SHA256`, `INVALID_PACKAGE_NAME`, `APK_AUDIT_FILE_NOT_FOUND`, `APK_AUDIT_FILE_NOT_REGULAR` | Input/contract validation before any subprocess or adb call |
| `3` | `DEVICE_OFFLINE`, `NO_DEVICE`, `APK_TOOL_MISSING` (transport) | Selected device unreachable or ADB transport closed |
| `4` | `APK_READ_DENIED`, `ADB_UNAUTHORIZED` | Device shell denied or ADB authorization missing |
| `5` | `APK_INSTALL_CHANGED` | Installed APK paths changed mid-comparison |
| `1` | `APK_AUDIT_HASH_FAILED`, `APK_AUDIT_OUT_FAILED` | Unexpected local runtime failure |

The structured report (including per-artifact receipts) is always returned in
the single Envelope, even when the command exits non-zero.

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
matches the directory tree. With no `--prefix`, the whole archives are
compared. For every matched entry the command hashes the decompressed bytes in
both archives and classifies them as `same`, `changed`, `only_a`, or `only_b`.

The report contains counts (`same_count`, `changed_count`,
`only_in_a_count`, `only_in_b_count`, `difference_count`) and
`differences[]`, the first four differences sorted by name (the spec's
"list the first 4 differing files" contract). Identical selected content exits
`0`; any difference exits `1` with `error.code=APK_CONTENT_MISMATCH`. Missing
files or non-ZIP inputs exit `2` (`APK_COMPARE_FILE_NOT_FOUND`,
`APK_COMPARE_NOT_ARCHIVE`).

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
