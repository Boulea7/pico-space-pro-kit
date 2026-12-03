# PICO 商店付费应用调查与可开源复刻候选（PICO OS 6 / Space Pro）

> 调研日期：**2026-12-04**（数据均为当日抓取）。
> 调研范围：中国区 PICO Store（`store.picoxr.com/cn`，Space Pro / B3110 / PICO OS 6 口径）为主，交叉核对全球 PICO Store、Meta Quest Store、VRDB、Bilibili、PICO 官方退款政策与 GitHub 开源生态。
> 方法：直接解析商店详情页服务端嵌入的 `_ROUTER_DATA`（商品元数据、价格、评分分布、热评），并调用商店公开评论接口 `/api/app/v1/comment/comments` 分页拉取评论（Depthray 全量 114 条评分中取到 110 条评论；4XVR、Thru3D、拼图巡游、高空冒险等拉取了全部 1–3 星差评样本）。
> 与本仓已有文档的分工：[`OS6_APP_EXPLORATIONS.md`](../../OS6_APP_EXPLORATIONS.md) 是**真机能力验证视角**的应用目录；本报告是**商业与评论视角**的付费应用深挖，并给出逐个开源复刻候选。两者数据互相补充，不重复真机结论。
> 证据分级：文中以【官方】【第三方数据库】【媒体】【用户评论】标注；评论均为商店公开用户反馈，只归纳主题、不披露用户昵称。

---

## 结论速览

