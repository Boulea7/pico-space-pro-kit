# PICO Space Pro Kit 公开待办与演进路线图（TODO & Roadmap）

> **更新基线**：`2026-12-15`  
> **定位**：本路线图追踪 `pico-space-pro-kit` 公开仓库在 **2026 年 12 月中下旬至 2027 Q1** 的工程里程碑、CLI/MCP 能力演进、Apple 生态桥接、赛事与 Vibe Lab 开源模板以及真机验收矩阵。优先级分为 **`P0`（当前主干阻塞/高 ROI）**、**`P1`（下一迭代重点）** 与 **`P2`（中长期生态扩展）**。

---

## 一、2026-12-15 统一基线已落地里程碑（Recently Landed）

截至本轮 12 月 15 日整合，仓库已完成多条并行工程支线的收敛与文档同步：

- [x] **统一 Go `spacepro` CLI & stdio MCP 内核**：合并设备快照/对比（`device snapshot/diff`）、应用全生命周期与一键验收（`app *`）、APK 交付审计与对比（`system apk-audit/apk-compare`、`apk preflight`）、离线配方与文档检索（`recipe *`、`docs search/check-links`）、零泄漏仓库门禁（`repo audit/ship`、`redact`）、佩戴守护耐久与断线故障转移（`mac keepawake`）、以及 `xr wake-shot` / `xr soak-report` / `system smoke` / `wireless watch` 等现场验收命令。
- [x] **扩展工程质量门禁命令**：集成媒体隐私/OCR 质量门（`media *`）、三态证据台账核对（`qa *`）、Mac 连接诊断与热插拔演练（`mac connect-doctor/replug-drill`）、投屏流量化验收（`cast measure/diagnose/accept`）与真机截图防截断/伪成功守卫（`device ready/reconnect/wait`）。
- [x] **12 月中旬社区知识库与结构化坑库落地**：发布 [`COMMUNITY_INTELLIGENCE_202612.md`](COMMUNITY_INTELLIGENCE_202612.md)、[`ACCESSORIES_AND_HARDWARE_MATRIX.md`](ACCESSORIES_AND_HARDWARE_MATRIX.md)、[`ECOSYSTEM_TOOLS_AND_IDEAS.md`](ECOSYSTEM_TOOLS_AND_IDEAS.md)、[`APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md`](APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md) 与机器可读结构化坑库 [`pitfalls/registry.yaml`](pitfalls/registry.yaml)，并更新全量避坑库、商店/Vibe Lab 云构建规则与 FAQ。

---

## 二、`spacepro` CLI & MCP 演进待办

### P0 — 稳定性、防冲突与提交门禁

- [ ] **`spacepro device lock`（共享设备多 Agent 互斥租约）**
  - 背景：多终端/多 Agent 会话并发操作同一台头显时，容易发生意外 `adb reboot`、重置端口或打断正在进行的 30 分钟长测。
  - 目标：在 `~/.local/state/spacepro/device-lease.json` 实现带持有者、操作级别（`read-only`/`install`/`reboot`）与 TTL 的协作租约，自动拦截高危写操作冲突。
- [ ] **`spacepro vibelab preflight`（Vibe Lab 云构建一键本地预检）**
  - 背景：Vibe Lab 云端仅接受 GitHub 仓库 + 40 位 Commit SHA，且强制根目录 Gradle、纯离线无 Node/Python、`<100 MiB`、`arm64-v8a` 16 KB ELF、`PXRC-Package-R1001` 图标、`aapt2` 应用名一致与新鲜 APK 校验。
  - 目标：一条命令聚合全部云端硬红线，在提交前本地零误报拦截。
- [ ] **`spacepro doctor --json` 与 `mac connect-doctor --json` 联动 `docs/pitfalls/registry.yaml`**
  - 目标：诊断命中已知硬件/系统缺陷时，直接在 JSON 信封输出对应 `pitfall_ids[]`（如 `PIT-001`、`PIT-015`）与精确修复命令，打通文档坑库与可执行诊断。
- [ ] **`spacepro wireless adb-servers` 自动发现与透明路由**
  - 目标：当宿主机同时存在 `5037` 与 `5038` 等多个本地 ADB Server 时，自动定位已注册目标头显序列号的端口并在 JSON 信封显式暴露 `ADB_SERVER_SOCKET`。

### P1 — 深度诊断、热遥测与投屏自愈

- [ ] **`spacepro xr spatial-tree`（免 Root 空间容器树巡检）**
  - 利用 OS 6 `SpatialAccessibilityService` 暴露的 `SpaceAccessibilityWindowInfo`（`containerId`、`packageName`、`layerId`、`freeform`、`captionBar`），一键检测“2D 面板遮挡 MR 透视视野”与“录屏/投屏选错 displayId”问题。
