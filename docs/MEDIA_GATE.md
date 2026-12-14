# Media Gate：媒体像素隐私与 QC 硬门禁（`spacepro media`）

`spacepro media` 是面向商店素材、PR 截图、QA 证据与发布物料的**像素级隐私 + QC 硬门禁**。它把三类真实事故固化成可在 CI 重复执行的规则：

1. 含真实人名、设备标签（序列号）的 WebP 曾进入公开 `main` 与 release tag；
2. 两张 before/after 截图 SHA-256 完全相同，却以“修复后证据”命名提交——像素从未变化，修复只发生在行为层；
3. 数百个已评审媒体散落在 `/tmp`，没有清单，CI 无法复核评审结论。

> The `media` command group is an offline, device-free hard gate: hash manifest, decode/magic checks, ffmpeg QC assertions, redacted Vision OCR adjudication, and identical before/after pair detection.

所有子命令都走统一 JSON Envelope（`--json`）：`{ok, schema_version, command, data, error}`；人类终端直接运行时输出可读报告。子命令同时自动注册为 MCP 工具（`spacepro_media_*`），可经 `spacepro mcp serve` / `spacepro mcp tools` 暴露。

## 子命令一览

| 命令 | 作用 | 是否写盘 | 退出码要点 |
| --- | --- | --- | --- |
| `media gate <文件或目录...>` | 全量门禁：哈希、魔数/解码、图像像素、视频黑场/冻结/帧差/方向、OCR 裁定、清单、同字节对、contact sheet | 可选 `--contact-sheet-out` | 0/1/2/3 |
| `media hash-register <文件...>` | 把已评审媒体的 SHA-256 原子写入清单（审核人/日期/用途/结论） | 写 manifest，需 `--confirm` | 0/2/4 |
| `media probe <file>` | 单文件探测：哈希、魔数类型、可解码、尺寸、EXIF、ffprobe 元数据 | 否 | 0/3 |
| `media frames <video>` | 黑场段、冻结段、相邻帧差、最大停滞、方向 | 否 | 0/2/3 |
| `media ocr <image...>` | Swift Vision 出文本块+bbox，Go 侧裁定 secret/PII/serial/brand/qa_text，**只输出脱敏结果** | 否 | 0/1/3 |
| `media contact-sheet <images...> --out <png>` | 纯 Go 生成编号联系表（索引+哈希前缀标签）与 tile 清单 | 写 PNG | 0/2/3 |
| `media icon-provenance` | 权威图标源 vs `pico-cli` 生成/aapt2 回读图标的 dHash 感知比对（可选） | 可选临时文件 | 0/1/2/3 |

## 快速开始

```bash
# 1) 评审后登记清单（写操作，必须 --confirm；可用全局 --dry-run 预览）
spacepro media hash-register \
  docs/store/shot-home.png docs/store/shot-settings.png \
  --manifest media-manifest.json \
  --reviewer ci-bot --date 2026-12-05 \
  --purpose store-listing-2026-12 --conclusion approved \
  --confirm --json

# 2) 本地门禁（未登记只告警，不阻断）
spacepro media gate docs/store/ --recursive \
  --manifest media-manifest.json \
  --contact-sheet-out build/contact-sheet.png --json

# 3) CI / PR / Release 上下文：未登记即阻断
spacepro media gate docs/store/ --recursive \
  --manifest media-manifest.json --ci --json
```

典型 CI 判定：退出码 `0` 表示全部通过或全部已登记；`1` 表示存在阻断发现；`2` 参数错误；`3` 缺少 ffmpeg/ffprobe/swift 或文件不可解码；`4` 清单写入后回读确认失败（或写操作未带 `--confirm`）。

## `media gate` 标志

| 标志 | 默认 | 说明 |
| --- | --- | --- |
| `-r, --recursive` | false | 目录递归；只收已知媒体扩展名（png/jpg/jpeg/gif/webp/bmp/tif/tiff/heic/mp4/mov/m4v/mkv/webm/avi/3gp/mts/m2ts）。显式传入的文件即使扩展名未知也会检查（因此 50 字节文本伪装的 `fake.png` 会被解码检查拦下）。 |
| `--manifest <path>` | 无 | SHA-256 评审清单；缺省时所有文件按 `new` 处理并告警。 |
| `--allowlist <path>` | 无 | 白名单：每行一个 64 位 sha256（可带 `sha256:` 前缀）、glob（如 `shots/*.png`、`*.jpg`）或路径/子串。 |
| `--ocr` / `--no-ocr` | auto | macOS 上检测到 `/usr/bin/swift` 即默认开启 Vision OCR；Swift 不可用时降级为 warning，不阻断。`--ocr` 强制开启但引擎缺失仍降级告警；`--no-ocr` 关闭。 |
| `--black-threshold <0..1>` | 0.5 | 图像黑像素占比、视频黑场时间覆盖占比的阻断阈值。 |
| `--freeze-min-sec <秒>` | 0.5 | freezedetect 最短冻结段；超过即 `freeze-stall` 阻断。 |
| `--contact-sheet-out <png>` | 无 | 对所有可解码图片额外生成编号联系表。 |
| `--ci` | false | PR/Release 上下文：未登记媒体为 block 检查。 |
| `--brand-lexicon <file>` | 内置 NetSight 品牌词表 | 每行一个第三方品牌/IP 标记；命中为 warn（不阻断），可扩展。 |

