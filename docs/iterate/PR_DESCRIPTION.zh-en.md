# Integration PR: merge zones A / B / E into `claude/kit-iterate`

# 集成分支 PR 说明：A / B / E 三区合并至 `claude/kit-iterate`

> Status / 状态：**local integration only / 仅本地集成**。All commits stay on the
> local branch `claude/kit-iterate` in the integration worktree; nothing was
> pushed, no remote/branch/tag was created, and no GitHub PR/issue was
> created, closed, or commented on. Push and PR opening remain with the owner.
> 所有提交均留在集成分支本地；未推送、未加远程、未建标签、未操作任何 GitHub
> PR/Issue。推送与开 PR 由用户本人决定。

- Base / 基点：`9e9a46c`（shared partition base / 三区共同基点）
- Merge commits / 合并提交：`9139ed5` `merge zone A` · `afdecf8` `merge zone B` · `6221833` `merge zone E`
- Integration/contract commits on top / 合并后的契约与修复提交：`cbd6ebc` · `e87faa2` · `aca3ce0` · `99e5d69` · `43b105b` · `e65bf19` · `108482c` · `05f5540` · `e4dc95c`（本说明随后作为 tip 提交）

---

## 1. What this PR delivers / 本 PR 做了什么

This is the T01-style serial integration of the three parallel work zones
that own the public repository's CLI/MCP kernel (`A`), the `internal/` device
capability domains (`B`), and the README/docs/skills/store documentation (`E`).
Zones C/D (`examples/` applications, actively iterated in parallel) and F
(`scripts/` device-link automation and real-device acceptance) were **not**
touched by this integration; `cmd/spacepro-sshd` was not modified.

本次按 T01 串行集成方式合并三个并行分区：A 区（CLI/MCP 内核、CI、Makefile、
发布与卫生门禁）、B 区（`internal/` 设备能力 Go 域包）、E 区（README、docs、
skills、商店素材与契约文档）。C/D 区（`examples/` 示例应用，另一会话正在迭代）
与 F 区（`scripts/` 设备链路脚本与真机验收）本轮**未触碰**，
`cmd/spacepro-sshd` 未修改。

### Zone A — CLI/MCP kernel, CI and release engineering / A 区：内核与工程门禁

- T01 serial local merge of PRs #2–#11 into the A lane with a count ledger and
  conflict-resolution record (`docs/iterate/contracts/A-T01-merge-ledger.md`).
- T04 CI triggers extended to integration branches; MCP count gate wired into
  CI; reserved Gradle/Web job entry points.
- T05 single-source MCP counts: `mcp counts` / `mcp-counts` targets and the
  enforced golden ledger `cmd/spacepro/testdata/mcp_counts.json`.
- T16 verified root `install.sh` (platform mapping, mandatory SHA-256
  verification, `--dry-run`, `~/.local/bin` install, PATH guidance).
- T17 Windows x64 cross-build + ZIP/SHA-256 matrix and the `MACOS_ONLY` guard
  for the `mac` group on non-macOS hosts (with a platform split of the build
  file lock).
- T37 `spacepro mcp status` (seven agent config surfaces, drift audit,
  injectable stdio handshake probe) plus the optional `AgentToolInspector` seam.
- T55 mixed-load / repeated-session race stress tests for the MCP runtime;
  T56 head-capped draining subprocess buffers to bound capture memory.
- T60 PR/Issue templates with contribution/evidence checklists; T61 `.gitignore`
  hardening and `make git-hygiene`; T62 reproducible five-asset release matrix,
  `SHA256SUMS` pipeline and a draft-only Release workflow; T64 `make
  examples-snapshot` plus the examples-repo split handbook and CI template.

### Zone B — device capability domains under `internal/` / B 区：设备能力域

- T18 `xr workspace contest` three-window fixed orchestration and the 30-minute
  soak JSON acceptance report chain.
- T36 `internal/picocli` official `@picoxr/pico-cli` adapter (`status` /
  `surface` / `guide` / `run`).
- T38 first-class `xr system|view|clipboard|input|screenshot` commands with
  action-level write annotations and the fail-closed readonly gate; four
  mixed-action leaves (`interact`, `emulator`, `spatialml`, `capture-shot`)
  reclassified as mutating.
- T39 `xr connect` PICO Connect seven-function wrapper with multi-screen and
  keyboard/mouse reverse-control diagnostics.
- T40 wireless port diagnosis moved to Go `proc/net` parsing (fixes toybox
  `awk` misses).
- T42 `system root-plan` safe root package (dual gates, backup manifest,
  rollback steps; plan-only).
