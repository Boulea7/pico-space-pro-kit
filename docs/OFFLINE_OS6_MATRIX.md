# PICO OS 6 断网系统能力矩阵 / Offline OS6 Capability Matrix

> 任务：迭代待办 **T54**（分区 E，对应需求编号 G12）。
> 设备基线：零售量产锁机版 **PICO Space Pro**（`B3110` / Qualcomm `SM8850P` / PICO OS `6.3.0` / Android 16，中国大陆零售版 GMS-Free）。文档核对时点：2026-12-04。
> 配套深文：端侧 AI 与无路由传输的完整工作流见 [`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)，硬件基准与模型包见 [`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md)，294 项系统 App Functions 清单见 [`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md)。

## 0. 怎么读这张矩阵

**三个断网场景**（与泳道缺口分析 P22 的三场景一致）：

| 场景 | 网络状态 | 典型环境 |
| --- | --- | --- |
| **S1 断外网留 LAN** | 头显与 Mac/PC 在同一局域网，路由器/热点在线但无公网出口 | 酒店、会议室、涉密内网、现场演示 |
| **S2 飞行模式断 LAN** | 头显开启飞行模式，Wi-Fi/蓝牙以外的射频全关；仅 USB-C 连接主机 | 航班、高铁、电磁静音实验室 |
| **S3 仅 USB + 重启冷测** | S2 状态下完整重启头显后再验收 | 检验重启后服务自启与零网自愈（已知 `/data/local/tmp` 守护不自启，见 [`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §2.6） |

**证据等级**：

- **实测**：本仓文档、CLI 回执或 2026-12-03/04 真机验收记录支撑（脱敏摘要在本机私有验收证据包，内部细节见私有笔记；公开口径只写结论）。
- **代码**：仓内命令、域包或测试存在（FakeRunner/单测覆盖），但断网三场景尚未在真机冷态逐项复验。
- **文档**：来自官方文档、公开商店页或真机导出的 App Functions 只读目录。
- **待冷测**：必须在 S1/S2/S3 由用户时间窗执行飞行模式切换与重启后才能勾选（对应 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md) 八步流水线，属 U3 真机事项；Agent 只做只读采集与 dry-run）。

**状态词**：`可用`（断网下可完成核心任务）· `降级`（功能受限或需预先缓存/有线替代）· `云端依赖`（断网不可用或仅余缓存）· `待冷测`（证据不足，不得在对外材料写死）。

## 1. 总矩阵

### 1.1 商店与分发 / Store & distribution

