# FlClash 同步分析与落地方案（Handoff）

> 文档性质：跨会话交接分析 + 可执行方案设计，供下一泳道实现 `spacepro net flclash` 与用户授权窗口收口 `MASTER_BACKLOG T35`。
> 日期：2026-12-04（CST）。目标设备：PICO Space Pro（PICO OS 6 / Android 16 基线，机型标识 B3110，包名 `com.follow.clash`）。
> 隐私边界：本文为公开仓库内容，**不含**订阅链接、节点地址/名称、密码、Token、私钥、真实设备序列号、局域网/CGNAT IP 或个人目录名；所有设备与地址均用占位符。时间线来自两段接管会话的本机转录与仓库 git 历史，转录不入库，本文只保留脱敏结论。

---

## 1. 结论（TL;DR）

1. **两次会话都没有把 FlClash 同步闭环**。会话一（Antigravity，2026-12-02 夜）完成了 APK 侧载与自包含 YAML 投递，但最后一公里（头显内导入、VPN 授权、规则验证）因必须本人操作、会话被 OBS 排障插队、头显随后重启而停在 `in_progress`；会话二（Codex/Claude 接管，12-03→12-04）补齐了 CLI 投递/探测/签名选择器与 Mac 侧导出校验工具，但端到端真机验收仍挂在 T35，等待用户在场。
2. **卡点不是技术不可行，而是 Android 安全模型规定的三次首次人工触点**：FlClash 免责声明同意、配置导入确认（deeplink 确认框或 SAF 文件选择）、系统 `VpnService` 授权弹窗。后台 Intent、adb 广播、root 之外的手段都不能替代这三次点击（已逐行核查 FlClash v0.9.5 源码与 AOSP 框架）。
3. **点击最少的导入路径**是：Mac 起一个只经 `adb reverse` 环回可达的一次性 HTTP 服务提供 YAML，用 `clash://install-config?url=...` deeplink 拉起 FlClash，头显上只需点一次"是否通过该 URL 创建配置"。文件推送 + SAF 选择（仓库已有脚本）与签名 DocumentsProvider 选择器（在途 `tools/flclash-picker`）是隐私更强的备选。
4. **推荐编排**：`spacepro net flclash sync`（导出/净化 → `mihomo -t` 校验 → 备份 → 环回一次性服务 + deeplink → 等待人工触点 → 规则矩阵验证）、`status`（只读巡检 + probe）、`rollback`（备份重投/停 VPN/清 always-on/卸载）。现有在途实现 `spacepro wireless flclash status|stage|probe` 是本设计的下半段，应收敛复用而非另起炉灶。
5. **全局网络红线**：本方案不改 Mac 路由/TUN/DNS/系统代理，不退出或重启 Mac 上正在运行的 FlClash（它承载日常代理与接管会话自身的出站），不在活跃远程通道上停代理或改路由；头显侧遵守 Android 单 `VpnService` 互斥（FlClash TUN 与官方 Tailscale App 不能并存，`spacepro-sshd:2222` 与 tailcat 不受影响）。

---

## 2. 两段会话的尝试与失败原因时间线

### 2.1 会话一：Antigravity 接管（2026-12-02 23:38 → 12-03 凌晨）