- [ ] **`spacepro xr thermal-sample`（73 路热传感 + 三风扇转速 + 功耗长测采样器）**
  - 原生 Go 实现，周期采集头显 29 路 + 计算盒 44 路温度、3 颗风扇 RPM、电池电压电流与 `gfxinfo` 帧率 P95，输出 JSONL 供 30 分钟稳定长测与热降频归因。
- [ ] **`spacepro xr ota-forensics`（静默 A/B OTA 与意外重启取证）**
  - 一键只读汇总 `ro.pui.build.version`、`ro.boot.slot_suffix`、`ro.boot.bootreason`、`persist.sys.boot.reason.history`、`/sys/fs/pstore` 与 `dumpsys batterystats -c --history`，快速区分静默 OTA 切槽、低电关机、过热保护或看门狗复位。
- [ ] **`spacepro mac mic-doctor`（CoreAudio 实时峰值录测与进程归因）**
  - 统一审计 `mute` 状态、默认输入设备、PICO Connect `settings.json` 与 1 秒实采 RMS 峰值，提供 `--fix` 一键修复。
- [ ] **`spacepro cast live` / `cast keepalive` / `cast obs-clean-projectors`**
  - 为 4K HTTP-FLV 投屏提供自动重连看门狗，并一键清理 OBS 断流后遗留的无边框黑屏 `saved_projectors` 配置项。

### P2 — 局域网诊断与跨端体验扩展

- [ ] **`spacepro wireless lan-check`（头显入站 vs 出站非对称连通性探针）**
  - 自动区分“头显主动连宿主机”与“宿主机反连头显应用端口”及 mDNS 可见性，避免伴随应用陷入入站不可达陷阱。
- [ ] **`spacepro wireless flclash sync|rollback`（脱敏安全配置同步）**
  - 提供不落明文凭据的配置同步、基线备份与一键回滚，同时检查头显残留敏感订阅文件。
- [ ] **Windows 原生 `spacepro.exe` 交叉编译与 CI 实测**：将 `install.sh` 的 Windows 手动指引升级为开箱即用的 PowerShell 安装与原生测试矩阵。

---

## 三、Apple 生态与 Apple Watch 桥接路线图（Zero-Bypass）

严格遵循 Apple 官方公开 API 与安全边界（无越狱、无关闭 SIP、无安全绕过），详见 [`APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md`](APPLE_ECOSYSTEM_AND_WATCH_BRIDGE.md)：

- [ ] **`P0` `spacepro mac watch-r3-record`**：自动化记录佩戴 → `caffeinate` 生效 → Apple Watch 解锁 Mac → 摘机释放的 R3 实机定时验收证据（脱敏 JSON + Markdown 表）。
- [ ] **`P1` `spacepro mac watch-check --deep` & `mac watch-pam`**：扩展检查蓝牙/AWDL 状态、互联网共享冲突、1Password CLI/SSH Agent 存活、`/etc/pam.d/sudo_local`（`pam_tid.so` / `pam_watchid.so`）安全模板安装与回滚。
- [ ] **`P1` `spacepro mac clipboard-bridge` & `mac iphone-mirror`**：安全同步 macOS 通用剪贴板（严格丢弃 `ConcealedType` / `TransientType` 防止 1Password 密码同步至头显），并提供 iPhone 镜像窗口状态检查与快捷唤起。
- [ ] **`P1` `spacepro cross-device doctor`**：一站式只读体检 Mac Watch 解锁 + 1Password + 无线 ADB/SSH 桥 + 手柄/UVC + GazeDrop/LocalSend 局域网端口连通性。
- [ ] **`P2` 开源 watchOS 伴随 App 参考原型**：利用 `HKWorkoutSession` + SwiftUI `.handGestureShortcut(.primaryAction)`（Double Tap）+ `.digitalCrownRotation` 经 `URLSession`（遵守 Apple TN3135）连至 Mac 桥接守护，实现空间指令遥控与实时心率悬浮 HUD。

---

## 四、文档体系与社区情报共建

- [ ] **`P0` 启用 `findings/` 社区实测提交流程**：鼓励用户通过 [`findings/TEMPLATE.md`](../findings/TEMPLATE.md) 与 GitHub Issue 模板提交新固件版本实测、第三方线材/转接器/镜片实测与新发现缺陷。
- [ ] **`P1` 整理脱敏版 `Agent 工程实践手册`**：汇总多 Agent 并发开发 Space Pro 应用时的核心教训（以终端接收端证据为准、单写入者锁、防扫描器自触发、分级并发控温与真机验收闭环）。
- [ ] **`P1` 中英双语核心文档同步**：保持 `README.md` / `README.en.md`、[`FAQ.md`](FAQ.md) 与核心排障索引同步更新，并将 `docs/pitfalls/registry.yaml` 纳入 CI Schema 与链接自动校验。
- [ ] **`P2` 零基础跨平台冷启动走查（macOS / Windows WSL2 / Linux）**：定期用全新环境复测 30 秒快速开始与 AI Agent 3 行提示词，确保无漂移。