| 能力项 | 依据 | S1 | S2 | S3 | 说明与复验入口 |
| --- | --- | :---: | :---: | :---: | --- |
| PICO 商店浏览/搜索/详情/排行榜/评论（`com.picovr.store` 31 项中的导航与只读类） | 文档（[`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md) §`com.picovr.store`；[`OS6_APP_EXPLORATIONS.md`](OS6_APP_EXPLORATIONS.md) 商店普查） | 云端依赖 | 云端依赖 | 云端依赖 | 商店页面与商品数据走公网；断网后具体是缓存页还是错误页**待冷测**，不得承诺离线浏览。 |
| 商店下载/购买/安装/更新、心愿单、订单/支付/优惠券/订阅页 | 文档（`pico_store.download/install/buy/update_all_apps/view_my_*` 等） | 云端依赖 | 云端依赖 | 云端依赖 | 购买与下载状态机需要商店账号与公网；`buy` 动作只打开详情页、不点击付费。 |
| 已安装应用与应用库（`app_library_open` 等） | 文档 + 实测 | 可用 | 可用 | 可用 | 本地已装应用不依赖商店；重启后仍在（Android 包持久化）。 |
| 本地 APK / Split-APK 离线侧载 | 代码 + 实测（`spacepro offline sideload`，含 16 KB ELF 预检与单测；DeoVR 等真机安装读回记录见 [`OS6_APP_EXPLORATIONS.md`](OS6_APP_EXPLORATIONS.md)） | 可用 | 可用 | 可用 | S2/S3 走 USB adb；`spacepro offline sideload ./app.apk --grant-permissions` 或传 split 目录；安装后用 `spacepro system verify-apk` 读回 SHA 与启动入口。 |
| 系统 OTA 查询/下载/安装（`com.picovr.updatesystem` 3 项） | 文档 | 云端依赖 | 云端依赖 | 降级 | 在线检测与下载需网络；函数说明指出「已下载并校验的更新包可触发安装」，故预先下载的 OTA 包在断网下可安装（**待冷测**确认入口与校验）。 |
| Vibe Lab / `pico-release-cli` 提审与商店发布 | 文档（[`DISTRIBUTION_AND_STORE.md`](DISTRIBUTION_AND_STORE.md)） | 云端依赖 | 云端依赖 | 云端依赖 | 开发/发布期工具链，不属于断网演示能力；T04/T60 等 CI 与模板任务不改变这一边界。 |

### 1.2 助手与语音 / Assistant & voice

| 能力项 | 依据 | S1 | S2 | S3 | 说明与复验入口 |
| --- | --- | :---: | :---: | :---: | --- |
| PICO Assistant 系统控制（`com.pico.assistant` 104 项：音量、开关应用、媒体播放/暂停、剪贴板、空间窗口、无障碍自动化） | 文档（[`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md) §`com.pico.assistant`）+ 代码（B 区 T38/T52 高层命令与只读门禁在途） | 降级 | 待冷测 | 待冷测 | 系统控制类动作经系统服务/跨应用 IPC，理论上不依赖公网；但 104 项中哪些在飞行模式仍可执行、VUI 入口是否要求联网，需冷测逐项记录。只读 MCP 下写动作拦截由 T38 固化。 |
| Assistant 云端语音理解 / 问答 / 云 VUI | 文档（目录含 VUI 自动化函数，但端云分流未公开） | 云端依赖 | 云端依赖 | 云端依赖 | 结论前不写死「离线助手」口径（与 V6 面部追踪口径同理）；冷测时用固定指令（音量、打开应用）区分本地指令与云端问答。 |
| 端侧离线语音全栈（HoloVoice：`sherpa-onnx v2.0.3` + Zipformer ASR + SenseVoice + CAM++ 声纹 + `HY-MT1.5-1.8B` 翻译 + 离线 TTS） | 实测（[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) §3；2026-12-03/04 离线验收记录，私有证据包） | 可用 | 可用 | 降级 | 模型须登机前推到内部 UFS（应用 `Android/data` 目录或 `/data/local/tmp` 模型目录）；S3 重启后应用内模型随应用可用，`/data/local/tmp` 下的临时服务不自启（§2.6 坑），需重新拉起或等 T41 自启方案。 |
| 系统输入法与离线语音输入 | 待冷测 | 待冷测 | 待冷测 | 待冷测 | 国行固件自带输入法的离线词库/语音引擎未在本仓取证；冷测时记录键盘输入与语音听写是否报错。 |
| `spacepro` 自身 CLI / MCP / 文档技能 | 代码 + 测试（Go 全量 race 测试基线绿） | 可用 | 可用 | 可用 | 纯本地二进制与 stdio MCP，无遥测；无设备时 `spacepro doctor --json`、`spacepro schema --json`、`mcp tools --json` 均可运行。 |

### 1.3 云数据、账号内容与本地媒体 / Cloud data, account content & local media