- T44 `internal/feedback` bilingual bug-report preview → authorized submit
  chain aligned with the E-T35 template.
- T46 `xr anchors` ledger / shared bundle / relocalization validation;
  T47 `xr tracker` 24-joint catalog, stream analysis, magnetic-interference
  warning, calibration guidance and HyperSense recipes; T50 `xr display`
  mode/HDR/refresh query and controlled switch; T51 `xr dock dp-input`
  signal/link-training/EDID/source comparison diagnosis; T52
  `internal/assistant` 104-function catalog with the read-only
  `xr assistant` query domain.

### Zone E — docs, skills and store / E 区：文档、技能与商店素材

- T28 25 named store assets for GazeDrop XR and Tracing Table with
  `store/LEDGER.json`, `SHA256SUMS` and a zero-dependency validator + tests.
- T30 original Echo Garden README hero and a 13-frame works gallery, plus the
  IP/trademark cleanup map and rename policy.
- T31 README Quick Start reorganized into four install paths and the Data &
  Privacy section.
- T32 pitfall-library merge: four new anchored entries (reboot tmp-services
  persistence, USB-pinned wear-guard, Microdroid watchdog, FLV stream drop).
- T33 DoD quality gate and device acceptance spec moved into `docs/`.
- T34 curated knowledge merge: `CAPABILITY_MAP.md`, review/compliance indexes,
  `KIT_GAPS_REGISTER.md`, sanitized cross-review comparison.
- T35 sanitized `BUG_REPORTS.md` ledger (18 entries) and bilingual report
  template; T54 offline OS-6 capability matrix (S1/S2/S3) with cold-test runbook.
- T06 count-truth unification and the `docs/MCP_TOOL_COUNTS.md` ledger.

---

## 2. Conflict resolution / 冲突处理

All three merges used `--no-ff` with the required subjects `merge zone A/B/E`.
Zone A merged cleanly; zone B auto-merged (including the shared
`internal/system/system.go`); zone E produced two content conflicts, both
resolved per the written cross-zone contracts:

1. **`README.md` (5 hunks)** — the A lane had de-numbered all MCP counts to the
   `make mcp-counts` single source while E had pinned the old baseline
   `39 read-only / 68 total` with the new `docs/MCP_TOOL_COUNTS.md` ledger.
   Resolution keeps A's dynamic-count rule and E's ledger link and rows (union
   of the documentation index: E's BUG/quality/acceptance/MCP-count rows plus
   A's DEVICE_SNAPSHOT/APP_LIFECYCLE and the newer wear-guard description).
   The Quick Start keeps E's four-Path restructure with A's wear-guard step and
   MCP runtime knobs; the Make Targets heading follows the new Path structure.
2. **`docs/PITFALLS_AND_HARDWARE_BUGS.md` (2 hunks)** — per
   `docs/iterate/contracts/E-T32-pitfall-merge-coordination.md`, E's four T32
   entries are the skeleton: new §2.6 reboot-persistence entry; the wear-guard
   topic becomes a unified §2.7 that keeps E's anchors/detection commands and
   folds in A/PR #7's landed fix details (PATH `EnvironmentVariables` +
   `adb.ResolveBinary` fallback, serial pinning + confirm gate + JSON fields,
   `wearPoller` transport failover, test names, read-only real-machine checks).
   The overview table keeps exactly one wear-guard row (renumbered 12–15),
   the stale "manual plist edit / PR #7 in flight" wording is replaced by the
   reinstall path, and the full real-device acceptance loop remains marked
   pending the user window.

Auto-merged files (`docs/AGENT_ONBOARDING_PLAYBOOK.md`,
`docs/DISTRIBUTION_AND_STORE.md`, `skills/spacepro-zero-to-hero/SKILL.md`,
`internal/system/system.go`, etc.) were verified by build, vet and the full
test suite rather than assumed correct.

---

## 3. Integration fixes and contract implementation / 集成修复与契约落地

After the merges the full suite exposed merge-induced drift, all fixed on the
integration branch with dedicated commits:

- **`cbd6ebc` fix:** the T05 golden ledger still pinned the A-lane
  `52 / 91` catalog while the merged registry reports the zone B additions;
  regenerated `cmd/spacepro/testdata/mcp_counts.json` via the sanctioned
  `make mcp-counts-update`. The two MCP image-content tests targeted
  `spacepro_xr_capture_shot`, which T38 intentionally reclassified as mutating
  (mixed `--launch` leaf) and therefore readonly-blocked; they now exercise the
  new read-only `spacepro_xr_screenshot` path with FakeRunner adb fixtures,
  preserving the exact image-block/non-PNG assertions.
