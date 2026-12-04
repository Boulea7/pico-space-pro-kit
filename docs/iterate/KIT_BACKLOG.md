# PICO Space Pro Kit · 可直接开工待办清单（KIT_BACKLOG）

- 生成日期：2026-12-04
- 来源：四份只读侦察文件合并（架构与构建 arch、UX 评审 ux、平台对齐 parity、发布就绪 release；侦察时点 2026-12-04 13:00–13:10 本机实测）
- 用途：A–F 六个工作分区可在各自 git worktree 并行开工；每条待办含优先级、工作量、需求编号、文件范围、验收方式与真机要求
- 保密口径：本文档按公开可发布标准撰写，不含 IP 地址、设备序列号、内部主机名/群名、人名、令牌。需求编号（A1.x、F1/F2、I1–I9、H1/H6、G12、E7、C5/C7、R3/R6、X1–X21、DoD、Top15 #n）来自私有意图地图，编号释义见私有笔记；本文只保留编号与白话描述
- 优先级：P0＝阻断合并/发布/比赛准入或用户明确点名且有时限；P1＝本迭代应完成；P2＝增量能力与排期
- 工作量：S＝约 0.5 人日以内；M＝1–3 人日；L＝3 人日以上或跨包/跨应用
- 通用验收门（每个分区完成前必跑）：`go vet ./...`；`go test -race -count=1 ./...`（Go 改动时）；`npm --prefix tools/spatial-lint test` 与 `node tools/spatial-lint/cli.mjs --strict examples/`；`for s in scripts/*.sh; do bash -n "$s"; done`；`./scripts/zero-leak-audit.sh`；Markdown 本地链接检查（CI docs job 同款脚本）

## 一、现状一页纸

### 1. 已经做到的（开工基线，不要重复建设）

- CLI 底座：Go 单二进制 `spacepro`，13 个命令组、16 个域包、约 2.05 万行非测试 Go 代码；另有设备端静态守护 `spacepro-sshd`（交叉编译 linux/arm64）。Cobra 处理器三接口同构：人类 TTY、`--json/--ndjson` Envelope（契约 SchemaVersion 1.0.0）、薄 stdio MCP（工具目录由 Cobra 树动态派生，`readOnlyHint` 随 `Mutating` 注解）。错误映射确定性退出码 0–6，非交互确认立即退出、不挂起。
- 本机实测全绿（2026-12-04）：`go vet ./...`、`go build ./...`、`go test -race -count=1 ./...` 16 个包全部 ok；`tools/spatial-lint` 34/34 node:test 通过，`cli.mjs --strict examples/` 扫描 150 文件 0 error/0 warning；shell 脚本 `bash -n` 全过；Python 编译检查通过；`scripts/zero-leak-audit.sh` 输出通过。
- 发布与脱敏基线：GitHub Release v0.3.0（2026-12-03）附 darwin-arm64、linux-amd64、linux-arm64、spacepro-sshd-arm64 与 SHA256SUMS；MIT 许可。JSON 输出默认经 `RedactValue` 深扫脱敏（PEM 私钥、SSH 公钥、设备序列号模式、Bearer/各类 token 前缀、内部域名、内网地址段），`--no-redact` 可显式关闭；零泄漏审计在 CI 与本机均通过。
- PR 盘面：PR #1（功能集成分支 → main）五项检查全绿（Go Vet/Race/Cross-Build、Spatial UI Linter、Docs/Script/Zero-Leak、GitGuardian、AI review），MERGEABLE；#2–#11 十个 PR 均为草稿、base 为功能集成分支、GitHub 均报 MERGEABLE，各自独立 worktree 离线 `go build` 全部通过；但 #2–#11 的 GitHub 检查只有 GitGuardian（CI 触发器仅 main 分支），测试全绿目前只有本地与 PR 自述证据。
- 示例矩阵：14 个示例（79 个 .kt、28 个 .kts，含 Web/TSX、Unity、OpenXR 等）。`examples/webspatial-react` 材质实验室达到大厂局部线：令牌化 CSS、mask 渐变反光描边、60px 命中、焦点环、reduced-transparency/forced-colors、20+ Playwright 视觉断言；回声花园（echo-garden）、引力邮差（orbit-courier）、借景邮票（perspective-postcards）3D 美术与色板统一度高；描图台（tracing-table）有双 Stage 透视纸舞台、HMD 姿态+平面跟踪与三点标定文案；立体放映室（stereo-viewer）有单目深度估计、深度图导入、音轨/中断恢复与完整英文文案。
- 真机证据链（当日，只读复核）：CLI 回读实体头显三块 4K90 显示、两条 5GHz MLO 链路与已装 APK 摘要；`cast sample-check` 1920×1080@60.01fps、画面变化与 20/20 音频块有信号；13/13 交付 APK 实体读回与交付包相符；本地 QA 交付目录有 54 项验收材料与 12 篇中文评审（截图内容不抄入公开文档，证据位置见私有笔记）。
- 知识与规范：主树 `docs/` 顶层 27 篇 Markdown（架构与内置工具、419 行硬件坑表、Agent 上手 Playbook、zero-to-hero SKILL）；泳道分支另有 145 篇 docs（28 篇核查调研、8 份 PR 四视角评审、GAPS 缺口、合规包、质量门禁、设备验收规范、看板 W1–W57）。

### 2. 哪里不行（按阻断程度）

