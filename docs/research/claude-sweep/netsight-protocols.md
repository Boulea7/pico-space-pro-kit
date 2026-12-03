# NetSight 协议纵深调研：「看一眼就 hack 设备」的局域网协议可行性、视觉对位方法与开源资产

> 调研 lane：`claude-sweep/netsight-protocols` ｜ 成文日期：**2026-12-04（北京时间）**
> 主题：PICO Space Pro（B3110 / SM8850P / PICO OS 6 / Android 16）上「看一眼就控制设备」所需的局域网协议栈——Home Assistant REST/WebSocket、米家 miio/MiOT、Matter、DLNA/UPnP、Chromecast/Cast、AirPlay 接收、ONVIF/RTSP、VNC/RDP、BLE 广播——以及用摄像头/视觉识别屏幕与设备并和局域网设备对应的方法、可复用开源项目。
> 证据分级：**【官方文档】** 协议/平台官方文档；**【开源仓库】** 代码与 README（star/许可证为 2026-12-04 GitHub API 快照）；**【学术】** 论文；**【本仓取证】** 对 `Boulea7/netsight-mr`、`Boulea7/pico-space-pro-kit` 本地代码的只读核对；**【社区】** 论坛/社交讨论。
> 与既有文档分工：NetSight 内部代码现状与路线 C 决策已由 `docs/handoff/NETSIGHT_DIRECTION.md` 完整取证（本报告只引用其结论，不重复行号审计）；IoT 点子清单见 `docs/research/claude-brainstorm/iot-hack.md`；极客湾 CyberDeck 逐帧取证见 `docs/research/claude-sweep/geekerwan.md`；PICO 官方 SDK/相机/权限矩阵见 `docs/research/claude-sweep/pico-official-dev.md`。**本报告补充的是外部协议坐标、2026 年生态变化、开源项目地图与视觉对位方法论。**
> 合规边界：只讨论用户自有/已授权局域网设备；不含任何凭据、内网地址、个人信息；所有写操作仍受 NetSight actions 白名单 + scope + Hold-to-Breach + 审计框架约束。

---

## 结论速览

1. **协议层没有不可逾越的障碍，且 NetSight 桥已经走完大半。** `netdeck-bridge` 现有五个发现引擎（ARP/OUI、mDNS/DNS-SD、SSDP、ONVIF WS-Discovery、有界 TCP 扫描）与 12 个接线适配器（HA、Matter、miio、ONVIF、CastV2、webOS、Tizen、AirPlay、macOS Host、SSH、ADB、WOL），关键端口常量与本报告外部来源一致：miIO UDP `54321`（`bridge/internal/adapters/miio.go:24`【本仓取证】）、ONVIF `239.255.255.250:3702`（`onvif_disc.go:15`）、SSDP `239.255.255.250:1900`（`ssdp.go:18`）、Matter 服务 `:5580/ws`（`adapters/matter.go:20`）、CastV2 `8009`（`discovery/scanner.go:526` 注释明确「LAN 直连无需配对 PIN」）。**最大缺口是 DLNA/UPnP 控制面、Matter 服务器换代验证、AirPlay/Cast 接收角色、VNC/RDP 屏幕四类。**
2. **Home Assistant 是性价比最高的统一控制面，应作为 NetSight 的「协议适配器的适配器」。** 其 WebSocket API 在 `/api/websocket`，JSON 信封 `{id,type,...}`，先收 `auth_required` 再发 `auth`（Long-Lived Access Token），核心命令 `get_states`、`call_service`（`domain/service` + `target.entity_id`）、`subscribe_events`（`state_changed`）、`subscribe_entities`（压缩增量 `a/c/r`）；REST 在 `:8123/api/`，`POST /api/services/<domain>/<service>` 与 `GET /api/camera_proxy/<entity_id>` 可覆盖绝大多数控制与快照需求【官方文档，来源 S1/S2】。HA 文档示例版本已到 `2026.10/2026.12`，说明该 API 仍是当前主线。
3. **米家路线要分两代看。**  legacy miIO 是 UDP 54321 上的 AES-128-CBC + 16 字节（32 hex）token 协议，token 获取在新版米家 App 上越来越难，python-miio 官方文档现在首推 `miiocli cloud` 云端获取，旧的日志/备份/root 提取法标注为历史方法【官方文档 S3/S4】；新设备主力是 **MIoT-Spec V2**（`siid/piid/aiid` 模型），最完整的开源参考是 `al-one/hass-xiaomi-miot`（6,285 star，Apache-2.0，支持 Wi-Fi/BLE/ZigBee、账号集成与本地/云模式）【开源仓库 S7】。NetSight 自写的 Go miIO 加密实现是标准算法的 clean-room 实现，不受 python-miio GPL-3.0 传染；但**不要把 python-miio 代码拷进商业闭源产物**。
4. **Matter 生态在 2026 年发生服务器换代，NetSight 的 Matter 适配器恰好踩在兼容点上。** `home-assistant-libs/python-matter-server` 已于 **2026-06-23 归档**，终版 8.1.2，继任者是 `matter-js/matterjs-server`（Apache-2.0，450 star，2026-12-03 仍在推送），README 明确是「drop-in replacement」且「aims to be API-compatible」，默认地址仍是 `http://localhost:5580`、WS 路径 `/ws`【开源仓库 S9/S10】——NetSight `matter.go` 现有的 `start_listening/device_command/read_attribute` 路径大概率可直接对接，但必须实测差异（Node ID 范围、订阅跟踪、OTA 要求有变化）。协议侧 **Matter 1.5（2025-11-20）首次加入摄像头**：WebRTC 音视频流、双向语音、STUN/TURN 本地/远程、多流、PTZ、检测/隐私区、TCP 大消息传输；**1.5.1（2026-03-31）** 加多流会话、HEIC 快照、HLS/DASH(CMAF) 录像上传；HA 2026.12 文档要求 Matter 1.5+ 摄像头配 Matter Server app 9.3.0+ 或 matterjs-server 1.5.0+【官方/联盟 S11/S12/S13】。
5. **DLNA/UPnP 是「发现已通、控制缺失」的典型，补齐成本最低。** NetSight 的 SSDP 引擎已能解析设备描述 XML；控制面只需新增 SOAP `AVTransport`（SetAVTransportURI/Play/Pause/Stop/Seek）与 `RenderingControl`（Volume/Mute）调用 + GENA 事件订阅。可直接参考 HA `dlna_dmr` 集成底层的 `StevenLooman/async_upnp_client`（Apache-2.0，2026-12-01 仍活跃）或 Go 生态 `huin/goupnp`（BSD-2，465 star）【官方文档 S14；开源仓库 S15/S16】。HA 的 DLNA 集成支持播放/暂停/停止/音量/上下首，但文档动作清单里**没有 seek**，且三星等渲染器对媒体源很挑剔（建议 HTTP+IP+MiniDLNA 源）——这些都是适配器要做能力探测的原因。
6. **Chromecast 「控制端」成熟、「接收端」可做实验。** 控制侧 `home-assistant-libs/pychromecast`（MIT，2,712 star，2026-11-30 推送）用 zeroconf 浏览 `_googlecast._tcp.local`、连 `host:8009` 的 Cast API v2 protobuf 通道，基础播放控制无需 PIN【开源仓库 S17】，与 NetSight 现有 CastV2 适配器一致。反向让 Mac/桥变成 Cast 接收端有两条路：Rust 写的 `yukarikaname/openchromecast`（MIT，2026-11-14 推送）实现 fling 接收（mDNS + 8009 TLS + RSA deviceauth + LOAD/PLAY/SEEK；完整协议路径经 pychromecast 端到端验证、VLC for Android 仅音频链路验证，其视频投射路径作者 README 标注未实测；Stock YouTube 受证书校验阻挡）；Google 官方 `openscreen` 的 `cast/standalone_receiver` 是镜像/remoting 接收（控制口 8010 + UDP 2344）【开源仓库 S18/S19】。
7. **AirPlay 接收端开源方案成熟，但 GPL 许可证要求进程隔离。** 活跃维护的 `FDH2/UxPlay`（GPL-3.0，3,425 star，2026-11-28 推送，README 载 v1.73.6 / 2026-03）把 Linux/macOS 变成 AirPlay 镜像服务器：Bonjour/mDNS 宣告、H.264 镜像 + AAC、ALAC 音频、可选四位 PIN/密码/客户端白名单、收到的媒体解密后交 GStreamer 渲染，DRM 内容不可解【开源仓库 S20】；音频-only 的 `mikebrady/shairport-sync`（9,067 star，2026-12-01 推送，支持 AirPlay 2）更轻；`FD-/RPiPlay`（5,232 star）停在 2023-04。**在 macOS 桥主机上跑 UxPlay/shairport-sync，就能让 iPhone/iPad 把画面或音乐投进 NetSight 空间体系**；GPL 代码只能作为独立 sidecar 进程调用，不能拷进 PICO APK 或闭源桥。
8. **摄像头与屏幕两条视频/桌面链路都有强开源底座。** 摄像头：ONVIF Profile S（v1.3）覆盖基础视频流 + PTZ/音频/组播，Profile S 产品符合性提交将于 **2027-03-31 截止**（ONVIF 正转向 Profile T 等新 profile）【官方 S23】；`AlexxIT/go2rtc`（MIT，14,797 star，2026-12-03 推送）是 RTSP/RTMP/HTTP-FLV/WebRTC/MSE/HLS/MP4/MJPEG/HomeKit 万能网关，`blakeblackshear/frigate`（MIT，38,198 star）做本地目标检测 NVR【开源仓库 S26/S27】。桌面：`novnc/noVNC`（MPL-2.0，14,270 star）是浏览器 RFB/VNC 客户端，经 `novnc/websockify`（LGPL-3.0）把 WebSocket 转 TCP VNC；`FreeRDP`（Apache-2.0，14,100）、`xrdp`（Apache-2.0，6,799）、`apache/guacamole-server`（Apache-2.0，4,068）提供 RDP/网关；`rustdesk/rustdesk`（133,033 star）虽强但是 **AGPL-3.0**，只能独立使用/自托管，不能并入商业闭源产物【开源仓库 S28–S34】。安卓大屏继续走 kit 已有的 scrcpy/ADB（`internal/cast`、`internal/adb`），VNC/RDP 补 Windows/Linux 工作站与服务器。
9. **BLE 广播适合做「身份邻近与消歧」，不适合做精确坐标。** Android 12+ 扫描 BLE 必须运行时申请 `BLUETOOTH_SCAN`/`BLUETOOTH_CONNECT`；声明 `neverForLocation` 可免定位权限但**会过滤掉部分信标**；若用 RSSI 推导位置则仍需 `ACCESS_FINE_LOCATION`【官方文档 S35】。格式上：iBeacon 用 UUID/Major/Minor + RSSI 做粗距离/在场（HA iBeacon Tracker 明确距离只是 near/far 级、需 1m 校准、随机 MAC 会合并）【官方 S37】；米家 MiBeacon（服务数据 UUID `0xFE95`）v2/v3 用 12 字节 key 做无认证 AES、v4/v5 用 16 字节 bindkey 做认证 AES，HA `xiaomi_ble` 被动监听广播、支持云端导入 bindkey，但**不支持 BLE Mesh**【官方 S36】。PICO Space Pro 系统特性含 `android.hardware.bluetooth_le.channel_sounding`（BLE 信道探测），但第三方 App API 与 PICO OS 6 开放情况未验证（见 `NETSIGHT_DIRECTION.md` §2.4）。
10. **「用视觉认出设备并对应到局域网实体」在学术和产品上的共识是：确定性标记/几何锚点 + 一次人工确认是近期唯一可靠闭环；端侧任意设备识别只能做候选增强。** 三篇学术工作给出方法谱系：CMU 的 **Lumos**（USENIX Security 2022）用 802.11 PHY/MAC 无线指纹在无 IP/DNS 信息下识别 44 种 IoT 设备达 95% 准确率，再用手机传感器 + RSSI + ARKit 把设备定位到中位误差 1.5m【学术 S38】；UT Austin 的 **ArcIoT**（IEEE PerCom 2021 Workshops，2021）用「视觉产品族识别 + BLE 信标身份/RSSI + 手机 IMU 的相对 SLAM 地图」解决「画面里几十个同款灯」的实例消歧，明确不需要预设标记、对设备移动鲁棒【学术 S39，PDF 全文与 CrossRef 题录已复核】；**IRIS**（UIST 2024）用带摄像头/IMU 的智能戒指做实例级设备识别，23 人实验中比语音更快、更受偏好【学术 S40】。产品侧最直接的对标 `hohiep102/homepanel-mr`（Apache-2.0，Quest 3/3S 的 HA MR 客户端，v1.0.2，2026-10-08 更新）只做 HA 局域网发现 + OAuth 登录 + **手动把控件放在房间锚点旁**，README 明确「Objects are placed manually; the app does not recognize or track moving objects with AI」【开源仓库 S41】——这与 `NETSIGHT_DIRECTION.md` 路线 C（QR/AprilTag + Mesh 射线锚定 + 用户一次确认绑定，SpatialML 只做候选）完全互证。