| 能力项 | 依据 | S1 | S2 | S3 | 说明与复验入口 |
| --- | --- | :---: | :---: | :---: | --- |
| PICO 账号登录 / 开发者账号 / 云存档与设置同步 | 文档 + 待冷测 | 云端依赖 | 云端依赖 | 云端依赖 | 登录与同步需公网；已登录会话的缓存有效期、购买/授权周期性校验未取证，冷测记录商店与账号页表现。 |
| 开发者模式 + USB 调试 + adb 授权 | 文档 + 实测（[`AGENT_ONBOARDING_PLAYBOOK.md`](AGENT_ONBOARDING_PLAYBOOK.md) §2） | 可用 | 可用 | 可用 | 开启开发者模式只需在「关于本机」连点软件版本号 7 次，不要求登录账号；USB 调试授权框首次需物理点允许，「一律允许」后重启保留（**S3 复验**授权是否仍在）。 |
| PICO TV 点播/直播/搜索/2D 转 3D（`com.ss.android.picotv` 18 项） | 文档（[`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md) §PicoTV） | 云端依赖 | 云端依赖 | 云端依赖 | 版权点播、Aweme 视频/直播与搜索均为在线内容；`open_mono2stereo` 只作用于受支持的在线播放上下文。 |
| PICO 本地播放器（`com.picoxr.videoplayer` 11 项：本地/USB/NAS、字幕音轨、场景控制） | 文档 + 实测（[`OS6_APP_EXPLORATIONS.md`](OS6_APP_EXPLORATIONS.md)；[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) §5.2） | 可用 | 可用 | 可用 | 本地与 USB/exFAT SSD 媒体三场景可用；NAS（SMB/WebDAV）仅 S1 或 USB-C NCM/网卡直连时可用。 |
| 造梦空间 Dreams（`com.ss.android.dreams` 7 项：播放、同款创作预填、收藏点赞） | 文档 | 降级 | 待冷测 | 待冷测 | 社区/创作/点赞为云端能力；已缓存作品能否离线播放需冷测。 |
| PICO 浏览器（`com.picoxr.browser` 77 项）访问公网 | 文档 | 云端依赖 | 云端依赖 | 云端依赖 | 断网时公网页面不可达；浏览器本身与多窗口管理可用。 |
| 浏览器访问回环/局域网服务（code-server、Jellyfin、伴侣应用端口） | 代码 + 实测（`spacepro offline tunnel --profile all --mode adb`；[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) §4/§5.3） | 可用 | 可用 | 可用 | USB adb reverse 把 Mac 侧 `127.0.0.1` 端口映射进头显，S2/S3 不依赖 Wi-Fi；S3 重启后需重新建立隧道（`offline tunnel` 幂等）。 |
| 离线影音库 Jellyfin / WebDAV / SMB3 / 直插 exFAT SSD | 实测基线（[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md) §5.2） | 可用 | 降级 | 可用 | Jellyfin/WebDAV/SMB 经 LAN 或 USB 隧道；RTL9210B 类 exFAT SSD 直插头显利用内核 `CONFIG_EXFAT_FS=y`，三场景均可。Plex 强依赖 `plex.tv` 鉴权，断网易卡登录墙。 |
| Mac 侧伴侣栈（OpenLark、Persona、Buffin、NetSight、HoloVoice、GazeDrop）经回环访问 | 代码 + 实测（`offline tunnel` 六 profile；架构图 8 条回环隧道） | 可用 | 可用 | 降级 | XR 端到 Mac 回环链路断网可用；其中依赖公网的业务数据（如飞书消息新鲜度、云端模型下载）由 Mac 侧网络决定，不属于头显断网能力。 |

### 1.4 投屏、串流与传输 / Casting, streaming & transport

| 能力项 | 依据 | S1 | S2 | S3 | 说明与复验入口 |
| --- | --- | :---: | :---: | :---: | --- |
| PICO Connect 官方多屏/PCVR（`com.picovr.picostreamassistant` 7 项；最多三块桌面） | 实测 + 文档（[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)；[`MAC_THREE_DISPLAY_FIELD_REPORT.md`](MAC_THREE_DISPLAY_FIELD_REPORT.md)；[`OS6_APP_EXPLORATIONS.md`](OS6_APP_EXPLORATIONS.md)） | 可用 | 降级 | 待冷测 | S1 走同 LAN 5 GHz 或 USB 有线（PICO Connect USB 模式标称 1000 Mbps，见离线文档 §5.3）；S2 飞行模式下无线 Wi-Fi 串流不可用，USB 有线路径可用；S3 重启后重插、授权与登录态需复验。第三屏分配上限是独立系统缺陷（`BUG-2026-001`，官方跟进中）。 |
| Kit 4K HTTP-FLV 投屏 / `cast sample-check` / `cast flv-check` / spatial-cast / scrcpy | 代码 + 实测（[`CAST_SAMPLE_CHECK.md`](CAST_SAMPLE_CHECK.md)；[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §3.8 FLV 断流） | 可用 | 可用 | 可用 | 链路为本地 HTTP/ADB；S2/S3 经 USB。FLV 可能出现 HTTP 200 静帧/断流，检测链含 `cast flv-check --idle-url` 与 `cast sample-check --require-audio`。 |
| 无线调试 TLS + mDNS（四层桥 Layer 4） | 实测 + 文档（[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)） | 可用 | 云端依赖 | 云端依赖 | 依赖 Wi-Fi；飞行模式关闭后 mDNS/无线端口归零。USB 调试（adb）不受影响。 |
| `spacepro-sshd`（:2222，RFC 4254 `ssh -R`）与 tailcat 回环 | 代码 + 实测（[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)；[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md) §2.6/§2.7） | 可用 | 降级 | 降级 | tailcat 为 LAN UDP 回环（S1）；S2/S3 改用 USB adb forward/reverse 或 USB-C NCM/AX88179 直连（内核配置实测见离线文档 §1/§4）。重启后 `/data/local/tmp` 的 sshd 不自启、无线端口归零，需重新 bootstrap；自启脚本链由 F 区 T41 交付，当前按 §2.6 手工恢复。 |
| USB-C ADB Forward/Reverse（`offline tunnel --mode adb`） | 代码 + 实测 | 可用 | 可用 | 可用 | 三场景首选零配置通道，延迟约 1–2 ms；注意 `UsbFfs` Reverse 覆盖坑（拔线后反向隧道蒸发，见坑库 §2.1）。 |
| USB-C NCM / 双 AX88179 千兆直连 | 实测（内核配置 `CONFIG_USB_CONFIGFS_NCM=y`、`CONFIG_USB_NET_AX88179_178A=m`） | 可用 | 可用 | 待冷测 | 完整 L2/L3 与 mDNS/SMB 可用；锁机固件若隐藏 USB 共享 UI，`svc usb setFunctions ncm` 权限需真机验证。 |

### 1.5 账号、开发者链路与外部服务 / Account, developer chain & external services

| 能力项 | 依据 | S1 | S2 | S3 | 说明与复验入口 |
| --- | --- | :---: | :---: | :---: | --- |
| `spacepro` 设备诊断/编排命令（doctor、system、xr、wireless、cast、offline 等） | 代码 + 测试（`go test -race ./...` 基线全绿；FakeRunner 不调真机） | 可用 | 可用 | 可用 | 所有设备交互经 adb/本地传输；写命令有确认门与只读 MCP 门禁。 |
| 官方 `@picoxr/pico-cli` 适配 | 文档 + 在途（B 区 T36 适配层） | 降级 | 降级 | 待冷测 | 已安装时其设备子命令经 adb 本地工作；PATH/版本探测与安装引导在 T36 交付；npm 安装/升级需要公网。 |
| 官方反馈/工单链（`com.bytedance.os.feedback` 7 项 + T44 命令链） | 文档 + 在途（B 区 T44；模板见 [`BUG_REPORT_TEMPLATE.md`](BUG_REPORT_TEMPLATE.md)） | 云端依赖 | 云端依赖 | 云端依赖 | 报告生成与脱敏预览可离线完成；真实提交需网络与用户显式授权。台账见 [`BUG_REPORTS.md`](BUG_REPORTS.md)。 |
| 赛事报名、商店提审、GitHub/Release 等外部写操作 | 流程文档（[`CONTESTS_AND_AWARDS.md`](CONTESTS_AND_AWARDS.md)） | 云端依赖 | 云端依赖 | 云端依赖 | 全部由用户本人在联网窗口完成（U2/U8）；Agent 只准备材料。 |

### 1.6 空间感知、锚点与外设 / Spatial sensing, anchors & peripherals

| 能力项 | 依据 | S1 | S2 | S3 | 说明与复验入口 |
| --- | --- | :---: | :---: | :---: | --- |
| 6DoF SLAM、裸手追踪、空间网格/dToF、VST 透视 | 实测基线 + 文档（[`BUILTIN_TOOLS_AND_ARCHITECTURE.md`](BUILTIN_TOOLS_AND_ARCHITECTURE.md)；[`OS6_APP_EXPLORATIONS.md`](OS6_APP_EXPLORATIONS.md)） | 可用 | 可用 | 可用 | 感知管线在 PICO Luna/端侧运行，不依赖网络；Travel Mode 抑制交通工具 IMU 漂移；全黑机舱需 850/940 nm IR 补光（离线文档 §5.4）。 |
| 本地空间锚点保存/重定位与三点标定（Tracing Table、Perspective Postcards、Point Ruler） | 代码 + 文档（各示例 README；[`OS6_APP_EXPLORATIONS.md`](OS6_APP_EXPLORATIONS.md) 四个可复现项目） | 可用 | 可用 | 待冷测 | 标定数据与锚点在设备本地；「离开后返回重新定位」的佩戴精度属 U3 真机验收；B 区 T46 `xr anchors` 将提供锚点 list/export/重定位 fixture 测试。 |
| 跨设备/共享锚点、云房间、多人空间同步 | 文档（官方 Spatial SDK 锚点能力）+ 在途 T46 | 降级 | 云端依赖 | 云端依赖 | 共享语义与云同步通常需要网络/账号；断网下仅本地锚点可靠，结论待冷测。 |
| GazeDrop 局域网发现与互传（NSD/mDNS、四符号配对、`.agctx.json`） | 代码 + 实测（[`README.md`](../README.md) 生态表；`internal/gazedrop`） | 可用 | 降级 | 待冷测 | S1 同 LAN 可用，但存在 AP 隔离/绑定接口导致不可达的已知排查项（泳道 GAPS P25，归并后见 `docs/handoff/`）；S2/S3 经 `offline tunnel` 回环端口可用；配对与双端收发的佩戴/真机回归属 U3。 |
| PICO Motion Tracker / 手柄 6DoF / HyperSense 触觉 | 文档 + 在途（[`CONTROLLERS_AND_TRACKERS.md`](CONTROLLERS_AND_TRACKERS.md)；C 区 T27、B 区 T47） | 可用 | 可用 | 待冷测 | 蓝牙/本地链路不依赖公网；配对、5 秒校准、24 关节流与磁干扰预警需硬件窗口实测（硬件已到货，零实测）。 |
| 蓝牙外设（`com.obric.cae` 2 项：蓝牙连接/断开）、PS/Switch/Xbox 手柄兼容 | 文档（[`PLAYSTATION_AND_BEYOND_VISION.md`](PLAYSTATION_AND_BEYOND_VISION.md)；[`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md)） | 可用 | 可用 | 待冷测 | 蓝牙为本地链路；内核 USB HID 标识符（`CONFIG_HID_NINTENDO`、VID `057e`）属 IP 映射 C 类必须保留的技术标识。 |

