# QA 证据画册与 Markdown 链接门禁（`qa gallery` / `docs check-links`）

每个交付日都要重写 `review-gallery.py`、`build_gallery.py`、`verify-gallery.cjs`，每加一张图就要用内联 Python 打一次长锚点补丁，Markdown 链接检查器也每次重写。`spacepro` 把这两条流水线收进同一个静态 Go 二进制：

- `spacepro docs check-links`：只读检查 Markdown 相对链接、GitHub 风格锚点与代码围栏配对，规则与 [CI 工作流](../.github/workflows/ci.yml) 里的 Python 门禁一致，并在其之上增加锚点与围栏检查。
- `spacepro qa gallery build`：由声明式 manifest（应用列表、每个应用的媒体文件、标题、来源类别）幂等生成静态 HTML 画册与 `index.json`，内置数量、文件存在、SHA-256、来源标注四类断言；图片只做复制与缩略图（有 `sips` 用 `sips`，没有就跳过缩略图），不引入新依赖。

两个命令都遵守统一 Envelope JSON 与退出码契约，分别自动暴露为 MCP 工具 `spacepro_docs_check_links`（只读集）与 `spacepro_qa_gallery_build`（写集，`--allow-write` 才列出）。

## 1. 五分钟端到端

```sh
# 1) 准备证据目录与媒体（截图、桌面录屏帧、渲染图、合成图）
mkdir -p qa-day/shots
cp ~/Downloads/panel.png qa-day/shots/netsight-panel.png
cp ~/Downloads/compare.jpg qa-day/shots/desktop-compare.jpg

# 2) 写声明式 manifest（YAML 或 JSON 均可）
cat > qa-day/gallery.yaml <<'YAML'
title: 2026-12-04 QA Gallery
subtitle: NetSight MR + Render App
date: 2026-12-04
apps:
  - id: netsight-mr
    name: NetSight MR
    category: real-device          # 真机
    description: 头显真机面板与桌面对照
    media:
      - file: shots/netsight-panel.png
        title: 头显主面板
        caption: PB 级量产机实拍，设备序列号已在产物中脱敏
        category: 真机
      - file: shots/desktop-compare.jpg
        title: 桌面浏览器对照
        category: desktop           # 桌面
  - id: render-app
    name: Render App
    category: render                # 渲染
    media:
      - file: shots/render-frame.png
        title: 引擎渲染帧
        category: render
YAML

# 3) 只校验不写（CI / Agent 预检）
spacepro qa gallery build --manifest qa-day/gallery.yaml --out qa-day/gallery --check --json

# 4) 预览计划（不写任何文件、不启动子进程）
spacepro qa gallery build --manifest qa-day/gallery.yaml --out qa-day/gallery --dry-run --json

# 5) 正式构建（幂等，重复执行收敛到同一字节内容）
spacepro qa gallery build --manifest qa-day/gallery.yaml --out qa-day/gallery --json

# 6) 本地预览静态画册
python3 -m http.server 8080 --directory qa-day/gallery
# 打开 http://127.0.0.1:8080/index.html
```

构建产物：

```
qa-day/gallery/
├── index.html          # 自包含样式与脚本的静态画册（相对资源，可直接双击打开）
├── index.json         # 机器可读索引：计数、类别、每个媒体的路径/哈希/尺寸/缩略图哈希
├── assets/<app-slug>/<NN>-<name>.<ext>   # 原样复制的媒体（复制后二次哈希校验）
└── thumbs/<app-slug>/<NN>-<name>.<ext>   # sips -Z <thumb-width> 缩略图（无 sips 时缺省）
```

## 2. `spacepro docs check-links`

