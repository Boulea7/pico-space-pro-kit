# 局域网文件互传开源协议与实现调研：LocalSend、KDE Connect、PairDrop、Quick Share、OpenDrop 与 GazeDrop 互通设计

> 调研日期：**2026-12-04**（所有仓库元数据、协议文本、官方支持页均为当日抓取/核验）。
> 调研主题：局域网文件互传的开源协议与实现（LocalSend、KDE Connect、PairDrop/Snapdrop、Quick Share/Nearby Share 开源实现 rquickshare/NearDrop/QNearbyShare、AirDrop 开源实现 OpenDrop），GazeDrop 如何与之互通，以及 AirDrop/Quick Share 发送进度与回执的交互设计细节。
> 方法：直接读取各协议规范原文与主流实现源码（GitHub API/raw）、Apple/Google 官方支持页与官方安全博客、Wikipedia 与学术论文页、Hacker News Algolia 公开 API 的高赞讨论与评论。本轮会话的 WebSearch 预算被同机其他并行 agent 耗尽，故全部检索改走「已知权威 URL 直取 + `gh` + 公开 API」，未使用任何搜索引擎绕行。
> 与本仓已有文档的分工：`gazedrop-xr/docs/PROTOCOL.md`（`GAZEDROP-PROTO-1`）已经完整定义 GazeDrop 自有 mDNS 发现、X25519 Cyber-Sigil、分块上传、Consent Gate 与 receipt 状态机，本报告**不重复其字段**，只做外部协议对标、互通路线与交互评审；本仓 [`WIRELESS_AND_NETWORKING.md`](../../networking/WIRELESS_AND_NETWORKING.md) 记录 AWDL 周期性跳信道等本机网络坑，本报告不重复。
> 证据分级：【官方规范/源码】【官方文档】【学术】【媒体】【社区用户经验】【百科综述】。协议端口、端点、报文类型等硬事实一律以规范或源码为准；体验类结论标注来源性质。

---

## 结论速览