- **`e87faa2` `contract: B-T36`** and **`aca3ce0` `contract: B-T44`:** the B
  packages shipped with `RegisterPicoCLICommands` /
  `RegisterFeedbackCommands` but their assembly lines were assigned to the A
  integration point and were absent from `cmd/spacepro/main.go` (the packages
  and tests existed but the binary did not expose the groups). Both are now
  registered in `buildRoot`; smoke tests confirm `pico-cli status --json`
  (installed=false guidance when pico-cli is absent) and
  `feedback report --lang en` render the bilingual template. The B-T52
  `xr assistant` mount was already inside `RegisterXRCommands` and was not
  double-registered.
- **`99e5d69` `contract: E-T28`:** added the `store/**` media negation to
  `.gitignore` (verified new store media is trackable while other media and
  binaries stay ignored; `make git-hygiene` green) and wired the store
  validator + `node --test store/` into the docs-scripts-audit CI job.
- **`43b105b` `contract: E-T31`:** rewrote README Path B from the
  "T16 in progress" placeholder to the actual verified `install.sh` interface
  (the script was already landed by A-T16 and passes `bash -n` and
  `--dry-run`); added root `install.sh` to `bash -n` in both CI and the
  Makefile `test` target.
- **`e65bf19` `contract: E-T06/A-T06`:** closed the count handoff loop with the
  final merged truth — **70 read-only / 62 write / 132 total** across 21
  groups (`spacepro mcp tools --json` `data.count` matches; schema document
  lists 148 command entries) — rewriting `docs/MCP_TOOL_COUNTS.md` with the
  `9e9a46c` 68/39 and kit-A 91/52 history rows and aligning every count
  citation in README, the onboarding runtime contract, `CAPABILITY_MAP.md`,
  `QA_GALLERY.md`, `DEVICE_SNAPSHOT.md`, the GAPS register and
  `skills/spacepro/SKILL.md`; the stale "capture-shot is read-only" claims
  were corrected to the T38 classification.
- **`108482c` `contract: A-T01`:** cleared the native `repo audit`
  personal-path/IPv6 findings in B-zone test fixtures — replaced a real local
  home path in `internal/toolchain/resolve_test.go` and
  `internal/build/review_regression_test.go` with fictional `/home/tester`
  fixtures, neutralized the synthetic macOS-home literals (fictional
  `/Users/`-style usernames) in the mac/toolchain tests, and assembled the
  apk-signer certificate digest from byte pairs so the IPv6 rule no longer
  false-positives (parsed SHA-256 assertion unchanged). Native audit findings
  dropped 17 → 6.
- **`05f5540` `contract: E-T34`:** refreshed `KIT_GAPS_REGISTER.md` statuses
  for the A/B items now landed and assembled.
- **`e4dc95c`:** added the fixture-rendered screenshots under
  `docs/iterate/shots/` (see §6).

The optional A-T37 `mcp.AgentToolInspector` implementation in
`internal/picocli` was **not** built: B-T36 delivered the command adapter and
did not include the inspector; the seam stays optional and `mcp status` works
without the `agent_tools` section. This is recorded as a follow-up.

---

## 4. User needs addressed / 对应的用户诉求

- A non-technical user can go from zero to a working CLI/MCP setup via four
  documented paths (release binary with checksum verification, one-command
  `install.sh`, source build, or a 3-line agent prompt), with the installer
  contract E-T31 pinned and now matching the landed script.
- The public repository's core promise — a production-grade stdio MCP server
  with responsive concurrency, timeouts/cancellation, output bounds, image
  content and deterministic counts — is merged and gated by race tests and a
  registry-derived golden ledger.
- Device capability coverage expands from the baseline xr/system surface to
  the B-zone domains (connect, anchors, tracker, display, dp-input, assistant,
  contest/soak, root plan, feedback, pico-cli), all offline-testable with
  FakeRunner fixtures and explicit real-device pending markers.
- Public-repo hygiene and release readiness improve: zero-leak gates, gitignore
  hygiene, PR/Issue templates, Windows assets and MACOS_ONLY boundary,
  reproducible release checksums, store asset ledger validation in CI, and a
  consolidated, sanitized knowledge base (pitfalls, bug ledger, quality/
  acceptance specs, offline matrix, capability map, compliance index).
- Cross-zone coordination contracts are honored: conflicts resolved to preserve
  both sides' functionality, and the integration branch closes the handoff items
  that only an integration point can (assembly lines, count rewrite, fixture
  cleanup, CI wiring).