## 2. 冷测执行 Runbook（S1/S2/S3，用户时间窗）

> 以下步骤只做只读采集与本地冒烟；飞行模式切换、整机重启、佩戴勾选与账号操作由用户本人执行（U3）。建议与 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md) 的八步流水线合并为一个 30–45 分钟窗口。Agent 可驱动命令、归档脱敏回执，但不代勾结论。

### 2.1 联网基线（冷测前 10 分钟）

```bash
spacepro offline probe --json            # airgap_ready、内存/UFS/FastRPC/OpenCL/NCM/AX88179/exFAT/UVC/GMS
spacepro doctor --json                   # 设备、传输、守护与工具链状态
adb devices -l                           # 记录 transport（序列号在归档时按 RedactValue 脱敏）
spacepro mcp tools --json | head        # 计数真值（与 docs/MCP_TOOL_COUNTS.md 核对）
```

同时确认离线模型已在头显内部 UFS（HoloVoice 五件套）、待侧载 APK/split 目录在主机就绪、`store/` 与证据目录可写。

### 2.2 S1 — 断外网留 LAN

1. 路由器/热点保持 LAN 与 Wi-Fi，断开公网出口（或主机防火墙阻断外网）。
2. 跑 §1 矩阵 S1 列冒烟：商店首页与搜索（记录错误形态）、PICO TV 在线内容（预期失败形态）、浏览器公网（预期不可达）与回环隧道页、PICO Connect 串流一帧、`cast sample-check` 一段、HoloVoice 一句中/英字幕、Tracing Table 三点标定或 Echo Garden 一局。
3. 采集：`spacepro offline probe --json`、`spacepro wireless status --json`、`adb shell dumpsys connectivity` 摘要（脱敏）、各冒烟项截图。