## 硬规则与判定

- **清单状态** `manifest_status`：`registered`（sha 命中）、`changed`（sha 未命中但同路径曾登记——证据在评审后被改动，必须重新登记）、`new`、`identical_pair`（同哈希且文件名同时含 before/after 标记）。
- **同字节对**：同一 SHA-256 出现在两个及以上文件时分组；组内同时存在 before 类标记（`before`/`pre-fix`/`old`/`orig`/`b4`/`修复前`/`改前`/`处理前`/`打码前` 等）与 after 类标记（`after`/`post-fix`/`fixed`/`new`/`result`/`a4`/`修复后`/`改后`/`已修复` 等）时，每个成员置 `identical_pair` 并加 `identical-pair` block 检查。详情明确要求：**像素未变，修复属于行为层**，不得标注为“像素已修复”的证据。普通重复副本只给 `duplicate-hash` warn。
- **OCR 裁定词表**：`secret`（云厂商 key、GitHub/OpenAI/Slack token、私钥、Bearer、凭据赋值等）、`pii`（邮箱、手机号、RFC1918/文档 IP）、`serial`（`PB3110…` 设备序列号、`Serial: …`、`SN-…`）为**阻断**；`brand`（第三方品牌/IP）与 `qa_text`（`Failed to take screenshot`、`DEBUG BUILD`、`QA ONLY`、`占位图` 等）为告警/信息。命中只输出 `redacted`（如 `qa***@example.com`、`192.0.2.***`、`SN-****0001`、`<REDACTED_SECRET>`），原始文本不进入 Envelope、日志或提交内容。
- **视频技术断言**：`blackdetect`（`d=0.1s:pix_th=0.10`）出黑场段与覆盖率；`freezedetect`（`n=-60dB:d=<freeze-min-sec>`）出冻结段，EOF 未闭合段按探测时长收口；以 10fps、宽 64px 抽灰度帧在 Go 内计算相邻帧平均绝对差与最长近停滞 run（`max_stall_ms`）；方向同时读 legacy `rotate` tag 与 Display Matrix side data（ffmpeg 9 写出的 `-180` 归一为 `180`），并读 JPEG EXIF Orientation。
- **不可解码**：魔数非媒体或解码器/ffmpeg 失败时，该文件 `decodable=false` 且 `media-decodable` block 失败；CLI 整体退出 `3`（与“工具缺失”同码），但仍输出完整报告数据。

## JSON 数据契约（`data`）

`media gate --json` 的 `data` 即 `GateReport`：

```json
{
  "command": "media gate",
  "ci": true,
  "options": {"recursive": false, "ocr_mode": "auto", "black_ratio_max": 0.5, "freeze_min_sec": 0.5},
  "manifest": {"path": "media-manifest.json", "entries": 12, "loaded": true},
  "files": [
    {
      "path": "docs/store/shot-home.png",
      "sha256": "…64 hex…",
      "bytes": 123456,
      "media_type": "image",
      "decodable": true,
      "width": 1080, "height": 1920,
      "black_ratio": 0.012,
      "black_segments": [],
      "freeze_segments": [],
      "ocr_available": true,
      "ocr_hits": [
        {"kind": "pii", "confidence": 0.99,
         "bbox": {"x": 0.1, "y": 0.2, "w": 0.4, "h": 0.06},
         "redacted": "qa***@example.com"}
      ],
      "exif": {},
      "manifest_status": "registered",
      "checks": [{"id": "manifest", "severity": "info", "pass": true, "detail": "…"}],
      "verdict": "pass"
    }
  ],
  "summary": {"total": 1, "pass": 1, "fail": 0, "blocking": 0,
              "ocr_hits": 1, "black_files": 0, "freeze_files": 0,
              "unregistered": 0, "changed": 0, "identical_pairs": 0},
  "gate": {"passed": true},
  "warnings": []
}
```

阻断时 CLI 仍输出同一份完整报告（Envelope `ok=false`、`error.code=MEDIA_GATE_BLOCKING`，退出 1），便于 CI 直接归档 `data`。其他子命令的 `data` 分别为 `ProbeReport`、`FramesReport`、`OCRReport`、`ContactSheetReport`、`IconProvenanceReport`、`HashRegisterReport`。

## 清单文件格式

`media-manifest.json` 由 `hash-register` 原子维护（同目录临时文件 + `rename`，权限 `0600`，写后回读核对条目数）：