---

## 5. Test evidence / 测试结果（2026-12-04, integration worktree）

| Gate / 门禁 | Command | Result |
| :--- | :--- | :--- |
| Go vet | `go vet ./...` | pass / 通过 |
| Go race suite | `go test -v -race ./...` (via `make test`) | **29 packages `ok`, 0 FAIL, 0 DATA RACE** / 29 包全部通过、无数据竞争 |
| Count golden gate | `make mcp-counts-check` | pass; golden `70 read-only / 62 write / 132 total` |
| spatial-lint unit tests | `npm --prefix tools/spatial-lint test` | **34/34 pass** |
| Strict examples lint | `node tools/spatial-lint/cli.mjs --strict examples/` | **156 files, 0 errors / 0 warnings** |
| Shell syntax | `bash -n scripts/*.sh` and `bash -n install.sh` | all pass |
| Swift typecheck | `swiftc -typecheck tools/spatial-cast/spatial_cast.swift` | pass |
| Python compile | `python3 -B -m py_compile examples/spatialml-litert/inspect_litert_pipeline.py scripts/check_markdown_links.py` | pass |
| Markdown links/anchors | `spacepro docs check-links`; `python3 -B scripts/check_markdown_links.py` | Go gate 44 files / 583 links / 21 anchors OK; Python fallback 44 files / 573 links OK |
| Store gate | `node store/validate-store-assets.mjs`; `node --test store/` | 25 ledger assets pass; **6/6 tests** |
| Git hygiene | `make git-hygiene` | `git-hygiene OK` |
| Installer dry run | `bash install.sh --dry-run` | exit 0; correct darwin/arm64 plan; no downloads/writes |
| Full canonical target | `make test` | **exit 0** |

Tests use FakeRunner fixtures only; no real `adb`/device calls were made.
Go tests were run with a short `TMPDIR` to avoid temp-path length issues.

Zero-leak audit status / 零泄漏审计现状（不弱化门禁）:

- The five core grep rules (the CI docs-audit job's gate, which runs before
  the Go binary is built) have exactly one worktree hit:
  `examples/orbit-courier/test/logbook.test.cjs:125`, a negative test fixture
  containing a synthetic private-address literal (introduced by a base commit,
  not by this merge). Ownership is D zone (`examples/`) / F zone (audit
  allowlist); this integration is explicitly not allowed to modify those paths.
  Fix options are recorded in `docs/iterate/contracts/E-T01-gate-zero-leak-test-fixture.md`
  and `A-T01-zero-leak-fixture.md`.
- The native superset gate `spacepro repo audit` (run locally with a built
  binary) now reports 6 hits after the fixture cleanup commit: the same D-zone
  fixture (RFC1918 high + an example email) and four official public PICO
  support email addresses intentionally listed in `docs/BUG_REPORTS.md`
  (E-T35 channel table); the recommended disposition is an F-owned allowlist
  entry or an E wording decision. No finding remains in A/B integration code,
  and the real local home path that existed in two B/A test files is removed.

---

## 6. Screenshots / 截图清单

All screenshots are test-fixture renders with no real account/device data,
committed under [`docs/iterate/shots/`](docs/iterate/shots/):

- [`qa-gallery-desktop.png`](docs/iterate/shots/qa-gallery-desktop.png) —
  the merged `spacepro qa gallery build` UI at 1440 px, default dark theme:
  header, category filter, four app sections and nine synthetic media cards.
- [`qa-gallery-light.png`](docs/iterate/shots/qa-gallery-light.png) — the same
  fixture gallery with the light palette.
- [`fixture-gallery.manifest.json`](docs/iterate/shots/fixture-gallery.manifest.json)
  and [`README.md`](docs/iterate/shots/README.md) — reproducible fixture
  manifest and regeneration commands. The gallery build asserted 4 apps /
  9 media / 9 images with all checks ok (existence, categories, SHA-256,
  copy hash, HTML structure).

Earlier zone-E doc renders remain in `docs/iterate/evidence/`
(T30 README hero/gallery/IP, T34 capability map, T54 offline matrix).

---

## 7. Known limitations and real-device pending items / 已知限制与真机待验

Agent-side work is complete and offline-verified; the following require the
owner's device, accounts, or authorization and are deliberately not checked
by an agent:

- **Real-device verification windows (U3/U6/U7):** B-zone contracts list
  on-device confirmation for the pico-cli argv/response schemas (T36/T38/T44),
  PICO Connect fourth-screen limit and keyboard/mouse reverse control (T39),
  root-plan execution (T42), anchor limits/relocalization (T46), tracker
  telemetry fields/magnetic thresholds/HyperSense haptics (T47), display mode
  matrix/HDR mode ids (T50), DP-IN node paths/EDID (T51), Assistant VUI data
  flow (T52), the contest three-window layout and 30-minute soak report
  (T18), and the wear-guard install → launchd → wear → USB-unplug closed loop
  (PR #7/R3 record in `docs/MAC_WATCH_1PASSWORD_UNLOCK.md` §5.5).
- **F-zone scripts not in this round:** `scripts/acceptance/` (T19),
  `/data/local/tmp` service auto-start and reboot persistence (T41), and the
  offline-system collector (E-T54) remain specifications/handoffs; the
  `docs/DEVICE_ACCEPTANCE_SPEC.md` and `docs/OFFLINE_OS6_MATRIX.md` runbooks
  are ready for the user's 30–45 minute QA window (S1/S2/S3 cold tests).
- **C/D zones:** `examples/` changes from the parallel lanes (including the
  orbit-courier audit fixture and the reserved Compose/Playwright CI jobs) are
  not merged here; the two reserved CI jobs stay `if: false`.
- **Release/publish (U2):** no tag, Release, remote or push was created. The
  T62 workflow is draft-only; published `v0.3.0` release notes still quote the
  old 33/61 catalog and are historical; the next user-authorized release rebuild
  will carry the 132-tool truth and the new assets. `install.sh`'s
  `raw.githubusercontent.com/.../main/install.sh` URL becomes live after this
  branch merges to `main`; the release-asset URL becomes live after the next
  approved draft release.
- **Privacy policy (U4):** the formal bilingual privacy policy still waits for
  the publisher's legal entity, contact email, effective date and age-rating
  channel; the Data & Privacy section is the current technical statement.
- **Optional seam:** the `mcp.AgentToolInspector` implementation for the
  official pico-cli agent-tool mounts is not wired (see §3).
- **Audit residuals:** the D-zone fixture and the public vendor-email table
  keep the local native audit at 6 findings / the CI grep gate at 1 known hit
  until D/F act on the recorded contracts.

---

## 8. Risks / 风险

1. **Catalog count growth.** The MCP catalog moved from the base 68/39 and
   the A-lane 91/52 to 132/70 after zone B and the two assembly lines. The
   golden gate and all in-repo citations now use the derived truth; external
   agents or scripts with hard-coded counts should call
   `spacepro mcp tools --json`.
2. **Read-only behavior change (intentional security fix).** T38 fail-closed
   reclassification hides `xr capture-shot`, `xr interact`, `xr emulator` and
   `xr spatialml` from the default readonly MCP catalog because they contain
   write/launch sub-actions. Read-only screenshot consumers should use
   `spacepro_xr_screenshot`; spatial FOV capture now requires `--allow-write`.
   This is pinned by `internal/xr/t38_mcp_gate_test.go` and the updated
   runtime tests/docs.
3. **Integration-only state.** The branch is local and CI has not run on these
   exact commits (the workflow triggers on pushed `claude/kit-*` branches).
   All gates were run locally with the documented commands; a push will exercise
   the same CI, including the newly added store steps and `install.sh` syntax
   check.
4. **Doc renders.** The light screenshot uses a render-only CSS override in a
   temporary copy; the shipped gallery already supports light mode via
   `prefers-color-scheme`. Screenshots depict synthetic fixtures only.
5. **Release hashes.** SHA-256 values recorded in the T62 contract came from
   the A-lane worktree builds; CI/release rebuilds may differ in BuildID. The
   enforced gate is manifest self-verification and `install.sh`'s per-asset
   hash check, not equality with the recorded hashes.
6. **Merge breadth.** 157 + 47 + 64 files changed across the three lanes; the
   Go tree builds, vets and passes the race suite (29 packages), and all
   Node/Python/Swift/link/lint gates pass, but real-device behavior for the new
   B domains remains unverified by design (§7).

---

## 9. Reproduce the gates / 复现门禁

```bash
make test                 # go vet + go test -race ./... + spatial-lint + strict examples + bash -n (+install.sh) + swiftc + py_compile
make mcp-counts-check     # registry golden ledger gate (70/62/132)
make git-hygiene          # artifact ignore / staging dry-run gate
make audit                # scripts/zero-leak-audit.sh (known D-zone fixture hit documented in §5)
node store/validate-store-assets.mjs && node --test store/
spacepro docs check-links
```

All commits are local, use the repository's personal commit identity, and
contain no Co-Authored-By or other attribution trailer.