---

## 详细发现

### 0. 可行性总评（按协议族）

| 协议族 | 发现成熟度 | 控制/取流成熟度 | PICO/Android 侧路径 | 2 周赛期可交付性 | 主要风险 |
| --- | --- | --- | --- | --- | --- |
| Home Assistant REST/WS | 桥已实现 | 桥已实现（791 行） | Go 桥直连 + 头显 Web 面板 | 高（补 E2E 与 token 引导） | 凭据存储、Long-Lived Token 权限 |
| 米家 miIO | 五引擎 + `_miio._udp` 浏览/端口扫描 | 桥已实现加密 RPC | Go 桥 UDP 54321 | 中（真实 token 端到端待验） | token 获取、固件变更、MIoT 新设备 |
| MIoT-Spec | 经 HA/`hass-xiaomi-miot` 台账 | 适配器注释支持 MIoT-V2 RPC | Go 桥或 HA 服务调用 | 中 | spec 型号覆盖、云/本地模式 |
| Matter | `_matter._tcp`/`_matterc._udp` 浏览 | 桥经 matter-server WS | Go 桥 → matterjs-server sidecar | 中高（换服务器+实测） | python 服务器归档、API 差异、配网依赖手机 |
| DLNA/UPnP | SSDP 已实现 | **缺失（T42）** | Go 桥新增 SOAP 适配器 | 高（1–3 天切片） | 渲染器兼容性、事件回调端口 |
| Chromecast/Cast | mDNS + 8009 扫描 | 桥已实现 CastV2（490 行） | Go 桥直连 | 高（已可用） | 接收端兼容性、证书 |
| AirPlay | `_airplay._tcp` 浏览 | 桥有 159 行控制适配器 | 控制端已通；接收端需 Mac sidecar | 中（接收角色） | GPL 隔离、GStreamer 依赖 |
| ONVIF/RTSP | WS-Discovery 已实现 | 桥已实现 PTZ + RTSP/MJPEG + Media3 | 头显 Media3 硬解 | 高（已可用） | 认证/编码/H.265、Profile S 弃用 |
| VNC/RDP | TCP 端口扫描可覆盖 5900/3389 | **无适配器** | WebView+noVNC 或桥转流 | 中 | 输入注入安全、WebView 性能 |
| BLE 广播 | 头显 `BluetoothLeScanner` 可做（未接线） | 只读解析/邻近排序 | Kotlin 标准 API + 运行时权限 | 中（S 级切片） | 权限、随机 MAC、扫描节流 |
| 视觉对位 | 相机通路待 Day1 探针 | 标记/Mesh 方案明确 | OpenXR camera / Camera2 / SpatialML | 高（标记闭环）/ 低（全自动识别） | 相机帧权限、模型精度 |

### 1. Home Assistant：REST 与 WebSocket 的精确契约

**【官方文档 S1】WebSocket（推荐用于实时状态与订阅）**

- 端点：`ws://<ha-host>:8123/api/websocket`（HA OS + Supervisor 常见 80 端口）。连接后服务器第一帧是 `{"type":"auth_required","ha_version":"2026.10.0"}`；客户端发 `{"type":"auth","access_token":"<token>"}`；成功回 `auth_ok`，失败回 `auth_invalid` 并关闭连接。
- 命令阶段每条客户端消息带递增数字 `id`，服务器响应 `{"id":N,"type":"result","success":true,"result":...}` 或 `success:false` + `error.code`（`unauthorized`、`not_found`、`not_allowed`、`unknown_command`、`service_validation_error`、`timeout` 等）。
- 关键命令：`get_states`（全量状态）、`get_config`、`get_services`；`call_service` 形如 `{"id":24,"type":"call_service","domain":"light","service":"turn_on","service_data":{"brightness":255},"target":{"entity_id":"light.kitchen"}}`，`target` 还支持 `device_id/area_id/floor_id/label_id`；`subscribe_events`（可带 `event_type:"state_changed"`，订阅全部事件或多数特定类型需要管理员）；`subscribe_entities` 是前端用的高效实体订阅，增量载荷用 `a`（新增全量）/`c`（变更，`+` 新值 `-` 删除属性）/`r`（移除）压缩键；`ping/pong` 心跳。
- 文档明确**没有**规定消息大小上限或请求速率限制；可选 `supported_features:{coalesce_messages:1}` 让服务器合并消息为 JSON 数组。

**【官方文档 S2】REST（适合简单调用与快照）**

- 所有请求 `Authorization: Bearer <Long-Lived Access Token>`；Long-Lived Token 在 HA 用户 Profile → Security 创建。文档建议「简单、偶尔的请求用 REST；需要实时更新用 WebSocket」。
- 关键路径：`GET /api/`（健康检查，尾斜杠必需）、`GET /api/config`、`GET /api/states`、`GET /api/states/<entity_id>`（404 表示不存在）、`POST /api/services/<domain>/<service>`（body 为服务数据，可含 `entity_id` target；返回被改变的状态列表；`?return_response` 取服务响应）、`GET /api/camera_proxy/<entity_id>`（摄像头当前帧，NetSight `homeassistant.go:159-168` 已用）、`GET /api/history/period/<ts>?filter_entity_id=...`、`POST /api/conversation/process`（可接 HA 自带对话 Agent）。
- 权限与状态码：401 缺/错 token；404 路径或实体；405 方法错；503 HA 关闭中；`POST /api/states/...`、`/api/template`、`/api/stream` 等为管理员。注意 `POST /api/states/<e>` 只改 HA 显示状态、**不控制真实设备**——控制必须走 service call。

**对 NetSight 的含义【本仓取证 + 官方】**：`bridge/internal/adapters/homeassistant.go`（791 行）已实现 Bearer 校验、WS auth/get_states/area registry/`state_changed` 订阅与 REST service 调用。调研补充三点：(a) 演示靶场应固定 HA 版本并把 token 写入桥 state（0600），不要在 APK 内持久化；(b) 头显端若想直连 HA（不经桥），`home-assistant-js-websocket`（npm）或 Kotlin 手写 WS 都可行，但统一走桥可以把凭据、审计、scope 集中；(c) HA 的 Area/Device Registry 是 GeoBind 融合打分里「房间/型号」因子的权威来源（`GET /api/config/area_registry` 与 WS `config/device_registry/list` 类命令）。

### 2. 米家：miIO 本地协议、token 现实与 MIoT-Spec

**miIO 线协议（开源实现交叉核对）**：设备与控制端在同一局域网，miIO 走 **UDP 54321**（NetSight `miioDefaultPort = 54321`，`miio.go:24`；python-miio 的发现文档描述 `miiocli discover` 做「握手发现」与 mDNS 发现两种方式，握手可暴露 token 但不提供型号【官方文档 S4】）。通信需要设备 IP + 设备 token：token 是 **16 字节、表示为 32 个十六进制字符**的密钥；NetSight 的实现与 python-miio 文档一致——key = MD5(token)，IV = MD5(key || token)，载荷 AES-128-CBC + MD5 校验和（`NETSIGHT_DIRECTION.md` §1.4 已逐行核对 `miio.go:84-102`）。`ProbeAndInfo` 先做 UDP Hello 握手再发加密 `miIO.info` RPC 取型号/固件（`miio.go:191`【本仓取证】）。

**Token 获取的 2026 年现实【官方文档 S3】**：python-miio 官方「Legacy methods for obtaining tokens」页面把以下方法列为历史参考并注明「may not work anymore」：Mi Home 5.4.49 日志（该版本误开 debug 日志，在 `SmartHome/logs/plug_DeviceManager` 搜 token）、降级到 5.0.19 以下做 `adb backup -noapk com.xiaomi.smarthome` 后用 `miio-extract-tokens` 解析 SQLite（`select ZNAME,ZLOCALIP,ZTOKEN from ZDEVICE`，手动解密用 AES-128-ECB + 全零 key）、iOS 未加密 iTunes 备份、root 设备读 `/mnt/data/miio/device.token`。**页面首推 `miiocli cloud`（Mi Cloud 账号登录拉取）**，locale 支持 `all/cn/de/i2/ru/sg/us`。社区最常用的云提取工具 `PiotrMachowski/Xiaomi-cloud-tokens-extractor`（MIT，5,030 star）最后推送为 2025-11-08——仍可用但维护节奏放缓，应在靶场文档里给出「账号授权后本地运行、token 不出本机」的流程，而不是在 App 内收集用户米家密码。

**MIoT-Spec（新设备主线）**：MIoT-Spec 是小米 IoT 平台用标准化模型描述硬件功能的规范（官方文档入口 `https://iot.mi.com/new/doc/design/spec/overall`，由 `al-one/hass-xiaomi-miot` README 引用【开源仓库 S7】）。模型以**设备实例（instance/type URN）→ 服务（service, siid）→ 属性（property, piid）/动作（action, aiid）/事件（event）**组织，即常说的 `siid/piid/aiid`；NetSight `miio.go` 注释已标明走 MIoT-Spec-V2 RPC。公开 spec 数据库与文档仓库为 `MiEcosystem/miot-spec-doc`（44 star）与 `miot-spec.org`（根站为 JS 应用，本次 WebFetch 只取到占位文本，具体实例页需浏览器/API 核验——列入待验证）。

**最值得参考的开源集成**：`al-one/hass-xiaomi-miot`（6,285 star，Apache-2.0，HACS 默认仓库）通过 miot-spec 自动把绝大多数小米设备接入 HA，支持 **Wi-Fi / BLE / ZigBee** 设备；账号集成可选 Automatic（定期更新支持 LAN miot-spec 的设备并优先本地）/ Local（仅本地，要求 HA 与设备同子网/VLAN，跨子网不响应，官方建议 NAT）/ Cloud（miio、BLE、ZigBee 推荐云模式）；也支持 host/token 直连【开源仓库 S7】。许可证上它是 Apache-2.0，但其形态是 HA custom component（Python + HA 框架），对 Go 桥的价值是**设备型号→spec 映射表与 RPC 序列的协议参考**，不是代码移植。`rytilahti/python-miio`（4,344 star，GPL-3.0，2026-07-25 推送）是协议事实标准与 `miiocli` 工具，但 GPL 意味着只能作为独立工具/进程或在兼容许可项目中使用。

### 3. Matter：配网、本地控制与 2026 服务器换代

**协议与配网【官方文档 S11；联盟 S12】**：Matter 是 CSA（连接标准联盟）的应用层协议，运行在 Wi-Fi（多为 2.4GHz）、Thread（需 Border Router）、Ethernet 之上；**Bluetooth 仅用于配网阶段**。配网流程：设备广播 Matter QR（含 setup code 与 discriminator）或 11 位手动配对码 → 控制器（手机 HA Companion / Apple Home / Google Home）经 BLE 与设备完成 PAKE 握手并下发网络凭据 → 设备加入 Wi-Fi/Thread 后用本地 IPv6 + mDNS（`_matter._tcp` 运营发现、`_matterc._udp`  commissioning 发现）与控制器通信。HA 文档强调：新设备配网必须用 HA Companion App（浏览器不能配网；Android 需 8.1+、推荐 12+、完整 Play 版、Google Play 服务、定位「始终允许」；F-Droid/非 Play 版不支持）；网络要求免费 IPv6/多播、扁平网络，VLAN/IGMP snooping/路由器「多播优化」会破坏发现。HA 自身只是 Matter 控制器，**不能把 HA 实体桥接成 Matter 设备**。

**服务器换代（本调研最重要的生态变化）【开源仓库 S9/S10】**：

