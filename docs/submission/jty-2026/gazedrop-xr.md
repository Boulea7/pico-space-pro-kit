# 第十一届金陀螺奖申报包 · GazeDrop XR

> 本文件为可直接粘贴的申报材料，只备料、不打开/不填写/不提交任何表单。
> 企业名称统一填团队名 **Boulea7**；联系人姓名、联系方式两栏留空，由申报人本人填写，本材料不含任何真实姓名、手机号、微信或邮箱。
> 备料日期：2026-12-05。产品事实来自公开仓库 <https://github.com/Boulea7/gazedrop-xr> 的当前 README（已重写为同意优先的文件互传主线）、`docs/PROTOCOL.md`、MCP 工具清单与 `docs/media` 新界面截图。
> 命名口径：按 `IP_RENAME_MAP.md` 第 2 节，本稿统一使用原创名「光鉴 OptiScan」（光学扫描）与「接力 Relay / Agent 上下文胶囊」（跨机 Agent 交接），不使用任何第三方作品专有名称；所选素材全部为改名后白色新界面，旧海报/旧展示片一律不选、不链接。

---

## 一、表单字段对照（按题号顺序）

| 题号 | 字段 | 粘贴内容 |
| --- | --- | --- |
| 01 | 企业名称* | `Boulea7` |
| 02 | 参评奖项-游戏类（多选≤2） | 不勾选 |
| 03 | 参评奖项-XR类（多选≤2） | ☑ VR/AR创新之星　☑ 年度最佳XR技术创新 |
| 04 | 参评作品名称*（50字内） | `GazeDrop XR：PICO Space Pro 注视锁定、同意优先的局域网快传` |
| 05 | 参评作品版号 | ☑ 无版号 |
| 06 | 宣传视频链接（选填） | `https://github.com/user-attachments/assets/be9afbbd-8eff-472c-ba15-baa624133d00`（README 内嵌的 7.6 秒公开实录：14.9MB 压缩包经两个桌面伴侣回环传输，进度 8%→94%、送达、SHA-256 核对、对方已保存；已下载抽帧核验为干净的新版白色界面，无旧 IP 文字） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 3 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

GazeDrop XR 解决 PICO Space Pro 与附近电脑或另一台头显之间的文件互传：不拔线、不登云、不加好友。作品 MIT 开源，仓库 https://github.com/Boulea7/gazedrop-xr ，由 Spatial Compose 原生 Android 客户端、React 网页伴侣、Go gazedropd 守护进程（mDNS、握手、传输、收件决策、MCP）与 protobuf 协议组成，安全规范见 docs/PROTOCOL.md。

技术创新：一是注视锁定选设备——在「空间视图→空间选设备」中用手柄把接收设备标记到实际位置（A 键标记，眼动校准后注视光点按 A 确认），之后注视已标记位置按 A 即可选中；位置不可用或权限未授时可按名称选择。二是配对与传输安全：同一受信局域网或已授权调试隧道内，临时 X25519 ECDH 派生原创四符号 Cyber-Sigil 验证印记，双方核对符号顺序并点「配对码一致」后才建立会话；传输用 HTTP 加临时配对加 SHA-256 校验，连接前校验私有目标地址并固定传输地址。三是同意优先闭环：发送方选文件、预览、选接收方、核对配对码后，点带设备名的发送按钮传输才开始；接收方在收件箱查看设备、文件名、大小与配对码，独立选择接受保存或拒绝；文件落盘 Downloads/GazeDrop，Mac 伴侣存 ~/.gazedrop/inbox 并保留待决文件 24 小时；发送页按字节显示进度（21.3MB 照片的 34%、7.4MB/21.3MB），接收方保存后回执「对方已保存、SHA-256 已核对」；README 的 7.6 秒实录记录 14.9MB 文件完整送达与保存。断线时配对有效期内继续查询、短时每 5 秒重试。四是多形态内容与 Agent 接力：支持系统文件选择器与系统分享（相册/文件管理器「分享→GazeDrop」）和图片预览；可分享最多 4KiB 会话摘录，预览显示全文并自动遮盖疑似密钥，接受后存 UTF-8 文本并可重读。Agent 上下文胶囊（.agctx.json，Schema 1.0）打包脱敏的仓库名、分支、变更摘要、diff 统计、任务意图与关键摘录，收发双侧执行密钥脱敏与敏感文件过滤，以 0600 权限写入收件目录；MCP 工具含 gazedrop_send_file、gazedrop_send_context、gazedrop_list_peers、gazedrop_inbox_list、gazedrop_approve_dispatch、gazedrop_scan_analyze，可派发给本机 Claude Code、Codex 等 Agent；光鉴 OptiScan 现实物体光学扫描经 /api/v1/scan/analyze 与 MCP 提供视觉模型分析。网络支持 mDNS 双向发现、ADB reverse/forward 与 renew-usb-peer 登记脚本、多伴侣实例和 gazedrop://beam 深链。