- 合并与计数工程：#2–#11 零人工评审痕迹（reviews/评论均为 0），评审只存在于泳道文档，8 份 PR 报告共性 P1 是真机证据缺失；MCP 工具数多处手写漂移——README 横幅写 64、正文写 68/39、v0.3.0 发布说明写 61；#3/#6/#8 各自把 68/39 改写为 70/41，#3 还在 `cmd/spacepro/main_test.go` 加入 `41/70` 硬断言，串行合并不顺延必红；#4/#11 共用 `spacepro app` 注册组、#9/#10 共用 `spacepro docs` 组；README 与 `skills/spacepro/SKILL.md` 被 7 个在途分支共同修改。
- 运行时与守护安全：基线 MCP 服务严格串行（每帧同步处理），一个长工具（soak-test、capture-video、gaming install、captions run 等）阻塞同一连接的 ping 与后续请求；缺执行超时、并发上限、输出截断、进度心跳与取消传播（草稿 PR #5 已实现，未合）。子进程经 `bytes.Buffer` 全量缓存 stdout/stderr，perfetto/logcat 类超长输出有内存膨胀风险。设备端 sshd 默认监听全部网卡的 2222 端口、Accept 握手无 deadline、无最大连接数/限速、主函数无信号处理。
- 平台对齐最后一公里：官方 pico-cli 仅在个别命令里 shell-out，缺统一适配层、PATH/版本探测与安装引导；官方 `setup --agent-tool` 的四家 Agent 挂载能力未吸收，kit 自有 `mcp install` 只注册自身 MCP、无 status 与挂载握手闭环；294 项系统 App Functions 只有通用 list/run 加静态三级分类，7 个高层子命令（系统状态/超时、视角 recenter、截图、剪贴板、输入）未做成一等命令，且只读 MCP 下 `interact act`、`emulator start`、`capture-shot --launch` 等写动作仍可旁路；PICO Connect 多屏增减与键鼠反向控制未产品化，第三屏达分配上限的 bug 未闭环（已发官方客服）；无 Windows 二进制与构建矩阵（用户 12-04 当面追加）；非技术用户首装第一步是 `make build`，无 install.sh、校验、签名与发布流水线；无线调试一键闭环未完成（零售固件无无线调试开关、四层桥诊断解析落空、整机重启后端口归零且 `/data/local/tmp` 服务不自启）；一键 root 只有只读检查与辅助脚本，缺备份/回滚/双闸门/授权提示方案包；官方反馈工单无工具链；坑库主表漏收 Microdroid 受保护虚拟机强拉触发看门狗复位、重启后临时目录服务不自启、头显 FLV 投屏断流三条已实测高价值坑。
- UX 整体未达「整套产品＝纯白液态玻璃大厂品」：Glass v1 设计系统只有文档、零实现零采用（文档引用的令牌目录在两个工作树均不存在，全仓无 `gk-`/`GlassTokens` 使用）；四套硬编码色板并存（描图台 Jade、放映室蓝灰、回声深青、webspatial 近黑）。描图台首窗内容集中在上 60%、下方约 40% 空白；标定引导仅 86×62dp 浅块加单个绿点，酷似未加载图片；权限拒绝后提示去设置但主按钮文案不变，像死路；直接用原始文件名当标题；透明度数值语义反向（默认 alpha .62 却显示 38%）；7 个 Kotlin 文件文案硬编码简体中文、无 values-en。放映室 390×460@1.2 字体调整页超长、宽窗底部样片被裁切且无滚动提示、双眼照片舞台上方留约 200px 空板、深度模型首次准备只有空板加一句文案。GazeDrop 四个配对符号为约 36px 黑色菱形且前两个视觉相同，「配对码一致」呈禁用浅青态但无原因。回声花园窄窗底部提示贴边近裁、宽窗白色植物名压亮背景无底板、底部不透明奶油栏与 3D 场景六株植物是重复双入口。全部截图看不到凝视光标/悬停放大/捏合态，hover 样式仅鼠标媒体。README 首图是信息最密的霓虹合成图（含第三方 IP 题材风险，违反门面密度约束 X7/R8），且 14 张成品应用图未进门面、无应用画廊。Compose 应用只有离屏截图与人工 JSON，无截图回归。
- 上架与真机闭环：7 个交付包仍是占位包名（`com.example.*`）或 `.debug` 包名，7 个包签名证书指纹相同（本地 debug 签名）；两份双语隐私政策草案的法定主体名称、隐私邮箱、生效日、适龄渠道均为方括号占位；商店图仅 GazeDrop、描图台两套共 25 个文件在本机备料目录（JPG<4MB、附 SHA256 台账），未入 kit 仓且不符合 `store/` 命名约定，点尺/视差/WebXR 素材基本为零或分辨率不足；所有示例缺最终签名包的佩戴端到端与连续 30 分钟 soak；#7 wear-guard 的 `keepawake install`+launchctl 引导+佩戴+拔 USB 复测明确未做；头显共享存储中残留一份含真实代理密码、UUID 与控制器密钥的 FlClash 配置（安全 P0，处置见第四节 U5，内部细节见私有笔记）。

### 3. 用户明确点名或不满意的点 → 意图地图编号

- 要「整套应用统一纯白液态玻璃大厂质感」，反对各应用各搞色板与扁平实底按钮：I1、I2、I5；DoD 第 3–5/7–9 条；反面清单 X4–X9；Top15 #7。
- 要「CLI 覆盖平台能力 + 非技术用户和 Agent 读完仓库即上手」：A1.1、A1.3、A1.4、A1.6；F1；Top15 #3（权重 20，现状：CLI 与 20 多篇文档已有，分发与官方 Agent 桥未闭环）。
- 12-04 当面追加「有线与 Windows」为人工需求回扫四项之首：parity A5（本清单 T17）。
- 要无线调试一键闭环、整机重启后服务还在：A1.9；Top15 #10。
- 要多屏/第三屏问题有闭环（含官方客服跟进）：Top15 #5；C7④。
- 点名坑库必须收齐三条实测坑：F2[强]。
- 反馈/工单要工具链，且「发出前给我看预览」：C7⑤；R3。
- root、改系统、动正在使用的网络/三屏必须当场授权：A1.2；R6。
- 赛事 12-19 提交硬指标：多窗口编排+30 分钟验收链 H1；立体转换平权 H6/Top15 #14；Motion Tracker 外设 E7；断网系统能力矩阵 G12。
- 12-04 明确要求待发布仓提交零 `Co-Authored-By` 尾注；本机 Claude Code 配置置空由本次工作流的配置步骤处理（第四节 U1）；已推送 PR 历史中的尾注若要清洗需重写+强推，须用户单独授权。
- 公开材料零泄漏（IP/序列号/内部地址/凭据/内部主机群名/人名）：DoD 第 14 条；反面清单 X1/X7/X21；`scripts/zero-leak-audit.sh` 为硬门禁。

## 二、待办表

说明：编号 T01 起按优先级排序；「对应需求编号」为侦察文件中的意图地图/对齐条目编号；分区见第三节；跨区接线规则见第三节末。