- `home-assistant-libs/python-matter-server`（仓库已转移至 `matter-js/python-matter-server`，旧 URL 自动跳转）：GitHub 归档横幅显示 **2026-06-23 归档只读**（与 API 最后推送同日）；README 顶部 IMPORTANT 横幅声明已重写迁移到 `matter-js/matterjs-server`，并引用原话「The version 8.1.2 is the final version of the python-matter-server, libraries, and docker-container」（终版 8.1.2）；继任者基于 matter.js，是 Open Home Foundation 官方 Matter Server，Apache-2.0。
- `matter-js/matterjs-server`：monorepo 发布 `matter-server`、`@matter-server/ws-controller`、`@matter-server/ws-client`、dashboard；README 自称 **drop-in replacement for the Python Matter Server、aims API-compatible**，首次启动可读取迁移 Python 版的 `chip.json`/`{fabricId}.json`；默认 `http://localhost:5580`、WebSocket `/ws`（与 NetSight 现有配置完全同形）；Docker 镜像 `ghcr.io/matter-js/matterjs-server:stable`；要求 Node 22.13+/24/26；README 称当前支持 **Matter 1.6.0**；已知刻意差异包括临时 Node ID 范围、fabric-label 重置、订阅跟踪、新增 `endpoint_parents`、更严格 OTA。
- 社区还有 Rust 重写 `mrfyda/rs-matter-server`（Apache-2.0，9 star，GitHub API 显示最近推送与 v0.1.7 release 均为 2026-11-29），仓库描述宣称 API 兼容 matterjs-server、常驻约 11MiB vs 约 200MiB——早期项目，只列实验项。
- HA 官方 Matter app（原 add-on）现在基于 matterjs-server；HA 文档已不再出现 python-matter-server 名称，容器部署指向 `matter-js/matterjs-server` 镜像【官方 S11】。

**Matter 1.5 摄像头变量【联盟 S12/S13；HA S11】**：Matter 1.5（2025-11-20 发布，规范/SDK/测试工具对成员可用并进入认证）新增摄像头类别：基于 **WebRTC 的实时音视频流**、双向通话、标准 STUN/TURN 支持本地与远程访问、多流、PTZ、检测区与隐私区、连续/事件录像到本地或云；统一重构 closures（窗帘/百叶/遮阳/门/车库门）；新增土壤湿度传感器、电价/碳强度 tariff 设备类型、EV 双向充电认证；**新增完整 TCP 传输**以承载大数据（图像、OTA）。Matter 1.5.1（2026-03-31）增加单会话多流（录像/手机观看/AI 分析/多镜头）、HEIC 快照、HLS/DASH（CMAF Interface-2）录像上传、PTZ home 位边界与门铃/chime 改进。HA 已支持 Matter 1.5+ 摄像头：实时视频走浏览器与摄像头之间的 WebRTC 直连，隐私模式使 camera 实体显示 off；要求 Matter Server app ≥ 9.3.0 或 matterjs-server ≥ 1.5.0；网络地图需 app ≥ 9.2.0 / 独立 server ≥ 1.4.0。**对 NetSight 的影响**：摄像头源未来可以是「Matter 原生」而非只有 ONVIF/RTSP；但 NetSight 的 `stream` 包目前是 MJPEG/RTSP→MJPEG/HLS 与 Media3 RTSP/HLS/MJPEG，消费 Matter WebRTC 需要新增 WHEP/WebRTC 客户端（仓库既有 WHEP 协商痕迹，见 `iot-hack.md` 对 stream 包的描述），建议先以 go2rtc 作为 WebRTC 网关侧车统一收口。

### 4. DLNA/UPnP：发现之后的控制面缺口

**协议骨架（与 NetSight 现有 SSDP 代码对应）**：UPnP/DLNA 设备通过 SSDP 在 `239.255.255.250:1900` 发 M-SEARCH/NOTIFY；控制端拿到 `LOCATION` 指向的设备描述 XML，解析 `deviceList` 与服务（`urn:schemas-upnp-org:service:AVTransport:1`、`RenderingControl:1`、`ConnectionManager:1`）；控制走 SOAP over HTTP（`POST` 到服务 `controlURL`，带 `SOAPAction` 头）：AVTransport 的 `SetAVTransportURI`（传媒体 URL + metadata DIDL）、`Play`、`Pause`、`Stop`、`Seek`、`GetPositionInfo`、`GetMediaInfo`；RenderingControl 的 `SetVolume`/`GetVolume`/`SetMute`；状态变化通过 GENA 订阅（`SUBSCRIBE` 到 `eventSubURL`，回调收 NOTIFY）。NetSight `ssdp.go`（256 行）已做 M-SEARCH、LOCATION 拉取与 friendlyName/manufacturer/modelName/UDN 解析【本仓取证】，但全桥无 `AVTransport|RenderingControl` 命中、无 dlna/upnp 控制文件（`NETSIGHT_DIRECTION.md` 附录已核实）。

**开源参考**：

- `StevenLooman/async_upnp_client`（Python，Apache-2.0，57 star 但被 HA 等大规模依赖，2026-12-01 推送）：HA `dlna_dmr` 集成的底层库，覆盖 SSDP 发现、设备/服务描述、SOAP 调用与事件订阅【开源仓库 S15】。
- Home Assistant DLNA DMR 集成文档【官方 S14】：Local Push 类，HA 0.76 引入，自动发现；可配置事件监听端口与回调 URL（`http://{host}:{port}/notify`，NAT/地址不匹配时手动覆盖）、「轮询设备可用性」（SSDP 广告丢失时）、「浏览时显示不兼容媒体」；动作覆盖音量增减/设置/静音、播放/暂停/停止/上下首、`play_media`、shuffle/repeat、音效模式；**文档动作表无 seek**；媒体源建议 HTTP（非 HTTPS）+ IP（非主机名），多数渲染器能播本地 HTTP 服务器，MiniDLNA 可作 DMS 源；明确提示 Samsung 等设备「对播放源很挑剔」，TTS 可能失败。
- Go 侧 `huin/goupnp`（BSD-2-Clause，465 star，2026-11-05 推送）是成熟 UPnP 客户端库（含 AVTransport/RenderingControl 等服务定义），可作为 `bridge/internal/adapters/dlna.go` 的协议参考或直接依赖（BSD-2 与本仓许可兼容）。
- 生态位：DLNA 在国内客厅主要对应电视/音箱的「投屏/媒体推送」（与 Cast/AirPlay 重叠但覆盖老设备与安卓电视）；补这一适配器同时服务 FlickDeck「甩屏到电视」与 SpatialFiles 的 DLNA 浏览。

### 5. Chromecast / Google Cast：控制已通，接收端是新角色

**控制协议（NetSight 已实现）**：Cast 设备用 mDNS/DNS-SD 宣告 `_googlecast._tcp.local`（TXT 含 `fn` friendlyName、`md` model、`id` 等；NetSight 测试夹具里就有 `fn=Q990H` 的 Chromecast 设备，`discovery_test.go:47-58`【本仓取证】），SRV 端口通常 **8009**；控制通道是 TLS 上的 Cast V2 帧（protobuf `CastMessage`，含 namespace，如 `urn:x-cast:com.google.cast.media`、`...deviceauth`、`...connection`）；基础媒体控制（launch Default Media Receiver `CC1AD845`、LOAD/PLAY/PAUSE/SEEK/STOP、音量）**不需要配对 PIN**——NetSight `scanner.go:526` 注释与 pychromecast README 的工作流（discover → `cast.wait()` → 直接控制，无 PIN 步骤）一致【开源仓库 S17】。pychromecast（MIT，2,712 star，home-assistant-libs 维护，依赖 requests/protobuf/zeroconf，README 称支持 Python 3.14+）还支持自定义 namespace controller 与多房间 Cast Audio；其网络说明提醒 mDNS 走 UDP 5353、要求同子网与路由器多播放行。

**接收端开源现状（「让别人投到我们」）**：

- `yukarikaname/openchromecast`（Rust，MIT，11 star，2026-11-14 推送）：Cast **fling 接收端模拟器**，让局域网 PC 伪装成 Chromecast，把发送方给的 `contentId` URL 交给 mpv/VLC 播放。已实现：`_googlecast._tcp` mDNS、Cast V2 TLS 帧、`...tp.deviceauth` RSA 握手、`GET_STATUS/LAUNCH/STOP/SET_VOLUME`、媒体 namespace `LOAD/PLAY/PAUSE/SEEK/STOP`、队列命令；完整协议路径经 `pychromecast` 探针端到端验证，VLC for Android 仅音频链路端到端（README 明确其视频投射路径因 VLC 自身剥离视频轨而从未实际跑通）；**边界诚实**：Stock Android YouTube App 因证书校验被挡、屏幕镜像（Cast Streaming）不在范围（指向 Google Open Screen）、除 pychromecast/VLC 外发送方未测、队列命令无真实发送方用过【开源仓库 S18，2026-12-04 README 复核】。
- Google 官方 `chromium.googlesource.com/openscreen` 的 `cast/standalone_receiver` 是 Cast Streaming（镜像/remoting）接收端：控制 TLS 口 **8010** + UDP **2344**，重建 RTP/RTCP 并解码渲染；其规范刻意不支持 fling `…media` 的 LOAD/PLAY/SEEK【开源仓库 S19，经 openchromecast README 对照】。
- 更早的 `stephen304/kast`（GPL-3.0，6 star，停在 2020）与 `mkatadev/GoogleTVAirPlay`（GPL-3.0，AirPlay 接收 for Google TV）参考价值有限。
- **产品判断**：控制真实 Chromecast/Google TV 是已兑现能力；「PICO/Mac 变成 Cast 接收端」的受众是「手机视频投到空间大屏」，但 PICO 头显本身是 Android，第三方 Cast 接收栈在 Android 上没有成熟开源实现；现实路径是 **Mac 桥跑 openchromecast（fling，投 URL 给桥侧播放器再进 NetSight 视频窗）或 Open Screen receiver（镜像）**，作为实验 sidecar，不进 12-19 主线承诺。

### 6. AirPlay：控制适配器与接收 sidecar

**协议坐标**：AirPlay 设备经 Bonjour/mDNS 宣告 `_airplay._tcp`（NetSight `mdns_browser.go` 已浏览该服务类型【本仓取证】）；镜像模式传 H.264 视频 + AAC 音频（媒体加密），音频模式走 RAOP/ALAC（AirPlay 2 增加多房间与新握手）；接收端通常还提供 BLE 信标辅助发现（UxPlay 可选）。

**接收端开源对比（2026-12-04 API 快照 + README 深读）**：

| 项目 | Star | 许可 | 活跃度 | 能力与边界 |
| --- | ---: | --- | --- | --- |
| `FDH2/UxPlay`（原 `antimof/UxPlay`，已迁移主仓） | 3,425 | GPL-3.0 | push 2026-11-28；README 载 v1.73.6（2026-03） | AirPlay 镜像服务器（自称 AirPlay2 Mirror，用 Apple Legacy Protocol，部分 AirPlay2 特性缺失、不支持多房间音频）；H.264 默认/`-h265` 4K；ALAC 音频；GStreamer 渲染（VA-API/NVDEC/V4L2）；Bonjour/Avahi 宣告；默认无 PIN，`-pin` 四位 PIN、`-pw` HTTP Digest、`-allow/-block` 设备白名单、`-reg` 信任公钥；DRM 内容不可解密；支持 Linux/macOS/BSD/Windows【S20】 |
| `mikebrady/shairport-sync` | 9,067 | 仓库 LICENSE 以 GitHub 检测为准（NOASSERTION） | push 2026-12-01 | 纯音频 AirPlay/AirPlay 2 接收（ALAC、多房间、元数据），资源占用低，适合「iPhone 音乐投到 Mac/音箱」【S22】 |
| `FD-/RPiPlay` | 5,232 | GPL-3.0 | 最后 push 2023-04 | 经典 Raspberry Pi AirPlay 镜像服务器，支持 iOS 9+；已被 UxPlay 取代 |

**落地方式**：在用户的 Mac 桥（`spacepro netdeck run` 所在主机或独立 Mac）用 Homebrew 装 UxPlay（`brew install uxplay` 类路径以官方 README 为准）或 shairport-sync，NetSight 新增「接收会话」管理：启动/停止 sidecar、读取其日志中的客户端与播放状态、把「AirPlay 接收中：iPhone（示例设备名）的屏幕」建模为一个虚拟视频源（UxPlay 的 GStreamer 管道可输出到 `rtp://`/`mjpeg` 或用其 `-vs` 自定义 sink 接入 NetSight `stream` 包；更简单的 v1 是让 UxPlay 窗口在 Mac 上采集后经桥既有 AVFoundation `--capture-input` 模式进 MJPEG）。**许可证红线**：UxPlay/RPiPlay 是 GPL-3.0，只能作为独立进程与桥通过 HTTP/WS/管道通信，不得链接进 Go 桥或 Android APK；在报告与 README 中写明「调用开源 AirPlay 接收端，未复制其代码」。

### 7. ONVIF/RTSP 摄像头与媒体网关

