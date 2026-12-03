# 未完成与待补做清单 · 点子与生态

> 主题范围：戴头显时自动解锁 iPhone / Mac / Apple Watch 与 1Password；PS VR 体系 / Remote Play / PS5 / Switch / Xbox 与原生手柄；官方手柄与腰带 / 追踪器调试；实时字幕 API 接入（GPT Live / 豆包 Realtime / 本地模型，HoloVoice）；Space Program 与比赛报名；拓展坞公测问卷；开发者账号与上架；赚钱与合规；GitHub 开源仓库矩阵与 PR 规范（截图 / 视频 / i18n 默认中文）；UI 设计规范（液态玻璃、无黑边、Blender 打光）；社区点子流水线与 kit 沉淀 / Haiku 并行机制。
>
> 成稿时间：2026-12-04 04:05 CST。证据窗口：当日 02:55–04:01 的六主题只读核查（gh API/CLI、本地 git、只读 adb、文件与测试、本机只读健康检查）加本文件撰写前的补查。本文件只写这一个文件；全部核查未对设备、仓库远端、外部账户做任何写入。
>
> 隐私边界：本文件是公开仓库内容，不含设备序列号、个人姓名、联系方式、私网 / Tailscale IP、凭据、Cookie、内部公司材料；证据路径一律用仓库相对路径或 `~/Downloads/...`、`~/Developer/Personal/...` 形式。

## 0. 统计

本主题共核对 **14 条需求**（出处编号 AGY#21/25/34/48/50/60/61/62/63/71/72/73/74/75/76/77/78/79，CODEX#1/2/3/5/9/20/21/26/31/32/33，CLAUDE#1/2/3）。

| 归类 | 数量 | 条目 |
|---|---:|---|
| **必须补做** | **9** | M1 自动解锁闭环；M2 Space Program 报名交件；M3 开发者账号与上架；M4 变现 / COI / IP 隔离；M5 PR 大厂质量门；M6 GitHub 矩阵与工程规范（怀疑论改判）；M7 UI 设计规范落地；M8 主机与手柄生态真机验证；M9 官方手柄腰带 Day-1 调试 |
| **做了但不够好（done_weak）** | **4** | W1 HoloVoice 实时字幕平台；W2 社区点子流水线与 IDEA_LEDGER；W3 生态能力沉淀进 kit docs/CLI/skill；W4 大规模 Haiku 并行与全提示词回扫机制 |
| **确认做好（done_well，未被推翻）** | **1** | G1 拓展坞 / DP-PCVR 公测问卷（只填不提交）与公开入口入库 |
| **整需求无法核实** | **0** | 6 条原始核查无 verdict 的需求，已由本轮补查（INTENT_MAP 状态行、仓库文件、只读 adb、本地设计目录）全部给出归类；条内仍有 8 项只能由用户 / 设备 / 凭据闭合的事实，见第 5 节 |

按原始核查状态标签计：`partial` 7 条（M1、M2、M3、M4、M5，以及本轮补查改判的 M7、M8）；`not_done` 性质 1 条（M9 的真机验收部分，harness 已交付）；`done_weak` 4 条（W1–W4；其中原 GitHub 矩阵条经怀疑论复核 `upheld=false`，宽松判定不获维持，改入 M6）；`done_well` 1 条（G1）。

三个跨条目共同硬闸门：

1. **雇主 COI / 外部参赛与发布合规确认**——M2、M3、M4、M6 的奖金 / 收费上架 / 公开报名都卡在用户本人的合规结论与授权，Agent 不得代决。
2. **头显时间窗**——M1 佩戴闭环、M2 soak 与录屏、M3 商店素材、M5 PR 媒体、M8/M9 外设实测都需要用户让出三屏使用窗口并配合佩戴 / 操作 / 生物授权；04:01 只读查询时头显在线但处于 Asleep、未佩戴，前台为浏览器 WebXR / 三屏态。
3. **GitHub 与外部账户写授权**——建 Issue / 加 topics / 开合并 / 发 Release / 报名 / 注册账号均需用户逐项明确授权；本清单所有写动作默认只产出分支、补丁、文档与脚本。

---

## 1. 必须补做（按对用户的重要性排序）

排序依据：用户原话强度（自动解锁被标注「这个很重要」）、硬截止时间（12-19 09:00，当日 D-15）、长 lead 闸门（账号认证约 1 个工作日、COI 审批）、用户明确表达过的不满（Persona「点进去不知道怎么操作」、AI 味 UI、PR 难看）、以及「AVP 做不到的外设生态」战略差异化。

### M1. 戴头显自动解锁 iPhone / Mac / Apple Watch 与 1Password 授权打通

- **出处编号**：AGY#48、AGY#60（私有意图图 B7.1/B7.2；用户标注「强：这个很重要」）。
- **状态**：`partial`。文档与 CLI 真实且经只读实测，但「佩戴在线 → 保活 → 维持解锁链路」在用户日常 Mac 上**从未部署运行**，且一键安装路径有两个可复现的静默失效缺陷；验收要求的带时间真机证据与 iPhone 实测缺失。
- **证据（已核实）**：
  - 核心文档 `docs/MAC_WATCH_1PASSWORD_UNLOCK.md`（305 行，提交 `1460bf7`，已在 `origin/main`，Claude 工作树内容一致）：全链路架构、Zero Bypass 安全边界（不绕过 FileVault / SIP / Secure Enclave / Face ID）、Watch 解锁 Mac、1Password 桌面 + `op` + SSH Agent、`/etc/pam.d/sudo_local` 的 `pam_tid.so`、佩戴联动 caffeinate、iPhone Mirroring 与 Face ID 硬边界、排障与手动回退。
  - 真实 CLI：`cmd/spacepro/main.go` 注册 `mac` 组；`internal/mac/mac.go` 有 `spacepro mac watch-check`（只读审计）与 `mac keepawake --follow-wear/--once/--dry-run` 及 `install|status|uninstall`；服务管理在 `internal/mac/keepawake_service.go`（v0.3.0 提交 `10a7395` 引入）；另有 `scripts/spacepro-stay-awake.sh`（带 `/opt/homebrew/bin/adb` 回退与 `ADB_SERIAL`）。`go test ./internal/mac/... -count=1` 通过；状态机单测覆盖 worn→hold、doffed→release、离线→release、退出释放锁。
  - 真机触发字段可读且判定正确：对指定 B3110/Swan 头显跑 `spacepro mac keepawake --once --dry-run --json` 返回 `state=doffed`、`proximity_positive=false`、原始 proximity 字段为 false；`adb shell dumpsys power` 读到 `mWakefulness=Asleep`、接近传感器未触发。
  - 本机既有解锁链路真实在工作：`watch-check` 实测 macOS 27.0.1、1Password 桌面 8.12.46、`op` 2.42.0 已登录、1Password SSH agent socket 存在且 `ssh-add -l` 枚举到 5 把 ED25519 密钥；`~/.ssh/config.d/10-1password.conf` 把 `Host *` 的 IdentityAgent 指向该 socket，`ssh -G github.com` 确认；`/etc/pam.d/sudo_local` 含未注释 `auth sufficient pam_tid.so`；`com.apple.sharingd` 含 `AutoUnlockWatchCurrentlyInList=1`、`AutoUnlockLastSeenWatchDate=2026-11-30`（用户的 Apple Watch 在 Mac 自动解锁列表）。`scripts/zero-leak-audit.sh` 通过。
  - **部署现状（本文件撰写前 04:01 复核）**：`~/Library/LaunchAgents/` 无 `local.spacepro.wear-guard.plist`；`launchctl list` 无 wear-guard（仅有 `com.boulea7.spacepro-wireless` pid 45961、`com.boulea7.s60-mic-guard` 等）；无 `~/Library/Logs/spacepro-wear-guard.log`；无 keepawake `--follow` 进程。即日常链路当前不生效。
  - **安装缺陷一（PATH / adb 回退）**：`renderLaunchAgentPlist`（`internal/mac/audio_guard.go:887-905`）不写 `EnvironmentVariables`/PATH，LaunchAgent 继承 launchd 最小 PATH；而 Go adb 客户端 Binary 固定为裸 `"adb"`（`internal/adb/adb.go:38,42-47,74-78`），LookPath 失败即 ADB_NOT_FOUND，没有 shell 脚本里的 `/opt/homebrew/bin/adb` 回退。用 `env -i PATH=/usr/bin:/bin:/usr/sbin:/sbin HOME=~ ... spacepro mac keepawake --once --dry-run` 复现：同一命令在完整交互 PATH 下读到 doffed 与真实 proximity，最小 PATH 下判 `state=offline`。
  - **安装缺陷二（serial 不透传）**：install 写入的 ProgramArguments（`internal/mac/keepawake_service.go:158-163`）只有 `keepawake --follow-wear --interval --hold`，不加 `--device`，plist 也无 `ADB_SERIAL`；本机同时挂 USB 与两个网络 transport（04:01 `adb devices` 实测三条），不带 `-s` 时裸 `adb shell` 报 more than one device，CLI 不带 `-s` 的 `--once --dry-run` 同样判 offline。对照已稳定运行的 `com.boulea7.spacepro-wireless` 体系：其启动脚本开头固化 `PATH="/opt/homebrew/bin:..."` 与 `SERIAL` 并所有 adb 调用带 `-s`。
  - 验收证据缺失：`MAC_WATCH_1PASSWORD_UNLOCK.md` 全文无截图 / 录屏引用；`docs/` 下无 MAC_WATCH 专项 field report（同仓已有 `MAC_DISPLAY_CHECK.md`、`MAC_THREE_DISPLAY_FIELD_REPORT.md`、`CAST_SAMPLE_CHECK.md` 加 `docs/media` 带时间产物的成熟范式）；头显截图 / 录屏目录最新文件停在 2026-12-02，早于 12-03 凌晨的特性提交；Mac 桌面 / 下载目录无解锁相关媒体。
  - iPhone 侧无经实测产物：本机快捷指令列表仅 3 个无关项；七个指定仓库内无 `.shortcut` 或 iOS 自动化 / 蓝牙邻近产物；iPhone Mirroring.app 存在但无使用痕迹。文档的安全立场（第三方不能绕过 Secure Enclave / Face ID；全包裹头显遮挡下「Watch 解锁 iPhone」多数角度不稳定；主路径用 macOS iPhone Mirroring 看验证码 / 通知）正确且属于验收允许的「明确可用替代方案」，但缺真机记录。
  - 文档与主线脱节：文档第 5 节仍教用户手工保存脚本、手写 plist，全文 grep 不到 `watch-check` / `keepawake install` / `spacepro mac`；示例 plist 只设 PATH 不含 ADB_SERIAL；`scripts/one-click-setup.sh`、`scripts/verify-all-repos.sh` 未纳入该流程；两个 Agent SKILL 把它列为「Optional macOS comfort upgrades」；`internal/mcp` 未注册任何 1Password / op 工具，也没有给 Agent 的安全取密约定。
  - Apple Watch「使用 Apple Watch 解锁 Mac」总开关无法只读确证（sharingd 无 `AutoUnlockEnabled` 键，CLI 正确降级为提示用户去系统设置核对）。
- **缺口**：
  1. 佩戴守护未在用户 Mac 部署 / 运行，「佩戴作为可信触发」当前不是生效中的日常能力。
  2. `keepawake install` 两个静默失效缺陷已复现：最小 PATH 下找不到 adb；双 transport 下无 serial 触发多设备错误。表面「已安装 / 在运行」实则永远 tick 判 offline、不持有 caffeinate。
  3. 缺带时间戳的真机闭环证据（佩戴 → pmset 断言出现 / 释放 → Watch 解锁 Mac → Watch 批准 op 取密）与 field report / 媒体归档。
  4. iPhone 路径只有文档化替代方案，无真机实测记录；iPhone Mirroring 主路径未做过戴头显验证。
  5. 专属文档与 CLI 不同步、未进入无技术背景用户的一键主线；Agent 取密安全规范与 MCP 衔接缺失。
  6. Watch 自动解锁总开关需用户目视确认并做一次真实解锁。
  7. 并行写入冲突风险：共享主 checkout 正被 Codex / 其他会话推进（核查期间 HEAD 从 `fd3a70a` 到 `37fa0dc`，cast 相关文件有并行修改），修复必须走独立 worktree / 分支 + PR。
- **补做方案**：
  - R1（Claude，独立 worktree，分支建议 `fix/wear-guard-launchd-env`，基于最新 `origin/main`）：install 时解析并固化目标 serial（优先 `--device` / `ADB_SERIAL` / `app.DeviceSerial()`，否则 `adb devices` 选 state=device 且 USB 优先，多设备要求显式 `--device`），ProgramArguments 增加 `--device <serial>`；`renderLaunchAgentPlist` 支持 EnvironmentVariables，生成 `PATH=/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin` 与 `ADB_SERIAL=<serial>`；`internal/adb/adb.go` 的 Binary 解析加 `/opt/homebrew/bin/adb`、`/usr/local/bin/adb` 回退，ADB_NOT_FOUND 时写明确日志与 remediation；`watch-check` 解析 sharingd 的 `AutoUnlockWatchCurrentlyInList` / `AutoUnlockLastSeenWatchDate`，把 Watch 项升级为 `pairing_present_needs_toggle_confirm` 并输出证据字段；可加 `spacepro mac iphone-check`（只读检查 iPhone Mirroring.app 与配对痕迹）。补单测：plist 含 PATH/ADB_SERIAL、progArgs 透传 serial、最小 PATH 下 adb 回退；跑 `go test ./internal/mac/... ./internal/adb/... -count=1`、`bash scripts/zero-leak-audit.sh` 与 CI 等价检查后提 PR。
  - R2（Claude，同 PR 或紧随 PR）：改写 `docs/MAC_WATCH_1PASSWORD_UNLOCK.md` 第五节为「3 步 CLI 路径」（`watch-check --json` 看基线 → `keepawake install --confirm`（先 `--dry-run`）→ `launchctl list | grep spacepro.wear` 与日志 tail），手工脚本 / plist 降级为无 CLI 回退并修正示例；新增「真机验收记录表」（步骤 / 命令 / 预期 / 实测时间 / 证据路径）与「Agent 取密安全约定」（一律 `op read op://...` 或 `op run -- <cmd>` 注入环境变量；密钥不进命令行参数以外的日志 / 截图 / 提交、不打印；无人值守用 1Password Service Account 最小 Vault 只读；SSH 走 config.d socket）；更新 `skills/spacepro/SKILL.md` 与 `skills/spacepro-zero-to-hero/SKILL.md`，把该流程从 Optional 提升为「B7 佩戴联动交付」标准章节；`scripts/one-click-setup.sh` 增加默认跳过、确认后执行的 watch-check + keepawake install 可选步骤；README 快速开始补一行。
  - R3（需用户在场授权；Claude 执行安装 / 只读命令，用户佩戴与批准）：用修复后二进制 `keepawake install --confirm`，核验 plist 与 `launchctl print gui/$(id -u)/local.spacepro.wear-guard`、日志开始 tick；先 `--once` 验证当前判定；请用户戴上并唤醒头显，≤45s 内 `pmset -g assertions` 应出现 wear-guard 的有界 caffeinate 断言（-t 45）、日志 HOLD/worn；摘下后 ≤45s 断言清空、DOFFED/release；重复一次并记录时间；用户在系统设置目视确认 Apple Watch 解锁开关 ON，锁屏后用 Watch 近距解锁一次并截图；1Password 桌面解锁态下用 Watch 双击批准一次 `op item list` 或非敏感测试条目取密并记录时间；`ssh-add -l` 复核 Agent。证据归档到 `docs/media/mac-watch-unlock/` 并新写 `docs/MAC_WATCH_UNLOCK_FIELD_REPORT.md`（时间戳命令输出摘要；序列号 / IP / 邮箱脱敏，过 zero-leak），随 PR 提交。
  - R4（需用户 iPhone 在场）：实测两条官方路径在全包裹佩戴下的表现：(a) macOS iPhone Mirroring 经 PICO Connect 三屏打开，用 Watch/Mac 认证启动，读取一条短信 / Authenticator 验证码并回复，截图录屏带时间；(b) 戴头显多次尝试「Apple Watch 解锁 iPhone」记录成功率与失败条件。明确不做任何绕过 Secure Enclave / Face ID 的实现；可交付一个经实测的 iOS 快捷指令作辅助（自动化触发后打开指定 App / 推送提醒，文档写明不能解锁锁屏），并把 `open -a "iPhone Mirroring"` 纳入头显工作流入口；若 Watch 解锁 iPhone 实测不可用，把 iPhone Mirroring 固化为唯一推荐主路径并在 README / skill 给无技术背景用户逐步配置。