```sh
# 默认目标与 CI 完全一致：README.md + docs/*.md（不递归）+ skills/**/*.md
spacepro docs check-links --json

# 显式文件/目录（目录递归收集 *.md / *.markdown，跳过 .git 等隐藏目录）
spacepro docs check-links README.md docs/QA_GALLERY.md skills/spacepro/SKILL.md
spacepro docs check-links ./docs --root .

# 关闭锚点检查（只保留相对文件与围栏检查）
spacepro docs check-links --check-anchors=false
```

| Flag | 默认 | 说明 |
| --- | --- | --- |
| `[path...]` | 仓库默认集 | 一个或多个 Markdown 文件/目录；不传时使用 CI 同款默认集 |
| `--root <dir>` | `.` | 默认扫描集的基准目录，也是报告中 `file` 相对路径的基准 |
| `--check-anchors` | `true` | 校验 `#heading` 片段能否解析到目标 Markdown 的 GitHub 风格 slug |

检查规则与 CI Python 门禁对齐并扩展：

- 只解析代码围栏之外、且去掉行内代码 span 后的 `[text](target)`（图片 `![alt](...)` 同样覆盖）。
- 代码围栏按 `` ``` `` / `~~~` 配对（记录开围栏行号），文件结束仍未闭合报 `fence_issues`。
- 相对目标按链接所在 Markdown 的目录解析；兼容 `<路径 含空格>`、百分号编码（`%E4%B8%AD`）、查询串与 `#fragment` 拆分。
- 跳过 `http://`、`https://`、`mailto:`、`tel:`、`data:`、`javascript:`、`ftp://` 与协议相对 `//` 目标。
- 锚点 slug 按 GitHub 规则生成：小写、保留 Unicode 字母/数字（含中文）与 `-`/`_`、丢弃标点（含全角标点）、每个空白字符映射为一个 `-`（因此 `A / B` 得到 `a--b` 双连字符）；同时识别 `<a id="...">` / `<a name="...">` 显式锚点与 `#L42` 行号锚点（校验行号不超过文件行数），以及 `file.md:42` 形式的行号引用。

JSON `data` 字段：

```json
{
  "root": "/path/to/repo",
  "files_checked": 30,
  "links_checked": 198,
  "anchors_checked": 2,
  "check_anchors": true,
  "broken": [{ "file": "README.md", "line": 163, "target": "docs/missing.md", "reason": "target file does not exist: ..." }],
  "missing_anchors": [],
  "fence_issues": []
}
```

存在坏链/坏锚点/未闭合围栏时，Envelope 为 `ok:false`、`error.code="MARKDOWN_LINKS_BROKEN"`、退出码 `2`（参数/契约校验语义），`data` 仍携带完整报告；人类模式打印 `LOCATION / KIND / TARGET / REASON` 表格。路径不存在等用法错误同样退出 `2`。

### CI 集成与无二进制回退

[.github/workflows/ci.yml](../.github/workflows/ci.yml) 的 `docs-scripts-and-audit` 任务先构建 `bin/spacepro`，然后运行：

```sh
if [ -x bin/spacepro ]; then
  bin/spacepro docs check-links
else
  python3 -B scripts/check_markdown_links.py
fi
```

[`scripts/check_markdown_links.py`](../scripts/check_markdown_links.py) 是原内联 Python 门禁的原样抽取（相同扫描集、相同正则与退出行为），在没有 Go 二进制的环境（或本地只跑 Python 时）作为回退：

```sh
python3 -B scripts/check_markdown_links.py
```

Python 回退只覆盖相对链接；锚点与围栏配对检查以 Go 命令为准。新增 Markdown 链接的目标必须存在，否则 CI 与本地门禁都会失败。

## 3. `spacepro qa gallery build` manifest 契约

### 3.1 来源类别（四类，标注必须齐全）

每个 app 与每条 media 都要有来源类别；media 未写 `category` 时继承 app 的类别。接受英文代码与中文标签（以及常见同义词），归一到四个规范码：