**ONVIF【官方 S23/S24；开源 S25】**：ONVIF 是 IP 摄像头/编码器与 VMS 之间的标准接口。发现用 WS-Discovery（UDP 多播 `239.255.255.250:3702` Probe/ProbeMatches，NetSight `onvif_disc.go` 已实现）；核心服务包括 Device（GetDeviceInformation、GetCapabilities）、Media（GetProfiles、`GetStreamUri` 返回 RTSP URL、GetSnapshotUri）、PTZ（ContinuousMove/Stop/Status，NetSight `onvif.go` 486 行含 PTZ）、Imaging、Event；鉴权用 WS-Security UsernameToken（digest）。Profile 谱系：**Profile S** 面向基础视频流（IP 摄像机/编码器 + 客户端），规范 v1.3，覆盖视频流与配置、PTZ、音频输入、组播、中继输出；ONVIF 页面注明 Profile S 正在弃用流程中，**产品符合性提交最后日期 2027-03-31**；**Profile T** 面向高级视频（H.265、成像设置、运动报警、边缘存储等）；核心规范链接 PDF 本次直接下载核实为 **Ver. 26.06（2026-06，131 页）**（原引 v25.12/2025-12 来自搜索题录，已过时）。Python 客户端可选 `openvideolibs/python-onvif-zeep-async`（MIT，53 star，2026-11-23 推送；由 `python-onvif-zeep` 生态延续）。

**RTSP/取流与网关【开源 S26/S27；本仓取证】**：RTSP（默认 TCP 554，也常 8554）承载 RTP 音视频，支持 TCP  interleaved 与 UDP，鉴权常见 Basic/Digest，编码 H.264/H.265；浏览器不能直接播 RTSP，所以需要网关或原生解码器。NetSight 的真实链路是：桥 `stream.go`（774 行）用 ffmpeg 拉 RTSP（强制 TCP）/HTTP-FLV 转 multipart/x-mixed-replace MJPEG、JPEG snapshot、上游 MJPEG 透传、macOS AVFoundation 采集；**在发出 200 multipart 头之前先取首帧，无源返回 404 `no_video_source`/503 `video_source_unavailable`，并有测试钉死「绝不返回程序化假 JPEG」**；Android 侧 `HardwareVideoPlayer.kt`（409 行）用 Media3 1.5.1 ExoPlayer 硬解 RTSP（RTP/TCP）/HLS 绑 TextureView，失败 RTSP→HLS→MJPEG 回退，另有独立 `MjpegFrameDecoder`。这是本调研见过最诚实的视频链路设计。

**建议引入的网关 sidecar**：`AlexxIT/go2rtc`（MIT，14,797 star，2026-12-03 推送，单二进制）支持 RTSP/RTMP/HTTP-FLV/WebRTC/MSE/HLS/MP4/MJPEG/HomeKit 输入输出与转码，自带 HA 集成；它能把各路摄像头统一成 WebRTC（低延迟、浏览器/Android 可播）与 WHEP，正好补 NetSight 目前 MJPEG 延迟偏高、无 WebRTC 的短板。`blakeblackshear/frigate`（MIT，38,198 star）提供 24/7 录像 + 本地 YOLO 目标检测与事件 API，是 Braindance/LensWard 的检测后端候选，但资源占用大，只在 Mac/ NAS 桥侧部署。演示靶场可用 go2rtc 自带的模拟源或公开测试 RTSP。

### 8. VNC/RDP：把 PC/服务器屏幕搬进空间窗

**协议与开源组件【开源 S28–S34】**：

- **VNC/RFB**：RFB 是远程帧缓冲协议（默认 TCP 5900），认证含 None/VNC 经典密码/VeNCrypt/Apple DH/RealVNC RSA-AES 等，编码含 raw/hextile/tight/ZRLE/JPEG/H.264。`novnc/noVNC`（MPL-2.0，14,270 star）是纯 JS/Canvas 客户端，实现完整 RFB；浏览器无法直连 TCP，数据路径为 `noVNC ⇄ WebSocket/WSS ⇄ websockify（或原生支持 WS 的 VNC 服务器如 x11vnc/libvncserver/QEMU）⇄ TCP VNC 服务器`。`novnc/websockify`（LGPL-3.0，4,499 star）是 WS↔TCP 代理，`utils/novnc_proxy --vnc localhost:5901` 可一键起；noVNC 支持触摸手势模拟鼠标、剪贴板 Unicode、键盘、H.264 编码，提供 `docs/EMBEDDING.md`/`LIBRARY.md` 嵌入指南。`LibVNC/libvncserver`（GPL-2.0，1,378 star）是 C 服务端/客户端库。
- **RDP**：`FreeRDP/FreeRDP`（Apache-2.0，14,100 star，2026-12-03 推送）是 RDP 协议库与客户端（含 Android 客户端）；`neutrinolabs/xrdp`（Apache-2.0，6,799 star）是 Linux RDP 服务器；`apache/guacamole-server`（Apache-2.0，4,068 star）的 guacd 是协议代理守护，配合 Guacamole Web 客户端可在浏览器里同时接 RDP/VNC/SSH/Telnet，是「HTML5 远程桌面网关」的成熟方案。
- **一体化**：`rustdesk/rustdesk`（AGPL-3.0，133,033 star，2026-12-03 推送）自带客户端/服务端与自托管 hbbs/hbbr，跨平台且有 Android 版；功能最完整但 **AGPL 对网络服务与衍生作品有强 copyleft**，只能作为独立 App 引导用户安装或独立自托管服务，不能把其代码/库并入 NetSight/kit 的 Apache/MIT 产物。

**在 PICO Space Pro 上的三种集成路径（按工作量排序）**：

1. **WebView + noVNC（S/M）**：Spatial Compose 的 WebView/ WebSpatial 容器加载桥托管的 noVNC 页面，桥侧用 websockify 把 WS 转到目标 VNC（或用 Go 实现轻量 RFB→WS 代理）；凝视射线与 WebView 触摸/鼠标坐标映射（复用 GhostHand 的射线-四边形归一化），捏合=点击、捏拖=拖拽，键盘走空间键盘或 HoloVoice ASR。优点是零原生协议栈；风险是 PICO WebView 对 Canvas/触摸/剪贴板的支持与延迟需 Day1 探针。
2. **桥侧转流进 NetSight 视频窗（M）**：Go 桥用 RFB 客户端库（或调 guacd/`vncsnapshot` 类）把 VNC 帧转成 MJPEG/H.264，复用 `stream` 包与 Media3 窗口；输入通道反向转发 RFB 事件。RDP 同理可经 guacd 或 FreeRDP 命令行。优点是与现有空间视频窗/凝视锁定/Hold-to-Breach 完全同构；缺点是输入延迟与双向通道工程量。
3. **直接集成/引导 RustDesk、FreeRDP Android 客户端（S 但差异化低）**：用 kit 的 ADB/侧载能力安装现成客户端，NetSight 只做设备卡与深链；适合作为「现在就能用」的兜底，不做自研。

**安全定位**：VNC/RDP 是完整输入通道（可打字、点按钮、改系统），风险等级高于「开一盏灯」。所有输入注入必须进入 NetSight actions 框架：目标 allowlist、`actions:execute` scope、高危序列（回车确认、密码、删除）走 1.5s Hold-to-Breach、JSONL 审计与执行后截图回验；默认只连用户显式配对的主机，桥默认监听收紧（见 `NETSIGHT_DIRECTION.md` §1.5/T43）。与既有链路分工：**安卓大屏/手机 → scrcpy/ADB（kit `internal/cast`+`internal/adb`，已有 `--no-audio` 守卫）；游戏 PC → Chiaki/Moonlight（串流）或 PICO Connect 三虚拟屏；Windows/Linux 工作站与服务器 → VNC/RDP/Guacamole；Mac → PICO Connect 或 NetSight macOS Host 遥测 + AVFoundation 采集**。

### 9. BLE 广播：权限、格式与在对位中的角色

**Android 12+ 权限模型【官方文档 S35】**：targetSdk 31+ 的 App 扫描 BLE 需运行时权限 `BLUETOOTH_SCAN`（找设备）、`BLUETOOTH_CONNECT`（连已配对设备）、`BLUETOOTH_ADVERTISE`（可被发现）；旧 `BLUETOOTH/BLUETOOTH_ADMIN` 设 `maxSdkVersion=30`。若扫描结果用于推导物理位置，需 `ACCESS_FINE_LOCATION`；否则可在 `BLUETOOTH_SCAN` 上声明 `android:usesPermissionFlags="neverForLocation"` 强断言——**但官方明确：加了该 flag 后部分 BLE 信标会被过滤掉**。PICO OS 6 是 Android 16（SDK 36），上述模型适用；头显端 `BluetoothLeScanner` 采集应做成前台服务/佩戴时采样，并注意 Android 对扫描频率与后台扫描的节流。CompanionDeviceManager（Android 8+）可代行配套设备配对且不需要定位权限，适合 Matter/BLE 设备配网引导。

**广播格式与 HA 实践**：

- **iBeacon【官方 S37】**：Apple 定义的 BLE  proximity 信标，广播 UUID + Major + Minor（+ 固定 MAC 可区分物理设备）。HA iBeacon Tracker 经 Bluetooth 集成被动发现，按 UUID/Major/Minor/MAC 建实体并给「Estimated Distance」传感器；距离假设良好 RF + 视距，通常需在厂商 App 做 1m 校准，多适配器取最强 RSSI；官方定位是「broad immediate, near, or far judgments」；随机 MAC 设备在同一 UUID/Major/Minor 出现 ≥10 个 MAC 后合并为一个实体集；Away 状态可能延迟数分钟。
- **米家 MiBeacon【官方 S36】**：HA `xiaomi_ble` 集成支持小米米家 BLE（MiBeacon 协议）、MiScale、MiFlora/MiFora；被动监听广播省电，首个值到达才建实体；加密分代：**v2/v3 为无认证 AES、key 24 hex（12 字节）；v4/v5 为认证 AES、key 32 hex（16 字节）**，key 称 bindkey/beaconkey，可由 HA 用小米云凭据导入、用 Xiaomi-cloud-tokens-extractor 提取，或用 pvvx/atc1441 Telink Flasher 给 LYWSD03MMC 等刷自定义固件生成新 key；**不支持 Xiaomi BLE Mesh**。
- 其他常见：Eddystone（Google，UID/URL/TLM，生态已收缩）、BLE Mesh（需 provisioning 与中继，HA 经 `xiaomi_ble` 不支持，通常走 Z2M/ZHA 或厂商网关）、Matter over BLE（仅配网）、Find My/ AirTag 类广播（反跟踪场景，见 `iot-hack.md` RadioMap）。

**在 NetSight/GeoBind 中的正确用法**：BLE 不回答「设备在房间哪个精确坐标」（RSSI 受人体/墙/多径影响，米级都难稳定），但能回答两件事：(1) **身份线索**——MiBeacon 的型号/电量/事件载荷与 HA/米家台账对应；(2) **同型设备就近消歧**——三个同款插座中，头显扫描到的 RSSI 排序 + 头部 6DoF 位姿可做粗粒度「你面前这台」候选排序（ArcIoT 正是用 BLE 信标 RSSI + IMU SLAM 做相对地图，见下节）。PICO Space Pro 硬件特性含 BLE Channel Sounding（信道探测，理论米级测距），但 `android.hardware.bluetooth_le.channel_sounding` 的第三方 API 开放程度与 PICO OS 6 行为未验证，只列实验项；设备**无 UWB**（`NETSIGHT_DIRECTION.md` §2.5 已 grep 系统特性证实），文案不得承诺 UWB。

### 10. 核心方法：用摄像头/视觉识别屏幕与设备，并对应到局域网实体

这是本主题的「题眼」。综合学术系统、产品现状与本仓路线，可行的方法栈是**五层 + 一个确认闸门**，按确定性从高到低排列：

**第 1 层 · 标记/QR 确定性位姿（赛期主力）**

- 在目标设备或其屏幕旁贴 5–8cm AprilTag（tag36h11，`AprilRobotics/apriltag`，2,638 star【开源 S42】）或 QR；头显相机帧经三条候选路径取得：官方 OpenXR `XR_PICO_camera_image`（PICO 4 Ultra 5.15+ 或 Project Swan + PICO OS 6，需 CAMERA 运行时权限，提供分辨率/内外参/Acquire-Release 帧，真机运行时已枚举该扩展——见 `pico-official-dev.md` 与 `NETSIGHT_DIRECTION.md` §2.1）、普通 Android Camera2（设备确有两路 RGB VST 1080p30，但侧载 App 能否打开 VST 相机未验证，是 Day1 探针第一项）、SpatialML `:readback`（帧张量回读，能否拿可用 YUV/RGB 待验证）。
- 检测：QR 用 ZXing（纯 Kotlin）；AprilTag 用 OpenCV `aruco`/AprilTag 库做角点 + `solvePnP`，已知标记物理尺寸与相机内参即得标记相对相机的 6DoF；结合 HMD 位姿与相机外参变换到世界坐标，驱动 PICO WorldAnchor。码内容两种设计：(a) 编码绑定令牌 `NSBIND:<bridge-device-id>`（桥 anchors API 生成），扫到即自动对应；(b) 码只给位置，App 把发现列表候选做成凝视确认卡，用户捏合一次——**推荐 (b) 为主**，因为同型号多、IP 会变。