### 2.3 S2 — 飞行模式断 LAN（不重启）

1. 头显开启飞行模式；USB-C 连接主机并确认 `adb devices` 在线（USB 调试授权仍有效）。
2. `spacepro offline tunnel --profile all --mode adb` 后 `spacepro offline tunnel --list` 核对端口。
3. 重复 S1 的本地项：回环浏览器页（code-server/Jellyfin/伴侣端口）、`offline sideload` 一个测试 APK（或 `system verify-apk`）、`cast sample-check`、HoloVoice 离线句、空间示例一局、Assistant 本地系统指令（音量/打开应用）各一次。
4. 记录商店/账号/Assistant 云功能的实际提示；对每个「待冷测」格给出实测状态与证据文件名。

### 2.4 S3 — 飞行模式 + 重启冷测

1. 在飞行模式下完整重启头显（用户操作），等待系统起来后重新插 USB。
2. 只读检查自启：`adb shell ps -A | grep -E 'spacepro|sshd|tailcat'`（输出含设备信息时归档前脱敏）、`spacepro wireless status --json`、`adb devices`。
3. 记录：USB 调试授权是否保留、5555/2222 端口是否归零、`/data/local/tmp` 守护是否存活（预期不自启，对应坑库 §2.6 与 T41）、手动恢复隧道与 sshd 所需命令与耗时。
4. 重跑 S2 冒烟子集（隧道、侧载核验、投屏一帧、离线语音一句）。
5. 按 [`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md) §5.2 写 `report.json`（场景字段建议用 `offline_matrix: S1|S2|S3`），媒体与 JSON 经 `scripts/zero-leak-audit.sh` 同款脱敏后入证据目录；私有原始证据位置见私有笔记。
6. 把矩阵中被实测改变的状态格回写本文件（把 `待冷测` 改为 `可用/降级/云端依赖` 并加日期与证据链接），结论同步到 [`BUG_REPORTS.md`](BUG_REPORTS.md) 或坑库（若发现新缺陷）。

### 2.5 可选自动化采集器（跨区交接）

矩阵的只读采集可由 F 区在 `scripts/` 下提供 `scripts/offline-system-check.sh`（默认 dry-run、FakeRunner 夹具测试、输出 JSON+Markdown，字段对齐本矩阵的场景/能力/状态/证据）；E 区已在 [`docs/iterate/contracts/E-T54-offline-matrix-cold-test.md`](iterate/contracts/E-T54-offline-matrix-cold-test.md) 写明接口约定。该脚本不阻塞 T54 文档交付；三场景真机执行仍属用户时间窗。

## 3. 结论口径（当前可对外说什么）

- **可以明确承诺**：本套件的 CLI/MCP、USB/回环传输、离线侧载与 APK 核验、端侧语音/翻译栈（模型预缓存后）、本地媒体播放（本地/USB/局域网）、空间感知与本地锚点示例、本地投屏链路，在断网下按上述场景可用或有明确有线替代。
- **只能说「设计上本地、待冷测确认」**：PICO Assistant 104 项系统控制在飞行模式的逐项表现、账号会话缓存与授权校验时长、Dreams 缓存内容、共享锚点、蓝牙外设重启后状态。
- **必须明确是云端依赖**：PICO 商店浏览/购买/下载、PICO TV 在线点播/直播、账号登录与云同步、浏览器公网、OTA 在线检测、反馈与提交链路。
- 任何对外材料（README、商店文案、赛事报告）在 S1/S2/S3 冷测证据归档前，不得把「断网全功能可用」写死；本矩阵每格状态以冷测回执为准并回写。

## 4. 延伸阅读

- 纯离线端侧 AI、内存红线与无路由传输矩阵：[`OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)
- 真机离线基准与模型包 SHA 流程：[`SM8850P_OFFLINE_BENCHMARKS.md`](SM8850P_OFFLINE_BENCHMARKS.md)
- 294 项系统 App Functions 与安全分级：[`APP_FUNCTIONS_CATALOG.md`](APP_FUNCTIONS_CATALOG.md)
- 国区商店普查与四个可复现离线项目：[`OS6_APP_EXPLORATIONS.md`](OS6_APP_EXPLORATIONS.md)
- 重启后临时服务不自启、FLV 断流等强坑：[`PITFALLS_AND_HARDWARE_BUGS.md`](PITFALLS_AND_HARDWARE_BUGS.md)
- 无线四层桥与诊断：[`WIRELESS_AND_NETWORKING.md`](WIRELESS_AND_NETWORKING.md)
- 设备验收八步与 `report.json` 契约：[`DEVICE_ACCEPTANCE_SPEC.md`](DEVICE_ACCEPTANCE_SPEC.md)
