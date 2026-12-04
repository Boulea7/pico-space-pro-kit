# DOD_QUALITY_GATE.md — 完成定义质量门（Definition of Done）

> 文档性质：`pico-space-pro-kit` 仓库的统一完成定义（DoD）质量门，适用于本仓 `cmd/`、`internal/`、`tools/`、`examples/`、`docs/`、`skills/` 与 `store/` 的每个 PR，以及随仓分发的示例应用发布。
> 定稿日期：2026-12-04。所有阈值与命令均绑定仓内现有脚本、CI 作业或可复现命令；尚无真机基线的阈值一律标 **待实测**，设备窗口后用原始数据回写，不写无来源数字。
> 脱敏约定：本文件不写设备序列号、非回环私网 IP、真实姓名/邮箱/电话、令牌或密钥前缀、个人绝对路径；`127.0.0.1`/`::1`/`localhost` 作为协议常量保留，占位用 `<headset-ip>`、`<serial>`。

---

## 1. 这道门怎么用

### 1.1 两档闸门

| 档位 | 触发时点 | 目的 | 裁决者 |
| --- | --- | --- | --- |
| **PR 合并门（Merge Gate）** | 每个 PR 的 exact head 上 | 拦住已知反复出现的阻断：假数据 Demo、环回通道裸奔、证据与 head 不符、中文默认缺失、CI 红、计数/文档漂移 | 实现者自评 + 独立评审 + 验收者对 exact head 签核 |
| **Release / 提审门（Release Gate）** | 打 tag、发 GitHub Release、提 PICO Store / Vibe Lab、比赛交件前 | 量化指标全部有 head 同树实测数据，P0/P1 清零或书面豁免，证据包完整，用户走查签认 | 维护者 + 用户书面接受；比赛/对外演示版需用户佩戴走查签认 |

纯文档、纯脚本、纯 CI 改动可豁免设备类指标（第 2 节中标「设备」的行），但必须在 PR 描述声明改动面；任何触及 Android/Web 运行时、网络通道、核心循环的 PR 不享受豁免。

### 1.2 裁决规则

1. **P0 一票否决**：任一评审镜头出现未闭环 P0（核心循环在真机不成立、Release 含假数据/Demo 路由、环回控制面无鉴权且可跨站调用、证据伪造或旧 head 图冒充、密钥泄漏），无论评分多高，PR 不得合并、Release 不得发出。
2. **P1 闭环或豁免**：P1 必须进入台账（[`BUG_REPORTS.md`](BUG_REPORTS.md) 或 PR 描述的 findings 表），状态为 `verified`（修复 commit + 回归测试 + 复审）或 `waived`（维护者书面接受 + 跟进 issue + 必要时实验门/功能开关）。head 无实机证据时必须显式声明「代码与测试交付，真机验收待补」，不得把桌面/渲染结果写成真机通过。
3. **评分门槛**：PR 合并要求九镜头评审全部完成、每镜头 ≥ 6/10 且无 P0；Release 要求九镜头均分 ≥ 8.0 且每镜头 ≥ 7/10（锚点见第 3 节）。
4. **exact head 原则**：签核只对精确 head SHA 有效；签核后新提交必须重新复审受影响镜头。APK 验收构建必须来自被评审 head，SHA-256 不一致不得签收（`spacepro system verify-apk`）。
5. **设备不可用的降级路径**：空间/视觉头条功能在无设备窗口时，走「代码 + 单测 + 桌面/离屏验证 + 显式待实测标注 + 跟进 issue」，这是豁免不是通过。
6. **红 CI 不合并**：pending 不算通过；红灯须在同段完成归因或书面豁免。当前 CI 作业见 [`.github/workflows/ci.yml`](../.github/workflows/ci.yml)（Go vet + race + 交叉构建、spatial-lint 单测与 strict、Web/Node 逻辑测试、bash/Python 语法、零泄漏、Markdown 链接）。

### 1.3 与既有规范的关系