| 时间（CST） | 动作 | 结果 | 卡点 / 原因 |
|---|---|---|---|
| 12-02 23:38 | 用户提出"给 Space Pro 搞安卓版 FlClash，把电脑的分流规则和节点同步过去" | 任务建立 | 目标设备 ADB 在线（序列号在转录中，本文脱敏为 `<SERIAL>`） |
| 23:38–23:42 | 只读盘点 Mac 现状：桌面版 FlClash 正在运行，数据目录 `~/Library/Application Support/com.follow.clash/` 内含完整 mihomo `config.yaml`（TUN 启用、stack=mips、auto-route、dns-hijack）、`homestudio/` 规则片段与节点工作区、profiles/provider 缓存 | 确认 Mac 侧规则与节点齐全 | 全程只列文件名/键名，不打印节点凭据与订阅链接 |
| 23:40 前后 | 先用 `gh release view --repo chen08209/FlClash` 查上游官方 ARM64 包；实际下载的是 `concord-net/FlClash` v0.9.5 资产 `FlClash-0.9.5-android-arm64.apk`（约 58 MB，存于 `~/Downloads/`） | 下载成功 | **来源与最初查询的上游不一致，且当时未做校验和/签名校验**（后续源码核查确认该镜像 main HEAD 与上游 v0.9.5 同为 commit `deba70d`、资产同名同时间，属同一构建镜像，但流程上仍应校验） |
| 23:44 前后 | `adb install -r` 安装 APK；`dumpsys package com.follow.clash` 验证 | 成功：`versionName=0.9.5`、`versionCode=2026114607` | 安装脚本只打印版本、不断言结果；无型号白名单、无多设备处理 |
| 23:45–23:48 | 编译头显自包含配置：系统 `python3` 缺 `yaml` 模块（`ModuleNotFoundError`）→ 改用系统 Ruby YAML；把文件型 proxy-provider 内联为 inline payload、http provider 路径相对化、清除桌面绝对路径（自检命中 0）、TUN `stack: mips→system`、`find-process-mode: strict` | 产出 `/tmp/FlClash-SpacePro.yaml`（28,787 字节，YAML 合法）：83 条 rules、8 个 proxy-groups、7 个 proxy-providers、5 个 rule-providers | 临时文件后来已不存在；配置正确性当时只做 YAML 解析，**未用 mihomo 内核 `-t` 编译校验** |
| 23:48 | `adb push` 到 `/sdcard/Download/FlClash-Sync/HomeStudio-SpacePro.yaml` | 推送成功（28K） | 仅投递到共享 Download；App 内导入动作未发生 |
| 23:48 | 新增 `scripts/install-flclash-apk.sh` 与 Makefile `install-flclash` 目标；提交 `975d6e2` 并推送 `Boulea7/pico-space-pro-kit` main；严格零泄露审计通过（途中修复 `bootstrap-tailcat.sh` 一处设备路径模式误报） | 工具链入库 | 脚本结尾只打印"手动导入 YAML + 批准 VPN"提示 |
| 23:42 起 | 用户插入"OBS 里画面是静止的"，主线转入 OBS 冻结修复、飞书 960×540 上行、Chrome 独立窗口、OpenXR 探测 | FlClash 线被插队 | 至该 chunk 结束（23:54）再未提及 FlClash；**没有 `am start`、没有 UI 操作、没有验证命令** |
| 12-03 00:05:33 | 头显自动重启（boot reason `autoboot,charger`，电量 59%、充电中、温度正常；另有两份 SYSTEM_TOMBSTONE，后续定位与后台探索压测有关） | 设备重启 | 与 FlClash 无关；但 FlClash 从未启动过，重启后自然无进程 |
| 00:08 | 重启后诊断：Mac FlClash.app 与 `FlClashCore` 正常；头显进程列表无 `com.follow.clash`（grep clash/vpn/tun 零命中）；Mac curl 头显投屏端口短暂 `No route to host`（重启约 5 分钟，投屏服务/局域网未就绪）；同一脚本访问 `https://touping.picoxr.com/...` 经代理 CONNECT 成功（`200 Connection established` → HTTP/2 200） | Mac 代理链路正常；头显 FlClash 未运行 | 3342 报错是投屏服务未就绪，**不是 FlClash 配置错误** |
| 00:35 | 会话一收尾汇报：明确把头显端启用列为留给用户的两步手动操作（Profiles → 本地文件导入；批准 Android VPN 授权）；记录 Android 同时只允许一个 `VpnService`，FlClash TUN 与官方 Tailscale App 不能并行，无 VPN 权限的 `spacepro-sshd:2222` 与 tailcat 不受影响 | 状态定格为"已部署待手动启用、未验证" | 无任何导入/授权/分流/联网证据 |
| 02:20–02:21 | 沉淀 `scripts/bootstrap-wireless-kit.sh --flclash-profile <yaml>`：校验存在、拒绝含 `/Users/`、`/home/`、`C:\Users\` 的配置，push 到 `/sdcard/Download/FlClash-Sync/`；Makefile 增加 `wireless-bootstrap`；文档补共存边界 | 脚本与文档落盘 | 该脚本在本会话内**从未被运行**；仍只覆盖"推送"半段 |
| 03:42–03:50 | 为打通无线能力做只读诊断：头显 `ps -A | grep -iE "spacepro|tailcat|tailscale|sshd|clash"` 仅见 `spacepro-sshd`，无 clash/tailcat/tailscale；据此选择 tailcat 用户态隧道方案（不占唯一 VPN 槽、不与 FlClash 冲突） | FlClash 被当作既有共存约束，零操作 | 后台 tailcat 已被 Android 幽灵进程管理回收；麦克风故障再次插队 |

**会话一的直接失败点**：自动化止步于"APK 安装 + 文件推送"，剩余链路全部依赖头显 UI 人工操作；任务被两次插队（OBS、麦克风）后无人回到 FlClash；头显重启又排除了"它其实已在后台运行"的可能。

### 2.2 会话二：Codex / Claude 接管（2026-12-03 白天 → 12-04）

| 时间（CST） | 动作 | 结果 | 备注 |
|---|---|---|---|
| 12-03 08:34 起（codex_00–codex_11 逐片核查） | Codex 主线为 OpenLark 会话注入、Persona/Buffin PR、GazeDrop 交付、三屏 QA；FlClash 仅以 Makefile 目标名、README 表格、`docs/TOOLCHAIN_AND_WORKFLOWS.md` 3.3 节标题等形式被只读扫到 | 无 FlClash 实操 | 多个分片的 grep 命中均为 `tunnel`/`ProxyHandler({})`/WS"订阅"等误匹配 |
| 12-04 01:25 | 验收 CLI 入口时发现 `spacepro` 不在 PATH（仅仓库 `bin/spacepro` 存在）；备份旧二进制后 `make build-spacepro` 重建，创建 `~/.local/bin/spacepro` 符号链接 | CLI 入口修复 | 当时 Makefile `.PHONY` 中已有 `install-flclash`，但未执行 |
| 12-04 凌晨 | 本机 QA 目录出现 `~/Downloads/PICO-XR-QA-2026-12-04/Network-FlClash-device/` | 说明存在一次 FlClash 实机网络验收工作区 | 其过程不在本次取证的转录分片内，结论需另行读取该目录证据 |
| 12-04 03:12 前后 | 主工作区（分支 `feat/white-spatial-starters`）已实现 `internal/wireless/flclash.go`：`spacepro wireless flclash status`（只读回 `installed/absent`、`running/stopped`、暂存状态等脱敏 token）与 `stage --profile <yaml> [--dry-run] [--confirm]`（强制机型 B3110；多 transport 要求 `--device`；YAML 做 0600 快照 + SHA-256，经 `adb push` 到应用外部目录 `Android/data/com.follow.clash/files/spacepro-import/profile-<sha256>.yaml`，`.partial-*` 临时名 + 远端摘要回读 + 原子 mv + 同摘要重投返回 `already_verified` + 冲突码 `FLCLASH_STAGING_CONFLICT`；输出不含路径/摘要/序列号/内容） | 私有投递链路闭环 | 提交 `fd3a70a`（probe+stage），已推送 origin |
| 12-04 03:12 前后 | `internal/wireless/flclash_probe.go`：`probe --port 7890` 经现有 ADB 双向流在头显侧执行 `toybox nc 127.0.0.1 <port>`，Mac 侧发 HTTP CONNECT + TLS HEAD `https://example.com/`，用系统信任库验证书，10 秒超时，报告 CONNECT 状态/TLS 验证/HTTP 状态 | 代理入站可自动化验证 | 有成功/证书失败/407/多设备选择/脱敏单测 |
| 12-04 03:13 | 仓库外 Mac 导出工具 `~/.local/share/pico-flclash-export/` 产出 `~/.local/state/pico-flclash-transfer/latest/PICO-personal-matched.yaml`（0600）；`validation.json=verified`：76 条规则、8 个分组、10 个可移植节点、4 个内联规则提供者；用 mihomo v1.19.34 ` -t` 编译并在 `sandbox-exec` 隔离实启比对规则顺序/分组选择/候选集/真实流量命中；剔除公司/桌面专属规则 10 条、不可移植静态节点 1 个、公司规则提供者 1 个、提供者内私有/主机规则 2 条、设备专属 DNS 策略 4 条，保留 3 条局域网绕过 | 一份经同版内核验证、可直接投递的个人快照已在 Mac 就绪 | 快照含个人节点材料，按隐私要求不读取、不复述、不入库 |
| 12-04 03:22–03:30 | 新增 `tools/flclash-picker/`（零权限 `DocumentsProvider` 辅助包 `dev.spacepro.privateprofile.qa`，只响应 FlClash 包名并校验其官方 v0.9.5 签名证书，文件 3 分钟过期自清理）与 `stage --picker-apk`（`apksigner verify` + 逐字节比对已装包 SHA-256 → 经调试包 `run-as` 流式写入 `pending.yaml` + 摘要校验 + 目录锁原子发布 → 轮询 `read-<inode>`/`end-<inode>` 标记，2 分钟交接窗口 → 清理）；Gradle 构建出 `PrivateProfilePicker-debug.apk`（约 23 KB） | 解决"SAF 看不到 `Android/data` 私有暂存"的选择器缺口 | 已随提交 `e8c926d` 进入 `feat/white-spatial-starters`；辅助包尚未在设备上安装验收 |
| 12-04（文档记录的真机恢复） | 观测到 PICO 空间窗口管理器关闭 FlClash 主窗口后，Android 以 `STOP APP` 终止同包进程与 VPN 前台服务，回环代理拒连；设备已选配置且 VPN 已授权时，`adb shell am start -a com.follow.clash.action.START -p com.follow.clash` 恢复，随后 probe CONNECT 成功、远端 HTTPS 200 | 证明授权持久后可用 Intent 零点击启停/恢复 | 关窗杀进程的发起者未最终定位；需要保活与窗口排除策略 |
| 截至 12-04 03:45 | `docs/handoff/MASTER_BACKLOG.md` 将 T35（FlClash 分流与 Tailscale 激活验收，P1，需设备+需用户）列为待办：核对签名文档选择器流程与已推 YAML，授权窗口完成导入/TUN/规则验证、Tailscale 登录、单 VpnService 互斥与 tailcat 并存，回写网络文档 | **端到端验收仍未完成** | 本文件即 T35 的 W14 只读分析与方案前置 |