1. **Depthray 不是"包装官方能力"的割韭菜应用，而是当前 PICO 端侧 2D→3D 播放器的质量标杆**：中国区免费本体 +「Depthray 解锁」内购 **¥59.9 无折扣**（2026-10-15 本体上架、10-19 内购上线、11-20 更新 1.1.6），**114 个评分、91% 推荐率**（5 星 80 / 4 星 14 / 3 星 10 / 2 星 5 / 1 星 5），新品榜 No.2；Meta Quest 与全球 PICO 均为 **Free + Unlock $9.99**，Meta 端 4.5/5（106 评分、58 条评论，VRDB 数据）。它的壁垒是端侧深度转换与播放/源集成，PICO 并未向第三方开放等价的 mono2stereo API。
2. **Depthray 的真实吐槽集中在"上线事故 + 新手引导 + 兼容性 + 退款"**：上线头两天付费报错且试用仅 5 分钟引发多条 1–3 星；YouTube 因商店政策被移除；v1.0.2 U 盘读取 bug；SMB/NAS 无自动发现、无中文输入、字段无指导；IAP 解锁**不属于 PICO 自动退款范围**（官方政策：内购/DLC/捆绑包不退），多条"买了不能退"；另有网页连续播放黑屏有声、进度条光标命中 bug、工具条不清晰、双十一不打折等。开发者（Woodford XR，独立开发者）几乎逐条中文回复并快速修复，是其高评分的主要原因。
3. **真正"把成熟开源/官方能力包装成高价付费"的是三类小工具**：① 三个"把参考图贴到真实平面"的绘画辅助应用（金冉画板 **¥69.9**、墙绘投影 **¥29.9**、铅笔-学习画画 **¥34.9**，均为 2026 年 9–12 月新上架、**0 评分**）；② VR 单词斩 **¥59.9**（停更于 2025-02，评论指出无默认词库、判定差、节奏过快、需手动导歌）；③ AnExplorer VR 专业版 **¥99.9**（原价 ¥198.9）——其包名 `dev.dworks.apps.anexplorer` 与 Apache--2.0 开源项目 [1hakr/AnExplorer](https://github.com/1hakr/AnExplorer)（2068 stars、8M+ 下载）同名同作者体系。
4. **播放器赛道已是红海且快速"AI 化"**：4XVR 完整版内购 **¥98.9**（1680 评分、84%，但 1–2 星合计 265 条）、MOON VR **¥49.9** + 影院 DLC（3153 评分、88%，292 条 1 星）、Thru3D **¥19.9 买断**（222 评分、85%，差评集中在转换重影、USB/NTFS、版权校验报错、不能退款）、NEX 免费 + 完整版 IAP **¥55.9**（46 评分、85%，PICO 版实时 3D 尚在测试）。所有头部玩家都在补"头显端实时 2D→3D"，说明这已是品类标配而非差异化。
5. **差评主题高度收敛，就是开源复刻的需求清单**：NAS/SMB 连不上（自动发现、中文输入、填写指导、密码保存）、U 盘/NTFS/读卡器兼容、3D 效果预期管理与眼序/曲率/强度可调、进度条与光标命中精度、设置不持久化、字幕遮挡/外挂字幕、高码率/8K 崩溃、网盘直连（百度/115/阿里云盘）、IAP 不退引发的信任危机、内容少与更新停滞。
6. **技术可行性已被开源与免费产品验证**：轻量深度模型 [ZipDepth](https://github.com/fabiotosi92/ZipDepth)（MIT，6.1M 参数，ECCV 2026，主打手机端实时，已有高通 QNN 在 SM8350 上的量化参考）被免费 Quest 应用 Depth Player 用于头显端逐帧深度 + 双目合成（配合 libVLC、FSR、插帧做到 60–120fps）；Space Pro 的 SM8850P 算力更新更强。文件管理、SMB、DLNA、终端、PDF、PPTX、全景播放均有成熟开源积木。
7. **商店里"开源上游 + PICO 适配"路线已被验证可行且口碑更好**：写意画笔（Open Brush fork，Apache-2.0，97 评分 95%）、写意建模（Open Blocks fork，17 评分 76%）、UVC 快传（EasyUVCStreamer，AGPL-3.0，免费）。这为我们"开源复刻 + Vibe Lab/Early Access 上架 + 参赛"提供了直接范式。
8. **退款机制是定价策略的关键约束**【官方】：PICO 自动退款仅适用于**直接购买的应用/游戏**（14 个自然日内、全设备累计使用 ≤120 分钟、详情页标注"支持退款申请"、首次申请）；**内购、DLC、捆绑包一律不支持自动退款**。Depthray/4XVR/MOON/NEX/拼图巡游的付费点都是 IAP/DLC，因此"不能退款"吐槽集中在它们身上；买断制工具（Thru3D/单词斩/金冉等）理论上在规则内可退，但仍有用户反映找不到入口或页面未标注。
9. **时间窗口极紧**：PICO Space Program 中国区大赛作品提交截止 **2026-12-19 09:00（UTC+8）**（调研日距截止仅 15 天），明确要求多窗口、30 分钟无崩溃，且**开源/可二次开发额外加分**；全球 Devpost 赛区截止 **2027-02-01**。最快可交付的复刻候选是"空间临摹台"（S 级工作量）和"空间单词卡"（S 级），正好卡节点。
10. **市场空位明确**：现有付费工具普遍是"手机/平板 UI 搬进 VR"或"单一小功能高价"，缺少**原生 Spatial Compose 多窗口、眼手交互、与文件投送/网络诊断/字幕能力联动、开源免费**的空间工具矩阵。我们的项目矩阵（GazeDrop、NetSight、HoloVoice、pico-space-pro-kit CLI、Neon Coaster）恰好能把复刻候选做成"体系化体验"而非又一个孤立小工具。

---

## 详细发现

### 一、Depthray 深度档案（本次主题核心）

#### 1. 商品与价格时间线（中国区，商店接口数据）

| 项 | 数据 | 来源口径 |
| --- | --- | --- |
| 应用名 / 包名 | Depthray 3D 视频播放器 / `com.woodfordxr.depthray` | 商店详情【官方商品数据】 |
| 开发商 / 发行商 | Woodford XR（官网 woodfordxr.com，站点页脚标注为独立开发者 Sean Gilleece 的交易名称） | 商店 + 开发者官网【官方】 |
| 最新版本 | 1.1.6（versionCode 29），更新时间 2026-11-20 23:59（UTC+8） | 商店数据 |
| 包体 / 权限 / 语言 | 565,885,954 字节（约 540 MiB）；仅申请"存储空间"；18 种语言（简繁中、英、日、韩、德、法、俄等） | 商店数据 |
| 兼容机型 | PICO Space Pro、PICO 4 Ultra、PICO 4 Pro、PICO 4、PICO Neo3；操控标注"PICO 手柄"，标签含手势互动、混合现实、眼动追踪；播放模式"原地坐姿" | 商店数据 |
| 本体价格 | **免费**；上架时间 2026-10-15 10:00（UTC+8） | 商店价格时间戳 |
| 付费点 | 内购商品「Depthray 解锁」（addon id `7690637518001225733`，offer_id `124875`）：**CNY 59.9，原价 59.9，无折扣、无截止时间**；上线时间 2026-10-19 19:53（UTC+8） | 商店 add_ons 数据 |
| 商店位次 | 抓取时挂"新品榜 No.2"（新品榜 section 198），同时出现在"应用热门榜"与"应用新增/飙升榜" | 商店 ranking 字段 + 榜单接口 |
| 跨区价格 | Meta Quest：免费 + Depthray Unlock **$9.99**（[Meta 商店页](https://www.meta.com/en-gb/experiences/depthray-3d-video-player/1343679048826072/) 显示 4.5 星 / 106 评分；[VRDB](https://vrdb.app/game/1343679048826072) 记录 58 条评论、v1.1.6、约 1.02GB、支持 Quest 2/Pro/3/3S、第三方记录发布日 2026-10-10）；全球 PICO：[Unlock Depthray 页](https://store-global.picoxr.com/en/detail/3/7690637057042972725) 显示 **USD 9.99** | 【官方商店页】+【第三方数据库 VRDB】 |
| 官方宣发 | PICO 官方 B 站账号「PICO-VR官方」2026-10-16 发布 62 秒上线视频 [BV1GWJk6xENT](https://www.bilibili.com/video/BV1GWJk6xENT/)；抓取时 5744 播放、121 赞、6 币、87 收藏、48 评论（Bilibili 官方接口数据） | 【官方账号】 |

#### 2. 功能清单（商店官方描述 + 1.1.6 更新说明）

- **核心卖点**：任意视频在头显端实时 2D→3D，无需电脑、无需转换等待；自动识别左右并排 / 上下 / 180° / 360° 格式，手动设置按文件记忆；"交换左右眼"按视频分别记忆（1.1.6 修复串片重影）。
- **格式与解码**：H.264 / HEVC / VP9 / AV1，最高宣称 4K 120fps、8/10 bit；mp4/mkv/mov/webm/ts/m2ts；HDR10/HDR10+/HLG/杜比视界；应用内解码 AC-3/E-AC-3/DTS/DTS-HD/TrueHD/FLAC/ALAC；虚拟环绕 5.1/7.1。
- **片源**：头显存储、USB 驱动器、SMB（1.1.6 起支持 SMB1 老路由器/硬盘盒）、DLNA、Plex、Emby、Jellyfin（含 Plex/Emby 账户登录）；早期版本有 YouTube，后因商店政策移除，1.1.x 加入**完整内置网页浏览器**（更新说明含浏览器崩溃修复、网页控件变暗避免与网页自身控件冲突）。
- **字幕**：内嵌 SRT/ASS/WebVTT/PGS/DVB + 同目录外挂；可调大小、位置、延迟、文字背景框、首选语言。
- **观影环境**：10+ 环境（含"温馨小窝"等），可调光照/位置；1.1.6 控制栏可绕用户移动一整圈而不越靠越近，重定位后回到正前方。
- **操控与集成**：手柄或手势追踪；1.1.6 起支持其他应用让 Depthray 从指定位置播放、播放整个播放列表、打开图片（"设置 > 关于 > 高级用户指南"）；支持 `content://` MP4/JPEG 打开匹配（本仓真机已验证，见 [OS6_APP_EXPLORATIONS.md](../../OS6_APP_EXPLORATIONS.md)）。
- **隐私承诺**【官方说法】：无需账户、无数据分析、无崩溃报告、无广告；除用户自行添加的服务器外数据不离头显；服务器密码在头显加密存储，移除服务器或卸载即删除。

#### 3. 评分结构（中国区，接口全量分布）

| 星级 | 数量 | 占比 |
| --- | --- | --- |
| 5 星 | 80 | 70.2% |
| 4 星 | 14 | 12.3% |
| 3 星 | 10 | 8.8% |
| 2 星 | 5 | 4.4% |
| 1 星 | 5 | 4.4% |

商店推荐率 **91%**，推荐文案"完美神作"；评论标签正向集中在"高沉浸感（11 票）""画风精美（10 票）"。Meta 端分布约 68% 5 星 / 20% 4 星 / 6% 3 星 / 4% 2 星 / 3% 1 星（VRDB 四舍五入）。**跨区口碑一致偏正面，但中国区早期（10 月中下旬）差评密度明显高于 11 月后**——差评时间线与版本修复强相关。

#### 4. 评论吐槽主题（用户个人经验，按主题归并）

- **上线即付费事故 + 试用时长困惑（10-17 ~ 10-19，多条 1–3 星）**：有重度用户（PICO 4 Pro，30.4 小时）称"只能试 5 分钟，还没搞清什么回事就玩完"；多条"点付费解锁提示未完成报错""未完成应用上架"。开发者 10-19 公开回复"支付问题现已修复"。这是 Depthray 评分曲线最危险的 48 小时。
- **YouTube 被砍（10-19 ~ 10-21）**：首发用户称"我第一时间购买了，但发现 youtube 不见了……我是看上这个功能买的"；开发者回复"由于商店政策的限制不得不移除 YouTube"，并承诺 5–10 天内加入完整浏览器（后续版本已兑现）。
- **U 盘 / 外接存储兼容（10-21 起反复出现）**：两条 Neo3 用户"不知道怎么看 U 盘上的文件"，开发者承认 v1.0.2 在 PICO 上有 U 盘读取 bug，v1.1.0 修复；但 11-06 仍有用户反馈"不能识别 U 盘视频"。
- **SMB/NAS 上手门槛是最大持续性痛点（10-26 ~ 10-28）**：Space Pro 用户反馈"NAS 不支持内网自动搜索识别，需要填写一堆东西且没备注指导"；华为家庭存储用户详细描述"主机/共享/用户名怎么填？键盘不能输入中文，只能打英文字母，买了没办法使用"；1 星评论"SMB 咋链接？也没有中文输入？"。开发者逐条给出填写示例（如 `192.168.x.x` + 共享文件夹名），承诺 v1.1.0 加 NAS 自动搜索、输入框提示、中文输入。
- **投屏与网盘直连缺失（10-19、11-19）**：有用户问"为什么不支持投屏，不支持投屏没资源"；11-19 用户称"网盘连接都是标配了"，开发者回复网盘平台需开发者注册审核、从国外申请困难，建议先用 **WebDAV + Alist / OpenList / CD2** 中转。
- **3D 转换效果预期差（10-16、11-06 等）**："3d 效果一般"（2 星）；"画面有点变形衔接不顺畅……这功能不全还贵，其它软件基本都打 6 折 5 折"（2 星，¥59 定价 + 双十一无折扣）。但也有大量对比好评："总体效果比那个 20 块的强太多，那个 20 块的我也买了"（指 ¥19.9 的 Thru3D 一档）。
- **场景与 UI 打磨（11-04、11-19、11-21）**："画面和场景有点差强人意"（2 星，开发者承诺新 Ultra Cinema IMAX 风格场景）；"播放工具条不是太清晰"；11-21 一条 5 星详报 bug：控制栏拉近时进度条光标圆头变大、盖过进度栏，导致快进/后退难以精准落点——开发者当天确认是新 bug 并承诺修复。
- **稳定性（11-17）**：用户用内置网页打开迅雷云盘、连续播放多个影片后点内部播放"绝对黑屏但有声音"，需退出重进；开发者回复将研究修复。
- **退款与价格信任（11-05、11-06）**："购买后才发现看不懂怎么使用，还不能退款，买时最好三思……和 VR4x 差远了"（2 星）；"收费的"（1 星，开发者解释可免费试用、一次性买断无订阅）。结合官方退款政策，**¥59.9 是以 IAP 商品形式售卖的解锁权，属于不退范围**，这是"不能退款"吐槽的制度性根因。
- **新设备适配询问（11-30）**：用户问是否支持"即将发布的 PICO Space"；开发者回复购买绑定 PICO 账号、换机同账号无需重购、会积极支持新设备。事实上商店兼容列表已含 Space Pro，且 10-26 已有 Space Pro 用户留下评论。

**公允结论**：Depthray 是"小团队把端侧 AI 转换 + 全格式播放 + 多源接入 + 空间影院做到可商用"的产品，评论区的主要扣分点是**发布工程与新手引导**而非"功能是假的"。它应当成为我们开源播放器的**体验基准与功能对照清单**，而不是"抄袭对象"。

#### 5. 开发者的开源关联（重要生态线索）

Woodford XR 官网 [Apps 页](https://www.woodfordxr.com/apps.html) 同时列出其开源 VR 移植项目：[Gilleece/moonlight-android-xr](https://github.com/Gilleece/moonlight-android-xr)（GPL-3.0，541 stars，最近代码提交 2026-10-05、v0.4.3 深度热修；2026-12-04 复核 GitHub API）——Moonlight for Android 的原生 OpenXR 版，"在头显上生成 3D 深度"把 PC 游戏串流显示为 3D，面向 Quest 3 与 PICO 4 Ultra；另有 CitraVR 的 PICO 移植、OpenEnroth（魔法门 7 重制引擎）VR mod、FF7 重制版 VR mod。这说明 Depthray 的端侧深度 3D 技术与该开发者的开源串流项目同源，也说明**"端侧深度 + 双目渲染"在 PICO/Quest 上已有可参考的工程实践（注意 GPL-3.0 传染性，我们只能参考思路、不能拷代码）**。

---

### 二、中国区付费应用全景（2026-12-04 抓取）

下表价格/评分均来自各应用商店详情页与评论接口；"差评主题"来自本次拉取的评论样本。完整原始数据保存在调研工作目录（`/tmp/claude-takeover/pico-store/`，非仓库文件）。

| 应用（商店链接） | 开发者 | 收费模式 | 价格 | 评分/评论量（分布 1→5 星） | 最近更新 | 主要吐槽（用户评论归纳） |
| --- | --- | --- | --- | --- | --- | --- |
| [Depthray 3D 播放器](https://store.picoxr.com/cn/detail/1/7687668893993123845) | Woodford XR | 免费 + IAP 解锁 | ¥59.9 | 91%；114 评分（5/5/10/14/80） | 2026-11-20 | 上线支付事故、YouTube 移除、U 盘/SMB 兼容与引导、IAP 不退、光标 bug、黑屏 |
| [4XVR 视频播放器](https://store.picoxr.com/cn/detail/1/7278276366968291383) | 4XVR | 免费 + 完整版 IAP | **¥98.9** | 84%；1680 评分（207/58/133/266/1016） | 2026-11-06（v2.1.4） | 贵、误触内购直接扣款无确认、IAP 不退；3D 格式/眼序选项缺失、画面变形偏色；移动硬盘断连/NTFS；SMB/WebDAV/DLNA 连不上、密码不保存；设置重启重置；光标难点；网盘（百度/115/阿里）长期缺失（2026-08 才加 115 且字幕匹配有 bug）；高码率/8K 问题 |
| [MOON VR 视频播放器](https://store.picoxr.com/cn/detail/1/7204807087128379426) | InnoVision Inc | 买断 + 影院 DLC | **¥49.9**；DLC「星途城顶层公寓」¥27.9、「阿尔特弥斯站」¥39.9 | 88%；3153 评分（292/97/163/299/2301） | 2026 年（v2.9.13.1） | PICO 版缺实时 2D→3D（官方回复"很快上线"）；高码率卡顿音画不同步、8K 连播 4–5 个闪退；MoonLink 字幕读取 bug；U 盘格式支持少；WebDAV/局域网重连 |
| [Thru3D 媒体播放器](https://store.picoxr.com/cn/detail/1/7694550447880814627) | FFSky Studio | **买断** | **¥19.9** | 85%；222 评分（27/6/9/24/156） | 2026-12-02（v0.18.10） | 转换重影/虚影闪动、Neo3 花屏；"效果与宣传完全不一样""好评全是刷的"（用户指控，未证实）；无试用、退款难；U 盘 NTFS/读卡器播放失败；启动报"版权校验不通过：签名非法"；B站/网页 4K 卡、投屏搜不到；照片加载慢；交互卡顿、UI 粗糙、不能旋转 |
| [NEX NEXt-Gen Player](https://store.picoxr.com/cn/detail/1/7668282982343426048) | NEX Studio | 免费 + 完整版 IAP | IAP **¥55.9**（有限时折扣） | 85%；46 评分（7/0/2/2/35） | 2026-10 后（v1.0.0.8） | PICO 版实时 3D 未上线（需 PC/Mac NEX Link 预转换，长视频等待久、播放卡）；WebDAV 反复要求重填/重登；SMB/本地视频打不开；HDR 发灰、Atmos 支持不足；屏幕曲率不可调；购买入口初期无响应；场景被赞"Vision Pro 风"但被指山寨 |
| [拼图巡游](https://store.picoxr.com/cn/detail/1/2870) | realities.io Inc（Puzzling Places 官方 PICO 移植） | 买断 + 大量 DLC | 本体 **¥49.9**；20+ DLC（2026-12-04 复核详情页可见 20 个：每月包 ¥16.9–19.9、地点/主题包 ¥7.9–13.9，另含 3 个免费包；完整 DLC 价目未逐项核实，原"每个 ¥13.9–29.9"口径已更正） | 91%；1520 评分（101/31/65/165/1158） | 2026-11-03（v3.16） | DLC 单价高、一个包仅 6 图；**2026 年多次更新把原免费/已购基础包拼图转为付费 DLC，老玩家强烈不满**；存档/已购 DLC 丢失；多人联机黑屏；强制新系统；清晰度 |
| [高空冒险（Moon Portal 任意门模拟器）](https://store.picoxr.com/cn/detail/1/7405152167406862376) | 新瞳科技 | 买断 | **¥24.9** | 76%；146 评分（27/8/13/5/93） | **2025-06-23（长期未更新）** | 内容仅木板/过山车/传送门三模式且粗糙；**不支持摇杆移动、只能现实走动**，空间小就触发安全边界"走不到木板"；木板位置/长度不可调；贴图糊、眩晕；"就一个粗糙跳楼场景也叫游戏" |
| [漫步地球](https://store.picoxr.com/cn/detail/1/7591715194045464626) | kree | 买断（促销） | **¥21.9**（原价 ¥39.9） | 79%；47 评分（9/1/5/9/23） | 2026-11-26（v1.4.9） | 本质是静态全景照片而非真实街景行走；加载卡 42%/62%/81%/97%、走约 10 张后加载失败需重启；"点击箭头行走"与"随机切图"逻辑冲突；**视角比例失调、人吊在半空、不能脚踏实地**；闪退；退款找不到入口 |
| [VR 单词斩](https://store.picoxr.com/cn/detail/1/7340942965126447123) | 清辉软件工作室 | 买断 | **¥59.9** | 78%；41 评分（7/2/5/7/20） | **2025-02-23（约 10 个月未更新）** | 光剑判定迷、砍中常 miss；题目闪过太快、选项没看完就判错；**无内置词库/音乐，必须手动导入且导入后也可能玩不了**；曲库少；换头显后旧系统版本无法运行；画风粗糙；无间隔重复 |
| [金冉画板](https://store.picoxr.com/cn/detail/1/7675608038585221166) | 沈阳金冉科技 | 买断 | **¥69.9** | 0 评分（新上架 v0.2.0，2026-09-10，89.8MB，仅 Space Pro/4 Ultra） | 2026-09-10 | 暂无公开评论；功能为参考图叠加真实画板、缩放/旋转/透明度（本仓文档已录） |
| [墙绘投影](https://store.picoxr.com/cn/detail/1/7704997488868081706) | 成都帧库传媒 | 买断 | **¥29.9** | 0 评分（v1.0.2，2026-11-12，46MB，仅 Space Pro/4 Ultra） | 2026-11-12 | 暂无公开评论；真实墙面 MR 画布 |
| [铅笔-学习画画](https://store.picoxr.com/cn/detail/1/7683944882641092661) | Lead Head Studio | 买断 | **¥34.9** | 0 评分（v1.0.0，2026-12-01，**1.71GB**，仅 Space Pro） | 2026-12-01 | 暂无公开评论；真实纸笔素描教学（内容包体大） |
| [AnExplorer VR 文件管理器](https://store.picoxr.com/cn/detail/1/7293748670124703750) | DWorkS | 免费 | ¥0 | 63%；8 评分（3/0/2/0/3） | 2026-09-05（v6.0.8，38MB） | VR 版体验/适配评论少；上游为开源 Android 文件管理器 |
| [AnExplorer VR 专业版](https://store.picoxr.com/cn/detail/1/7576377778292031541) | DWorkS | 买断 | **¥99.9**（原价 ¥198.9） | 1 评分（1 条 2 星） | 2026-09-05 | 评论量极小；商品宣称 USB/云端/网络/WiFi 共享 |
| [AirScan 空间扫描](https://store.picoxr.com/cn/detail/1/7708851462521208885) | Laan Labs | 免费 | ¥0 | 0 评分（v1.0，2026-11-26，40.8MB，仅 Space Pro） | 2026-11-26 | 暂无评论；称记录照片/深度/头姿生成带尺寸平面图，导出 SVG/DXF/PDF/GLB/PLY 与高斯泼溅 |
| [空间术语](https://store.picoxr.com/cn/detail/1/7703047082633920512) | 小宇杂货铺（`tech.wangyu`） | 免费 | ¥0 | 0 评分（v1.11，2026-11-12，140MB，仅 Space Pro） | 2026-11-12 | 暂无评论；多终端、远程服务器、本地 Termux CLI |
| [空间笔记](https://store.picoxr.com/cn/detail/1/7694946630201671715) | 小宇杂货铺（`tech.wangyu`） | 免费 | ¥0 | 0 评分（v1.0，2026-10-29，32.4MB，仅 Space Pro） | 2026-10-29 | 暂无评论；指尖书写、导入 PDF、导出批注 |
| [中国街景漫游](https://store.picoxr.com/cn/detail/1/7698584823488774144) | FFSky Studio | 免费 | ¥0 | 83%；18 评分（3/0/0/1/14） | 2026-11（v1.0） | 直连百度/腾讯街景、带历史时间戳，被赞"免费提供"；差评：仅少数城市、网络打不开、街景数据老旧（部分 2017）、百科张冠李戴；1 星用户被开发者回怼"别给我差评，转头去软件市场给他们打去" |
| [Kandao XR](https://store.picoxr.com/cn/detail/1/7343539465668821028) | Kandao（看到科技） | 免费 | ¥0 | 62%；13 评分（4/1/1/1/6） | 2024-07-08 | 相机配套播放器，兼容性/体验一般 |
| [再度光年](https://store.picoxr.com/cn/detail/1/7533525830631358464) | 厦门数字逍遥科技 | 免费 | ¥0 | 73%；11 评分 | 2025-09-18 | 手机上传图片/PDF/视频同步头显 + 多人共看；与 GazeDrop 同赛道 |
| [XR-PPT Player](https://store.picoxr.com/cn/detail/1/7420155484159721512) | 希夷微象 XR | 免费 | ¥0 | 93%；15 评分（1/0/0/1/13） | **2025-02-13** | 绑定其 XR 资源平台；支持 PPT/3D-PPT/全景/模型剖面爆炸；更新停滞 |
| [写意画笔](https://store.picoxr.com/cn/detail/1/7539111599894855707) | 社区移植（bigeyex） | 免费（开源） | ¥0 | 95%；97 评分（3/2/6/9/77） | 2026 年 | Open Brush 的 PICO 移植，[源码与 Apache-2.0 许可](https://github.com/bigeyex/openqybrush/blob/main/LICENSE) |
| [写意建模](https://store.picoxr.com/cn/detail/1/7541721832144060443) | 社区移植 | 免费（开源） | ¥0 | 76%；17 评分 | 2026 年 | Open Blocks 移植（上游 [icosa-foundation/open-blocks](https://github.com/icosa-foundation/open-blocks)） |
| [UVC 快传](https://store.picoxr.com/cn/detail/1/7673593512746680361) | ShirasawaSama | 免费（开源） | ¥0 | 3 评分 | 2026 年 | [EasyUVCStreamer](https://github.com/ShirasawaSama/EasyUVCStreamer)（AGPL-3.0，10 stars）：UVC 摄像头 MJPEG 转局域网 |
| [Color-A-Cube](https://store.picoxr.com/cn/detail/1/7573704775435485237) | AlterEyes NV（比利时） | 买断 + 19 个素材 DLC | ¥33.9；DLC ¥13.9–29.9 | 91%；33 评分 | 2026 年（1.6.0-rc） | 正规 Quest 数字涂色游戏移植 + 素材包模式，非"包装官方能力" |
| [Museverse 缪斯宇宙](https://store.picoxr.com/cn/detail/1/7677189287770587189) | — | 买断 | ¥52.9 | 榜单在列（未单独拉取评论） | 2026 年 | MR 双手学太鼓/马林巴 |

榜单侧证（[榜单接口](https://appstore-cn.picoxr.com/api/app/v1/ranking/list)，2026-12-04）：应用热门榜前 20 以第一方/大厂免费应用为主（互联、PICO TV、PICO Story、抖音 XR、爱奇艺 XR、飞书、应用宝、TapTap），第三方工具仅 4XVR（#8）、MOON VR（#10）、Thru3D（#11）、Depthray（#15）、铅笔（#20）；应用新增/飙升榜中 Depthray、Thru3D、铅笔、中国街景漫游、NEX、MOON 同列——**新工具的曝光主要靠新品/飙升榜与官方推荐，没有评论积累的新付费应用（三个绘画工具）尚未经过口碑验证**。游戏畅销榜价格带集中在 ¥43.9–124.9（我是猫 ¥43.9、实况钓鱼 ¥48.9、突击行动 ¥89.9、亚利桑那阳光 2 ¥124.9 等）。

---

### 三、"包装官方开放能力却收费"的逐个复刻候选

判定原则：**核心价值是否主要来自 PICO/Android 已开放的系统能力或成熟开源组件，而应用自身的专有工程/内容壁垒很薄**。Depthray/4XVR/MOON 这类端侧 AI 转换播放器**不满足**"纯包装"（转换算法与工程是真壁垒，见候选 8 的分层判断）；下列候选按"套利程度 × 我们的复用优势"排序。

#### 候选 1：空间临摹 / 纸面贴图工作台（对标 金冉画板 ¥69.9、墙绘投影 ¥29.9、铅笔 ¥34.9）

- **应用本质**：把用户自己的图片固定到真实画板/墙面/纸面平面，提供缩放、旋转、透明度、锁定，辅助素描或墙绘；"铅笔"额外卖 1.7GB 教学内容。三个产品的核心交互是同一个"真实平面 + 贴图"。
- **所需官方能力**：PICO Spatial SDK [空间网格 Spatial Mesh](https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/)（实时扫描网格 + 射线命中）、[空间锚点 Spatial Anchor](https://developer.picoxr.com/document/spatial-sdk/spatial-anchor/)（离开后重定位）、[材质 Material](https://developer-cn.picoxr.com/document/spatial-sdk/material/)（透明贴图/Cloud Crystal 面板）、Spatial UI 控件、手势/手柄输入；Android `ACTION_OPEN_DOCUMENT` 选图；官方样例 [PICO-Spatial-SDK-Sample-SpatialMesh](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialMesh)。
- **开源积木**：图片加载 Coil/Glide；空间绘画交互可参考 [Open Brush](https://github.com/icosa-foundation/open-brush)（Apache-2.0，1148 stars）的笔触/图层思路但不拷代码。
- **实现难度**：**S–M**（核心贴图标定 1–2 周；标定精度与锚点稳定性是主要验收点，本仓 [OS6_APP_EXPLORATIONS.md](../../OS6_APP_EXPLORATIONS.md) 已有"三个非共线命中点 + 10cm 方格纸校准"的完整验收方案）。
- **我们能做得更好**：① 打印校准格 + 三点/四点标定向导，直接解决"贴不准"；② 多图层（参考图/底稿/描红）、镜像翻转、网格、比例锁定、透明度一键切换；③ 锚点保存与丢失重对齐提示；④ 图片可由 **GazeDrop 从手机/Mac 投送**或 `pico-cli` 推送，形成"电脑找图 → 头显临摹"闭环；⑤ 支持导出带批注 PNG/SVG；⑥ 免费开源、中英双语、符合大赛多窗口与开源加分。
- **收费对照**：三个对标应用合计 ¥134.7 且全部 0 评分、无口碑；我们以开源 + 参赛 + 社区建立信任，后续可出"教学素材包"而非锁核心功能。

#### 候选 2：空间单词卡 / 间隔重复背词（对标 VR 单词斩 ¥59.9）

- **应用本质**：词库 + 节奏砍击 + 音乐的背词游戏。评论证明其学习内核缺失：无默认词库、需手动导入音乐、判定与节奏问题、无复习算法。
- **所需官方能力**：Android `TextToSpeech`（系统离线语音，中/英/日）、Spatial Compose 多卡片窗口与 Spatial UI、捏合/射线交互、`AudioTrack`/MediaPlayer；可选眼动注视高亮（遵守"未捏合不触发"的注视隐私规范，见本仓 DISTRIBUTION 文档 CE 要点）。
- **开源积木/数据**：SM-2/Anki 间隔重复算法（公开实现）；CC 协议词表（CET、公开 Anki 牌组，注意各自许可）；CSV/APKG 导入。
- **实现难度**：**S**（2–3 周可出完整学习闭环；节奏砍击作为可选小游戏另计）。
- **我们能做得更好**：真学习闭环（新词/复习/错词本、熟悉度分级、SM-2 调度）、空间双面卡片（单词/释义/例句/发音）、自选词表导入、离线 TTS、多语种；把"砍单词"做成低判定门槛的节奏小游戏而非核心；与我们的空间小游戏矩阵共用交互框架。
- **商业/赛事**：¥59.9 的 stale 应用留出明显空位；适合冲中国区"最佳创意创作者"与全球 Android Track。

#### 候选 3：原生空间文件管理器（对标 AnExplorer VR Pro ¥99.9 / 原价 ¥198.9）

- **关键事实**：PICO 商店的 AnExplorer VR 包名 `dev.dworks.apps.anexplorer` 与开源 [1hakr/AnExplorer](https://github.com/1hakr/AnExplorer)（Apache-2.0，2068 stars，官网 [anexplorer.io/open](https://anexplorer.io/open) 自述 8M+ 下载、1.8M 活跃、单人开发者 DWorkS/Hari Krishna Dulipudi、免费层 + Pro 升级、无广告）一致；PICO 版由同一 DWorkS 发布，专业版定价 ¥99.9。即**成熟开源 Android 文件管理器的 VR 适配 + Pro 收费**。
- **功能映射与所需能力**：本地/USB 用 Android Storage Access Framework 与 USB host；SMB2/3 用 [hierynomus/smbj](https://github.com/hierynomus/smbj)；WebDAV 用 OkHttp 自研/开源库；DLNA/UPnP 用 Cling；PDF 用 `PdfRenderer`；图片用 Coil；压缩包用 zip4j；视频播放可 `content://` 交给我们的播放器或系统播放器。
- **实现难度**：**M**（协议与文件逻辑成熟；工作量在 Spatial Compose 原生空间 UI、多窗口、大目录性能与 VR 交互）。
- **我们能做得更好**：① 原生空间文件柜/拖拽/多窗口，而非手机文件管理器拉伸；② **SMB 自动发现（mDNS/WS-Discovery）+ 字段提示 + 中文 IME + 品牌 NAS 图文引导 + 连接诊断**——这是 Depthray/4XVR/Thru3D/NEX 四类播放器共同的头号差评；③ 与 GazeDrop 收件箱、NetSight 网络诊断、OpenStereoPlayer 打通；④ Apache-2.0 衍生合规（保留 LICENSE/NOTICE、声明修改）后免费开源；⑤ 16KB 对齐、arm64、R1001 图标等上架门槛本仓已有工具链文档。
- **风险/边界**：AnExplorer 的 Pro 闭源功能不应逆向；我们只 fork Apache 上游并自研空间壳与网络层。

#### 候选 4：开放数据空间街景漫游（对标 漫步地球 ¥21.9；免费竞品 中国街景漫游、AirPano）

- **应用本质**：全景照片/视频的空间浏览与热点移动。漫步地球被评"全是静态图片、加载卡死、比例失调、交互冲突"；免费的[中国街景漫游](https://store.picoxr.com/cn/detail/1/7698584823488774144)（FFSky，与 Thru3D 同开发商）直连百度/腾讯街景并做历史时间轴，口碑 83%，但评论暴露数据老旧、打不开、百科错误，且有用户指出商业街景 API 接入费用高（"一年接入费用 10w+"为用户说法，【用户评论】未经证实）——**第三方直连地图厂商图片存在授权与稳定性风险，公开开源仓库尤其不应照搬**。
- **所需官方能力**：Spatial SDK 全景/[VideoMaterial](https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/) 的 equirect 布局；Spatial Mesh/锚点做地面吸附与 1.6m 眼高校正；Media3/ExoPlayer 或 WebSpatial 全景；瓦片/缓存。
- **合规数据源**：[Mapillary](https://www.mapillary.com/)（CC-BY-SA 街景影像 + API/SDK）、KartaView（ODbL）、Wikimedia Commons 全景、用户自拍 360（与 Kandao/Insta360 素材互补）。
- **实现难度**：**M**（投影渲染与缓存不难；数据管线、授权、离线包是主要工作）。
- **我们能做得更好**：正确眼高/地面对齐（直接解决"人吊在半空"）、瓦片渐进加载与断点续传、真实道路连续移动而非随机切图、历史影像时间轴、用户上传自己的全景、离线城市包；开源 + 数据许可清晰。
- **建议**：先做"我的全景相册 + 开放数据 demo"参赛，再谈数据合作；不做百度/腾讯未授权直连。

#### 候选 5：空间终端 / SSH 工作台（对标 空间术语，免费但 0 评分新应用）

- **应用本质**：头显内多终端窗口、远程服务器管理、本地 Termux CLI。
- **所需能力/积木**：终端仿真可用 [Termux](https://github.com/termux/termux-app) 生态（66k stars，GPL-3.0，内嵌需开源衍生）或 Apache-2.0 的 JediTerm；SSH 用 Apache-2.0 的 Apache MINA SSHD / JSch；Spatial 多窗口 + 物理键盘 + 中文输入。
- **难度**：**M**。
- **我们能做得更好**：空间多窗（每窗一个会话/日志/拓扑）、SSH 配置与密钥管理（AndroidKeyStore）、tmux 式分屏、与 `pico-cli`/本仓脚本工作流呼应、连接诊断复用 NetSight；以 JediTerm 路线保持宽松许可。注意报告为公开仓库，产品文档不写任何个人机器/主机信息。

#### 候选 6：空间 PDF 笔记（对标 空间笔记，免费 0 评分）

- **功能映射**：`PdfRenderer` 渲染（系统 API，只读渲染）+ PDFBox-Android/OpenPDF 写批注与导出 + 射线→面板坐标的手绘 ink 层 + 空间锚点保存。
- **难度**：**M**。建议与候选 1 合并为"空间纸面工作台"（临摹 + PDF 批注 + 手写笔记 + 导出），共用标定/图层/锚点框架，避免重复造壳。

#### 候选 7：开放 PPTX / 3D 课件空间播放器（对标 XR-PPT Player，免费 93% 但停更、绑定平台）

- **功能映射**：Apache POI 解析 PPTX（或宿主端 LibreOffice 转 PDF）、`PdfRenderer`/WebView 渲染幻灯片、GLB/glTF 模型经 PICO Asset Bundle/Filament 加载、剖面/爆炸/缩放交互、演讲备注。
- **难度**：**M–L**。
- **差异化**：不绑定任何资源平台，直接打开本地/投送的 PPTX/PDF/模型；演讲者模式 + 激光聚光灯 + 实时字幕（联动 HoloVoice）；可作为我们所有项目路演的演示载体。涉及 OpenLark 文档/会议场景时，对外提交必须先做合规与脱敏（沿用本仓 [CONTESTS_AND_AWARDS.md](../../CONTESTS_AND_AWARDS.md) 的边界提醒）。

#### 候选 8：开源端侧 AI 立体播放器（对标 Depthray/Thru3D/4XVR/MOON/NEX 集群）——战略级，难度 L

- **为什么不是"纯包装"但仍值得复刻**：PICO 官方有 `pico_tv.open_mono2stereo` 系统动作，但本仓真机调查确认它只作用于 PICO TV 受支持内容，**没有向第三方返回转换结果的公开 API**；[VideoMaterial](https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/) 只提供单视/SBS/多视图等显示布局。因此 mono→stereo 的深度估计、双目 warp、遮挡填充、时序稳定是应用自有工程——Depthray 们收费的合理部分正在于此。但技术路径已被验证可行且积木开源：
  - 深度模型：[ZipDepth](https://github.com/fabiotosi92/ZipDepth)（MIT，6.1M 参数，ECCV 2026，知识蒸馏自基础模型，覆盖手机端实时；已有 [ZipDepth-Quantized-Qualcomm-QNN-SM8350](https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350) 在骁龙 888 NPU 的量化参考）；备选 Depth Anything V2 Small。
  - 工程参照（非代码复用）：免费 Quest 应用 [Depth Player](https://alehano.github.io/depthplayer/)（Halpindev）宣称用 ZipDepth 在 Quest GPU 上逐帧深度 + 遮挡处理/时序稳定，libVLC 解码，FSR 升频，运动插帧到 60/90/120fps，支持 Plex/Jellyfin/Emby/DLNA/SMB/SFTP/FTP/NFS/HLS/RTSP 与内置浏览器；Woodford 的 [moonlight-android-xr](https://github.com/Gilleece/moonlight-android-xr)（GPL-3.0）展示 OpenXR 下的头显端 3D 深度。
  - 解码/播放：Android Media3/ExoPlayer（Apache-2.0）或 libVLC（LGPL，需遵守动态链接/许可）；HEVC/AV1/HDR/杜比视界实际能力须在 SM8850P 真机验证（本仓 [SM8850P_OFFLINE_BENCHMARKS.md](../../SM8850P_OFFLINE_BENCHMARKS.md) 已有基准框架）。
  - 源与字幕：smbj + WebDAV + Cling DLNA + Jellyfin/Plex/Emby HTTP API；字幕用 libass 或系统字幕 API。
- **分两期降低风险**：
  - **v0.1（M，可赶大赛或先上 Vibe Lab）**：现成立体片播放（SBS/OU/180/360 自动识别 + 眼序交换 + 每文件记忆）+ 本地/USB/SMB/WebDAV/DLNA + 字幕 + 空间影院 + GazeDrop 投送 + NetSight 诊断。这一期直接对标 4XVR/MOON 的基础盘，且把它们的兼容性差评全部作为验收用例。
  - **v0.2（L）**：ZipDepth/Depth Anything 经 QNN/NNAPI 部署到 SM8850P，实时 mono→stereo（先目标 30/60fps、720p/1080p，记录功耗与热），强度/曲率/眼高可调，时序稳定与边缘遮挡优化；公开基准与样片测试集。
- **我们的差异化（全部来自真实差评）**：零门槛 NAS 引导与自动发现、中文输入、NTFS/读卡器稳健、进度条命中自适应、设置持久化、字幕布局分离、播放列表连播与崩溃恢复、透明试用或完全开源免费、SM8850P 性能数据公开、与 GazeDrop/HoloVoice/NetSight 联动。
- **合规红线**：不复制任何商业应用代码/素材/影院美术；模型与库遵守各自许可；不内置未授权网盘抓取；YouTube 等平台入口遵守 PICO 商店内容政策（Depthray 因政策移除是前车之鉴）；付费/版权保护若未来收费必须接入 PICO Entitlement Check（本仓 [DISTRIBUTION_AND_STORE.md](../../DISTRIBUTION_AND_STORE.md) 已记录审核要求）。

#### 候选 9：舒适化空间过山车/刺激体验（对标 高空冒险 ¥24.9；我们已有 Neon Coaster）

- 高空冒险的差评就是 Neon Coaster 的需求文档：**必须有摇杆移动/瞬移（不能只靠现实走动）、坐姿模式、速度与眩晕调节、安全边界提示、可调整木板/轨道位置、更多原创轨道与场景、稳定帧率**。我们已有 Neon Coaster 项目基础，按此清单做"舒适版 + 多轨道 + 手部交互 + MR 安全区"即可形成代差；免费开源 + 参赛，比 ¥24.9 的停更粗糙产品更有传播力。难度 **M**（复用现有项目）。

#### 候选 10：开源量房 / 空间网格导出（对标 AirScan，免费但代表官方能力商品化）

- AirScan（Laan Labs，成熟 AR 团队）已把 Spatial Mesh + dToF 包装成"带尺寸平面图 + SVG/DXF/PDF/GLB/PLY + 高斯泼溅"且免费、0 评论新上架。我们可做开源 `SpaceMeasure`：射线两点测距（卷尺标定验收，本仓已有方案）、网格浏览、重力平面投影生成房间轮廓、导出 DXF/SVG/GLB/PLY；与候选 1 的标定、未来的空间布局工具联动。难度 **M–L**；因对标产品免费，商业价值主要在作品集/大赛/开发者计划，而非直接收费。

#### 不建议复刻的类别（避免浪费）

- **拼图巡游**是 realities.io《Puzzling Places》的官方移植（摄影测量模型 + 成熟玩法 + 持续 DLC），不是能力包装；其争议是商业模式（老图转 DLC）而非技术。我们可借鉴"真实扫描模型 + 空间拼合"做轻量原创拼图（可与 AirScan 式扫描结合），但不要正面复刻。
- **Color-A-Cube、Museverse、JigSpace、Museas、Remy、HYPER3D WorldGen、TripoLab、PICO Story** 分别是正规内容游戏、MR 音乐教学、企业演示、空间博物馆、扫描空间、AI 生成工具，多为成熟团队/官方生态，属于生态繁荣信号而非套利空位。
- **写意画笔/写意建模/UVC 快传**已经是开源复刻且在架，我们应直接使用/贡献上游，而非重复造轮子。

---

### 四、商业化、退款与竞争机制观察

1. **定价带**【商店数据】：工具类买断 ¥21.9–99.9；播放器普遍"免费 + IAP 解锁 ¥19.9–98.9"或"买断 ¥19.9–49.9 + 环境/素材 DLC"；游戏买断 ¥24.9–124.9，DLC 单价 ¥7.9–39.9（主力区间 ¥13.9–29.9；拼图巡游低价地点包至 ¥7.9）。¥59.9 是工具/学习类常见价位（Depthray、VR 单词斩、Museverse、桌游宇宙、剑与魔法），但**评论区对"小工具卖 ¥59–99"的价格敏感度极高**，且频繁以"竞品打 5–6 折""系统自带免费"作为差评理由。
2. **退款制度塑造差评结构**【官方政策，来源见来源表】：直接购买应用满足 14 天 + 120 分钟 + 页面"支持退款申请" + 首次可自动退款；**IAP/DLC/捆绑包不退**，客服 400-1006-822 人工处理。Depthray（IAP ¥59.9）、4XVR（IAP ¥98.9）、MOON（DLC）、NEX（IAP ¥55.9）、拼图巡游（DLC）的"不能退款"吐槽均源于此；Thru3D 是买断但多条评论称不能退，可能与页面退款标注/购买时间/客服时段有关，需在真机购买流程中验证。**对我们的启示**：若做付费，优先"透明试用 + 前置买断并主动标注退款支持"，避免不可退 IAP 带来的信任损耗；开源免费则完全规避。
3. **评论运营是小开发者的核心竞争力**：Depthray、NEX、Thru3D、中国街景漫游的开发者都在评论区回复（Depthray 回复率接近 100%、常当天回复并给出修复版本时间），高评分与快速响应强相关；反之 VR 单词斩（停更）、高空冒险（停更）差评累积。我们的开源项目应把"商店评论 → GitHub issue → 版本说明"闭环做成公开流程。
4. **官方流量与赛事杠杆**：PICO 官方 B 站账号会为优质第三方应用发上线视频（Depthray 案例）；新品榜/飙升榜给新应用曝光；中国区大赛（截止 12-19）奖金池 ¥462,400 + 6 台 Space Pro，开源加分；全球赛区（截止 2027-02-01）$50,000 奖池且无需实体头显（模拟器 + pico-cli 评审）。对我们而言，**用开源复刻候选参赛 + Vibe Lab 快速上架 + 商店 Early Access 承接**是当前 ROI 最高的路径。
5. **分成比例未在本次取到公开正文**：PICO 开发者结算文档为 JS 渲染，本次未获取到分成比例原文；本仓 [CONTESTS_AND_AWARDS.md](../../CONTESTS_AND_AWARDS.md) 记录"行业通行通常开发者侧 70% 量级，以正式签约条款为准"。**该数字标记为待核实**，申请开发者账号时以《PICO 开发者产品分发协议》为准（官方入口 [developer-cn.picoxr.com/distribute](https://developer-cn.picoxr.com/distribute/)）。

---

## 可落地的点子（按价值排序，含做法与所需能力）

| 优先级 | 点子 | 做法（MVP 范围） | 所需能力 | 工作量 | 对接项目/赛事 |
| --- | --- | --- | --- | --- | --- |
| P0 | **TraceSpace 空间临摹台** | 选图（SAF/GazeDrop 投递）→ 打印校准格三点标定真实平面 → 贴图/透明度/旋转/锁定/多图层 → 锚点保存 → 导出；Spatial Compose + Spatial Mesh/Anchor/Material | Kotlin Spatial SDK 6.3.4、空间网格命中、手势/手柄、Android 文件、图标与 16KB 对齐上架规范 | **S**（1–2 周） | 中国区大赛 12-19 截止；pico-kit CLI 图标/校验；GazeDrop 投图 |
| P0 | **WordSpace 空间单词卡** | CSV/Anki 词表导入 + SM-2 调度 + 系统 TTS + 空间双面卡 + 错词本；可选节奏砍击小游戏 | Kotlin/Compose、TextToSpeech、Spatial UI、音频 | **S**（2–3 周） | 中国区"最佳创意创作者"；空间小游戏矩阵 |
| P1 | **SpatialFiles 开源空间文件管理器** | fork Apache-2.0 AnExplorer 上游逻辑/或自研：SAF+USB+smbj+WebDAV+DLNA+PDF/图片预览；SMB 自动发现与中文引导；空间多窗；GazeDrop 收件箱 | Kotlin、SAF/USB host、smbj/Cling、PdfRenderer、Spatial 多窗口 | **M**（4–6 周） | Vibe Lab 长期；GazeDrop/NetSight 联动；大赛"功能设计"分 |
| P1 | **Neon Coaster 舒适参赛版** | 按高空冒险差评清单重做：摇杆/瞬移移动、坐姿、速度与眩晕档、安全边界、3+ 原创轨道、30 分钟稳定 | 现有 Neon Coaster 代码、Unity/原生渲染、舒适度设计 | **M**（复用现有） | 中国区 OpenXR/Unity 赛道；全球 Devpost |
| P2 | **OpenStereoPlayer v0.1 立体片播放器** | 先不做 AI 转换：SBS/OU/180/360 识别 + 眼序记忆 + 本地/USB/SMB/WebDAV/DLNA + 字幕 + 影院环境 + 投送/诊断联动 | Media3/libVLC、VideoMaterial、smbj/Cling、libass、Spatial UI | **M**（4–8 周） | Vibe Lab/Early Access；Developer Program 申请素材 |
| P2 | **OpenStreetView 开放街景** | Mapillary/KartaView/自有全景 → equirect 空间浏览 + 眼高地面校正 + 瓦片缓存 + 时间轴；先 demo 后数据合作 | 全景渲染、地图 API、缓存、Spatial Mesh 对齐 | **M** | 全球赛区 AI/移植专项；与 Kandao 素材互补 |
| P3 | **SpaceMeasure 量房 + 空间笔记工作台** | 两点测距/网格导出 DXF/SVG/GLB；PDF 批注与手绘；与 TraceSpace 共用标定框架 | Spatial Mesh、PDFBox、ink 层、导出 | **M–L** | 大赛"创新"分；开源作品集 |
| P3 | **SpatialTerm 空间终端** | JediTerm + SSH + 多窗 + AndroidKeyStore + 物理键盘/中文输入 | Kotlin、终端仿真、SSH、Spatial 多窗 | **M** | pico-space-pro-kit 生态；开发者工具口碑 |
| P4 | **OpenStereoPlayer v0.2 端侧 AI 转换** | ZipDepth(MIT)/Depth Anything 经 QNN/NNAPI 上 SM8850P；双目 warp + 时序稳定；性能/功耗公开基准 | 模型部署、QNN/NNAPI、着色器/合成、视频管线、热优化 | **L**（2–4 月） | Developer Program 资助/样机；长期旗舰开源项目 |
| P4 | **SlideSpace 空间课件播放器** | 本地 PPTX/PDF/GLB 直接打开 + 演讲模式 + 聚光灯 + HoloVoice 字幕 | Apache POI/LibreOffice、glTF、Spatial UI、音频 | **M–L** | 路演载体；OpenLark 合规核查后再谈外部提交 |

**12-19 冲刺建议**：P0 两个 S 级项目（TraceSpace、WordSpace）最可能在 15 天内达到"多窗口 + 30 分钟无崩溃 + 开源仓库 + 参赛包"要求；P1 的 Neon Coaster 若已有可运行版本可同步迭代；所有参赛包按本仓 [CONTESTS_AND_AWARDS.md](../../CONTESTS_AND_AWARDS.md) 的六维评分与 PXRC 清单准备。

---

## 对现有项目的启示

- **pico-space-pro-kit CLI / 文档体系**：本次验证了商店公开数据接口的可用配方（`POST https://appstore-cn.picoxr.com/api/app/v1/comment/comments`，`item_type=2` 为评论、`filter={"sort":{"comment_time":"2"},"filter":{"comment_score":"1"}}` 可按星级过滤且分数需字符串；`/api/app/v1/ranking/list` 取榜单；详情页 `window._ROUTER_DATA` 含完整商品/评分/评论）。建议后续在仓库中沉淀一个只读的 `scripts/pico-store-scan`（本次按任务规则未创建文件），用于持续监测竞品价格/评分/差评关键词，直接服务选题与回归验收。报告本身应与 `OS6_APP_EXPLORATIONS.md` 互链：前者管"真机能力"，本报告管"商业与评论"。
- **GazeDrop**：它是所有候选复刻工具的天然文件入口——TraceSpace 的参考图、WordSpace 的词表 CSV、SpatialFiles 的收件、OpenStereoPlayer 的影片/字幕、SlideSpace 的 PPTX，都应支持"从手机/Mac 分享到 GazeDrop → 对应应用打开"。再度光年（免费、73%）与 Depthray 的 `content://` 播放集成说明跨应用投送是被验证的刚需；GazeDrop 的双端演示已有 PR 基础，应把"投送到指定应用"的 URI 约定做成文档化协议。
- **HoloVoice**：Thru3D 把"实时字幕听译、离线字幕朗读、漫画翻译朗读"作为 ¥19.9 的核心卖点但评论有"打开字幕提示无法打开音效"等问题；OpenStereoPlayer 与 SlideSpace 都应把 HoloVoice 的端侧字幕/翻译作为差异化模块（播放器内实时字幕、演讲双语字幕），并优先验证音频焦点与解码音轨共存。
- **NetSight**：NAS/SMB/DLNA 连接失败是整个播放器品类的头号差评来源。SpatialFiles 与 OpenStereoPlayer 的连接向导应内置 NetSight 式诊断（mDNS 发现、端口连通、SMB 协商、DLNA 发现、带宽测速、错误码翻译为中文建议），把"连不上"从客服邮件变成应用内闭环。
- **Neon Coaster**：直接采用候选 9 的差评清单做舒适度与移动方式重构；这是把"已有项目"变成获奖/上架作品最快的路径，且与大赛"沉浸体验内容"赛道匹配。
- **Persona / Buffin**：Buffin 的 3D 拓扑体 + 多窗工作台与 SpatialFiles 的"空间文件拓扑/存储可视化"、SpatialTerm 的多会话窗在交互框架上可复用；Persona 的 Agent 编排可作为"用自然语言生成空间小应用/词表/标定流程"的演示，呼应 PICO Story/HYPER3D 代表的 AI 创作趋势与大赛 AI 评分取向。
- **OpenLark 客户端**：SlideSpace/空间演示与 OpenLark 的文档/会议拆窗、HoloVoice 字幕联动有真实协同价值；但任何对外商店/赛事材料必须先完成雇主 COI 与品牌/接口合规核查、截图脱敏、独立测试账号（沿用 CONTESTS 文档既有红线），本报告不涉及任何内部信息。
- **空间小游戏矩阵**：WordSpace（学习）、Neon Coaster（刺激）、可再加一个开源 Color-A-Cube 式"空间涂色"（数字涂色 + 手部捏合填色，Color-A-Cube 33 评分 91% 证明品类受欢迎且其 DLC 模式被接受），形成"工具 + 游戏"的上架组合，互相导流并覆盖大赛不同赛道。
- **上架与商业化节奏**：先用 Vibe Lab（`pico-release-cli-cn`，审核快、支持开源项目）发布免费开源版积累评论与真机数据；再以 Early Access 上 PICO Store 正式页；若未来做付费 Pro，优先买断 + 退款标注或"开源核心 + 可选赞助/素材"，避免 IAP 不退的信任陷阱；参赛提交带 `【PICO Space Program 参赛作品】` 前缀并在说明中写明开源仓库与迭代内容。

---

## 待验证

1. **Depthray 在 Space Pro（B3110/SM8850P）上的真机表现**：实际转换分辨率/帧率、眼序是否正确、4K120/AV1/杜比视界/HDR 与 PGS 字幕的解码表现、5 分钟试用限制的具体触发逻辑、¥59.9 IAP 购买与 Entitlement 校验流程——本报告数据来自商店与评论，未做真机播放验证（本仓已有测试片方案）。
2. **PICO 是否存在未公开的第三方 mono2stereo/深度 API**：需通读 PICO Spatial SDK 6.3.4 完整 API 列表或向 PICO 开发者支持确认；当前证据（本仓真机 App Functions 枚举 + 官方文档）表明 `pico_tv.open_mono2stereo` 不对第三方开放结果。
3. **ZipDepth / Depth Anything V2 在 SM8850P 上的部署性能**：QNN/NNAPI/TFLite 对 SM8850P（SM8850P 具体 NPU 与工具链版本）的支持、量化精度损失、双目 warp 帧率与功耗热稳；SM8350 的 QNN 参考不能直接外推。
4. **AnExplorer 开源仓库与 PICO 商店 Pro 版的代码关系**：PICO 免费版/Pro 版相对 Apache-2.0 上游的修改范围、Pro 功能是否含闭源组件、包签名与升级关系；复刻前需做源码与包体比对并遵守 Apache-2.0。
5. **六个 0 评分新付费应用的实际质量**：金冉画板、墙绘投影、铅笔、AirScan、空间术语、空间笔记均为 2026-09 后上架，需真机购买/试用（注意买断退款规则）验证其是否真为"薄包装"以及完成度。
6. **PICO 商店分成比例、IAP/Entitlement 接入与结算细则**：官方结算文档页为 JS 渲染未取到正文；需在开发者平台签约流程中核实（本仓"70% 量级"为行业通行说法，非本次取证）。
7. **退款标签与实际执行**：Thru3D 等买断应用详情页是否标注"支持退款申请"、120 分钟计时口径、客服时段（评论称 21 点前在线）对夜间购买用户的影响。
8. **全球 PICO Store（2027 海外）**：Depthray 全球页价格 $9.99 已核实，但中国 IP 访问全球详情页出现 `goodsError`，海外上架区域、税率、分成与审核差异待海外节点/账号验证。
9. **街景数据授权**：Mapillary/KartaView 数据在 VR 应用中的署名与许可义务；百度/腾讯街景直连模式的法律边界（中国街景漫游的做法不可直接复制到公开开源项目）。
10. **评论数据口径**：评论接口按星级过滤的分页与分布计数存在差异（Depthray 分布合计 114、实际取到 110 条；星级过滤返回数与分布数不完全一致），定量结论以商店分布字段为准、评论主题以全量样本归纳为准。
11. **Bilibili 上线视频字幕/内容**：`yt-dlp` 本次未取到字幕（接口解析失败），视频 62 秒内容未逐帧核对；其评论区 48 条回复未成功拉取（B 站评论接口需签名/ Cookie），可后续用浏览器会话补采。

---

## 来源表

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| Depthray 3D 视频播放器（中国区商店页，含嵌入商品/评分/评论 JSON） | https://store.picoxr.com/cn/detail/1/7687668893993123845 | 访问 2026-12-04（版本 1.1.6，2026-11-20） | 包名、¥59.9 IAP、114 评分分布、91%、新品榜 No.2、功能/更新说明、5 条热评与开发者回复 |
| PICO 商店评论接口（Depthray 全量评论） | https://appstore-cn.picoxr.com/api/app/v1/comment/comments | 调用 2026-12-04 | 114 条评论总数；取到 110 条；19 条 ≤3 星差评全文与开发者回复；星级过滤参数配方 |
| PICO 商店榜单接口 | https://appstore-cn.picoxr.com/api/app/v1/ranking/list | 调用 2026-12-04 | 畅销/热门/免费/新品/飙升 6 榜各 20 项与价格；应用榜中播放器/绘画工具位次 |
| Depthray on Meta Quest（WebFetch 读取） | https://www.meta.com/en-gb/experiences/depthray-3d-video-player/1343679048826072/ | 访问 2026-12-04 | 4.5 星、106 评分、含 IAP 标签、Media/Utilities、Teen |
| Depthray 价格历史与数据（VRDB） | https://vrdb.app/game/1343679048826072 | 页面数据更新 2026-12-03 | Free + Unlock $9.99；58 条评论；分布 68/20/6/4/3；v1.1.6；1.02GB；Quest 2/Pro/3/3S；第三方记录发布 2026-10-10 |
| Unlock Depthray（全球 PICO 内购页） | https://store-global.picoxr.com/en/detail/3/7690637057042972725 | 访问 2026-12-04 | 全球 PICO 内购价 USD 9.99，开发商 Woodford XR |
| Woodford XR 官网首页 / Apps 页 | https://www.woodfordxr.com/apps.html | 访问 2026-12-04 | Depthray 功能与定价口径（Free to try, one purchase）；开源项目清单（Moonlight XR、CitraVR Pico Port、VR mods）；站点署名 Sean Gilleece |
| moonlight-android-xr 仓库（gh API 复核） | https://github.com/Gilleece/moonlight-android-xr | 最近提交 2026-10-05（v0.4.3 热修） | GPL-3.0、541 stars；OpenXR GameStream 客户端 + 头显端实时 3D 转换 |
| AnExplorer 开源仓库（gh API 复核） | https://github.com/1hakr/AnExplorer | 最近代码提交 2026-06-02 | Apache-2.0、2068 stars（复核时 2069）；全平台 Android 文件管理器 |
| AnExplorer Open Micro Startup 页 | https://anexplorer.io/open | 访问 2026-12-04 | 单人开发者 DWorkS/Hari Krishna Dulipudi；8M+ 下载、1.8M 活跃、4.2/5（15,140 评）；免费层 + Pro；支持 VR 头显 |
| ZipDepth 官方仓库（gh API） | https://github.com/fabiotosi92/ZipDepth | ECCV 2026 项目 | MIT、383 stars；6.1M 参数轻量零样本单目深度，手机端实时 |
| ZipDepth 高通 QNN 量化参考 | https://github.com/meh301/ZipDepth-Quantized-Qualcomm-QNN-SM8350 | 访问 2026-12-04 | 量化 ZipDepth 在骁龙 888（SM8350）NPU 运行的 Android 参考应用 |
| Depth Player 官网 | https://alehano.github.io/depthplayer/ | 页面 ©2026，访问 2026-12-04 | 免费 Quest AI 2D→3D；ZipDepth on-GPU、遮挡/时序稳定、libVLC、FSR、插帧 60–120fps；源协议清单；无开源链接 |
| PICO 官方 B 站上线视频 | https://www.bilibili.com/video/BV1GWJk6xENT/ | 发布 2026-10-16；数据访问 2026-12-04 | 官方账号宣发 Depthray；5744 播放/121 赞/48 评论；描述含 YouTube 等片源（上线初期口径） |
| PICO 商店退款政策（官方协议页 CDN） | https://lf3-cdn-tos.draftstatic.com/obj/ies-hotsoon-draft/pico_store/e4f6c8d2-0415-47a7-8a7f-1e95015e7185_zh.html | 访问 2026-12-04 | 14 自然日 + 120 分钟 + 退款标注 + 首次；IAP/DLC/捆绑包不退；400-1006-822；5 工作日原路退回 |
| Road to VR：PICO Space Pro 发布与价格 | https://roadtovr.com/pico-space-pro-launch-date-specs-price/ | 2026-12-02 | 中国 12-02 开售；¥15,999/¥17,499；企业版 ¥25,000/26,000；SM8850P 级芯片、3840×3552/眼、264g+390g、2027 海外；无商店生态数据 |
| PICO 开发者平台：创建开发者账号 | https://developer-cn.picoxr.com/document/distribute/create-a-developer-account/ | 访问 2026-12-04 | 开发者注册文档入口（正文 JS 渲染未取到细则） |
| PICO 分发总览 / 协议 / 结算文档 | https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/ · https://developer-cn.picoxr.com/agreement/ · https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/ | 访问 2026-12-04 | 上架流程与结算入口；分成比例正文未取到，待签约核实 |
| PICO Spatial SDK：空间网格 | https://developer-cn.picoxr.com/document/spatial-sdk/spatial-mesh/ | 访问 2026-12-04 | Spatial Mesh 能力文档（页面正文动态渲染；能力以官方样例与本仓真机验证为准） |
| PICO Spatial SDK：VideoMaterial | https://developer-cn.picoxr.com/document/spatial-sdk/use-video-material/ | 访问 2026-12-04 | 视频材质与单视/多视图布局开发指南 |
| 官方 Spatial Mesh / SpatialVideo / WelcomeSpace / SpatialUI 样例 | https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialMesh · https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialVideo · https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-WelcomeSpace · https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialUI | 访问 2026-12-04 | 官方 Kotlin Spatial SDK 范例（网格、视频、多容器、Spatial UI） |
| smbj（SMB2/3 Java） | https://github.com/hierynomus/smbj | 访问 2026-12-04 | 833 stars，活跃维护（最近提交 2026-10-21） |
| Termux | https://github.com/termux/termux-app | 访问 2026-12-04 | 66,256 stars，Android 终端生态（GPL-3.0） |
| Open Brush | https://github.com/icosa-foundation/open-brush | 访问 2026-12-04 | Apache-2.0、1148 stars；空间绘画上游 |
| EasyUVCStreamer（UVC 快传源码） | https://github.com/ShirasawaSama/EasyUVCStreamer | 访问 2026-12-04 | AGPL-3.0；UVC→局域网 MJPEG |
| 各对标应用商店页（23 个，正文表格已逐个链接） | 见第二节表格内全部 `store.picoxr.com/cn/detail/...` 链接 | 抓取 2026-12-04 | 价格、版本、评分分布、评论与开发者回复 |
| 本仓既有文档（仓库内相对路径） | `docs/OS6_APP_EXPLORATIONS.md`、`docs/DISTRIBUTION_AND_STORE.md`、`docs/CONTESTS_AND_AWARDS.md` | 仓内截止 2026-12-03 核验 | 真机应用能力目录、上架/PXRC/Entitlement 要求、PICO Space Program 赛程与评分 |

> 未找到公开来源的事项：PICO 官方商店分成比例的公开正文（本次文档站未渲染出正文）；Depthray 在中国区以外 PICO 商店的评分与评论（全球页区域限制）；三个 0 评分新付费工具的第三方评测；PICO 向第三方开放 mono2stereo 能力的任何公开 API（现有证据指向"不开放"）。以上均已在"待验证"列出，未做推测性填充。