- 设备缺陷与官方渠道台账：[`BUG_REPORTS.md`](BUG_REPORTS.md)；工程坑与恢复命令：[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)。
- 真机验收流水线、证据目录与队列：[`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md)。
- 商店素材规格与台账：[`store/README.md`](../store/README.md)；打包/上架合规：[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)。
- 空间 UI 自动规则：[`tools/spatial-lint`](../tools/spatial-lint/README.md)（`CE-001..CE-016`、`SP-*`、16 KB ELF、R1001）。

---

## 2. 量化阈值总表（DoD 指标卡）

阈值来源分三类：**[平台]** PICO 官方审核/赛规口径；**[团队]** 本仓质量门拟定，多数尚无真机基线，标 **待实测校准**；**[工具]** kit CLI/脚本已实现的采集与判定能力。

### 2.1 L1 功能与核心循环

| 编号 | 指标/要求 | PR 合并门 | Release 门 | 采集/验证方式 |
| --- | --- | --- | --- | --- |
| F1 | 每个 PR 声明的核心循环在 exact head 同树构建上、于真机走通至少 1 个完整闭环 | 代码 PR 须有 head 同树真机闭环记录；设备不可用走 1.2-5 豁免 | 必须，且覆盖该应用全部头条功能 | 头显录屏 + 关键帧 + 命令输出；流程清单见 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md) |
| F2 | 核心任务成功率 ≥ 95% | ≥ 20 次独立尝试（脚本化或人工）计数记录 | 同左且含失败分支统计 | `spacepro xr interact` / `spacepro xr soak-test` 驱动 + 人工计数；原始 JSON 留档；阈值**待实测** |
| F3 | Release 包不得含 Demo 轨道/假数据/绕过登录路由 | 代码审查 + 产物断言（扫描 APK/JS 产物中的 Demo 路由与假数据标记） | 必须有 CI 产物断言并绿 | 构建后扫描；spatial-lint 与 Gradle 单测 |
| F4 | 真机验收使用真实数据（真实配对、模型文件、词库、局域网设备）；桌面 mock 仅作补充并标注 | 证据分区标注数据来源 | 同左；依赖模型/bridge 的应用须给出审核可复现拓扑 | 证据 manifest 填数据源 |
| F5 | 失败分支有测试与真机记录：权限拒绝恢复、断网/切 AP、传输取消、解码错误恢复、401/403 分流、幂等 | 对应回归测试存在且绿 | 失败路径逐条录屏/日志 | Go 测试用 FakeRunner；Android/Web 各仓单测；真机断网/拒绝操作 |

### 2.2 L2 稳定性、Soak 与冷启动

| 编号 | 指标 | PR 合并门 | Release 门 | 采集命令/口径 |
| --- | --- | --- | --- | --- |
| S1 | 连续 **30 分钟 soak：0 `FATAL EXCEPTION`、0 `ANR in <pkg>`、进程 PID 不重启** | app 运行时 PR 须附 head 同树 30 min soak 报告；设备窗口受限时至少 10 min 冒烟 + 豁免登记，Release 前补 30 min | **必须 30 min 全过**（比赛规则同要求） | `spacepro xr soak-test --package <pkg> --duration 1800 --interval 30 --json`（默认即 1800s/30s；输出 PID 存活/稳定、PSS 趋势、FATAL/ANR 判定） |
| S2 | 冷启动团队目标 **≤ 3 s 到首帧/可交互**；平台线 **5 s 内出 VR/Loading、10 s 内进主菜单** | 测 5 次冷启（每次先 force-stop），报中位数与 p95 | 同时满足团队目标与平台线 | `adb shell am force-stop <pkg>; adb shell am start -W -n <pkg>/<Activity>` 取 `TotalTime`；原始输出绑定 head SHA；≤3s 为团队门，**待实测基线** |
| S3 | 长稳热/电：满电连续 60 min 不触发低电/过热警告 | soak 期间记录电量/温度曲线（脚本化采集待建，**待实测**） | 必须有记录 | soak 并行 `dumpsys battery`/温度节点采样 |
| S4 | 历史 ANR/崩溃在新 head 必须复验清零 | 涉及对应包的 PR 必查 | 必须 | soak ANR 计数 + `adb shell dumpsys activity exit-info`/dropbox |
| S5 | 崩溃率/会话稳定性在测试渠道留数 | 不适用 PR 门 | Release 后收集并回写台账 | 各应用 logcat/崩溃归档；统一指标包待建 |

### 2.3 L3 性能：帧率、帧时间、内存

| 编号 | 指标 | 阈值/判据 | 采集方式 |
| --- | --- | --- | --- |
| P1 | 双目沉浸核心场景持续帧率 | 游戏/交互 **≥ 72 fps**（PICO 正式游戏线）；媒体/Early Access ≥ 60；冲刺 **90 fps**（设备默认 90Hz） | `spacepro xr perfetto` 或渲染循环时间戳；记录页面可见性/焦点，避免 hidden 样本污染；性能敏感 PR 须 head 同树分段采样，桌面帧率仅开发期参考 |
| P2 | 帧时间分位 | **p95 ≤ 13.9 ms**（72Hz 预算 1000/72）；90Hz 档 **p95 ≤ 11.1 ms**；记录 p50/p95/p99/max 与 >50ms 尖峰 | 连续帧计数/渲染时间戳；「两帧 hash 不同」不能证明流畅，须用时间戳或播放器统计；阈值换算为本门工程口径，**设备实测校准待做** |
| P3 | 30 min soak 内存 | PSS 首末增长 **≤ 10%** 且曲线无持续单调上升；峰值 PSS 入证据 | soak JSON 自动输出 `pss_growth_pct` 与 `dumpsys meminfo` TOTAL PSS 采样；CLI `Passed` 只判 PID/FATAL/ANR，≤10% 阈值由评审按样本序列判定 |
| P4 | 端侧模型/多窗内存红线 | Shared Space 多窗下应用 RSS **≤ 2.5–3.0 GB**（系统可用 MemAvailable 约 4.25 GB）；轻载单应用 ≤ 3.2–3.5 GB；独占 Full Space ≤ 4.5–5.0 GB；严禁依赖 zRAM 换页 | `/proc/meminfo`、`dumpsys meminfo`、模型加载前后 PSS 差分；预算见 [`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md) |
| P5 | 包体与二进制基线 | 仅 `arm64-v8a`；APK 内 `.so` 16 KB 页对齐（`zipalign -c -P 16`）；APK ≤ 3 GB；release 非 debuggable | spatial-lint `SP-ELF-16K`；`spacepro system preflight`；`apksigner verify` + `aapt2 dump badging` |