- **建议执行者**：Claude 泳道主导 R1/R2（独立 worktree + PR，Haiku 可并行补测试与文档核对）；R3/R4 的安装与采集由获授权 Claude 会话执行、**用户本人**完成佩戴 / Watch 解锁 / 生物批准 / iPhone 配合；Codex 继续其在主 checkout 的 cast / 配对 UI 在途任务，不并写同一仓库树，必要时与 Claude 竞争实现。

### M2. 报名并提交 PICO Space Program 2026 中国区开发者大赛

- **出处编号**：CODEX#20、AGY#63、CODEX#33、CLAUDE#3（意图图 H1）。
- **状态**：`partial`。调研与备料层高质量且经独立复核为真，但台账入库、作品锁定、30 分钟压测、合格实机视频、用户 COI 确认与实际报名提交六项关键交付未闭环；报名未发生是 Agent 正确守闸，用户侧 COI 动作也未发生。
- **证据（已核实）**：
  - `docs/CONTESTS_AND_AWARDS.md`（28.8KB，12-03 12:36，在 `origin/main`）完整记录三赛道（PICO Spatial Kotlin / Unity Spatial / OpenXR）、提交截止 **2026-12-19 09:00 CST**、线下真机测试 12-04–12-18、决赛 12-26 北京、奖金池与六维评分、多窗口与 30 分钟无崩溃准入、开源加分、COI 边界、七项目映射与 48h 清单（soak 复选框仍 `[ ]`）。
  - 独立 GET 官网 HTTP 200 并存档；规则 PDF 8 页提取核对：日期 / 奖项一致；作品须关联 GitHub 并填参赛 Commit ID；素材精确规格（图标 JPG 1024² ≤4MB；海报 2560×1440 与 1024² JPG ≤5MB；详情图 ≥1 张 2560×1440 ≤5MB；详情视频选填）；准入含「连续运行 30 分钟无崩溃 / 卡死 / 数据丢失（短时体验可重复完整流程验证）」；获奖须姓名 + 身份证号代扣个税、须 Vibe Lab 实名发布。
  - 官网条款 COI 原文：赛事主办方及承办方直接参与人员、评审专家及其直系亲属不得参赛；报名是站内表单（`/api/register`、`/api/submit/check`、`/api/submit`，JS chunk 实证），字段含姓名 / 手机号 / 微信 / 邮箱 / 100 字创意 / 赛道 / 条款同意 + 二次确认；真机预约是另一个飞书 Base（仅周五六日 3 时段 / 天、每城每时段 ≤3 组），无预约记录。
  - 操作草稿存在于 `~/Downloads/PICO-XR-QA-2026-12-04/SpaceProgram/参赛报名与交件草稿.md`（15.8KB）：GazeDrop 首选 Spatial 赛道决策、可粘贴报名表字段、Vibe Lab 中英介绍、七作品赛道表、6 步交件流程，并明确「本人仍需确认身份与联系方式、权属与报名状态，决定参赛及授权」「表单与 Vibe Lab 均未发出」。该目录非 git、权限 700，两个 kit 仓库均未引用。
  - GazeDrop 参赛移交包 A（`参赛移交包-GazeDrop-A.zip`，14.46MB，SHA256 前缀 `cbb0c962`）核验扎实：JDK17 + Gradle 8.13 从 git bundle 全新构建 assembleRelease 46 任务成功（49.19s）、APK 26.58MB、v2 签名验证通过、16KB 对齐、仅 arm64-v8a、与头显已装包同证书；4 张投稿 JPG 尺寸 / 大小全部合规、EXIF 已移除；核验 JSON 明确 `officialSubmissionMade=false`、`publicVibeLabUpload=false`。
  - 五个公开仓与四个作品 Release / CI 真实；头显只读实证四作品已装（GazeDrop 0.1.0、NetSight 0.2.0、Neon 0.1.0、HoloVoice debug 0.1.0-debug 落后 Release v0.2.0）。
  - **压测记录为零**：`spacepro xr soak-test`（`internal/xr/inspect_capture.go:619`，轮询 pid 存活 / 重启 / PSS / FATAL+ANR 出 JSON，含单测）就绪，但全机无任何 1800s soak 报告；设备 usage stats 显示各作品只有秒级到约 10.5 分钟冒烟。
  - **视频声明失实**：直接探测四个 Release showcase MP4，时长仅 NetSight 4.315s、HoloVoice 5.667s、GazeDrop 6.233s、Neon 10.333s（均 1920×1080@30），而三份 `CONTEST_SUBMISSION_KIT.md` 声称 2:40–2:45 真实实录并把视频项打 `[x]`；全机无 `<3 分钟` VR 实机成片；头显录屏目录仅有 12-02 两段系统录屏（抽帧证实是用户三屏日常，非应用演示）。
  - 版本链未对齐：包 A 源码根对应本地 bundle `47f25b7` / 公开仓 `32332b8`，GazeDrop 主仓 HEAD 已到 `2693df6`（03:12 同意流新功能、CI 绿）；HoloVoice 工作区曾有 5 个未提交修改、头显包落后约 6 个提交；Neon 改名提交只在功能分支。
  - 报名 / 账号零痕迹：Chrome 历史 12,536 条 URL 中 spaceprogram / developer-cn / vibelab / devpost / 预约 Base 计数均为 0；各 Ego Profile 无大赛站记录；Codex 会话无 `/api/register` 或 `/api/submit` 字符串；全机无 COI 签认 / 授权记录；飞书 PICO 用户群内「内部同学可以参加吗」的提问无官方答复。
  - 并行外部线：`nwverse/persona#21972` DRAFT、CONFLICTING、无 CI / 评论；`buffin-ai/buffin#569` OPEN、检查波动；四个 Boulea7 应用仓 PR #1 全部 OPEN 未合并。
- **缺口**：
  1. COI / 外部参赛合规闸门未由用户本人完成（官网条款 + 海外 Devpost 雇佣资格硬排除），全机无书面结论或授权。
  2. 验收要求的比赛台账 + 倒排看板不存在于仓库；唯一草稿在非 git 的 Downloads 证据包，未同步进 `docs/CONTESTS_AND_AWARDS.md` 或入库台账。
  3. 30 分钟无崩溃压测报告为零，不满足规则准入第 3 条的可核验证据。
  4. 缺 `<3 分钟` 真实 VR 实机视频，且材料包勾选与实物严重不符。
  5. 1–3 个作品未正式锁定，参赛 Commit / Release APK / SHA / 头显装机版本未对齐。
  6. Neon Coaster 纯 WebXR/Three.js + 薄壳、无 Spatial/Unity/Unreal SDK 依赖，按规则四类作品定义不属三赛道任一形态，赛道资格须主办方书面确认，不能直接计入主力作品。
  7. 报名材料未最终成包（真实姓名 / 手机号 / 微信 / 邮箱 / 团队信息只能用户填；英文一句话简介 / AI 过程记录待整理）；PICO 开发者账号、实名、Vibe Lab 发布均未完成。
  8. 线下真机预约（今天 12-04 是首个开放日，周末 12-05/06/07 窗口）无记录。
- **补做方案（按 D-15 倒排）**：
  1. **今天（用户本人，约 30 分钟，最高优先）**：对照条款完成 COI 自查；通过雇主合规 / HR 渠道或发信 `pico_devrelations@picoxr.com` 核实员工参赛与领奖口径（发信属外部发送，需用户授权，Claude 可起草）；书面决定 a) 正常参评冲奖 / b) 仅非评奖开源展示 / c) 以外部合格队友组队；确定参赛组合（建议 GazeDrop 主攻 PICO Spatial + NetSight 第二 + HoloVoice 第三；Neon 待资格答复；Persona/Buffin 走上游 good case 线不占首批）；给出报名联系信息与授权范围（代填还是本人点击提交）。
  2. **今天（Claude，独立分支 `claude/contest-ledger` + PR）**：把 Downloads 草稿升级为 `docs/CONTEST_LEDGER.md`（字段：作品 / 赛道 / 锁定 Commit / APK SHA256 / 素材清单与规格核验 / soak 报告路径 / 视频路径 / 报名回执 / VibeLab 回执 / 状态 / owner / 日期）与 `docs/CONTEST_COUNTDOWN.md`（12-04 COI+预约+锁版本；12-05~06 soak 与录屏；12-07 成片；12-08 材料成包；12-10 前 Vibe Lab 云打包；12-12 前报名 + 提交草稿；12-15 全作品复验；12-18 真机期最后周末；12-19 09:00 前最终提交）；在 `CONTESTS_AND_AWARDS.md` 顶部加 12-04 复核状态段（COI 原文、表单流程、JPG 规格、包 A 结论与缺口指针）。不直接写 Codex 主树。
  3. **12-05~12-08（需用户给头显 60–90 分钟窗口）**：对锁定包跑 `spacepro xr soak-test --package <pkg> --duration 1800 --interval 20`，期间每 5 分钟操作一次核心闭环，JSON 报告存各仓 `docs/soak/` 并登记台账（Passed=true、PID 稳定、FATAL/ANR=0、PSS 无单调泄漏）；连续窗口不可得时按规则「短时体验重复完整流程」跑脚本化长测（如 GazeDrop 200 次收发循环）留日志，但仍建议补一次真连续 30 分钟。
  4. **12-06~12-10**：用 `spacepro xr capture-video/capture-shot` 或头显系统录屏按 `CONTESTS_AND_AWARDS.md` 节奏（15s 空间钩子 → 痛点 → 多窗口完整闭环 → 架构 / AI 工作流 → 一条命令复现 + 开源地址）录每作品 ≤180s 真实 VR 片，必须拍到多窗口同屏与眼手 / 手柄交互；ffprobe 核验后作为新 Release 资产（如 `*-showcase-full.mp4`）；同步修正三份 KIT 中与实测不符的 `[x]` 与时长声明。
  5. **12-08 前版本对齐**：每作品选定参赛 Commit（建议用已绿 CI 的最新提交重新出包并复跑包 A 式核验，或明确以某 tag 为准并映射本地 bundle），打 `contest-cn-2026` tag、发布对应 Release APK + SHA256；HoloVoice 先提交工作区修复出 v0.2.1 并装同版；NetSight 同步 HEAD 出 v0.2.1；生成每作品提交材料目录（中英一句话 / 简介 / 标签 / 特性、操作说明、依赖与测试条件、AI 工具与模型记录、许可与素材署名、迭代说明）。
  6. **12-10~12-15（用户账号动作，Agent 辅助）**：注册 developer-cn 账号 → 个人组织 → 身份证实名（约 1 工作日）→ 财务信息；Vibe Lab 提交 Android Spatial 云打包，描述带前缀【PICO Space Program 参赛作品】并上传合规 JPG 四件套；随后官网弹窗报名（COI 未确认或未授权前不提交），用「提交作品」关联手机号、GitHub URL + 精确 Commit ID、Vibe Lab 状态；回执回填台账。
  7. **并行**：今天 / 明天抢 12-05/06/07 飞书真机预约；就 Neon 赛道资格与员工参赛口径向官方社群 / 邮箱求证（Claude 备问询要点）；处理 persona#21972 冲突与 buffin#569 剩余检查；12-18 前留缓冲（规则允许截止前多次更新）。
- **建议执行者**：**用户本人**（COI 决策与审批、报名 / 提交点击、账号实名、联系信息、头显窗口、周末预约）；Claude 泳道（台账 / 看板文档 PR、soak 执行与报告落盘、视频剪辑与规格核验、中英字段与 AI 过程记录、问询草稿、PR 交叉评审）；Codex（主树与各应用分支的代码稳定、重新构建、PR 合并收口）。

### M3. PICO 开发者账号申请 / 认证与多渠道上架准备（至少一个作品可立即提交）