```json
{
  "version": 1,
  "kind": "spacepro-media-manifest",
  "updated_at": "2026-12-05T00:00:00Z",
  "entries": {
    "<sha256>": {
      "path": "docs/store/shot-home.png",
      "bytes": 123456,
      "conclusion": "approved",
      "reviewer": "ci-bot",
      "date": "2026-12-05",
      "purpose": "store-listing-2026-12",
      "note": ""
    }
  }
}
```

结论取值 `approved | rejected | needs-redaction`；`rejected` 的精确哈希即使已登记也会加 `manifest-rejected` 阻断。清单可能含审核人等内部信息，注意不要把含真实姓名的清单提交到公开仓库（示例与测试一律使用 `ci-bot` 等占位审核人）。

## OCR 引擎与隐私边界

- 生产 OCR 是 `internal/media/ocr_vision.swift`（`//go:embed` 进二进制），经 `swift <临时脚本> <图片...>` 调用 macOS Vision（`zh-Hans/zh-Hant/en-US`，accurate），输出每图文本块、置信度与归一化 bbox（Vision 左下原点已翻转为左上原点）。
- Swift 助手只做文字提取；模式裁定与脱敏全部在 Go 侧（`AdjudicateBlocks`）。视频 OCR 会均匀抽最多 8 帧（时间戳写入 hit 的 `at_sec`），临时帧目录在用完后清理。
- 无 tesseract 依赖；无 Swift 的主机（如 Linux CI）自动跳过 OCR 并在报告 `warnings` 中说明，ffmpeg 断言与清单门禁照常运行。

## contact-sheet 与 icon-provenance

```bash
# 联系表：纯 Go 面积平均缩放 + 内置 5x7 位图标签（#序号 + sha 前 8 位）
spacepro media contact-sheet docs/qa/*.png --out build/contact-sheet.png --cols 4 --json

# 图标溯源（离线确定性模式）：dHash64 汉明距离，默认阈值 8
spacepro media icon-provenance \
  --source /path/to/authoritative-icon.png \
  --generated build/pico-cli/ic_launcher.png \
  --threshold 8 --json

# 流水线模式：本地仓库发现权威图标 + pico-cli 生成 + aapt2 badging 回读
spacepro media icon-provenance \
  --app com.example.spacepro --repo ~/Developer/Personal/some-app \
  --apk build/app/outputs/apk/release/app.apk --json
```

`icon-provenance` 的核心是 `DHash64`（9x8 灰度相邻列差）+ 汉明距离；相同字节距离 0，同图缩放/压缩通常 ≤12。`--repo` 模式按 `mipmap-xxxhdpi/ic_launcher*` 等优先级发现权威源；`--app` 且 PATH 有 `pico-cli` 时调用文档记载的 `pico-cli project icon`；`--apk` 时用 PATH 或 `ANDROID_HOME`/`~/Library/Android/sdk/build-tools` 下最新 `aapt2 dump badging` 回读包名。该子命令为可选增强，离线测试只依赖像素比对核心。

## 测试与离线夹具

```bash
go test ./internal/media/...          # 含真实 ffmpeg lavfi 夹具与（macOS）真实 Vision OCR
go test -race ./...                   # 仓库全量 CI 口径
go vet ./...
./scripts/zero-leak-audit.sh          # 公开仓库泄漏扫描
```

测试全部离线、无设备：

- ffmpeg lavfi 造 `black`（2s 纯黑）、`testsrc`（30fps 运动）、`freeze`（1s testsrc + 2s 静态蓝）、`rot180`（`-display_rotation:v:0 180` 写 Display Matrix）与标准 PNG；
- `internal/media/testdata/make_ocr_fixtures.swift` 用 AppKit/CoreText 生成含假邮箱（`qa-test@example.com`）、文档 IP（`192.0.2.10`）、假序列号（`SN-FAKE-2026-0001`）与示例密钥的 OCR 图；
- 事故 50 字节文本 `Failed to take screenshot...` 存为 `internal/media/testdata/fake.png`，断言魔数为 text/unknown 且 PNG 解码失败；
- OCR 裁定用 `fakeOCR` 与 `cli.FakeRunner` 注入固定结果；清单注册→gate 通过→追加一字节变 `changed`→阻断、同字节 before/after 对、CI 未登记、白名单豁免、CLI 退出码 0/1/2/3/4 均有断言。

## 与仓库其他部分的关系

- 命令注册在 `cmd/spacepro/main.go` 的 `buildRoot`，与 `app accept`、qa gallery 等共用 `internal/cli` 的 Envelope、退出码、`CommandRunner`/`FakeRunner` 与注解体系；`hash-register` 标注 `mutating + requires_confirm`，其余子命令为只读（contact-sheet 写用户指定的产物文件，与 `xr capture-shot --out` 同级）。
- 相关阅读：[`../skills/spacepro/SKILL.md`](../skills/spacepro/SKILL.md)、[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)、[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)。