### 2.4 L4 UX：首跑、中文、触控、gaze、Back、透明降级

| 编号 | 要求 | 判据 |
| --- | --- | --- |
| U1 | 首次运行可成功 | 陌生用户无文档、无外部指令完成核心任务（3 分钟测试）；首跑不得要求先跑开发者脚本/ADB 推模型/手输裸环回 |
| U2 | 简体中文默认 | locale 顺序「应用持久化偏好 → 系统语言 → **默认 zh-CN**」；默认 `res/values/strings.xml` 为简中；应用内语言切换并持久化；Web `lang` 与原生联动；中英 key parity |
| U3 | 触控/凝视目标尺寸 | PICO 主控件 `min-width/min-height ≥ 60dp/60px`；Web 可点目标地板 ≥ 48px（主控件 56–60px）；相邻间距 ≥ 16dp，破坏性动作间距 ≥ 24dp（spatial-lint `SP-ERG-001/002`） |
| U4 | gaze/hover 可见反馈 | 每个可交互控件在 gaze/hover 有明确可见态（填充/描边/缩放/光标）；凝视选择有落点预览与命中容差；禁止无预览的长时间静止硬门 |
| U5 | Back 导航成栈 | 每个子页面有 `BackHandler`/返回映射；手柄 Y/B 在子页面返回上一级，不得直接退出应用 |
| U6 | 减弱透明/减弱动效 | 系统开「减弱透明」时玻璃面切换为不透明/高对比实底并保持对比度；`prefers-reduced-motion`/系统减弱动效下非必要动画降级；每应用提交动效清单 |
| U7 | 危险操作二次确认 | 重置/清零/Unpair/删除/导出覆盖等破坏性操作两步确认，确认后执行并给触觉/听觉反馈 |

### 2.5 L5 视觉与玻璃系统