| 编号 | 标题 | 优先级 | 工作量 | 对应需求编号 | 涉及的目录或文件 | 工作分区 | 验收方式（测试或截图） | 是否需要真机 |
|---|---|---|---|---|---|---|---|---|
| T01 | 11 个 PR 串行合并为集成分支，每步跑门禁并记录 MCP 计数台账 | P0 | L | 发布门禁；F1；N5；arch 第28条；release B10 | 集成分支；共享触点 `cmd/spacepro/main.go`、`cmd/spacepro/main_test.go`、`README.md`、`skills/spacepro/SKILL.md` | A | 顺序：先吸收 PR#1 评审修复 → #2/#7（零计数增量）→ #5 → #3/#6/#8 逐个顺延计数（41/70→43/72→45/74）→ #4/#11 app 组 → #9/#10 docs 组；每步 `go vet`、`go test -race` 目标包、spatial-lint strict、`mcp tools --json` 计数；合并后 CI 全绿；冲突解法留台账 | 否 |
| T02 | 修复 PR#1 阻断缺陷 M1：stereo-viewer 播放出错后音频永久不可恢复 | P0 | M | PR#1 四视角评审阻断项；UX#12 | `examples/stereo-viewer/app/src/main/kotlin/dev/spacepro/stereo/.../MovieAudio.kt`（错误与恢复段）、`ViewerScreen.kt` | C | 新增音频错误/中断恢复测试，复现「播放报错后音频永久静音」路径转绿；390×460 调整页与音频中断提示截图 | 是（音频中断佩戴回归） |
| T03 | 修复 PR#1 阻断缺陷 M2：echo-garden 无 `?stage=` 进入 XR 时清空存档 | P0 | S | PR#1 四视角评审阻断项 | `examples/echo-garden/web/app.mjs`（stage 分支约 162 行）、`lifecycle.mjs` | D | node 测试覆盖无 stage 参数进入路径，断言存档不被清零；浏览器复现并截图存档前后状态 | 是（XR 态回归，可后补） |
| T04 | CI 触发扩展到 feat/* 集成分支并补齐门禁作业 | P0 | M | release B11/D20；arch 第8条 | `.github/workflows/ci.yml`（触发器与 job） | A | PR/推送目标含功能分支时三个 job 全绿；Go race 全量、spatial-lint、docs 链接/脚本/零泄漏；预留 Gradle 与 Web 视觉作业入口 | 否 |
| T05 | MCP 工具计数改为同源动态门禁，消除硬编码断言 | P0 | M | parity A11；N5；F1 | `cmd/spacepro/main_test.go`（#3 的 41/70 硬断言）、`internal/mcp/server.go`、`Makefile`（新增计数目标） | A | 测试按注册表动态累计只读/总数；人为增删工具时测试失败；`make mcp-counts` 输出真值表；合并后实测约只读 52–53/总 91–92，以实测为准 | 否 |
| T06 | README、SKILL、发布说明的工具数统一引用实测真值 | P0 | S | parity A11；release C15 | `README.md`（横幅 64、正文 68/39）、`skills/spacepro/SKILL.md`、`skills/spacepro-zero-to-hero/SKILL.md` | E | 文档数字与 T05 输出一致；旧数 64/61/41/70 无残留；Markdown 链接检查通过 | 否 |
| T07 | 抽取唯一 Glass 令牌包并在两个 Web 应用落地 | P0 | L | UX#1；I1/I2；DoD 第3–5条 | 新 `examples/shared/glass-tokens/`（tokens.css、Kotlin 常量生成模板、使用说明）；`examples/webspatial-react/src/tokens/spatial-tokens.css`、`examples/echo-garden/web/style.css` | D | 令牌包构建/校验通过；webspatial 既有 20+ Playwright 断言全过；白态/黑态对照截图；四套旧色板在 Web 侧清零 | 否 |
| T08 | 描图台与放映室 Compose 接入统一令牌，拆分选中态与主操作色 | P0 | L | UX#1/#9；Glass v1 第3条 | `examples/tracing-table/.../TraceControls.kt`（色板与 TraceButton）、`examples/stereo-viewer/.../ViewerScreen.kt`（色板与分段选中） | C | 截图对比无 Jade/蓝灰硬编码；选中分段＝浅底深字、主行动＝深墨实底；60dp 命中与焦点环检查 | 是（佩戴观感） |
| T09 | 描图台首窗布局修复：主按钮固定底部安全区、预览卡放大居中 | P0 | M | UX#3；I2 | `examples/tracing-table/.../TraceControls.kt`（TraceWelcome 约 70–95 行） | C | 多尺寸（含窄窗）截图首窗内容垂直分布均衡、下方无约 40% 空洞；纳入截图回归 | 是 |
| T10 | 描图台标定引导重做：纸面四角 L 标＋1/2/3 进度节点＋当前角脉冲 | P0 | M | UX#5 | `TraceControls.kt`（CornerGuide 约 176–193 行、进度文案约 154 行）、`app/src/main/res/drawable/calibration_leaf.xml` | C | 产出第 1/3、2/3、3/3 步截图序列与状态测试；引导不再像未加载图片 | 是（三点标定精度用户验收） |
| T11 | 描图台权限拒绝态、友好文件名、透明度语义三项修正 | P0 | S | UX#6/#7/#10 | `TracingApp.kt`（拒绝提示与跳设置）、`TraceControls.kt`（主按钮、ReferenceInfo、透明度取值）、`ReferenceImage.kt` | C | 拒绝权限态截图（主按钮变「去系统设置开启」＋图标＋状态条）；内置图固定友好名、原始文件名降副标题；透明度改「不透明度」直显 | 是（权限流程） |
| T12 | 描图台完整中英文 i18n | P0 | L | UX#8；DoD#7；I6 | `examples/tracing-table/app/src/main/res/values/strings.xml`、`values-zh/strings.xml`、新增 `values-en/strings.xml`；7 个 Kotlin 文件硬编码文案 | C | 文案全部外提；英文资源完整；硬编码中文扫描（白名单除外）；英文界面截图；Gradle 单测通过；供体双语文案迁入前核许可证 | 否（截图验收） |
| T13 | 放映室窄窗/大字裁切修复：滚动提示＋样片横向 chip 行 | P0 | M | UX#11 | `examples/stereo-viewer/.../ViewerScreen.kt`（调整面板约 114–115 行等） | C | 390×460@1.2 字体截图回归固化；宽窗底部「内置样片」第二颗不被裁切；面板有底部渐隐/滚动提示 | 是 |
| T14 | 放映室舞台适配与深度模型加载态（骨架/进度/取消） | P0 | M | UX#12 | `ViewerScreen.kt`、`MonocularDepth.kt`、`FrameDepth.kt` | C | 媒体 ContentScale.Fit 居中＋舞台匹配底色；首次深度准备有骨架/进度/取消；宽窗与窄窗截图 | 是（深度模型首备） |
| T15 | 描图台/放映室 Compose 截图回归门禁（Roborazzi 或等价方案） | P0 | M | UX#19；release D20 | 两个 Android 应用的 `src/test` 或 `src/androidTest` 截图测试与快照；CI 作业由 A 区 T04 接线 | C | `./gradlew testDebugUnitTest` 含截图断言通过；快照入仓；390×460@1.2、60dp 命中、白/黑环境为必测场景 | 否 |
| T16 | 非技术用户一键安装脚本 install.sh（下载 Release＋校验 SHA256＋PATH 引导） | P0 | M | parity A8；A1.3；Top15 #3；泳道 T25 | 新 `install.sh`（仓库根）、`Makefile` | A | 干净 macOS/Linux 环境按脚本走通；校验失败即中止；`bash -n`；`--dry-run` 输出；不要求本机先有 Go | 否 |
| T17 | Windows x64 交叉构建与发布资产矩阵（含 macOS 专属能力隔离） | P0 | M | parity A5；用户 12-04 当面追加 | `Makefile`（资产目标）、`.github/workflows/ci.yml`、`internal/mac/`（构建标签/降级） | A | `GOOS=windows GOARCH=amd64 go build ./...` 通过；CI 增加 Windows 交叉构建；Release 附 windows 压缩包与 SHA256；macOS 专属命令在 Windows 返回明确「仅 macOS」错误 | 是（Windows 宿主实测待用户机器） |
| T18 | 多窗口编排＋30 分钟无崩溃 soak 比赛验收链 | P0 | L | parity B21；H1（12-19 截止）；比赛三赛道共同要求 | `internal/xr/dev_perf_workspace.go`（固定预设）、`internal/xr/inspect_capture.go`（soak-test） | B | 窗口编排与 soak 命令单测（fixture）；真机「多窗口＋30 分钟」JSON 报告（崩溃/内存/帧率）；报告模板接 T19 | 是（必须） |
| T19 | 真机验收脚本与 JSON 记录模板（八步验收 runbook 可执行化） | P0 | M | release F28；C5；`docs/DEVICE_ACCEPTANCE_SPEC.md` | 新 `scripts/acceptance/` 或 `scripts/accept-*.sh`、验收记录模板 | F | `bash -n` 与 dry-run；用已有 CLI 回执样本（display/wireless/apk/cast）校验模板字段；脚本可驱动 snapshot/install/display-check/sample-check/soak | 是（用户时间窗执行，Agent 不代勾） |
| T20 | webspatial 白态试片舞台加 1px 反光发丝边/轻内阴影 | P1 | S | UX#4 | `examples/webspatial-react/src/styles.css`（白舞台约 183–185 行、mask 描边约 218–236 行） | D | white-desktop/black-desktop 对照视觉断言：白态舞台与选项卡边缘可辨；不破坏既有 20+ 断言 | 否 |
| T21 | Web 视觉断言套件迁入仓内并接入 CI | P1 | M | UX#19；release D20 | `examples/webspatial-react/` 下视觉 QA 套件（现仅存于本地 build 产物目录） | D | 套件可在仓内 `npm` 运行并在 CI 执行；20+ 断言与白/黑、窄窗场景；截图产物归档策略明确 | 否 |
| T22 | 回声花园窄窗安全区 padding 与场景标签底板/文字阴影 | P1 | S | UX#15 | `examples/echo-garden/web/style.css`（`.foot` 约 122 行、植物名标签约 99–103 行） | D | 390px 宽度截图：底部提示不贴边；亮背景上白色植物名可读；安全区变量生效 | 是（空间态回归） |
| T23 | 回声底栏玻璃化与场景凝视高亮；引力邮差双瞄准梳理 | P1 | M | UX#16 | `examples/echo-garden/web/style.css`（底栏约 93–118 行）、`app.mjs`/场景交互；`examples/orbit-courier/` | D | 桌面降级保留、空间态底栏改玻璃 chrome；场景可点物有凝视高亮/捏合回弹；桌面与空间态截图/录屏 | 是 |
| T24 | Web 示例统一眼手反馈态（gaze 焦点环、1.025 放大、0.965 按压回弹） | P1 | M | UX#17；DoD#9；I9 | `examples/webspatial-react/src/styles.css`（hover 媒体约 237–239 行）、echo-garden、perspective-postcards、orbit-courier 交互层 | D | 组件状态测试与截图覆盖凝视/按压态；PR 素材补眼手操作帧 | 是 |
| T25 | Compose 应用眼手反馈态与触觉桥接入 | P1 | M | UX#17；DoD#9 | tracing-table、stereo-viewer、`examples/controller-tracker-harness/`（SpatialHapticBridge） | C | 凝视焦点环/放大/按压回弹的状态截图或仪器测试；触觉桥在 harness 可演示；真机凝视验收 | 是 |
| T26 | GazeDrop 配对符号可核对性重做（放大、形色差异、可见名称、备选码） | P1 | M | UX#13 | GazeDrop 应用源码仓（不在本 kit 仓 examples/ 内，路径待核，见私有笔记）；商店备料目录 | C | 符号 ≥56px、四个符号形状/色彩可区分、显示可见名称、禁用态说明条件；另备数字或词组码；读屏名称已补需保持；真机配对核对 | 是 |
| T27 | controller-tracker-harness 配对/5 秒校准/关节流/磁干扰漂移预警完善 | P1 | M | parity B16；E7；泳道 T28 | `examples/controller-tracker-harness/`（含 `spatial/SpatialHapticBridge.kt`） | C | Gradle 构建与截图；配对→校准→24 关节流 HUD 流程；真机 Motion Tracker 与手柄 HyperSense 验证（硬件已到货、零实测） | 是 |
| T28 | 商店素材入库、命名约定与 SHA256/尺寸台账 | P1 | M | release F27；UX#14 | 新 `store/` 或 `docs/store/assets/`；现有 25 个媒体在本机 QA 备料目录（位置见私有笔记） | E | 按 `store/` 命名约定入库；JPG<4MB、尺寸达标、SHA256 台账；校验脚本通过；入库前逐张脱敏审查 | 是（补录最终签名包真实传输/保存画面） |
| T29 | 描图台/GazeDrop 等双语隐私政策正式稿与商店合规文案 | P1 | L | release C17/F26 | `docs/store/`（新）隐私模板与各上架应用文案；占位草案在本机备料目录 | E | 方括号占位符清零扫描；双语稿评审；法定主体/邮箱/生效日由用户提供（U4）；部署后公开 URL 可访问 | 否 |
| T30 | README 门面换 hero 图、新增「作品与界面」画廊、IP 口径处理 | P1 | M | UX#2/#18；R8；X7 | `README.md`（首图约 70–82 行）、`docs/media/`（14 张成品图）、`docs/IP_RENAME_MAP.md` | E | README 渲染截图；本地链接检查；hero 换材质实验室或回声实机帧；霓虹合集移游戏分区并做原创皮肤/IP 标注（口径用户拍板 U9） | 否 |
| T31 | README Quick Start 重组为四条路径并补「数据与隐私」段 | P1 | M | parity A8；release C14/C16；A1.3 | `README.md`（Quick Start 约 244–260 行、Security 段约 339–344 行）、`docs/AGENT_ONBOARDING_PLAYBOOK.md`、`skills/spacepro-zero-to-hero/SKILL.md` | E | 四条路径：下载 Release 校验 / install.sh（T16）/ 源码构建 / Agent 三行提示词；按文档在干净环境走通；隐私段说明 adb/设备数据仅本机与审计脱敏入口 | 否 |
| T32 | 坑库主表归并三条强坑与 #7 USB 固化条目并加锚点 | P1 | M | parity A9；F2[强]；release H36 | `docs/PITFALLS_AND_HARDWARE_BUGS.md`、`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md`（Microdroid 约 118–121 行）、`docs/WIRELESS_AND_NETWORKING.md`（约 49/81 行）、`docs/CAST_SAMPLE_CHECK.md` | E | 新增三条「现象→检测命令（含 `cast flv-check`/`sample-check`）→恢复」主表条目；USB 固化坑并入；锚点与链接检查通过 | 否 |
| T33 | 质量门禁与设备验收规范迁入主干 docs 并登记 README 索引 | P1 | S | release H37 | `docs/DOD_QUALITY_GATE.md`、`docs/DEVICE_ACCEPTANCE_SPEC.md`（现仅泳道分支）、`README.md` 文档索引 | E | 链接检查通过；门禁 L8/L9 等条目可执行、与 CI 实际作业一致；外部贡献者可见 | 否 |
| T34 | 泳道高价值知识库归并主干：评审/GAPS/合规/能力地图，去重脱敏 | P1 | L | arch 第27条；release H35 | `docs/handoff/`、`docs/research/`、`docs/reviews/`、`docs/compliance/`、`docs/CAPABILITY_MAP.md` 等 | E | 归并后 `zero-leak-audit.sh` 通过；链接检查；公开脱敏评审（无内部主机/群名/人名/凭据/IP）；与 T01 合并顺序协调 | 否 |
| T35 | BUG_REPORTS 台账与双语报告模板迁入主干 | P1 | S | parity A10；M08 | `docs/BUG_REPORTS.md`（现仅泳道分支）、报告模板 | E | 链接检查；台账经零泄漏审计；模板含复现步骤/设备信息占位/脱敏提醒；发送链路由 T44 实现 | 否 |
| T36 | 官方 pico-cli 一等适配层（探测/版本/安装引导/全命令面封装） | P1 | L | parity A1；A1.1/A1.6 | 新 `internal/picocli/`；`internal/xr/inspect_capture.go`（缺包提示约 99–101 行）；`docs/TOOLCHAIN_AND_WORKFLOWS.md`；`cmd/spacepro/main.go` 装配由 A 接线 | B | 假 pico-cli 输出 fixture 单测（PATH/版本探测、命令映射）；`spacepro pico-cli --json` 契约测试；本机已装 pico-cli 时手工对照全命令面 | 是（设备命令面） |
| T37 | Agent 挂载闭环：`mcp install` 增加 status/握手并衔接官方 agent-tool | P1 | M | parity A2；A1.4/A1.3；PR#2 | `internal/mcp/`（install 写入器与新增 status）、`cmd/spacepro/`；与 `spacepro skill export` 协同 | A | 扩展 PR#2 的 12 组临时 HOME 单测：六类 Agent 配置同键合并、`.bak` 备份、确认门、幂等；挂载后握手冒烟；无 `mcp status` 缺口补齐 | 否 |
| T38 | 294 项 App Functions 高层子命令与动作级写注解/只读门禁下沉 | P1 | L | parity A3；泳道 T24 | `internal/xr/app_function.go`（目录与执行约 108/196 行）、各命令注册的 Mutating 注解 | B | 7 个高层命令（system status/timeout off、view recenter、screenshot、clipboard、input）fixture 单测；只读 MCP 下写动作一律 `MCP_READONLY_BLOCKED` 表驱动测试（含 interact/emulator/capture/scene/spatialml） | 是（status/recenter/screenshot 等） |
| T39 | PICO Connect 多屏增减与键鼠反向控制产品化 | P1 | L | parity A4；Top15 #5；C7④ | `internal/xr/dev_perf_workspace.go`（固定预设约 296 行）、新 connect 域文件 | B | 系统 7 个 assistant App Functions 封装与 fixture 单测；真机增删屏幕/键鼠反控 JSON 回执；第四屏上限 bug 复现与官方结论闭环（U7） | 是（必须） |
| T40 | 无线调试一键闭环（四层桥诊断解析修复与冷启动重连） | P1 | L | parity A7；A1.9；Top15 #10；M01 | `internal/wireless/bridge.go`（约 1007 行）及无线诊断解析 | B | toybox awk 兼容样本解析单测（修复 listening_ports/mdns_services 落空）；真机 `wireless status --json` 非 null；重启后冷启动重连记录 | 是 |
| T41 | 设备端 `/data/local/tmp` 服务自启与无线一键脚本链路 | P1 | M | parity A7/A9 | `scripts/bootstrap-wireless-kit.sh`、`scripts/bootstrap-ssh.sh`、`scripts/one-click-setup.sh`；sshd 自启单元 | F | `bash -n`；dry-run；真机整机重启后 5555、sshd、隧道自动恢复的验收记录 | 是 |
| T42 | 一键 root 安全方案包（备份/回滚/双闸门/保修与授权提示） | P1 | M | parity A6；A1.2；M13 | `internal/system/`（root-check 约判定 locked_retail，扩展编排） | B | 全流程 dry-run；备份/回滚在临时目录单测；无 TTY 时 exit 4 不自动批准；授权提示文案评审 | 是（执行需用户当场授权 U?） |
| T43 | root 辅助脚本加固（备份、回滚、授权闸门） | P1 | M | parity A6 | `scripts/spacepro-root-helper.sh`（189 行） | F | `bash -n` 与 shellcheck（如可用）；`--dry-run`；临时目录备份/回滚演练；不含任何凭据输出 | 是（授权后） |
| T44 | 官方反馈/工单命令链（双语报告模板＋预览－授权－发送） | P1 | M | parity A10；C7⑤；R3；用户已授权第三屏反馈 | 新 `internal/feedback/`（或 xr 内域）、`internal/xr/app_function.go`（feedback 7 函数含高危 submit） | B | 报告模板渲染与脱敏单测；默认只生成预览不落发送；发送需显式 `--yes` 与交互确认；与 T35 台账联动 | 是（真实发送由用户本人点击） |
| T45 | 新增 `xr mesh`：dToF 网格/平面语义/场景捕获与多格式导出 | P1 | L | parity B12；对标商店带尺寸平面图 | `internal/xr/` 新域文件与导出器（SVG/DXF/PDF/GLB/PLY） | B | 录制夹具数据导出单测；`spacepro xr mesh --json` 契约；真机网格/平面探针与导出样图 | 是 |
| T46 | 新增 `xr anchors`：空间锚点/持久化/共享与图像房间动态物体追踪 | P1 | L | parity B13 | `internal/xr/` 新域文件 | B | 锚点 list/export/重定位校验 fixture 单测；真机（每应用上限 1024）验证 | 是 |
| T47 | 新增 `xr tracker`：Motion Tracker 全身/物体追踪与手柄 HyperSense 触觉 | P1 | L | parity B16；E7；泳道 T28 | `internal/xr/` 新域；文档 `docs/CONTROLLERS_AND_TRACKERS.md` 更新归 E | B | 配对/5 秒校准/24 关节 200Hz 流/磁干扰预警命令单测；真机实测（硬件 12-04 到货） | 是 |
| T48 | 新增 `xr camera-stream`：彩色 VST 原生帧/光照估计/键盘透视状态 | P1 | L | parity B17 | `internal/cast/cast.go`（camera 通路约 425–447 行）、`internal/xr/` | B | 命令契约与帧采集单测；真机双目 RGB 帧与光照 JSON；Camera2 能否取 VST 人脸关键点列为待核 | 是 |
| T49 | SpatialML/SecureMR NPU 沙箱推理做成可执行 recipe 闭环 | P1 | M | parity B18；PR#9 recipe 框架；泳道 T39 | recipe/spatialml Go 域（PR#9 合并后）、`examples/spatialml-litert/`（C 联动）、`docs/RECIPES.md`（E） | B | recipe list/show/run 单测；Python 校验器 py_compile；Pipeline Zoo 安装/模型体检/NPU 基准/readback 探针真机跑通 | 是 |
| T50 | 新增 `xr display`：显示模式/HDR/刷新率一等查询切换 | P1 | M | parity B19；泳道 T29 | `internal/xr/`；`docs/DOCK_AND_DISPLAY_GUIDE.md` 更新归 E | B | 19 档刷新率与 HDR 格式解析 fixture；真机切换后 dumpsys/回读一致；PDC 60fps profile 试验 | 是 |
| T51 | `xr dock dp-input`：DP_IN 信号格式/链路训练/EDID/源端对照结构化诊断 | P1 | M | parity B20；Top15 #5；泳道 T30 | `internal/xr/`（dock-status 已有通路扩展） | B | EDID/链路训练样本解析单测；真机 HDMI 4K30 与 USB-C 协商后三屏重建记录复核 | 是 |
| T52 | 新增 `xr assistant` 域：PICO Assistant/VUI 与端侧 AI Kernel 只读查询 | P1 | L | parity B22 | 新 `internal/assistant/`（104 函数目录） | B | 函数目录 fixture 与只读查询测试；VAD/关键词/快捷指令识别只读探针真机验证 | 是 |
| T53 | 新增 `xr stereo`：单目转立体/眼序校验/SBS·OU 解包流水线 | P1 | L | parity B23；H6；Top15 #14；泳道 T51 | `internal/xr/` 新域；`examples/stereo-viewer/`（C 联动） | B | 合成素材眼序校验与解包单测；真机转换样片与双眼融合验收；第三方付费复刻的合规边界由用户拍板（U9） | 是 |
| T54 | 补 `docs/OFFLINE_OS6_MATRIX.md`：断网时商店/助手/云数据/投屏/账号/锚点逐项矩阵 | P1 | M | parity B24；G12 | 新 `docs/OFFLINE_OS6_MATRIX.md`、更新 `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md` | E | 每项标注可用/降级/待真机及证据；链接检查；飞行模式冷测补证据 | 是（冷测） |
| T55 | MCP 并发运行时（PR#5）合并后加固与 race/压力验证 | P1 | M | arch 第18条；PR#5 | `internal/mcp/server.go`（串行 ServeStdio 约 152–170 行） | A | `go test -race -count=20 ./internal/mcp/...`；长工具执行时 ping 不阻塞的集成测试；120s 超时、4 并发、每设备写锁、256KiB 截断、心跳、取消传播逐项测试 | 否 |
| T56 | 子进程输出流式化与内存防护（大输出不再全量缓冲） | P1 | M | arch 第19条；PR#5 截断/PR#8 流式 redact | `internal/cli/runner.go`（Exec 与 RunWithEnv 约 41–75 行） | A | 超大 stdout/stderr fixture 流式测试并断言内存上限；`-race`；perfetto/logcat 类命令真机抽样 | 否 |
| T57 | 设备端 sshd 守护安全加固：默认绑定收敛、握手 deadline、限连限速、信号处理 | P1 | M | arch 第20条 | `cmd/spacepro-sshd/main.go`（默认监听约 40/77 行、Accept 约 83–90/146–152 行、main 无信号处理） | F | 单测覆盖绑定默认值、握手超时、最大连接；本机连接冒烟；头显 SSH 与反向转发回归 | 是 |
| T58 | one-click-setup 与新分发路径/新命令对齐维护 | P1 | S | arch 第24条；release C12 | `scripts/one-click-setup.sh`（746 行） | F | `bash -n`；`--dry-run` 全段输出评审；`--skip-*` 组合矩阵；与 install.sh（T16）、Windows（T17）口径一致 | 否 |
| T59 | flclash-picker 工具与私有 profile 交接卫生 | P1 | S | arch 第1/24条 | `tools/flclash-picker/`（Gradle/Kotlin）、`scripts/install-flclash-apk.sh` | F | Gradle 离线构建通过；zero-leak 审计；仓库与工具目录内无真实 profile/密码/UUID/密钥；缓存目录保持忽略 | 否 |
| T60 | 新增 PR/Issue 模板与贡献证据清单 | P1 | S | release A7 | 新 `.github/PULL_REQUEST_TEMPLATE.md`、`.github/ISSUE_TEMPLATE/` | A | 新建 PR/Issue 可见模板（描述/测试/真机证据/计数变化/尾注策略清单）；CI 与审计绿 | 否 |
| T61 | 主树未跟踪项与 .gitignore 卫生，防误提交根目录二进制 | P1 | S | arch 第11条；release F25⑥ | `.gitignore`（现忽略 `bin/` 与 `*-arm64`）、根目录 `spacepro-sshd` 产物、根 `AGENTS.md`；`skills/ego-qa/`、`skills/pico-ego-qa/` 归属按 U10 由 E 处理 | A | `git status` 干净或逐项入库/忽略；`git add .` 预演不含 6.6MB 二进制；zero-leak 通过 | 否 |
| T62 | 发布产物重建与 SHA256 流水线（四平台二进制＋校验和＋说明计数同源） | P1 | M | release F25⑤/C13；v0.3.0 口径过期 | `Makefile`、`.github/workflows/`（发布作业可选）、`bin/SHA256SUMS.txt` 生成约定 | A | 本地重建 darwin-arm64/linux-amd64/linux-arm64/sshd-arm64 并校验 SHA256；Release 说明数字取 T05 真值；实际发布点击归用户（U2） | 否 |
| T63 | 示例正式包名与 release 签名配置（keystore 不入库） | P1 | M | release F26 | 各 `examples/*/build.gradle.kts`（占位 `com.example.*`、`*.debug`）、签名属性模板 | C | 用测试 keystore 跑 `assembleRelease` 成功；包名与签名指纹核验；配置从环境/本地属性读取；真机安装读回 | 是 |
| T64 | 参赛/商店示例拆独立仓与发布工程边界 | P1 | L | release F26/F27 | 新示例仓与远程（建仓/推送需用户授权 U2）、各示例工程与素材/隐私边界 | A | 新仓 CI（lint/单测/截图）绿；隐私政策（T29）、素材（T28）、签名（T63）就位后再切；本仓保留可构建快照 | 否（外部写需授权） |
| T65 | 新增 `xr eye-probe`：眼动数据流/ETFR 注视点渲染/眼动校准一等命令 | P2 | M | parity B14 | `internal/xr/` 新域 | B | 探针输出 schema 测试；真机眼动流与 `recalibrate_eye_tracking` 验证；WebXR 自然输入 OTA 状态跟踪 | 是 |
| T66 | 面部追踪两条数据路径对照探针（Camera2 人脸统计 vs 平台面部扩展） | P2 | S | parity B15；泳道 T39 | `internal/xr/` 探针 | B | 两路径对照 JSON 与单测；真机裁决宣传口径（SpatialML Cranium/blendshape 与代码是否相符），结论前不写死能力文案 | 是 |

表外关联：安全 P0（设备残留凭据配置删除与轮换）不适合作为代理自主开发项，列入第四节 U5，由用户授权后 F 区提供核查/清理脚本配合。

## 三、工作分区说明（A–F，文件范围互斥，可六 worktree 并行）

总原则：每个分区只允许修改本区目录/文件范围内的路径；六个代理从同一基线各切一个 git worktree 同时开工。需要改共享装配或契约文件（`cmd/spacepro/main.go` 注册行、`.github/workflows/ci.yml` 作业接线、`README.md`/`skills/` 文案）的，不在本区分支直接改，而是产出补丁或交接说明，由对应文件属主分区（A 或 E）在集成分支落地。T01 合并轨是唯一的串行集成动作，由 A 区在集成分支执行；其余 T02–T66 均可在各自 worktree 并行。建议基点：T01 完成后的集成分支；若要立即并行，可从 PR #1 head（功能集成分支 `feat/white-spatial-starters`）切出，因各区路径互不重叠，合并冲突面最小。

### A 区 · 集成合并与 CLI/MCP 内核
- 目录/文件范围（仅此范围可改）：`.github/`（含 `workflows/ci.yml`、PR/Issue 模板）、`Makefile`、`go.mod`、`go.sum`、`.gitignore`、根 `install.sh`（新增）、根 `AGENTS.md`、`cmd/spacepro/`（main.go 装配、main_test.go 契约、命令实现）、`internal/cli/`、`internal/mcp/`、`internal/app/`（PR #4 新增包）、`tools/spatial-lint/`。
- 承担待办：T01、T04、T05、T16、T17、T37、T55、T56、T60、T61、T62、T64。
- 关键约束：T01 合并 PR 时会把各 PR 对 `README.md`、`skills/`、`docs/` 的改动带入集成分支，这是集成动作；合并完成后的文档增量修改归 E 区。计数真值以 `spacepro mcp tools --json` 为准，A 区出机器可读结果，E 区引用。CI 新增 Gradle/Playwright 作业时只改 `.github/`，测试代码由 C/D 区提供。

### B 区 · 设备能力与平台对齐 Go 域
- 目录/文件范围：`internal/` 下除 `cli/`、`mcp/`、`app/` 外的全部包（`xr/`、`cast/`、`wireless/`、`system/`、`gaming/`、`mac/`、`captions/`、`netdeck/`、`gazedrop/`、`offline/`、`schema/`、`adb/`，以及新增 `picocli/`、`feedback/`、`assistant/` 等域包）；`tools/spatial-cast/`。
- 承担待办：T18、T36、T38、T39、T40、T42、T44、T45、T46、T47、T48、T49（Go 部分）、T50、T51、T52、T53、T65、T66。
- 关键约束：新命令组一律在本包内实现 `Register*Commands(root, app)` 与离线 FakeRunner 测试；`cmd/spacepro/main.go` 的装配行由 A 区集成接入，B 区在交接单写明注册函数与预期命令名。所有写动作必须带 `Mutating` 注解，只读 MCP 门禁测试归 T38。涉及真机的条目先交 F 区脚本/用户时间窗（T19）。

### C 区 · Android/Compose 示例与截图回归
- 目录/文件范围：`examples/tracing-table/`、`examples/stereo-viewer/`、`examples/controller-tracker-harness/`、`examples/spatial-measure/`、`examples/spatial-compose-kotlin/`、`examples/unity-spatial/`、`examples/openxr-native/`、`examples/display-cadence/`、`examples/spatialml-litert/`（含 Python 校验器）。仓外 GazeDrop 应用源码仓单独开 worktree/仓处理（T26，位置待核见第五节 V3），不与本仓任何分区重叠。
- 承担待办：T02、T08、T09、T10、T11、T12、T13、T14、T15、T25、T26、T27、T49（Kotlin/Python 部分）、T63。
- 关键约束：T07 的 Kotlin 令牌常量由 D 区令牌包提供生成模板；C 区把生成的常量文件放在各应用自己的源码树内并拥有副本，不直接依赖 `examples/shared/`（保证各自 worktree 可独立构建）。截图测试快照归 C 区；CI Gradle 作业接线归 A 区 T04。

### D 区 · Web 示例与统一设计令牌
- 目录/文件范围：`examples/webspatial-react/`、`examples/echo-garden/`、`examples/perspective-postcards/`、`examples/orbit-courier/`、`examples/webxr-webspatial/`；新增 `examples/shared/glass-tokens/`（唯一令牌源：CSS 令牌、Kotlin 常量生成模板、迁移说明）。
- 承担待办：T03、T07、T20、T21、T22、T23、T24。
- 关键约束：`examples/shared/` 仅 D 区可改；令牌包必须同时产出 Web 可用 CSS 与 C 区可消费的 Kotlin 常量模板。Web 视觉断言套件（T21）留在 `examples/webspatial-react/` 内，不新建顶层工具目录。

### E 区 · 文档、知识库与发布门面
- 目录/文件范围：`README.md`；`docs/` 全部内容（含 `docs/iterate/` 本清单、`docs/media/`、新增 `docs/store/`、`docs/OFFLINE_OS6_MATRIX.md`）；`skills/spacepro/`、`skills/spacepro-zero-to-hero/`；新增顶层 `store/`（若采用该素材目录约定）。
- 承担待办：T06、T28、T29、T30、T31、T32、T33、T34、T35、T54。
- 关键约束：E 区不写产品 Go 代码；所有工具计数引用 A 区 T05 真值，命令行为以合并后 `--help`/schema 为准；归并泳道文档时必须过零泄漏审计与链接检查，公开稿不得出现 IP、序列号、内部主机/群名、人名、凭据，内部细节统一写「见私有笔记」。当前 Claude 泳道存在每 5 分钟自动提交 docs/ 的审计进程，E 区开工前按第五节 V1 处理。

### F 区 · 设备链路脚本、守护进程与真机验收工程
- 目录/文件范围：`cmd/spacepro-sshd/`；`scripts/` 全部脚本与 `scripts/publish-leak-allowlist.txt`；`tools/flclash-picker/`。
- 承担待办：T19、T41、T43、T57、T58、T59。
- 关键约束：`scripts/zero-leak-audit.sh` 被 A 区 CI 调用但归 F 区维护，A 区只调用不修改。所有系统级脚本必须保留 `--dry-run`/`--yes`/`--skip-*` 与无 TTY 不自动批准语义；涉及 root、写 authorized_keys、改设备网络、删除设备文件的动作只开发与 dry-run，真实执行列入第四节用户事项。

### 并行编排与集成顺序
1. 第 0 步（编排者）：确定集成基线分支与六个 worktree 基点；处理泳道 docs 自动提交（V1）。
2. 第一批并行：A 区 T01 合并轨先行（或与各区从 PR#1 head 并行）；C 区 T02、D 区 T03 两个阻断缺陷可立即开工；A 区 T04/T05 与 E 区 T06 形成计数闭环。
3. 设计地基：D 区 T07 令牌包完成后，C 区 T08 接入；T15/T21 截图回归分别由 C/D 建测试、A 接 CI。
4. 平台能力簇（B 区）按 T36→T38→T40/T41→T39/T18 顺序交付，真机项统一排用户时间窗（第四节 U3）。
5. 每区完成后开本区 PR（目标集成分支），由 A 区按 T01 台账串行集成；每步集成跑通用验收门与计数核对。
6. 全部合入后由用户授权发布（U2）：T62 重建产物、更新 Release、T30/T31 门面与安装文档随发布公开。

## 四、必须由用户本人做的事项（Agent 不可替代、不可代勾）

- U1 尾注策略：本机 Claude Code 配置中 `Co-Authored-By` 相关设置全部置空（本次工作流的配置步骤负责执行；本写作步骤只产出清单，不改配置）。另需用户决定：是否清洗 #2–#11 已推送 PR head 提交中的 `Co-Authored-By` 尾注——清洗需重写历史并强推，属外部写操作，须单独授权；不清洗则保证此后新提交与新仓零尾注（发布门禁脚本已要求待发布仓零尾注）。
- U2 外部写授权与点击：授权草稿 PR 转正式评审、确认合并顺序并亲自点击合并；授权集成分支推送、示例拆独立仓与建仓推送（T64）、新 GitHub Release 发布与资产上传（T62）。Agent 只准备补丁、产物与预览。
- U3 真机时间窗与佩戴验收（Agent 可驱动 CLI/脚本、记录回执，勾选与体感结论由用户完成）：#7 wear-guard 的 `keepawake install`＋launchctl 引导＋戴上头显＋拔 USB 复测；描图台纸面三点标定与卷尺误差；点尺 0.50m/1.00m 五组精度读数；视差双眼融合与声画；GazeDrop 配对符号核对（T26）；四款 WebXR 交接；各参赛作品最终签名包连续 30 分钟 soak 与赛规六项准入清单勾选。runbook 蓝本为 `docs/DEVICE_ACCEPTANCE_SPEC.md`，可执行脚本由 T19 提供。
- U4 签名与主体：拍板长期发行签名路线（自行生成并保管 keystore，或确认云签名契约）；办理实名开发者组织/发行主体；填实双语隐私政策的法定名称、隐私邮箱、生效日、适龄渠道（T29），并部署可公开访问的隐私 URL。
- U5 安全 P0：授权删除头显共享存储中残留的含真实代理密码、UUID 与控制器密钥的配置文件，并轮换相关凭据；清除完成前暂缓公开含设备网络细节的验收材料。具体文件位置与凭据清单见私有笔记；F 区 T59/T19 可在授权后提供核查与清理命令。
- U6 官方反馈跟进：第三屏/多屏上限问题已获授权向官方反馈，需用户跟进客服回复并决定是否用 T44 命令链提交后续报告；每次真实发送前 Agent 提供预览，用户确认后才发。
- U7 Windows 实测：提供一台 Windows x64 宿主验证 T17 安装包、SHA256 校验、`install.sh` 等价路径与 macOS 专属能力降级提示。
- U8 赛事与商店决策及最终提交：完成员工身份与雇主利益冲突确认（内部细节见私有笔记）；决定 12-06 行业奖项是否补报；拍板临摹类应用二选一与参赛组合；在 12-19 09:00 截止前完成官网报名与提交点击。
- U9 素材与 IP 口径：确认 README hero 是否弃用霓虹第三方题材合成图、改用原创实机帧；确认第三方 2D→3D 付费产品的干净室复刻合规边界（T53）；确认商店截图/视频中是否含第三方素材或人脸。
- U10 本机 QA 增补归属：决定主树未跟踪的 `AGENTS.md`、`skills/ego-qa/`、`skills/pico-ego-qa/` 是入库（E 区按文档规范整理）还是保留在仓库外；根目录 6.6MB 本机编译的 `spacepro-sshd` 产物删除或移入被忽略的 `bin/`（删除操作按用户授权执行，禁用 `rm -rf`）。

## 五、不确定与待核

- V1 基线与自动提交：本清单写入 Claude 泳道 worktree（分支 `claude/takeover-board`，HEAD `f3bb08b`），而产品集成基线在主工作树的功能分支 `feat/white-spatial-starters`（PR #1 head `564f960`，base main `2cb3e38`）；泳道有每 5 分钟自动审计提交 `docs/` 的进程。E 区并行写作前需确认暂停该自动提交或改用独立 worktree/分支；六个 worktree 的基点与最终集成分支由编排者确定。
- V2 合并后计数真值：算术上 #3/#6/#8 叠加为只读 45/总 74，再叠加 #4/#11/#9/#10 与 #7 新增只读 watch-check，全栈约只读 52–53/总 91–92；但 #4/#11 共用 app 组、#9/#10 共用 docs 组，可能存在同名/同路径注册。最终数字必须以集成分支 `spacepro mcp tools --json` 实测为准，T05 门禁负责固化，本清单不写死终值。
- V3 GazeDrop 源码位置：kit 仓 `examples/` 下没有 GazeDrop 应用目录（仓内只有 `internal/gazedrop` CLI 域）；UX#13 的配对组件修改对象是仓外应用源码仓，其路径、构建方式、签名状态见私有笔记，需用户/编排者确认后为 T26 分配独立 worktree。
- V4 截图评审边界：UX 19 条基于 18 张真实截图与静态源码核对，未运行 adb/应用/安装；真机透视、双眼融合、眼动精度、纸面标定误差、凝视交互与音频中断恢复均需佩戴验收（对应 U3）。
- V5 供体代码合规：描图台 i18n 拟迁入供体 TraceSpace 的 857 行双语 `TraceCopy.kt`（见泳道 `docs/reviews/TRACING_APPS_COMPARE.md`），迁入前需核对其许可证与署名要求；`examples/` 内第三方示例与素材需与 `docs/ASSET_LICENSE_POLICY.md` 复核。
- V6 面部追踪口径：SpatialML Cranium/blendshape 宣传与实际 Camera2 人脸统计方案是否一致需真机裁决（T66）；结论出来前，README、商店文案与本清单相关条目不得写死能力。
- V7 现场硬件数据复测：第三屏分配上限的官方结论未回（U6）；DP_IN/HDMI 仅实测到 4K30、USB-C 协商后重建三块 3840×2160@90 为单次现场记录，T51 需复测并结构化。
- V8 Windows 能力范围：macOS 专属能力（CoreAudio 护麦守护、display-check、watch-check）在 Windows 上仅做编译隔离与明确报错（T17），还是提供 Windows 等价实现，需产品决策；T67 类增量未单列。
- V9 本机备料入库前审查：商店素材与 QA 证据目前在本机 QA 验收备料目录（不在仓内，绝对路径不入本公开文档，见私有笔记）；入库前需逐张确认无 IP 地址、序列号、内部信息、人脸与第三方 IP 元素，并按 T28 台账登记。
- V10 侦察时点漂移：本清单全部计数、行号、PR 状态为 2026-12-04 13:00–13:10 只读实测；开工时各代理应以当前 HEAD 与 `gh pr view`/`gh pr checks` 重新核对，行号可能因合并漂移，按符号名与文件路径定位。
- V11 工作流边界：本文件由写作代理合并四份侦察文件生成，全程只读侦察目录、仅写入本文件；未运行 adb、未安装、未推送、未修改本机 Claude Code 配置；U1 的配置置空由工作流对应配置步骤完成。

---

本清单共 66 条待办（T01–T66）、6 个工作分区（A–F）、10 项用户本人事项（U1–U10）、11 项待核（V1–V11）。开工顺序见第三节末「并行编排与集成顺序」；任何条目与最新实测冲突时，以实测为准并回写本文件。