### 2.3 失败 / 未闭环原因归类

| 编号 | 原因 | 证据 | 性质 |
|---|---|---|---|
| F1 | 首次使用有三道必须本人在头显完成的触点：免责声明同意（Android 无 `FLCLASH_ACCEPT_DISCLAIMER` 旁路，该旁路仅 `system.isDesktop`）、导入确认/文件选择、系统 VPN 授权弹窗（`VpnService.prepare` 返回非 null 时必须由 Activity 拉起系统对话框；后台 QuickAction 路径在未授权时直接拒绝并 toast"未获得 VPN 权限"） | FlClash `bootstrap.dart`、`application.dart`、`AppPlugin.kt`、`ServiceStateMachine.kt` | Android 安全模型，不可也不应绕过 |
| F2 | 会话被更高优先级排障插队（OBS 冻结、飞书上行、S60 麦克风），FlClash 步骤停在 `in_progress` 后无人续跑 | agy_06/07/12 转录 | 流程/编排问题，可用本方案的一键编排+清单解决 |
| F3 | FlClash Android 版**没有 BootReceiver、不声明 `RECEIVE_BOOT_COMPLETED`**，应用内"自启动/静默启动"开关仅桌面端存在；头显 00:05 重启后 FlClash 不会自启（事实上重启前也从未启动） | 全 `android/` 源码与 Manifest 核查 | 可用系统 Always-on VPN 缓解，但 PICO ROM 需真机验证 |
| F4 | 同一台头显同时存在 USB transport 与 `127.0.0.1:15555` 无线环回 transport 时，裸 `adb install/push` 因多设备失败；现有脚本仅认 `ADB_SERIAL` 环境变量、不做型号校验 | 12-04 `adb devices -l` 实测两条 transport 均指向同一 B3110 | CLI 必须强制 `--device` 目标解析 |
| F5 | "`adb push` 后用 VIEW Intent 直接交给 FlClash 打开"不可行：Manifest 中唯一 VIEW 过滤器是 `clash/clashmeta/flclash` + host `install-config` 的 deeplink，没有任何 `file`/`content` scheme 或 YAML MIME 过滤器；全仓无应用级 FileProvider；`.FilesProvider` 是把 FlClash 私有 `filesDir` 暴露给 DocumentsUI 的 DocumentsProvider，不是外部导入入口；release 包不可调试，`run-as` 不可用 | AndroidManifest 全量核查 | 导入动作必须走 deeplink 确认或 SAF 选择 |
| F6 | 生产、投递、验证三段工具各自存在但未编排：导出器只写到本机状态目录；`stage` 需要手工传 `--profile`；安装脚本不校验 APK 摘要、不断言安装结果、不调用 status/probe、不做 Doze 白名单收尾 | 仓库与 `~/.local/share/pico-flclash-export/` 现状 | 本文件第 4–5 节的编排设计 |
| F7 | APK 实际下载源 `concord-net/FlClash` 与最初查询的上游 `chen08209/FlClash` 不同，且无 SHA256/签名校验 | `install-flclash-apk.sh`、会话记录 | 固定版本 + 校验和/签名核对 |
| F8 | 早期合成配置只过 YAML 解析，未过 mihomo 内核编译与实跑比对；TUN stack 从 mips 改为 system、provider 内联等变更可能影响规则行为 | `/tmp/FlClash-SpacePro.yaml` 制作过程；对照后来导出器的 `validation.json` 标准 | 必须把 `mihomo -t` 与规则矩阵作为同步门禁 |

---

## 3. 可行导入机制对比（FlClash v0.9.5，源码核查）

### 3.1 机制对比表

| 机制 | 头显上的人工点击 | 能否无人值守 | 投递通道 / 网络面 | 隐私与安全风险 | 结论 |
|---|---|---|---|---|---|
| **A. Mac 一次性 HTTP 服务 + deeplink** `clash://install-config?url=<编码URL>` | **1 次**：FlClash 内"是否通过该 URL 创建配置？"确认框（首次运行还需先同意免责声明；启动时还需 VPN 授权） | 首次导入不可；确认后下载/校验/入库全自动；授权持久后启停可全自动 | 优先 `adb reverse tcp:18080` + 服务绑 `127.0.0.1`：流量只走 USB/ADB 环回，不进局域网；LAN 模式才暴露到 Wi-Fi | 配置含节点凭据，以明文 HTTP 传输——loopback/USB 环回下可接受；LAN 模式下同网设备可能抓取；token 路径可能出现在屏幕、Shell 历史、日志；deeplink 生成的是**订阅型 profile**，每 20 分钟自动更新会回连临时 URL（服务关闭后更新失败但已导入配置保留可用） | **推荐主路径**：点击最少、可脚本编排、网络面可控 |
| **B. `adb push` 到 `/sdcard/Download/` + App 内 SAF 文件选择**（现有 `bootstrap-wireless-kit.sh --flclash-profile`） | 1 次系统文件选择器选文件 + 免责 + VPN 授权 | 首次不可；文件复制进 FlClash 私有目录后成为**本地 profile**，无回连 | ADB 推送，无网络服务；文件落在共享 Download | 共享存储中的 YAML 含节点凭据，其他文件管理器/应用可能可见；导入后 FlClash 复制进私有目录，应删除暂存原件 | 最稳的兜底路径，与现有脚本直接衔接 |
| **C. 私有目录 `stage` + 签名 Picker DocumentsProvider**（在途 `tools/flclash-picker` + `stage --picker-apk`，提交 `e8c926d`） | 1 次：FlClash 文件选择器中进入"PICO 私有配置"选中交接文件 | 投递/摘要/限时交接/清理全自动；选择仍需人 | ADB + 辅助包私有目录，无网络 | 隐私最强：文件不进共享存储；辅助包零权限、校验 FlClash 签名证书、3 分钟过期、用完卸载；代价是需构建安装调试辅助 APK、流程较新 | 隐私加固路径，建议作为 `--mode picker` 纳入统一 CLI |
| **D. push 后用 VIEW Intent 直接打开文件** | — | 不可行 | — | — | 源码证实无 `file/content` VIEW 过滤器、无 FileProvider，放弃 |
| **E. 扫码 / 相册二维码 / 手动粘贴分享链接** | 扫码或粘贴 + 导入确认 | 否（需相机/相册/UI） | 取决于链接指向（可能是外部订阅服务） | 真实订阅链接会出现在第三方服务与屏幕上；与"本地规则快照"目标不符 | 仅适合人工一次性导入本人已有订阅 |
| **F. 内置"手机发送到 TV"局域网接收页**（`LinkReceiver`） | 需在 FlClash 菜单触发（菜单项仅 `isTV` 显示）+ 对端确认 | 否，adb 无法驱动该 UI | 随机 token 路径 + 临时端口的局域网 HTTP | 同 LAN 暴露面；token 与端口随机 | 不适合自动化 |
| **G. WebDAV / 本地备份 zip 恢复** | 多次 UI：配置 WebDAV 凭据或选择备份 zip + 恢复选项 | 否 | WebDAV 走网络；本地 zip 需 push 后手动恢复 | WebDAV 凭据进 App；手工构造/跨版本 zip 脆弱 | 适合多机迁移与日常备份，不适合本次首导 |
| **H. 系统 Always-on VPN + QuickAction 启停** | 首次 VPN 授权 1 次（持久化）；配置 always-on 可由 adb 写入，无需 UI | 授权后：`com.follow.clash.action.START/STOP/TOGGLE` 可零点击启停（README 官方给出 adb 示例，12-04 真机已用 START 恢复）；开机由系统 Always-on 自动拉起 | 不涉及配置投递 | `settings put secure always_on_vpn_app` 需 shell 持 `WRITE_SECURE_SETTINGS`（`com.android.shell` 自带，免 root）；PICO ROM 是否接受/重启是否生效必须真机验收；`lockdown=1` 是"无 VPN 即断网"开关，初期保持 0 | 不是导入机制，而是**授权持久化与重启自恢复**层，应与 A/B/C 叠加 |