统一 Glass 令牌包落地前，以 `tools/spatial-lint` 的 `CE-001..CE-016` 与各应用现有 token 模块为临时基线；统一令牌包（CSS 令牌 + Kotlin 常量模板）落地后，L5 以该令牌包为唯一基准并记录版本。

| 编号 | 要求 | 可检查判据 |
| --- | --- | --- |
| V1 | 玻璃是带真实 alpha 与模糊语义的材质（SDK blur / `backgroundMaterial` / CSS `backdrop-filter`），单一清晰表面层级；禁止 `0xFF…` 全不透明色使用 Glass 命名 | token alpha 单测：所有 `Glass*` 颜色 alpha < 0xFF 或显式标注实底阅读面；CI 跑 spatial-lint `--strict` |
| V2 | 无实黑边/黑描边；玻璃边缘用反光透明边框或 mask 渐变反光边；深色场景主按钮不得无边框透明 | 逐屏看图 + lint `CE-014`；边框像素抽查 |
| V3 | 同心圆角与字号阶梯：窗口 32dp → 面板 22dp → 控件 16dp；正文 ≥ 17sp Medium(500+)，元数据 ≥ 14/15sp | token 常量 + lint `CE-002` |
| V4 | 文字对比度正文 ≥ 4.5:1（含玻璃/字幕上文字）；明暗双主题 | 对比度计算/真机截图目检；字幕类必须实测 |
| V5 | 视觉验收必须实际看图：无黑边、反光边、柔和打光、对比度、溢出、遮挡、缺图标、空字段、占位数据、调试控件、错误 locale | 评审记录含查看过的图片路径与结论；静态 lint 通过 ≠ UI 合格 |
| V6 | 商店素材规格：图标 1024×1024（R1001 三层、切圆内无半透明像素、分层图禁手画阴影）；宽幅海报/详情截图 2560×1440（4–7 张、单张体积按商店当期规则）；视频 ≤ 3 个、1080p/1440p | 机检尺寸/体积 + spatial-lint `SP-PXRC-R1001`/`SP-VIBELAB-001`；本仓 `store/` 校验器 `node store/validate-store-assets.mjs` |

### 2.6 L6 无障碍与舒适

| 编号 | 要求 | 判据 |
| --- | --- | --- |
| A1 | 文本/控件对比度达 WCAG AA 4.5:1（大字 3:1），焦点环明暗主题均可见 | 对比度脚本 + 真机焦点遍历截图 |
| A2 | 语义树完整：可交互控件有 contentDescription/语义标签 | `spacepro xr a11y-audit`；`spacepro xr interact --mode query` |
| A3 | LiveRegion 单一播报源，状态变化有播报 | 真机无障碍播报走查（代码测试不能闭环） |
| A4 | 触控尺寸/间距/Back 同 U3/U5；权限拒绝有替代操作路径 | 拒绝权限后完整走一遍主流程 |
| A5 | 舒适与晕动：提供暗角/舒适模式/坐姿/瞬移选项并实测；记录佩戴主观反馈（SSQ 或等价问卷）与双眼融合/透视质量 | 设备窗口 20–45 min 佩戴记录；校准数据入验收证据 |
| A6 | 关键播报、焦点、gaze 命中必须真机树确认，未确认项标【待实测】 | 评审报告区分已核实/待核实 |

### 2.7 L7 隐私与安全（环回伴侣通道基线）