**第 2 层 · Mesh/dToF 几何锚定（零标记主力/兜底）**

- PICO Spatial Mesh（顶点/索引/逐顶点语义）、Plane 检测、dToF 深度与 `XR_META_environment_depth`、持久 WorldAnchor（每应用最多 1024 个、召回半径 5m、应用私有）均在真机扩展与 Spatial Compose `sense.mesh/plane` 模块中齐备（`pico-official-dev.md`）。Full Space 中凝视/手柄射线与 Mesh/Plane 求交，命中真实设备表面（电视边框、摄像头机身、插座面板），捏合确认即把锚点放在真实交点——替换 NetSight 现有的固定 1.65m 合成投影（`NetSightViewModel.kt:841`【本仓取证，见 NETSIGHT_DIRECTION §1.2】）。对屏幕类设备，进一步用两点/四点标定屏幕四边形，射线-四边形求交 + 视频分辨率归一化，把凝视点映射为屏幕像素坐标（GhostHand 点击链路）。

**第 3 层 · 视觉语义候选（增强，不做关键依赖）**

- 设备级检测：COCO 预训练只有 tv/laptop/cell phone 等粗类，认不出「Q990H 电视」「某型号米家摄像头」；两条务实路线：(a) 端侧 SpatialML/LiteRT（`.tflite` 走高通 NPU/QNN）跑自采/公开数据微调的小检测器（插座、摄像头、空调、电视、路由器、配电箱等 10–20 类）；(b) 关键帧送 Mac 桥本地 VLM（llama.cpp/Ollama）或用户授权的云端 VLM 做型号/铭牌复核——隐私叙事下默认本地。
- 铭牌/屏幕 OCR：PP-OCR/PaddleOCR 移动端或 ML Kit 读型号标签、数码管、屏幕文字（如空调 26°C、路由器管理页、电视 Cast 待机页、HA 面板）；OCR 结果与发现台账的 model/friendlyName 做字符串匹配。
- **屏幕内容指纹（本报告新增的专门方法）**：当目标是「一块屏幕」时，视觉识别的对象不是机身而是屏幕显示内容——例如电视正显示 Chromecast 待机/YouTube 投屏页、安卓 TV 桌面、HA 仪表盘、某路 RTSP 摄像头画面回环、VNC 桌面。可对屏幕帧做：OCR 文本指纹、UI 布局/图标检测、画面内容与 NetSight 已拉取的各路视频源做**时间对齐的图像相似度比对**（挥手事件/亮度变化互相关，LensWard 已设计此对账），从而把「头显相机里看到的屏幕」与「网络上某台 Cast/ADB/RTSP/VNC 设备」对应。这比机身检测更能处理「同型号多台」。

**第 4 层 · 网络/射频身份台账（回答「网络上有什么」）**

- NetSight 五引擎 + HA Device/Area Registry + Matter/miIO/ONVIF/Cast/AirPlay 宣告提供 IP/MAC/OUI/厂商/型号/服务/房间；这是绑定的权威身份源。
- 学术上更激进的做法是 **Lumos 式无线指纹**：只用 802.11 PHY/MAC 层粗粒度特征（不需要 IP/DNS、不知道信道分配）即可区分设备类型（95%，44 设备/6 环境），定位靠手机传感器 + RSSI + AR 可视化（中位 1.5m）【学术 S38】。对本项目的启示是：OUI + 端口/服务宣告 + 流量行为指纹足以做候选打分，不必在赛期实现 PHY 指纹；但 HomeBreach 的设备指纹/攻击链可以引用该方法作为研究背书。
- **ArcIoT 式相对定位融合**最值得工程化：视觉先把设备识别到「产品族」（灯泡/音箱/温控器），BLE 信标携带设备身份与 RSSI，手机 IMU 作为运动控制信号，用 SLAM 式状态估计维护所有附近设备相对用户的 2D 地图；当相机画面里出现某产品族设备时，用地图决定「画面中这台」最可能是哪个唯一实体——专门解决视觉不可区分的同款设备，且无需标记、对设备位置变化鲁棒【学术 S39】。IRIS 则证明「摄像头 + 实例级识别 + 手势适配」在可穿戴形态上比语音更快更受偏好【学术 S40】，为 PICO 眼手交互提供人因证据。
- 另有 2025 年 IEEE LCN 演示论文《Demo: Seamless IoT Interaction in Mixed Reality Environments》（`computer.org` 条目 11146378）与本主题直接同名；2026-12-04 复核时该落地页为 JS 壳（curl 与 WebFetch 均只取到站点标签），但 CrossRef 记录 DOI `10.1109/LCN65610.2025.11146378` 已确认题录（2025 IEEE 50th LCN，2025-10-13），全文仍未读，保留待验证【学术题录 S43】。

**第 5 层 · 融合打分 + 凝视消歧 + 用户确认闸门**

- GeoBind 绑定注册表（扩展 NetSight `/api/v1/anchors`）每条绑定存：`worldAnchorUuid`、标记 id/类型、Mesh 交点、`deviceId`、协议实体（HA entity_id / miio did / Matter node / ONVIF token / Cast id）、证据来源列表、各因子分数、`confidence`、`confirmedByUser`、房间、校准变换；持久化用 PICO WorldAnchor + 桥 JSON（0600）双写，重启恢复。
- 打分因子建议：房间/区域包含（HA area vs Mesh 房间）、OUI/厂商一致、型号字符串匹配（OCR/检测 vs 宣告）、IP 同子网、mDNS/SSDP 名称相似度、标记码直绑（满分）、Mesh 交点与设备尺寸先验、BLE/Wi-Fi RSSI 邻近排序、ArcIoT 式相对地图后验。输出 top-k；**置信度低于阈值或 top1/top2 差距小 → 出凝视候选卡，用户凝视切换 + Pinch 确认；任何自动绑定都可撤销**。
- 这与 `homepanel-mr` 的产品选择（手动放置、不做 AI 识别）和 `NETSIGHT_DIRECTION.md` 路线 C 完全一致：**演示的可信度来自「真实位置 + 真实协议 + 一次确认」，而不是「AI 一眼认出任意设备」**。

### 11. 开源项目地图（2026-12-04 GitHub API 快照）

| 项目 | 语言 | 许可证 | Star | 协议/角色 | 本仓用法建议 |
| --- | --- | --- | ---: | --- | --- |
| `home-assistant/core` + 官方集成 | Python | Apache-2.0 | （HA 主仓，未计数） | 统一控制面/WS+REST | 靶场与对接目标，不移植代码 |
| `home-assistant-libs/pychromecast` | Python | MIT | 2,712 | CastV2 控制 | 协议对照/靶场探针 |
| `home-assistant-libs/python-matter-server` | Python | Apache-2.0 | ~1.0k（归档） | Matter 控制器 WS 服务（终版 8.1.2） | 旧靶场兼容；新部署换 matterjs |
| `matter-js/matterjs-server` | TS/Node | Apache-2.0 | 450 | Matter 控制器，5580/ws API 兼容 | **Matter sidecar 首选** |
| `rytilahti/python-miio` | Python | GPL-3.0 | 4,344 | miIO/MIoT 库 + miiocli | 协议参考/独立工具，禁拷代码 |
| `PiotrMachowski/Xiaomi-cloud-tokens-extractor` | Python | MIT | 5,030 | 米家云 token 提取 | 文档引导用户本地运行 |
| `al-one/hass-xiaomi-miot` | Python | Apache-2.0 | 6,285 | MIoT-spec 全量 HA 集成 | 型号/spec 映射参考 |
| `StevenLooman/async_upnp_client` | Python | Apache-2.0 | 57 | UPnP/DLNA 客户端（HA 底层） | dlna.go 协议对照 |
| `huin/goupnp` | Go | BSD-2-Clause | 465 | Go UPnP 客户端 | 可直接依赖或参考 |
| `AlexxIT/go2rtc` | Go | MIT | 14,797 | RTSP/WebRTC/HLS/MJPEG 网关 | 摄像头 sidecar（WebRTC 收口） |
| `blakeblackshear/frigate` | Python | MIT | 38,198 | NVR + 本地检测 | Braindance/LensWard 后端（可选） |
| `openvideolibs/python-onvif-zeep-async` | Python | MIT | 53 | ONVIF 客户端 | ONVIF 行为对照 |
| `FDH2/UxPlay` | C | GPL-3.0 | 3,425 | AirPlay 镜像接收 | Mac sidecar，进程隔离 |
| `mikebrady/shairport-sync` | C | 见仓库 | 9,067 | AirPlay/AirPlay2 音频接收 | 音频接收 sidecar |
| `FD-/RPiPlay` | C | GPL-3.0 | 5,232 | AirPlay 镜像接收（停更） | 历史参考 |
| `yukarikaname/openchromecast` | Rust | MIT | 11 | Cast V2 fling 接收 | Cast 接收实验 |
| `novnc/noVNC` | JS | MPL-2.0 | 14,270 | 浏览器 VNC 客户端 | WebView 空间屏窗 |
| `novnc/websockify` | Python/C | LGPL-3.0 | 4,499 | WS↔TCP 代理 | noVNC 配套 |
| `LibVNC/libvncserver` | C | GPL-2.0 | 1,378 | VNC 库/服务器 | 协议参考（GPL 隔离） |
| `FreeRDP/FreeRDP` | C | Apache-2.0 | 14,100 | RDP 库/客户端 | RDP 路径参考/可选客户端 |
| `neutrinolabs/xrdp` | C | Apache-2.0 | 6,799 | Linux RDP 服务器 | 靶场 RDP 源 |
| `apache/guacamole-server` | C | Apache-2.0 | 4,068 | RDP/VNC/SSH 网关 guacd | 多协议桌面网关候选 |
| `rustdesk/rustdesk` | Rust/Flutter | AGPL-3.0 | 133,033 | 远程桌面 + 自托管 | 仅独立使用，不并入产物 |
| `AprilRobotics/apriltag` | C | BSD-2-Clause | 2,638 | AprilTag 检测 | 标记定位（或 OpenCV aruco） |
| `hohiep102/homepanel-mr` | Kotlin | Apache-2.0 | 0 | Quest HA MR 客户端 | 产品形态/交互对标（非协议库） |
| `Boulea7/netsight-mr` | Go/Kotlin/TS | 见仓库 | 自有 | 五引擎+12 适配器+MR 壳 | 本报告所有建议的宿主 |

> 许可证使用纪律（与 `docs/ASSET_LICENSE_POLICY.md` 一致）：MIT/Apache-2.0/BSD/MPL 可按义务复用（保留 NOTICE/署名）；GPL-3.0（python-miio、UxPlay、RPiPlay、libvncserver）与 AGPL-3.0（RustDesk）只作独立进程/工具或协议参考，不拷代码进闭源/商业产物；LGPL（websockify）以动态/独立进程方式使用；无 LICENSE 仓库一律视为不可复用。

---

## 来源表

