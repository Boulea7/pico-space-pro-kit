# 第十一届金陀螺奖申报包 · NetSight MR

> 本文件为可直接粘贴的申报材料，只备料、不打开/不填写/不提交任何表单。
> 企业名称统一填团队名 **Boulea7**；联系人姓名、联系方式两栏留空，由申报人本人填写，本材料不含任何真实姓名、手机号、微信或邮箱。
> 备料日期：2026-12-05。产品事实来自公开仓库 <https://github.com/Boulea7/netsight-mr> 的 README、`docs/PROTOCOL.md`、协议矩阵与 `docs/media` 素材。
> 命名口径：按 `pico-space-pro-kit-claude/docs/IP_RENAME_MAP.md` 第 2 节，本稿统一使用原创主题名「赛博光学 Cyber Optics」与「都市霜白 Metro Frost」，不使用任何第三方作品专有名称；所选素材均为不含旧品牌烤字的新面板界面与原创图标。

---

## 一、表单字段对照（按题号顺序）

| 题号 | 字段 | 粘贴内容 |
| --- | --- | --- |
| 01 | 企业名称* | `Boulea7` |
| 02 | 参评奖项-游戏类（多选≤2） | 不勾选 |
| 03 | 参评奖项-XR类（多选≤2） | ☑ 年度最佳XR技术创新　☑ VR/AR创新之星 |
| 04 | 参评作品名称*（50字内） | `NetSight MR：PICO Space Pro 多协议局域网 MR 设备雷达与悬浮监控台` |
| 05 | 参评作品版号 | ☑ 无版号 |
| 06 | 宣传视频链接（选填） | `无`（说明见第四节：Release v0.2.0 展示片为旧主题品牌画面，按 IP 清理要求不使用；README 引用的极客湾视频是第三方评测、非本作品视频） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 2 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

NetSight MR 是把 PICO Space Pro（PICO OS 6）变成真实混合现实局域网设备透视分析器、硬件解码悬浮监控台与多协议物理设备指令舱的开源项目，采用 MIT 协议，仓库地址 https://github.com/Boulea7/netsight-mr 。作品由三部分组成：PICO OS 6 原生 Kotlin 客户端（PICO Spatial Compose 6.3.4，arm64-v8a，通过 16KB ELF 页对齐与 PXRC-R1001 三层 1024 空间图标检查）、WebSpatial React 2.0 空间网页客户端，以及用 Go 1.26 编写的 netdeck-bridge 伴侣守护进程（默认 9477 端口，mDNS 广播 `_netsight._tcp`）；完整 REST、WebSocket、WHEP 信令与锚点协议在 `docs/PROTOCOL.md` 公开，CI 覆盖 Go `-race`、Web 类型检查与测试、Android 单测/lint/APK 与零泄漏审计。

技术创新首先在「零模拟的真实局域网雷达」：端侧 Android NsdManager 与 Go 桥协同运行五引擎发现——mDNS/DNS-SD（扫描 Home Assistant、Matter、米家、AirPlay、Chromecast、RTSP、SSH、ADB 等十类以上服务）、SSDP/UPnP、ONVIF WS-Discovery、系统 ARP 加 OUI 厂商指纹、以及对 14 个常用端口的有界 TCP 快速探测。桥接层实现 12 个真实协议适配器、覆盖 16 种以上协议：Home Assistant REST 与 WebSocket 事件、Matter（python-matter-server/matter.js）、米家 miIO 原生 0x2131 握手加 AES 加密 JSON-RPC、ONVIF Profile S/T 发现与云台、RTSP/RTSPS/HLS、WebRTC WHEP、OBS HTTP-FLV 与 MJPEG、LG webOS SSAP、三星 Tizen、Chromecast CastV2 原生 Protobuf、AirPlay、Mac/Linux 主机 CPU/内存/GPU/CoreAudio/DDC-CI、SSH（只走本机 SSH agent 与 known_hosts，不存密码）、ADB 与 Wake-on-LAN，全部是真实网络帧，没有假设备桩。视频侧，独立的 3D 悬浮窗用 Media3 ExoPlayer TextureView 调用高通硬件解码播放 RTSP/HLS/MJPEG，Web 端用原生 RTCPeerConnection 播放 WHEP，桥接还支持 Home Assistant 摄像头代理与 macOS AVFoundation 实时屏幕采集；没有信号时显示诚实的诊断卡而不是伪造画面。空间交互上，Android 16/API 33+ 的 AGSL RuntimeShader 自研四角收缩准星、全息扫描线脉冲与连接物理目标和悬浮窗的发光贝塞尔牵引线，提供赛博光学 Cyber Optics（琥珀/青）与都市霜白 Metro Frost（白/青）两套原创视觉主题；Full Space 舞台用 PICO WorldTrackingManager 把设备钉选到房间真实三维坐标，并经 `/api/v1/anchors` 跨会话同步。安全与防误触是硬设计：凝视状态机采用 0.42 秒快速响应与 2.0 秒驻留阈值、悬停零震动、只在锁定提交和高危确认时给触觉；门锁、关机、重启等 Tier-3 动作必须 1.5 秒 Hold-to-Breach 长按确认并使用一次性 token，配合 12-RAM 战术能量恢复槽、YAML 白名单、桥接凭据 0600 权限存储与 Android EncryptedSharedPreferences（AES256-GCM）；shell 处理只经 exec 白名单二进制，不走 `sh -c`。最新配对电脑面板（v0.3 线）在共享空间显示已配对电脑的处理器、内存与可用 GPU 读数，每 5 秒读取、断线保留上次更新时间、缺测显示「暂无读数」，并保留最近 12 次采样；头显网络诊断沿 Android 默认网络检测 PICO 国区商店与互联下载服务，分别报告 VPN/Wi-Fi 状态、协商接收速率（Wi-Fi 7 多链路逐链显示信道与速率）和 1 MiB 样本的短下载速度，检测不需要电脑、位置权限或登录。