- **出处编号**：CODEX#33、CLAUDE#3、AGY#56、AGY#63（意图图 G6/H3）。
- **状态**：`partial`。渠道研究台账扎实，但账号实际状态为零、签名 / 隐私 / 截图 / 视频四类商店硬缺口未补，「至少一个作品达到可立即提交」未达成。
- **证据（已核实）**：
  - `docs/DISTRIBUTION_AND_STORE.md`（152 行，与 `origin/main` 逐字节相同）覆盖四条分发路径、WebSpatial manifest、16KB/R1001 图标、Vibe Lab CLI、PXRC 三支柱与 CE-001~016 避坑。
  - `docs/research/claude-sweep/pico-dev-account.md`（295 行，12-04）是高质量账号 / 上架台账研究：双区注册（developer-cn 主体与 developer 海外主体）、个人身份证组织认证约 1 工作日、抖音 UID 收款、电子牵协议、审核 5–7 工作日、周四发布日、素材硬规格、中文隐私政策强制、IARC、版号风险、7+ 商店外渠道、Space Program 时间线与 COI。该文件已提交推送至 `origin/claude/takeover-board`，但 GitHub 默认分支 main 上路径 404、该分支无 PR。
  - 账号动作零痕迹：Chrome 两 profile 对开发者门户 / Vibe Lab / 大赛站访问为 0；`~/.pico/cli` 只有遥测历史无 auth/config；本机无 pico-release-cli；shell 历史无相关命令；无私密账号台账文件。
  - **签名硬伤（决定性）**：全盘唯一 keystore 是 `~/.android/debug.keystore`；四个作品的 release APK 与 GitHub Release 资产经 apksigner 复验均为 `CN=US,O=Android,CN=Android Debug` 同一调试证书（SHA-256 前缀 `98b0045e`）；GazeDrop / NetSight / Neon 的 `build.gradle.kts` release 块显式 `signingConfig = debug`（约 37/38/43 行，注释称无 release keystore 时回退 debug）；HoloVoice v0.2.0 资产直接命名 `release-unsigned.apk` 且验签 DOES NOT VERIFY；五仓 `gh secret list` 均为空。头显已装包全部同一 debug 证书，与未来 release 包不兼容（升级需卸载，要占用三屏窗口）。
  - 已达标项（实测）：GazeDrop / NetSight 包 targetSdk35、仅 arm64-v8a、zipalign -P 16 通过；三层 R1001 图标源与 1024 PNG 具备；四仓 assets 有精确 2560×1440 宽海报与 1024² 方海报；`spacepro system preflight --json` NetSight 5/5、GazeDrop 4/4 ok。该 CLI 不校验签名类型 / 版本不变量 / 隐私 URL / 截图数量 / 视频时长。
  - **隐私政策完全缺失**：四仓全量检索 privacy policy / 隐私政策 / 隐私协议 / `*privacy*` 文件名 0 命中，无托管隐私 URL——中国区商店硬性拒发项（GazeDrop 局域网传输、NetSight 网络扫描 / SSH / ONVIF、HoloVoice 麦克风 / 声纹 / 端侧 ASR、Neon 游戏均需中英双语政策，中文须写明数据存储地点与主体）。
  - **截图组不合规**：每仓 2560×1440 图像仅 1 张宽海报；不存在 4–7 张 2560×1440 详情截图组；现有截图多为 1920×1080 或 Mac 窗口非标尺寸；图标缺 mdpi~xxhdpi 各密度桶。
  - **视频不达标**：同 M2，Release 片 4.3–10.3s，KIT 分镜仍是脚本且勾选失实。
  - **分级 / 审核预案空白**：四仓无 IARC / 中国分级问卷材料、无 per-app 审核 Q&A / 测试账号 / 权限用途说明 / 拒审预案。
  - `docs/BOARD.md` 仍把「开发者账号、上架与比赛路线」列在「下一批」，无本需求状态行。
- **缺口**：账号台账与注册 / 认证 / 协议 / App ID 状态为零；COI 前置未决（与 M2/M4 同一闸门）；无正式 release 签名；无隐私政策；无合规截图 / 密度图标 / 实机视频；无分级与审核包；研究文档未进 main 交付线；CLI 预检覆盖不足；分支 / 工作树不稳定导致 Commit 无法锁定。
- **补做方案**：
  1. 用户侧今天启动合规确认（同 M2 第 1 步）；COI 未过则定位调整为「开源 + 免费 Vibe Lab 展示 + 不领现金奖」，海外现金赛道不报名。
  2. 合规口径明确后用户本人注册 developer-cn → 个人组织 → 身份证实名 → 抖音 UID / 钱包收款（约 1 工作日审核），可选海外区；每步状态记入**私有** `pico-private-notes/STORE_ACCOUNT_LEDGER.md`（不含密码 / Token），公开仓 `docs/STORE_LEDGER.md` 只记状态布尔与官方链接。
  3. 签名规范化（用户保管密钥，Claude/Codex 出补丁）：`keytool -genkeypair` 生成专用 `pico-boulea-release.jks`（密码入 1Password / 钥匙串，不入库）；各 `android/app/build.gradle.kts` 改为从 `keystore.properties` / 环境变量读签名，缺失才回退 debug 并构建警告；对主攻作品（建议 NetSight：多窗口 / 真实协议 / 素材最全，契合 CN Spatial 高奖档；GazeDrop 第二）clean assembleRelease，apksigner 确认证书 DN 为个人 / 组织名而非 Android Debug，复跑 zipalign 与 preflight；登记 applicationId / versionCode / versionName / 证书指纹并永久复用；GitHub secrets 配置后由 tag CI 构建。若用户决定长期 debug 侧载，则在 README / Release 明确披露调试签名事实与升级同签名要求。
  4. Claude 立即起草四作品中英双语隐私政策（逐项列权限用途与数据边界：NetSight 局域网扫描不出设备、无账号、bridge 仅局域网；HoloVoice 音频 / 声纹 / 端侧模型；GazeDrop 传输；Neon 游戏），托管到 GitHub Pages 或自有 HTTPS（中国区链接备案口径提审前工单确认）。
  5. 头显窗口内按商店构图重拍每作品 5 张 2560×1440 PNG（≤5MB）与 ≤180s 1080p/1440p 视频（≤100MB）；用三层源导出 mdpi 48 / hdpi 72 / xhdpi 96 / xxhdpi 144 / xxxhdpi 192 密度图标与 1024 上传图；Neon 海报改用实机 2560×1440 截图重制，不放大 720p 源。
  6. Claude 起草 IARC 问卷答案与中国区分级自评、逐应用审核备注（测试路径、多窗口操作、30 分钟稳定性、权限说明、隐私链接、无 UGC / 无账号或内容检测方案）、测试账号与拒审 Q&A（签名 / 16KB / R1001 / 截图规格 / 中文隐私 / 版号口径；工具类先按非游戏提审，Neon 商业化版号风险走海外先发或企业主体路线）。
  7. 工程沉淀：给 `spacepro` 增加 `store preflight --apk --listing-dir`（签名证书非 debug、versionCode 单调、截图 4–7 张规格、视频时长 / 规格、隐私 URL 可达、vibelab 字段完整性）与 `account checklist --region cn|global`；把 `pico-dev-account.md` 开 PR 合入 main 或在 DISTRIBUTION_AND_STORE 索引；BOARD 增加「PICO 账号与上架冲刺」行并随台账更新。账号认证通过后先 Vibe Lab 提交 NetSight（补全中英描述 / videos / 参赛前缀，锁定完整 Commit），再并行正式 Store 提审（注意周四发布日与 5–7 工作日审核）；所有外部提交前向用户展示内容并获逐项授权。
- **建议执行者**：用户本人（COI、注册实名、密钥密码保管、外部提交点击、头显窗口）；Claude（隐私政策 / 元数据 / 分级 / 审核包 / STORE_LEDGER / CLI 门禁 / 研究文档 PR，Haiku 可并行起草四仓文案）；Codex（Gradle 签名改造、CI secret 接线、素材录制与新包构建，在各应用工作树单一写入）。

### M4. 可持续变现路径落地 + 员工合规与第三方素材商用核查

- **出处编号**：CODEX#33、CLAUDE#3、AGY#63（意图图 N6/G5/H2/H4）。
- **状态**：`partial`。四条路径的方案文档实质形成且 CC0 审计有亮点，但最完整方案只在未合并分支；COI 门禁缺失；IP 商标词仍在公开 main / Release / 仓库描述；四条路径无一推进到真实执行。
- **证据（已核实）**：
  - `docs/research/claude-sweep/monetization.md`（342 行 / 73.8KB，提交 `bc1fcdd`，已推 `origin/claude/takeover-board`，远端 blob 已核验）覆盖：赛事（CN 池 ¥462,400+、单项 ¥1–6 万、12-19 截止；Devpost $50k / 最高 $10k、2027-02-01 截止、646 参与者；金陀螺据第三方口径 12-06 截止待核）；商店付费 / IAP（个人 2025-04 起自助付费、审核 5–7 工作日、周四发布、Entitlement 强制、月结、CN 个人抖音 UID + 代扣个税、海外 10% 新加坡预提税；分成官方未公开按 70%/50% 假设；定价建议 CN ¥12–38、海外 $4.99–14.99）；广告（B 站激励 / 充电、YouTube YPP 门槛与 RPM）；开源生态 / good case / B2B（爱发电抽 6%、GitHub Sponsors 0 费；XR 定制报价区间；PICO 企业客户与 LBE）；含阶段时间线与 12 个月收益推演，诚实标注 12 项待验证（第 12 项即 COI）。
  - `docs/CONTESTS_AND_AWARDS.md` 第三节专写 COI 边界；`pico-dev-account.md`、`pico-contests.md`、`free-3d-assets.md`（413 行，CC0 源清单与六级许可）在同分支。
  - 比赛材料与 CC0 审计基本成立（同 M2/M3）：Neon `game/public/assets/coaster-world/CREDITS.md` 对随包 4 个 Poly Haven CC0 文件逐文件列作者 / 来源 / 改编 / 三角面 / 字节数并给 digest 重建脚本，且复制进 Android assets；kit `examples/orbit-courier/ASSET_CREDITS.md` 逐素材（NASA CGI Moon Kit + SHA256）；`~/Developer/Personal/pico-asset-library/` 有 Kenney 17,544 条 CC0-1.0 manifest、ambientCG / Khronos 清单（本机非 git 仓，未入库）。
  - **合规与 IP 现状与验收要求相反**：全机无 COI 确认文件；五个仓库无 `noncommercial` / `learning` / `ip` 分支或隔离策略文档；IP 商标词仍在公开商用面——GitHub 仓库描述中 Neon 为「NEON COASTER 2077 x ARCANE EXPRESS — Dual-world 90fps WebXR…」、GazeDrop 为「Kiroshi Gaze-Lock…」；Neon `game/src/core/i18n.ts` 用户可见「霓虹夜城 2077 × 魔导城堡星夜快线」、track 名含「霓虹夜城 2077」，`game/src/worlds/nightCity2077.ts` 文件名 / `id:'nightCity2077'` / World 根名 / 种子 / README deep link 均保留；02:53 改名提交 `b38d093`（雨线城 / Rainline City、魔导城堡 / Arcane Castle + 换海报）只在 `feat/station-boarding` 未合 main，v0.1.0 Release 与头显旧包都是改名前版本；GazeDrop `GazeDropStrings.kt` 仍有「歧路司扫描」「KIROSHI 万物背景光学扫描」「2077 风格背景参数档案」等直接用户可见功能名，`docs/PROTOCOL.md` 整节 Kiroshi Scan API，v0.1.0 Release 标题含 Kiroshi/Trisolaran；NetSight `web/src/i18n/index.ts` 有 `themeCyber:'Kiroshi'` 与向导文案，`NetSightStageScreen.kt` 与 CONTEST KIT 评分表 / 分镜把「Kiroshi 2077 ↔ ctOS」当卖点，v0.2.0 Release 标题含 Kiroshi Optics；HoloVoice README 交叉链接称 NetSight 为「Kiroshi / ctOS CyberDeck」。「奶蛙」未进入代码 / 素材。
  - 素材审计盲区：`~/Developer/Personal/pico-asset-library/cyber-fan/`（OGA cyberpunk 包 + GitHub HUD kits）只有零散 License.txt，无 manifest 分级，可能含 CC-BY/NC 或 IP 衍生素材；尚无项目引用该目录。
  - 变现执行层为零：五个 README 无爱发电 / GitHub Sponsors 入口；四应用源码无真实 Entitlement / IAP / 计费集成；无开发者账号 / 报名 / 提交证据；无官方 BD / good case 接触材料。
- **缺口**：COI 书面确认缺失（奖金 / 收费上架硬前置）；「IP 素材只留非商用学习分支」未执行且无分支隔离；Neon 改名只完成一半且未发布；GazeDrop / NetSight 完全未去标识；最完整变现方案未成为 canonical 计划（无 owner / 状态 / 门禁勾选）；四条路径零真实执行；第三方素材许可矩阵未覆盖 cyber-fan 与全应用 THIRD_PARTY_NOTICES；比赛最终交付物未锁定（同 M2）；金陀螺 12-06 窗口临近且补报未核实。
- **补做方案**：
  1. 用户今天向雇主合规渠道提交「个人以 Boulea7 名义注册 PICO 开发者、Vibe Lab 免费发布、参加 Space Program（含奖金）、商店个人付费上架」的 COI / 外部活动审批；同时在内部开发者群 / 工单确认员工参赛口径。审批未过前，带奖金赛道只备料不提交不领奖，商业上架暂缓或改走无冲突的开源生态 / B2B；书面结论（可脱敏）放入私有笔记并作为公开 `docs/MONETIZATION_PLAN.md` 的门禁状态位依据。
  2. 建立 IP 隔离结构（Claude 出逐文件改名映射与补丁建议，Codex 落分支）：在 neon / gazedrop / netsight 新建 `noncommercial/ip-learning` 分支（或独立私有仓）归档含 2077/Kiroshi/霍格沃茨/奶蛙实验内容的历史提交、素材、海报，README 声明非商用学习、不参赛不上架；main 与参赛分支执行去 IP 化——GazeDrop「歧路司/KIROSHI/2077 风格」改为原创品牌（如 OpticScan 类）并同步代码标识符；NetSight `themeCyber:'Kiroshi'` 改自有主题 id 与文案；Neon 将 `nightCity2077.ts` 重命名 `rainlineCity.ts`，TrackId / World 名 / deep link 全改 rainline-city，保留「赛博朋克」通用风格词（题材不受版权保护，商标词与专有名称必须清除）；同步用 `gh repo edit --description` 改五个仓描述、`gh release edit` 改旧 Release 标题或发新版（GitHub 写操作需用户授权）；两份 KIT 删除 Kiroshi 卖点。
  3. 素材许可闭环：给 `pico-asset-library/cyber-fan` 每个包补 LICENSE 识别与 manifest（CC0/CC-BY/OGA-BY/NC/QAL 分级），NC 与 IP 衍生素材移入学习分支且禁入参赛 / 付费包；对四应用全部随包资产跑许可扫描，生成各仓 `THIRD_PARTY_NOTICES` 与应用内「素材致谢 / 开源许可」页；把 Neon CREDITS 模式推广；可加 `scripts/check-asset-ledger.py` 进 CI。
  4. 把 `monetization.md` 整合为主仓 `docs/MONETIZATION_PLAN.md`，每条路径加「目标产品 / 定价 / 账号 / 合规 / 收益假设 / 时间线 / 负责人 / 状态 / 门禁证据」表，顶部放 COI 状态位；开 PR 请评审合并（与 M6 的看板 PR 协调，避免 docs 冲突）。
  5. 推进至少一条路径到「已提交 / 已验证」：优先中国区赛事（与 M2 同一条关键路径）——清理后代码重新 assembleRelease、soak、改名后实录、APK+SHA 传 Release；用户完成 COI 与账号后报名 + Vibe Lab 提交；金陀螺 12-06 前由用户决策是否补报 Neon（Claude 先核实截止与材料要求）；海外 Devpost 英文材料（描述、YouTube 视频、仓库协作者）备 2027-02-01 场。
  6. 不依赖 COI 的开源生态基础设施先落地：五个 README 加 GitHub Sponsors / 爱发电入口与赞助权益（账号需用户开通）；把 kit MIT 工具链整理成给 PICO BD / 开发者关系的一页纸 good case 材料（脱敏、不含雇佣关系表述），利用 12-04~12-18 真机测试期与 12-26 决赛窗口接触官方。
  7. 设备窗口内由 Codex 把清理后的四个新 APK 装到头显复核版本 / IP 文案 / 稳定性（同 M2/M3 窗口合并）。