| # | 标题 | URL | 日期/取证时间 | 要点 |
| --- | --- | --- | --- | --- |
| S1 | Home Assistant Contributors — WebSocket API | https://contributors.home-assistant.io/core/internals/websocket-api/ | 访问 2026-12-04（页内示例 ha_version 2026.10.0） | `/api/websocket` 握手、auth、id 信封、call_service/subscribe_events/subscribe_entities、错误码 |
| S2 | Home Assistant Contributors — REST API | https://contributors.home-assistant.io/core/internals/rest-api/ | 访问 2026-12-04 | Bearer Long-Lived Token、`/api/states`、`/api/services/<domain>/<service>`、`/api/camera_proxy`、状态码 |
| S3 | python-miio 文档 — Legacy methods for obtaining tokens | https://python-miio.readthedocs.io/en/latest/legacy_token_extraction.html | 访问 2026-12-04 | token=16 字节/32 hex；云提取 `miiocli cloud` 为首推；旧日志/备份/root 法标注可能失效 |
| S4 | python-miio 文档 — Getting started / Discovery | https://python-miio.readthedocs.io/en/latest/discovery.html | 访问 2026-12-04 | `miiocli discover` 握手发现 + mDNS；通信需 IP+token；`miiocli cloud list` locale |
| S5 | rytilahti/python-miio（GitHub） | https://github.com/rytilahti/python-miio | API 快照 2026-12-04 | 4,344 star，GPL-3.0，push 2026-07-25；米家设备 Python 库与 CLI |
| S6 | PiotrMachowski/Xiaomi-cloud-tokens-extractor | https://github.com/PiotrMachowski/Xiaomi-cloud-tokens-extractor | API 快照 2026-12-04 | 5,030 star，MIT，push 2025-11-08；小米云全设备 token 提取 |
| S7 | al-one/hass-xiaomi-miot | https://github.com/al-one/hass-xiaomi-miot | README/API 取证 2026-12-04 | 6,285 star，Apache-2.0；MIoT-Spec 自动接入；Wi-Fi/BLE/ZigBee；Automatic/Local/Cloud 模式与同子网要求；引用 MIoT-Spec 官方文档 |
| S8 | MiEcosystem/miot-spec-doc | https://github.com/MiEcosystem/miot-spec-doc | API 快照 2026-12-04 | 44 star；MIoT spec 文档仓库；规范入口 https://iot.mi.com/new/doc/design/spec/overall |
| S9 | home-assistant-libs/python-matter-server（仓库已转 `matter-js` 组织，旧链接自动跳转） | https://github.com/home-assistant-libs/python-matter-server | 页面/API 取证 2026-12-04（GitHub 归档横幅 Jun 23, 2026） | 2026-06-23 归档；README 声明终版 8.1.2 并迁移 matterjs-server；Apache-2.0；基于 CHIP SDK 的 Matter 控制器 WS 服务 |
| S10 | matter-js/matterjs-server | https://github.com/matter-js/matterjs-server | 页面/API 取证 2026-12-04 | 450 star，Apache-2.0，push 2026-12-03；Python 服务器 drop-in、API 兼容；`localhost:5580` + `/ws`；支持 Matter 1.6.0 |
| S11 | Home Assistant — Matter 集成 | https://www.home-assistant.io/integrations/matter/ | 访问 2026-12-04（页脚 version=2026.12.0） | Matter Server app/matterjs 架构；QR/配对码配网与 Companion 要求；Wi-Fi/Thread/Ethernet + BLE 配网；Matter 1.5 摄像头需 Server 9.3.0/matterjs 1.5.0；WebRTC 直连 |
| S12 | CSA-IOT — Matter 1.5 Introduces Cameras, Closures, and Enhanced Energy Management | https://csa-iot.org/newsroom/matter-1-5-introduces-cameras-closures-and-enhanced-energy-management-capabilities/ | 2025-11-20 | 摄像头 WebRTC/STUN-TURN/PTZ/隐私区；closures；土壤传感器；能源/EV；完整 TCP 传输 |
| S13 | CSA-IOT — Matter 1.5.1 Enhancing Camera Performance | https://csa-iot.org/newsroom/matter-1-5-1-enhancing-camera-performance-and-expanding-device-flexibility/ | 2026-03-31 | 多流会话、HEIC 快照、HLS/DASH CMAF、PTZ home 位、doorbell/chime 改进 |
| S14 | Home Assistant — DLNA Digital Media Renderer | https://www.home-assistant.io/integrations/dlna_dmr/ | 访问 2026-12-04 | SSDP 发现、事件回调端口、支持动作清单（无 seek）、HTTP+IP 源建议、Samsung 兼容性 |
| S15 | StevenLooman/async_upnp_client | https://github.com/StevenLooman/async_upnp_client | API 快照 2026-12-04 | 57 star，Apache-2.0，push 2026-12-01；HA DLNA 底层异步 UPnP 客户端 |
| S16 | huin/goupnp | https://github.com/huin/goupnp | API 快照 2026-12-04 | 465 star，BSD-2-Clause，push 2026-11-05；Go UPnP 客户端库 |
| S17 | home-assistant-libs/pychromecast | https://github.com/home-assistant-libs/pychromecast | 页面/API 取证 2026-12-04 | 2,712 star，MIT，push 2026-11-30；`_googlecast._tcp` mDNS、8009 Cast API v2 protobuf、基础控制无 PIN |
| S18 | yukarikaname/openchromecast | https://github.com/yukarikaname/openchromecast | README/API 取证 2026-12-04 | 11 star，MIT，push 2026-11-14；Rust Cast V2 fling 接收；8009 TLS+deviceauth；pychromecast/VLC 验证；YouTube 证书限制 |
| S19 | Google Open Screen（cast/standalone_receiver） | https://chromium.googlesource.com/openscreen | 经 S18 README 引用取证 2026-12-04 | Cast Streaming 镜像接收；控制 8010 + UDP 2344；不支持 fling media 控制 |
| S20 | FDH2/UxPlay | https://github.com/FDH2/UxPlay | 页面/API 取证 2026-12-04 | 3,425 star，GPL-3.0，push 2026-11-28；v1.73.6（2026-03）；AirPlay 镜像/ALAC、Bonjour、PIN/白名单、GStreamer、DRM 不可解 |
| S21 | FD-/RPiPlay | https://github.com/FD-/RPiPlay | API 快照 2026-12-04 | 5,232 star，GPL-3.0，最后 push 2023-04；AirPlay 镜像服务器（iOS 9+） |
| S22 | mikebrady/shairport-sync | https://github.com/mikebrady/shairport-sync ；AirPlay2 说明 https://raw.githubusercontent.com/mikebrady/shairport-sync/master/AIRPLAY2.md | API 快照 2026-12-04 | 9,067 star，push 2026-12-01；AirPlay/AirPlay2 音频接收 |
| S23 | ONVIF — Profile S | https://www.onvif.org/profiles/profile-s/ | 访问 2026-12-04 | Profile S v1.3 基础视频流+PTZ/音频/组播；符合性提交截止 2027-03-31 |
| S24 | ONVIF Core Specification（链接 PDF 当前为 Ver. 26.06） | https://www.onvif.org/specs/core/ONVIF-Core-Specification.pdf | 2026-12-04 直接下载核实：Version 26.06 / June 2026（131 页）；原引 v25.12/2025-12 为搜索题录 | WS-Discovery（3702）、Device/Media/PTZ 服务、WS-Security |
| S25 | openvideolibs/python-onvif-zeep-async | https://github.com/openvideolibs/python-onvif-zeep-async | API 快照 2026-12-04 | 53 star，MIT，push 2026-11-23；异步 ONVIF 客户端 |
| S26 | AlexxIT/go2rtc | https://github.com/AlexxIT/go2rtc ；官网 https://go2rtc.org/ | API 快照 2026-12-04 | 14,797 star，MIT，push 2026-12-03；RTSP/RTMP/FLV/WebRTC/MSE/HLS/MP4/MJPEG/HomeKit 网关 |
| S27 | blakeblackshear/frigate | https://github.com/blakeblackshear/frigate | API 快照 2026-12-04 | 38,198 star，MIT，push 2026-12-03；IP 摄像头 NVR + 实时本地目标检测 |
| S28 | novnc/noVNC | https://github.com/novnc/noVNC | 页面/API 取证 2026-12-04 | 14,270 star，MPL-2.0，push 2026-12-02；HTML5 RFB 客户端、认证/编码、嵌入文档 |
| S29 | novnc/websockify | https://github.com/novnc/websockify | API 快照 2026-12-04 | 4,499 star，LGPL-3.0，push 2026-10-21；WebSocket↔TCP 代理 |
| S30 | LibVNC/libvncserver | https://github.com/LibVNC/libvncserver | API 快照 2026-12-04 | 1,378 star，GPL-2.0，push 2026-12-03；跨平台 VNC C 库 |
| S31 | FreeRDP/FreeRDP | https://github.com/FreeRDP/FreeRDP | API 快照 2026-12-04 | 14,100 star，Apache-2.0，push 2026-12-03；RDP 库与客户端 |
| S32 | neutrinolabs/xrdp | https://github.com/neutrinolabs/xrdp | API 快照 2026-12-04 | 6,799 star，Apache-2.0，push 2026-12-01；开源 RDP 服务器 |
| S33 | apache/guacamole-server | https://github.com/apache/guacamole-server | API 快照 2026-12-04 | 4,068 star，Apache-2.0，push 2026-11-30；guacd RDP/VNC/SSH 网关 |
| S34 | rustdesk/rustdesk | https://github.com/rustdesk/rustdesk | API 快照 2026-12-04 | 133,033 star，AGPL-3.0，push 2026-12-03；可自托管远程桌面 |
| S35 | Android Developers — Bluetooth permissions | https://developer.android.com/develop/connectivity/bluetooth/bt-permissions | 访问 2026-12-04 | Android 12+ BLUETOOTH_SCAN/CONNECT/ADVERTISE 运行时权限；neverForLocation 会过滤部分信标；定位权限条件 |
| S36 | Home Assistant — Xiaomi BLE | https://www.home-assistant.io/integrations/xiaomi_ble/ | 访问 2026-12-04 | MiBeacon 被动监听；v2/v3 12B 无认证 AES、v4/v5 16B bindkey 认证 AES；bindkey 获取；不支持 BLE Mesh |
| S37 | Home Assistant — iBeacon Tracker | https://www.home-assistant.io/integrations/ibeacon/ | 访问 2026-12-04 | UUID/Major/Minor/MAC；Estimated Distance 粗粒度与校准；随机 MAC 合并规则 |
| S38 | Sharma 等 — Lumos: Identifying and Localizing Diverse Hidden IoT Devices in an Unfamiliar Environment（USENIX Security 2022, CMU） | https://rahul-anand.github.io/assets/pdf/lumos22.pdf ；项目页 https://rahul-anand.github.io/ | 2022；PDF 全文提取取证 2026-12-04 | 802.11 PHY/MAC 指纹识别 44 设备 95%；传感器+RSSI+ARKit 定位中位 1.5m；含代码/幻灯片链接 |
| S39 | Hua 等 — ArcIoT: Enabling Intuitive Device Control in the IoT through Augmented Reality（UT Austin） | https://mpc.ece.utexas.edu/assets/pdf/hua2021arciot.pdf | 2021-03；PDF 全文提取核对；CrossRef 确证为 2021 IEEE PerCom Workshops（DOI 10.1109/PERCOMWORKSHOPS51409.2021.9431115，作者 Hua/Lee/Roman/Julien 一致） | 视觉产品族识别 + BLE 信标身份/RSSI + IMU 相对 SLAM 地图解决同款设备消歧；无需标记、对设备移动鲁棒 |
| S40 | IRIS: Wireless ring for vision-based smart home interaction（UIST 2024） | https://arxiv.org/abs/2407.18141 | 2024-07-25 提交；UIST 2024，DOI 10.1145/3654777.3676327 | 摄像头+IMU 戒指做实例级设备识别与手势适配；23 人实验快于语音；续航 16–24h |
| S41 | hohiep102/homepanel-mr | https://github.com/hohiep102/homepanel-mr | README/API 取证 2026-12-04（v1.0.2，push 2026-10-08） | Apache-2.0；Quest 3/3S HA MR 客户端；HA LAN 发现+浏览器 OAuth；控件手动锚定；明确无 AI 物体识别 |
| S42 | AprilRobotics/apriltag | https://github.com/AprilRobotics/apriltag | API 快照 2026-12-04 | 2,638 star；视觉基准标记系统（AprilTag 2，IROS 2016） |
| S43 | IEEE LCN 2025 — Demo: Seamless IoT Interaction in Mixed Reality Environments | https://www.computer.org/csdl/proceedings-article/lcn/2025/11146378/2a1SNoFOquk | 2025-10-13；CrossRef DOI `10.1109/LCN65610.2025.11146378` 确证题录（2025 IEEE 50th LCN）；落地页为 JS 壳未取正文 | MR 环境无缝 IoT 交互 demo；全文未读，保留待验证 |
| I1 | 本仓决策备忘录 — NetSight MR 方向决策 | `docs/handoff/NETSIGHT_DIRECTION.md`（pico-space-pro-kit 仓） | 2026-12-04 | NetSight 代码事实审计、路线 C、相机三路径、安全缺口、两周计划 |
| I2 | 本仓 IoT 头脑风暴 | `docs/research/claude-brainstorm/iot-hack.md` | 2026-12-04 | GeoBind/GhostHand/LensWard 等 25 候选与协议栈清单 |
| I3 | 本仓极客湾取证 | `docs/research/claude-sweep/geekerwan.md` | 2026-12-04 | CyberDeck 未开源、实现栈逐帧画像、对标行动项 |
| I4 | netsight-mr 桥代码 | https://github.com/Boulea7/netsight-mr （`bridge/internal/discovery/*`、`bridge/internal/adapters/*`、`bridge/internal/stream/stream.go`） | 本地只读核对 2026-12-04（PR head `c0b3339`） | 端口常量、适配器、诚实视频错误、actions 安全框架 |
| I5 | pico-space-pro-kit CLI | 本仓 `cmd/spacepro`、`internal/netdeck/netdeck.go`、`internal/cli/app.go` | 2026-12-04 运行 `spacepro --help` | `spacepro netdeck status/discover/run/tunnel` 与全命令树、MCP/JSON 信封/安全 flag |