产品体验上，NetSight 用诚实的四阶段引导替代演示脚本：启动 0–3 秒端侧雷达即扫，同时探测环回桥接；经 USB/无线 ADB reverse 或 ssh -R 隧道访问 127.0.0.1 时可一键自动配对（自动配对接口严格拒绝非环回来源），跨机局域网则强制输入桥接显示的 6 位临时配对码并限流；随后在向导中配置协议中枢（密钥只存本地、接口不回显），最后进入全空间透视把设备钉到现实位置。每个发现的设备都标注 LIVE_READY（可立即查看控制）、PAIRING_REQUIRED（真实设备待凭据或电视端确认）或 CONFIGURED（已配对中枢）。界面由三个协同空间容器构成：1280×760dp 的主控甲板（雷达网格、动作甲板、四步向导）、720×460dp 的独立硬件解码视频窗、以及 Full Space Mixed 舞台；支持完整简体中文默认与 English 切换，手柄 Left-Y/Right-B 经 OnBackInvokedCallback 统一关闭门/甲板/视频窗而不退出应用；可一键 `gazedrop://beam` 深链移交 GazeDrop XR，也可配合 pico-space-pro-kit 的 `spacepro netdeck` 命令或把 `skills/netsight/SKILL.md` 交给 Claude Code、Codex 等 Agent 完成一条命令部署。

应用价值上，NetSight MR 把 2026 年 12 月极客湾 PICO Space Pro 评测中引发开发者共鸣的「凝视摄像头两秒拉出全屋设备 HUD」概念演示，工程化为任何人都能在自己家或工作室克隆、构建、运行的开源生产栈：真实发现、真实视频、真实控制、真实安全闸门与持久空间锚点。它面向智能家居玩家、XR 开发者和运维用户，让一台头显成为局域网里所有摄像头、电视、音箱、电脑与网络设备的空间中控；Go Adapter 与 Kotlin SignalAdapter 插件接口允许继续扩展协议。作品以 Boulea7 团队名义独立开发，MIT 开源，无游戏版号，按「无版号」填报；本稿与所选素材只使用原创命名和干净界面，不暗示与任何第三方作品或厂商存在关联。

---

## 三、参选素材清单（副本位于 `assets/`，已用指定 venv 的 Pillow 检查尺寸/大小并逐张 Read 目视核验）

| 上传顺序建议 | 素材文件 | 规格（实测） | 内容与核验结论 |
| --- | --- | --- | --- |
| 1（主视觉） | `assets/netsight-1-connect.jpg` | 1400×924 JPG，约 52 KB | 当前 v0.3 配对电脑线的「连接电脑」首屏：原创 NetSight 标识、连接此电脑/使用配对码/取消、连接设置与 English，白色干净界面；源 `docs/media/paired-computer-headset.webp` 自带的纯黑截图边框与分隔黑条已用脚本涂白清理并全尺寸复验，无黑边、无旧 IP 文字、无真实房间画面 |
| 2（icon） | `assets/netsight-2-icon-512.png` | 512×512 PNG，约 161 KB | NetSight 原创准星菱形图标（青/琥珀扫描环 + 四角取景框），来自 `web/public/icons/app-512.png`，满足 icon ≥500×500；无文字、无第三方标识 |

弃用素材记录：`docs/media/optics-hud.png`、`onboarding-stage0.png`、`preview.webp` 与 `android/assets/banner-wide-2560x1440.png`、`banner-square-1024x1024.png`、Release v0.2.0 的 banner 与 showcase 视频均为改名前资产，画面烤入旧主题名称（含异体字形）与旧品牌标题，按要求一律不选、不链接；`windows-samples-decimal.webp`（348×440）、`windows-recent-samples.webp`（1330×388）、`host-metrics-headset.webp`（1404×347）为尺寸不达 800×450 的界面条带，未作为上传素材。建议改名分支合并并重新生成赛博光学/都市霜白主题截图与展示片后，替换或增补第 1 张主视觉。

---

## 四、备料备注（不粘贴，供申报人本人提交前确认）

1. 表单需本人微信扫码登录腾讯文档后填写；本包未打开表单、未提交。截止 2026-12-06。
2. 本稿按任务指定的新命名口径撰写（赛博光学 Cyber Optics、都市霜白 Metro Frost）；截至备料时 `netsight-mr` 的改名 PR 分支仍有 30 个文本文件含旧标识符/旧文案（IP_RENAME_MAP 第 3.3 节清单），提交前建议确认改名补丁已合入或至少申报版本与文字口径一致；若评审查看仓库，README 顶部已是 v0.3 配对面板新主线，v0.2 全协议栈内容折叠在「Earlier release」 details 中，本稿描述的能力在仓库代码与 Release v0.2.0 资产中均存在。
3. 联系人两项留空由本人填写；企业名称口径若变更需同步六份稿件。
4. COI 与雇主申报政策由本人按合规渠道确认；所有对外提交动作由本人完成。