1. **五条路线的协议复杂度差一个数量级，GazeDrop 应优先打通 LocalSend，而不是 AirDrop 或 Quick Share**。LocalSend 协议 v2.2 只有「UDP 多播公告 + 一个 HTTPS REST 服务 + `prepare-upload`/`upload`/`cancel` 三个端点 + 每文件 token」，默认端口 `53317`，自签证书、可选 6 位 PIN、SHA-256 校验，且生态有 **102,097 stars** 的官方 Flutter 应用（iOS/Android/Windows/macOS/Linux + Web）和多个可直接复用的 MIT/Apache Go 实现（[LocalSend Protocol v2.2](https://github.com/localsend/protocol)、[localsend/localsend](https://github.com/localsend/localsend)，GitHub API 核验 2026-12-04）。GazeDrop `gazedropd` 已是 Go + HTTP/WS + mDNS + 分块 + SHA-256 + 同意门禁 + receipt，加一个 LocalSend 驱动是**中等偏小工作量（M 偏 S）**。
2. **LocalSend 的「先同意、后传字节」语义与 GazeDrop 现有的「先暂存、后审批」不同，适配器必须在 `prepare-upload` 阶段挂起并唤起 Consent Gate**：LocalSend 接收方在 `prepare-upload` 响应里给出 `sessionId` 和每文件 token，即代表用户已接受；拒绝返回 `403`、PIN 不对返回 `401`。GazeDrop 对接时应把 LocalSend 的 prepare 映射为一次「传输前同意」（Holographic Gate），批准后才发 token，上传字节直接进现有 staging/校验/落盘管线。这样 GazeDrop 能同时保留自己更强的「送达后回执（saved/rejected）」语义。
3. **AirDrop 在 PICO（Android 16）上直接互通基本不可行，但在 Mac 伴随机上用 OpenDrop 做「AirDrop 出站桥」是 S 级巧招**。AirDrop 独占 Apple 私有 AWDL 链路层（802.11 Action Frame + 临时 IPv6），OpenDrop 源码确认默认端口 `8771`、mDNS 服务 `_airdrop._tcp.local.`、端点 `/Discover` `/Ask` `/Upload`、默认网卡 `awdl0`（[seemoo-lab/opendrop](https://github.com/seemoo-lab/opendrop) 源码 `opendrop/config.py`、`server.py`、`client.py`）。NearDrop 作者明确判断在 Android 上实现 AirDrop「nigh-impossible」，需驱动/原始帧/root/定制内核（[grishka/NearDrop README](https://github.com/grishka/NearDrop)）。但 Mac 本身有 `awdl0`，`gazedropd` 可以独立进程调用 `opendrop send` 把文件 Beam 给 iPhone/Mac，接收端看到的是**原生 AirDrop 同意弹窗与进度**——这是 GazeDrop 演示「对视/一键发给苹果设备」最快的路径。
4. **Quick Share/Nearby Share 协议是五者中最重的**：mDNS 服务 `_FC9F5ED42C8A._tcp.` + UKEY2 ECDSA 密钥交换 + AES-256-CBC/HMAC-SHA256 SecureMessage 层 + Protobuf 多层封装 + 4 位 PIN + 10 秒 keep-alive + 分块 payload（[NearDrop PROTOCOL.md](https://github.com/grishka/NearDrop/blob/master/PROTOCOL.md)，作者从 Chromium 与 GMS 反编译整理）。好消息是有 Unlicense 的 NearDrop（Swift/macOS）、GPL-3.0 的 [rquickshare](https://github.com/Martichou/rquickshare)（Rust，Linux/macOS）、MIT 的 [QNearbyShare](https://github.com/vicr123/QNearbyShare)（Qt/C++）三份参考；且 Nearby 的 mDNS 设备类型枚举里 **`6 = XR device`**，协议层早已为 XR 设备预留图标类型。
5. **最大的行业变量是 2025-11-20 Google 官方让 Quick Share 原生兼容 AirDrop**：首批 Pixel 10 系列，iPhone 需 iOS 26+ 且 AirDrop 设为「Everyone for 10 Minutes」，流程为 Android Share → Quick Share → 选 Apple 设备 → Apple 端 AirDrop 通知接受，**原生流程无 PIN**，靠当面核对设备名 + 接收批准；Google 安全博客称核心收发/解析层用 Rust 编写、直连 P2P、「不是 workaround」、经 NetSPI 独立评估（[Google 官方博客](https://blog.google/products/android/quick-share-airdrop/)、[Google Security Blog](https://blog.google/security/android-quick-share-support-for-airdrop-security/)、[Google 支持页 answer/9286773](https://support.google.com/android/answer/9286773?hl=en)）。支持页（©2026）已把资格扩到 Pixel 8a 及以后（Android→Apple）、Pixel 9 及以后除 9a（Apple→Android 接收），以及三星/OPPO/一加/vivo/小米/荣耀/传音/摩托罗拉部分机型；不支持的 Android 走 **QR 码 + Google 服务器网页中转**（链接 24 小时有效、单会话 ≤1000 文件、对 Apple 每 24h ≤10GB、最多 20 个接收者）。
6. **Apple 在 2026 年又加了一道「AirDrop 代码」配对层**：Apple 官方 Mac 用户指南明确，运行 iOS/iPadOS/macOS **26.2 或更高**的设备，非联系人发送方必须使用接收方设备上显示的 AirDrop 代码（接收方点 Continue → 出码 → 当面转告 → 发送方输入），30 天内免再输，接收方可在「通讯录 → 其他已知」里 Forget This Person（[Apple Mac User Guide: Use AirDrop to send items to nearby devices](https://support.apple.com/guide/mac-help/use-airdrop-to-send-items-to-nearby-devices-mh35868/mac)，2026-12-04 抓取）。这与 GazeDrop 的 Cyber-Sigil 带外核验是同一设计方向，也意味着 OpenDrop 桥对 iOS 26.2+ 的兼容性需要实测（见待验证）。
7. **交互设计上，成熟产品的进度反馈已经收敛为「五幕状态机」**：发现设备 → 配对/核验（AirDrop 代码 / Nearby 4 位 PIN / PairDrop 6 位码或 QR / GazeDrop 四符号 Sigil）→ 等待接收方同意 → 字节传输（百分比 + 已传/总大小 + 速度/ETA + 可取消 + 后台通知）→ 完成与回执。PairDrop 源码把状态显式分为 `prepare`（打包/哈希，进度 0→0.8）、`wait`（请求已发、等待同意，进度归零）、`transfer`（DataChannel 分块，接收方每 0.5% 回传进度）、`process`（组装/校验/ZIP）（[PairDrop network.js](https://github.com/schlagmichdoch/PairDrop/blob/master/public/scripts/network.js)）；KDE Connect 发送端每 **500ms** 回调一次百分比，并用 `kdeconnect.share.request.update` 携带 `numberOfFiles`/`totalPayloadSize` 做批量总进度（[KDE Android SharePlugin.kt](https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/plugins/share/SharePlugin.kt)、[LanLink.kt](https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/backends/lan/LanLink.kt)）。
8. **GazeDrop 现有的 17 态 `TransferPhase` + `recipient_decision` + `receipt_check` 在回执粒度上其实领先所有五个参照系**：AirDrop/Quick Share/LocalSend/KDE/PairDrop 的协议都只保证「字节传完 + 校验」，「对方是否真的点了保存」要么靠同意前置（LocalSend/PairDrop/KDE 的 accept 在传前），要么没有回执（AirDrop/Quick Share 传完即结束）。GazeDrop 已区分 `deliveredOnly`（仅送达）/`saved`（对方已保存）/`rejected`/`unavailable`（回执不可达）/`expired`（配对过期），Web 组件 `TransferProgress.tsx` 还带完整 ARIA `progressbar` 语义。下一步不是重做进度条，而是把这套状态**翻译成用户能感知的「三段确认」叙事**并补齐速度/ETA、批量总进度、取消传播与回执时间线。
9. **社区痛点就是 GazeDrop 的产品机会**：HN 高赞讨论反复出现 AirDrop「经常看不到设备、多 Mac 用户时显示两个同名设备且不告诉是哪个用户」「依赖双方同一 Wi-Fi/蓝牙组合混乱」；LocalSend 被评价「比 AirDrop 可靠但 UX 还能改进」；大量用户明确想要「不装 App、浏览器就能收」和「无基础设施的 ad-hoc 直连」（[HN 47933208](https://news.ycombinator.com/item?id=47933208)、[HN 20735462](https://news.ycombinator.com/item?id=20735462)、[HN 37938183](https://news.ycombinator.com/item?id=37938183)）。GazeDrop 的「XR 雷达 + 对视锁定 + 全息同意门 + 多协议适配器 + 浏览器兜底」正好把这些痛点做成差异化。
10. **参赛与上架叙事直接成立**：PICO Space Program 中国区提交截止 2026-12-19，GazeDrop 已被列为 Spatial 赛道主攻作品（见本仓 [`docs/research/claude-sweep/pico-contests.md`](pico-contests.md) 点子 1）。「一个 XR 应用同时说 LocalSend/KDE/AirDrop(经 Mac 桥)/Quick Share 四种方言、带最强送达回执」是极少见的**协议互操作 + Agentic Workflow** 叙事，既符合大赛「开源/二次开发加分」，也能作为 PICO Store 里「空间版万能快传」的长期付费/引流支点。

---

## 详细发现

### 1. 五个协议族的硬事实对照

| 维度 | LocalSend v2.2 | KDE Connect | PairDrop | Quick Share / Nearby Share（LAN 逆向） | AirDrop / OpenDrop |
| --- | --- | --- | --- | --- | --- |
| 主导实现与规模 | 官方 Flutter 应用 [102k★](https://github.com/localsend/localsend)（Apache-2.0，2026-12-02 仍推送）；协议仓 [localsend/protocol](https://github.com/localsend/protocol) | [kdeconnect-kde](https://github.com/KDE/kdeconnect-kde) 4.2k★（2026-12-03 推送）+ Android/iOS/桌面全平台；GPLv2/v3 | [PairDrop](https://github.com/schlagmichdoch/PairDrop) 12.0k★（GPL-3.0，2026-11-26 推送），Snapdrop 的活跃 fork | [NearDrop](https://github.com/grishka/NearDrop) 6.4k★（Unlicense）、[rquickshare](https://github.com/Martichou/rquickshare) 3.7k★（GPL-3.0）、[QNearbyShare](https://github.com/vicr123/QNearbyShare)（MIT） | Apple 闭源；[OpenDrop](https://github.com/seemoo-lab/opendrop) 10.0k★（GPL-3.0，2026-08-17 推送） |
| 发现 | UDP 多播 `224.0.0.167:53317` 公告 JSON；HTTP `POST /api/localsend/v2/register` 双向注册；HTTP 直连/网段扫描兜底 | UDP 广播 **1716** 身份包（桌面 `lanlinkprovider.h:76` 与 Android `LanLinkProvider.kt:667` 一致）；新版 mDNS `_kdeconnect._udp` | 依赖 Node 信令服务器的 WebSocket  presence；自托管时「所有私网 IP 对等体互相可见」；公网房间/配对靠服务器 | mDNS `_FC9F5ED42C8A._tcp.`（接收方=server 广播）；Android 常态不广播，需 BLE（UUID `fe2c`）触发或 QR | mDNS `_airdrop._tcp.local.` over **AWDL** 网卡（默认 `awdl0`），默认 TCP **8771**；BLE 触发接收方 |
| 传输 | HTTPS REST，`prepare-upload` 拿 `sessionId`+每文件 `token`，`upload` 裸字节可并行；支持 `cancel` | TLS JSON 行控制通道 + **独立 TLS payload 连接**（发送方开 ≥1739 端口，包内带 `payloadTransferInfo.port`，接收方回连拉取） | WebRTC DataChannel 直传分块；WebSocket 仅信令与 `ws-chunk` 兜底；可自建 STUN/TURN | TCP + 4 字节大端长度前缀；UKEY2 密钥协商后 AES-256-CBC + HMAC-SHA256 加密的 Protobuf 帧；offset/LAST_CHUNK 分块 | HTTPS（自签证书 + 内置 Apple 根 CA）；`/Discover`→`/Ask`→`/Upload`，文件打 libarchive 归档流 |
| 配对/核验 | HTTPS 自签证书，fingerprint=证书 SHA-256 做 TOFU 记忆；可选 `?pin=`（接收端显示 `The PIN is "xxxxxx"`，发送端输入） | 自签 TLS 证书 + 配对确认（TOFU），可信设备间 payload 也走 TLS | 6 位码/QR 持久配对（共享 secret，跨网络可发现）；5 字母临时公共房间；配对设备可 `auto_accept` | UKEY2 派生 4 位 PIN 供带外比对；QR 路径用 ECDSA 公钥 + HKDF 派生 token/密钥；新 AirDrop 互通路径无 PIN | 联系人模式需 Apple 签名证书 + Apple ID 校验记录；「Everyone」模式免联系人；iOS/macOS 26.2 起非联系人新增 AirDrop 代码 |
| 同意模型 | prepare 阶段接收方决定接受/部分接受/拒绝/PIN；接受后才传字节 | `kdeconnect.share.request` 到达后接收端通知/任务队列处理（可批量） | `request`（含文件头）→ 接收端弹窗 → `files-transfer-response{accepted}`；配对可自动接受；每 peer 同时只处理一个请求 | `Introduction`（文件清单）→ 接收方弹窗 → `Response{ACCEPT/REJECT}`（另有 `NOT_ENOUGH_SPACE`） | 真实 Apple 设备弹原生 Accept/Decline；OpenDrop 自己的 receiver 无状态、自动接受 |
| 进度/回执 | 发送方按 HTTP 写字节计进度；SHA-256 不符 `422`；无「对方已保存」回执 | 发送端 500ms 百分比回调；`share.request.update` 批量总数；payload 完成即结束 | 显式 prepare/wait/transfer/process 相位；接收方每 0.5% 回 `progress`；每文件 `file-transfer-complete` 并校验名/大小；全部完成触发 ZIP 下载 | 分块 offset 进度；10s keep-alive；Android 原生 UI 有速度/通知控制；协议层无保存回执 | Apple 原生 UI 有进度环/条；完成即送达；同 Apple ID 自动接受 |

### 2. LocalSend：协议最简单、生态最大、最适合 GazeDrop 做第一个互操作驱动

LocalSend 协议目标是「不依赖任何外部服务器的简单 REST 协议」，且「只需要一方启动 HTTP 服务器」（[LocalSend Protocol README](https://github.com/localsend/protocol)，当前规范 **v2.2**）。

**发现与端口**【官方规范】：默认多播组 `224.0.0.167`、UDP 端口 `53317`（规范特别说明用 `224.0.0.0/24` 段是因为部分 Android 设备拒绝其他多播组）；HTTP/TCP 默认同为 `53317`。App 启动向多播组发公告 JSON：`{alias, version:"2.0", deviceModel, deviceType: mobile|desktop|web|headless|server, fingerprint, port, protocol:"http"|"https", download:true, announce:true}`；其他成员先向源发 `POST /api/localsend/v2/register` 回带自己的身份，也可用 UDP 多播回复。旧版 HTTP 发现直接 `POST /register`。官方 App 的防火墙说明同样放行 TCP+UDP `53317`，并说明 TLS 证书「每次设备启动时即时生成」（[localsend/localsend README](https://github.com/localsend/localsend)）。

**传输三段式**【官方规范】：

1. `POST /api/localsend/v2/prepare-upload`：body 为 `info`（发送方身份）+ `files` map，每个文件 id 对应 `{fileName, size, fileType, sha256?, preview?, metadata?{modified,accessed}}`；PIN 用查询参数 `?pin=123456`。响应 `{sessionId, files:{<fileId>: <fileToken>}}`。错误码语义完整：`204` 无需传输、`400` 非法 body、`401` 需要/错误 PIN、`403` 拒绝、`409` 被另一个会话阻塞、`429` 限流、`500`。
2. `POST /api/localsend/v2/upload?sessionId=..&fileId=..&token=..`：裸二进制 body，**多个文件可并行调用**；`403` 表示 token 或 IP 无效，`422` 表示 SHA-256 不匹配（v2.2 新增，见 [CHANGELOG](https://github.com/localsend/protocol/blob/main/CHANGELOG.md)）。
3. `POST /api/localsend/v2/cancel?sessionId=..`：取消会话。

**无 App 接收方的兜底（Download API）**：发送方自己起 HTTP 服务，把 `http://<ip>:<port>` 给接收方用浏览器打开；规范明确这里用**明文 HTTP**，因为浏览器拒绝自签证书；流程是 `POST /api/localsend/v2/prepare-download`（返回文件元数据 + sessionId）→ `GET /api/localsend/v2/download?sessionId&fileId`。这与 PairDrop 的浏览器模式、Quick Share 的 QR 网页中转是同一类「零安装兜底」思路。

**PIN 的真实交互**【官方源码】：LocalSend 的英文文案里，接收设置 `settingsTab.receive.requirePin` 复用 Web Share 的 `Require PIN`，提示文案 `webSharePage.pinHint = "The PIN is \"{pin}\""`，发送端弹窗标题 `dialogs.pin.title = "Enter PIN"`，错误为 `web.invalidPin = "Invalid PIN"`（[localsend en.json](https://github.com/localsend/localsend/blob/main/app/assets/i18n/en.json)）。即 PIN 是接收端展示、发送端输入的带外共享秘密，而非协议层配对密钥。

**v3 正在加认证**【官方规范草稿】：[`localsend/protocol/v3/`](https://github.com/localsend/protocol/tree/main/v3) 目前只有时序图，显示 v3 流程在发现后增加 `POST /api/localsend/v3/nonce`（双方交换 nonce，组合为 `sender_nonce || receiver_nonce`），再做带 token 的重新注册。Go 实现 localgo 标注「LocalSend-v2.2 完整，v3 planned」（[bethropolis/localgo](https://github.com/bethropolis/localgo)，MIT，2026-11-24 仍活跃）。结论：**现在按 v2.2 实现即可，把协议版本号和 nonce 扩展点留好**。

**可复用的 Go 积木**【开源代码】：

- [bethropolis/localgo](https://github.com/bethropolis/localgo)（MIT，22★）：完整 v2.2，含自签 HTTPS、PIN、fingerprint TOFU、多播 + HTTP 兜底 + CIDR 扫描、多文件并发进度、带 QR 的 Web Share。
- [mattjoyce/localsend-go](https://github.com/mattjoyce/localsend-go)（Apache-2.0）：库 + CLI + 无头 daemon 三合一，面向 AI agent/自动化，README 称已与官方移动端完成「discover → register → prepare-upload → upload → verified-receipt」真机往返，传输核心无 daemon 依赖。
- [linychuo/localsend-hub](https://github.com/linychuo/localsend-hub)（MIT）：高性能接收端，RSA-2048 自签证书、v2 多播公告、流式接收、重名自动加时间戳、按 `{sender_fingerprint}/YYYY/MM/` 归档、管理面板。

GazeDrop 自身是 MIT（`gazedrop-xr/LICENSE`，Copyright 2026 GazeDrop XR Contributors），pico-space-pro-kit 也是 MIT，因此直接参考/依赖上述 MIT/Apache 代码没有 copyleft 风险；而 PairDrop/OpenDrop/rquickshare/KDE Connect 是 GPL 系，**只能读协议、做干净室实现或作为独立进程调用，不能拷代码进 MIT 仓库**。

### 3. KDE Connect：JSON-over-TLS 控制通道 + 独立加密 payload 通道

KDE Connect 是「设备通信瑞士军刀」（剪贴板、通知、远程控制、文件分享），其 LAN 协议是五个里最「工程化」的。硬事实来自当前源码【官方源码】：

- **端口**：桌面端 [`core/backends/lan/lanlinkprovider.h`](https://github.com/KDE/kdeconnect-kde/blob/master/core/backends/lan/lanlinkprovider.h) 第 76–78 行 `UDP_PORT = 1716`、`MIN_TCP_PORT = 1716`、`MAX_TCP_PORT = 1764`；Android 端 [`LanLinkProvider.kt`](https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/backends/lan/LanLinkProvider.kt) 第 667–670 行同值，并定义 `PAYLOAD_TRANSFER_MIN_PORT = 1739`。社区防火墙文档常写 1714–1764 区间（如 [mconnect](https://github.com/bboozzoo/mconnect) README 称其 daemon 监听 `0.0.0.0:1714` UDP），但 KDE 官方源码的发现端口是 **1716**。
- **发现**：UDP socket 绑定 1716（`ShareAddress`），启动与网络变化时向 `QHostAddress::Broadcast` 及各子网广播地址发 identity 包；Android 新版另有 [`MdnsDiscovery.kt`](https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/backends/lan/MdnsDiscovery.kt)，mDNS 服务类型常量为 `_kdeconnect._udp`，并处理 Android 12+ 的本地网络权限与「不可信网络不发现」策略。
- **控制通道**：TCP 连上后升级 TLS（Android 用 `SslHelper.convertToSslSocket`），之上是**换行分隔的 JSON 报文**（`readLineBounded` + `MAX_PACKET_SIZE`），信封为 `NetworkPacket{type, body}`；socket 开了 TCP keepalive（`TCP_KEEPIDLE=4`、`TCP_KEEPINTVL=5`、`TCP_KEEPCNT=6`、`TCP_USER_TIMEOUT=18`）。
- **文件传输**（[`SharePlugin.kt`](https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/plugins/share/SharePlugin.kt) + [`LanLink.kt`](https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/backends/lan/LanLink.kt)）：分享包类型 `kdeconnect.share.request`，文本/URL 直接放 `text`/`url` 字段；文件包带 `filename`、`size`、`mimetype` 等。发送方若有 payload，先在 ≥1739 开一个 `ServerSocket`，把 `{port}` 放进 `np.payloadTransferInfo` 随 JSON 控制包发出；然后在独立线程 `accept()`（**10 秒超时**），接收方回连后该 payload socket **同样升级 TLS**（`convertToSslSocket(..., isDeviceTrusted=true, clientMode=false)`），发送方按 `PAYLOAD_BUFFER_SIZE` 流式写入，每 **500ms** 回调一次 `onPayloadProgressChanged(percent)`。多文件用 `CompositeUploadFileJob`/`CompositeReceiveFileJob` 批处理，并用 `kdeconnect.share.request.update`（字段 `numberOfFiles`、`totalPayloadSize`）更新批量总进度；接收端同类型批量任务合并到一个 job。
- **配对模型**：自签证书 + 首次连接配对确认（TOFU），可信设备缓存；第三方 Vala 实现 mconnect 把已知设备缓存在 `~/.cache/mconnect/devices`（[mconnect README](https://github.com/bboozzoo/mconnect)）。

对 GazeDrop 的启示：KDE 的「控制通道与大文件 payload 通道分离」与 GazeDrop 现有「控制走 daemon REST/WS、文件走 `/transfers/*`」同构；但 KDE 的 JSON 行 + 插件包类型体系比 LocalSend 重，且要维护证书配对状态机。**KDE 驱动建议排第二优先级**，价值在于接入 KDE Connect 的 iOS/Android/桌面用户与「通知/剪贴板」生态，而非文件传输本身。

### 4. PairDrop/Snapdrop：浏览器 P2P 的交互范式与最完整的进度相位模型

PairDrop 是 Snapdrop 的活跃 fork（Snapdrop 原站依赖一个信令服务器，HN 上用户确认「它只需要作为 WebRTC 信令服务器」，[HN 37938183 评论](https://news.ycombinator.com/item?id=37938183)）。技术栈为原生 HTML/JS + Node.js 后端 + WebRTC/WebSocket，PWA，可用 Docker/Node 自托管并自带 STUN/TURN 配置（[PairDrop README](https://github.com/schlagmichdoch/PairDrop)）。

**发现与房间/配对**【官方 README】：可见性规则是「同一局域网、同一公共房间、或已配对的设备」；自托管 LAN 实例上「所有带私网 IP 的对等体互相可发现」。三种入场方式：① 同 LAN 自动可见；② **5 位字母公共房间码或 QR**（临时，关闭页面即退出）；③ **6 位数字配对码或 QR 的持久设备配对**（基于共享 secret，「无论是否在同一网络都能互相发现」，可在编辑配对设备对话框里设 `auto_accept`、可解除配对）。

**线协议与状态机**【源码 [`public/scripts/network.js`](https://github.com/schlagmichdoch/PairDrop/blob/master/public/scripts/network.js)】：

- WebSocket 信令消息：`pair-device-initiate`、`pair-device-join{pairKey}`、`create-public-room`、`join-public-room{publicRoomId,createIfInvalid}`、`leave-public-room`、`room-secrets`、`ping/pong` 等。
- WebRTC DataChannel 上的应用消息：`request{header,totalSize,imagesOnly}`、`files-transfer-response{accepted,reason?}`、`header`、`partition{offset}`/`partition-received{offset}`、`progress{progress}`、`file-transfer-complete`、`message-transfer-complete`，以及 WebSocket 兜底的 `ws-chunk`。
- 发送侧 `requestFileTransfer()` 先为每个文件构造 `header{name,size,mime}`，期间通过 `Events.fire('set-progress',{status:'prepare', progress:0.8*i/files.length})` 报告准备进度，打包完成置 `progress:1,status:'prepare'`；发出 `request` 后立即 `set-progress {progress:0, status:'wait'}`——**「等待同意」是一个独立相位且进度条归零**。
- 接收侧 `_onFilesTransferRequest()` 的边界处理非常值得抄：同一 peer 已有待决请求时直接回 `{accepted:false}`（每 peer 同时只处理一个请求）；iOS Safari 且 `totalSize >= 200MiB` 时回 `{accepted:false, reason:'ios-memory-limit'}`（Safari 单次约 400MB 内存上限，建议拆 200MB 块）；配对且 `auto_accept` 时自动接受；否则弹原生请求 UI。
- 传输中接收方用 `FileDigester` 重组分块，进度增量达到 **0.5%** 才回传 `progress`（节流）；每个文件组装完发 `file-transfer-complete`，并校验 `fileBlob.size === header.size && name === header.name`，不符则 `_abortTransfer()` 并提示「Received files differ from requested files」；全部文件完成后发 `files-received`，多文件用 zip.js 打成 **ZIP 自动下载**，并触发 `status:'process'`。
- 体验细节：多文件有**总进度条**；传输时用 NoSleep 阻止设备休眠；传输中关闭标签页会警告；移动端通过系统 Share 菜单保存到相册/文件。

PairDrop 的协议要互通需要实现 WebRTC + PeerJS 风格信令 + DataChannel 分块，对 Go daemon 是重投入（Go 有 pion/webrtc 可做，但还要兼容 PairDrop 的信令消息与房间体系）。**更现实的做法不是「说 PairDrop 协议」，而是抄它的交互相位，并给 GazeDrop 加一个 PairDrop 风格的浏览器接收页**（见点子 2）。

### 5. Quick Share / Nearby Share：最重的协议、最大的 Android 生态，以及 2025 年的 AirDrop 官方互通

**背景时间线**【百科综述，关键日期与 Google 官方一致】：Nearby Share 2020-08-04 随 Android 6+ 发布（Android Beam 的继任），2021-06 上 ChromeOS 91，2023-03-31 Windows beta；2024-01-09 Google 与三星宣布把 Nearby Share 与三星 Quick Share 合并为统一的 **Quick Share** 品牌（[Wikipedia: Nearby Share](https://en.wikipedia.org/wiki/Nearby_Share)、[TechCrunch 报道经 HN 索引](https://news.ycombinator.com/item?id=38935391)）。传输介质涵盖 Bluetooth、BLE、WebRTC、Wi-Fi P2P、Wi-Fi Direct 与互联网；可见性为 Everyone / Contacts / Your devices / Hidden；同 Google 账号设备自动接受。

**LAN 协议逆向（最有价值的一手整理）**：NearDrop 作者 @grishka 的 [`PROTOCOL.md`](https://github.com/grishka/NearDrop/blob/master/PROTOCOL.md) 明确说明其依据是 Chromium 源码与反编译的 GMS APK，且只描述 Wi-Fi LAN 路径。要点：

- **角色**：接收方是 server（监听 TCP + 广播 mDNS），发送方是 client。
- **mDNS**：服务类型 `_FC9F5ED42C8A._tcp.`（域名为空）；实例名是 10 字节的 URL-safe Base64：`0x23`（Google 称 "PCP"）+ 4 字节 endpoint ID（4 个随机字母数字）+ 3 字节服务 ID `FC 9F 5E` + 2 保留零字节；服务 ID 来自 `SHA256("NearbySharing") = fc9f5ed42c8a5e9e…`。TXT 记录键 `n` 为 endpoint info：首字节位域（3 bit 版本、1 bit 可见性、**3 bit 设备类型：0 未知/1 手机/2 平板/3 笔记本/4 车/5 折叠屏/6 XR 设备**、1 bit 保留）+ 16 字节设备标识材料 + 可见时以 1 字节长度前缀的 UTF-8 设备名 + 可选 TLV（类型 1 = QR 数据，类型 2 = 厂商 ID，1=三星）。
- **BLE 触发与 QR 绕过**：Android 不会一直广播 mDNS，它等待 BLE 广播（Service UUID `fe2c`，Service Data 前缀 `fc 12 8e 01 42 00…` + 10 随机字节）；macOS 无 API 发这种 service data，所以 NearDrop 用 QR：QR 内容 `https://quickshare.google/qrcode#key=<URL-safe-b64 的 ECDSA 压缩公钥，带 2 字节版本 0 + 1 字节版本 2/3>`；双方用 HKDF-SHA256 从 key 派生 16 字节 `advertisingToken`（info=`advertisingContext`）和 `nameEncryptionKey`（info=`encryptionKey`）；隐藏设备用 AES-GCM（12B IV + 16B tag，AAD=advertising token）加密名字放进 TLV；扫描端据此自动匹配并连接。若在 `PairedKeyEncryptionFrame.qr_code_handshake_data` 里带上 QR 对应私钥对 UKEY2 auth key 的 P1363 格式（R||S，64 字节）ECDSA 签名，可跳过用户确认弹窗。
- **握手与加密**：TCP 上每条 Protobuf 消息前加 4 字节大端长度前缀；先明文 Connection request（含 endpointInfo）与 UKEY2 `ClientInit/ServerInit/ClientFinish`（[Google UKEY2 开源实现](https://github.com/google/ukey2)）；UKEY2 产出 authentication string 与 next protocol secret，再经 HKDF-SHA256（salt 分别为 `SHA256("D2D")`、`SHA256("SecureMessage")`）派生 D2D 双向密钥与 AES-256 加密键（info `ENC:2`）、HMAC 键（info `SIG:1`）。之后所有报文是 SecureMessage：`AES256_CBC` + PKCS7、16 字节随机 IV、`HMAC_SHA256`，内层 D2D message 带独立递增序列号。**4 位 PIN** 由 UKEY2 auth string 按 Chromium `nearby_sharing_service_impl.cc` 的算法生成，Android 在连接成功后显示，接收端同时弹接受框——NearDrop FAQ 记录了「Android 显示 PIN 但 Mac 没反应」多为通知被勿扰拦截（[NearDrop README FAQ](https://github.com/grishka/NearDrop)）。
- **传输与保活**：payload 层 `PAYLOAD_TRANSFER` 帧含 `header{id, type: BYTES|FILE, totalSize}` 与 `chunk{offset, flags(LAST_CHUNK=bit0), body}`，支持多 payload 并行；Android 对每条协商消息会连发「完整消息 + 0 字节 LAST_CHUNK」两帧；`Introduction` 列出文件与 `payload_id`；接收方回 `Response{status: ACCEPT|REJECT|NOT_ENOUGH_SPACE}`；**双方每 10 秒发 `KEEP_ALIVE`，否则 Android 一段时间后断连**——大文件传输时 TCP 自身 ACK 不够，这是多层封装的特殊要求。

**桌面开源实现现状**：rquickshare（Rust + WebKitGTK 托盘，[README](https://github.com/Martichou/rquickshare)）明确「Wi-Fi LAN only」，默认端口随机、可在 `.settings.json` 配 `port`，并**主动发 BLE 广播触发 Android 亮出 mDNS**（需要蓝牙），否则要引导用户用 Google Files 的 Nearby Share 标签或 `com.google.android.gms.nearby.sharing.ReceiveSurfaceActivity` intent；README 仍标 WIP、主要支持 Linux（macOS 有 dmg）。QNearbyShare（Qt6 + Avahi + Protobuf）可作为协议实现的第二参考，测试矩阵显示它能接收 Android 与 Nearby Share Beta Windows、与 NearDrop 互发，但「带 Quick Share 的新设备已不兼容，因为没有已知方法让设备进入接收模式」。

**2025-11 的官方 AirDrop 互通（本轮调研最重要的时效性发现）**：

- 2025-11-20 Google 官方博客宣布 Quick Share 与 AirDrop 互通，**当天起向 Pixel 10 系列推送**（[blog.google](https://blog.google/products/android/quick-share-airdrop/)；HN 同题 886 分 [45994854](https://news.ycombinator.com/item?id=45994854)，The Verge 同日报道「Google cracked Apple's AirDrop」[链接](https://www.theverge.com/news/825228/iphone-airdrop-android-quick-share-pixel-10)）。
- Google 安全博客（Dave Kleidermacher，2025-11-20）强调：使用 AirDrop 的「Everyone for 10 minutes」模式；「**This feature does not use a workaround; the connection is direct and peer-to-peer**」；希望未来支持 Contacts Only；核心通信与数据解析层用 **Rust** 实现以抵御恶意包内存破坏；经过威胁建模、内部红队与 NetSPI 独立评估，称未发现信息泄漏；用户侧控制是「文件必须经你批准才会接收」与「当面核对屏幕上的设备名」；数据不经服务器、不记录（[Security Blog](https://blog.google/security/android-quick-share-support-for-airdrop-security/)）。
- Google 支持页 [`answer/9286773`](https://support.google.com/android/answer/9286773?hl=en)（页脚 ©2026）给出完整口径：Quick Share 支持 Android 6+；AirDrop 侧必须选「Everyone for 10 Minutes」；原生 AirDrop 路径下 Android→Apple 支持 **Pixel 8a 或更新**及「Certain Samsung, Oppo, OnePlus, Vivo, Xiaomi, Honor, Transsion, and Motorola devices」；Apple→Android 接收支持 **Pixel 9 及以后、除 Pixel 9a**（需把 Quick Share 可见性设为 Everyone 10 分钟或停留在 Receive 模式）。流程：Apple 端开 AirDrop 设置 → Android 端 Share → Quick Share → 选 Apple 设备 → Apple 端在 AirDrop 通知里接受；**原生流程没有 PIN/验证码**；建议距离 1 英尺（30cm）内、接收屏解锁；再次点同一设备可取消；离开 Quick Share 页面后传输继续，通知带状态/取消/返回控制；可多选接收者但同时并发仅部分机型支持，否则排队；同 Google 账号自动接受；收到的文件在 Files 的 `Downloads > Quick Share`。
- 不支持原生路径的 Android 走 **QR 码兜底**：Android 点「Use QR code」→ Apple 扫码打开浏览器安全下载页 → 自动开始；链接 **24 小时有效、不可转发**；官方称文件端到端加密并上传 Google 服务器（不占 Google Drive）；限额 **≤10GB / 24h 对 Apple 设备、单会话 ≤1000 文件、最多 20 个 Apple 接收者**；部分文件打包为 `.zip`，视频只能下载不能存相册。2026-02 已有「Quick Share 兼容 AirDrop 扩展到更多 Pixel」的官方社区帖（[HN 47124929](https://news.ycombinator.com/item?id=47124929)）。
- 百科综述称该能力要求 iPhone iOS 26+、需单独的 Quick Share extension app，并点名三星 Galaxy S26、OPPO Find X9 后续支持；另称 iOS 26 在欧盟因监管要求以开放的 **Wi-Fi Aware** 取代 AWDL（[Wikipedia: AirDrop](https://en.wikipedia.org/wiki/AirDrop)）。这两条目前只有百科/媒体口径，列入待验证。

对 GazeDrop 的双重含义：① PICO Space Pro 是 Android 16 / PICO OS 6，理论上属于 Quick Share 的目标平台，但国行 PICO OS 是否带 GMS/Quick Share、能否安装 Quick Share 扩展、SM8850P 机型是否在 OEM 名单，全部需要真机核验；② 即使不实现 Nearby 协议，Google 的「QR + 网页中转 + 24h 链接 + 限额」是一套经过验证的**跨网络/零安装兜底产品范式**，GazeDrop 已有 SSH 反向隧道与 adb reverse，完全可以做自己的「GazeDrop 临时投递页」。

### 6. AirDrop 与 OpenDrop：AWDL 是硬门槛，Mac 桥是软路径

**AirDrop 技术与历史**【百科综述 + 学术】：AirDrop 2011-07-20 随 OS X Lion 首发，iOS 7 引入，现覆盖 iOS/iPadOS/macOS/**visionOS**；它跑在 Apple 私有、未文档化的 **AWDL**（IEEE 802.11  ad hoc 扩展，用 Action Frame/Data Frame，生成临时 link-local IPv6，不依赖 AP 与固定 MAC）之上，传输用 TLS，无文件大小限制；iOS 上启用 AirDrop 会自动开 Wi-Fi+蓝牙；iOS 17+ 支持 NFC 触发（[Wikipedia: AirDrop](https://en.wikipedia.org/wiki/AirDrop)）。协议逆向的学术源头是 Stute 等的 *One Billion Apples' Secret Sauce: Recipe for the Apple Wireless Direct Link Ad hoc Protocol*（MobiCom 2018，[arXiv:1808.03156](https://arxiv.org/abs/1808.03156)，标题/摘要已核验）与 USENIX Security 2019 的 AWDL/BLE 安全分析（MITM/DoS/追踪）；开源 AWDL 实现为 OWL（C），AirDrop 实现为 OpenDrop（Python）。隐私研究发现握手会交换手机号/邮箱的 **SHA-256 哈希**，可被彩虹表反推（Ars Technica 2021-04-24 报道；2024-01 北京司法局委托取证的彩虹表事件）。

**OpenDrop 实现细节**【官方 README + 源码】：

- 定位：GPL-3.0 Python CLI，「protocol-compatible with Apple AirDrop」，可向 iOS/macOS 设备发送；**AirDrop 独占 AWDL，所以 OpenDrop 只支持 macOS 或跑 OWL 的 Linux**；依赖 Python ≥3.6 与 libarchive（macOS 需 `brew install libarchive`）；`pip3 install opendrop`。
- 用户流程：`opendrop find` 浏览附近接收者（输出 `index / 短 hex ID / 名称`，按 index→ID→name 解析）；`opendrop send -r 0 -f file`，CLI 依次打印 `Asking receiver to accept ...` → `Receiver accepted` → `Uploading file ...` → `Uploading has been successful`；v0.13 起 `--url` 可发链接（Apple 接收后开浏览器）；`opendrop receive` 自动接受所有文件并存当前目录。
- 联系人模式：默认「Contacts Only」需要 Apple 签名证书；OpenDrop 现可通过配套的 [airdrop-keychain-extractor](https://github.com/seemoo-lab/airdrop-keychain-extractor) 从 macOS 钥匙串提取 AirDrop 凭据（密钥+证书）支持联系人设备。
- 安全局限（README 自述）：OpenDrop 不做 Apple 对等认证——不校验对端 TLS 证书是否由 `opendrop/certs/apple_root_ca.pem` 的 Apple 根签发，也不验证 Apple ID validation record；其 receiver 因无连接状态而**自动接受**。BLE 触发 macOS/iOS 接收方是已知限制（Apple 设备可能要收到特定 BLE 广播才拉起 AWDL 接口与 AirDrop 服务）。
- 线格式（源码核验）：[`config.py`](https://github.com/seemoo-lab/opendrop/blob/master/opendrop/config.py) 默认 `server_port=8771`、`interface="awdl0"`、`service_id` 为随机 12 位十六进制；[`server.py`](https://github.com/seemoo-lab/opendrop/blob/master/opendrop/server.py) 用 `HTTPServerV6` 监听 `("::", port)`，通过 zeroconf 注册 `<service_id>._airdrop._tcp.local.`（端口被占则 +1 重试），`do_POST` 路由仅 `/Discover`、`/Ask`、`/Upload`；[`client.py`](https://github.com/seemoo-lab/opendrop/blob/master/opendrop/client.py) 用 `ServiceBrowser` 浏览 `_airdrop._tcp.local.`，对接收方 `HTTPSConnection` 依次 POST `/Discover`（plist 二进制，带 SenderID/flags）、`/Ask`（ask plist）、`/Upload`（流式 + 头）。flags 位包括 `SUPPORTS_URL=0x01`、`SUPPORTS_DVZIP=0x02`、`SUPPORTS_PIPELINING=0x04`、`SUPPORTS_MIXED_TYPES=0x08`、`SUPPORTS_DISCOVER_MAYBE=0x80` 等。

**为什么不把 OpenDrop 直接移植到 PICO**：NearDrop README 的判断是 AWDL 工作在 802.11 底层、需要改 Wi-Fi 驱动/原始帧，Android 上「至少需要 root 甚至定制内核」；PICO Space Pro 是量产消费设备、无 root、PICO OS 6 锁 bootloader 概率高，此路不通。但 **Mac 伴随机是 OpenDrop 的原生支持平台**（macOS 自带 `awdl0`），所以「头显 → gazedropd(9499) → Mac 上的 opendrop 适配器 → iPhone/Mac」是架构上最顺的 AirDrop 互通。

### 7. 交互设计拆解：配对—发送—送达—回执的优雅进度条

#### 7.1 五个参照系的完整状态链

| 阶段 | AirDrop（Apple 原生） | Quick Share（Android 原生 + 逆向协议） | LocalSend | KDE Connect | PairDrop |
| --- | --- | --- | --- | --- | --- |
| 发现 | 分享表/ Finder 里的设备头像+名称；依赖 Wi-Fi+BT；「Everyone 10 分钟」临时可见 | 分享表雷达扫描；BLE/mDNS；设备图标含 XR 类型 | 多播列表 + 别名/设备型号；可手动 IP/收藏 | UDP 广播/mDNS 设备列表 + 配对状态 | LAN 自动列表 / 5 字母房间 / 6 位配对码 |
| 配对核验 | 同 Apple ID 自动信任；联系人靠通讯录；**26.2 起非联系人输 AirDrop 代码（30 天记忆）** | UKEY2 后显示 **4 位 PIN** 双方比对；QR 路径密钥绑定；新 AirDrop 路径当面核对设备名 | 证书 fingerprint TOFU；可选 6 位 PIN（接收端展示） | 自签证书 + 配对确认（指纹） | 6 位码/QR 配对共享 secret；房间码一次性 |
| 等待同意 | 接收方原生通知/弹窗 Accept/Decline（Mac Finder AirDrop 窗口内也可） | 接收方弹窗；协议 `Response ACCEPT/REJECT` | prepare 响应即同意/拒绝；App 内文件清单弹窗 | share.request 通知/任务；批量 job | `request` 弹窗（文件数/总大小）；配对可 auto-accept；忙/内存限制自动拒 |
| 传输中 | 头像进度环/Finder 进度条（字节、剩余时间）；可取消；离范围后指南称可经互联网续传 | 分块进度 + 速度；后台通知带状态/取消/返回；10s keep-alive | 每文件并行进度；HTTP 写字节；可 cancel | 500ms 百分比回调；批量总进度 update；payload TLS | prepare(0→0.8)→wait(0)→transfer（接收方 0.5% 回传）→process |
| 完成/回执 | 传完即成功；文件进 Downloads/Photos/Files；无「已保存」回传给发送方 | last chunk 完成；同账号自动接收；无保存回执 | 每文件 HTTP 200 + SHA-256 校验（422）；无决策回执 | payload 流结束即完成；通知 | 每文件 complete + 名/大小校验；全部完成 ZIP 自动下载；`files-received` |

#### 7.2 进度反馈的具体手法（可直接进 GazeDrop 设计规范）

1. **相位必须显式化，且「等待同意」要与「传输中」视觉分离**。PairDrop 把 `wait` 时进度置 0 并显示等待态、`prepare` 用 0→0.8 的不确定→确定过渡，是因为打包/哈希阶段没有真实字节进度却需要反馈。GazeDrop 的 `TransferPhase` 已有 `preparing/uploading/sending/receiving/checking/pending/saving` 等相位（[`gazedrop-xr/web/src/transferState.ts`](https://github.com/Boulea7/gazedrop-xr/blob/ux/consent-first-sharing/web/src/transferState.ts)），建议在 HUD 上把它们归并成用户可懂的五幕：**① 发现/锁定 ② 核验印记 ③ 等待对方同意 ④ 传输（含校验） ⑤ 送达/已保存**，每幕一个节点 + 当前幕内的细进度条，而不是让 17 个技术态直接暴露。
2. **进度条三要素：百分比、`已传 / 总大小`、速率与 ETA**。GazeDrop 的 [`TransferProgress.tsx`](https://github.com/Boulea7/gazedrop-xr/blob/ux/consent-first-sharing/web/src/TransferProgress.tsx) 已渲染百分比与 `formatFileSize(bytes)/formatFileSize(total)`，并正确使用 `role="progressbar"` + `aria-valuemin/max/now` + `aria-valuetext`、失败态用 `role="alert"`——这是公开仓库里少见的无障碍完成度。缺的是**平滑速率与 ETA**（建议用指数滑动平均吞吐，避免 Wi-Fi 抖动导致 ETA 乱跳）和**批量总进度**（KDE 的 `totalPayloadSize` + `numberOfFiles`、PairDrop 的 overall indicator + ZIP 阶段）。
3. **节流与最终更新**：GazeDrop WS 进度已节流 100ms 并补发最终字节（`PROTOCOL.md` §8.3），比 KDE 的 500ms 更密；XR HUD 上建议 100ms 事件只更新数据、UI 渲染按 ~200–250ms 节流，避免空间面板重绘压力。PairDrop 接收方每 0.5% 才回传进度的做法适合「跨设备回传进度」场景（GazeDrop 的 receipt 轮询/WS 可借鉴）。
4. **等待态要有「活着」的证据**：Nearby 的 10 秒 keep-alive 是协议层；UI 层在 `pending_approval` 长时间无响应时应显示「对方可能没看到门禁 / 可重新呼叫 / 可取消」，并像 Quick Share 通知那样提供**取消与回到传输**的入口。GazeDrop 已有 `receipt_check=unavailable/pairing_expired` 的降级文案（`offlineReceipt/expiredReceipt/continueChecking`），应在 HUD 上做成可操作按钮而非纯说明。
5. **同意门要展示决策所需的全部信息**：AirDrop 弹窗给出发送方与文件；LocalSend prepare 携带 `fileName/size/fileType/sha256/preview/metadata`；PairDrop request 带 header 数组与 `totalSize/imagesOnly`；Quick Share introduction 带文件清单。GazeDrop 的 Holographic Consent Gate 应在 `+40dp Z` 面板里显示：发送方 IdentityCard（名称/设备 kind/avatar color）、Cyber-Sigil 四符号与 8 位指纹、每个文件的图标/名/大小/类型/缩略预览、总大小与数量、SHA-256 校验标记，并把「接受/拒绝」做成眼控 dwell + 手柄/捏合的**双重确认**（防止误接受；dwell 用于聚焦，确认用主动手势）。
6. **核验仪式感是 GazeDrop 的差异化资产**：AirDrop 26.2 代码、Quick Share 4 位 PIN、LocalSend PIN、KDE 证书指纹、PairDrop 配对码本质都是「带外共享秘密 + 双方比对」。GazeDrop 的四符号 Cyber-Sigil（`16^4=65,536` + 8 hex 指纹，且有 RFC 7748 测试向量保证 Go/Kotlin/TS 一致）比 4 位数字（10,000 空间）更强且更适合 XR 视觉；建议在锁定瞬间让**两台设备同步放大显示同一组符号**并加一句「请确认两边印记相同」，把 MITM 防护从协议细节变成用户可感知的仪式（参考 UKEY2 auth string 的 PIN 比对 UX 与 Apple 代码的当面转交）。
7. **完成态要区分三个层级**（GazeDrop 已具备数据模型，只需文案/动效落地）：`transfer.completed + sha256_verified` = 字节送达且完整（对应 AirDrop/Quick Share/LocalSend 的终点）；`recipient_decision=saved` = 对方已显式保存（GazeDrop 独有，对应 Consent Gate approve save 后的 receipt）；`dispatched` = 已交给对方 AI agent（Capsule 独有）。建议用三级勾选动效：传输完成（实心圆）→ 校验通过（盾牌）→ 对方已保存（对勾 + 保存路径脱敏提示），并保留可展开的 receipt 时间线（时间戳、digest 前缀、决策、receipt_check 状态）。

#### 7.3 社区对这些交互的真实评价（用户经验，非官方）

- AirDrop 的可靠性与身份歧义是长期吐槽点：HN 高赞评论称 LocalSend「比 AirDrop 可靠，但 UX 还能改进」，并抱怨 AirDrop「经常看不到设备；多个 Mac 用户时把同一台 Mac 显示两次且不告诉你是哪个用户」（[HN 47933208](https://news.ycombinator.com/item?id=47933208)，2026-04，923 分主帖）。OpenDrop 2019 年 813 分讨论里，Mac 间 AirDrop 常要双方切到「Search for an older Mac」才能互见（[HN 20735462](https://news.ycombinator.com/item?id=20735462)）。
- AirDrop 被公认的杀手体验是「自动选择最快可用连接、且不要求双方连同一个 Wi-Fi」（AWDL 直连 + BLE 协调）；有评论以此批评 LocalSend 类方案「不满足不依赖既有 Wi-Fi 网络的标准」（同 HN 47933208）。这正是 GazeDrop 长期应通过 Wi-Fi Direct/Wi-Fi Aware 或 Mac 桥弥补的方向，短期用「同 LAN + mDNS/单播兜底 + adb/SSH 隧道」覆盖。
- 「不想装 App」是跨平台互传的最高频需求之一：HN 评论反复推荐 PairDrop（浏览器、可自托管、信令服务器即可）、web.localsend.org、croc/Magic Wormhole（跨网络）（[HN 37938183](https://news.ycombinator.com/item?id=37938183)）。这支撑「浏览器兜底页 + QR」应作为 GazeDrop 的一等功能。
- Quick Share×AirDrop 新闻下的 HN 评论关注点是硬件门槛（「Pixel 9 一年前的机型缺什么硬件」）与生态锁定（[HN 45994854 评论](https://news.ycombinator.com/item?id=45994854)）；也有人问 Contacts Only 何时支持——与 Google 安全博客的路线图一致。

### 8. GazeDrop 互通的工程路线与许可证边界

GazeDrop 现状（本机 `https://github.com/Boulea7/gazedrop-xr`，MIT，分支 `ux/consent-first-sharing`）：`daemon` 是 Go 1.26 module `github.com/Boulea7/gazedrop-xr/daemon`，内部已有 `discovery`（mDNS `_gazedrop._tcp`）、`handshake`（X25519/Sigil）、`transfer`（单播 + 256KiB 分块 + SHA-256 + staging）、`server`（REST/WS、`peer_relay.go`、receipt 锁与恢复）、`capsule`、`events`、`mcp`、`notify`、`scan` 等包；CLI 侧 `pico-space-pro-kit/internal/gazedrop/gazedrop.go` 已封装 `run/status/peers/send/tunnel` 并支持 `--target-url` 直连。这意味着加协议驱动不需要动核心状态机，只需新增「协议适配器」把外部方言翻译成现有 TransferRecord/InboxItem/WS 事件。

建议的适配器分层：

```text
外部协议驱动 (internal/shareproto/<driver>)
  ├─ localsend/   : UDP 53317 公告 + HTTP /api/localsend/v2/* (server+client)，HTTPS 自签或 HTTP
  ├─ kdeconnect/  : UDP 1716 身份 + TLS JSON 行 + share.request + payload 端口 (二期)
  ├─ nearby/      : mDNS _FC9F... + UKEY2/SecureMessage/protobuf (三期，或仅借鉴 QR 网页)
  └─ airdrop_bridge: 不实现协议，独立进程封装 `opendrop find/send` (macOS 伴随机，feature flag)
        ↓ 统一映射
gazedrop transfer/inbox/handshake 核心（已有）
        ↓
WS 事件 + Web HUD (TransferProgress/InboxRequest/PairingCode) + PICO Kotlin App
```

关键工程决策：

- **端口共存**：LocalSend 驱动监听 `53317`（TCP+UDP），与 gazedropd 控制面 `9499` 并存；若 Mac 上同时跑官方 LocalSend App 会抢端口，驱动应支持 `GAZEDROP_LOCALSEND_PORT` 并在多播公告里带实际端口（协议允许自定义端口）。PICO 头显侧若在 Kotlin App 内实现 LocalSend 接收（Android 可直接用现有 Go 驱动交叉编译为 .so 或用 Kotlin 重写薄服务），则头显 `:9498` 与 LocalSend `:53317` 互不冲突。
- **同意语义映射**：LocalSend prepare = 传输前同意点（挂起 HTTP 请求直到本地 Gate 决策，注意 HTTP 服务器超时与客户端重试；LocalSend 客户端 prepare 后用户弹窗通常很快，但适配器应设合理等待并支持 PIN）；GazeDrop 原生路径仍是「字节先 staging、审批后落盘」。两条路径共用 `InboxItem` 终态机，但 LocalSend 路径在批准前不接收 upload（或先接收至 staging 但不发 token——协议要求 token 来自 prepare 响应，所以必须先批准）。
- **证书与指纹**：LocalSend HTTPS 模式每设备即时自签证书即可（与官方一致），fingerprint 用证书 SHA-256 并纳入 GazeDrop 已有的 peer 记忆；若在 PICO 上跑明文 HTTP 模式，必须沿用 `PROTOCOL.md` 的 `LanHostGuard` 与 cleartext 白名单（仅 loopback/.local/RFC1918/ULA）。
- **许可证**：GazeDrop 与 kit 均 MIT；可直接引入 `bethropolis/localgo`（MIT）或 `mattjoyce/localsend-go`（Apache-2.0，注意保留 NOTICE）作为库或参考；GPL 实现（PairDrop、OpenDrop、rquickshare、KDE Connect）只作协议参考，AirDrop 桥以**独立进程 + CLI 调用**方式隔离（不链接、不拷代码），并在文档中声明 OpenDrop 为可选外部依赖。
- **测试策略**：LocalSend 互通可用官方 App（iOS/Android/桌面）做真机矩阵；Go 侧可像 `mattjoyce/localsend-go` 那样写「官方客户端往返」契约测试；GazeDrop 已有 RFC 7748 向量测试与 CLI hooks 测试传统，适配器应补协议黄金报文测试（多播公告 JSON、prepare 响应、422/401/403 路径）。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| LocalSend Protocol（v2.2 规范全文） | https://github.com/localsend/protocol | v2.2，访问 2026-12-04 | 端口 53317、多播 224.0.0.167、register/prepare-upload/upload/cancel/download、PIN、错误码、SHA-256 |
| LocalSend Protocol CHANGELOG | https://github.com/localsend/protocol/blob/main/CHANGELOG.md | 访问 2026-12-04 | 2.2 增 422 校验失败；2.1 增 PIN/401/429/metadata；2.0 端点更名与 sessionId |
| LocalSend Protocol v3 时序图目录 | https://github.com/localsend/protocol/tree/main/v3 | 草稿，访问 2026-12-04 | v3 新增 nonce 交换与带 token 重新注册，版本号 3.0 |
| localsend/localsend 仓库 README | https://github.com/localsend/localsend | 仓库推送 2026-12-02；102,097★（API 核验） | 跨平台 AirDrop 替代、Flutter、Protocol v2 CLI、53317 防火墙、每设备即时 TLS 证书 |
| LocalSend 英文文案 en.json | https://github.com/localsend/localsend/blob/main/app/assets/i18n/en.json | 访问 2026-12-04 | PIN 文案：Require PIN / The PIN is "{pin}" / Enter PIN / Invalid PIN |
| PairDrop README | https://github.com/schlagmichdoch/PairDrop | 11,965★，推送 2026-11-26，GPL-3.0 | 浏览器 PWA、Node+WebRTC/WebSocket、LAN/公共房间/6 位码配对、QR、自托管 STUN/TURN、ZIP 总进度 |
| PairDrop network.js 源码 | https://github.com/schlagmichdoch/PairDrop/blob/master/public/scripts/network.js | 访问 2026-12-04 | 信令与 DataChannel 消息类型、prepare/wait/transfer/process 相位、0.5% 进度回传、iOS 200MB 限制、名/大小校验 |
| OpenDrop README | https://github.com/seemoo-lab/opendrop | 9,973★，推送 2026-08-17，GPL-3.0 | Python AirDrop 实现、需 AWDL（macOS/OWL Linux）、find/send/receive 流程、钥匙串提取凭据、自动接受局限 |
| OpenDrop config.py | https://github.com/seemoo-lab/opendrop/blob/master/opendrop/config.py | 访问 2026-12-04 | 默认端口 8771、网卡 awdl0、12hex service_id、Apple 根 CA、flags 位 |
| OpenDrop server.py | https://github.com/seemoo-lab/opendrop/blob/master/opendrop/server.py | 访问 2026-12-04 | IPv6 HTTPServer、zeroconf 注册 `_airdrop._tcp.local.`、路由 /Discover /Ask /Upload |
| OpenDrop client.py | https://github.com/seemoo-lab/opendrop/blob/master/opendrop/client.py | 访问 2026-12-04 | ServiceBrowser `_airdrop._tcp.local.`、HTTPS POST /Discover /Ask /Upload 顺序 |
| NearDrop README | https://github.com/grishka/NearDrop | 6,371★，推送 2026-09-19，Unlicense | macOS Quick Share 接收、Wi-Fi LAN only、BLE 限制、QR/intent  workaround、PIN 通知 FAQ、AirDrop-on-Android 不可行判断 |
| NearDrop PROTOCOL.md | https://github.com/grishka/NearDrop/blob/master/PROTOCOL.md | 访问 2026-12-04 | Nearby LAN 协议全逆向：mDNS `_FC9F5ED42C8A._tcp.`、TXT/设备类型 6=XR、BLE/QR、UKEY2、密钥派生、SecureMessage、payload 分块、10s keep-alive、4 位 PIN |
| rquickshare README | https://github.com/Martichou/rquickshare | 3,682★，推送 2026-05-01，GPL-3.0 | Rust Quick Share 桌面实现、LAN+mDNS、BLE 触发、静态端口配置、WIP、致谢 NearDrop/QNearbyShare |
| QNearbyShare README | https://github.com/vicr123/QNearbyShare | 140★，推送 2024-03-24，MIT | Qt6/Avahi/Protobuf 实现、兼容矩阵、Quick Share 新设备接收模式限制 |
| KDE Connect Android LanLinkProvider.kt | https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/backends/lan/LanLinkProvider.kt | 访问 2026-12-04 | UDP 1716、TCP 1716–1764、payload 端口 ≥1739、常量与限速/keepalive |
| KDE Connect Android LanLink.kt | https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/backends/lan/LanLink.kt | 访问 2026-12-04 | TLS JSON 行通道、payload 独立 ServerSocket+SSL、500ms 进度回调、10s accept 超时 |
| KDE Connect SharePlugin.kt | https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/plugins/share/SharePlugin.kt | 访问 2026-12-04 | `kdeconnect.share.request` / `.update`、numberOfFiles/totalPayloadSize、批量 job |
| KDE Connect MdnsDiscovery.kt | https://github.com/KDE/kdeconnect-android/blob/master/src/main/java/org/kde/kdeconnect/backends/lan/MdnsDiscovery.kt | 访问 2026-12-04 | mDNS 服务类型 `_kdeconnect._udp`、本地网络权限与可信网络判断 |
| KDE Connect desktop lanlinkprovider.h | https://github.com/KDE/kdeconnect-kde/blob/master/core/backends/lan/lanlinkprovider.h | 仓库推送 2026-12-03 | 桌面端端口常量 UDP_PORT=1716 / TCP 1716–1764 |
| mconnect README | https://github.com/bboozzoo/mconnect | 271★，访问 2026-12-04 | Vala/C KDE Connect 实现；UDP 1714 身份监听、设备缓存、其自有 payload 端口 9970–9975 |
| Apple Mac User Guide — Use AirDrop | https://support.apple.com/guide/mac-help/use-airdrop-to-send-items-to-nearby-devices-mh35868/mac | 含 iOS/macOS 26.2 代码流，抓取 2026-12-04 | AirDrop 开关/可见性、Share/Finder 流程、Accept/Decline、同 Apple ID 自动接受、26.2 AirDrop 代码与 30 天信任、文件保存位置 |
| Google 官方博客：Quick Share × AirDrop | https://blog.google/products/android/quick-share-airdrop/ | 2025-11-20 | 宣布互通、Pixel 10 系列首发、安全核心、扩展计划 |
| Google Security Blog：Quick Share support for AirDrop | https://blog.google/security/android-quick-share-support-for-airdrop-security/ | 2025-11-20 | 直连非 workaround、Everyone 10 分钟、Rust 核心、NetSPI 评估、当面核对设备名、批准制、不记日志 |
| Google 支持：Quick Share 与 AirDrop 兼容 | https://support.google.com/android/answer/9286773?hl=en | 页脚 ©2026，抓取 2026-12-04 | 机型资格、原生流程无 PIN、QR 兜底与 24h/10GB/1000 文件/20 接收者限额、通知控制、保存目录 |
| Wikipedia: AirDrop | https://en.wikipedia.org/wiki/AirDrop | 访问 2026-12-04 | 历史、AWDL/TLS、可见性模式、隐私哈希研究、OpenDrop/OWL、2025-11 Quick Share 互通、iOS 26 Wi-Fi Aware 说法（百科口径） |
| Wikipedia: Nearby Share | https://en.wikipedia.org/wiki/Nearby_Share | 访问 2026-12-04 | 发布时间线、介质、可见性、2024 与三星 Quick Share 合并 |
| arXiv:1808.03156 One Billion Apples' Secret Sauce | https://arxiv.org/abs/1808.03156 | MobiCom 2018 | AWDL 协议逆向学术源头，标题/摘要已核验 |
| HN 讨论：LocalSend 923 分 | https://news.ycombinator.com/item?id=47933208 | 2026-04-28 | 用户体验评价、AirDrop 可靠性/同名设备吐槽、无基础设施需求 |
| HN 讨论：OpenDrop 813 分 | https://news.ycombinator.com/item?id=20735462 | 2019-08-19 | AirDrop 跨平台需求、AWDL/BLE 困惑、Mac 互见问题、安全论文 |
| HN 讨论：LocalSend 563 分 | https://news.ycombinator.com/item?id=37938183 | 2023-10-19 | PairDrop/Snapdrop 浏览器方案、信令服务器角色、croc/Wormhole 跨网方案 |
| HN 讨论：Quick Share × AirDrop 886 分 | https://news.ycombinator.com/item?id=45994854 | 2025-11-20 | 发布讨论、硬件门槛疑问、Contacts Only 诉求 |
| HN：Quick Share AirDrop 扩展更多 Pixel | https://news.ycombinator.com/item?id=47124929 | 2026-02-23 | 兼容范围扩大（指向 Google Pixel 社区帖） |
| bethropolis/localgo | https://github.com/bethropolis/localgo | MIT，推送 2026-11-24 | 完整 LocalSend v2.2 Go 实现，PIN/TOFU/多播/扫描/Web QR |
| mattjoyce/localsend-go | https://github.com/mattjoyce/localsend-go | Apache-2.0，推送 2026-07-08 | 库+CLI+无头 daemon，agent 友好，官方 App 往返验证 |
| linychuo/localsend-hub | https://github.com/linychuo/localsend-hub | MIT，推送 2026-07-25 | Go LocalSend 接收端，自签证书、多播、归档、管理面板 |
| GazeDrop XR 协议规范（本机 sibling 仓库） | https://github.com/Boulea7/gazedrop-xr/blob/ux/consent-first-sharing/docs/PROTOCOL.md | v1，访问 2026-12-04 | GazeDrop 自有协议：mDNS `_gazedrop._tcp`、X25519 Sigil、分块、Consent Gate、receipt、WS 事件 |
| 本仓 PICO 比赛调研 | ./pico-contests.md | 2026-12-04 | PICO Space Program 赛程、GazeDrop 主攻赛道与提交材料要求 |

---

## 可落地的点子（按价值排序）

### 点子 1（价值最高，工作量 M 偏 S）：给 gazedropd 加 LocalSend v2.2 协议驱动，让 10 万星生态直接成为 GazeDrop 的前端

- **做法**：在 `gazedrop-xr/daemon/internal/shareproto/localsend/` 新增驱动：① UDP `53317` 多播公告/监听（公告 JSON 与 v2.2 字段对齐，`version:"2.2"`，`deviceType` 映射 `pico-space-pro→mobile/headless`、Mac→desktop）；② HTTPS（自签 RSA/EC 证书，fingerprint=证书 SHA-256）或可配置 HTTP；③ 实现 `/api/localsend/v2/register`、`prepare-upload`（把 files map 转成 GazeDrop TransferRecord 并**挂起等待本地 Consent Gate 决策**，批准后返回 sessionId+每文件 token；PIN 复用 GazeDrop 配对/或新增 6 位接收 PIN）、`upload`（裸字节流式写入现有 staging，复用 `SanitizeFilename`/SHA-256/碰撞改名）、`cancel`；④ 客户端模式实现发现→register→prepare→并行 upload，使 GazeDrop 能向任意 LocalSend 设备（含 iPhone 上的 LocalSend App、`web.localsend.org`）发文件；⑤ 端口/开关走环境变量与 `spacepro gazedrop` 新子命令（如 `gazedrop protocols` 查看驱动状态）。
- **所需能力**：Go HTTP/UDP 编程（可直接参考/引入 `bethropolis/localgo` MIT 或 `mattjoyce/localsend-go` Apache-2.0）；理解 GazeDrop 现有 transfer/inbox 状态机；一台 Mac + 一台 iPhone/Android 跑官方 LocalSend 做真机矩阵；约 1–2 名工程师 1–2 周出可用版，再加契约测试与文档约 1 周。
- **为什么值**：一次接入覆盖 iOS/Android/Windows/macOS/Linux/Web 六端的现成用户与「教评委装 LocalSend」的零摩擦 Demo；直接成为 PICO Space Program 参赛视频里「评委手机里的 LocalSend 一眼看到 Space Pro 并传文件」的核心镜头；也是 PICO Store 上架 GazeDrop 时「不装我们 App 也能收」的兼容性卖点。

### 点子 2（S，1 周内）：GazeDrop 浏览器投递页 + QR 码（LocalSend Download API / PairDrop / Quick Share QR 范式）

- **做法**：在 gazedropd 本地控制面之外，开一个仅 LAN 的一次性 Web 投递页（复用现有 CORS 白名单与 LanHostGuard）：发送侧生成 `http://<lan-ip>:9499/drop?session=<id>` 与 QR（QR 内容用该 URL，而非 `gazedrop://` 深链，保证无 App 也能开）；接收方浏览器打开后看到文件清单与「接收/拒绝」，上传走 `multipart`/流式（大文件用现有分块 init/chunk/complete），下载侧提供一次性链接；页面用现有 `TransferProgress` 的 Web 技术栈（React + 同款相位文案与 ARIA）。对没有 GazeDrop App 的评委/同事，这是最低门槛路径；也可在 PICO HUD 上用空间面板显示 QR（眼扫/手机扫）。
- **所需能力**：前端 React 组件 + Go HTTP 路由；QR 生成库；与现有 transfer WS 事件对接；注意浏览器自签证书问题——下载/上传页优先用 HTTP + 仅 RFC1918/`.local` 白名单（与 LocalSend download API 同取舍），或引导安装证书。

### 点子 3（S，持续）：把进度/回执升级为「五幕叙事 + 速率 ETA + 批量总进度 + 回执时间线」

- **做法**：① 在 `transferState.ts` 之上加一层用户态五幕映射（发现/核验/待同意/传输校验/送达保存），HUD 用分段步骤条 + 单文件细条；② 传输中加 EWMA 吞吐与 ETA、已传/总大小、速度；③ 多文件批量聚合（总数/总字节/当前文件），对齐 KDE `request.update` 与 PairDrop 总进度；④ `pending_approval` 超时给出「重新呼叫/取消」操作；⑤ 完成态三级勾选（送达→校验→已保存）+ 可展开 receipt 时间线；⑥ 取消按钮打通到分块上传与接收端 staging 清理（先核对 daemon 是否已有 cancel 端点，缺则补 `POST /api/v1/transfers/{id}/cancel` 并广播 `transfer.cancelled`）；⑦ 同意门加文件缩略预览与 Sigil 双端同步放大仪式。
- **所需能力**：React/TypeScript + Spatial Compose（PICO 原生端）双端文案与动效；现有 i18n（中英）；无障碍评审（保留 ARIA、加 `aria-live` 相位播报）；可用 `frontend-motion` 技能做动效评审。

### 点子 4（S，Mac 伴随机）：OpenDrop 独立进程 AirDrop 出站桥

- **做法**：在 `gazedropd` 加 `airdrop` 驱动（默认关闭，`GAZEDROP_AIRDROP_BRIDGE=opendrop`）：发现阶段解析 `opendrop find` 输出；发送阶段以独立进程执行 `opendrop send -r <id|name> -f <path>` 并解析其四行状态输出映射到 GazeDrop 相位（Asking→等待同意、Receiver accepted→对方已接受、Uploading→传输中、successful→送达）；Mac 上 `pip install opendrop` 或打包独立 venv；文档说明 GPL-3.0 外部进程的隔离与许可证；可选接入 airdrop-keychain-extractor 支持联系人模式。**上线前必须实测 iOS/macOS 26.2 AirDrop 代码流是否阻断 OpenDrop**（见待验证），若阻断则把桥定位为「发送给 Everyone 模式旧版本/ Mac」并在 UI 提示对方设置。
- **所需能力**：Go 进程编排与输出解析；一台 macOS（带 awdl0）+ 至少一台 iPhone/Mac 真机；对 OpenDrop 交互/超时的健壮性包装（它是实验软件）。

### 点子 5（M）：KDE Connect 驱动，接入 KDE 生态与「手机→头显」通知/剪贴板联动

- **做法**：实现 UDP 1716 身份广播/响应 + TLS JSON 行 + `kdeconnect.identity`/`kdeconnect.pair`/`kdeconnect.share.request` + ≥1739 TLS payload 回连；把 GazeDrop 节点声明为 KDE 设备（type 可设 `tablet`/自定义），文件落入现有 Consent Gate；后续可复用 KDE 包类型做剪贴板/通知，与 OpenLark/Persona 客户端联动。
- **所需能力**：Go TLS + JSON 行协议；证书 TOFU 存储；KDE Connect 真机（Android 官方 App + 桌面）互测；参考 GPL 源码做干净室实现。

### 点子 6（L，战略观察/轻量借鉴）：Quick Share/Nearby 驱动或「Quick Share 式 QR 云中继」产品化

- **做法 A（重）**：按 NearDrop PROTOCOL.md 实现 Nearby LAN 驱动（UKEY2 可用 `github.com/google/ukey2` 的 Go? 官方是 Java/C++；Go 需自行实现 UKEY2 握手或用现有库；Protobuf + SecureMessage + mDNS `_FC9F...`），工作量数周且维护成本高，建议等 PICO 真机确认 Quick Share 生态后再决定。
- **做法 B（轻，推荐）**：把 Google QR 兜底的产品模式做成 GazeDrop 的**跨网络临时投递**：当双方不在同一 LAN（或 AP 隔离）时，经自有中继（可复用自有 VPS/SSH 隧道或 Cloudflare 临时通道；中继部署需遵守自有 VPS 的网络出口与合规约束，且公开仓库中不得嵌入真实服务器地址或凭据）生成 24h 一次性链接、限额、端到端加密（浏览器端用 WebCrypto），与 LAN P2P 形成「直连优先、中继兜底」的双层体验。
- **所需能力**：协议/密码学工程或 WebCrypto；中继服务与运维；隐私合规文案。

### 点子 7（产品/参赛/变现）：把「Universal LAN Drop for XR」做成 GazeDrop 的商店定位与参赛主叙事

- **做法**：① PICO Store 上架 GazeDrop（免费开源核心 + 可选「Pro」：多协议驱动、中继、批量/历史、Agent 胶囊高级功能），详情页用「可与 LocalSend/KDE/AirDrop(经 Mac)/浏览器互传」的兼容矩阵做首图；② 按 `pico-contests.md` 的 12/19 截止打包参赛材料，拍 <3 分钟实录：Space Pro 雷达发现 Mac/iPhone/Android → Sigil 核验 → 多协议各传一个文件 → 回执三级勾选 → 胶囊派发给 Claude Code；③ 把 LocalSend 适配器与协议互通测试开源到 `gazedrop-xr`，发一篇「我们如何让 MR 头显说五种快传协议」的技术文（V2EX/知乎/X/掘金），冲大赛 Most Viral 与社区星标；④ 面向工作室/展会的 B 端场景（现场把素材从评委手机/相机传给头显、无云、无账号）做定制与赞助线索；⑤ 长期可参考 LocalSend 的「完全免费 + 捐赠/企业支持」与 rquickshare 的托盘工具路线，避免在 PICO 商店做重 IAP 影响参赛开源加分。
- **所需能力**：商店素材与合规（见 `DISTRIBUTION_AND_STORE.md`、`pico-dev-account.md`）；视频剪辑；开源社区运营；定价与许可证决策（MIT 核心可双许可/商业附加）。

---

## 对现有项目的启示

### pico-space-pro-kit CLI（`spacepro gazedrop ...`）

- 现有 `internal/gazedrop/gazedrop.go` 只封装对本地 `gazedropd:9499` 的 REST 调用与 adb/ssh 隧道；建议新增 `spacepro gazedrop protocols`（列出已启用驱动与端口/对端协议能力）、`spacepro gazedrop send --via localsend|kde|airdrop`（把协议选择透传给 daemon）、`spacepro gazedrop qr`（打印/输出浏览器投递页 QR 的 ASCII 或路径）。
- CLI 的 JSON 输出与 `--dry-run`、离线错误码（`GAZEDROP_UNREACHABLE` 等）传统很好；LocalSend 驱动的契约测试应沿用 `Hooks` 注入与 `gazedrop_test.go` 模式，保证无网络环境可测。
- `spacepro gazedrop tunnel --mode adb` 已解决头显经 USB/无线 ADB 访问 Mac daemon 的问题；LocalSend 驱动若跑在 Mac daemon 上，手机/其他电脑与 Mac 同 LAN 即可直达，**不需要**隧道；只有头显自身要当 LocalSend 接收端时才需要在 PICO App 内实现驱动或经 `adb reverse` 把 53317 也映射（注意 `adb reverse tcp:53317 tcp:53317` 与 UsbFfs 断连警告同样适用）。

### GazeDrop（核心受益项目）

- 协议层：`GAZEDROP-PROTO-1` 的安全设计（X25519 + Sigil + 会话 token + 双平面隔离 + 强制同意 + 双侧重脱敏）整体优于所有五个参照系的公开协议（LocalSend 无认证加密可选、KDE 依赖 TOFU 配对、Nearby 密码学复杂但 PIN 仅 4 位、OpenDrop 不验证 Apple 证书）。互通层应做**协议翻译而非降级核心安全**：外部协议的弱认证只用于「发现/传输兼容」，GazeDrop 原生链路仍走 Sigil；跨协议传输时在 UI 标注「本次为 LocalSend 兼容通道，安全等级：自签证书/PIN」。
- 状态机：直接落地点子 3 的五幕叙事与三级回执；补 transfer cancel；把 PairDrop 的「每 peer 单请求」「大文件内存限制提示」「名/大小不符中止」、KDE 的批量 update、Nearby 的 keep-alive（若做 Nearby）等边界处理纳入。
- 产品差异化：把「XR 雷达 + 眼控锁定 + 空间同意门 + Agent Context Capsule」保持为独有层；协议适配器是「让更多设备能进来」的桥，不是把 GazeDrop 变成又一个 LocalSend。

### HoloVoice

- 语音/字幕素材（录音、自动字幕、VLM 截图）天然是「大文件 + 多端」场景：HoloVoice 在 Space Pro 上采集的语音包/字幕可经 GazeDrop LocalSend 驱动直接发给 Mac 上的转写/模型管线或评委手机；进度条可复用 GazeDrop 的 TransferProgress 组件与五幕状态。
- 交互评审启示：语音录制的「准备→传输→校验」与文件传输同构，可共用速率/ETA 与回执文案；参赛 Demo 可设计「说一句话 → HoloVoice 生成字幕 → GazeDrop 把字幕+音频 Beam 给 Mac 上的 Agent」的连续镜头。

### NetSight

- NetSight 的 OptiScan 光鉴扫描器 已通过 `gazedrop://beam?peer=...` 深链跳转 GazeDrop（`PROTOCOL.md` §9.2）。新增 LocalSend/浏览器投递后，NetSight 扫描到的屏幕/物体截图可选择「Beam 给 GazeDrop  peer」或「生成浏览器投递 QR 让任意手机取图」；NetSight 的网络诊断视图（`internal/netdeck`、`internal/wireless`）可增加「LAN 协议可达性」面板：53317/1716/8771/mDNS `_gazedrop._tcp`/`_FC9F...` 的监听与发现状态，帮助用户排查 AP 隔离（这正是 LocalSend/rquickshare/NearDrop FAQ 里最高频的失败原因）。
- 本仓 [`WIRELESS_AND_NETWORKING.md`](../../networking/WIRELESS_AND_NETWORKING.md) 已记录 AWDL 每 ~60s 跳信道造成抖动；若做 OpenDrop 桥或 Wi-Fi Aware 直连，NetSight 应把 AWDL 信道切换纳入实时网络质量提示。

### Neon Coaster 与空间小游戏

- 游戏的分享/排行榜素材（回放、截图、关卡 JSON、自定义赛道）可经 GazeDrop 传给好友或评委；小游戏内的「分享成绩」按钮可调 `gazedrop://beam` 或生成 QR，形成「玩 → 生成素材 → 一键互传 → 对方导入」的闭环，这在 PICO 参赛的「多人/社交游戏」获奖甜区里是加分的社交钩子。
- 进度交互可借鉴 PairDrop：游戏资源/回放传输用独立相位与总进度，避免在游戏沉浸态弹出系统级对话框；同意门用空间面板而非打断游戏。

### Persona / Buffin / OpenLark 客户端

- Context Capsule 已经能把工作区红acted 后派发给 `claude-code|codex|antigravity|persona|buffin`；协议互通后，Capsule 仍走 GazeDrop 原生加密通道（不经过 LocalSend 等弱协议承载敏感胶囊——建议适配器只桥接普通文件，Capsule 仅限 GazeDrop 原生 peer 或经 Mac 桥）。
- Persona/Buffin 的 PICO 空间模块与 OpenLark 客户端可把「收到 GazeDrop 文件/胶囊」接入各自的空间通知与任务流；OpenLark 侧若要把 LAN 文件同步进飞书，应继续走本机 open-lark 只读/授权写入流程，不在协议适配器里引入任何云端凭据。
- 对 Persona（公开 504★）与 Buffin（私有）的参赛包，GazeDrop 适配器的「多协议」能力可作为它们「接收外部上下文」的统一入口演示。

---

## 待验证

1. **iOS/iPadOS/macOS 26.2 的 AirDrop 代码流对 OpenDrop 的影响**：Apple 官方指南称 26.2+ 非联系人发送需输入接收方代码；OpenDrop 仓库（最近推送 2026-08-17）README 未提及该流程。需在真机（iOS 26.2+ 与 macOS 26.2+）上实测 `opendrop send` 到「Everyone for 10 minutes」设备是否仍可完成，或是否需要实现代码交互；同时核验 Wikipedia 所称「iOS 26 欧盟以 Wi-Fi Aware 取代 AWDL」的 Apple 一手说明与地区范围。
2. **PICO Space Pro（B3110 / PICO OS 6 / Android 16）的 Quick Share/GMS 现状**：国行/全球固件是否预装或可安装 Quick Share（GMS）、是否在 Google 支持页的 OEM/机型名单（当前名单含 Pixel 8a+ 与三星/OPPO/一加/vivo/小米/荣耀/传音/摩托部分机型，未含字节/PICO）；Android 16 上 mDNS/多播与 `ACCESS_LOCAL_NETWORK`/`NEARBY_WIFI_DEVICES` 权限对第三方 Go/Kotlin 服务的实际限制；PICO OS 是否允许侧载 LocalSend APK 并在空间环境以 2D 面板运行。
3. **LocalSend v3 定稿与兼容性**：v3 目前仅有 nonce/token 时序图，需跟踪 [localsend/protocol](https://github.com/localsend/protocol) 与官方 App 版本（HN 显示 2026-08 有 v1.18.x release），确认 v2.2 驱动的长期兼容承诺与 v3 迁移成本。
4. **GazeDrop daemon 的取消语义缺口**：`PROTOCOL.md` §8 列出了 transfer 事件与 receipt，但未见显式 `POST /api/v1/transfers/{id}/cancel` 端点；需读 `daemon/internal/server/server.go` 与 `transfer` 包确认取消是否已支持、接收端 staging `.part` 是否在取消/失败时清理（协议规定 SHA 失败删 `.part`，用户取消路径待核）。
5. **OpenDrop 在当前 macOS（Darwin 27 / macOS 26 时代）的可用性**：`pip install opendrop` 对 Python 版本、libarchive、`DYLD_LIBRARY_PATH` 与新版 macOS AWDL/权限（本地网络权限、防火墙）的兼容；`opendrop find` 在无 BLE 触发时能否稳定发现 iPhone（README 自述 BLE 触发是限制）。
6. **rquickshare/NearDrop 在 2026 年的协议漂移**：rquickshare README 仍标 WIP 且主要支持 Linux；NearDrop 明确不接受 AI 辅助贡献、停留在 macOS 菜单工具；Google Quick Share 与 AirDrop 互通上线后，Nearby LAN 协议本身是否随 Quick Share 改版（尤其 QR/配对路径）需用真机 logcat 与抓包复核 NearDrop PROTOCOL 的字段仍有效。
7. **真实网络环境矩阵**：公司/酒店/校园 AP 隔离、访客网络、双频合一、IPv6-only、Tailscale/Clash TUN 接口（GazeDrop 已有接口过滤名单含 `tailscale*`/`utun*`）下，LocalSend 多播 `224.0.0.167` 与 mDNS `_gazedrop._tcp` 的可达性；需在多台 Mac 伴随机（覆盖不同网络角色）与 PICO 真机上做一次协议互通 soak（与大赛要求的 30 分钟 soak 合并）。
8. **QR 云中继的合规与成本**：若做跨网络中继，需确定部署位置（遵守个人 VPS 出口规则）、端到端加密密钥模型、24h 链接与限额实现，以及公开仓库中不得嵌入任何真实服务器地址/凭据（沿用 `GAZEDROP-PROTO-1` 的 RFC 5737 示例地址规则）。