- **建议执行者**：用户本人（COI、金陀螺 / 组队决策、账号与赞助账户、GitHub 写授权、设备窗口）；Claude（canonical 变现文档 PR、IP 改名映射与补丁、许可 manifest 与审计脚本、英文材料、good case 一页纸，Haiku 批量做许可识别）；Codex（各仓改名实际提交、分支合并、Release 重建、装机）。

### M5. 每个 PR / 交付达到可对外演示的大厂质量门（中英说明、默认中文 i18n、截图组、头显实机视频、四视角评审闭环）

- **出处编号**：AGY#60、AGY#75、AGY#76、AGY#73、CODEX#31、CLAUDE#3（意图图 N3/I6/I8/I9/J7/B1.3；AGY#76 原话「太丑了……点进去都不知道该怎么操作」）。
- **状态**：`partial`。i18n 基础与部分评审材料真实，但 8 个在途 PR 无一附带与当前 head 匹配的头显交互视频、无一完成落盘的四视角评审与阻断清零；旗舰 Persona PR 未达「敢直接演示」。
- **证据（已核实）**：
  - 8 个 PR 全部 OPEN、GitHub 无人类 review/approve：`nwverse/persona#21972` head `e8c19529`（与本地 persona-spacepro-integration worktree 一致、干净），DRAFT、CONFLICTING、110 文件 +4097/-851、CI 全 skipped、0 评论；PR 正文全英文无中文段；媒体仅 6 张构建宿主浏览器渲染 PNG + 1 张指向旧 PR 的头显 PNG，无视频；正文自述最新 APK `2f1614dc` 待安装、前台启动 / 系统文件选择器 / 真实对话三项物理验收待做、人工视觉评审待请求。头显只读哈希比对：机上 `com.example.persona.spacepro` base.apk 为旧包 `fe221a8a`（lastUpdate 01:54），PR 最新包未装。
  - `buffin-ai/buffin#569` head `7fa9de34`（PR 时），169 文件 +25574/-293；正文英文主体 + 末尾简短中文；媒体仅 2 张旧协议 7 静态头显图，无视频；零评审；最新 run 的 Lint(type information) 曾失败后转 pass，部分 Test/Browser shard pending；本地 `buffin-pico-v32-20261203` HEAD `b8dd6f57` +4 未提交改动、领先 PR head，Codex 正在重构启动 UX（03:10–03:12 仍有活跃脚本 / 进程）。早期深度评审 `/tmp/buffin_review.md`（204 行，审早期 head）记录六大阻断：默认 Demo 假数据、Merge 反向且假成功、空任务串操作、Approve 可发 Deny / 扩大授权、审批未送达显示成功、重连失败回落 Demo 写逻辑，外加原生桥任意网页可调 + 明文 HTTP、lockfile 镜像改写、分支冲突、CI 未跑；当前 PR 已大改（真实 daemon、27 JVM、CI 曾全绿含 33,421 测试、真机哈希匹配），但无书面逐条复审与清零记录。
  - `nwverse/open-lark#4304` head `483a1ea5`，中文标题 / 全中文正文无英文段；媒体仅「账号与连接」实拍 connection.png（地址遮盖）+ 浏览器登录预览；正文自认眼内立体 Dock 与冷启动 / 交互仍待佩戴验证；零评审。
  - 五个 Boulea7 idea PR 均 #1：kit#1 head `37fa0dc`（主树有未推送 / 脏改）、gazedrop#1 `2693df6`（clean）、holovoice#1 `eea776e`（本地曾 13 脏文件）、netsight#1 `c0b3339`（clean）、neon#1 `a82d811`（本地领先 +2 脏）；均有 cubic / sourcery / CodeRabbit / codex-connector 机器人评审；Codex 写入的 review-state 显示 kit/gazedrop/holovoice 当前 head 仍 `has_unresolved_findings=true`，netsight/neon 清零。
  - 头显媒体实情：`/sdcard/DCIM/ScreenRecording` 仅 12-02 两段（1.4s/1.3MB 与 24.3s/29MB，2560×1440），抽帧证实是用户三屏日常（动画 + OpenLark 面板 + 聊天窗 + 录屏 HUD），非应用演示；12-03/04 无新应用录屏；仓库内无头显视角视频文件（仅示例素材与 persona hub_tour）；现有头显实拍视频全部属于 12-03 旧 Release（kit v0.3.0 主片 49.8s/18.9MB 经抽帧联系表目视确认为七应用空间交互实拍，质量高但早于 12-04 PR head；分应用片 1.2–2.3MB）；PR 内新增视频仅 GazeDrop 7.6s 与 Neon 17s 且都是桌面录屏（正文如实标注桌面）。
  - i18n 正面落地：Persona web 以 `zh-Hans` 为源语言、en 兜底且有 catalog / fallback 测试；GazeDrop / Neon 非 en 即 zh-CN 的默认探测；NetSight 完整英文 + 简体中文双份；HoloVoice 有 zh-CN/en 词典与 Android `values-zh-rCN` 162/41 条，但默认 `res/values/strings.xml` 是英文（中文仅限定语，英文为兜底默认）——与「默认中文」要求有偏差。
  - 评审闭环未落地：`docs/BOARD.md` W6「94 组截图 / 视频 + 7 个 PR 视觉评审」仍 ⏳，计划产物 `docs/handoff/VISUAL_REVIEW.md` 与 `docs/handoff/GAPS_QUALITY_GATE.md` 不存在；`/tmp/agy14-review`、`/tmp/codex12-review-frames` 等是评审准备产物，无报告落盘；三个主 PR 在 GitHub 零评审。
  - 版本漂移多处：Persona 机上旧包；Neon 机上 `e7194751` 而 PR 包 `f5ccde39` 待装；NetSight 最新 PR 包未装机；kit / Buffin / HoloVoice 本地树领先 PR head 且有脏改——PR 媒体 / 哈希与在做代码可能再次错位。
- **缺口**：Persona 旗舰 PR 未达敢演示门（三项物理验收 + 人工视觉评审 + 中文段 + 版本匹配视频）；8 PR 无当前 head 的头显交互视频；四视角评审无落盘、阻断无逐条清零；PR 中英详细说明不统一（Persona 全英、OpenLark 全中、五个 idea 全英、Buffin 仅短中文）；完整截图组按 PR 版本不齐；动画 / 交互反馈无统一说明文档与动效清单；媒体与 PR head APK 哈希无绑定检查；头显采集硬前置（用户三屏窗口）未满足。
- **补做方案**：
  1. 立即落地评审闭环文档：用 Haiku 并行子代理对 8 个 PR 的媒体 + 代码做 UI/UX、交互逻辑、性能、首次上手四视角评审，产出 `docs/handoff/VISUAL_REVIEW.md` 与 `docs/handoff/GAPS_QUALITY_GATE.md`（钉 head SHA、P0–P2、文件:行、补丁建议），经既有 autosync 机制落 `claude/takeover-board`；逐条核对 Codex 在 kit/gazedrop/holovoice 当前 head 的未解决 findings 是否仍存在于最新本地树，形成 findings → 修复 commit → 复审结论表；对 Buffin 六大阻断在隔离真实 daemon + 真机上逐条复验并出闭环记录。
  2. 统一 PR 文案门：Persona#21972 补等权完整中文说明（验收方式、真机状态、媒体索引）；OpenLark#4304 补英文段；五个 idea PR 补中文摘要段并各写「动画与交互反馈」小节（动效清单、reduced-motion / reduced-transparency 行为、反馈时序与测量，如 Neon 灯笼脉冲 60 帧采样、GazeDrop 字节进度 / 回执、Persona 12.7ms 反馈测量、字幕对比度 1.1→14.3）；Buffin#569 把短中文扩成完整双语说明；HoloVoice Android 把默认 strings 改为中文或按用户语言默认（与 i18n 默认中文要求对齐）。
  3. 约头显窗口后执行媒体采集（只用 kit 已有 `spacepro xr capture-video/capture-shot` 或系统录屏与只读 / 采集命令）：先把各 PR 当前 head 构建 APK 安装到位（先确认各树提交 / 推送稳定），按统一分镜每应用录 20–40s 头显视角交互视频，覆盖配对 / 首屏 → 主菜单 → 核心流程 → 结果页，并补静态截图组（Persona 配对 + 真实对话 + 文件恢复；Buffin 工作台 / 终端接管 / 审批 / diff / 拓扑；OpenLark 冷启动工作台 + 空间审批 + Dock；HoloVoice 开始字幕 → 双语结果 / 翻译；Neon Tidepost 登车 → 骑行 → 邮戳；NetSight 新手引导 + 雷达核心；GazeDrop 注视锚点 + 互传）。
  4. Persona 专项：窗口内完成 PR 自列三项物理验收（前台启动、系统文件选择器、同配对真实对话与草稿），录制「点进去就知道怎么操作」完整演示；用头显实拍替换 / 补充浏览器渲染图；把四视角评审与修复记录贴到 PR#21972 评论并在 `docs/android/pico-space-pro.md` 留档；达到 AGY#76 标准后请用户本人确认敢演示。
  5. Buffin 复审闭环：Codex 推送启动 UX 重构后，Claude 按六大阻断逐条复验（写操作结果真实性、任务隔离、审批选项语义、失败态、Demo 隔离、语音不直接提交、原生桥白名单 / HTTPS），在 PR#569 发复审结论评论，阻断清零后再谈合并（私有仓遵守组织边界）。
  6. 媒体版本治理：新视频 / 截图更新进各 PR 正文与 `docs/media` 或新 Release 资产分支，PR 媒体链接全部钉到当前 head commit；扩展 `build/spacekit-review/check-review.mjs`（或新增脚本）做「PR 媒体 ↔ PR head APK 哈希」对应检查与视频时长 / 分辨率 ffprobe 校验。
  7. 评审记录模板化入库：每仓 `docs/REVIEWS/` 或 kit `docs/QUALITY_GATE_REVIEWS.md` 落 2026-12-04 质量门报告（四视角、findings、修复 commit、复审、阻断状态），作为合并前硬门；三个主 PR 在 GitHub 补 Agent 评审评论（写评论属外部动作，需用户授权或由用户 / 编排流程统一发出）。
  8. 并行度按用户要求拉满：编排器再开 Haiku 子代理分别深挖每个 PR 的代码级阻断与媒体可用性，Sonnet 汇总，避免只做文档不碰实现。
- **建议执行者**：Claude 主导评审 / 双语文案 / 报告 / 媒体清单（Haiku 扇出、Sonnet 汇总），Persona 工作树干净可由 Claude 在独立分支提文档 / 补丁；Codex 继续 Buffin 启动 UX 重构与 kit / 应用代码修复并推送；**用户**给头显时间窗、做最终「敢演示」验收、授权 PR 评论与合并。

### M6. GitHub 开源仓库矩阵与工程规范收口（怀疑论复核改判）

- **出处编号**：AGY#25、AGY#60、AGY#74、AGY#73、CODEX#9、CODEX#21、CLAUDE#1（意图图 F10 等）。
- **状态**：原核查判 `done_weak`；怀疑论者独立复验后裁决 `upheld=false`——矩阵「真实建成且可用」的底层主张反驳不掉，但对照验收明文，BOARD 入默认分支、Issue 治理、正式签名 Release、逐素材台账进入公开 main、五个 PR 合并、两个外部 PR 闭环均未在核查时点完成，按验收硬条款**改入必须补做**（多数成果已在绿色 PR 分支待命，属差最后合并与治理，而非不存在）。
- **证据（已核实，含怀疑论独立复验）**：
  - 底座为真：Boulea7 账号下 `pico-space-pro-kit`、`gazedrop-xr`、`holovoice-xr`、`netsight-mr`、`neon-coaster-xr` 五仓均 PUBLIC，remote 均为 `https://github.com/Boulea7/<repo>.git`；所有 ref 提交作者唯一为 Boulea7 个人身份（global / local config 一致，无公司身份）；提交量 kit 69 / netsight 15 / neon 15 / gazedrop 14 / holovoice 13，跨度 12-02→04，含多轮 fix/feat/docs/ci 与 Release；五仓根 LICENSE 均 MIT；main 最近 CI 全绿且 job 含真实 Go vet+race+cross-build、npm typecheck+vitest+build、Gradle 单测 / lint / assemble、16KB 与 R1001 校验、zero-leak；五仓自带零泄露审计逐一实跑通过；全分支 `git log -G` 扫密钥 / 序列号 / 私网 IP 命中均为审计脚本正则文本本身；PR 均有 GitGuardian 成功。
  - Agent Skill 成体系且在 main：kit 两个 skill（58 / 238 行）、gazedrop 115、holovoice 205+110、netsight 282、neon 87，均有 frontmatter 与硬安全规则；README 均含特性 / 构建 / 测试 / 真机媒体 / 许可 / Agent 入口（NetSight 完整中英双份）。
  - **BOARD 不在默认分支**：`gh api docs/BOARD.md?ref=main` 返回 404，kit main 全树无 BOARD；`docs/BOARD.md` 只在 `claude/takeover-board` 分支（约 7KB，W1–W26 调度板，手写时间戳停在 03:15，靠每 5 分钟 autosync 滚动），该分支无 PR（kit 唯一 PR 是 `feat/white-spatial-starters` 的 #1）。克隆 main 的开发者 / Agent 看不到看板。
  - **Issue 治理空壳**：五仓过滤 PR 后 issue 数均为 0；`.github/ISSUE_TEMPLATE` 全部 404；labels 仅 GitHub 默认 10 个；五仓 topics 全空；Boulea7 profile README 无 PICO 矩阵导航；账号下 300 仓中 289 个为 12-03 批量 fork 的上游仓，五矩阵仓被淹没。
  - **Release 签名不规范**：同 M3——GazeDrop/Neon Release APK 为 Android Debug 证书 v2 签名，Gradle 显式 release=debug；HoloVoice 发布 unsigned；五仓无 signing secret；Release notes 未披露签名指纹。
  - **逐素材台账不在 main**：`examples/orbit-courier/ASSET_CREDITS.md`、`examples/stereo-viewer/.../model-licenses/*`、`examples/echo-garden/perspective-postcards` 许可文件、Neon `coaster-world/CREDITS.md`、GazeDrop `daemon/internal/notices/LICENSES.txt` 与 web 第三方许可、NetSight `docs/APP_ICON.md` / lucide 许可等均只在各自 PR #1 分支（怀疑论用 contents API 对远端 PR head 逐一 EXISTS 确认）；kit main 全树除根 LICENSE 外无 LICENSE/CREDITS/NOTICE；HoloVoice main 有模型来源 / URL / 体积文档但无各模型许可证条目；本机 pico-asset-library manifest 未发布 / 未被索引。注意 Neon main README 第 285 行声明资产 100% 程序生成原创（对 main 属实），PR 合并后与 CC0 台账矛盾需先修正声明。
  - **五个 PR #1 全部 OPEN 未合并**，核查期间 head 仍在推送（kit `3ba09fdd→564f960`、holovoice `eea776e2→4b3400c1` 等），review 仅机器人；默认分支与 Release 停在 12-03 中午基线，12-03 下午至 12-04 凌晨的全部打磨在 PR 分支 / 本地树。
  - **外部 PR 未收口**：persona#21972 仍 Draft + CONFLICTING + CI skipped + 0 评审；`buffin-ai/buffin#569` 最新 head Lint 曾失败后转 pass、部分 shard pending、0 review；`nwverse/open-lark#4304` 零评审（见 M5）。`scripts/verify-all-repos.sh`（876 行，已在 main，`--dry-run` 识别 8/8 生态仓）把 open-lark/persona/buffin 与五仓并列，一键生态闭环在外部三仓未完成。
  - 卫生小缺口：kit 主工作树根目录有未跟踪编译产物 `spacepro-sshd`（未被 .gitignore 的 `bin/` 覆盖）；holovoice `release-artifacts/` 残留 51MB 三个旧 companion 目录（已 gitignore）；kit 根 `AGENTS.md` 与 `skills/ego-qa`、`skills/pico-ego-qa` 仅本地未跟踪未推送；无入库的 pre-push 核对脚本 / hook（主机 / 账号 / 路径 / status / diff 目前只靠个人规则与人工）；W6 94 组媒体逐帧视觉复核未做。
