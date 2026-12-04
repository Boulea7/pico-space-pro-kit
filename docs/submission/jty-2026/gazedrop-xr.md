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
| 04 | 参评作品名称*（50字内） | `GazeDrop XR：PICO Space Pro 注视锁定、同意优先的局域网隔空快传` |
| 05 | 参评作品版号 | ☑ 无版号 |
| 06 | 宣传视频链接（选填） | `https://github.com/user-attachments/assets/be9afbbd-8eff-472c-ba15-baa624133d00`（README 内嵌的 7.6 秒公开实录：14.9MB 压缩包经两个桌面伴侣回环传输，进度 8%→94%、送达、SHA-256 核对、对方已保存；已下载抽帧核验为干净的新版白色界面，无旧 IP 文字） |
| 07 | 参评企业/产品简介*（2000字内） | 见第二节正文 |
| 08 | 参选作品素材* | 3 张合规副本，见第三节 |
| 09 | 参评联系人姓名* | （留空，本人填写） |
| 10 | 联系方式（微信/电话/邮箱）* | （留空，本人填写） |

---

## 二、可直接粘贴的简介正文

GazeDrop XR 解决一个具体的空间计算日常问题：在 PICO Space Pro 和附近的电脑或另一台头显之间传文件，不需要拔线、登录云盘或加好友。作品以 MIT 协议开源，仓库地址 https://github.com/Boulea7/gazedrop-xr ，由 PICO Spatial Compose 原生 Android 客户端（Kotlin）、React 网页伴侣、Go 编写的 gazedropd 守护进程（mDNS 发现、X25519 握手、传输、收件决策与 MCP 服务）和 protobuf 线协议组成，完整安全规范见 `docs/PROTOCOL.md`，Android 侧有 `testDebugUnitTest`、lint 与 assembleDebug 验证。

技术创新围绕「注视选择 + 密码学配对 + 同意门禁 + Agent 接力」四层展开。第一，注视锁定选设备：在 PICO 的「空间视图→空间选设备」中，用户把右手柄放到已核对配对码的接收设备旁按 A 键标记实际位置，完成系统眼动校准后看向光点按 A 确认；之后在共享空间里注视已标记的设备位置再按 A 即可选中接收方；位置不可用、眼动权限未授予或标记过近时，可以直接按名称选择，功能不被单一输入通道锁死。第二，配对与传输安全：两台设备连接同一受信局域网或经已授权的 USB/无线调试隧道，配对使用临时 X25519 ECDH 密钥交换，并派生原创的四符号 Cyber-Sigil 验证印记（16 符号调色板），双方在各自屏幕上核对符号与顺序、点击「配对码一致」后才建立会话；传输协议 v1 使用 HTTP、临时配对会话与 SHA-256 文件校验，客户端连接前校验私有目标地址、传输期间固定该地址，协议文档还规定了 CORS 与明文传输的隧道护栏。第三，同意优先的接收闭环：发送方必须先选择文件、预览、选择接收设备、核对配对码，再点击带接收设备名称的发送按钮，传输才开始；接收方在收件箱查看发送设备、文件名、大小与配对码后，独立选择「接受并保存」或「拒绝」；接受的普通文件保存在 `Downloads/GazeDrop`，用系统文件管理器即可打开，Mac 网页伴侣默认存到 `~/.gazedrop/inbox/`，完整到达的待决文件与决定在伴侣重启后保留 24 小时；发送页按实际字节显示进度（例如 21.3MB 照片的 34%、7.4MB/21.3MB），接收方校验完文件后发送页标出「已送达」，接收方保存或拒绝后再显示最终决定，落盘文件与源文件 SHA-256 一致——README 中的 7.6 秒实录记录了 14.9MB 文件从发送、送达到「对方已保存、SHA-256 已核对」的全过程。临时断线时在原配对有效期内继续查询，短暂断线每 5 秒重试，遇到另一台设备或连续四次失败时登记脚本自动停止。

产品体验上，GazeDrop 支持系统文件选择器与系统分享入口：在系统相册或文件管理器选中文件后点「分享→GazeDrop」，文件出现在发送页并可预览图片；发送页支持所选照片预览、更换文件、附近设备刷新、与此设备配对、忘记本机连接。除普通文件外，还可以分享会话摘录或交接说明：在头显发送页点「分享摘录」，或在其他应用选中文字后共享给 GazeDrop，预览会显示接收方将看到的全文（最多 4 KiB），识别到的疑似密钥在预览中自动遮盖，核对文字、接收方与配对码后才发送；接收方在收件箱展开阅读并选择保存或拒绝，接受的摘录以 UTF-8 纯文本保存，在「收件箱→已存摘录」中可重读复制，重开应用仍在。界面默认中文、顶部 English 一键切换并记忆选择；应用图标是原创的「收件槽」三层图形（一张文件正滑入浅蓝色槽口），PICO 启动器底板、文件与槽面分层，网页标签、网页伴侣与 Android 启动器沿用同一图形，`brand/gazedrop.svg` 与图标导出验证脚本在仓内公开。