| 编号 | 要求 | 可验证判据 |
| --- | --- | --- |
| Sec1 | 默认绑定 `127.0.0.1`/`::1`；LAN/全网卡监听必须显式 opt-in 并给出风险与 TLS/隧道路径 | `lsof -a -nP -p <pid> -i`（Mac）或 `adb shell ss -ltnp` 留证；默认配置断言 |
| Sec2 | CORS 精确 Origin 白名单：禁 `*`、禁反射任意环回 Origin；带 Origin 的浏览器请求须携有效 token；WS 校验 Origin/Host 并设读限/写超时 | 跨域测试：白名单外 Origin 被拒、无 token 浏览器请求被拒、WS 伪造 Origin 被拒；测试进 CI |
| Sec3 | 控制面每安装随机 token（Keystore/EncryptedSharedPreferences 或 0600 私有文件）；token 带 scopes、可撤销；Unpair 先 revoke；配对码按 IP 限流、失败锁定/退避、定期轮换、禁明文日志 | 配对/撤销/限流测试；token 不落日志断言 |
| Sec4 | pair/provision 深链与导出 Intent 两阶段：解析 → 展示 daemon 名/脱敏主机/SPKI SHA-256 指纹 → 用户确认 → 提交；禁止 extra 直传 Cookie/token；禁止网页导航静默配对 | `ACTION_VIEW` 红测试（无确认不配对）+ 配对卡截图 |
| Sec5 | 明文流量收敛：`network_security_config` cleartext 仅限环回或显式 LAN 目标/debug-overrides，禁全局 `usesCleartextTraffic="true"` | lint `SP-ANDROID-004`；真机四路径（环回/LAN/Tailscale/公网）验收 |
| Sec6 | 日志、截图、视频、PR 正文零秘密：无 token/密钥/配对码/Cookie/私钥/序列号/私网 IP/个人路径 | 提交前 `./scripts/zero-leak-audit.sh`（扫描工作树+暂存区，只报 `file:line` 不回显内容）；CI 已接；媒体独立 OCR/目检 |
| Sec7 | 供应链与许可：CI 保留 Zero-Leak/GitGuardian；第三方素材/模型核查许可与再分发权，提交 `THIRD_PARTY_NOTICES`；APK 打包排除的 LICENSE/NOTICE 补齐 | `scripts/verify-all-repos.sh --checks audit`（如适用）；许可台账 |
| Sec8 | 隐私合规发布项：权限最小化、用时申请；中英隐私政策/用户协议 URL 可访问且主体一致（CN 必须简中）；数据流向按各 app 真实架构分别披露 | 提审前 URL 双网络实测 200；权限-功能映射表；双语隐私稿的法定主体/隐私邮箱/生效日/适龄渠道由发行方提供后定稿（见 [`store/README.md`](../store/README.md) 第 6 节与 [`BUG_REPORT_TEMPLATE.md`](BUG_REPORT_TEMPLATE.md) 的脱敏口径） |

### 2.8 L8 证据：head 绑定的截图、视频、APK 哈希

| 编号 | 要求 | 规格/命令 |
| --- | --- | --- |
| E1 | 证据元数据齐全：PR 号、完整 head SHA、base SHA、APK 文件名与 SHA-256、构建类型、设备型号（序列号脱敏）、PICO OS/Android 版本、WebView 版本、日期、执行者 | 证据包 `manifest.json` 声明式生成；`shasum -a 256 <apk>` 或 `spacepro system verify-apk --package <pkg> --apk <apk> --json` |
| E2 | 每 PR 至少 4 张 head 同树真机截图（商店口径 4–7 张 2560×1440）；每个头条功能一段 10–30 s 头显视角录屏；`ffprobe` 核编码/分辨率/帧率/帧数并抽帧目检 | `spacepro xr capture-shot --spatial --size 1920x1080 --out <path>`；`spacepro xr capture-video --duration <s> --out <mp4>`；系统备选 `adb exec-out screencap -p`/`screenrecord` |
| E3 | 【实机】与【渲染/桌面】严格分区；桌面浏览器/Compose 离屏/Blender/合成状态只能称「桌面逻辑验证通过」；禁止复用旧 head 图片（以 git blob 哈希溯源） | 每张图/视频标注来源 commit 与构建 SHA；评审抽查 blob 哈希 |
| E4 | 必录流程按 app 裁剪：安装与首跑、权限授予与拒绝恢复、配对全链路、每个头条功能、PICO 输入（Y/B Back、眼动+捏合、gaze hover）、中文默认与切换、明暗主题、断网/失败/取消、安全验证、fps/p95/内存 | 分镜清单即 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md) 第 3 节场景卡 |
| E5 | 证据入库而非只留临时目录：kit 落点 `docs/device-evidence/<pr号>-<head短sha>/`；大型媒体走 PR 附件/Release assets，原始 QA 媒体默认不入公开 git | manifest 与链接/哈希由幂等脚本重建校验；证据不得只留 `/tmp` 或 Downloads |
| E6 | exact-head CI 回执：workflow 在 PR 与 head SHA 触发并回写 check；Android 栈含 testDebugUnitTest、lintDebug、assembleDebug/Release、apksigner、zipalign、16KB；Web 含 typecheck/lint/test/build/Playwright；Go 含 vet + `test -race` + 交叉编译 | kit 现有 CI 见 [`.github/workflows/ci.yml`](../.github/workflows/ci.yml)；跨仓一键 `scripts/verify-all-repos.sh` |
| E7 | 发布签名卫生：release keystore 仅从 CI secrets/仓库外注入；断言 release 非 debuggable、签名非 debug key、R8/minify 开启、versionCode/versionName 已 bump；同包名证书跨版本一致 | `apksigner verify --verbose --print-certs app-release.apk`；`zipalign -c -P 16 -v 4` |

