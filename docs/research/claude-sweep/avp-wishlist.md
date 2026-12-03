# Apple Vision Pro 社区愿望清单调研：八类「AVP 做不到 / 做得痛」的需求如何映射为 PICO Space Pro 机会

> **调研日期**：2026-12-04
> **调研主题**：系统梳理 Apple Vision Pro（下称 AVP）社区（r/VisionPro、Hacker News、MacRumors 论坛、X 等）中呼声最高、但 visionOS 受平台限制做不到或做得很差的事——侧载与分发、相机访问、多 Mac 屏与逐 App 窗口、文件系统与本地媒体、自动化、手柄与 HDMI 外设、PC/云串流、多用户交接——并映射到 PICO Space Pro（B3110 / SM8850P / PICO OS 6 / Android 16）凭 ADB、开放 SDK 与 Android 生态可以原生给出的机会。
> **证据方法**：本次调研实际执行 20+ 次检索/API 查询，深读 20+ 个不同来源。因本机环境对 `reddit.com` 主站返回 403、MacRumors 论坛返回 403、共享会话的 WebSearch 额度耗尽，Reddit 内容通过 PullPush 归档 API（`api.pullpush.io`）检索与取评论，Hacker News 通过 Algolia API 与 item API 取全文讨论，Apple 文档通过其官方文档 JSON 接口与支持页直取，GitHub 经 `gh`/GitHub API 核实星标与状态。所有社区分数/评论数为归档快照（2026-12-04 前后抓取），属**用户个人经验/社区信号**，不是市场调查数据。
> **与仓库已有文档的关系**：本报告不重复 [`../../VISIONOS_MIGRATION_AND_PITFALLS.md`](../../VISIONOS_MIGRATION_AND_PITFALLS.md) 的设计迁移与 12 项避坑、[`../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) 的 PICO 产品蓝图、[`../../PLAYSTATION_AND_BEYOND_VISION.md`](../../PLAYSTATION_AND_BEYOND_VISION.md) 的串流/外设实测，只补充「AVP 社区需求证据链 + 缺口排序 + 新点子」，并在末节给出对现有项目的增量启示。

---

## 一、结论速览

1. **AVP 三年社区愿望高度收敛到八个「开放度缺口」**：侧载/第三方分发、主相机访问、多 Mac 屏与逐 App 窗口、文件系统/本地媒体、自动化与后台、手柄/HDMI 输入、PC/云串流、多用户与设备交接。八类需求在 AVP 上的共同形态是「官方留一道窄门（企业 entitlement / TestFlight / 开发者自签），社区用逆向、签名服务、第三方 App 硬绕」；而 PICO Space Pro 的 Android 16 + 完整 ADB + 开放 SDK + 全功能 USB-C/DP 是这些需求的**原生解**，这是本项目矩阵最核心的差异化叙事。

2. **最强信号：AVP 用户已经在逆向运行 Android VR 内容**。开源项目 [Klepton](https://github.com/shinyquagsire23/Klepton)（2026-08-09 创建，MIT 协议，调研时 279 stars / 35 forks，2026-11-13 仍在推送）用自研 `klepton-ld` 把 Android `.so` 翻译成 Apple `.dylib`，经 ANGLE(Metal)/MoltenVK 把 Quest/Android XR APK 跑上 visionOS 与 macOS，README 列出已可运行 Beat Saber 1.6/1.28/1.40、BONELAB、SUPERHOT VR、Resident Evil 4 VR、OpenBrush、Half-Life 2、Portal、Into the Radius、Red Matter 2 等；其发布讨论在 HN 拿到 [192 分 / 63 评论](https://news.ycombinator.com/item?id=49238818)。**这些 APK 在 PICO Space Pro 上是原生 Android 应用，不需要任何翻译层**——这是「AVP 社区想要的东西，PICO 开箱即有」最有说服力的证据。

3. **侧载需求真实且已形成灰色/半灰色生态**。r/VisionPro 热帖 [「Fortnite running directly on the Vision Pro」](https://www.reddit.com/r/VisionPro/comments/1nkwcol/)（2025-09-19，94 分 / 22 评论）中，发帖人自述「I was able to sideload it from Signulous」，并用 8BitDo 蓝牙手柄游玩移动版 Fortnite 约一小时；同帖作者在评论区补充「If you enable developer you are able to sign and install apps that are not available on the Vision Pro with the ipa file」。签名服务 [Signulous 官网](https://signulous.com/) 主打「Sideload iOS and tvOS Apps」、云签名与开发/分发证书（首页未提及 Vision Pro，故「支持 AVP」仅为上述用户自述）。与此同时 Apple 官方支持页 [《Unauthorized modification of visionOS》](https://support.apple.com/guide/apple-vision-pro/dev58c4a41bf/visionos) 明确：未授权修改（越狱）违反 visionOS 软件许可协议，Apple 可拒绝服务，可能导致崩溃、数据丢失、电池异常、iCloud/iMessage/FaceTime/Apple Pay 等服务失效，未来更新甚至可能让设备「permanently inoperable」。**一边是用户愿意付费签名硬闯，一边是官方以变砖风险威慑——开放平台的机会窗口明确。**

4. **主相机是 AVP 的「企业围墙」**。Apple 官方文档 [Accessing the main camera](https://developer.apple.com/documentation/visionos/accessing-the-main-camera) 明确：visionOS 对相机与传感器访问设限，主相机（左右双目）访问属于 **enterprise APIs**，示例工程「requires a valid license file to display the main camera」，必须申请 entitlement `com.apple.developer.arkit.main-camera-access.allow` 并配置 `NSMainCameraUsageDescription`；企业 API 总览见 [Building spatial experiences for business apps with enterprise APIs for visionOS](https://developer.apple.com/documentation/visionos/building-spatial-experiences-for-business-apps-with-enterprise-apis)。普通开发者拿不到双目主相机流，而这正是实时翻译、物件识别、检修 HUD、空间采集等「相机优先」应用的地基。Macworld 早在 2023-07 就指出 AVP 首发缺失 [Maps AR 步行导航、翻译、Visual Lookup](https://www.macworld.com/article/1991763/apple-vision-pro-missing-features-maps-translation-lookup.html) 三个最适合头显的世界感知能力。

5. **多 Mac 屏是三年未决的第一生产力痛点，且 AVP 直到 visionOS 27 才补「一键连」**。首发 Mac Virtual Display（MVD）只有单块虚拟屏且[要求与 Mac 同一 Apple ID](https://news.ycombinator.com/item?id=39425085)（2024-02，42 分 / 77 评论，大量评论讲述联邦 Apple ID/MDM/Sidecar 失败）；visionOS 2.2 才加入[超宽显示选项](https://news.ycombinator.com/item?id=42112103)（2024-11）；visionOS 27（2026-06 WWDC）才推出 [MVD 一键连接 widget，Mac 合盖也能连](https://www.reddit.com/r/VisionPro/comments/1u0kafd/)（312 分 / 40 评论，为本次采集到的 Mac 主题最高分帖），[visionOS 27 增强清单](https://www.reddit.com/r/VisionPro/comments/1u0gc0z/)（112 分 / 84 评论）亦确认「Connect to Mac with just a tap even when it's closed」。社区甚至自研 [Peel 原型](https://www.reddit.com/r/VisionPro/comments/1ph1rh7/)（2025-12，66 分 / 31 评论）把 Mac 的**单个 App 窗口**各自串流成独立空间窗，绕开「整屏 MVD」；商业工具 [choclift 2.2](https://www.reddit.com/r/VisionPro/comments/1urzgr5/)（2026-07，311 分 / 31 评论）则给空间 Mac 工具加 Apple Shortcuts 集成。**PICO 侧已有现场实测：同一 USB-C 10 Gb/s 连接上 Mac 枚举三块 3840×2160@90Hz 的 `PICO Streaming Display`**（见仓库 [`../../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../../MAC_THREE_DISPLAY_FIELD_REPORT.md)），官方 PICO 互联[最多三个模拟屏](https://www.picoxr.com/cn/software/pico-connect)，扩展坞另有 DP/HDMI/USB-C 输入与 [4K90 DP 直连](https://www.picoxr.com/cn/products/pico-space-pro/)。

6. **自动化能力被 Apple 官方文档点名砍动作**。Apple 支持页 [在 Apple Vision Pro 上使用「快捷指令」](https://support.apple.com/guide/apple-vision-pro/tan86d877255/visionos) 说明 Shortcuts 以 iPad App 形态运行、可点按或 Siri 触发，但明确列出 visionOS 上**不可用的动作包括「Take Screenshot（截屏）、Get Clipboard（获取剪贴板）、Start Call（拨打电话）」**，且「Not all automations are available, such as Open App and Recognize Sound」（打开 App、识别声音等自动化触发器不可用）。对一个自称「空间计算机」的设备，这直接堵死了「佩戴状态/声音/事件 → 系统动作」的自动化玩法；PICO 作为 Android 16 设备，可走 Intent、无障碍、ADB shell、`pico-cli` 与本仓库已有的 [MCP server（36 个只读工具 / 64 个含写工具）](../../../README.md) 构建等价且更强的自动化层。

7. **游戏与串流是 AVP 社区最活跃、自建工具最密集的领域，且每个方案都在补平台短板**：官方 [Steam Link visionOS beta](https://www.reddit.com/r/VisionPro/comments/1sexctx/)（2026-04，229 分 / 54 评论，4K、曲面屏、仅 2D）；[Moonlight XrOS](https://www.reddit.com/r/VisionPro/comments/1igu1y5/)（109 分 / 86 评论，TestFlight 曲面屏，曲面模式下键鼠不支持、HDR 自 visionOS 2.0 起损坏）；[ALVR 修复 Wi-Fi](https://www.reddit.com/r/VisionPro/comments/1ox07bu/)（157 分 / 104 评论，靠 visionOS 26 一个未公开 entitlement 消除 AWDL 延迟）；[KRVR 上架 App Store](https://www.reddit.com/r/VisionPro/comments/1t3vrlw/)（89 分 / 66 评论，FoveatedStreaming + NVIDIA CloudXR、PSVR2 Sense 震动、90Hz 手部追踪、座舱透视遮罩、多显示器桌面查看器，要求 visionOS 26.4+；其 [v1.3.6.1](https://www.reddit.com/r/VisionPro/comments/1tpiw7n/) 已支持完整 SteamVR/OpenVR）；[Portal 原生支持 GeForce NOW](https://www.reddit.com/r/VisionPro/comments/1v8tvps/)（100 分 / 43 评论，最高 5K HDR 120fps AV1、自研深度估计实时 3D 转换、手柄震动、蓝牙键鼠）。手柄方面，Apple 与 Sony [2024-12 被曝洽谈游戏手柄合作](https://news.ycombinator.com/item?id=42367248)，PSVR2 Sense 直到 [visionOS 26 才经新的 `accessory tracking` AR 类别被识别为游戏手柄](https://www.reddit.com/r/VisionPro/comments/1l7yfxi/)（236 分 / 94 评论），[visionOS 27 才允许覆盖手柄 Home 键](https://www.reddit.com/r/VisionPro/comments/1u2bg3r/)（76 分）——因为此前按 Home 会触发 visionOS 主界面，串流/模拟器体验残缺。社区高赞[《A Guide to High End Gaming on Apple Vision Pro》](https://www.reddit.com/r/VisionPro/comments/1n0hw6d/)（152 分 / 54 评论）评论区最高赞方案是「PC + Apollo/Sunshine + Moonlight」，并有用户直喊 **「We definitely need HDMI input for Vision Pro. I would totally buy a different strap like the developer strap that supported it.」**（同帖评论，3 分）；采集卡方案（Elgato + CaptureLinker、Shadowcast 2 Pro、PXPlay）被反复讨论但 HDR/延迟/画质各有妥协。PICO 侧内核已验证 `CONFIG_HID_PLAYSTATION=y`、DualSense 直连、MS2130 UVC 采集、USB-MIDI/DAC 与 DP-PCVR（见 [`../../PLAYSTATION_AND_BEYOND_VISION.md`](../../PLAYSTATION_AND_BEYOND_VISION.md)、[`../../CONTROLLERS_AND_TRACKERS.md`](../../CONTROLLERS_AND_TRACKERS.md)），`spacepro gaming` 已内置 `controller-check`/`uvc-check` 与 Artemis/Moonlight/moonlight-xr/Chiaki/ALVR/WiVRn 的 SHA-256 安装。

8. **竞争叙事已从「AVP vs Quest」变成「AVP vs Android XR」，而开放度是 Android 阵营的核心卖点**。Android Authority 作者 Brady Snyder（首发日花 $3,500 购入 AVP）在 [2025-12-03 的长文](https://www.androidauthority.com/i-wish-i-waited-samsung-galaxy-xr-3617651/) 中直言后悔没等 Galaxy XR：AVP 上 Netflix/YouTube/Spotify 因开发者 opt-out 完全缺失，兼容 App 约 150 万而非 iOS 目录近 200 万；Galaxy XR/Android XR 取消开发者 opt-out、几乎兼容 Google Play 350 万应用，分辨率 3552×3840、FOV 约 109°（文章估算 AVP 约 100°），价格约一半；文末 565 人投票中「更低价格」34%、「更好硬件/显示」21%、「更强 App/软件支持」19%。r/VisionPro 上 AVP 首日用户的 [GalaxyXR 30 分钟体验帖](https://www.reddit.com/r/VisionPro/comments/1of2pb0/)（206 分 / 122 评论）与[「研究完 vision pro vs android xr，我觉得 Apple 悄悄放弃了」](https://www.reddit.com/r/VisionPro/comments/1ou8tpr/)（42 评论）显示 AVP 核心用户正在认真迁移比较。**PICO Space Pro 比 Galaxy XR 走得更远：它是完整 Android 16 + 可 ADB 侧载 + 可 SSH/ Termux 级开发 + 全功能 USB-C/DP + 原生 6DoF 手柄与眼动，而不只是「兼容手机 App」。**

9. **AVP 社区的「小而痛」愿望是现成的低成本选题库**：[visionOS 27 愿望清单长帖](https://www.reddit.com/r/VisionPro/comments/1txzv0u/)（2026-06-05，86 分 / 47 评论）系统提出戴 AVP 时自动解锁 iPad/Mac、看其他 Apple 设备屏幕时自动增强到全分辨率、多用户 profile（家庭共享经济学：$3,500 设备不可能人手一台，多用户反而促进销售）；评论区高频补充「更好的窗口管理、减少对 MVD 的依赖」「第三方 App 也能用 Apple TV 式大影院环境」「**允许多个音频源同时播放（x1000）**」「窗口激活/非激活透明度可控」「关闭手部遮挡渲染」「更多国家/地区商店」。另有 [Night Shift 蓝光调节请求](https://www.reddit.com/r/VisionPro/comments/1r5ump0/)（33 分）、[把视频交给朋友时的交接流程过于复杂](https://www.reddit.com/r/VisionPro/comments/1n4unu4/)（26 分 / 38 评论）、[App 愿望清单：正经篮球/空气曲棍球、沉浸式散步](https://www.reddit.com/r/VisionPro/comments/1vols4z/)（11 分）、[2024 年首版愿望清单中的「窗口跟随人移动钉住」](https://www.reddit.com/r/VisionPro/comments/1arlhdz/) 等。这些需求大多不需要旗舰算力，却直接决定日常留存与口碑。

10. **商业化与比赛窗口就在眼前，AVP 需求清单可直接转成参赛选题**。据仓库 [`../../CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md) 整理的公开规则：**PICO Space Program 2026 中国区**作品提交截止 `2026-12-19 09:00 UTC+8`（距本报告日期仅 15 天），总奖金池超 ¥462,400 + 6 台 PICO Space Pro，12-26 北京线下决赛，要求多窗口、30 分钟无崩溃，开源/可二次开发加分，入口 [spaceprogram-cn.picoxr.com](https://spaceprogram-cn.picoxr.com/)；**全球「Build with AI」赛区**（XR Bootcamp 执行）提交截止 `2027-02-01 12:00 PT`，$50,000 奖池、无需真机（官方 Emulator + `pico-cli` 评审），入口 [pico-space-program.devpost.com](https://pico-space-program.devpost.com/)。AVP 社区验证过的痛点 + 本仓库已有七个项目矩阵，正好可以在两个赛区分别打「中国区完整产品 + 开源加分」与「全球区 AI 叙事 + 英文 Demo」。

---

## 二、详细发现

### 2.1 调研方法、证据分级与访问限制

- **证据分级**：下文标注【官方】= Apple/PICO 官方文档或支持页；【媒体】= 媒体/博客报道或评论文章；【用户经验】= Reddit/HN 帖子与评论中的个人陈述。社区分数仅反映该帖在归档时点的互动热度。
- **检索覆盖**：WebSearch 5 组主题查询（预算随后被共享会话耗尽）；HN Algolia 按 sideload/camera/Mac display/files/controller/streaming 等 14 组查询 + 一次 500 条「Vision Pro」故事语料过滤；PullPush 对 r/VisionPro 执行 17 组关键词检索（去重后 447 个帖子入库）并抓取 9 个重点帖的全部评论（单帖 38–104 条）；WebFetch/直读 Apple 支持页 3 个、Apple 开发者文档 JSON 2 个、Android Authority、Macworld、Signulous、Klepton README；GitHub API 核实 Klepton 元数据。
- **访问限制（影响覆盖面，见「待验证」）**：`reddit.com` 搜索/JSON 对本机返回 403（189KB 拦截页），`old.reddit.com` 302；`forums.macrumors.com` 论坛索引与 `www.macrumors.com` 搜索/WP API/sitemap 均被 403/404/301 拦截；X 需登录未取证。因此 MacRumors 论坛与 X 的一手帖未直接读取，本报告以 Reddit + HN + 媒体 + 官方文档构成证据主干。

### 2.2 八类缺口的社区证据、AVP 边界与 PICO 映射

#### 域 A：侧载、签名与第三方分发——「想装的装不上，能装的要冒险」

**社区证据【用户经验】**：
- [Fortnite 直跑 AVP 帖](https://www.reddit.com/r/VisionPro/comments/1nkwcol/)：用户经 Signulous 侧载移动版 Fortnite，8BitDo 手柄蓝牙游玩，实测一小时无崩溃、仅开局巴士加载时少量掉帧、机身无异常发热；评论区有人追问画质/延迟/发热，作者逐一回应。同帖作者明确给出开发者模式自签路径：「If you enable developer you are able to sign and install apps that are not available on the Vision Pro with the ipa file.」
- [Klepton](https://github.com/shinyquagsire23/Klepton) 代表更硬核的需求：连 iOS 兼容层都不够，社区直接为 visionOS 写 Android VR APK 兼容运行时；HN 讨论中高赞评论把 AVP 比作「重复 iPad 错误的宝宝电脑」，并指出 tinker 社区在让设备「真正有用」。
- [Stratechery《The Apple Vision Pro's missing apps》](https://stratechery.com/2024/the-apple-vision-pros-missing-apps/)（原文署名日期 2024-01-22；HN 讨论帖 2024-01-29，[192 分 / 458 评论](https://news.ycombinator.com/item?id=39176899)）系统记录首发时 Netflix/YouTube/Spotify 等缺席与开发者 opt-out 机制；HN 评论中 PaulHoule 指出 Quest「even runs on Android」、可以侧载手机/平板/TV 应用且「just work most of the time」；joshstrange 明确期待「large curved screen or support for multiple virtual monitors」。
- [Android Authority 后悔文](https://www.androidauthority.com/i-wish-i-waited-samsung-galaxy-xr-3617651/)【媒体】记录 opt-out 导致的 App 缺口与 Android XR「几乎全部 Play 应用」的对照。

**AVP 平台边界【官方】**：
- [Apple 未授权修改警告](https://support.apple.com/guide/apple-vision-pro/dev58c4a41bf/visionos)：越狱/修改违反 SLA，可拒保、可致服务失效与永久不可修复。
- 正规路径只有：App Store（含 iPad/iOS 兼容 App，开发者可 opt-out）、TestFlight、以及开发者模式 + Xcode/证书自签（免费账号签名有效期与能力受限，$99/年开发者计划为正式通道——此点为 Apple 开发者计划通行规则，本次未在 AVP 专属页面重新取证，列入待验证）；欧盟 iOS 侧的第三方市场政策未延伸为 visionOS 的开放侧载（本次未找到 visionOS 第三方应用市场的公开官方来源）。
- Signulous 类服务处于证书签名灰色地带，[其官网](https://signulous.com/)自述提供「development and distribution certificates」「no PPQ checks」等，证书被吊销风险由用户承担。

**PICO Space Pro 映射（原生解）**：
- PICO OS 6 基于 Android 16，[`adb install -r app-release.apk`](../../DISTRIBUTION_AND_STORE.md) 与 `pico-cli url launch`、PICO Developer Center 1.5.1 图形安装均为文档化的正规开发路径；开发者在 [developer.picoxr.com](https://developer.picoxr.com/) 完成认证即可上架 [PICO Store](https://developer.picoxr.com/) / Vibe Lab / Early Access，付费应用走 PICO Entitlement Check。
- 关键差异：**侧载在 PICO 上是开发工作流的一等公民，不是越狱**；用户侧也可安装任意 APK（企业/自用场景），且 Android 的 Intent、包管理、文件分享天然支持「把一个 APK 丢进头显安装」。
- 机会点：把「AVP 用户需要 Signulous/Klepton 才能得到的东西」做成 PICO 上的**一键侧载与 APK 兼容工作台**（见点子 #1），并把「Quest/Android VR APK 兼容清单」做成公开数据资产——Klepton 用翻译层解决的问题，在 PICO 上只需测试兼容性与输入映射。

#### 域 B：相机与传感器访问——「最好的世界感知硬件，锁在企业合同后面」

**社区/媒体证据**：
- [Macworld 2023-07-13](https://www.macworld.com/article/1991763/apple-vision-pro-missing-features-maps-translation-lookup.html)【媒体】：AVP 首发缺少 Maps AR 步行导航（iPhone 已在 80+ 地区提供）、系统翻译、Visual Lookup——三个最能体现头显「透视 + 相机」价值的能力。
- Reddit 愿望帖评论区有人要求「让第三方 App 使用 Apple TV/Safari 沉浸式模式所用的大屏」、要求关闭手部遮挡渲染；[GalaxyXR 对比帖](https://www.reddit.com/r/VisionPro/comments/1of2pb0/)中用户评价 Android XR 透视「bright and clear but perspective is flattened and warped」，说明相机/透视质量与 API 开放度同样是关注点。
- AVP 上已出现的相机周边创新多走企业/配件路线：HN 热帖 [Blackmagic $30K 3D Camera for Vision Pro](https://news.ycombinator.com/item?id=42441502)（273 分 / 327 评论）、[Muse 脑电头带 App](https://www.reddit.com/r/VisionPro/comments/1r5b42h/) 等，都反衬普通开发者拿不到第一方相机流。

**AVP 平台边界【官方】**：见结论 4，主相机双目流 = enterprise entitlement + license file + 申请审批；普通 App 只能用系统透视画面或有限的 ARKit 数据。

**PICO 映射**：
- PICO OS 6 是 Android 16，第三方 App 可走标准 Camera2/CameraX 与 OpenXR 相机/透视扩展；仓库 [`../../APP_FUNCTIONS_CATALOG.md`](../../APP_FUNCTIONS_CATALOG.md) 的 294 项系统 App Functions 中含 `system_control.set_camera_setting` 等相机设置类能力；`spacepro cast camera` 等工具已在真机调用相机/采集链路。
- 需在真机核实：第三方 Spatial/Unity 应用获取**原始 VST 相机帧**（而非仅系统透视合成）的具体 API、权限弹窗与商店审核口径（列入待验证）。
- 机会点：相机优先的空间工具矩阵（实时翻译标牌/菜单、物件识别与讲解、PCB/设备检修 HUD、空间数据采集），直接吃 AVP 企业围墙外的巨大空白；HoloVoice 的离线字幕能力可自然延伸到相机 OCR/视觉翻译（见项目启示）。

#### 域 C：多 Mac 屏与逐 App 窗口——「我要的不是一块巨屏，是我的整个桌面工作流」

**社区证据【用户经验】**：
- [MVD 同 Apple ID 限制 HN 帖](https://news.ycombinator.com/item?id=39425085)：评论区记录联邦 Apple ID、公司 MDM、Sidecar/通用控制失败、Apple 零售员工自己的管理机也无法用 MVD 等真实摩擦。
- [visionOS 2.2 超宽显示测试](https://news.ycombinator.com/item?id=42112103)（2024-11）说明多屏/超宽是逐步挤牙膏。
- [visionOS 27 MVD widget 帖](https://www.reddit.com/r/VisionPro/comments/1u0kafd/)（312 分）与[增强清单](https://www.reddit.com/r/VisionPro/comments/1u0gc0z/)证明「一键连、合盖连」到 2026 年仍是亮点功能。
- [Peel](https://www.reddit.com/r/VisionPro/comments/1ph1rh7/) 的需求陈述最精准：MVD/Sidecar 把 Mac 锁进**单个窗口**，而用户要「Multiple Mac app windows streamed at once」「Direct gesture + touch input into those apps」「Multi-host and multi-client」「Windows stay active and in position even when Vision/iPad is locked」。
- [choclift 2.2](https://www.reddit.com/r/VisionPro/comments/1urzgr5/)（311 分）把 Shortcuts、书签、Emoji Bar 做进空间 Mac 工具，说明「Mac 工作流 + 空间交互」的增强层有付费/传播市场。
- [AVP M5 长期用户帖](https://www.reddit.com/r/VisionPro/comments/1offnk5/)（97 分 / 57 评论）把「Mac mirroring」列为 AVP 相对 Quest 的核心优势，但评论区吐槽虚拟键盘「窗口小、按钮少、三层切换」。

**AVP 平台边界**：MVD 由 Apple 第一方控制，单屏→超宽→一键 widget 的演进以年为单位；第三方无法做逐 App 窗口捕获（Peel 这类工具只能靠 Mac 端屏幕捕获 + 串流自研，且受限于 visionOS 窗口/输入 API）；无原生 DisplayPort 输入。

**PICO 映射（已有实测底座）**：
- 仓库 [`../../MAC_THREE_DISPLAY_FIELD_REPORT.md`](../../MAC_THREE_DISPLAY_FIELD_REPORT.md) 记录 2026-12-04 真机现场：USB-C 档 Mac 枚举三块 4K@90 `PICO Streaming Display`（逻辑 1920×1080），USB 10 Gb/s；HDMI 档为一块 4K30 物理屏 + 两块 4K90 虚拟屏；PICO 互联桌面功能最多三个模拟屏；扩展坞可在 DP/HDMI/USB-C 三路输入切换，DP 直连大屏游戏最高 4K90（[PICO 产品页](https://www.picoxr.com/cn/products/pico-space-pro/)、[PICO 互联页](https://www.picoxr.com/cn/software/pico-connect)）。
- 增量机会：在「三块整屏」之上做 **Peel 式逐 App 窗口**（Mac/Windows 端按窗口捕获、每窗口一路 H.265/AV1、头显端各自成为 Spatial Compose 平面窗，支持眼动/手柄/键鼠注入与窗口布局记忆）；做**多主机同舱**（Mac 三屏 + Windows DP + PS5/Switch UVC 同时存在于一个空间）；把仓库已有的 `spacepro` CLI、MCP 与 [`../../MAC_WATCH_1PASSWORD_UNLOCK.md`](../../MAC_WATCH_1PASSWORD_UNLOCK.md)、[`../../MAC_DISPLAY_CHECK.md`](../../MAC_DISPLAY_CHECK.md) 的 Mac 侧脚本串成「上班一键布局」。
- 诚实边界：现场报告显示三屏「头显逐屏实际呈现帧率」「1–2 秒停顿定位」仍待测量，逐 App 窗口的多路编码/解码与输入延迟需要独立验收（列入待验证）。

#### 域 D：文件系统与本地媒体——「$3,500 的设备，连我自己的 ISO/漫画/NAS 都要靠第三方 App 补」

**社区证据【用户经验】**：
- [CineUltra v1.5.0](https://www.reddit.com/r/VisionPro/comments/1vncbh6/)（2026-08-13，69 分 / 40 评论）：第三方播放器新增 **3D Blu-ray ISO 播放、MV-HEVC 支持、云盘集成**——这类需求系统播放器不覆盖。
- [Comic Vision](https://www.reddit.com/r/VisionPro/comments/1uv9r15/)（2026-07-13，20 分 / 3 评论）：漫画阅读器迭代搜索/自定义列表/**OPDS 第三方书源**；此前「A 360 Viewer」下架导致用户自建 [Image View 360](https://www.reddit.com/r/VisionPro/comments/1tctnt4/)。
- [Suite Browser / Netflix 4K](https://www.reddit.com/r/VisionPro/comments/1uo8kvo/)（127 分 / 65 评论）：第三方聚合浏览器靠实现 Netflix 4K HDR、YouTube 无广告影院、Plex 接入获得高粘性，并主动提供「One-Time Purchase（Legacy）」买断选项且等待 Apple 审批——证明 AVP 用户**愿意为本地/聚合媒体工具一次性付费**。
- [Moonlight XrOS](https://www.reddit.com/r/VisionPro/comments/1igu1y5/) 自述 HDR 自 visionOS 2.0 起损坏、曲面模式丢键鼠，说明系统媒体/渲染管线对高级格式支持长期不完整。
- 愿望帖中「第三方 App 也能用 Apple 影院环境」「多音频源同时播放」均属媒体/文件体验缺口。

**AVP 平台边界**：visionOS 的 Files/文件提供能力受沙箱与 App 容器限制，外接存储与通用文件访问弱；媒体格式与影院环境由第一方掌控；第三方播放器只能在自己的窗口内解决格式问题。

**PICO 映射**：
- Android 16 开放文件系统 + USB-C 全功能（仓库文档已验证 exFAT NVMe、千兆网卡、UVC）、可跑 SMB/NAS 客户端、Termux/proot 与 Linux 工具链（见 [`../../WIRELESS_AND_NETWORKING.md`](../../WIRELESS_AND_NETWORKING.md)、[`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)）；仓库蓝图已有「开放式 3D/4D 高斯泼溅记忆库与无损 NAS 影院」（[`../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) #13，提及 `reality-nas-player`、SpatialMP4）。
- 机会点：做**全格式空间媒体中心**（ISO/MKV/MV-HEVC/3D/VR180/高斯泼溅/SMB/NAS/OPDS/云盘）+ 多音频源混音 + 可被任意 App 调用的文件提供器；用买断制 + 开源解码器切入，直接复刻并超越 CineUltra/Comic Vision/Suite Browser 在 AVP 上验证过的付费意愿。GazeDrop 的局域网文件/上下文胶囊传输可作为媒体入库与设备接力通道。

#### 域 E：自动化与系统集成——「空间计算机却不能自动打开 App、不能取剪贴板」

**官方证据【官方】**：[Apple 快捷指令指南](https://support.apple.com/guide/apple-vision-pro/tan86d877255/visionos) 明确 visionOS 上截屏、获取剪贴板、开始通话动作不可用，Open App、Recognize Sound 等自动化不可用。

**社区证据**：[choclift 2.2](https://www.reddit.com/r/VisionPro/comments/1urzgr5/) 把 Apple Shortcuts 作为 Mac 空间工具的集成卖点（311 分）；[愿望清单帖](https://www.reddit.com/r/VisionPro/comments/1txzv0u/) 要求佩戴 AVP 时自动解锁/增强其他 Apple 设备；本仓库 [`../../IDEAS.md`](../../IDEAS.md) Idea #1 已记录「戴头显遮挡 Face ID → Mac 防锁屏保活」等跨设备自动化的真实边界与方案。

**PICO 映射**：
- Android 的 Intent/Broadcast、无障碍服务、`adb shell`、`pico-cli interact`、294 项 App Functions（[`../../APP_FUNCTIONS_CATALOG.md`](../../APP_FUNCTIONS_CATALOG.md)）、本仓库 `spacepro mcp serve`（36 只读 / 64 工具）构成完整自动化骨架；可做「眼动注视 + 语音 + 佩戴 proximity + 时间/位置 + 网络事件」触发的空间自动化引擎，把 AVP 上被砍的动作（截屏、剪贴板、通话、启动 App、声音识别）全部做成可用积木，并通过 MCP 暴露给 AI Agent。
- NetSight MR 已具备 HA/Matter/米家/TV/ONVIF/SSH 多协议控制（[README](https://github.com/Boulea7/pico-space-pro-kit)），是自动化引擎的天然执行器。

#### 域 F：手柄、输入与 HDMI/外设——「三年才等到 PSVR2 手柄，还不能覆盖 Home 键；没有 HDMI 输入」

**社区/官方时间线**：
- 2024-12：[Apple 与 Sony 洽谈游戏手柄合作](https://news.ycombinator.com/item?id=42367248)（HN）。
- 2025-06（visionOS 26 beta）：[PSVR2 Sense 支持帖](https://www.reddit.com/r/VisionPro/comments/1l7yfxi/)（236 分）记录新 `accessory tracking` 类别、手柄被识别为游戏控制器、拿起手柄自动关闭该手手部追踪。
- 2026-06（visionOS 27）：[Home Button Overrides](https://www.reddit.com/r/VisionPro/comments/1u2bg3r/)（76 分）才允许游戏手柄 Home 键不触发系统主界面。
- 输入生态现状：[Fortnite 用户用 8BitDo](https://www.reddit.com/r/VisionPro/comments/1nkwcol/)；[Portal](https://www.reddit.com/r/VisionPro/comments/1v8tvps/) 支持蓝牙键鼠与 MVD 键鼠；[Moonlight 曲面模式键鼠缺失](https://www.reddit.com/r/VisionPro/comments/1igu1y5/)；[高端游戏指南](https://www.reddit.com/r/VisionPro/comments/1n0hw6d/) 系统梳理手柄/键鼠/采集卡方案，评论区明确要 HDMI 输入、抱怨采集 HDR 妥协。
- AVP 硬件本身无数据口（另购 $299 Developer Strap 仍对外设设限——此价格/限制来自仓库 [`../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md) 引用的既有调研，本报告未重新取证 Apple 商店页，列入待验证）。

**PICO 映射（硬件代差）**：
- Space Pro 计算盒带全功能 USB-C（Host/DP/数据）、官方扩展坞 DP/HDMI/全功能 USB-C；仓库实测/内核配置确认 DualSense（`054c:0ce6`/`0df2`）、`CONFIG_HID_PLAYSTATION=y`、`CONFIG_PLAYSTATION_FF=y`、MS2130 UVC（USB3 YUY2 vs USB2 MJPEG 检测）、USB-MIDI/DAC、exFAT NVMe、千兆网卡；原生 6DoF HyperSense 手柄与 2/3/5 点 Motion Tracker（[`../../CONTROLLERS_AND_TRACKERS.md`](../../CONTROLLERS_AND_TRACKERS.md)、[`../../PLAYSTATION_AND_BEYOND_VISION.md`](../../PLAYSTATION_AND_BEYOND_VISION.md)）。
- 机会点：外设即插即用的**输入诊断与路由层**（`spacepro gaming controller-check/uvc-check` 已有雏形）+ 统一手柄键位/震动/ Home 键策略（Android 上无系统 Home 劫持问题）+ HDMI/UVC 主机直连巨幕模式，把 AVP 用户「买 Developer Strap + 采集卡 + 各种 App 拼凑」的流程压缩成一根线。

#### 域 G：PC/云串流与游戏生态——「社区把平台该做的事全做了一遍」

**社区证据汇总**：Steam Link 官方 beta（2D/4K/曲面）、Moonlight XrOS（TestFlight）、ALVR（AWDL entitlement 修复）、KRVR（CloudXR 注视点 + PSVR2 手柄 + SteamVR）、Portal（PS Remote/Xbox Cloud/GFN 三支柱 + 端侧 3D 转换）、Asobi（PS Remote Play 空间深度更新，[112 分 / 38 评论](https://www.reddit.com/r/VisionPro/comments/1svftdz/)）、[Half-Life: Alyx 通关帖](https://www.reddit.com/r/VisionPro/comments/1ot4fde/)（69 分）、[Retrocade 模拟器前端](https://www.reddit.com/r/VisionPro/comments/1qcsv2q/)（138 分）、[Pokémon 一代移植](https://www.reddit.com/r/VisionPro/comments/1vlks4q/)（156 分）、[Couch Co-Op](https://www.reddit.com/r/VisionPro/comments/1vmhc8o/)（78 分）、[模拟飞行/赛车 rig 愿望](https://www.reddit.com/r/VisionPro/comments/1sn1ys7/)。
**AVP 边界**：无原生 VR 游戏库、无 DP 直连、串流受 AWDL/ entitlement/TestFlight 审核/HDR bug 制约、2D→3D 靠各 App 自研深度模型。
**PICO 映射**：仓库蓝图 #游戏舱（[`../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md`](../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)）已整合 `moonlight-android-xr`（端侧 ZipDepth/MiDaS + DIBR 把 2D 实时转 3D）、Apollo/Artemis（SudoVDA 虚拟屏）、GameNative（本地 Steam/GOG 转译）、PICO-Desktop-HDR-Fix、PicoStreamingMicrophoneKeeper、DP-PCVR；`spacepro gaming install` 可一键装齐。增量是做**统一游戏舱入口与状态机**（见点子 #5），并把 AVP 上被验证的「云游戏 + 端侧 3D 立体化 + 手柄震动」组合做成 PICO 原生、可参赛的完整产品。

#### 域 H：多用户、家庭交接与社交——「$3,500 的设备不该只属于一个人」

**社区证据【用户经验】**：
- [visionOS 27 愿望清单长帖](https://www.reddit.com/r/VisionPro/comments/1txzv0u/) 用整段论证多用户 profile：Mac 有多用户、AVP 被当计算机定价却只有单用户；家庭不可能为每人买一台 $3,500 设备；visionOS 26 仅允许单个 guest 保存眼/手追踪数据；多用户会促进 light seal 等配件销售与家庭购买决策。
- HN 旧帖 [AVP 只有两个账户名额：本人 + 访客](https://news.ycombinator.com/item?id=39037162)（2024-01）。
- [「把视频交给朋友」缺失功能帖](https://www.reddit.com/r/VisionPro/comments/1n4unu4/)（26 分 / 38 评论）：开始播放后交接头显的流程「unnecessarily complicated」。
- [visionOS 26 本地 SharePlay 实测帖](https://www.reddit.com/r/VisionPro/comments/1lbndqc/)（34 分 / 22 评论）显示双人同看是真实场景但体验仍需打磨。
- 社交/协作侧，HN 长帖中 PaulHoule 等讨论眼动头像/Zoom 接入的潜力；仓库已有 Persona/Buffin/OpenLark 客户端与 GazeDrop 的眼神接力。

**PICO 映射与边界**：Android 本身有多用户/访客体系，但 PICO OS 6 头显形态下是否开放多用户 profile、眼动/手型数据如何按用户隔离、商店/支付账号如何切换，本次未取得官方文档正文证据，**列入待验证**。可先做不依赖系统多用户的「家庭交接模式」应用层方案（一键退出当前空间会话、锁定私人 App/文件、进入访客影院/游戏、交接后恢复布局），并把 GazeDrop 的同意门控（consent-gated `.agctx.json`）与 Persona 身份体系作为多用户社交底座。

### 2.3 社区信号热度榜（本次采集的代表性帖子，按互动量排序）

| 信号 | 社区 | 日期 | 分数/评论 | 需求域 |
| --- | --- | --- | --- | --- |
| [visionOS 27 MVD 一键连接 widget](https://www.reddit.com/r/VisionPro/comments/1u0kafd/) | r/VisionPro | 2026-06-08 | 312 / 40 | 多 Mac 屏 |
| [choclift 2.2：空间 Mac + Shortcuts](https://www.reddit.com/r/VisionPro/comments/1urzgr5/) | r/VisionPro | 2026-07-09 | 311 / 31 | Mac/自动化 |
| [UPDATE: talk me out of buying AVP](https://www.reddit.com/r/VisionPro/comments/1ryv5ck/) | r/VisionPro | 2026-03-20 | 254 / 142 | 购买决策/综合 |
| [PSVR2 controllers on visionOS 26](https://www.reddit.com/r/VisionPro/comments/1l7yfxi/) | r/VisionPro | 2025-06-10 | 236 / 94 | 手柄 |
| [Steam Link 官方 visionOS beta](https://www.reddit.com/r/VisionPro/comments/1sexctx/) | r/VisionPro | 2026-04-07 | 229 / 54 | 串流 |
| [GalaxyXR first impressions（AVP 老用户）](https://www.reddit.com/r/VisionPro/comments/1of2pb0/) | r/VisionPro | 2025-10-24 | 206 / 122 | 开放生态对比 |
| [Klepton：Android VR APK 跑上 AVP](https://news.ycombinator.com/item?id=49238818) | HN | 2026-08-10 | 192 / 63 | 侧载/兼容 |
| [The Apple Vision Pro's missing apps](https://news.ycombinator.com/item?id=39176899) | HN/Stratechery | 2024-01-29 | 192 / 458 | App 生态 |
| [ALVR 修复 Wi-Fi（entitlement）](https://www.reddit.com/r/VisionPro/comments/1ox07bu/) | r/VisionPro | 2025-11-14 | 157 / 104 | PCVR 串流 |
| [Pokémon 一代移植 AVP](https://www.reddit.com/r/VisionPro/comments/1vlks4q/) | r/VisionPro | 2026-08-11 | 156 / 35 | 游戏/移植 |
| [A Guide to High End Gaming on AVP](https://www.reddit.com/r/VisionPro/comments/1n0hw6d/) | r/VisionPro | 2025-08-26 | 152 / 54 | 游戏/外设 |
| [Full list of visionOS 27 enhancements](https://www.reddit.com/r/VisionPro/comments/1u0gc0z/) | r/VisionPro | 2026-06-08 | 112 / 84 | 系统愿望 |
| [Moonlight XrOS 曲面屏](https://www.reddit.com/r/VisionPro/comments/1igu1y5/) | r/VisionPro | 2025-02-03 | 109 / 86 | 串流 |
| [GeForce NOW 原生进 Portal](https://www.reddit.com/r/VisionPro/comments/1v8tvps/) | r/VisionPro | 2026-07-28 | 100 / 43 | 云游戏 |
| [AVP M5：Quest3/PSVR2 用户体验](https://www.reddit.com/r/VisionPro/comments/1offnk5/) | r/VisionPro | 2025-10-25 | 97 / 57 | 综合对比 |
| [Fortnite 直接跑在 AVP（Signulous 侧载）](https://www.reddit.com/r/VisionPro/comments/1nkwcol/) | r/VisionPro | 2025-09-19 | 94 / 22 | 侧载 |
| [KRVR 上架 App Store](https://www.reddit.com/r/VisionPro/comments/1t3vrlw/) | r/VisionPro | 2026-05-04 | 89 / 66 | PCVR |
| [Wishlist for visionOS 27](https://www.reddit.com/r/VisionPro/comments/1txzv0u/) | r/VisionPro | 2026-06-05 | 86 / 47 | 愿望清单总帖 |
| [visionOS 27 手柄 Home 键覆盖](https://www.reddit.com/r/VisionPro/comments/1u2bg3r/) | r/VisionPro | 2026-06-10 | 76 / 7 | 手柄 |
| [Open up the theater please](https://www.reddit.com/r/VisionPro/comments/1l83sdu/) | r/VisionPro | 2025-06-10 | 67 / 20 | 媒体环境 |
| [Peel：逐 Mac App 窗口串流原型](https://www.reddit.com/r/VisionPro/comments/1ph1rh7/) | r/VisionPro | 2025-12-08 | 66 / 31 | 多 Mac 屏 |
| [Netflix 4K HDR（Suite Browser）](https://www.reddit.com/r/VisionPro/comments/1uo8kvo/) | r/VisionPro | 2026-05-28 | 127 / 65 | 媒体/付费 |
| [Mac Virtual Display 要求同一 Apple ID](https://news.ycombinator.com/item?id=39425085) | HN | 2024-02-19 | 42 / 77 | Mac 生态限制 |

### 2.4 缺口 → PICO 能力 → 产品机会映射总表

| AVP 社区痛点（证据强度） | AVP 平台边界（官方/事实） | PICO Space Pro 原生底座（仓库已验证/官方） | 可做产品方向 |
| --- | --- | --- | --- |
| 侧载 Fortnite/Android VR APK（强：热帖+Klepton 279⭐） | 禁越狱警告、自签有效期、opt-out、无开放侧载市场 | Android 16 + `adb install` + pico-cli + PDC + Vibe Lab/Store | 一键侧载/APK 兼容工作台、Quest APK 兼容清单 |
| 主相机/世界感知应用（强：官方企业围墙） | 主相机需 enterprise entitlement + license | Android Camera2/CameraX、OpenXR、App Functions 相机设置 | 相机翻译/识别/检修 HUD 工具集 |
| 多 Mac 屏/逐 App 窗口（极强：三年高赞） | 单 MVD→超宽→27 一键 widget；同 Apple ID | 三 4K90 虚拟屏实测、USB-C 10G、PICO 互联三屏 | Peel 式逐 App 窗口 + 多主机空间舱 |
| 文件/ISO/NAS/漫画/云盘（强：多个付费第三方） | 沙箱文件、格式与影院环境受控 | 开放文件系统、exFAT NVMe、SMB、Termux、USB-C | 全格式空间媒体中心 + OPDS + 买断 |
| 自动化/快捷指令（中强：官方砍动作） | 截屏/剪贴板/通话/Open App 自动化不可用 | Intent/ADB/App Functions/64 MCP 工具 | 空间自动化引擎 + AI Agent 积木 |
| 手柄/HDMI/外设（极强：时间线+评论呐喊） | PSVR2 Sense 26 才支持、Home 键 27 才覆盖、无 HDMI 输入 | DualSense HID/FF、MS2130 UVC、USB-MIDI、6DoF 手柄 | 外设路由层 + HDMI/UVC 主机巨幕 |
| PC/云串流与 2D→3D（极强：生态最密） | 官方 Steam Link 仅 2D beta；AWDL/HDR 坑 | Moonlight-XR/Apollo/GameNative/DP-PCVR + 端侧 NPU | 统一游戏舱 + 2D→3D 开关 |
| 多用户/交接/家庭共享（强：愿望长帖） | 本人+单访客；交接流程繁琐 | Android 多用户潜力（待验证）+ 应用层交接 | 家庭交接模式 + 访客影院 |
| 舒适/护眼小功能（中：Night Shift 等） | 无 Night Shift、手部遮挡不可关 | Android 显示色温/系统设置 + 自研渲染控制 | 护眼/显示增强套件（参赛快赢） |

---

## 三、可落地的点子（按价值排序，含做法与所需能力）

> 排序综合「AVP 社区验证过的需求强度 × PICO 原生优势代差 × 与现有矩阵的协同 × 比赛/变现窗口」。 effort：S（1–3 天/单人）、M（1–3 周/小团队）、L（1–3 月/多模块）。

### 点子 1：SpaceDeck —— PICO 一键侧载与 APK 兼容工作台（价值最高，直接承接 Klepton/Signulous 需求）
- **对标证据**：[Klepton](https://github.com/shinyquagsire23/Klepton)（AVP 用户逆向跑 Android VR APK）、[Fortnite/Signulous 帖](https://www.reddit.com/r/VisionPro/comments/1nkwcol/)、Apple [反修改声明](https://support.apple.com/guide/apple-vision-pro/dev58c4a41bf/visionos)。
- **做法**：在 `pico-space-pro-kit` 新增 `spacepro sideload` 命令组与一个头显端/桌面端小工具：① 拖拽 APK/目录即 `adb install`（自动处理 16KB 页对齐提示、`arm64-v8a`、权限清单）；② 维护公开的「Quest/Android VR APK → PICO Space Pro 兼容性清单」（输入方式：手柄/手追/眼动；渲染：GLES/Vulkan；已知崩溃与 workaround），数据结构可直接借鉴 Klepton 的可运行列表但全部在原生 Android 上复测；③ 多渠道安装（本地 APK、PICO Store、Vibe Lab、开源仓库）与签名/更新管理；④ 对开发者提供 `pico-cli`/ADB 无线调试一键配对（复用仓库已有的无线桥接 playbook）。
- **所需能力**：Go CLI（现有 `internal/cli` runner 与 adb/pico-cli 抽象）、ADB 协议、Android 打包知识、社区运营（兼容清单 PR）。
- **变现/比赛**：工具本身开源（中国区大赛开源加分）；兼容清单可成为「PICO 版 Klepton 时刻」的传播点；不做任何绕过签名/盗版分发，只服务开发者与合法自有 APK。**effort：M**；**target_project：pico-space-pro-kit CLI（新增 `sideload`/`compat` 组）**。

### 点子 2：Peel-XR —— 逐 App 窗口的多主机空间桌面串流（打 AVP 第一痛点）
- **对标证据**：[Peel 原型帖](https://www.reddit.com/r/VisionPro/comments/1ph1rh7/)、[MVD 同 ID 限制](https://news.ycombinator.com/item?id=39425085)、[visionOS 27 widget 312 分](https://www.reddit.com/r/VisionPro/comments/1u0kafd/)、仓库[三屏实测报告](../../MAC_THREE_DISPLAY_FIELD_REPORT.md)。
- **做法**：Mac/Windows 端守护进程按**窗口**捕获（macOS ScreenCaptureKit 按窗口、Windows WGC），每窗口一路低延迟 H.265/AV1（USB 有线优先、Wi-Fi 7 备选），头显端用 Spatial Compose `Planar` 窗逐窗承载，支持眼动瞄准 + 捏合/手柄射线 + 蓝牙键鼠注入、窗口布局与锚点记忆、窗口在头显锁定后保持活跃；先做「Mac 三 App 窗 + 一块整屏」MVP，再做多主机与 iOS/Android 客户端。与 PICO 互联三虚拟屏互补（整屏用官方，逐 App 用本工具）。
- **所需能力**：桌面捕获/编码、WebRTC 或自研 UDP 低延迟管线、Spatial Compose 窗口与输入、多流同步与码率自适应；仓库 `internal/cast`（FLV/采集诊断）与网络文档可复用。
- **变现/比赛**：免费开源核心 + 付费「多主机/布局云同步/企业部署」；中国区大赛「多窗口为基本要求」天然契合；全球赛区可讲「Peel for every XR headset」。**effort：L**；**target_project：pico-space-pro-kit + 新 `peel-xr` 仓库（与 NetSight 的桥接复用）**。

### 点子 3：「AVP 愿望清单」快赢套件 —— 一组 S 级系统体验小应用，15 天内冲中国区比赛
- **对标证据**：[visionOS 27 愿望帖](https://www.reddit.com/r/VisionPro/comments/1txzv0u/)、[Night Shift](https://www.reddit.com/r/VisionPro/comments/1r5ump0/)、[多音频源评论](https://www.reddit.com/r/VisionPro/comments/1txzv0u/)、[窗口钉住跟随](https://www.reddit.com/r/VisionPro/comments/1arlhdz/)、[交接复杂](https://www.reddit.com/r/VisionPro/comments/1n4unu4/)。
- **做法**：打包为一个「Space Comfort / Space Flow」应用或一组小工具：① 全局色温/蓝光过滤与定时 Night Shift（Android `Settings.System`/显示能力，需真机验证权限）；② 多音频源混音与每窗口音量/方位；③ 窗口布局预设 + 「钉住跟随/临时最小化」；④ 通知 glance 展开与语音播报；⑤ 一键「交接模式」（锁定私人内容、切换访客影院）；⑥ 佩戴检测联动的 Mac 防锁屏（落地 [`../../IDEAS.md`](../../IDEAS.md) Idea #1 的 `spacepro-stay-awake.sh`）。每个功能都在 AVP 社区有明确帖子与分数，Demo 脚本可直接用「AVP 用户等了三年的功能，PICO 第一天就有」叙事。
- **所需能力**：Spatial Compose、Android 系统设置/音频 API、ADB 自动化、现有 `spacepro system preflight`。
- **比赛节奏**：中国区提交截止 2026-12-19，先用现有矩阵 + 本套件中 2–3 个最稳功能（色温、音频混音、stay-awake、交接）提 Vibe Lab 并带参赛前缀；30 分钟 soak-test 用 `spacepro xr soak-test`。**effort：S–M**；**target_project：pico-space-pro-kit（scripts/CLI）+ 新 `space-comfort` 应用**。

### 点子 4：Camera-First 空间视觉工具集（HoloVoice 升级为「看得见的翻译」）
- **对标证据**：Apple [主相机企业围墙](https://developer.apple.com/documentation/visionos/accessing-the-main-camera)、[Macworld 翻译/Visual Lookup 缺失](https://www.macworld.com/article/1991763/apple-vision-pro-missing-features-maps-translation-lookup.html)、[Muse EEG 等相机/传感创新](https://www.reddit.com/r/VisionPro/comments/1r5b42h/)。
- **做法**：在 HoloVoice 离线双语字幕（`internal/captions`，sherpa-onnx + CAM++ + HY-MT1.5）基础上增加**相机视觉通道**：相机帧 → 端侧 OCR/检测 → 翻译文本以 3D 锚定标签贴在标牌/菜单/屏幕位置（复用 Spatial Anchor 与 Cloud Crystal 标签规范）；延伸「设备检修 HUD」（NetSight 扫描到的设备 + 相机识别 + 步骤指引）与「空间物件讲解」。全部端侧、离线、隐私优先，契合全球赛区「Build with AI」与 PICO 的离线 AI 文档（[`../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md`](../../OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md)）。
- **所需能力**：Camera2/OpenXR 相机帧获取（先做真机权限验证）、端侧 OCR/翻译模型、Spatial Anchor、HoloVoice 现有 3D 字幕管线。
- **变现/比赛**：HoloVoice 已有 v0.2.0 与 CLI 管理，增量功能可直接打全球 AI 赛道（截止 2027-02-01）；面向出境/留学/维修/B2B 授权。**effort：M**；**target_project：HoloVoice XR + NetSight MR**。

### 点子 5：GameCockpit —— 统一游戏舱入口与状态机（把 AVP 最密的自建生态收成一个产品）
- **对标证据**：[高端游戏指南](https://www.reddit.com/r/VisionPro/comments/1n0hw6d/)、[Steam Link](https://www.reddit.com/r/VisionPro/comments/1sexctx/)、[Moonlight](https://www.reddit.com/r/VisionPro/comments/1igu1y5/)、[ALVR](https://www.reddit.com/r/VisionPro/comments/1ox07bu/)、[KRVR](https://www.reddit.com/r/VisionPro/comments/1t3vrlw/)、[Portal/GFN](https://www.reddit.com/r/VisionPro/comments/1v8tvps/)、[HDMI 输入呐喊](https://www.reddit.com/r/VisionPro/comments/1n0hw6d/)。
- **做法**：一个空间「游戏舱」App/CLI 编排层：自动发现并一键启动 Artemis/Moonlight/Moonlight-XR/ALVR/WiVRn/Chiaki/GameNative/云游戏 WebSpatial；接入 UVC 采集（PS5/Switch）与 DP-PCVR；启动前自动跑 `gaming controller-check`（DualSense/Xbox/8BitDo 枚举、HID/FF）与 `uvc-check`（MS2130 速率），自动处理手柄插入劫持 `STREAM_MUSIC` 的音频路由、麦克风 Sink 保活（集成 PicoStreamingMicrophoneKeeper 思路）、路由器信道/码率建议；提供统一的「2D→3D 端侧立体」开关（复用 moonlight-android-xr 的 ZipDepth/MiDaS 思路与 SM8850P NPU）、曲面巨幕、HDR 校准（PICO-Desktop-HDR-Fix 思路）与战绩/时长面板。Neon Coaster 作为舱内第一方招牌 MR 过山车体验。
- **所需能力**：现有 `internal/gaming` 安装/审计逻辑、Android 音频路由、USB/UVC、串流客户端集成、端侧深度模型；仓库[游戏蓝图](../../TOP_COMMUNITY_IDEAS_AND_BLUEPRINTS.md)已有完整架构。
- **变现/比赛**：免费聚合 + 高级画质/3D 模型包买断；中国区可作为「多窗口 + 手柄 + 30 分钟稳定」的旗舰演示；与 Neon Coaster 组成「入口 + 第一方内容」。**effort：L**；**target_project：pico-space-pro-kit `gaming` 组 + Neon Coaster XR**。

### 点子 6：SpaceAutomator —— 眼动/语音/佩戴驱动的空间自动化引擎（MCP 原生）
- **对标证据**：Apple 官方[快捷指令不可用动作清单](https://support.apple.com/guide/apple-vision-pro/tan86d877255/visionos)、[choclift+Shortcuts 311 分](https://www.reddit.com/r/VisionPro/comments/1urzgr5/)、[戴头显解锁设备愿望](https://www.reddit.com/r/VisionPro/comments/1txzv0u/)。
- **做法**：规则引擎（触发器：眼动停留/注视、语音命令、proximity 佩戴、时间、Wi-Fi/LAN 设备在线、NetSight 扫描事件、GazeDrop 上下文胶囊到达；动作：启动 App/URL、ADB shell、App Functions、Intent、MCP 工具调用、OpenLark 发消息/建会、Mac 端 `caffeinate`/窗口脚本），提供空间内可视化规则编排（大热区、语音优先，遵循仓库 Cloud Crystal 规范）与 `spacepro automator` CLI + MCP 工具。把 AVP 上「截屏/剪贴板/通话/Open App 自动化」四个被砍动作做成一等积木。
- **所需能力**：现有 MCP server、App Function 安全分级（`spacepro xr app-function`）、ADB、NetSight 事件、OpenLark 本地 API（只读/写入需用户授权流程）。
- **变现/比赛**：开源引擎 + 模板市场（「会议模式」「游戏模式」「观影模式」「来客交接」）；AI Agent 叙事适合全球赛区。**effort：M**；**target_project：pico-space-pro-kit MCP/CLI + NetSight + OpenLark/Persona 客户端**。

### 点子 7：SpaceCinema —— 全格式空间媒体中心（承接 CineUltra/Comic Vision/Suite Browser 的付费验证）
- **对标证据**：[CineUltra ISO/MV-HEVC/云盘](https://www.reddit.com/r/VisionPro/comments/1vncbh6/)、[Comic Vision OPDS](https://www.reddit.com/r/VisionPro/comments/1uv9r15/)、[Suite Browser 买断待批](https://www.reddit.com/r/VisionPro/comments/1uo8kvo/)、[Open theater 愿望](https://www.reddit.com/r/VisionPro/comments/1l83sdu/)。
- **做法**：统一媒体库（本地/exFAT NVMe/SMB/NAS/云盘/OPDS），支持 3D Blu-ray ISO、MV-HEVC、VR180/360、空间视频（SpatialMP4）、高斯泼溅场景；提供可切换的「影院环境」（开放给任意视频源，正面回应「Open up the theater」）、多音频源混音、字幕（复用 HoloVoice 字幕管线）、续播/收藏/家长控制；买断制 + 开源解码器。
- **所需能力**：Android 媒体解码（SM8850P 硬解 AV1/HEVC）、ISO/文件解析、SMB/OPDS 客户端、Spatial 渲染。
- **变现/比赛**：一次性买断（AVP 用户已表现出该付费习惯）+ 开源核心；可与 GazeDrop 联动「把 NAS 影片眼神投递给头显」。**effort：M**；**target_project：新 `space-cinema`（可纳入 kit 生态）+ GazeDrop**。

### 点子 8：Family Handover —— 家庭交接与访客模式（多用户缺口的应用层先行）
- **对标证据**：[visionOS 27 多用户长论证](https://www.reddit.com/r/VisionPro/comments/1txzv0u/)、[两账户限制](https://news.ycombinator.com/item?id=39037162)、[交接流程吐槽](https://www.reddit.com/r/VisionPro/comments/1n4unu4/)、[Local SharePlay 实测](https://www.reddit.com/r/VisionPro/comments/1lbndqc/)。
- **做法**：一键「交给家人」流程：长按/语音触发 → 锁定私人 App 与 GazeDrop/OpenLark/Persona 会话 → 进入访客空间（精选影院/Neon Coaster/小游戏/共享照片）→ 归还时眼动/手柄确认恢复个人布局与上下文；配合可选的轻量 profile（若 PICO OS 6 支持系统多用户则对接，否则应用层隔离）与共享空间协作。
- **所需能力**：Android 用户/锁屏机制调研（待验证）、应用会话隔离、Spatial 布局持久化、GazeDrop 同意门控。
- **变现/比赛**：家庭场景是中国区大赛「最佳创意」与传播点；可作为 Space Comfort 套件的一部分。**effort：S–M**；**target_project：pico-space-pro-kit + Persona/Buffin 客户端**。

### 点子 9：「AVP→PICO 迁移」内容与兼容数据营销（非产品，但直接服务上架与赚钱）
- **做法**：把本报告的证据链做成公开的《AVP 愿望清单 → PICO Space Pro 能力对照》系列（中英文），在 r/VisionPro、HN、X、B 站、V2EX 以「我们把 AVP 用户最想要的 8 件事在 PICO 上做成了开源工具」为叙事发布；维护 Klepton 式 APK 兼容清单与「AVP 上要签名/逆向才能跑的东西，PICO 原生跑」实测视频；为每个参赛项目准备 45 秒 Demo（仓库已有录屏模板）。
- **所需能力**：文档、录屏（`spacepro xr capture-video`）、社区运营；注意公开仓库不出现任何个人/雇主信息，社区发帖使用项目身份。
- **价值**：直接为 PICO Store/Vibe Lab 导流、为比赛拉票、为开源项目攒 star 与协作。**effort：S（持续）**；**target_project：全部项目 + 本仓库 docs**。

---

## 四、对现有项目的启示

### 4.1 `pico-space-pro-kit` CLI / MCP
- 命令组已覆盖 `xr`、`cast`、`gaming`、`netdeck`、`captions`、`gazedrop`、`mcp`（见 [README 命令表](../../../README.md)）。本次调研建议新增三个增量组：
  1. `spacepro sideload {install,compat-list,sign-check,pair-wireless}`：承接域 A，把 [`DISTRIBUTION_AND_STORE.md`](../../DISTRIBUTION_AND_STORE.md) 的侧载知识变成可执行命令与兼容数据库；
  2. `spacepro automator {rules,run,export-mcp}`：承接域 E，把 AVP 被砍的快捷指令动作做成 MCP 工具；
  3. `spacepro workspace {mac-app-windows,layout-save,layout-apply,multi-host}`：承接域 C，与[三屏现场报告](../../MAC_THREE_DISPLAY_FIELD_REPORT.md)的遥测/诊断结合，先做布局记忆与多屏状态读取，再演进到逐 App 窗口。
- `spacepro schema --json` 与 `skill export` 应把这些新能力同步给 Agent；MCP 写工具的安全分级沿用现有 tier 机制（安装/写操作需显式 `--allow-write`）。
- 比赛工程上，`spacepro xr soak-test` 已对应中国区「30 分钟无崩溃」硬门槛；建议为每个参赛项目补一条「AVP 对照」验收脚本（如音频多源、手柄 Home 行为、三屏呈现帧率）。

### 4.2 GazeDrop XR
- AVP 社区的「多设备接力/交接/文件传输」痛点（域 C/H）与 GazeDrop 的眼神锁定 LAN AirDrop、`.agctx.json` 上下文胶囊、`gazedrop mcp` 完全同构。建议：① 增加「媒体接力」动作——在 SpaceCinema/浏览器中注视影片/文件 1 秒即投递给同网另一台设备或头显内播放器；② 把「家庭交接」作为 GazeDrop 的 consent 流程延伸（交接时冻结/转移上下文胶囊）；③ 对外叙事直接引用 Klepton/HN 讨论所代表的「开放互联」情绪，强调 X25519 与同意门控是 AVP 封闭生态给不了的。

### 4.3 HoloVoice XR
- 域 B 的相机围墙 + Macworld 点名的翻译缺失，是 HoloVoice 从「字幕」扩到「视觉翻译」的战略窗口：复用 `internal/captions` 的离线模型与 3D 锚定字幕，新增相机 OCR/翻译通道（点子 4）。全球 Devpost「Build with AI」赛道与 HoloVoice 的 100% 离线 ARM64 叙事高度匹配；中国区可作为「AI + 空间」标杆。注意相机帧权限与性能（SM8850P NPU 与字幕模型争用）需做分级算力调度（文档已有 4-Tier Compute 设计）。

### 4.4 NetSight MR
- 域 E 自动化与域 C 多主机是 NetSight 的自然延伸：`netdeck-bridge :9477` 已做多协议 LAN 控制与直播流甲板，可新增「空间自动化事件总线」（设备在线/状态变化 → 触发 kit automator 规则）与「Mac/Windows 主机窗口发现」（为 Peel-XR 提供窗口列表）。r/homeassistant、r/selfhosted 社区与 AVP 愿望人群高度重叠，是发布与反馈渠道。

### 4.5 Neon Coaster XR
- AVP 游戏社区信号证明：快节奏 MR/VR 体验 + 手柄震动 + 座舱/轨道 + 多人/couch co-op 有持续热度（[Combo rig 愿望](https://www.reddit.com/r/VisionPro/comments/1sn1ys7/)、[Couch Co-Op](https://www.reddit.com/r/VisionPro/comments/1vmhc8o/)、[Retrocade](https://www.reddit.com/r/VisionPro/comments/1qcsv2q/)）。建议：① 把 Neon Coaster 接入 GameCockpit 统一入口与 `gaming controller-check`，确保 DualSense/8BitDo/原生手柄键位与 HyperSense 震动映射；② 增加「MR 真实座舱」模式（透视中保留真实书桌/身体参考，降低眩晕）与一键回透视；③ 准备 45 秒实录 Demo 冲中国区决赛路演（12-26 北京）。

### 4.6 Persona / Buffin / OpenLark 客户端
- AVP 迁移文档已总结 Slack/Notion/Office 等「扁平移植」的三大灾难（微热区、深色重块、快捷键依赖）。对三个客户端的增量启示：① OpenLark 空间客户端应把「会议 + 多 Mac 屏 + 语音优先」做成组合场景——会议窗、字幕（HoloVoice）、Mac 文档屏并排，消息回复走语音 + 情境芯片；② Persona 应对标 AVP 的 Persona/SharePlay 与多用户缺口，做眼动驱动的空间化身与「家庭交接」身份切换；③ Buffin 作为助手/陪伴客户端可承接 SpaceAutomator 的自然语言规则编排（「我戴上头显就开始会议模式」）。所有客户端遵守零 hover-spam、≥60dp 热区、不自动弹键盘的既有规范。

### 4.7 空间小游戏矩阵
- AVP「App 愿望清单」里的篮球、空气曲棍球、乒乓、沉浸式散步（[原帖](https://www.reddit.com/r/VisionPro/comments/1vols4z/)）与 Retrocade/模拟器热潮提示：PICO 的 6DoF 手柄 + 裸手 26 关节 + 眼动 + `<10ms` VST 让「MR 桌面球类」「空间街机合集」比 AVP 更成立（AVP 无原生 6DoF 手柄直到 visionOS 26 才支持 PSVR2 Sense）。建议以「AVP 用户求而不得的空间小游戏」为选题做 1–2 个 S/M 级精品（如 MR 空气曲棍球/篮球），满足大赛多窗口与 30 分钟稳定性要求，并可接入 Neon Coaster 同一套手柄/震动/透视座舱技术。

---

## 五、待验证

1. **MacRumors 论坛与 X 一手内容缺失**：本环境对 `forums.macrumors.com`（403）、`www.macrumors.com` 搜索/API（403/404）、`x.com`（需登录）无法直接取证；建议后续按用户全局规则用 Ego Lite（`ego-browser`/`ego-qa`，服务名如 `qa-avp-wishlist`）无头补采 MacRumors Vision Pro 版块高赞帖与 X 上 `#VisionPro` wishlist 关键词，再增补本报告来源表。
2. **Reddit 归档偏差**：PullPush 为第三方归档，评论分数/删除状态为快照，部分 2026 年新帖可能索引不全；Reddit 主站在本机被 403，未能用官方 JSON 交叉核对。关键事实（如 Fortnite 经 Signulous 侧载）目前为**单一用户自述 + 同帖评论佐证**，需在更多帖子或真机/服务文档核实 Signulous 当前对 visionOS 的支持、签名有效期与风险。
3. **Apple 开发者计划价格与自签有效期**：$99/年、免费账号 7 天签名等为 Apple 通行规则，本次未在 visionOS 专属官方页面重新取证；引用时应回链 Apple Developer Program 官方页。
4. **Klepton 能力清单为项目 README 自述**（2026-11-13 仍活跃），其兼容性、性能与法律状态（翻译/互操作）未独立复测；本报告只把它作为「需求存在」的信号，不建议在 PICO 产品中引用其代码。
5. **PICO 相机原始帧 API 口径**：第三方应用获取 VST/主相机原始帧（而非系统透视合成）的具体 SDK（Camera2 vs PICO Spatial/OpenXR 扩展）、权限与商店审核要求，需查 [PICO 开发者文档](https://developer-cn.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/) 正文（该页为 JS 渲染，本次仅取到导航骨架）或用真机样例验证；`system_control.set_camera_setting` 仅证明系统 App Function 存在，不等同于原始相机流开放。
6. **PICO OS 6 多用户/访客模式**：系统是否支持多 profile、眼动/手型数据隔离、账号切换与商店支付切换，未找到公开官方来源；点子 8 的应用层隔离方案需先做平台能力探测（`adb shell pm list users` 等）。
7. **三屏与串流性能承诺**：仓库[三屏现场报告](../../MAC_THREE_DISPLAY_FIELD_REPORT.md)明确「头显逐屏实际呈现帧率」「1–2 秒停顿定位」「第三路编码样本」仍待测量；点子 2 的逐 App 多窗口性能需以带画面标记的端到端实测验收，不能直接引用 Mac 端编码统计。
8. **市场规模数据未系统检索**：AVP 销量、退货率、Vision Pro 2/M5 销量与 PICO Space Pro 预售数据本次未做专项检索（WebSearch 共享额度耗尽）；社区热度是需求信号而非市场规模证据，商业决策前应补 IDC/Counterpoint/官方财报与电商数据。
9. **比赛规则时效**：奖金池、截止时间与赛道要求以 [PICO Space Program 官网](https://spaceprogram-cn.picoxr.com/) 与 [Devpost 页面](https://pico-space-program.devpost.com/) 最新 Official Rules 为准；中国区 2026-12-19 截止临近，提交前需复核 Vibe Lab 前缀、素材尺寸与合规（中国大陆版/海外版内容标准）要求。

---

## 六、来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| Apple Support — Unauthorized modification of visionOS | https://support.apple.com/guide/apple-vision-pro/dev58c4a41bf/visionos | 现行 visionOS 指南（访问 2026-12-04） | 越狱/未授权修改违反 SLA，可拒服务、致数据丢失/服务失效/更新后永久不可用 |
| Apple Developer — Accessing the main camera | https://developer.apple.com/documentation/visionos/accessing-the-main-camera | 现行文档（访问 2026-12-04） | 主相机访问属 enterprise APIs，需 license file 与 entitlement `com.apple.developer.arkit.main-camera-access.allow` |
| Apple Developer — Enterprise APIs for visionOS (WWDC24) | https://developer.apple.com/documentation/visionos/building-spatial-experiences-for-business-apps-with-enterprise-apis | 2024（WWDC24） | 企业级传感器/平台能力需申请 entitlement |
| Apple Support — 在 Apple Vision Pro 上使用「快捷指令」 | https://support.apple.com/guide/apple-vision-pro/tan86d877255/visionos | visionOS 27 版指南（访问 2026-12-04） | 截屏/获取剪贴板/开始通话动作不可用；Open App、Recognize Sound 等自动化不可用 |
| Apple Support — Device management restrictions for Apple Vision Pro | https://support.apple.com/en-hk/guide/deployment/depd236e7254/web | 现行部署文档 | MDM 可限制 AVP 功能，企业/联邦账号场景摩擦来源之一 |
| Macworld — 3 missing Vision Pro features that will play a key role in the future（Dan Moren） | https://www.macworld.com/article/1991763/apple-vision-pro-missing-features-maps-translation-lookup.html | 2023-07-13 | 首发缺 Maps AR 步行导航、翻译、Visual Lookup |
| Stratechery — The Apple Vision Pro's missing apps（Ben Thompson） | https://stratechery.com/2024/the-apple-vision-pros-missing-apps/ | 2024-01-22（HN 讨论 01-29） | Netflix/YouTube/Spotify 等缺席、开发者 opt-out、平台生态冷启动 |
| HN — The Apple Vision Pro's missing apps（讨论） | https://news.ycombinator.com/item?id=39176899 | 2024-01-29 | 192 分/458 评论；多虚拟屏、Quest 侧载 Android、开发者经济等讨论 |
| HN — Run Android ARM64 VR APKs on Apple Vision Pro（Klepton） | https://news.ycombinator.com/item?id=49238818 | 2026-08-10 | 192 分/63 评论；AVP 用户逆向运行 Quest/Android VR APK |
| GitHub — shinyquagsire23/Klepton | https://github.com/shinyquagsire23/Klepton | 创建 2026-08-09；访问时 279⭐/MIT；最近推送 2026-11-13 | JIT-less Android→visionOS/macOS 兼容层；Beat Saber/BONELAB/RE4 VR 等可运行 |
| HN — Mac Virtual Display on Vision Pro Requires Same Apple ID | https://news.ycombinator.com/item?id=39425085 | 2024-02-19 | 42 分/77 评论；同 Apple ID、联邦 ID/MDM/Sidecar 失败 |
| HN — Testing the Vision Pro with New Ultrawide Display Option in visionOS 2.2 | https://news.ycombinator.com/item?id=42112103 | 2024-11-12 | visionOS 2.2 超宽 MVD 选项 |
| HN — Apple Vision Pro has a two user-account limit | https://news.ycombinator.com/item?id=39037162 | 2024-01-18 | 仅本人 + 访客两个账户 |
| HN — Apple, Sony Discuss Teaming Up on Gaming Controllers for Vision Pro | https://news.ycombinator.com/item?id=42367248 | 2024-12-09 | Apple 与 Sony 洽谈 PS 手柄合作 |
| Android Authority — I wish I waited for Galaxy XR instead of going broke on Vision Pro（Brady Snyder） | https://www.androidauthority.com/i-wish-i-waited-samsung-galaxy-xr-3617651/ | 2025-12-03 | 首发 $3,500 用户后悔；Android XR 兼容 350 万 Play 应用、无 opt-out；投票数据 |
| Signulous 官网 | https://signulous.com/ | 版权 2026（访问 2026-12-04） | iOS/tvOS 侧载签名服务、云签名、证书/entitlement；首页未提 Vision Pro |
| Reddit — Wishlist for visionOS 27 | https://www.reddit.com/r/VisionPro/comments/1txzv0u/ | 2026-06-05 | 86 分/47 评论；解锁周边 Apple 设备、屏幕增强、多用户 profile；评论补多音频源/窗口管理 |
| Reddit — Full list of VisionOS 27 enhancements | https://www.reddit.com/r/VisionPro/comments/1u0gc0z/ | 2026-06-08 | 112 分/84 评论；Siri 视觉、曲面窗、MVD widget、3x WiFi、3D 模型预览等 |
| Reddit — visionOS 27 MVD 一键连接 widget | https://www.reddit.com/r/VisionPro/comments/1u0kafd/ | 2026-06-08 | 312 分/40 评论；Mac 合盖也可一键连 MVD |
| Reddit — choclift 2.2 adds Apple Shortcuts | https://www.reddit.com/r/VisionPro/comments/1urzgr5/ | 2026-07-09 | 311 分/31 评论；空间 Mac 工具集成 Shortcuts/书签/Emoji Bar |
| Reddit — UPDATE: talk me out of buying AVP | https://www.reddit.com/r/VisionPro/comments/1ryv5ck/ | 2026-03-20 | 254 分/142 评论；二手 M2 用户长期体验与 MVD 评价 |
| Reddit — PSVR2 controllers on visionOS 26 | https://www.reddit.com/r/VisionPro/comments/1l7yfxi/ | 2025-06-10 | 236 分/94 评论；`accessory tracking` 类别、Sense 手柄被识别 |
| Reddit — Steam Link is now on Apple Vision Pro (2D Beta) | https://www.reddit.com/r/VisionPro/comments/1sexctx/ | 2026-04-07 | 229 分/54 评论；官方 visionOS Steam Link，4K/曲面/仅 2D；含 Steam 论坛公告链接 |
| Steam 社区 — Steam Link visionOS beta 讨论 | https://steamcommunity.com/app/353380/discussions/7/806847328212494915/ | 2026-04 | Steam Link beta 官方讨论串 |
| Reddit — GalaxyXR first impressions from a Vision Pro early adopter | https://www.reddit.com/r/VisionPro/comments/1of2pb0/ | 2025-10-24 | 206 分/122 评论；30 分钟 Galaxy XR 实测与 Android XR 对比 |
| Reddit — After researching vision pro vs android xr | https://www.reddit.com/r/VisionPro/comments/1ou8tpr/ | 2025-11-11 | 42 评论；程序员视角的开放生态对比与争论 |
| Reddit — ALVR has been fixed to support smooth WiFi | https://www.reddit.com/r/VisionPro/comments/1ox07bu/ | 2025-11-14 | 157 分/104 评论；visionOS 26 entitlement 消除 AWDL 延迟；TestFlight |
| Reddit — A Guide to High End Gaming on Apple Vision Pro | https://www.reddit.com/r/VisionPro/comments/1n0hw6d/ | 2025-08-26 | 152 分/54 评论；GFN/Xbox/PC 串流/采集卡方案；评论要求 HDMI 输入 |
| Reddit — Fortnite running directly on the Vision Pro | https://www.reddit.com/r/VisionPro/comments/1nkwcol/ | 2025-09-19 | 94 分/22 评论；Signulous 侧载 + 8BitDo；开发者模式自签说明 |
| Reddit — KRVR PC VR streaming on App Store | https://www.reddit.com/r/VisionPro/comments/1t3vrlw/ | 2026-05-04 | 89 分/66 评论；CloudXR 注视点、PSVR2 震动、90Hz 手追、需 visionOS 26.4+ |
| Reddit — KRVR v1.3.6.1 full SteamVR/OpenVR | https://www.reddit.com/r/VisionPro/comments/1tpiw7n/ | 2026-05-27 | 91 分/55 评论 |
| Reddit — Moonlight XrOS 1 Year: Curved Screen | https://www.reddit.com/r/VisionPro/comments/1igu1y5/ | 2025-02-03 | 109 分/86 评论；曲面模式键鼠缺失、HDR bug；TestFlight |
| Reddit — GeForce NOW natively in Portal v2.12 | https://www.reddit.com/r/VisionPro/comments/1v8tvps/ | 2026-07-28 | 100 分/43 评论；5K120 AV1、端侧 3D 转换、键鼠/震动 |
| Reddit — AVP M5 purchase from Quest 3/PSVR2 user | https://www.reddit.com/r/VisionPro/comments/1offnk5/ | 2025-10-25 | 97 分/57 评论；Mac 镜像优势、虚拟键盘三层切换吐槽 |
| Reddit — visionOS 27 Home Button Overrides for controllers | https://www.reddit.com/r/VisionPro/comments/1u2bg3r/ | 2026-06-10 | 76 分/7 评论；手柄 Home 键可覆盖系统行为 |
| Reddit — Open up the theater please | https://www.reddit.com/r/VisionPro/comments/1l83sdu/ | 2025-06-10 | 67 分/20 评论；任意视频使用 Apple 影院环境为头号愿望 |
| Reddit — Peel: streaming individual Mac app windows | https://www.reddit.com/r/VisionPro/comments/1ph1rh7/ | 2025-12-08 | 66 分/31 评论；逐 App 窗口、多主机、LAN、窗口保持活跃；Demo https://youtu.be/gJPj8gmx5-g |
| Reddit — Netflix in 4K HDR via Suite Browser | https://www.reddit.com/r/VisionPro/comments/1uo8kvo/ | 2026-05-28 | 127 分/65 评论；第三方聚合、买断待 Apple 审批、Plex 接入 |
| Reddit — CineUltra v1.5.0: 3D Blu-ray ISO / MV-HEVC / cloud | https://www.reddit.com/r/VisionPro/comments/1vncbh6/ | 2026-08-13 | 69 分/40 评论；本地高级格式与云盘需求 |
| Reddit — Comic Vision: OPDS and custom lists | https://www.reddit.com/r/VisionPro/comments/1uv9r15/ | 2026-07-13 | 20 分/3 评论；漫画/OPDS 第三方书源 |
| Reddit — Apple should add Night Shift | https://www.reddit.com/r/VisionPro/comments/1r5ump0/ | 2026-02-16 | 33 分/11 评论；蓝光调节与长时间用眼疲劳 |
| Reddit — Missing feature: hand over headset to friend | https://www.reddit.com/r/VisionPro/comments/1n4unu4/ | 2025-08-31 | 26 分/38 评论；播放中交接流程复杂 |
| Reddit — Apps wishlist（篮球/空气曲棍球/沉浸式散步） | https://www.reddit.com/r/VisionPro/comments/1vols4z/ | 2026-08-14 | 11 分/4 评论；空间小游戏需求 |
| Reddit — Your Feature Wishlist（窗口钉住跟随） | https://www.reddit.com/r/VisionPro/comments/1arlhdz/ | 2024-02-15 | 14 评论；窗口管理早期愿望 |
| Reddit — Asobi: PlayStation games with spatial depth update | https://www.reddit.com/r/VisionPro/comments/1svftdz/ | 2026-04-25 | 112 分/38 评论；PS Remote Play + 空间深度 |
| PICO 开发者平台（首页） | https://developer.picoxr.com/ | 现行（访问 2026-12-04） | 开发者认证、SDK、文档、分发入口 |
| PICO 开发者 — PICO Space Pro & PICO OS 6 常见问题 | https://developer-cn.picoxr.com/document/discover/faqs-for-project-swan-and-pico-os-6/ | 现行（HTTP 200，JS 渲染） | Project Swan / PICO OS 6 官方 FAQ 入口 |
| PICO Space Pro 产品页 | https://www.picoxr.com/cn/products/pico-space-pro/ | 2026 发布（访问 2026-12-04） | 硬件规格、扩展坞、DP 4K90 等官方说明 |
| PICO 互联（PICO Connect） | https://www.picoxr.com/cn/software/pico-connect | 现行 | Mac/PC 桌面串流、最多三个模拟屏、码率/分辨率说明 |
| PICO Space Program 中国区官网 | https://spaceprogram-cn.picoxr.com/ | 2026 赛季 | 中国区大赛规则、提交与决赛安排 |
| PICO Space Program Global（Devpost） | https://pico-space-program.devpost.com/ | 2026–2027 赛季 | 全球「Build with AI」赛区，截止 2027-02-01，$50,000 奖池 |
| 本仓库 — 打包、侧载与商店上架指南 | ../../DISTRIBUTION_AND_STORE.md | 依据截至 2026-12-03 | ADB/pico-cli/PDC 侧载、开发者认证、PXRC 审核、Entitlement |
| 本仓库 — Mac 三屏桌面现场记录 | ../../MAC_THREE_DISPLAY_FIELD_REPORT.md | 2026-12-04 实测 | 三块 4K90 虚拟屏、USB 10G、HDMI/USB-C 档位与待测量项 |
| 本仓库 — PlayStation 与超越 Vision Pro | ../../PLAYSTATION_AND_BEYOND_VISION.md | 2026-12 | DualSense/UVC/DP-PCVR/串流生态实测 |
| 本仓库 — 竞赛与激励生态 | ../../CONTESTS_AND_AWARDS.md | 2026-12 整理 | 双赛区赛程、奖金、评分与参赛清单 |

> 注：Reddit 帖子正文与评论通过 PullPush 归档 API（`https://api.pullpush.io/reddit/...`）检索获取；HN 讨论通过 `https://hn.algolia.com/api/v1/` 与 `https://hn.algolia.com/api/v1/items/<id>` 获取。所有外部链接均为本次调研实际检索或抓取到的 URL；若个别社区帖在 Reddit 主站的当前状态变化，以平台实时页面为准。

---

## 七、事实核查复核记录（2026-12-04，独立抽查）

> 本节由事实核查环节在原报告完成后独立执行，只记录复核结果与已做更正，不改变第一至六节的原有结构与结论。复核手段：HN 官方 Firebase/Algolia API、GitHub API 与 README 原文、Apple 官方文档 JSON 与支持页直取、PICO/Devpost 页面及官方规则 PDF、YouTube oEmbed、HTTP 状态抽查、仓库内相对链接解析。

**关键数据逐项核对一致（未发现编造）**：

- **Klepton**（[GitHub](https://github.com/shinyquagsire23/Klepton)）：GitHub API 返回创建于 2026-08-09、MIT、279 stars / 35 forks、最近推送 2026-11-13，与正文完全一致；README 原文确认 `klepton-ld` 将 Android `.so` 译为 Apple `.dylib`、GLES 经 ANGLE(Metal)、Vulkan 经 MoltenVK，可运行清单含 Beat Saber 1.6/1.28/1.40、BONELAB、SUPERHOT VR、Resident Evil 4 VR、OpenBrush、Half-Life 2、Portal、Into the Radius、Red Matter 2。
- **7 个 HN 链接**经 API 核对标题/日期/分数/评论数全部吻合：[49238818](https://news.ycombinator.com/item?id=49238818) 2026-08-10、192/63；[39176899](https://news.ycombinator.com/item?id=39176899) 2024-01-29、192/458；[39425085](https://news.ycombinator.com/item?id=39425085) 2024-02-19、42/77；[42441502](https://news.ycombinator.com/item?id=42441502) 2024-12-17、273/327；[42112103](https://news.ycombinator.com/item?id=42112103) 2024-11-12；[39037162](https://news.ycombinator.com/item?id=39037162) 2024-01-18；[42367248](https://news.ycombinator.com/item?id=42367248) 2024-12-09。
- **Apple 官方原文**：快捷指令页确列不可用动作「Take Screenshot, Get Clipboard, and Start Call」与不可用自动化「Open App and Recognize Sound」，并说明 Shortcuts 以 iPad App 形态运行；未授权修改页确有「the hacked Apple Vision Pro becoming permanently inoperable when a future Apple-supplied visionOS update is installed」原文及违反 visionOS Software License Agreement、Apple 可拒绝服务、崩溃/数据丢失/电池异常、iCloud/iMessage/FaceTime/Apple Pay 等服务失效警告；主相机文档 JSON 确含 entitlement `com.apple.developer.arkit.main-camera-access.allow`、`NSMainCameraUsageDescription` 与「The sample app requires a valid license file to display the main camera.」；企业 API 总览文档 JSON 标题一致。
- **媒体数字**：Macworld 文确为 Dan Moren 署名、2023-07-13、三缺失功能（Maps AR 步行已扩至 80+ 地区、系统翻译、Visual Lookup）；Android Authority 文确为 Brady Snyder、2025-12-03，「spent $3,500 on the Apple Vision Pro on launch day」、兼容 App 约 150 万 / iOS 目录近 200 万 / Google Play 超 350 万、Galaxy XR 3552×3840 与 FOV 109°（文章估算 AVP 约 100°）、价格约一半、565 人投票 34%/21%/19%，与正文引用逐项一致。
- **比赛与 PICO 官方**：中国区官网日程为 `12.19 09:00`，官方规则 PDF（`https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf`）明确「2026 年 12 月 19 日上午 9:00，北京时间（UTC+8）」；奖金标称「￥462,400+」，奖项卡可直接确认 6 台 PICO Space Pro；决赛 `12.26` 北京大钟寺；评分明确「多窗口是基本要求」，准入门槛第 3 条原文为「连续运行 30 分钟无崩溃、卡死或数据丢失」，开源/可二次开发加分。Devpost 页确为「Build with AI - PICO Space Program」，截止「Feb 1, 2027 @ 12:00pm PST」（机器可读时间 `2027-02-01T15:00:00-05:00`），`$50,000 in cash`、XR Bootcamp 主办、「NO HEADSET NEEDED」、仅 PICO Emulator + PICO CLI。PICO 产品页确有 DP 直连「最高 4K 90 Hz」与扩展坞「3 路输入：电脑接 DP，游戏主机接 HDMI，掌机接 USB-C」；PICO 互联页确有「支持最多开启三个电脑桌面模拟屏」与 4K 虚拟显示屏更新。Signulous 首页确有「Sideload iOS and tvOS Apps」、development and distribution certificates、「absolutely no PPQ checks」、© 2026，且全文 0 处提及 Vision Pro——与正文「首页未提及 Vision Pro，支持 AVP 仅为用户自述」的谨慎表述一致。Peel 演示链接 `https://youtu.be/gJPj8gmx5-g` 经 oEmbed 核实为「Peel – Stream separate Mac windows on Vision Pro & iPad」（作者 Zach）；Steam Link 官方讨论串标题、Apple 部署限制页标题、PICO 开发者平台与 FAQ 页标题均与来源表一致；文档引用的 `Boulea7/pico-space-pro-kit`、`Boulea7/netsight-mr`、`Boulea7/holovoice-xr`、`Boulea7/gazedrop-xr` 四个仓库经 `gh` 核实均存在且 2026-12-03 仍有推送。
- **仓库内交叉核对**：根 `README.md` 确为「64 项工具的 MCP 服务 / 36 项只读」且命令组覆盖 `xr`、`cast`、`gaming`、`netdeck`、`captions`、`gazedrop`、`mcp`；`docs/CONTESTS_AND_AWARDS.md` 的双赛区日期、奖金与门槛数字与本报告一致；本报告引用的 `docs/` 下 14 个相对链接目标文件均存在。

**本次更正（已直接改入正文/来源表）**：

1. Stratechery 文章日期原在正文括注与来源表中写作 2024-01-29；经页面署名「Monday, January 22, 2024」与 `article:published_time` 核实，原文发布于 **2024-01-22**，2024-01-29 是 HN 讨论帖日期。已分别更正正文括注与来源表日期单元格（来源表标注「2024-01-22（HN 讨论 01-29）」）。
2. 修复 3 处仓库内相对链接：两处 `../../README.md` 改为 `../../../README.md`（README 位于仓库根，原路径解析到不存在的 `docs/README.md`）；一处 `../../docs/DISTRIBUTION_AND_STORE.md` 改为 `../../DISTRIBUTION_AND_STORE.md`（原路径解析到不存在的 `docs/docs/`）。修复后路径均已在磁盘上验证存在。

**未能在本次复核中独立重取的来源（维持原标注，不升级为已核实）**：

- 文中约 40 个 Reddit 帖子的分数/评论数/日期与评论原话，本次复核环境仍无法直接取证：`reddit.com`、`api.reddit.com` 与 `.rss` 端点均返回 403/Blocked 拦截页，`old.reddit.com` 跳转登录，WebFetch 对 reddit.com 域名直接拒绝；PullPush 归档 API 对本次核查流量返回「Rate limit exceeded. This website does not provide free scraping resources for agents.」（WebFetch 访问该 API 亦 403）；Wayback Machine 对抽查的 5 个帖子 ID 无快照；第三方 Redlib 镜像分别返回 429/410/不可达。因此这些社区数据仍按原调研的 PullPush 归档快照对待，文中已统一标注为归档快照与【用户经验】信号；Fortnite/Signulous 等关键单一自述仍保持「单一用户自述 + 同帖评论佐证」的表述，并保留在第五节「待验证」第 2 条，建议后续按该节用 Ego Lite 登录态或 Signulous 服务文档复核。
- 隐私扫描：全文未发现手机号、住址、邮箱、密码/Token、私钥、公司内部信息或对调研者真实身份/雇主的提及；第 246 行「公开仓库不出现任何个人/雇主信息」是操作建议而非泄露。文中出现的 `Boulea7` 等为项目公开 GitHub 组织名与公开报道作者署名，属来源引用的一部分，未作删除。本次无需删除隐私内容。

**核查统计**：本次对文档内 26 个不同 URL 发起独立核查请求（7 个 HN 条目 API、Klepton GitHub API 与 README、15 个 HTTP 状态/内容抽查 URL、Apple 企业文档 JSON、Peel YouTube oEmbed、Reddit 直连尝试），其中 25 个取得可核对响应并与文中数据比对；另经 PullPush 批量查询 20 个 Reddit 帖子 ID，但被限流未取得数据。外部 URL 无死链（Reddit 的 403 为本环境反爬/网络拦截，非链接失效，帖子 ID 规范且与原调研方法记录一致）；确认内容不符并更正 1 处（Stratechery 日期）；修复失效相对链接 3 处；因核查失败而删除或撤销的结论 0 条；隐私问题 0 处。
