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
| 04 | 参评作品名称*（50字内） | `NetSight MR：PICO Space Pro 局域网 MR 雷达与悬浮监控台` |
| 05 | 参评作品版号 | ☑ 无版号 |
| 06 | 宣传视频链接（选填） | `无`（说明见第四节：Release v0.2.0 展示片为旧主题品牌画面，按 IP 清理要求不使用；README 引用的极客湾视频是第三方评测、非本作品视频） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 2 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

NetSight MR 把 PICO Space Pro（PICO OS 6）变成真实局域网设备的 MR 透视分析器、硬件解码悬浮监控台与多协议设备指令舱，MIT 开源，仓库 https://github.com/Boulea7/netsight-mr 。项目含 PICO Spatial Compose 6.3.4 原生 Kotlin APK（arm64-v8a、16KB ELF 对齐、R1001 三层图标）、WebSpatial React 2.0 客户端和 Go 1.26 netdeck-bridge 守护进程（9477 端口、mDNS 广播 _netsight._tcp），协议见 docs/PROTOCOL.md，CI 覆盖 Go -race、Web 测试与 Android 构建。

技术创新：一是五引擎真实局域网雷达——端侧 NsdManager 与 Go 桥并发 mDNS/DNS-SD、SSDP/UPnP、ONVIF WS-Discovery、ARP/OUI 厂商指纹和 14 端口有界 TCP 探测；桥接层有 12 个真实协议适配器、覆盖 16 种以上协议：Home Assistant、Matter、米家 miIO（原生握手加 AES JSON-RPC）、ONVIF/RTSP、LG webOS、三星 Tizen、Chromecast CastV2、AirPlay、Mac/Linux 主机指标与 DDC/CI、SSH（只走本机 agent 不存密码）、ADB、Wake-on-LAN，全部真实网络帧、无模拟桩。二是硬件解码悬浮视频窗：Media3 ExoPlayer 高通硬解 RTSP/HLS/MJPEG，Web 端 RTCPeerConnection 播 WHEP，桥接支持 OBS HTTP-FLV、Home Assistant 摄像头代理与 macOS AVFoundation 实屏采集；无信号时显示诚实诊断卡而非假画面。三是空间与安全：API 33+ AGSL 自研准星、扫描线与贝塞尔牵引线着色器，提供赛博光学 Cyber Optics（琥珀/青）与都市霜白 Metro Frost（白/青）两套原创主题；WorldTrackingManager 把设备钉到真实坐标并经 /api/v1/anchors 跨会话同步；凝视状态机 0.42 秒响应、2.0 秒驻留、悬停零震动；门锁、关机、重启等 Tier-3 高危动作须 1.5 秒长按确认加一次性 token，配合 12-RAM 预算、YAML 白名单、凭据 0600 存储与 Android AES256-GCM；shell 只经白名单 exec。最新 v0.3 配对电脑面板在共享空间显示已配对电脑 CPU/内存/GPU（5 秒轮询、断线保留时间、缺测显示暂无读数、最近 12 次采样），网络诊断沿默认网络检测商店 HTTPS 应答与 1MiB 下载速度，Wi-Fi 7 多链路逐链显示信道速率。

产品体验：四阶段诚实引导——启动 0–3 秒雷达即扫；环回隧道一键自动配对（自动配对严格拒绝非环回来源），局域网强制 6 位配对码并限流；协议中枢向导配置凭据（只存本地、接口不回显）；最后进入全空间透视钉选设备。设备如实标注 LIVE_READY、PAIRING_REQUIRED、CONFIGURED 三种状态，零假占位。三个协同容器：1280×760dp 主控甲板、720×460dp 独立视频窗、Full Space Mixed 舞台；完整中英双语；手柄 Y/B 经 OnBackInvokedCallback 统一返回；可经 gazedrop://beam 移交 GazeDrop，也可用 spacepro netdeck 或把 skills/netsight/SKILL.md 交给 Claude Code、Codex 一条命令部署。

应用价值：它把引发开发者共鸣的「凝视摄像头拉出全屋设备 HUD」概念演示，工程化为任何人可在自己家或工作室克隆运行的开源生产栈——真实发现、真实视频、真实控制与安全闸门。面向智能家居玩家、XR 开发者与运维，一台头显即可查看全网设备、拉监控、控制电视/灯光/电脑；Go Adapter 与 Kotlin SignalAdapter 插件接口支持继续扩展。作品以 Boulea7 团队独立开发，MIT，无版号，按「无版号」填报；本稿与所选素材只用原创命名和干净界面，不暗示与第三方作品或厂商存在关联。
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