- **缺口**：看板未落到默认分支且不是覆盖五仓的矩阵看板；Issue / 模板 / labels / topics / Profile 导航缺失；发布签名身份不合规（与 M3 同一决策）；统一素材台账未进公开 main / Release；五 PR 合并闭环未形成「绿了即合」；两个外部 PR 未完成；仓库卫生与推送前门禁 / 视觉复核收尾未做。
- **补做方案**：
  1. 看板矩阵化：把 `docs/BOARD.md` 升级为「五仓 × 公开状态 / main 最新 CI / PR 头 CI / Release 版本与 APK 签名 / 台账 / README 完整性 / Issue 数」矩阵并保留 W 泳道表；在 `claude/takeover-board` 提交并开 PR 合 kit main（或等 Codex PR#1 合并后 rebase，docs 目录基本不重叠可按目录合并）；加一个只读脚本用 `gh api` 每 5–15 分钟刷新表格并提交，满足「实时更新」；main 上至少提供正式看板入口。
  2. Issue 治理（GitHub 写操作需用户授权）：为五仓创建第一批结构化 Issue（把 PR 分支在途功能拆卡：GazeDrop 同意流与恢复、HoloVoice 字幕控件与导出、NetSight 配对电脑面板、Neon 三赛道 / 改名、kit white starters / cast 测试修复，以及 Depthray 复刻、AVP 快赢套件等）；加 `.github/ISSUE_TEMPLATE`（bug/feature/asset-license）与 PR 模板；`gh repo edit --add-topic pico,pico-space-pro,xr,webxr,android,spatial-computing,mcp`；在 Boulea7 profile README 增加「PICO Space Pro Open-Source Matrix」区块链接五仓与 BOARD。
  3. 素材台账补齐：gazedrop / holovoice / netsight 各新增 `docs/ASSET_LEDGER.md`（仓库内路径 / 素材名 / 来源 URL / 作者 / 许可 / 是否改编 / 校验和），把 pico-asset-library manifest 中实际使用条目摘入；HoloVoice 为五个 ONNX / AAR（sherpa-onnx Apache-2.0 及各模型卡许可）补许可列；README 加「素材署名 / Asset attribution」；新增 `scripts/check-asset-ledger.py` 在 CI audit job 校验 assets 目录文件均在台账；合并 PR 前修正 Neon README「100% 程序生成」与 CREDITS 的表述矛盾。
  4. 发布签名规范化：与 M3 共用 keystore 决策与 Gradle / secrets 改造；重新发布 v0.1.1/v0.2.1（或在现有 Release 补签名说明与证书指纹），HoloVoice 停止把 unsigned 作为 release 交付；Release notes 写明签名证书 SHA-256 与校验方法。
  5. 合并闭环：五个 PR #1 在 CI 全绿、Codex 未解决 findings 清零后，由用户确认合并（或走用户授权的 /ship 流程，Claude 不自行合并）；合并后打新 tag 并重建 Release；kit 先确认 `e8c926d` 之后本地未推送提交与 cast 测试修复稳定。
  6. 外部 PR：persona#21972 在 persona-spacepro-integration 工作树 rebase 最新 `nwverse/persona` 解冲突、draft 转 ready、检查 workflow 触发条件恢复 CI、补中英说明与脱敏媒体（与 M5 同一工作流）；buffin#569 等 Codex 推完启动 UX 重构后跟进剩余 shard 与评审，把 8 个 guidance worktree 的整改合入 PR 分支并逐条回复证据。
  7. 卫生收尾：用具体路径删除（不用 `rm -rf`）kit 根 `spacepro-sshd` 与 holovoice 三个旧 companion 目录（删除前确认无引用）；决定根 AGENTS.md 与 ego-qa/pico-ego-qa skills 提交 main 或加入 .gitignore / 改为引用全局技能；新增 `scripts/pre-push-check.sh`（校验 `gh api user` 登录账号 = Boulea7、remote host/path、当前分支、git status/diff、跑 zero-leak audit）并文档化，可选装 core.hooksPath。
  8. 视觉复核兜底：完成 W6 对 94 组截图 / 视频逐组目检（或对公开 Release 视频抽帧 OCR / 人工抽查配对码、IP、二维码、通知栏、内部信息），问题回流；在那之前公开媒体不得含未脱敏内部信息。
- **建议执行者**：Claude（矩阵看板 + PR、Issue 模板 / 台账 / 脚本 / pre-push 门禁 / profile 导航等纯文档与新增文件，独立分支，Haiku 批量建台账）；Codex（五个 PR 代码修复与合并前跟进、kit cast、buffin/persona 代码）；**用户**（GitHub 写授权、PR 最终合并决策、签名策略与密钥、头显装机窗口）。

### M7. 统一 Space Pro UI 设计规范并在所有 XR 应用落地（液态玻璃、无黑边、反光透明边框、真实打光、Blender 素材、affectui、自带 icon）

- **出处编号**：CODEX#1、CODEX#2、CODEX#3、CODEX#5、CODEX#9、CODEX#26、AGY#60、AGY#72、AGY#75（意图图 B5.5、BOARD W11/W12；用户反面清单含「毛玻璃黑边」「AI 味 UI」「自己画已有项目的 icon」）。
- **状态**：`partial`（原始核查无 verdict；本轮补查）。设计竞赛草稿真实存在且质量方向正确，但 canonical 设计系统文档 / token 未入库、未评委收敛、未嫁接到任何应用；Blender 流水线与 affectui 安装使用无证据；icon 重设计停在六方向草稿；无多视角评审与真机对比验收。
- **证据（本轮 04:01–04:05 补查）**：
  - `~/Developer/Personal/pico-design-lab/glass/` 有三套可离线运行的白色液态玻璃套件：`a-visionos/`（153 行 README + tokens.css/glass.css/demo.html + 3 张截图）、`b-paper-white/`（149 行 + 4 张截图）、`c-liquid/`（242 行 + tokens/glass/demo + 3 截图）。`c-liquid` 明确四层玻璃材质：半透白填充 `rgba(255,255,255,0.58~0.72)`；`backdrop-filter: blur(26~34px) saturate(1.85)`；1px 渐变 + `mask-composite: exclude` 挖出的镜面反光描边环（左上高光 → 中段透明 → 右下反光），**全程无黑色边框**；顶部 sheen 柔光 + 多层冷调投影；指针 / 凝视驱动反射光斑 `--gx/--gy`；功能层 `.glass` 与内容层 `.glass-plate`（`rgba(255,255,255,0.34)`）分离保证对比度；单一主色 visionOS 蓝 `#0A84FF`（深色 `#409CFF`）；零依赖零 CDN。
  - `~/Developer/Personal/pico-design-lab/gazedrop-icon/` 有 d1–d6 六个 icon 方向，各含 `RATIONALE.md`（87–130 行）；d1 含 `icon-1024.png`、`icon.svg`、48/64/256 与 check-s48/64/128、明暗 preview、`gen_icon.py`（Python/SVG 导出，非 Blender）。
  - BOARD W11「白色液态玻璃设计系统：4 队竞争 → 评委 → 嫁接 v1」与 W12「GazeDrop 图标：6 位设计师竞争 → 两轮迭代 → 导出」均标 ⏳；计划产物 `docs/design/GLASS_DESIGN_SYSTEM.md` 在 kit-claude 中**不存在**（`docs/design/` 目录不存在）；`pico-design-lab` 不在任何 git 仓内、未入库。
  - 全 `~/Developer/Personal` 与 pico-design-lab 全文件列表无任何 `.blend` 文件；现有 3D / icon 产物为 SVG / PNG / Python 生成，未见本机 Blender 建模 / 渲染源或可重建脚本。
  - 全盘 `mdfind -name affectui` 与 Developer/Downloads 四级目录搜索无 affectui-components 安装痕迹；各项目 `package.json` 无 affectui 依赖（意图图 G8「找 GitHub 优秀案例、好用 skill 和组件库，自己装上直接用」状态「未知」）。
  - 各应用已有零散视觉资产与反馈数据（HoloVoice 字幕对比度修复 1.1→14.3、Neon 动效采样与 reduced-motion、Persona 反馈时序、各仓三层 R1001 图标），但没有统一 token / 组件落地证据；W6 多视角 UI 评审未启动（同 M5）。
- **缺口**：三套玻璃稿未收敛为带 token / 组件 / 交互尺寸 / 动效规范的 canonical 设计系统并入库；规范未在 Persona/Buffin/OpenLark XR/GazeDrop/HoloVoice/NetSight/Neon 实际落地；无 Blender 3D / icon 源文件与打光预设（验收明确不以 AI 生图交差）；已购 affectui-components 未被实际安装使用；GazeDrop icon 未完成专业重设计与全密度 / 商店图导出；无多视角 UI 评审与真机对比截图。
- **补做方案**：
  1. 收敛设计系统（Claude + Haiku 评审，用户审美终选）：用 Haiku 多视角（视觉 / 眼手交互 / 无障碍对比度 / 性能）对 a/b/c 三套稿与六 icon 方向打分，Sonnet 汇总；用户选定主流派后产出 `docs/design/GLASS_DESIGN_SYSTEM.md` + 机器可读 token（CSS 自定义属性、Kotlin Compose `Color/Shapes/Elevation`、TS/React tokens 三份对齐），内容覆盖色彩 / 材质四层参数 / 圆角 / 间距 / 字号阶梯 / 眼手交互最小尺寸与凝视容差 / 动效时长曲线 / reduced-motion 与 reduced-transparency / 深色模式 / 对比度下限；组件清单至少含空间面板、玻璃按钮、工具条、Toast、模态、列表卡、字幕卡、配对卡、进度 / 回执。
  2. 落地嫁接（Codex 在各应用工作树单一写入，Claude 出补丁 / 评审）：先在 GazeDrop 与 HoloVoice 主窗口做试点（它们有 Spatial Compose 与 Web 双栈），再推 NetSight / Neon / Persona / Buffin / OpenLark XR；每应用产出改造前后对比截图（同场景同光照）与真机目检记录；硬规则：玻璃材质无黑色描边、边框为反光透明材质、场景有真实灯光与投影、拒绝霓虹渐变堆叠与无意义按钮、功能不弱于 Web / 桌面端。
  3. Blender 流水线：在 `pico-design-lab/blender/` 建立本机 Blender 工程与可重建脚本（`.blend` 源文件 + 渲染脚本 + 打光预设：HDRI / 区域光 / 玻璃与金属材质 / 色彩管理），3D icon 与商店 3D 素材由 Blender 建模渲染导出 1024² 与各密度 PNG / 2560×1440 图；源文件或脚本入库（公开仓只放可公开素材与脚本），保留渲染命令与版本；禁止以 AI 生图替代。
  4. 组件库与优秀案例：核实用户已购 affectui-components 的获取方式 / 许可 / 包名（需用户提供或从其购买记录 / 1Password? 不，购买记录在用户处），实际安装到至少一个项目并使用其组件（而非只收藏）；用 Haiku 评估 GitHub 优秀 XR / liquid-glass skill 与组件库，经许可审查后安装；各项目直接复用仓库自带原生 icon（含 OpenLark icon），不重复自画已有 icon。
  5. GazeDrop icon 冲刺：六方向 → 两轮迭代 → 用户选定 → 专业重设计，导出 1024 分层上传图与 mdpi~xxxhdpi 全密度、商店四件套（与 M3 规格对齐），记录设计 rationale 与导出校验。
  6. 评审验收并入 M5 的 W6：四视角 UI/UX 评审 + 头显真机对比截图归档 `docs/media/design-system/` 与 `docs/design/DESIGN_ACCEPTANCE_FIELD_REPORT.md`；BOARD W11/W12 状态随产出更新并把 `docs/design/` 随 PR 入 main。
- **建议执行者**：Claude 泳道（规范文档 / token / 评审 / 补丁建议 / Blender 脚本与渲染流水线，Haiku 扇出评审与素材整理）；Codex（各应用代码嫁接与 icon 资源替换，在其活跃工作树）；**用户**（审美终选、affectui 获取与授权、头显对比验收窗口）。

### M8. PS VR 体系 / Remote Play / PS5 / Switch / Xbox 与原生手柄深度适配（AVP 做不到的外设生态）