产品体验：默认中文、一键 English 并记忆；原创「收件槽」三层图标（文件滑入浅蓝槽口）贯穿启动器、网页与 Android；传输记录区分已送达、已保存、已拒绝；每个文件与摘录都有接收方独立同意门，文字发送前可预览脱敏全文。

应用价值：它把空间设备间最基础的文件交接做成零账号、零云、接收方同意、全程可校验的本地协议与完整实现，并用上下文胶囊解决多 Agent 工作流中的任务状态接力；注视选择加四符号配对让 MR 设备选择自然且可核对。面向开发者多机协作、课堂与办公场景。作品以 Boulea7 团队独立开发，MIT，无版号，按「无版号」填报；品牌、图标、界面与素材均为原创，不使用第三方作品专有名称。
---

## 三、参选素材清单（副本位于 `assets/`，已用指定 venv 的 Pillow 检查尺寸/大小并逐张 Read 目视核验）

| 上传顺序建议 | 素材文件 | 规格（实测） | 内容与核验结论 |
| --- | --- | --- | --- |
| 1（主视觉） | `assets/gazedrop-1-file-send.png` | 2480×1520 PNG，约 606 KB | 当前新版发送页：GazeDrop 原创图标与品牌、发送/收件箱/传输记录页签、文件投送（梅斯基特沙丘.webp 预览）、附近设备与「与此设备配对」「忘记本机连接」、空间视图/English；白色干净界面，无旧 IP 文字、无黑边、无房间画面；来自 `docs/media/paired-file-headset.png` |
| 2 | `assets/gazedrop-2-transfer-progress.png` | 1280×780 PNG，约 61 KB | 真实传输进度页：Mac 工作台/本机已连接、接收端「头显测试端」、死亡谷沙丘.png 21.3MB、正在发送 34%（7.4MB/21.3MB），按字节显示进度；与 README 配图说明一致，无旧 IP 文字 |
| 3 | `assets/gazedrop-3-transfer-records.png` | 2464×1054 PNG，约 105 KB | Mac 网页伴侣「传输记录」：沙丘共享-1204.webp 已接收、来自 PICO Space Pro、416.8KB、SHA-256 已核对；证明送达与完整性回执闭环 |

视频链接（第 06 题）已填 README 内的干净 7.6 秒实录 user-attachment 链接，已下载抽 8 帧核验为新版白色传输界面（桌面乙、海面-样张合集.zip 14.9MB、进度与 SHA-256 回执）。弃用：`gazedrop-xr-poster.png`、`gazedrop-xr-locked-poster.png`、`preview.webp`、`android/assets/banner-*.png` 与 Release v0.1.0 showcase 均为改名前含第三方 IP 专有名称烤字的旧品牌资产，一律不选、不链接；旧 Release 视频 `gazedrop-xr-showcase.mp4` 已抽帧确认含旧品牌画面。

---

## 四、备料备注（不粘贴，供申报人本人提交前确认）

1. 表单需本人登录腾讯文档后填写；本包未提交。截止 2026-12-06。
2. 本稿按任务指定新命名撰写（光鉴 OptiScan、接力 Relay/上下文胶囊）；截至备料时 `gazedrop-xr` 工作树仍有 29 个文本文件含旧词（改名 PR 分支 `ux/consent-first-sharing` 进行中，README 已整体重写为干净的文件互传主线）。所选三张截图与 README 视频均来自当前干净界面；提交前建议确认改名补丁合入后再发新版 APK/海报。
3. 简介中 MCP 工具名与协议字段来自当前 `daemon/internal/mcp/server.go` 与 `docs/PROTOCOL.md`（PROTOCOL 第 5 节标题仍为旧名，属待改文档）；功能本身在代码中存在。
4. 联系人两项留空由本人填写；COI/雇主政策与提交授权由本人确认。