### 2.9 L9 文档与 i18n

| 编号 | 要求 | 判据 |
| --- | --- | --- |
| D1 | 所有用户可见字符串走资源 key，默认简中；CI 跑 zh/en key parity 与 CJK 覆盖；禁止硬编码用户字符串与英文状态枚举直出 | key 集合比对脚本；spatial-lint 可扩展硬编码扫描 |
| D2 | PR 描述含等权中文段与英文段：验收方式、真机状态、媒体索引、未测项 | PR 模板双语勾选（仓库 PR 模板由 CI/仓库维护任务落地） |
| D3 | README/文档与 head 一致；公开能力声明对应可复现命令与实测记录；过期结论同步修订，不得新旧并存 | CI Markdown 链接检查；工具计数以 `spacepro mcp tools --json` 为准（台账 [`MCP_TOOL_COUNTS.md`](MCP_TOOL_COUNTS.md)）；评审对照 head 核对 |
| D4 | 每应用入仓：动效清单、首次使用走查脚本、QA 台账（finding→修复 commit→测试→真机状态） | `docs/qa/` 或应用仓 `docs/REVIEWS/` 落盘 |
| D5 | 许可与署名完整：第三方素材/模型/代码许可与再分发权核查，`THIRD_PARTY_NOTICES` 随包；公开产品用原创命名，第三方 IP 不进产品名/模式名/海报 | 许可台账 + 打包内容核对；商店素材见 [`store/README.md`](../store/README.md) 第 6 节 |
| D6 | 评审产物落盘：评审报告与机器可读 JSON 入 `docs/qa/eval/<日期>/<app>/`，不得只留在会话或 `/tmp` | 产物路径进台账 |

---

## 3. 九镜头评审清单

镜头与第 2 节一一对应；可按 app 形态裁剪权重但**不得删镜头**：纯 Web 应用的 L2 用浏览器/设备 WebView soak，L7 仍查其回环服务；纯本地无网络应用的 Sec1–Sec5 改为「确认无网络权限/无监听」的反向断言。

| 镜头 | 名称 | 核心问题 | 必查锚点 |
| --- | --- | --- | --- |
| **L1** | 功能闭环与真实数据 | 核心循环在 head 同树真机真的跑通了吗？有无 Demo/假数据/假成功？ | F1–F5；状态机与失败分支 |
| **L2** | 稳定性与启动 | 30 min soak 有无崩溃/ANR/PID 重启？冷启多快？热/电如何？ | S1–S5 |
| **L3** | 性能与内存 | 双目帧率、帧时间 p95、PSS 趋势、模型内存红线达标吗？数据是头显的还是桌面的？ | P1–P5 |
| **L4** | 首次上手与交互基线 | 无文档能成功吗？默认中文？60dp？gaze 有反馈？Back 成栈？透明/动效可降级？ | U1–U7 |
| **L5** | 视觉与玻璃系统 | 符合统一令牌/CE-001..016 基线吗？有无黑边、不透明假玻璃、token 漂移？ | V1–V6 |
| **L6** | 无障碍与舒适 | 对比度、焦点、播报、语义树、reduced-motion、晕动舒适项过吗？ | A1–A6 |
| **L7** | 隐私与安全 | 监听绑定、CORS/WS、令牌/配对/深链、明文流量、日志秘密、零泄漏过吗？ | Sec1–Sec8 |
| **L8** | 证据与可复现 | 截图/视频是 head 同树真机吗？APK 哈希、CI 回执、签名/对齐齐全吗？ | E1–E7 |
| **L9** | 文档与 i18n | 中文默认与 key parity、双语 PR、文档与 head 一致、许可署名、评审落盘了吗？ | D1–D6 |