---

## 五、PICO Space Program 2026 与 Vibe Lab 开源参考模板

> **关键时间节点更新（截至 `2026-12-15`）**：
> - **金陀螺奖（2026）**：已于 `2026-12-06` 截止申报（已归档）。
> - **PICO Space Program 2026 中国区大赛**：提交截止 **`2026-12-19 09:00 UTC+8`**，初筛 `12-19` – `12-23`，北京线下决赛 **`2026-12-26`**。
> - **Global "Build with AI" — PICO Space Program（Devpost）**：提交截止 **`2027-02-01 12:00 PM PT`**。

- [ ] **`P0` 统一开源示例仓至 Vibe Lab 云构建零障碍模板**：确保独立发布仓库均满足根目录 Gradle、离线可构建、无 Node/Python 任务、`<100 MiB`、带 `vibelab.yaml`（CLI `0.1.16` 规范）、`PXRC-Package-R1001` 立体图标与 `2560×1440` 真实设备截图。
- [ ] **`P0` 补全伴随开源应用的佩戴真机 30 分钟长测与脱敏截图**：用 `spacepro xr soak-report` 与 `spacepro qa gallery build` 生成可复核证据包，并完成所有历史预改名宣传图的原创皮肤重拍（对齐 [`IP_RENAME_MAP.md`](IP_RENAME_MAP.md)）。
- [ ] **`P1` 发布 1–2 个针对“未实现空白”的开源标杆模板**：优先覆盖「原生矢量空间终端」与「多窗口工作区布局快照」。

---

## 六、真机回归验收清单（Real-Device Verification Checklist）

以下项目依赖实体硬件、即将推送的官方大版本固件或新上市配件，需在对应时间窗内完成真机闭环并回写证据：

| 验收项 | 目标时间窗 / 触发条件 | 核心验收标准 | 关联工具 / 文档 |
| :--- | :--- | :--- | :--- |
| **PICO OS `6.4.0` 众测 / 正式版回归** | `2026-12-21` 众测 / `2027-01-06` 全量 | 复核无线 ADB/SSH 兼容、Phantom Process 策略是否重置、DP-PCVR 与编码/码率开关、面捕算法升级、以及内测反馈的眼动偏移与 UI 分辨率回归。 | `spacepro device snapshot` / `device diff` |
| **官方 PICO 互联扩展坞（零售版）实测** | `2027-01` 初零售发货 | 对比工程坞遗留的 Mac HDMI 4K30 EDID 问题、65W→0W 供电跌落与 USB 断联、3×4K90 桌面稳定性、DP-PCVR 帧步调及 PS5/Switch 2 切源延迟。 | `spacepro xr dock-status` · [`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md) |
| **Apple Watch + `wear-guard` R3 定时实机闭环** | 本机佩戴头显 + 拔线测试窗 | 完整采集 10 分钟以上佩戴 → Watch 解锁 Mac → 拔掉 USB-C 故障转移至 `127.0.0.1:15555` → 摘机释放 `caffeinate` 的时间戳证据。 | [`MAC_WATCH_1PASSWORD_UNLOCK.md`](MAC_WATCH_1PASSWORD_UNLOCK.md) §5.5 |
| **Switch 2 / PS5 / Xbox 第三方适配器回归矩阵** | 持续收集社区样本 | 核验官方指南推荐线材在最新固件下的 4K60/4K90/HDR 表现、Xbox Series X 兼容性与发热稳定性。 | [`ACCESSORIES_AND_HARDWARE_MATRIX.md`](ACCESSORIES_AND_HARDWARE_MATRIX.md) |
| **纯断网冷测矩阵（S1 / S2 / S3）** | 30–45 分钟离线测试窗 | 补齐 [`OFFLINE_OS6_MATRIX.md`](OFFLINE_OS6_MATRIX.md) 中全部 `待冷测` 单元格的飞行模式 + 冷重启真机结果。 | [`OFFLINE_OS6_MATRIX.md`](OFFLINE_OS6_MATRIX.md) |
| **整机重启后免线恢复实机复核** | 设备冷重启测试窗 | 复验 Layer 2 无线调试配对或 3 秒 USB 引导恢复 `spacepro-sshd` + `tailcat` + 8 路反向隧道的完整耗时与零 `UsbFfs` 回归。 | `spacepro wireless doctor` · [`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md) |