补充源码事实：

- deeplink 三种 scheme 等价：`clash://`、`clashmeta://`、`flclash://`，host 必须为 `install-config`；`MainActivity` 为 `exported=true`、`singleTop`，指定组件 `-n com.follow.clash/.MainActivity` 可消除设备上其他 Clash 系客户端的应用选择器歧义。
- 冷启动时链接经 `LinkPlugin` 的 `onRestoreInstanceState` 时序投递，Dart 侧 `takeLinks` 取走；热启动走 `onNewIntent` + MethodChannel 实时推送；带 `FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY` 的历史回放 intent 被显式忽略。
- deeplink 回调**先弹确认对话框**（中文文案"是否要通过 `<url>` 创建配置？"），只有用户确认才调用 `addProfileFromLink`；下载器为 Dio + dart:io 原生 socket，首次导入时核心未启动且对 `localhost` 永远 DIRECT，因此 Mac 环回服务可被头显直接拉取；Dart 原生 HTTP 栈不经 Java `NetworkSecurityPolicy`，明文 `http://` 环回/局域网在源码层面不受 Android 9+ cleartext 默认策略阻断（架构推断，执行阶段先验一次）。
- 内部广播 `com.follow.clash.intent.action.VPN_START_REQUESTED` 的接收器受 signature 级自定义权限保护，`adb shell am broadcast`（uid 2000）无权触发；它只供系统 Always-on 启动后 App 内部自恢复使用。
- FlClash 的 `VpnService` 未声明不支持 always-on；`VpnService.onStartCommand` 明确处理 Android always-on 启动路径，从持久化的 `SharedState`（setupParams + vpnOptions）重建核心，**整条恢复链路不依赖 Flutter UI**。AOSP `Vpn.java` 在设置 always-on 包时会"Pre-authorize new always-on VPN package"，开机加载 `always_on_vpn_app` 并启动该 `VpnService`。

### 3.2 无人值守边界（一句话）

**能脚本化的**：APK 下载/校验/安装、配置净化与内核校验、备份、起停一次性服务、`adb reverse`、发 deeplink、投递/摘要校验、等待下载事件、probe 与规则矩阵验证、授权后的 Intent 启停、Doze 白名单、always-on 写入、回滚。
**必须用户在头显上做的（首次，共 3 个触点）**：① 同意免责声明；② 确认导入（deeplink 确认框或 SAF 选文件）；③ 点启动并在系统 VPN 弹窗点"确定"。这三点在授权持久化后不再需要；之后重启恢复优先靠系统 Always-on，退化为人工在系统设置开启或 Tasker 发 START。

---

## 4. 推荐方案：环回一次性订阅服务 + deeplink + 规则校验 + 回滚

### 4.1 数据流

```
Mac（本机，不改任何网络设置）
  个人规则快照(0600, 已净化) ──> 自包含编译/内联 provider ──> mihomo -t 校验
        │                                                        │
        │                                              备份到状态目录(manifest+validation)
        ▼                                                        ▼
  一次性 HTTP 服务 127.0.0.1:18080/<随机TOKEN>/profile.yaml（单文件、TTL、单次取后宽限关闭）
        ▲ adb reverse tcp:18080 tcp:18080（按目标 transport）
        │
头显 PICO Space Pro
  127.0.0.1:18080 ──(adb reverse)──> Mac 服务
  adb shell am start -n com.follow.clash/.MainActivity \
      -d 'clash://install-config?url=<percent-encoded http://127.0.0.1:18080/<TOKEN>/profile.yaml>'
        │
        ▼ 头显弹窗：用户点一次"确定"
  FlClash 下载 → Rust validateProfile → 入库为订阅型 profile
        │
        ▼ 用户选中 profile → 启动 → 系统 VPN 授权（仅首次）
  TUN 生效 → 规则矩阵验证（probe / 控制器 / 连接页）→ 备份与回滚就绪
```

默认**不使用局域网 HTTP**：`adb reverse` 把服务限制在"头显环回 ↔ Mac 环回"，即使同一 Wi-Fi 有不可信设备也无法访问该服务，同时绕开 macOS"本地网络"权限与访客 Wi-Fi 客户端隔离。

### 4.2 前置与安全默认

1. **目标唯一**：先 `adb devices -l`；USB 与 `127.0.0.1:15555` 等多 transport 并存时必须用 `--device <TARGET>`（或 `ADB_SERIAL`）指定；CLI 校验机型为 B3110 / PICO Space Pro，否则拒绝。
2. **APK 完整性**：优先用 `scripts/install-flclash-apk.sh`（支持 `ADB_SERIAL`、`FLCLASH_VERSION`）安装固定版本；安装前下载该 release 附带的 `SHA256SUMS` 做摘要比对，或 `apksigner verify --print-certs` 核对签名证书；把 `versionName/versionCode/sha256` 写入 sync manifest。不要使用未校验的镜像包。
3. **配置来源必须是净化快照**：使用 Mac 侧导出器产出的"个人匹配"快照（已内联规则提供者、剔除公司/桌面专属规则与提供者、清除桌面路径与设备专属 DNS），或由 `spacepro net flclash sync --source <path>` 执行同等净化；**禁止把 Mac 正在运行的原始 `config.yaml`（含公司规则提供者、内网路径、桌面专属策略）直接同步**。YAML 权限 0600，只存本机状态目录与设备，不进 git、不进日志、不进本文档。
4. **服务最小暴露**：默认绑 `127.0.0.1`、随机 24 字节 token 路径、随机/固定端口（默认 18080）、只服务单个文件、`Cache-Control: no-store`、访问日志只记方法/状态/时间且对 token 段打码、TTL 默认 10 分钟、首次成功 GET 后宽限 30 秒自动关闭；退出/trap/超时必须关闭服务并 `adb reverse --remove tcp:18080`。`--mode lan` 仅在用户显式 `--allow-lan` 且确认可信网络时可用（绑 Mac 局域网地址、随机端口+token）。
5. **命令执行方式**：CLI 以 argv 数组 exec `adb`（不经 shell），避免 deeplink 中的 token URL 进入 Shell 历史；人类输出默认把完整 deeplink 与 token 脱敏，只有 `--show-capability-url` 才打印。