- **出处编号**：AGY#50、AGY#60、AGY#27（意图图 E7.1）。
- **状态**：`partial`（原始核查无 verdict；本轮补查）。知识文档与 CLI 审计工具已在 main，但验收要求的用户真机全平台验证、映射入库、PS VR/Remote Play 实测结论与真实游戏操作全部缺失。
- **证据（已核实）**：
  - `docs/CONTROLLERS_AND_TRACKERS.md`（351 行）含 Space Controller 规格、B3110 实机 OpenXR 扩展基线、Interaction Profile 与左右手 Subpath 映射表、Native C++ 触觉片段、Kotlin/Unity/WebSpatial 三栈接入、HyperSense 50–500Hz 调校表与四条红线、追踪器校准 / 腰部佩戴 / 漂移治理、五层输入降级矩阵、第七节「硬件到货首日只读验收清单」。
  - `docs/PLAYSTATION_AND_BEYOND_VISION.md`（96 行）为调研级：Linux 6.12 内核 `CONFIG_HID_PLAYSTATION` / `USB_VIDEO_CLASS` 与 DualSense ID 实测等。
  - **CLI 已沉淀**：`internal/gaming/gaming.go`（含 `gaming_test.go`）注册 `spacepro gaming` 命令组且**已在 `origin/main`**（v0.3.0 `10a7395`）：`gaming audit`（Controller HID/UVC 审计报告）、`gaming controller-check`（DualSense/Switch 诊断，`parseControllerCheck` 解析 audio/input/a11y dump）、`gaming uvc-check`（MS2130 UVC 与 USB 速率分类）、`gaming install`（带 GitHub Release 目录 `Catalog()`、资产解析与 SHA256 校验的游戏 APK 侧载）；`scripts/install-gaming-apks.sh` 配套；`cmd/spacepro/main_test.go` 命令树测试含 `gaming audit/install/controller-check/uvc-check`。
  - 设备只读现状（04:01）：指定头显三条 transport 在线、Asleep；`getevent` 列出 8 个输入设备，含两只 `pico-virtual-input-1-*`（Space 手柄虚拟输入）、`qcom-hv-haptics`、angle_sensor 等，**未见外部蓝牙 / USB 主机手柄**（DualSense / Switch Pro / Joy-Con / Xbox）。
  - 意图图 E7.1 自标「部分：有两份文档」；本主题无任何 field report / 矩阵 / 录屏产物（docs 下无 CONTROLLER_COMPAT 类文件）。
- **缺口（对照验收）**：
  1. 用户实际拥有的 2 台 PS5、2 台 Switch、1 台 Xbox 从未完成真实验证；四类手柄经蓝牙或有线被头显 / 伴随 Mac 识别的记录缺失。
  2. 按键、摇杆、扳机、震动映射可用的实测数据与录屏缺失；映射脚本 / 配置未入库。
  3. PS VR 体系与 PS Remote Play 没有「可运行路径或经实测的不可行结论（含画质 / 延迟）」闭环；96 行调研不能替代实测。
  4. 每个平台「可用 / 部分可用 / 不可用 + 替代方案」的诚实结论（固件、系统版本、限制）未产出。
  5. 至少在一个游戏或工具中用原生手柄完成真实操作的记录缺失。
  6. `spacepro gaming` 诊断能力从未对真实主机手柄跑出归档报告；文档与 SKILL 未把矩阵流程主线化。
- **补做方案**：
  1. 建 `docs/CONTROLLER_COMPAT_MATRIX.md` 与 `scripts/controller-matrix-check.sh`：逐平台逐手柄记录（平台 / 机型 / 手柄型号与固件 / 连接方式（头显蓝牙、头显 USB、伴随 Mac 蓝牙 / USB）/ `getevent` 节点与 name / `spacepro gaming controller-check --json` 输出 / 按键映射 / 摇杆中心与范围 / 扳机模拟量 / 震动 / 延迟主观与测量 / 结论 / 证据路径 / 日期 / 操作者）；用 Haiku 先把各手柄在 Android 16 / PICO OS 6 的已知 HID 行为、蓝牙配对坑、固件版本要求整理成预填行，实测由获授权会话在用户硬件窗口执行。
  2. 映射入库：产出可复现映射配置（Android InputManager / KeyLayout、游戏内键位、必要时 Keymap JSON 或脚本），覆盖 DualSense（含触控板 / 陀螺仪在 Android 的可用性）、Switch Pro、Joy-Con 分体（配对与左右合并）、Xbox 手柄（蓝牙协议 / 固件）；每个映射带验证用例（逐键事件日志）。
  3. PS VR / Remote Play 路径实测：在 Mac / Windows / 手机上跑 PS Remote Play 连两台 PS5 之一，记录分辨率 / 帧率 / 延迟 / 码率；再与 Space Pro 的 PICO Connect 三屏 / 串流 / 浏览器组合，验证「戴头显看 Remote Play 画面 + 原生手柄操作」的端到端路径（手柄可连伴随 Mac 或头显）；PS VR 体系（PS VR/PS VR2 与 PS5）的接入边界给出经实测或文献 + 设备核验的结论；画质 / 延迟用 `spacepro` 既有显示 / 采集工具与秒表 / 录屏量化。
  4. 每平台至少一个真实游戏 / 工具操作闭环并录屏（与 M5 媒体窗口、M9 硬件窗口合并为一次「外设验收专场」）：例如 PS5 Remote Play 中一个可手柄操作的游戏、Switch 手柄在头显 Android 游戏 / 模拟器、Xbox 手柄同理；录屏可见手柄输入与画面响应。
  5. 沉淀：矩阵结论回写 `CONTROLLERS_AND_TRACKERS.md` 与 `PLAYSTATION_AND_BEYOND_VISION.md`，两个 spacepro SKILL 增加「主机手柄生态验收」章节；给 `spacepro gaming` 增加 `matrix` 子命令（汇总 controller-check 报告生成矩阵行 / JSON）；所有产物过 zero-leak，设备序列号 / 主机名脱敏。
  6. 诚实结论模板：对不可行项（如某手柄蓝牙 HID 被 PICO 系统限制、Remote Play 无官方 Android XR 客户端）给出替代方案（Mac 伴随 + 空间窗、MS2130 UVC 采集、Steam Link / 第三方串流等），不夸大。
- **建议执行者**：Claude（矩阵模板 / 检查脚本 / 报告归档 / 文档与 SKILL 主线化 / 协议资料 Haiku 预研）；**用户**（提供并通电 2×PS5、2×Switch、1×Xbox 与全部手柄、现场配对与操作、授权录屏窗口）；Codex（若需扩展 `internal/gaming` 映射 / matrix 命令，在主树分支实现并补测试）。

### M9. 官方 PICO 手柄与腰带 / 追踪器到货真机调试与可复用 harness 沉淀

- **出处编号**：AGY#63（意图图 E7.2；提示词预期到货次日即 2026-12-04）。
- **状态**：`not_done`（真机验收部分）/ `partial`（harness 与文档已交付）。验收台已完整构建并装到头显、设备已见两只空间手柄虚拟输入，但到货后的真机调试、验证记录与同步归档尚未发生；硬件是否已物理到货无法只读确证。
- **证据（已核实）**：
  - `examples/controller-tracker-harness/`（包名 `dev.spacepro.trackerharness`）是自包含可构建 Kotlin Spatial Compose 首日验收应用：BOM 6.3.4、minSdk 32 / compileSdk 35、arm64-v8a、16KB 对齐、默认简中 + 中英切换 + Full Space；模块含 `ControllersPanel`（`ControllerTrackingProvider` 6DoF 位姿 / 四元数 / 欧拉、`ControllerActionListener` 按键快照、Trigger 0.45/0.75 滞回、Grip、摇杆靶面、X/Y A/B 触摸按压、电量、五层输入降级指示）、`HapticsPanel`（`rememberSpatialHapticFeedback` + `HandControllerHapticType.custom`、零悬停震动红线 `ZeroHoverBuzzHapticConfiguration`、75/170/300/450Hz 快捷脉冲、50–500Hz 扫频、阻尼正弦波形、急停）、`BodyTrackersPanel`（24 关节 + 腰 #0 / 左脚踝 #7 / 右脚踝 #8 三点、2D/3D 骨骼可视化、地磁干扰与 >28° 跳变漂移预警、5 秒校准与 `StartMotionTrackerCalibApp`）、`BackGuardPanel`（`enableOnBackInvokedCallback` + Left-Y/Right-B/System Back 计数与弹窗验证）、诚实硬件模式 + 显式 Dry-Run 预览（不伪造硬件数据）。
  - 头显包列表含 `dev.spacepro.trackerharness`（审计 dumpsys 实证已安装）；04:01 `getevent` 见两只 `pico-virtual-input-1-5574/5566` 与 `qcom-hv-haptics`，说明手柄输入栈在线（头显 Asleep）。
  - `docs/CONTROLLERS_AND_TRACKERS.md` 第七节是 Day-1 Runbook；BOARD / INTENT_MAP E7.2 自标「部分：有 examples/controller-tracker-harness」。
  - 无任何 Day-1 实测报告 / 截图录屏 / 固件版本记录；harness 覆盖全部输入事件的真机构建运行报告缺失；追踪丢失安全降级说明尚未写入各应用。
- **缺口**：手柄射线指向、按键、摇杆、震动、6DoF 追踪无明显漂移丢失的实测；腰带与追踪器佩戴 / 定位 / 配对验证记录；harness 真机全事件覆盖报告；固件 / 系统版本、配对步骤、已知问题、截图录屏同步 kit 与 BOARD；追踪丢失时的安全降级说明与落地。
- **补做方案**：
  1. 到货当天（用户在场，建议与 M8 合并为一次硬件专场）按 Runbook：先记录头显 OS / 固件版本、手柄与追踪器固件 / 电量、配对流程；用已装 harness（先核 APK SHA 与源码 HEAD 一致，必要时 `install -r` 最新构建）逐面板执行全部事件并同步录屏 + `adb logcat`（过滤 harness / Controller / BodyTracking / Haptic）与应用内事件 NDJSON。
  2. 手柄验收：射线指向精度与稳定（静止 / 快速挥动）、全部按键与触摸、摇杆中心 / 范围 / 漂移、Trigger/Grip 模拟量滞回、四组频段震动主观与波形、电量上报；记录任何丢帧 / 断连 / 漂移。
  3. 腰带 + 双踝追踪器：三点配对与佩戴（腰部正反策略、脚踝左右）、5 秒校准、24 关节与三点位姿、静止 5/10 分钟漂移采样、地磁 / 遮挡预警触发条件、与头显 6DoF 的偏航一致性；验证校准入口与失败路径。
  4. 产出 `docs/CONTROLLER_TRACKER_FIELD_REPORT.md` + `docs/media/controller-tracker-day1/`（带时间截图 / 录屏 / 命令输出 / metrics.json，序列号脱敏，过 zero-leak）；把固件 / 系统版本、配对步骤、已知问题回写 `CONTROLLERS_AND_TRACKERS.md` 与 BOARD；失败项转 GitHub issue 与修复提交。
  5. 安全降级：把「追踪丢失 / 手柄断连 → 五层降级（Tier3 手柄 → Tier2 裸手 → Tier1 眼手捏合）+ 有界震动提示 + 安全暂停 / 回退」写成 harness 可演示逻辑与各 XR 应用输入规范条目；harness 若需代码修复由 Codex 在 examples 所属 PR 分支处理（注意 controller-tracker-harness 等打磨示例目前在 PR #1 / Claude 分支与 main 的差异，合并收口见 M6）。
- **建议执行者**：**用户**（硬件拆箱 / 佩戴 / 配对 / 现场操作）；Claude（执行构建 / 安装 / 采集脚本、logcat 与指标汇总、field report 与媒体归档，Haiku 整理事件）；Codex（harness 缺陷修复与 PR 收口）。

---

## 2. 做了但不够好（done_weak）

### W1. 可插拔 MR 实时字幕平台 HoloVoice（GPT Live / 豆包 Realtime / 本地模型）

- **出处编号**：AGY#62、AGY#71（AGY#71 批评「还是太拉了」「演示模式没有存在必要」，要求生产级）。
- **状态**：`done_weak`。工程建成度高、离线链路经核查者实测可用、CI / review / 证据包扎实，但验收要求的「真机多人空间定位闭环 + 至少一条真实云端链路实测 + 量化数据 / 连续录屏 + 第三方 SDK 形态」未闭环；PR #1 未合并。
- **已核实为真的底座**：
  - 独立公开仓 `Boulea7/holovoice-xr`（MIT，12 提交，Release v0.1.0/v0.2.0 含 debug/release APK、三平台 daemon、showcase、SHA256）；PR #1（`feat/headset-caption-controls`，head `eea776e`）7 次 CI 全 success，多轮机器人 review findings 逐轮减少并有对应修复提交。
  - 真实实现而非演示壳：Go engine 含 OpenAI Realtime/GA-beta（806 行，gpt-4o-transcribe / gpt-live-transcribe / gpt-realtime、24k 重采样、session.update）、豆包 SAUC v3 二进制编解码（796 行）、Deepgram、本地 sherpa-onnx worker（Python 1045 行 + CAM++ 声纹 534 行）、翻译 / 分离 / hub / api / sqlite / mdns / auth；Android 30+ Kotlin 文件含 Camera2 人脸 landmark + jawOpen 能量、颅骨锚定空间字幕（y-0.32m、One-Euro 3D、2cm 死区、曝光位姿插值、lip-VAD）、说话人聚类 / 声纹库 / 子句翻译 / 前台麦克风服务；web React19 + WebSpatial；providers_test 用 httptest + websocket 对三家云协议做真实编解码测试。
  - 核查者实测：Mac 上 daemon 以 `--provider local --listen :9488` 运行（v0.2.0，local worker connected、sherpa-onnx embedding_dim=192、vad=ten-vad）；QA 音频 POST 本地转写 288ms 返回文本 + confidence 0.84 + speaker_id + 192 维 embedding（同时暴露「字幕」误识为「字母」、lang 误判 yue 的准确率问题）；`spacepro captions status/speakers --json` 实时调用成功；头显已装 debug 包且五个离线模型约 417MB 齐全；头显 loopback 上 llama-server（HY-MT1.5-1.8B Q4）实测中译英可用（约 4.0 tok/s）。
  - QA 留存扎实：原生导出冻结包 42 项单测 / 73 文件 spatial-lint 零错误 / 模拟器 7 场景 SRT/VTT/MD 回读哈希；对比度修复前后 1.1→14.3；手机伴侣 390×844 全流程回执（诚实标注真人可懂度 / 真机 HTTPS 未测）；Codex 03:25 自扫把「#1747 多人真声源 / 远场 / 说话位置追踪」与「S60 真人可懂度」列为唯一未签收项。
  - 边界合规：飞书发布会文档只在私有非 git 目录，未进公开仓。