评分锚点（0–10 整数）：

- 9–10：全部检查项有 head 同树证据且通过，最多 P2。
- 7–8：主路径通过；有 P2 或 P1 已修复待复审/有书面豁免。
- 5–6：存在 1 个未闭环 P1，或关键证据以桌面/渲染替代真机。
- 3–4：多个 P1，或关键阈值无数据。
- 0–2：存在 P0（核心闭环不成立/假数据/安全开口/证据造假）。

评审纪律：所有代码结论在被评审 head 上核对（`git show <head>:<path>` 或该 head 工作树），每条 finding 给 `仓库相对路径:行号`；证据分级【已核实】/【待实测】；没有设备/数据时 metrics 填 null 并在 evidence_gaps 说明，禁止编造数字；视频/图片结论必须基于实际查看的帧。

---

## 4. 证据包与命令速查

### 4.1 证据包目录结构（每个 PR / 应用版本一份）

```text
docs/device-evidence/<pr号>-<head短sha>/
  manifest.json            # PR/head/base SHA、APK 文件名+SHA-256、构建类型、设备型号(脱敏)、OS 版本、日期、执行者、命令清单
  screenshots/             # 真机截图（文件名含场景+locale+head短sha）
  video/                   # 10-30s 交互录屏 mp4 + ffprobe 输出
  metrics/                 # soak JSON、冷启 am start -W、perfetto/帧时间 CSV/JSON、meminfo 采样
  logs/                    # 脱敏 logcat（FATAL/ANR/权限/网络）
  security/                # CORS/Origin 拒绝、监听绑定 lsof/ss、zero-leak 输出
  review/                  # 九镜头评审 md+json、核验记录、QA 台账快照
  RERUN.md                 # 复现步骤：构建、安装、采集命令、预期结果
```

### 4.2 采集命令速查（以仓内当前 `--help` 为准）

| 目的 | 命令 |
| --- | --- |
| 30 min soak | `spacepro xr soak-test --package <pkg> --duration 1800 --interval 30 --json` |
| 真机空间截图 | `spacepro xr capture-shot --spatial --size 1920x1080 --out <path> [--package <pkg> --launch]` |
| 头显视角录屏 | `spacepro xr capture-video --duration <s> --out <mp4> --json` |
| Perfetto | `spacepro xr perfetto ...`（参数以 `--help` 为准） |
| 无障碍/语义 | `spacepro xr a11y-audit --package <pkg>`；`spacepro xr interact --mode query --package <pkg> --json` |
| APK 哈希对账 | `spacepro system verify-apk --package <pkg> --apk <apk> --json`；或 `shasum -a 256 <apk>` |
| 冷启动 | `adb shell am force-stop <pkg>; adb shell am start -W -n <pkg>/<Activity>`（连测 5 次） |
| 监听绑定 | `lsof -a -nP -p <pid> -i`（Mac）；`adb shell ss -ltnp`（设备） |
| 视频核验 | `ffprobe -v error -show_entries format=duration,size:stream=codec_name,width,height,r_frame_rate,nb_frames <video>` |
| 签名/对齐/ABI | `apksigner verify --verbose --print-certs <apk>`；`zipalign -c -P 16 -v 4 <apk>`；`aapt2 dump badging <apk> | grep native-code` |
| 零泄漏审计 | `./scripts/zero-leak-audit.sh` |
| 空间 UI lint | `npm --prefix tools/spatial-lint test`；`node tools/spatial-lint/cli.mjs --strict examples/` |
| 商店素材门禁 | `node store/validate-store-assets.mjs`；`node --test store/` |
| Go 门禁 | `go vet ./...`；`go test -race -count=1 ./...` |
| 脚本语法 | `for s in scripts/*.sh; do bash -n "$s"; done` |

设备操作纪律：只读核查可并行；安装/启动/录屏等写操作排队、单一设备写入者，先查热状态与前台焦点；需要用户佩戴/授权的动作合并成一次明确请求。

### 4.3 发布包技术自检顺序