### 4.3 精确步骤（命令级，占位符）

**Phase 0 — 预检与安装（只读 + 安装）**

```bash
adb devices -l                                   # 确认 TARGET；多 transport 时记下要使用的那条
spacepro net flclash status --device "$TARGET" --json
# 若未安装 FlClash：
ADB_SERIAL="$TARGET" FLCLASH_VERSION=v0.9.5 ./scripts/install-flclash-apk.sh
# 安装后核对（脚本已打印版本；CLI manifest 记录摘要）：
adb -s "$TARGET" shell dumpsys package com.follow.clash | grep -E 'versionName|versionCode'
```

**Phase 1 — 生成、校验、预览（不写设备）**

```bash
spacepro net flclash sync \
  --profile "$HOME/.local/state/pico-flclash-transfer/latest/PICO-personal-matched.yaml" \
  --device "$TARGET" \
  --mode deeplink --serve reverse --port 18080 \
  --validator "$HOME/.config/mac-setup/flclash/validator/mihomo" \
  --verify --dry-run --json
```

`--dry-run` 输出：配置计数（规则/分组/提供者）、`mihomo -t` 结果、自包含检查、将创建的备份 ID、将执行的 reverse 与 deeplink（token 脱敏）、头显待办清单、验证矩阵。

**Phase 2 — 正式投递并触发导入**

```bash
spacepro net flclash sync \
  --profile <mobile-ready.yaml> \
  --device "$TARGET" \
  --mode deeplink --serve reverse --ttl 10m \
  --verify --wait-user-timeout 10m \
  --doze-whitelist --confirm --json
```

CLI 内部顺序：内核校验 → 写备份 → 起服务 → `adb reverse` → 发送 deeplink（等价手工命令如下）→ 等待服务收到 GET（证明头显已点确认且下载成功）→ 轮询/提示用户完成启动与 VPN 授权 → 跑验证矩阵 → 收尾服务与 reverse。

手工等价的 deeplink 触发（内层 URL 必须整体 percent-encode；CLI 自动编码）：

```bash
adb -s "$TARGET" shell am start \
  -a android.intent.action.VIEW \
  -n com.follow.clash/.MainActivity \
  -d 'clash://install-config?url=http%3A%2F%2F127.0.0.1%3A18080%2F<TOKEN>%2Fprofile.yaml'
```

**必须由用户戴头显完成的操作（CLI 无法替代）**：

1. 首次打开 FlClash → 阅读并同意免责声明（仅一次，按版本持久化）。
2. 看到"是否要通过 `http://127.0.0.1:18080/...` 创建配置？"→ 点**确定**（deeplink 路径）；若用 `--mode file`，则在「配置 → ＋ → 文件」中导航到 `Download/FlClash-Sync/` 选择 YAML；若用 `--mode picker`，在系统文件选择器的"PICO 私有配置"来源中选择交接文件。
3. 在配置列表选中新导入的 profile，确认模式为规则（Rule）、混合端口与生成配置一致（建议固定 `mixed-port: 7890`）。
4. 点启动；在系统"连接请求"VPN 弹窗点**确定**（一次性，授权状态按应用持久化）。

**Phase 3 — 规则生效校验（三重证据，全部通过才算同步完成）**

第一重：代理入站自动化探测（复用在途 `flclash probe` 能力）。

```bash
spacepro net flclash status --device "$TARGET" --probe --port 7890 --json
# 在 feat/white-spatial-starters 分支上的等价命令：
spacepro --device "$TARGET" wireless flclash probe --port 7890 --json
```

期望：代理 CONNECT 返回 200、TLS 证书由 Mac 系统信任库验证通过、`https://example.com/` HTTP 200。

第二重：规则命中矩阵。对每一类关键规则选一个公开测试域名，经头显回环代理发请求，并在 FlClash「连接」页（或控制器，见下）核对同一请求的规则名、策略链与延迟：

| 规则类别 | 公开测试 URL | 预期 | 观测点 |
|---|---|---|---|
| 国区直连（仓库已验证锚点） | `GET https://appstore-cn.picoxr.com/api/app/ping` | HTTP 200，body `{"message":"pong"}`（注意 HEAD 返回 404） | 连接页命中 GeoSite/CN 类规则 → `DIRECT`；仓库文档已记录现有 GeoSite 把 PICO 国区商店、开发者站、Space Program、互联安装器送 DIRECT |
| 国内直连 | `https://www.baidu.com/`（或本人 domestic 规则覆盖的站点） | 命中 domestic 规则 → `DIRECT` | 策略链显示 DIRECT，延迟为本地网络 |
| 海外 / AI 分流 | 本人 overseas/ai 规则覆盖的公开域名（如 `https://www.google.com/` 或规则中的 AI 服务站点） | 命中对应规则 → 所选策略组/节点 | 连接页显示 rule + group + 出站链；再用任一公开 IP 回显服务核对出口地区与所选节点一致（结果只人工核对，不写入仓库） |
| 局域网/回环绕过 | 头显访问同网设备或回环地址 | 不进入代理链 | 连接页/路由确认 DIRECT 与内网绕过 |

`sync --verify` 可用 `--verify-domains direct:https://appstore-cn.picoxr.com/api/app/ping,proxy:https://example.com/` 声明期望，输出每条 `ok/observed_rule/chain`。

第三重：FlClash 自身日志与连接页（人工/截图证据）。

- FlClash「日志」页：核心启动、profile 校验通过、加载的 rules/proxy-groups/providers 计数与 manifest 一致、混合端口监听正常、无 provider 拉取失败。
- FlClash「连接」页：在打开上述测试站时实时看到连接条目及其命中规则与最终出站；这是"规则确实生效"最直接的设备内证据。
- 可选控制器核验：若生成配置保留 `external-controller: 127.0.0.1:9090` 与随机 `secret`（仅本机），则 `adb -s "$TARGET" forward tcp:9090 tcp:9090` 后带 `Authorization: Bearer <SECRET>` 查询 `/configs`（mode=rule、端口）、`/rules`（条数/顺序与 `mihomo -t` 结果比对）、`/proxies`（分组选择）、`/connections`（实时命中）。FlClash Android 可能接管控制器端口/密钥，不可达时以 App 内页面 + probe 为准，CLI 应自动降级而非报错失败。

端到端补充：在头显浏览器实际打开矩阵中的页面；若配置了 always-on，重启头显后重复 Phase 3 的 probe 与国区 ping，确认自恢复。

**Phase 4 — 持久化与收尾**