- **关键缺口**：
  1. 核心验收场景未做真人真机闭环：MR 透视中 2–3 真实说话人（中英、1.5m/3m、正侧 / 噪声）下字幕是否实时绑定到对应说话人下方、DER / 首字延迟 / 翻译延迟 / 卡片稳定性无留存实测；Camera2 人脸 landmark 在 PICO 透视 HAL 是否稳定出点、jawOpen↔VAD 锁人（ρ≥0.55）是否生效未验证。
  2. 头显装机版本（00:35 `f626ecb6`）落后 HEAD `eea776e` 约 6 提交；当前应用无声纹注册 / 真实字幕会话留存；导出选择器冻结包只在隔离模拟器验收。
  3. 云端链路只有代码 + mock WS 单测；运行进程无三家云环境变量，仓库无 .env，无真实云往返回执（密钥需用户授权注入，且公司凭据须走企业边界）。
  4. 延迟 / WER / DER / 资源占用量化数据未入库（基准文档数字是工程区间，SM8850P 基准表标「待真机实测」）；单次 288ms 与误识未复现入库。
  5. 真机连续录屏不足：头显录屏仅 12-02 两段早期片；Release showcase 1.64MB 以 idle / 设置为主；`<3 分钟` 双人真实演示 shotlist 仍是脚本，无 ≥10 分钟连续使用录屏。
  6. SDK 形态差距：CLI + HTTP/WS/SSE/NDJSON API 与协议文档达标且实测可用，但 engine 核心包多为 internal 不可外部 import、web client 未发 npm 包、kit MCP 未注册 captions 工具（与 release notes 宣称的 61 MCP 工具不衔接）、缺第三方最小 SDK / 多语言示例。
  7. 「算力可选手机」字面覆盖弱：手机伴侣只做浏览器麦克风采集 + 镜像，ASR/翻译仍在 Mac/头显/云；无手机本地 ASR；真机 HTTPS / 麦克风授权 / 真人收音未测。
  8. PR #1 未合并、review 闭环未完成；合并后 main 与 Release 资产 / 头显 SHA 一致性未建立；12-19 交件仍带「留待实测」缺口。
- **补做要点**：①用户释放头显后装 `eea776e` 冻结包（先核 SHA），按 6 场景（单人中 / 英、两人中文 1.5m、中英混说 3m、三人圆桌 + 侧面、背景噪声）做佩戴验收，录屏 + logcat + 应用 NDJSON，判据含 anchor 偏差角度、标签正确率 / DER、P50/P95 首字延迟、翻译延迟、One-Euro 无弹跳、飞行模式 Tier1 出字，产出 `docs/EVIDENCE/field-20261204/` 与失败修复；②新增 `scripts/cloud-smoke.sh`（密钥只从环境变量读、输出脱敏），对 OpenAI（gpt-4o-transcribe / gpt-live-transcribe）、豆包 SAUC v3、Deepgram nova-3 至少一条留真实回执 JSON；③写 `engine/local_asr/benchmark.py` 跑 RTF / 端到端延迟 / CAM++ DER / WER（重点复核「字幕/字母」热词），adb 每 5s 采样 meminfo/top/thermalservice 10 分钟，填实 `docs/SM8850P_OFFLINE_BENCHMARKS.md` 待实测表；④PR 处理未决 findings 后合并、打 v0.3.0 重建 Release、头显装同 SHA；在 `pico-space-pro-kit/internal/mcp/server.go` 注册 `captions.status/run/stream/speakers/enroll`；新增 `sdk/`（可 import Go 包或 TS 客户端）+ `examples/`（Python/JS/WebXR 调 /ws/captions 与 SSE）+ README「第三方 XR 应用接入」；⑤真机手机经 HTTPS/Tailscale 打开 `/companion` 完成授权与真人收音并留回执，替换 `physicalPhoneHTTPSAndPermissionMeasured=false`；⑥≥10 分钟连续录屏与指标归档，更新参赛草稿 HoloVoice 行并在 12-19 前交件。
- **建议执行者**：Claude 立即接手不依赖头显的指标 harness、cloud-smoke 脚本（mock 自检）、SDK 形态、证据目录归档与 PR review 复核（Haiku 跑批量基准 / 文档）；Codex 继续 holovoice-xr 业务代码、PR 合并与发版、参数调优（单一写入者，Claude 不并改业务代码）；**用户**预约 30–45 分钟佩戴验收、一台真机手机、至少一条云凭据（个人 key 或核准企业豆包凭据，不进个人仓库 / 对话）、批准装新包窗口。

### W2. 社区点子挖掘、筛选与实践流水线（灵感库 → 总账 → 原型）

- **出处编号**：AGY#34、AGY#61、AGY#71、AGY#78、CODEX#26、CLAUDE#1/2/3（意图图 F11/G2/G9）。
- **状态**：`done_weak`。库与原型两层真实、流水线此刻仍在产出且合规边界严谨，但缺逐 idea 可追溯总账、缺制度化定时遍历与增量去重、最新 corpus 只在未合并分支、高价值类别的最后一轮真机验收待窗口。
- **已核实为真的底座**：
  - main 上 `docs/TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`（573 行 / 83KB，随 v0.3.0 Release）含五指标漏斗、六大非对称护城河、Top15 总榜（映射 netsight/holovoice/gazedrop/neon 仓库）、深度蓝图、mermaid、72h 流水线与来源索引（Reddit 九版、HN、SideQuest、itch、GitHub、Hackaday、B 站具体 BV、V2EX/知乎/X）。
  - Claude 泳道 `docs/research/claude-sweep/` 已有 20 篇逐篇核查（yt 48 URL、bili 91 URL/91 BV、geekerwan 时间轴取证、avp-wishlist 65 URL 含 PullPush/HN Algolia 取证并如实记录 403 / 额度耗尽、avp-design-porting、avp-dev-pitfalls、avp-store-patterns、cn-social 64、github-xr-repos 142、pico-official-dev 156、pico-store-clones、quest-homebrew、monetization、pico-contests、pico-dev-account、vr-game-inspo、free-3d-assets 144、agent-xr、captions-offline、streaming-display 等），加 `claude-brainstorm/iot-hack.md`（70KB Top10）、mr-games、cross-device、`docs/official/LAUNCH_PUBLIC_FACTS.md`（43KB 逐条 URL 核对）、`docs/community/EARLY_USER_THEMES.md`（43KB 去身份公开经验、28 URL、内容边界声明）；可抽取编号点子约 119 条。
  - 多 Agent 落库机制在跑：`/tmp/claude-takeover/autosync2.sh` 存活（PID 5892），每 5 分钟脱敏 → zero-leak → commit → push `claude/takeover-board`；BOARD W1–W26 与本 W15–W20 核查 workflow（`wf_70de3097` 下 40+ agent 转录）即大规模 Haiku 扇出实例。
  - 旗舰映射真实：TOP15 → 四仓 + 各 OPEN PR + 头显装机；运行中的 NetSight bridge（:9477）实测 health devices_count 9→10、live_ready 2→4；自动解锁脚本 dry-run 对真机判定正确；HoloVoice / GazeDrop / spatial-measure / trackerharness 均已装机。
  - 专门清单 `avp-wishlist.md`（八类 AVP 做不到 / 痛 → PICO 机会，含 Apple 主相机 enterprise entitlement、Shortcuts 不可用动作等官方边界证据）与 `docs/VISIONOS_MIGRATION_AND_PITFALLS.md`（27KB）达标。
  - OpenLark 回扫严格只读且有技术门禁（私有笔记非 git；zero-leak 查序列号 / IP / 密钥；应用仓黑名单含飞书域名；人工正则扫内部人名 / 域名 / token 零命中）。
- **关键缺口**：
  1. 无统一 IDEA_LEDGER：约 119 条 sweep + TOP15 + IDEAS + avp-wishlist 9 条未去重合并为带「链接 / 日期 / 摘要 / 可行性 / 优先级 / 决策状态 / 落点 / 淘汰理由 / 复核日期」的总账；决策散在报告段落、BOARD（工作流级）与私有 INTENT_MAP（提示词级）；kit Issues=0、无 Project。
  2. 「持续遍历」未制度化：无 crontab / LaunchAgent / 增量 seen 去重 / 周期复扫；工作流结束后库不会自动更新，基线停在发布周。
  3. 最新 corpus（20 sweep + 3 brainstorm + BOARD + community/official）只在 `claude/takeover-board`（领先 main 32+ 提交），无 PR、未合并；分支 README 未索引 research corpus；BOARD 计数 stale；与 Codex PR#1 存在 docs 双线待收口。
  4. 四个高价值类别最后一公里待真机：佩戴联动部署验收（M1）、HoloVoice 多人空间（W1）、NetSight 真实家居设备闭环（health configured_count=0，未配对 HA/miIO/ONVIF）、GazeDrop 注视锚点校准、spatial-measure 卷尺对照。
  5. OpenLark 回扫是一次性切片（窗口至 12-04 02:40），W22 热门群深读 / COMMUNITY_PULSE 未做；zero-leak 门禁不查内部人名 / 飞书文档 token / 群 ID / code.byted.org 等身份内容（本次靠人工正则兜底）。
  6. 高价值商业 / 比赛出口未与灵感库挂钩（Depthray 复刻 D1 仅有调研语料、无仓无 issue；灵感 → 参赛选题 → 提交无 owner / 日期）。
  7. 文档卫生：`IDEAS.md` 第 21 行复选框仍 `[ ]` 与已实现脚本脱节；MAC_WATCH 文档内嵌脚本与仓库正式脚本双份互不引用；autosync 提交署名固定为 Claude Opus 5.5 而实际由 haiku/sonnet 子代理产出，归因与实际模型不符。
- **补做要点**：①新增 `docs/IDEAS_LEDGER.md` + `docs/research/idea-ledger.csv` + `scripts/ideas-ledger.py`（校验 / 统计），用 Haiku 子代理把约 119 条 + TOP15 + brainstorm Top10 + avp-wishlist 9 条去重抽取，Sonnet 做可行性 / 冲突复核；每条 adopted 必须有落点（仓 + PR/commit 或 examples 或 BOARD W# 或 issue），每条 rejected 必须有理由（如 iPhone 远程解锁 = Secure Enclave 禁止 → 转 Mirroring + Watch）；②Claude 泳道把 takeover-board 整理开 PR 与 Codex PR#1 对账 rebase（docs 目录基本不重叠），README 增加 Community Idea Library 索引，更新 BOARD 计数并把 W15–W20 结论落 `docs/handoff/`；③新增 `tools/idea-pipeline/` 或 `scripts/community-ideas-sweep.sh` + `sources.yaml`（YouTube / B 站博主 / Reddit PullPush 归档 / HN Algolia / GitHub Search / PICO Store 与 bbs / AVP 社区），维护 `seen.json` 增量，产出追加 LEDGER 并跑 zero-leak + 内部身份词表；提供 `make ideas-sweep` 与可选用户级 LaunchAgent（每周节奏，haiku 切片 + sonnet 核查，走 PR 不直推）；④四类原型真机验收排期（并入 M1/W1/M8/M9 窗口）并回填 LEDGER；⑤在 kit 建 GitHub Issues / Projects 为 adopted idea 建卡（含 Depthray 复刻、商店割韭菜软件复刻批次、AVP 快赢套件、SpaceDeck 侧载工作台），把 12-19 参赛组合立为 P0；⑥OpenLark 每 2–3 天只读复扫（严格不调 write/reply），原始数据只留私有非 git 目录，可公开经验经分级改写进 `docs/community/COMMUNITY_PULSE.md`；给 zero-leak 增加内部身份规则（同事姓名表、feishu/larkoffice 文档 token 与长群 ID、code.byted.org）；⑦修正 IDEAS.md 复选框与脚本交叉引用、autosync 署名按实际模型或改为中性 `Claude Lane`。
- **建议执行者**：Claude 泳道主导总账 / 流水线脚本 / PR 收口 / 门禁增强（Haiku 批量抽取）；Codex 继续其在各应用与主树的原型迭代；**用户**决定定时任务是否注册 LaunchAgent、授权合并分支 / 建 issue、给真机窗口与参赛决策；OpenLark 复扫保持只读无需用户操作。

### W3. 本主题生态能力全部沉淀为 kit 文档、CLI 命令与 Agent skill（无技术背景用户照做可跑通）

- **出处编号**：AGY#60、AGY#61、AGY#73、CODEX#21、AGY#79。
- **状态**：`done_weak`。沉淀面广、质量高（多个主题已有 docs + CLI + skills 三件套且经实测），但主题覆盖不均、文档与 CLI 不同步、最新 corpus 与 BOARD 未入 main、部分主题只有参考文档没有命令 / skill 主线。
- **已核实为真的底座**：
  - 文档矩阵覆盖：解锁（MAC_WATCH_1PASSWORD_UNLOCK）、手柄 / 追踪器（CONTROLLERS_AND_TRACKERS）、主机生态（PLAYSTATION_AND_BEYOND_VISION）、显示三屏 field report、串流 / 网络（WIRELESS_AND_NETWORKING）、硬件坑（PITFALLS_AND_HARDWARE_BUGS，含拓展坞公测入口与个人专属链接勿公开提示）、比赛（CONTESTS_AND_AWARDS）、分发（DISTRIBUTION_AND_STORE）、账号 / 变现 / 素材调研（claude-sweep 三篇，在分支）、灵感库（TOP_COMMUNITY_IDEAS、IDEAS）、设计迁移（VISIONOS_MIGRATION）、离线 AI（OFFLINE_AI_AND_AIRGAP_WORKFLOWS、SM8850P_OFFLINE_BENCHMARKS）、Agent 上手（AGENT_ONBOARDING_PLAYBOOK、BUILTIN_TOOLS_AND_ARCHITECTURE、COMMUNITY_PLAYBOOK_AND_ECOSYSTEM、ECOSYSTEM_AND_REVIEWS、TOOLCHAIN_AND_WORKFLOWS）。
  - CLI 覆盖：`spacepro mac`（watch-check/keepawake）、`captions`（status/run/speakers/enroll/stream）、`gaming`（audit/controller-check/uvc-check/install，已在 main）、`xr`（soak-test/capture-video/capture-shot/inspect）、`system preflight`、`cast`、无线 ssh 等；`cmd/spacepro/main_test.go` 命令树测试锁定。
  - Skills：kit 两个 spacepro skill（契约 + 238 行零到英雄安全 playbook）+ 五个应用仓各自 skill；`skills/spacepro-zero-to-hero/SKILL.md` 已收录解锁命令。
  - 公开入口知识入库（F7 已做）：PICO 互联下载页、页面底部拓展坞公测入口与「绑定个人账号的专属飞书问卷链接切勿公开转发」、京东磁吸镜片公开价格信息，已在 ECOSYSTEM_AND_REVIEWS / AGENT_ONBOARDING_PLAYBOOK / PITFALLS_AND_HARDWARE_BUGS 三处。
  - `scripts/verify-all-repos.sh` 可复现核对 8 个生态仓；zero-leak / spatial-lint / CI 门禁成体系。