1. 构建 exact head 的 release APK（CI secrets 注入永久 keystore；不得复用 debug signingConfig）。
2. `apksigner verify` 确认 v2/v3 与新证书；`zipalign -c -P 16`；`aapt2 dump badging` 确认 `arm64-v8a` 与包名。
3. 断言 `debuggable=false`、R8/minify 开启、versionCode 严格递增；扫描产物无 Demo 路由/假数据（F3）。
4. 计算 SHA-256 写入 manifest；装机后 `verify-apk` 比对本地与机上 base.apk 哈希一致（E1）。
5. 跑 S1/S2/P1/P3 设备指标与 E2/E4 媒体采集；过 Sec6 零泄漏与 Sec7 许可检查。
6. 隐私政策/用户协议 URL 双网络可达、中英分区正确（Sec8）；商店素材按 V6 机检并过 `store/` 校验器。

---

## 5. PR 提交前勾选清单（可直接复制进 PR 描述）

```markdown
## DoD 质量门自检（依据 docs/DOD_QUALITY_GATE.md）

- [ ] 评审 head SHA：<40 位>；base：<SHA>；CI 在该 head 全绿（附 run 链接）
- [ ] 改动面声明：Go/CLI / Android 示例 / Web 示例 / 文档 / 脚本 / CI（纯文档可豁免设备指标）
- [ ] L1 功能：核心循环已在 head 同树真机走通（证据目录 docs/device-evidence/<pr>-<sha>/）；无 Demo/假数据；失败分支有测试
- [ ] L2 稳定：30min soak 0 FATAL/0 ANR/PID 稳定（报告 JSON 路径）；冷启 5 次中位数（原始输出）
- [ ] L3 性能：核心场景双目 ≥72fps（冲 90），帧时间 p95 ≤13.9ms（90Hz 档 ≤11.1ms）；soak PSS 增长 ≤10%；模型应用 RSS 在预算内
- [ ] L4 UX：无文档首跑成功；默认简中且 zh/en key parity；主控件 ≥60dp、间距 16/24dp；gaze hover 可见；Back 成栈；reduce-* 降级已验证；危险操作有确认
- [ ] L5 视觉：spatial-lint --strict 通过；玻璃 token 有真实 alpha；无黑边；逐屏看图结论；截图为 head 真机
- [ ] L6 无障碍：对比度 ≥4.5:1；focus ring；a11y-audit；LiveRegion 单一播报；真机播报/焦点确认（未确认列【待实测】）
- [ ] L7 安全：默认仅环回监听（附 lsof/ss）；CORS 精确白名单、WS 校验 Origin/Host；token+scopes+revoke、配对码限流；深链两阶段；cleartext 仅环回；./scripts/zero-leak-audit.sh 通过；日志/媒体无秘密与 PII
- [ ] L8 证据：4+ 张 head 真机截图 + 头条功能 10-30s 视频（ffprobe 输出）；APK SHA-256 与 verify-apk 一致；签名 v2/v3、zipalign 16KB、arm64、release 非 debuggable
- [ ] L9 文档/i18n：用户字符串全 key 化；PR 含等权中文段与英文段；README/文档与 head 一致；计数引用 docs/MCP_TOOL_COUNTS.md 或 mcp tools --json；动效清单/走查脚本/QA 台账已更新；THIRD_PARTY_NOTICES 齐全
- [ ] 九镜头评审完成（报告路径 + 均分 __，P0 __ / P1 __ 台账链接）
- [ ] 未达标项：逐条列 waived（维护者书面接受 + issue）或 待实测（设备窗口日期 + 实验门）
```

## 6. 维护

1. 新 PR 立即套用本门与第 5 节清单；评审产物按 D6 落盘。
2. 每轮设备窗口/每批 Release 后复审阈值；阈值修改必须同时改采集命令与口径说明，旧数字不得与新结论并存。
3. 本门与 CI 作业保持一致：CI 新增 job（Gradle/Playwright/Store 校验等）后同步更新 1.2-6 与 4.2。
4. 跨仓共享的 CI 模板、环回安全参考、token/lint 规则落在 kit 仓；各应用仓的实例化指标卡由各仓 owner 维护。