```bash
# 息屏保活（防 Doze/幽灵进程查杀；仓库文档与 phantom-fix 已使用）
adb -s "$TARGET" shell dumpsys deviceidle whitelist +com.follow.clash
# 可选：系统 Always-on VPN（先 lockdown=0；写入后重启实测，PICO ROM 可能不接受）
adb -s "$TARGET" shell settings put secure always_on_vpn_app com.follow.clash
adb -s "$TARGET" shell settings put secure always_on_vpn_lockdown 0
adb -s "$TARGET" shell settings get secure always_on_vpn_app     # 只读核验
```

- file 模式若在共享 Download 留了暂存 YAML，验证通过后删除：`adb -s "$TARGET" shell rm /sdcard/Download/FlClash-Sync/<file>.yaml`（FlClash 已复制进私有目录）。
- picker 模式完成后卸载临时辅助包：`adb -s "$TARGET" uninstall dev.spacepro.privateprofile.qa`。
- CLI 自动停止一次性服务并移除 `adb reverse`；备份保留在状态目录。
- 若再次出现"空间窗口关窗 → STOP APP → 代理拒连"（12-04 已观测），授权已持久时执行 `adb -s "$TARGET" shell am start -a com.follow.clash.action.START -p com.follow.clash` 恢复，再跑 probe。

### 4.4 回滚设计

每次 `sync` 在 `$XDG_STATE_HOME/spacepro/flclash/backups/<UTC时间戳>/`（默认 `~/.local/state/spacepro/flclash/backups/`）保存：`profile.yaml`（0600）、`manifest.json`（设备型号、APK versionCode/sha256、profile sha256、规则/分组/提供者计数、模式、时间）、`validation.json`（内核校验与比对结果）；保留最近 5 份。

回滚层级（从轻到重）：

1. **Profile 切换（首选，无需重投）**：FlClash 的 Profiles 页保留所有已导入配置，直接点回上一个可用 profile 并重新启动；CLI `rollback --last` 可发 `action.STOP`/`action.START` 并跑验证。
2. **备份重投**：`spacepro net flclash rollback --last --mode deeplink`（或 file/picker）把上一份备份按同通道重新投递；deeplink 会再弹一次确认（人工 1 次）。
3. **仅停 VPN**：`rollback --stop-vpn` 发 `com.follow.clash.action.STOP`，头显立即恢复直连路由，配置保留。
4. **撤销持久化**：`rollback --remove-always-on` 写 `always_on_vpn_app` 为空、`always_on_vpn_lockdown 0`，并移除 Doze 白名单（`dumpsys deviceidle whitelist -com.follow.clash`）。
5. **应用级回退（最后手段）**：`rollback --uninstall` 卸载 FlClash（会删除设备上 profile），用 Mac 状态目录保留的已校验 APK 与 `--reinstall-apk` 重装指定版本；或 `adb install -r -d <旧版APK>` 降级。

回滚触发条件：`mihomo -t` 失败、自包含检查失败、probe 失败、规则矩阵任一关键类别不符、用户反馈断网、检测到 FlClash 与 Tailscale VPN 冲突且无法按用户意愿协调。Mac 侧无网络改动需要撤销（服务与 reverse 由 CLI trap 清理）。

### 4.5 重启与无人值守验收标准

- 首次授权窗口内必须完成"成功启动一次 + VPN 弹窗确定 + probe 全绿"，使 `VpnService.prepare` 状态持久化、`SharedState` 完整。
- 配置 always-on 后**重启头显**，验收：`settings get` 回读正确、`dumpsys` 中 FlClash VpnService 由系统拉起、无人工点击下 probe 与国区 ping 通过。若 PICO ROM 不响应 `settings put`，退化为头显「设置 → 网络 → VPN → FlClash → 始终开启」UI 开启（走 binder 必定同步内存状态），或用 Tasker/MacroDroid 监听开机发 `com.follow.clash.action.START`。

---

## 5. 建议的 `spacepro net flclash` 子命令设计

### 5.1 定位与现有命令关系

- 新增命令组 `spacepro net flclash`，三个动词 `sync` / `status` / `rollback`，覆盖"编排同步、只读巡检、回滚"。
- 仓库 `feat/white-spatial-starters` 分支已有 `spacepro wireless flclash status|stage|probe`（`internal/wireless/flclash.go`、`flclash_probe.go`、`flclash_picker.go`）。建议：**`net flclash` 作为统一入口与编排层，复用 stage/probe 的设备交互、哈希校验与脱敏输出；`wireless flclash` 保留为兼容别名并在 help 中指向新命令**，避免两套设备逻辑。本 Claude 泳道工作在 `claude/takeover-board` worktree，实现前应与主工作区活跃写入会话对账单一写入者，基于含 `e8c926d` 的分支合并。
- Cobra 命令经现有 MCP 注册自动暴露为 `spacepro_net_flclash_*` 工具；写动作遵循动作级注解与 readonly 拦截，长等待走超时/job 模型。

### 5.2 `spacepro net flclash sync`

```
spacepro net flclash sync [flags]
```

| 参数 | 默认 | 说明 |
|---|---|---|
| `--profile <path>` | 最新导出快照（若存在） | 本地 Android-ready YAML；与 `--source` 二选一 |
| `--source <mac-flclash\|portable\|<path>` | 不读 Mac 运行配置 | 从 Mac FlClash 数据/可移植基线生成并执行净化、内联、路径清洗 |
| `--device <target>` | 全局 `--device`/`ADB_SERIAL` | 多 transport 必填；校验 B3110 机型 |
| `--mode <deeplink\|file\|picker>` | `deeplink` | 导入交接方式：环回服务+deeplink / push Download+SAF / 签名 Picker |
| `--serve <reverse\|lan\|off>` | `reverse` | 一次性服务暴露方式；`lan` 需配合 `--allow-lan` |
| `--allow-lan` | false | 显式确认在不可信/同网环境使用局域网 HTTP |
| `--port <n>` | 18080 | 一次性服务端口（reverse 同时建立 `adb reverse`） |
| `--token <s>` | 随机 24 字节 | URL 路径 token；默认自动生成且输出脱敏 |
| `--ttl <duration>` | 10m | 服务最长存活；首次成功 GET 后 `--shutdown-after-fetch 30s` |
| `--validator <path>` | 查找 mihomo | 内核 `-t` 校验二进制；`--skip-validate` 需显式且记警告 |
| `--verify` | false | 投递后跑 probe + 规则矩阵 |
| `--verify-domains <spec>` | 内置锚点 | 形如 `direct:https://appstore-cn.picoxr.com/api/app/ping,proxy:https://example.com/` |
| `--proxy-port <n>` | 7890 | 头显混合端口（probe/控制器用） |
| `--wait-user-timeout <duration>` | 10m | 等待头显三触点与 VPN 授权 |
| `--always-on` | false | 写入 `always_on_vpn_app`（lockdown 保持 0） |
| `--doze-whitelist` | true | `dumpsys deviceidle whitelist +com.follow.clash` |
| `--dry-run` | false | 只打印计划与校验结果，不写设备/不起服务 |
| `--confirm` | false | 写操作双闸：无 `--confirm` 等价 dry-run |
| `--json` | false | 稳定 JSON schema（见下） |
| `--show-capability-url` | false | 输出完整 deeplink/token（默认脱敏） |