> 社区检索备注：本次环境中 Reddit JSON 接口返回 403（未取得 r/PicoXR、r/HomeAssistant 帖文）；Hacker News Algolia API 以 `PICO Space Pro`、`Vision Pro Home Assistant`、`AR IoT gaze`、`CyberDeck PICO` 检索，命中多为评论/无关旧帖，未见与本主题直接对应的高讨论度英文项目帖——与 `geekerwan.md` 「英文开发者讨论接近空白、开源实测有先发窗口」的判断一致。GitHub 搜索 API 以 `visionos home assistant`、`quest home assistant`、`mixed reality home assistant` 等检索，除 S41 外无成熟的 PICO/Quest 多协议 MR 设备控制台项目。

---

## 可落地的点子（按价值排序）

### N1 · 协议靶场 `spacepro lab up`：一键起全套可 hack 局域网（S，1–3 人日）

- **做法**：在 kit 新增 `internal/lab` 与 `spacepro lab up/down/status`，用 docker-compose 起：Home Assistant（含 Long-Lived Token 预置与一盏模拟灯/一个 camera entity）、`matter-js/matterjs-server`（:5580/ws）、`AlexxIT/go2rtc`（带合成 RTSP 源）、一个模拟 ONVIF/RTSP 摄像头（如 `onvif_srvd` 类容器或 go2rtc 源）、DLNA/UPnP 渲染器模拟（可用 `async_upnp_client` 写的最小 DMR 或 ReadyMedia）、Cast 接收（`openchromecast` 或 pychromecast 探针脚本）、可选 `UxPlay`（需主机 GStreamer，Mac 上用 host 进程而非容器）。每个服务输出固定的「设备卡」JSON，供 NetSight 扫描与演示脚本使用；`spacepro lab doctor` 检查多播/端口/版本。
- **为什么价值最高**：`NETSIGHT_DIRECTION.md` 的 D8/D10 已把靶场列为录屏与 E2E 前提；它把「在评审现场碰家人设备」的风险归零，也是所有协议适配器的回归测试基座；开源后对其他 PICO/XR 开发者是即插即用的研究环境。
- **所需能力**：Docker/compose、Go CLI 封装（复用 `internal/netdeck` 的二进制发现/进程管理模式）、各协议最小配置；许可证台账（compose 只拉官方镜像，不打包 GPL 代码）。
- **挂靠**：`pico-space-pro-kit`（新 `internal/lab` + `spacepro lab` 命令 + MCP `spacepro_lab_*`），NetSight 桥作为被测对象。

### N2 · NetSight DLNA/UPnP 控制适配器（S/M，3–5 人日）

- **做法**：新增 `bridge/internal/adapters/dlna.go`：复用 `discovery/ssdp.go` 的设备描述解析，建立 AVTransport/RenderingControl 服务客户端（Go 原生 SOAP，或参考/依赖 `huin/goupnp` BSD-2）；实现 `play_media(url, mime, didl)`、`play/pause/stop/seek`（能力探测，无 Seek 服务则隐藏）、`volume_set/mute`、GENA 事件订阅回写状态；接入统一适配器框架与 actions 引擎（播放类为 Tier-1，音量/切源 Tier-2，无高危写）；补 `dlna_test.go`（用 httptest 模拟 SOAP）与靶场 DMR E2E。
- **差异化**：NetSight 将成为少数在 XR 里同时覆盖 HA/米家/Matter/DLNA/Cast/AirPlay/ONVIF 的控制台；「凝视客厅电视 → 把 GazeDrop 收到的视频甩给 DLNA 渲染器」可与 GazeDrop/FlickDeck 串成演示。
- **所需能力**：UPnP SOAP/GENA、Go、NetSight 适配器框架；参考 S14/S15/S16。
- **挂靠**：`Boulea7/netsight-mr`（T42），kit `spacepro netdeck discover` 自动展示新协议设备。

### N3 · Matter 服务器换代验证 + Matter 摄像头 WebRTC 收口（S，2–4 人日）

- **做法**：靶场与文档把 python-matter-server 换成 `matterjs-server:stable`（:5580/ws 不变）；写一个兼容性探针跑 NetSight `matter.go` 现有 `server_info/start_listening/device_command/read_attribute` 全链路，记录与 Python 版差异；在 HA 2026.12 + matterjs 1.5+ 下接入一个 Matter 1.5 摄像头（或用认证/测试设备），经 go2rtc 或 WHEP 把 WebRTC 流接入 NetSight 视频窗；README 增加「Matter 服务器 2026 换代说明」。
- **价值**：避免比赛/发布时用户按旧文档装已归档服务器；Matter 摄像头是 2026 年最新叙事，媒体与评委关注度高。
- **所需能力**：Matter/WS、Docker、WebRTC/WHEP（可先经 go2rtc 转 RTSP/MJPEG 兜底）。
- **挂靠**：NetSight `adapters/matter.go` + `stream`；kit `spacepro netdeck` 增加 `matter-doctor`。

### N4 · 「看屏对位」确定性闭环：QR/AprilTag + Mesh 锚点 + GeoBind 注册表（M/L，1–2 周，路线 C 主体）

- **做法**：按 `NETSIGHT_DIRECTION.md` 三天计划执行 Day1 相机探针；实现 `MarkerDetector`（ZXing QR 先行，OpenCV AprilTag 可选）输出 `(markerId, poseWorld, confidence)`；`MeshAnchorResolver` 射线-Mesh 求交替换固定 1.65m；把 `/api/v1/anchors` 升级为 `anchor↔device` 绑定注册表（证据列表、置信度、`confirmedByUser`、房间、双写持久化）；Stage 加世界空间标记层与深度遮挡标签；闭环脚本：贴码/凝视表面 → 候选确认 → 真实位置出卡 → dwell 锁定 → 真实视频窗 → 一个真实动作（HA 灯/ONVIF 快照）→ Hold-to-Breach → 回执回验。
- **价值**：这是 NetSight 从「平面设备面板」升级为「2077 式空间设备台」的唯一可信路径，直接对齐比赛创新分与极客湾 CyberDeck 对标。
- **所需能力**：Kotlin/Spatial Compose、OpenXR 相机或 Camera2、OpenCV/ZXing、PICO WorldAnchor/Mesh、Go 桥 API、JVM 位姿单测。
- **挂靠**：`netsight-mr`（T41/T40）+ kit 相机探针 examples。

### N5 · AirPlay/Cast 接收 sidecar：让 iPhone 画面进入空间窗（M，1 周）

- **做法**：kit/netdeck 增加 sidecar 生命周期管理：macOS 上检测/安装 UxPlay（GPL，独立进程，`-pin` 可选）或 shairport-sync；Linux 桥用 UxPlay；`openchromecast`（MIT，Rust 单二进制）作为 Cast fling 接收实验；桥把接收会话建模为虚拟视频源（UxPlay 窗口经 AVFoundation 采集或 GStreamer 输出转 NetSight stream；openchromecast 的 contentId 直接交给 go2rtc/ffmpeg）；头显设备卡显示「AirPlay/Cast 接收中」并可把接收画面钉在空间窗；提供「接收时需本机确认」开关与 PIN。
- **价值**：补齐「手机 → 头显空间大屏」的反向链路，演示「朋友用 iPhone 投屏，你在 MR 里把画面钉在墙上」；与 GazeDrop（文件投递）形成「手机到 XR」双通道。
- **所需能力**：macOS 进程管理、GStreamer/ffmpeg、mDNS、许可证隔离；参考 S18/S20/S22。
- **挂靠**：kit `internal/cast`/`internal/netdeck` + NetSight `stream`。

### N6 · VNC/RDP 空间屏窗（M，1–2 周）

- **做法**：v1 用 Spatial Compose WebView 加载 noVNC（MPL）页面，kit 隧道把头显可达的 `ws://bridge:port/vnc` 经 websockify/Go 代理转到目标 `5900/3389`；凝视射线-屏面映射 + 捏合点击/拖拽 + 空间键盘/HoloVoice 输入；v2 在桥侧用 guacd（Apache-2.0）统一 RDP/VNC/SSH 并转流进 Media3 窗；所有输入动作进 actions 审计与高危确认；靶场用 xrdp + libvncserver 容器。
- **价值**：覆盖程序员/运维最高频的「在头显里看/控工作站与服务器」场景，与 Agent Deck（多会话终端）协同；是 NetSight「屏幕总线」的最后一块协议拼图。
- **所需能力**：WebView/JS 桥、WebSocket 代理、RFB/RDP 基础、输入映射、安全闸门。
- **挂靠**：NetSight 新 `adapters/vnc.go`/`rdp.go`（或 `screenproxy`）+ kit `internal/cast`。

### N7 · BLE 邻近消歧与 MiBeacon/iBeacon 解析（S/M，3–6 人日）

- **做法**：PICO 端 Kotlin `BluetoothLeScanner` 前台采样（运行时权限 + `neverForLocation` 权衡：需要 RSSI 排序就申请定位或用 `BLUETOOTH_SCAN` 不带 flag 并说明），解析 iBeacon（UUID/Major/Minor）与 MiBeacon（UUID 0xFE95、帧控制、v2/v3/v4/v5 加密载荷先用明文/已知 bindkey）；样本带 6DoF 位姿上传桥；GeoBind 打分器加入 RSSI 邻近因子与「最近候选」排序；提供 BLE 设备列表卡（型号/电量/信号）。
- **价值**：低成本提升同型设备绑定准确率，也是 RadioMap/反跟踪与 Matter 配网引导的底座；纯 Android 标准 API，无硬件依赖。
- **所需能力**：Android BLE、广播字节解析、权限流程、Go 融合打分。
- **挂靠**：NetSight Android `network/` + 桥 `internal/discovery/ble.go`（新增）。

### N8 · 视觉-网络融合打分器与「屏幕指纹」对账实验（M/L，1–2 周，可作 N4 的增强）

- **做法**：实现 GeoBind `Resolver`：输入视觉候选（检测框/OCR 文本/标记）与网络台账，输出 top-k 绑定与置信度；先做三因子（OUI+型号字符串+HA area 房间）与标记直绑；再做屏幕指纹实验：对头显相机中的屏幕帧做 OCR + 与 NetSight 各路视频源快照做感知哈希/亮度互相关；复现 ArcIoT 式 BLE-RSSI+IMU 相对排序的简化版（头部转动期间 RSSI 序列 + 位姿）。用靶场 5–10 台设备做混淆矩阵（尤其 3 台同型号灯/2 台同型摄像头），公开准确率与失败案例。
- **价值**：把学术方法变成可复现工程基准，是 Show HN/硬核媒体内容与比赛创新分的素材；即使不做全自动，打分器也让人工确认更快。
- **所需能力**：Go 打分/规则引擎、端侧 OCR（PP-OCR TFLite 或 Mac 桥）、OpenCV、数据集采集与标注。
- **挂靠**：NetSight `bridge/internal/geobind`（新）+ kit 基准脚本/文档。

### N9 · `spacepro netdeck protocols` 协议体检与 MCP 工具面（S，2–3 人日）

- **做法**：CLI 增加 `spacepro netdeck protocols`（列出桥已启用适配器、发现引擎、各协议凭据配置状态、靶场可达性、Matter 服务器版本、DLNA/VNC sidecar 状态）与 `spacepro netdeck bind`（命令行完成 anchor↔device 绑定/列表/导出）；MCP 暴露 `spacepro_netdeck_devices`、`spacepro_netdeck_resolve`（「我凝视的设备是什么、能做什么」）、`spacepro_netdeck_action`（受 `--allow-write` 与 scope 约束）；把 T43 安全批次（默认监听 127.0.0.1/首启 LAN 选择、CORS 收紧、`sessions/revoke` 接线）做成 `spacepro netdeck secure-check`。
- **价值**：让 Persona/Buffin/Claude Code 等 Agent 能经标准 MCP 使用 NetSight 协议栈，直接服务 Agent Deck 叙事与「CLI 现场出活」的英文社区窗口。
- **所需能力**：kit CLI/MCP 框架（已有 64 工具与 safety tiers）、NetSight API。
- **挂靠**：`pico-space-pro-kit` `internal/netdeck` + `internal/mcp`。

---

## 对现有项目的启示

### pico-space-pro-kit CLI