面向 AI Agent 协作，GazeDrop 把「传文件」扩展为「上下文接力」：Agent 上下文胶囊（`.agctx.json`，Schema 1.0）打包脱敏后的仓库名、分支、变更摘要、diff 统计、任务意图（Prompt）与关键文件摘录，不传输原始凭据或完整仓库树；发送方 PackWorkspace 与接收方 ReceiveCapsule 双侧强制执行 SanitizeCapsule 密钥脱敏和敏感文件过滤，接收侧以 0600 权限写入收件目录并生成 `.handoff.md` 与 `.receipt.json`。守护进程同时暴露 MCP 工具（`gazedrop_send_file`、`gazedrop_send_context`、`gazedrop_list_peers`、`gazedrop_inbox_list`、`gazedrop_approve_dispatch`、`gazedrop_scan_analyze`），可把胶囊派发给本机 Claude Code、Codex、Antigravity 等 Agent；其中光鉴 OptiScan 现实物体光学扫描能力由守护进程调用视觉模型分析真实物体并生成参数档案，HTTP 端点 `/api/v1/scan/analyze` 与 MCP 工具同名开放。网络部署上，同一受信局域网可走 mDNS 双向发现（`_gazedrop._tcp.local.`），也可用 `adb reverse`/`forward` 与仓内 `scripts/renew-usb-peer.sh` 经 USB 隧道登记头显，还能以固定 `--peer-id` 和独立下载/收件/暂存目录并行运行多个伴侣实例，深链 `gazedrop://beam?peer=...&host=...&port=...` 可直接唤起指定对端。

应用价值上，GazeDrop 把空间计算设备之间最基础的文件交接做成了「零账号、零云、接收方同意、全程可校验」的本地协议与完整实现，并进一步用上下文胶囊解决多 Agent 工作流中「把当前任务状态从头显/电脑递给另一个 Agent」的新问题；注视锁定与四符号配对让 MR 中的设备选择自然且可核对，同意门禁和双侧脱敏把隐私与安全做进默认流程。作品以 Boulea7 团队名义独立开发，MIT 开源，无游戏版号，按「无版号」填报；品牌、图标、界面与素材均为原创，不使用任何第三方作品的专有名称。

---

## 三、参选素材清单（副本位于 `assets/`，已用指定 venv 的 Pillow 检查尺寸/大小并逐张 Read 目视核验）

| 上传顺序建议 | 素材文件 | 规格（实测） | 内容与核验结论 |
| --- | --- | --- | --- |
| 1（主视觉） | `assets/gazedrop-1-file-send.png` | 2480×1520 PNG，约 606 KB | 当前新版发送页：GazeDrop 原创图标与品牌、发送/收件箱/传输记录页签、文件投送（梅斯基特沙丘.webp 预览）、附近设备与「与此设备配对」「忘记本机连接」、空间视图/English；白色干净界面，无旧 IP 文字、无黑边、无房间画面；来自 `docs/media/paired-file-headset.png` |
| 2 | `assets/gazedrop-2-transfer-progress.png` | 1280×780 PNG，约 61 KB | 真实传输进度页：Mac 工作台/本机已连接、接收端「头显测试端」、死亡谷沙丘.png 21.3MB、正在发送 34%（7.4MB/21.3MB），按字节显示进度；与 README 配图说明一致，无旧 IP 文字 |
| 3 | `assets/gazedrop-3-transfer-records.png` | 2464×1054 PNG，约 105 KB | Mac 网页伴侣「传输记录」：沙丘共享-1204.webp 已接收、来自 PICO Space Pro、416.8KB、SHA-256 已核对；证明送达与完整性回执闭环 |

视频链接（第 06 题）已填 README 内的干净 7.6 秒实录 user-attachment 链接，已下载抽 8 帧核验为新版白色传输界面（桌面乙、海面-样张合集.zip 14.9MB、进度与 SHA-256 回执）。弃用：`gazedrop-xr-poster.png`、`gazedrop-xr-locked-poster.png`、`preview.webp`、`android/assets/banner-*.png` 与 Release v0.1.0 showcase 均为旧品牌（智子/三体/Kiroshi/Sophon 等烤字）资产，一律不选、不链接；旧 Release 视频 `gazedrop-xr-showcase.mp4` 已抽帧确认含旧品牌画面。

---

## 四、备料备注（不粘贴，供申报人本人提交前确认）

1. 表单需本人登录腾讯文档后填写；本包未提交。截止 2026-12-06。
2. 本稿按任务指定新命名撰写（光鉴 OptiScan、接力 Relay/上下文胶囊）；截至备料时 `gazedrop-xr` 工作树仍有 29 个文本文件含旧词（改名 PR 分支 `ux/consent-first-sharing` 进行中，README 已整体重写为干净的文件互传主线）。所选三张截图与 README 视频均来自当前干净界面；提交前建议确认改名补丁合入后再发新版 APK/海报。
3. 简介中 MCP 工具名与协议字段来自当前 `daemon/internal/mcp/server.go` 与 `docs/PROTOCOL.md`（PROTOCOL 第 5 节标题仍为旧名，属待改文档）；功能本身在代码中存在。
4. 联系人两项留空由本人填写；COI/雇主政策与提交授权由本人确认。