人类输出按阶段打印 `[1/6] 预检` … `[6/6] 验证`，每阶段给结论与下一步；JSON 示例（字段稳定，敏感值为占位）：

```json
{
  "ok": true,
  "command": "net flclash sync",
  "phase": "verified",
  "device": {"model": "PICO Space Pro", "transport": "usb", "target": "<redacted>"},
  "apk": {"package": "com.follow.clash", "version": "0.9.5", "version_code": 2026114607, "sha256": "<sha256>"},
  "profile": {"sha256": "<sha256>", "rules": 83, "groups": 8, "providers_inline": 12, "self_contained": true, "validation": "mihomo_test_ok"},
  "delivery": {"mode": "deeplink", "serve": "adb-reverse-loopback", "listen": "127.0.0.1:18080", "path_token": "<redacted>", "deeplink": "clash://install-config?url=<redacted>"},
  "headset_required": ["accept_disclaimer_once", "confirm_import_dialog", "approve_vpn_once"],
  "verification": {"probe": [{"url": "https://example.com/", "connect": 200, "tls_verified": true, "http_status": 200}],
                   "rule_matrix": [{"domain": "appstore-cn.picoxr.com", "expected": "DIRECT", "observed_rule": "<rule>", "chain": "DIRECT", "ok": true}]},
  "persistence": {"doze_whitelisted": true, "always_on": "enabled"},
  "rollback": {"backup_id": "20261204T033000Z", "command": "spacepro net flclash rollback --backup 20261204T033000Z"}
}
```

### 5.3 `spacepro net flclash status`

```
spacepro net flclash status [--device <t>] [--json] [--probe] [--port 7890]
                           [--timeout 10s] [--controller]
```

只读巡检，输出字段（复用在途 `Status` 结构并扩展）：`installed`/`version`/`version_code`、`main_process_running`、`vpn_tun_up`、`vpn_owner`（`flclash`/`tailscale`/`none`，来自 `dumpsys`/接口只读查询）、`always_on_app`、`doze_whitelisted`、`private_staging`（present/none/unknown + 摘要 token）、`shared_download_staged`、`active_profile`（仅哈希/标签）、`proxy_inbound`（端口/可达）、`controller`（reachable、rules_count、mode）、`probe[]`、`conflicts[]`（与 Tailscale 双 VPN 冲突，对接 `internal/system/doctor.go`）、`next_step`（人类可执行建议）。退出码：`0` 健康且验证通过；`1` 未安装；`2` 已装但未运行/未授权；`3` probe 或规则矩阵失败；用法错误按 Cobra 惯例 `2`。

### 5.4 `spacepro net flclash rollback`

```
spacepro net flclash rollback [--list] [--backup <id> | --last] [--to-sha256 <h>]
                             [--mode <deeplink|file|picker>] [--stop-vpn]
                             [--remove-always-on] [--uninstall] [--reinstall-apk <path>]
                             [--device <t>] [--dry-run] [--yes] [--json]
```

- `--list`：列出备份 ID、时间、规则计数、校验状态（不输出配置内容）。
- 默认 `--last`：STOP → 恢复上一 known-good（优先提示在 FlClash 内点回旧 profile；`--redeliver` 才重投）→ START → 自动跑 probe；`--yes` 跳过确认。
- 破坏性动作（`--uninstall`、清除 secure 设置）必须显式 flag 且交互确认（`--yes` 用于脚本）。
- JSON 返回 `restored_backup`、`actions[]`、`verification`、`remaining_manual_steps[]`。

### 5.5 错误码、测试与脱敏要求

- 稳定错误码（JSON `error.code`，与仓库 `cli.ValidationError/RuntimeError` 风格一致）：`FLCLASH_DEVICE_AMBIGUOUS`、`FLCLASH_MODEL_UNSUPPORTED`、`FLCLASH_APK_MISSING`、`FLCLASH_APK_CHECKSUM_MISMATCH`、`FLCLASH_PROFILE_INVALID`、`FLCLASH_PROFILE_NOT_SELF_CONTAINED`、`FLCLASH_SERVER_BIND_FAILED`、`FLCLASH_DEEPLINK_DISPATCH_FAILED`、`FLCLASH_USER_ACTION_TIMEOUT`、`FLCLASH_VPN_NOT_GRANTED`、`FLCLASH_VERIFY_FAILED`、`FLCLASH_VPN_CONFLICT`、`FLCLASH_BACKUP_NOT_FOUND`。
- 测试：表驱动单测覆盖多 transport 目标选择、deeplink percent-encoding、token/TTL/单次服务生命周期、备份轮换与恢复序列、`--dry-run` 无副作用、脱敏断言（stdout/stderr/JSON/日志均不含序列号、私网 IP、token 明文、配置正文）；`make test`、`go vet`、`make audit` 全绿。
- 文档同步：更新 `docs/WIRELESS_AND_NETWORKING.md` FlClash 节与 README 命令表，把本方案的 deeplink 路径与 `net flclash` 命令写入；本文件作为设计依据留在 `docs/handoff/`。

---

## 6. 风险与全局网络规则注意事项

### 6.1 对 Mac（主机）的硬边界

- **不改 Mac 路由/TUN**：不启用或修改 macOS 上的 FlClash TUN、不改默认路由、DNS、系统代理、网络扩展或任何网络设置；本方案在 Mac 上只新增一个绑环回的临时 HTTP 服务和一条 `adb reverse` 规则，结束即清理。
- **不停 Mac 代理**：Mac 上的 FlClash.app/`FlClashCore` 是用户日常代理，接管会话自身的外网下载（如 APK、DMG、GitHub release）也经其 CONNECT 隧道成功；严禁在任务中退出、重启或切换 Mac FlClash 配置，除非用户明确授权且确认当前远程通道已迁移。
- **远程通道纪律**：若经 SSH/tailcat/Tailscale 远程操作本机，或当前正处在活跃远程通道上，禁止停代理、改默认路由、重启机器；网络变更遵循"先核对订阅/策略组/监听/实际连接 → 最小修改 → 离线校验 → 验收入站/命中/最终出站"。
- **服务面最小化**：默认仅 `127.0.0.1` + `adb reverse`；不把服务绑 `0.0.0.0`、不做 LAN 暴露（除非显式 `--allow-lan` 且网络可信）；不创建与本任务无关的 `adb forward`；trap 保证进程与 reverse 清理。
- **公司材料隔离**：Mac FlClash 配置工作区含公司分流规则、企业规则提供者与内部路径；同步快照必须使用净化后的个人匹配版本；公司/非公开材料只在核准企业服务与企业 Git 中使用，不进入本公开仓库、不发送到个人 AI 服务、不写入任何交接文档。

### 6.2 头显侧风险