| 规范码 | 中文标签 | 含义 |
| --- | --- | --- |
| `real-device` | `真机` / `真机实拍` / `实机` | 在 PICO Space Pro 真机上采集的截图/录屏 |
| `desktop` | `桌面` / `桌面端` / `PC` / `浏览器` | 桌面浏览器、桌面应用或宿主工具采集 |
| `render` | `渲染` / `渲染图` / `引擎渲染` | 引擎/渲染管线输出 |
| `composite` | `合成` / `合成图` / `剪辑合成` | 后期剪辑、标注合成的证据 |

空值或未知类别导致断言失败（`source_category`），退出 `2`。

### 3.2 字段

| 字段 | 位置 | 说明 |
| --- | --- | --- |
| `title` | 顶层 | 画册标题；缺省为 `QA Gallery` |
| `subtitle` / `date` | 顶层 | 副标题与日期，渲染到页头与 `index.json` |
| `apps[]` | 顶层 | 至少 1 个应用；`id` 缺省时由 `name` 生成 slug（保留中文）；slug 冲突时以自然 slug 为基依次尝试 `-2`、`-3`… 并逐次查重，保证每个 app 的 slug 与 `assets/<slug>/` 路径唯一 |
| `apps[].name` | app | 必填显示名；`id` 与 `name` 至少有一个非空 |
| `apps[].category` | app | 应用级来源类别（四类之一） |
| `apps[].description` | app | 可选说明，渲染在应用标题下 |
| `apps[].media[]` | app | 每个 app 至少 1 条 |
| `media[].file` | media | 相对媒体路径；相对 `--workdir`，未指定时相对 manifest 所在目录 |
| `media[].title` | media | 卡片标题；缺省用文件名 |
| `media[].caption` | media | 可选图注（支持 YAML `|`/`>` 块字符串；块内空行与 `#` 开头的行按字面内容保留，不做注释裁剪） |
| `media[].category` | media | 可选，覆盖 app 类别 |
| `media[].kind` | media | 可选 `image`/`video`/`file`；缺省按扩展名推断（png/jpg/jpeg/gif/webp/bmp/tif/tiff/heic 为图片，mp4/mov/m4v/webm/mkv/avi/3gp 为视频，其余为 `file`）。页面按 kind 分支渲染：图片走灯箱 `<img>`，视频在卡片与灯箱中使用 `<video controls>`（有关联缩略图时作 `poster`，关闭/切换时暂停并复位），其他文件渲染带 `download` 的下载链接 |

YAML 解析器是仓库内的零依赖缩进子集（支持嵌套 map、`- key: value` 序列项、同缩进序列、单/双引号、注释与块标量）；注释裁剪与空行过滤只作用于 map/sequence 结构行，`|`/`>` 块标量按原始缩进行逐字消费；`.json` manifest 走标准库 `encoding/json`。两种格式最终都经 JSON 归一到同一组带 `json` tag 的结构体。生成页面的 `<html lang>` 按标题/副标题/日期中的汉字自动取 `zh-CN`，否则 `en`。

### 3.3 断言与 `checks`

构建与校验过程产出稳定命名的检查项，全部进入 `data.checks[]`：