- `spacepro netdeck` 已有 `status/discover/run/tunnel` 四个子命令与 `--url`/`NETDECK_URL`、二进制发现（PATH、`NETDECK_BIN`、`~/Developer/Personal/netsight-mr/bridge/bin/...`）和 ADB reverse/`ssh -R` 隧道【本仓取证 `internal/netdeck/netdeck.go`】。本报告建议把协议纵深固化为 CLI 能力：新增 `netdeck protocols`（协议矩阵体检）、`netdeck bind`（GeoBind 绑定管理）、`lab up/down`（N1 靶场）、`netdeck sidecar airplay|cast|webrtc|vnc`（N5/N6 的进程生命周期，复用现有 `run --detach` 与 redact/JSON 信封）。
- MCP 层应把「发现→解析→动作」做成只读优先的工具链：`spacepro_netdeck_discover`（只读）、`spacepro_geo_resolve`（绑定查询）默认只读；写动作走 `mcp serve --allow-write` 与 NetSight confirm token 双闸门，与 kit 既有 safety tier/exit code 体系一致。
- 安全默认值应在 kit 封装层兜底：启动桥时显式传 `--listen 127.0.0.1:9477`（经隧道暴露给头显）或首启交互式 LAN 选择，避免 NetSight 当前默认 `:9477` 全网卡 + CORS `*` 的暴露面（T43）；`spacepro doctor` 可增加「9477 是否对 LAN 开放」检查项。
- 文档侧：本报告可作为 `skills/spacepro/SKILL.md` 的协议参考附录；新增协议时要求每个适配器附「官方文档 URL + 开源参考 + 许可证 + 靶场验证」四要素。

### GazeDrop

- GazeDrop 的凝视锁定（1.0s 对视 + 4 符号印记）与 NetSight 的 dwell/FSM 应共享同一套「凝视渐进披露」参数与组件语言；N4 的标记码内容可直接用 `gazedrop://beam` 深链携带绑定上下文（如 `gazedrop://beam?kind=nsbind&device=...&anchor=...`），实现「把设备绑定关系像文件一样投递给头显/另一台设备」。
- GazeDrop 的 LocalSend v2.2 生态与本报告协议族互补：文件投递走 LocalSend/HTTP，设备控制走 NetSight；「看一眼设备 → 凝视 → 把刚收到的视频/图片投到该设备（DLNA/Cast/AirPlay）」是 GazeDrop 与 N2/N5 的联合演示闭环。
- QR 码生成可由 kit CLI 提供（`spacepro netdeck bind-qr --device <id>`），码面同时含配对/绑定令牌与桥地址，注意令牌一次性与过期。

### HoloVoice

- HoloVoice 的离线 ASR（sherpa-onnx + SenseVoice）是协议动作的自然语言入口：「打开客厅灯」「把门口摄像头画面调出来」「投到电视」→ 经 kit MCP/NetSight 解析为 HA `light.turn_on`、ONVIF/RTSP 源选择、DLNA/Cast 路由；语音回执复用 HoloVoice 字幕 WS 在设备锚点旁显示。
- 本报告第 10 节的屏幕 OCR/声音事件（`iot-hack.md` EarHouse）可与 HoloVoice 的 4 麦 DOA/声纹融合；BLE/HA 事件作为声源/设备位置的权威锚点。
- 注意语音指令属于「间接写操作」，必须经过与凝视相同的确认闸门（高危动作 Hold-to-Breach 或语音二次确认词），并在审计中记录 ASR 文本与置信度。

### NetSight（主体）

- 路线 C 不变，本报告为其补齐外部协议地图与 2026 生态变更：**优先做 N1 靶场与 N4 标记/Mesh 闭环（比赛主线），并行 N2 DLNA（补最大控制缺口）与 N3 Matter 换代（防文档过期）**；N5/N6/N7/N8 按赛后或赛期切片排期。
- 产品口径继续遵守 `NETSIGHT_DIRECTION.md` §5 的三句统一话术：网络发现与协议控制是真的；空间对齐用标记/Mesh + 一次确认；写操作有白名单/scope/长按/审计。本报告的学术与竞品证据（Lumos/ArcIoT/IRIS/HomePanel MR）可用于 README「为什么我们不承诺 AI 自动认出任意设备」的技术说明，反而增强可信度。
- 工程治理：Matter 适配器加 matterjs-server 兼容测试；DLNA/VNC/AirPlay sidecar 的许可证隔离写进 `docs/PROTOCOL.md`；新增协议适配器必须有诚实错误路径（延续「不返回假帧」测试文化）。

### Neon Coaster

- Neon Coaster 是 MR 游戏，与 IoT 协议无直接依赖，但两点可复用：(1) 其眼动锁定/捏合/暗角/舒适度组件可抽成共享的「凝视交互包」供 NetSight/GazeDrop 的 dwell 环与 Hold-to-Breach 使用，保证全矩阵交互一致性（WhiteGlass 门禁）；(2) 派对围观场景可走 N2/N5 的 DLNA/Cast/AirPlay 把游戏画面/计分卡投到客厅电视或手机，形成「头显里玩、电视上围观」的传播闭环——这与 `vr-game-inspo.md` 中 Laser Dance 围观传播逻辑一致。
- 不建议在赛期给 Neon Coaster 加 IoT 控制支线，避免稀释主力。

### Persona / Buffin / OpenLark 客户端

- 这些 Agent 客户端应通过 **kit MCP**（而非各自直连协议）获得设备能力：`spacepro_netdeck_*` 工具 + GeoBind `geo.resolve/context` 让 Agent 能回答「我面前这台摄像头是什么、能不能看」「把客厅灯调成影院模式」并在空间面板展示审批卡；Agent 的工具调用与 NetSight confirm token 串联，实现「Agent 提议 → 头显凝视审批 → 桥执行 → 回验」的 Agentic 闭环（对齐 Agent Deck 叙事）。
- OpenLark 相关客户端继续遵守既有边界：只用脱敏测试账号与公开协议，不写入任何雇主/公司数据；本报告的家庭协议场景与工作数据完全隔离，演示一律用自建靶场。
- Persona/Buffin 的空间多窗可把 NetSight 设备卡/视频窗作为一类「空间面板」纳入同一窗口管理与布局记忆。

### 空间小游戏矩阵

- 《注视即魔法 / 眼神退退退！》《EyePlay 视线游乐场》的凝视蓄力/锁定 FSM 与 NetSight `GazeOpticsFsm`（420ms 快速 dwell / 2000ms 极客湾模式）可共用状态机与调参基线；眼动不可用的手柄降级路径也一致。
- 《桌面山海塔防》等可把「真实设备锚点」作为可选场景元素（例如塔防基地锚在真实路由器/电视旁），但核心玩法不依赖协议栈。
- HomeBreach 式《Breach Protocol》教育小游戏（`iot-hack.md` Top 3）与本报告协议体检天然结合：码表通关后只对 N1 靶场执行只读演示利用（无认证 RTSP 快照、UPnP 映射枚举），把协议地图变成可玩的安全教学；商店版去掉利用执行，开源版 + 侧载承载完整能力。

---

## 待验证

1. **PICO 相机通路（Day1 闸门，最高风险）**：普通 Camera2 以侧载 App + `CAMERA` 运行时权限能否打开两路 RGB VST（camera-id=0，1920×1080@30，scrcpy 身份下实测 28.67fps、旋转 180°）；OpenXR `XR_PICO_camera_image` 在 NDK/Kotlin 路径的帧格式、内外参与 Acquire 延迟；SpatialML `:readback` 能否回读可用于 OpenCV/ZXing 的 YUV/RGB 帧。三路径全失败且 Mesh 求交不可用则触发 `NETSIGHT_DIRECTION.md` 路线 B。
2. **Spatial Compose 6.3.4 纯 Kotlin 能否直接拿相机帧**（Dokka 模块无独立 camera 包，见 `pico-official-dev.md:204`）；WebSpatial/WebView 中 `getUserMedia` 是否暴露 VST 相机。
3. **matterjs-server 兼容性实测**：NetSight `matter.go` 对 `ws://host:5580/ws` 的 `server_info/start_listening/device_command/read_attribute` 在 matterjs-server stable（支持 Matter 1.6）上的行为；commission 命令是否需要改走 `@matter-server/ws-client` 或 HA；Matter 1.5 摄像头 WebRTC 流能否经 go2rtc/WHEP 被 `stream` 包消费。
4. **米家真实链路**：2026 年米家 App/云 API 下 token 提取器（最后推送 2025-11）与 `miiocli cloud` 的可用性；MIoT-Spec V2 对目标演示设备（灯/插座/摄像头）的 siid/piid 覆盖；NetSight miio 适配器在真实 token 下的 `miIO.info` 与一条写链路 E2E（仓库目前只有 mock 单测）。
5. **DLNA 靶场与真机兼容**：Go SOAP 适配器对主流电视（三星/LG/小米/索尼）与模拟 DMR 的 AVTransport/RenderingControl 差异；GENA 回调在头显/桥跨网段时的可达性（HA 文档的回调 URL/NAT 问题同样适用）。
6. **AirPlay/Cast sidecar 实测**：UxPlay 在用户 macOS（Apple Silicon）上的构建/延迟与 GStreamer 管道到 NetSight 流的接入方式；GPL 进程隔离的具体 IPC；openchromecast 对 VLC/pychromecast 之外发送方（尤其真实手机 Cast SDK）的兼容性；Stock YouTube 证书限制是否有合规绕过（不做）。
7. **VNC/RDP 空间窗**：PICO Spatial Compose WebView 对 noVNC Canvas/触摸/剪贴板/键盘的支持与帧率；websockify/Go 代理在无线链路的延迟；RDP 经 guacd 的资源占用。
8. **BLE**：Android 16/PICO OS 6 上 `BluetoothLeScanner` 在头显前台服务的扫描率与 `neverForLocation` 对 MiBeacon/iBeacon 的过滤实际影响；BLE Channel Sounding 第三方 API 是否存在；MiBeacon v4/v5 bindkey 在演示传感器上的获取流程。
9. **视觉对位**：自训家庭设备检测器在 SM8850P NPU（LiteRT/QNN）上的帧率/精度/热；PP-OCR 移动端对铭牌/数码管的识别率；屏幕指纹对账在「同画面多源」下的误匹配；ArcIoT 式 RSSI+IMU 相对定位在头显多天线/佩戴姿态下的有效性。
10. **社区与生态**：Reddit 本次 403 未取证，需在网络允许时用 `reddit.com/r/PicoXR/search.json`、`r/HomeAssistant` 复核 NetSight/CyberDeck/「PICO Space Pro home automation」讨论；持续监控极客湾是否开源 CyberDeck（`geekerwan.md` 待验证项）；Matter 1.6 规范与认证设备清单、ONVIF Profile T 迁移节奏；所有 star/版本号为 2026-12-04 快照，对外引用前复核。
11. **法律/合规**：各开源许可证在最终分发形态（Vibe Lab/Store APK vs 开源 CLI/桥）下的义务清单（尤其 GPL sidecar 的隔离声明、MPL noVNC 的文件级 copyleft、AGPL RustDesk 不集成）；摄像头/BLE/多播/局域网凭据的权限用途说明与隐私政策（T43 交付物）。

---

*本报告只写入指定文件；所有外部事实均附来源编号或 URL，代码状态以 2026-12-04 本地只读核对为准。报告不构成对任何设备安全性的攻击指导；所有探测与控制应限于用户自有或已明确授权的网络与设备。*

> **2026-12-04 独立事实核查复核**：来源表全部 48 个 URL 经 curl 抽查均可达（HTTP 200）；26 个 GitHub 仓库的 star 数、许可证、归档状态与推送日期经 GitHub API 逐项比对，绝大多数与快照一致。按一手证据更正/精确化的条目：`mrfyda/rs-matter-server` 最近推送日期（实为 2026-11-29，非 2026-12-02）、ONVIF Core Specification 链接 PDF 当前版本（实为 Ver. 26.06 / 2026-06，原 v25.12 为过时题录）、python-matter-server 归档日期归属（GitHub 归档横幅 Jun 23 2026，README 横幅只声明 8.1.2 终版与迁移）、openchromecast 验证范围（VLC 仅音频链路端到端、视频路径未实测）；ArcIoT 会议（PerCom 2021 Workshops）与 IEEE LCN 2025 demo（DOI 10.1109/LCN65610.2025.11146378）经 CrossRef 补证；UxPlay v1.73.6、HA 各集成文档参数、CSA 1.5/1.5.1 日期与特性、Lumos 44 设备/95%/1.5m、IRIS 23 人/16–24h 等引用原话均与来源一致。本地代码引用（端口常量、行号、409/791/774/486/256 行数、`Q990H` 夹具、1.65m 投影、Media3 1.5.1）在 `Boulea7/netsight-mr` HEAD `c0b3339` 逐一核对相符。已清除示例占位人名与本机设备舰队等个人环境表述；全文无手机号、住址、凭据或雇主/公司内部信息。