- **单 VpnService 互斥**：Android 同一时刻只允许一个活跃 `VpnService` 接管全局路由；FlClash TUN 与官方 Tailscale App（`com.tailscale.ipn`）互斥，开启一个会顶掉另一个。`sync/status` 必须检测 `vpn_owner` 与双包冲突（对接 `spacepro system doctor --fail-on-conflict`），冲突时中止并让用户选择；无 VPN 权限的 `spacepro-sshd:2222` 与 tailcat（用户态 WireGuard）可与 FlClash 长期并存。
- **首次授权不可自动化**：不要尝试用 signature 广播、`am broadcast`、改系统设置绕过 VPN 授权弹窗；always-on 的 `settings put` 是授权持久化后的开机恢复机制，不能替代首次同意。
- **明文投递风险**：deeplink 路径的 HTTP 为明文，仅限 loopback/USB reverse；LAN 模式下 token URL 可能被同网设备、进程参数或 Shell 历史获取，故采用随机单次 token、短 TTL、argv exec、日志打码。
- **凭据落盘与清理**：导入后的 YAML（含节点凭据）位于 FlClash 应用私有目录；共享 Download 暂存件验证后删除；picker 辅助包用完卸载；Mac 备份目录 0600 且不提交；任何证据截图/录屏先过隐私 contact sheet。
- **供应链与辅助包**：FlClash APK 固定 v0.9.5 并校验 SHA256SUMS/签名；`concord-net/FlClash` 为与上游同 commit 的镜像但仍需独立校验；`tools/flclash-picker` 辅助 APK 须由本人审核源码后本地构建，CLI 校验签名与整包散列。
- **ROM 与后台管理**：PICO OS 6 可能有 OEM 自启管理、电池优化与幽灵进程查杀；执行 Doze 白名单与 phantom 修复；always-on 必须重启实测；已观测空间窗口管理器关窗可触发 `STOP APP` 杀 FlClash，需用 START action 恢复并评估窗口排除/保活。
- **配置变更正确性**：Android 合成配置与 Mac 桌面配置在 TUN stack、进程匹配、provider 路径上不同；任何同步都以 mihomo `-t` + 隔离实跑比对 + 规则矩阵为门禁，失败即回滚，不带病启用。

### 6.3 仓库与发布卫生

- 本文件及后续代码/文档/提交不得出现：真实订阅链接、节点地址或名称、密码、Token、私钥、真实序列号（`PB3110…` 前缀）、Tailscale CGNAT 或 RFC1918 字面 IP、个人目录名（如 `/Users/<name>`）。
- 提交前运行 `./scripts/zero-leak-audit.sh`（`make audit`）与 `make test`；含真实规则的 YAML 只留在本机状态目录/设备，严禁 `git add`；引用会话证据时使用仓库 commit 哈希与脱敏结论。

---

## 7. 收口执行清单（对应 T35）

- [ ] **实现泳道**：在 Claude 分支基于含 `e8c926d` 的代码实现 `internal/net/flclash`（或 `internal/wireless/flclash_sync.go`）：`sync`（净化/校验/备份/环回服务/deeplink/等待/验证编排）、`status`（扩展现有 Status + VPN 归属/控制器/probe）、`rollback`（备份/重投/停 VPN/清 always-on/卸载）；`wireless flclash` 改别名；单测 + `make test` + `make audit` 绿；MCP 注解与 readonly 拦截就位。
- [ ] **用户授权窗口（需用户佩戴头显）**：`sync --dry-run` 过门禁 → `sync --confirm` → 完成头显三触点 → 规则矩阵全绿（国区 ping 200、国内 DIRECT、海外/AI 分流与出口地区核对、probe 200）→ Doze 白名单 + always-on → 重启复验。
- [ ] **共存验收**：FlClash TUN 在线时验证 `spacepro-sshd:2222` 与 tailcat 通道正常；按用户意愿完成 Tailscale 登录并实测单 VpnService 互斥行为与切换流程。
- [ ] **回滚演练**：执行一次 `rollback --last`（或 profile 切回）确认恢复路径可用；验证服务/reverse/临时文件清理。
- [ ] **证据回写**：脱敏命令输出、FlClash 连接页/日志截图、重启验收结果写入 `docs/device-evidence/`（或 T35 指定位置），更新 `docs/WIRELESS_AND_NETWORKING.md`、README 命令表与 `MASTER_BACKLOG.md` T35 状态。

---

## 附录 A：关键证据与复核入口

**仓库内（本 worktree `claude/takeover-board` 已含）**

- `scripts/install-flclash-apk.sh`、`scripts/bootstrap-wireless-kit.sh`、`scripts/zero-leak-audit.sh`、`Makefile`（`install-flclash` / `wireless-bootstrap` / `audit`）。
- `docs/WIRELESS_AND_NETWORKING.md` 第 160–240 行（单 VpnService 共存、`wireless flclash status/stage/probe`、picker、国区 ping 锚点、关窗恢复记录）；`docs/TOOLCHAIN_AND_WORKFLOWS.md` 3.3 节；`docs/handoff/MASTER_BACKLOG.md` T35。
- 提交 `975d6e2`（FlClash APK 脚本 + Makefile + 首版文档，已在本分支历史）。

**在途分支 `feat/white-spatial-starters`（已推送 origin，Claude 实现前需合并对账）**

- 提交 `fd3a70a`：`internal/wireless/flclash.go`（status/stage）、`flclash_probe.go`、测试。
- 提交 `e8c926d`：`tools/flclash-picker/`（零权限 DocumentsProvider）与 `stage --picker-apk` 签名交接。
- 提交 `d297b75` 等：关窗后 START 恢复与网络文档更新（以主仓实际历史为准）。

**上游源码与框架核查（FlClash v0.9.5，commit `deba70d80d2af509171f9c6465de9d14719f0399`）**

- `android/app/src/main/AndroidManifest.xml`（deeplink filter、`QuickActionActivity`、Receiver 权限）、`android/app/src/main/kotlin/com/follow/clash/plugins/LinkPlugin.kt`、`QuickActionActivity.kt`、`ServiceBroadcastReceiver.kt`、`ServiceStateMachine.kt`、`plugins/AppPlugin.kt`（`prepareVpn`）。
- `lib/application.dart`（deeplink 确认弹窗）、`lib/common/link.dart`、`lib/providers/actions/profiles.dart`（下载入库、20 分钟自动更新）、`lib/bootstrap.dart`（免责声明门与桌面旁路）、`lib/views/config/general.dart`（自启仅桌面）、`lib/common/request.dart`/`http.dart`（下载与 DIRECT 判定）。
- `android/service/src/main/AndroidManifest.xml` 与 `VpnService.kt`（always-on 恢复）；AOSP `Vpn.java`、`Settings.java`（`always_on_vpn_app`）、`packages/Shell/AndroidManifest.xml`（shell 持 `WRITE_SECURE_SETTINGS`）。
- 公开参考：`https://github.com/chen08209/FlClash`（上游）、`https://github.com/concord-net/FlClash/releases/tag/v0.9.5`（kit 脚本默认下载源，同 commit 镜像）、FlClash README 的 deeplink 与 Android 自动化（`am start -a com.follow.clash.action.TOGGLE`）说明。

**时间线来源**：两段接管会话的本机转录分片（Antigravity `agy_06/07/09/12` 等、Codex `codex_09` 等）及其中引用的步骤输出；转录含敏感环境信息，不入库，本文仅保留脱敏后的事实与结论。