| Check | 断言内容 |
| --- | --- |
| `manifest_counts` | 至少 1 个 app、1 条 media；报告 `apps/media/images/videos` 计数 |
| `media_files_exist` | 每条 `media.file` 在资产根下存在且为常规文件 |
| `source_categories_complete` | 每个 app/media 的类别都能归一到四类之一 |
| `media_hashes` | 每个源文件计算 SHA-256 |
| `output_files_written` | `index.html` 与 `index.json` 已写入（正式构建） |
| `asset_hash_match` | 复制后的资产与源文件 SHA-256 一致（每次复制后独立再哈希；全部复制完成后再按最终 `index.json` 逐条重哈希，任何同路径覆盖都会以 `GALLERY_COPY_HASH_MISMATCH` 失败） |
| `thumbnail_policy` | 缩略图数量与后端（`sips`/`none`）；sips 失败只记 warning 并跳过该图缩略图，不使构建失败 |
| `index_json_valid` | 回读 `index.json` 且计数与构建模型一致 |
| `html_structure` | HTML 含灯箱 `role="dialog"`、筛选 `aria-pressed`、`ArrowLeft/ArrowRight/Escape`、`prefers-reduced-motion`、`id="lightbox"`/`id="filter-bar"`、每个 app 锚点与每个资产相对路径；索引含 video 时要求 HTML 含 `<video>`，含 file 类媒体时要求 `download` 链接 |
| `existing_index_matches` | 仅 `--check` 且 `--out/index.json` 已存在时：把磁盘 `index.json` 与当前 manifest 重新规划的模型逐字段比对（顶层 title/subtitle/date；app 的 id/slug、name、category、description；media 的 id、title、caption、category、kind、source_file、asset_path、sha256、bytes、宽高；thumb_* 为构建期产物，单独校验） |
| `existing_assets_present` | 按**新模型**的 `asset_path` 检查每个预期资产存在且 SHA-256 等于当前源文件哈希；已记录的缩略图同样检查存在性与哈希 |
| `existing_html_matches` | `index.html` 存在；优先与当前模型的确定性渲染逐字节一致（`--check` 会把磁盘索引的 thumb 元数据合并进内存模型），否则至少包含全部当前 app 锚点与资产引用 |

manifest/引用/类别/计数断言失败返回 `error.code="GALLERY_ASSERT_FAILED"`（或 `GALLERY_MANIFEST_INVALID`、`GALLERY_CHECK_FAILED`）与退出码 `2`，失败报告仍在 Envelope `data` 中；磁盘/编码等运行时错误为退出码 `1`。

### 3.4 三种运行模式与幂等

- 正式构建：创建 `--out`，复制媒体到 `assets/`，生成缩略图到 `thumbs/`，写 `index.json` 与 `index.html`。所有文件名由 app slug 与媒体序号稳定派生，重复构建覆盖同名文件；`index.json` 不含时间戳，重复构建的 `index.html`/`index.json` 字节完全一致（已由 `TestGalleryBuildIdempotentByteStable` 锁定）。
- `--check`：只做 manifest 与资产断言；若输出目录已有 `index.json`，额外把现有 `index.json`/`index.html` 与当前 manifest 重新计算的模型、路径和源哈希做完整同步比对（源媒体内容变化、标题变化、增删媒体都会以 `GALLERY_CHECK_FAILED` 退出 2）。绝不创建或修改 `--out`。适合 CI 与 Agent 预检。
- 全局 `--dry-run`：返回 `planned[]`（`mkdir`/`copy`/`thumbnail`/`thumbnail-skip`/`write-html`/`write-index-json`，含源/目标与哈希前缀），不写文件、不调用任何子进程（`sips` 探测只走 `LookPath`）。

`--thumb-width` 默认 `320`（`sips -Z <width>` 限制最长边）；设为 `0` 关闭缩略图。生产环境通过 `app.Runner.LookPath("sips")` 探测，macOS 自带 `/usr/bin/sips`；Linux CI 无 sips 时自动跳过缩略图，原图照常复制。测试用可注入的 `cli.FakeRunner` 打桩 `sips` 调用，并用临时目录中的真实 PNG 验证 macOS 上的真实缩略图路径（无 sips 的平台自动 skip）。

### 3.5 输出 Envelope 关键字段

`data` 含 `title`、`manifest_path`、`workdir`、`out_dir`、`apps`、`media`、`images`、`videos`、`thumbnails`、`thumbnail_tool`、`categories`、`checks[]`、`planned[]`（dry-run）、`warnings[]`，以及产物指纹 `html_path/html_bytes/html_sha256` 与 `index_json_path/index_json_bytes/index_json_sha256`；完整索引在 `data.gallery`（即 `index.json` 的同构模型）。JSON 默认经 `cli.RedactValue` 脱敏。