- **关键缺口**：
  1. 解锁主题文档仍以手工脚本 / plist 为主线，未引用已交付 CLI（M1 缺口 E），两个 skill 把它列为 Optional；缺 Agent 1Password 取密约定与 MCP 工具。
  2. 手柄 / 主机主题有 351+96 行参考文档与 `gaming` CLI，但两个 kit SKILL 没有「主机手柄生态验收 / Day-1 调试」标准章节，缺矩阵命令与 field report 模板（M8/M9）。
  3. 问卷 / 拓展坞主题只有坑文档中的一段入口说明，没有「问卷状态只在私有台账、公开入口如何入库」的操作约定（G1 已满足需求本身，但沉淀为可复用 playbook 条目不足）。
  4. 设计规范主题尚无 `docs/design/` 与 skill 章节（M7）；字幕主题的 captions CLI 未注册进 kit MCP server，与 release 宣称的 61 工具不衔接（W1）。
  5. 20 篇 sweep 调研、BOARD、handoff GAPS 只在 `claude/takeover-board` 分支，main 的新 Agent 看不到；kit 根 AGENTS.md 与 ego-qa skills 未入库。
  6. 「查资料没找到、靠实测得到的知识优先入库」机制靠各任务自觉，没有统一的 field-report 模板 / 索引与「信息随固件变化标注复核日期」的维护约定。
- **补做要点**：以 M1/M7/M8/M9/W1 的 redo 为输入做一次「沉淀对账」：建 `docs/PLAYBOOK_INDEX.md`（或更新 AGENT_ONBOARDING_PLAYBOOK）把每个主题映射到 docs 章节 + CLI 命令 + skill 小节 + 验收记录路径 + 最近复核日期；把解锁 / 手柄 / 腰带 / 字幕 / 比赛 / 上架 / 问卷入口 / 设计规范全部写成新 Agent 可照做的步骤（含无技术背景用户路径与安全边界）；在 `skills/spacepro/SKILL.md` 与 zero-to-hero 中补齐这些标准章节并让命令名与 `--help` 一致；MCP 注册 captions 与（可选）gaming/mac 只读工具；把 takeover-board 的 docs/research、BOARD、handoff 经 PR 合 main（与 M6/W2 同一 PR 协调）；统一 `docs/FIELD_REPORT_TEMPLATE.md` 与证据目录规范；给文档加「固件 / 系统版本 + 复核日期」表头。
- **建议执行者**：Claude 主导对账与文档 / skill 主线化（独立分支 PR，Haiku 做命令与文档交叉引用核对）；Codex 负责 MCP 注册与 CLI 代码侧（主树单一写入）；用户无需额外操作，验收时按文档走一遍即可检验「无技术背景可配置」。

### W4. 大规模 Haiku 并行与全提示词回扫机制（不丢子项、容量可控、失败可续、产物清理）

- **出处编号**：CLAUDE#1、CLAUDE#2、CLAUDE#3、AGY#63、AGY#77、CODEX#32。
- **状态**：`done_weak`。机制在本冲刺被大规模实际使用且有看板 / 自动落库 / 全量提示词回扫支撑，但容量预检、失败重试 / journal 续跑、清理策略执行证据与定期对照 GAPS 的制度化尚未闭环。
- **已核实为真的底座**：
  - 全提示词回扫产物 `/tmp/claude-takeover/all_prompts.txt`（AGY#1–82 / CODEX#1–33 / CLAUDE#1–4）与 `pico-private-notes/INTENT_MAP.md`（A–J 意图表，每条带出处 ID、次数、状态线索）；本 W15–W20 六主题核查 workflow（`wf_70de3097-858`）目录下 40+ 个 agent 转录与 meta，多个审计 agent 并行产出带证据 / gaps / redo / owner_hint 的结构化 verdict，并有怀疑论复核（如 M6 的 refute）。
  - BOARD W1–W28 带模型列与产出位置；用户全局记忆明确「大扇出一律 haiku、sonnet 限流、opus 仅关键步骤、失败从 journal.jsonl 续跑」的成本策略。
  - 自动落库 / 脱敏 / 审计 / 提交推送流水线 `autosync2.sh` 在跑；各审计临时下载物（Release 视频 / APK 到 /tmp 验证目录）按任务说明清理（审计证据中记录「临时下载物已用 rm -r 清理」）；仓库 .gitignore 覆盖大产物目录。
  - 本 GAPS 文件本身即是「定期对照需求清单和 GAPS 文档核查无遗漏」的一次执行。
- **关键缺口**：
  1. 未见启动前推理网关 / 并发容量核对与 502 / 连接重置的静默失败监控；DATA 中 avp-wishlist 记录 WebSearch 额度耗尽、Reddit 403，说明外部依赖失败有记录但无统一重试 / 降级。
  2. 本 workflow 未见 journal.jsonl 续跑机制的实际产物（`/tmp/claude-takeover` 无 jsonl journal）；失败节点能否从断点续跑未验证。
  3. 本机内存 / 2T 磁盘监控与临时产物清理策略没有脚本化 / 定时执行证据；`~/Downloads/PICO-XR-QA-2026-12-03|04` 约 5.5G 含未脱敏截图 / 录屏（私有标记已提示），各 worktree（pico-kit-claude-* 四个）与 9 个 buffin guidance worktree 并存，磁盘 / 内存压力下缺采样与回收。
  4. 「定期对照本需求清单和 GAPS 核查无遗漏」目前是一次性冲刺编排，没有 recurring 机制（与 W2 流水线定时化同缺口）。
  5. 并行写入协调靠约定（单一写入者、独立 worktree），但缺少机器可读的 worktree / 分支 / 所有者登记表（MASTER_BACKLOG T01 已计划 `TAKEOVER_STATE_20261204.md` 对账）。
- **补做要点**：①沉淀 `scripts/workflow-fanout.sh`（或 workflow 模板）：启动前检查推理网关健康与并发配额、本机内存 / 磁盘（`df -h`、`vm_stat`），扇出任务带超时 / 重试 / 结果 schema 校验，失败节点写 `journal.jsonl`（任务 id / 输入哈希 / 状态 / 产物路径 / 错误）并支持 `--resume`；②统一临时目录策略：每个扇出任务独立空目录、脚本与不可信数据分离、结束按白名单清理（具体路径删除，禁 `rm -rf`），大 QA 证据包保留在 `~/Downloads` 私有区并登记体积；③建立 worktree / 分支 / 写入者登记表（可并入 `docs/handoff/TAKEOVER_STATE_*.md` 或 BOARD），共享仓库单一写入者；④把「全提示词回扫」做成每轮冲刺入口脚本（从 all_prompts 增量抽取新提示词 → 更新 INTENT_MAP → 对照 GAPS 状态），并可选 LaunchAgent 定期跑只读核查；⑤Haiku 为主、Sonnet 汇总、Opus 仅关键裁决的模型路由写入 workflow 模板与 BOARD；⑥监控 autosync 审计失败日志（`/tmp/claude-takeover/autosync-audit.log`）并在失败时告警 / 人工介入，避免脱敏门禁静默阻断落库。
- **建议执行者**：编排 / Claude 泳道（流程脚本与模板，属本 workflow 自身改进）；各并行 agent 遵守单一写入者与清理规则；用户无需操作，但若注册定时 LaunchAgent 或清理 Downloads 大目录需知情 / 授权。

---

## 3. 确认做好（done_well 且未被推翻）

### G1. DP/PCVR 与拓展坞公测问卷（按要求补全、只填写不提交）与公开入口入库

- **出处编号**：AGY#21、AGY#27、AGY#79（意图图 E4.6、F7）。
- **状态**：`done_well`。验收的核心约束是「问卷按用户补充完整 + 状态保持已完善未提交 + PII 不进公开仓库 + 公开信息脱敏入库」，四条均有证据；本主题六份无 verdict 需求中唯一可判确认做好的条目。
- **证据（本轮补查 + 私有台账交叉印证）**：
  - 私有意图图 `INTENT_MAP.md` E4.6 状态行：「填写 DP/PCVR 公测和拓展坞公测问卷：补充设备清单和使用经验，强调员工身份和没有拓展坞，不提交 —— 部分：已填写，未提交」。
  - 私有 `BACKLOG_PRIVATE_FLAGS_20261204.md` 第 8 行明确：「DP-PCVR 问卷含真实姓名手机地址（Chrome 标签 1446001451，已填未提交，不得代提交）」——与 E4.6 互证，且记录了提交闸门。
  - 公开信息入库已完成（F7 标「已做」）：`docs/PITFALLS_AND_HARDWARE_BUGS.md:282` 写明官方 PICO 互联扩展坞与 `https://www.picoxr.com/cn/software/pico-connect` 下载页、「拉至页面最底部报名拓展坞公测——该入口会生成与个人账号绑定的专属飞书问卷链接，请自行填写，切勿公开转发个人专属链接」；`docs/ECOSYSTEM_AND_REVIEWS.md`、`docs/AGENT_ONBOARDING_PLAYBOOK.md` 同收三个入口（PICO 互联下载页、京东官方磁吸近视镜片公开价格信息、页面底部拓展坞公测入口），且只写公开入口、不写个人专属链接。
  - 本文件撰写前复核上述文档段落仍在；公开仓全量扫描无问卷 token / 个人联系方式（zero-leak 模式虽不含手机号 / 地址规则，但人工与既有审计确认公开文档只有公开 URL）。
- **为什么不是「必须补做」**：需求验收明确要求「状态保持已完善未提交，提交必须等用户明确授权」——「未提交」是目标终态而非缺口；问卷草稿在用户 Chrome 会话中，Agent 不应也无需代开 / 代提交。剩余仅为可选增强：把「问卷状态 / 提交授权」记入私有账号台账（与 M3 的 `STORE_ACCOUNT_LEDGER.md` 合并），以及给 zero-leak 增加手机号 / 地址 / Wi-Fi 规则（见 W2/W4 与私有标记已列缺口）。
- **长期闸门**：任何 Agent 不得打开该问卷点击提交；用户本人决定提交时自行操作或当场明确授权代填代提交；若后续问卷要求补充设备清单（6 台 Mac、1 台 Windows、2 台 PS5、2 台 Switch、1 台 Xbox、Pro 6000 与 RTX 4070 Ti 显卡等），草稿已在浏览器会话 / 私有记录中，PII 继续只留私有位置。
- **建议执行者**：用户本人（唯一可提交者）；Claude 仅在被要求时把公开入口 / 流程更新进文档，不接触问卷 PII。

---

## 4. 无法核实（条内事实，需用户 / 设备 / 凭据闭合）

以下事项在本轮只读核查中**无法由 Agent 独立证实或证伪**，不影响上述归类，但每条都是对应 M/W 条目验收闭环的必要输入：

1. **Apple Watch 自动解锁 Mac 总开关的当前 ON 状态**：`com.apple.sharingd` 有配对列表与 2026-11-30 最近见到记录，但无 `AutoUnlockEnabled` 键；需用户在「系统设置 → 触控 ID 与密码 → Apple Watch」目视确认并完成一次真实锁屏解锁（M1-R3）。
2. **雇主 COI / 外部参赛与领奖合规结论**：全机无书面审批 / 授权；赛事条款与海外 Devpost 资格排除是公开事实，但用户个人适用口径只能由雇主合规 / HR 或官方答复确认（M2/M3/M4 共同闸门）。
3. **拓展坞问卷草稿的当前内容完整性**：两份私有台账互证「已填未提交」并记录 Chrome 标签，但草稿含 PII，本轮未打开用户 Chrome 复核逐字段；需用户本人确认设备清单 / 诉求文案是否仍要增补（G1）。
4. **云端字幕链路真实凭据与往返**：OpenAI / 豆包 / Deepgram key 不在运行环境、仓库或 shell 配置；真实云冒烟需用户注入凭据（个人 key 或核准企业凭据），Agent 不读取 / 不打印密钥（W1）。
5. **官方手柄 / 腰带 / 追踪器是否已物理到货及配对状态**：提示词预期 12-04 到货；04:01 只读 adb 仅见头显两只虚拟手柄输入栈，无法确认实体腰带 / 追踪器拆箱与配对（M9）。
6. **用户头显时间窗与三屏占用何时释放**：04:01 头显 Asleep、三条 transport 在线，前台为浏览器 WebXR / 三屏态；所有安装新 APK、佩戴验收、录屏、soak 需用户约定窗口（M1/M2/M3/M5/M8/M9/W1 共同前置）。
7. **GitHub 写操作与 PR 合并授权范围**：建 Issue / topics、开 PR 评论、合并五个 PR #1 与外部 PR、改仓库描述 / Release 标题、注册账号 / 报名 / 提交，均需用户逐项授权；本清单与既有审计均未执行这些写动作（M2/M3/M4/M5/M6）。
8. **金陀螺 2026-12-06 截止与补报可行性、Neon WebXR 赛道资格、PICO 商店分成 / CN IAP 对个人与游戏开放口径**：来自第三方调研文档的待验证项，需官方页面 / 工单 / 社群答复闭合（M2/M4）。

---

## 5. 建议的立即执行序列（给编排器 / 父会话）

- **今天（12-04）可立即派 Claude Haiku/Sonnet 泳道并行（不碰 Codex 主工作树、不需头显）**：
  1. M1-R1 代码修复 PR（wear-guard PATH/serial/adb 回退 + watch-check 增强 + 单测）。
  2. M2 台账 / 倒排看板文档 PR（`CONTEST_LEDGER.md`、`CONTEST_COUNTDOWN.md`、CONTESTS 状态段）。
  3. M3/M4 合规文案与 canonical 文档（四作品中英隐私政策草稿、`STORE_LEDGER.md`、`MONETIZATION_PLAN.md`、IP 改名映射表、asset ledger 模板）。
  4. M5 四视角评审报告（`docs/handoff/VISUAL_REVIEW.md`、`GAPS_QUALITY_GATE.md`）与 8 PR 双语文案补丁。
  5. M6 矩阵看板 / Issue 模板 / topics 清单 / pre-push 脚本 / ASSET_LEDGER 模板。
  6. M7 设计系统收敛文档 + token + Blender 流水线脚本 + 评审打分。
  7. M8/M9 兼容矩阵模板与检查脚本、Day-1 采集脚本。
  8. W1 指标 harness + cloud-smoke 脚本 + SDK 示例；W2 IDEA_LEDGER 抽取与流水线脚本；W3 沉淀对账索引；W4 fanout/journal 模板。
- **需用户本人今天启动（最长等待项）**：COI 合规确认与参赛 / 上架授权决策；开发者账号注册认证（约 1 工作日）；预约周末（12-05/06/07）飞书真机时段与头显验收窗口；确认问卷保持不提交。
- **头显专场（建议 12-05/06 周末窗口，一次合并）**：M1 佩戴解锁闭环 + M9 手柄腰带 Day-1 + M8 主机手柄矩阵 + W1 多人字幕 + M2 soak/录屏 + M5 PR 媒体 + M3 商店截图，统一采集、统一脱敏归档、统一 field report。
- **分支纪律**：Claude 所有交付在 `pico-space-pro-kit-claude`（`claude/takeover-board` 或新 `claude/*` 分支）走 PR；Codex 继续其主 checkout 与各应用 PR 分支的单一写入；GitHub 写 / 合并 / 外部账户动作等用户授权；本文件由既有 autosync 机制按零泄露门禁入库，不包含任何序列号 / PII / 私网地址 / 凭据。