## 4. Agent 与 MCP 用法

```sh
# 机器可读 schema（含 flag 与安全分级）
spacepro schema qa gallery build --json
spacepro schema docs check-links --json

# MCP 工具目录（计数以 `make mcp-counts` / docs/MCP_TOOL_COUNTS.md 为准）
spacepro mcp tools --json                 # 默认只读目录，含 spacepro_docs_check_links
spacepro mcp tools --allow-write --json   # 全量目录，含 spacepro_qa_gallery_build
```

MCP 默认只读服务器暴露 `spacepro_docs_check_links`；`spacepro_qa_gallery_build` 是 `modify` 级写工具，仅在 `spacepro mcp serve --allow-write` 下出现与调用，只读服务器调用它会得到 `MCP_READONLY_BLOCKED`。MCP `tools/call` 与 CLI 走同一棵 Cobra 树和同一个 RunE（自动追加 `--json`），因此 `--check`、`--dry-run`、断言与退出码行为完全一致。

## 5. 与采集原语和现场流程的关系

画册是**展示与验收证据层**，不替代采集：真机截图/录屏仍用 [`xr capture-shot` / `xr capture-video`](../README.md) 或 `cast spatial-shot`，设备只读诊断见 [开发现场排查笔记](DEVELOPER_FIELD_NOTES.md) 与 [PICO 缺陷与坑登记表](PITFALLS_AND_HARDWARE_BUGS.md)，工具链与工作流见 [TOOLCHAIN_AND_WORKFLOWS.md](TOOLCHAIN_AND_WORKFLOWS.md)。典型节奏是：采集命令产出媒体 → 把文件与来源类别写进 manifest → `docs check-links` 保证文档引用不坏 → `qa gallery build --check` 预检 → 正式构建并把 `gallery/` 目录（或打包 zip / Release 资产）发给评审。

注意仓库 `.gitignore` 默认忽略 `*.png`、`*.jpg`、`*.mp4` 等大媒体扩展名：画册产物是可重建的构建产物，通常不提交媒体本身；需要把固定夹具纳入版本时，用 `git add -f` 或把媒体放在已跟踪的 `docs/media/`（优先 WebP）等位置。

## 6. 测试

```sh
go test ./internal/docs/ ./internal/qa/ -v
go test -race ./...
./scripts/zero-leak-audit.sh
```

- `internal/docs/check_links_test.go`：干净夹具（中文/空格/锚点/围栏/行内代码）、坏链+坏锚+未闭合围栏三类报告、`#L999` 超界锚点的 `Line` 指向链接源行（而非锚点目标行号）、成功/失败 Envelope 中 `broken`/`missing_anchors`/`fence_issues` 恒为数组、`--check-anchors=false`、默认目标集与 CI 非递归 `docs/*.md` 一致性、slug 表（含仓库真实中文锚点）。
- `internal/qa/yaml_test.go`：YAML 子集、同缩进序列、JSON manifest、类别别名与 slug，以及块标量保留空段落/整行 `#` 内容/行内 `# issue` 的回归。
- `internal/qa/gallery_test.go`：临时目录夹具端到端构建（FakeRunner 无 sips）、sips argv 打桩、macOS 真实 sips 缩略图、`--check`（含损坏索引与源字节/标题/增项三类漂移）、slug 碰撞 `x-3/x/x` 唯一路径回归、video/file kind 渲染（`<video>`/`lb-video`/`download`，mp4 不进 `<img>`）、中文标题 `<html lang="zh-CN">`、中文标题 `<html lang="zh-CN">`、`--dry-run` 无写无调用、缺文件/坏类别退出 2、重复构建字节幂等、JSON manifest 与参数校验。
- `internal/mcp/qa_docs_test.go`：两个新工具的只读/写集可见性与 `tools/call`（含 `MCP_READONLY_BLOCKED`）。
