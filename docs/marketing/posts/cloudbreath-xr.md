# 云息 Cloudbreath · 社媒与短视频内容包

> 任务：为「云息 Cloudbreath」（PICO Space Pro / PICO OS 6 空间呼吸练习应用）撰写 B 站动态、小红书笔记、X 英文帖、30 秒短视频分镜表、封面文案与打卡挑战玩法帖模板。
> 事实核对日期：2026-12-04。产品事实全部来自来源仓库 `/Users/ln/Developer/Personal/cloudbreath-xr` 的 `README.md`、`docs/ROADSHOW.md`、`store/README.md`（另核对 `PRIVACY.md`、`vibelab.yaml`）；公开仓库 https://github.com/Boulea7/cloudbreath-xr 首页与 `PRIVACY.md` 页面当日实测 HTTP 200。
> 用法：标注【可直接发布】的区块可复制后替换占位符；「事实依据」行供编辑核对，不随帖发布。
> 占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{PICO 商店链接}}`、`{{Vibe Lab 页面链接}}`、`{{官方社媒账号}}`、`{{活动名称}}`、`{{活动起止日期}}`、`{{奖励设置}}`。
> 合规口径：健康表述只描述练习节奏与放松体验，不暗示治疗或疗效；不出现第三方游戏/影视 IP 的名称、角色与美术；不含姓名、手机号、邮箱、住址、IP、设备序列号等个人信息；PICO 等平台官方名称仅作目标平台说明性使用。

## 一、产品事实卡（写稿唯一事实口径）

- 定位：完全离线的 PICO 空间呼吸练习应用，Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose 开发；代码 MIT 开源（Copyright (c) 2026 Boulea7）。（依据：`cloudbreath-xr/README.md` 第 1–4、177 行；`docs/ROADSHOW.md` 第 5 行）
- 核心画面：主窗口中央一朵原创 Canvas 绘制的发光柔白云团，随呼吸节律缩放与明暗变化；云形变是纯 Kotlin 时间线逐毫秒计算的相位帧函数，暂停冻结不跳变。（依据：`README.md` 第 13–18 行；`docs/ROADSHOW.md` 第 15 行、Q1）
- 三种节律（均为常见放松呼吸练习参数；云息是练习工具，不是医疗设备）：4-7-8 吸 4s/屏 7s/呼 8s（周期 19s）；方块呼吸吸/屏/呼/屏各 4s（周期 16s）；共振呼吸吸 5.5s/呼 5.4s（周期 10.9s，约 5.5 次/分，默认模式）。（依据：`README.md` 第 15–17 行；`docs/ROADSHOW.md` Q2）
- 两个无语音练习序列：「睡前放松」= 共振 3 分钟 → 4-7-8 5 分钟（共 8 分钟）；「快速重置」= 方块 3 分钟 → 4-7-8 3 分钟（共 6 分钟）；按累计时间的半开分段边界自动切换节律，舞台底部显示「序列 i/n · 当前节律」胶囊，打卡记录携带 programId，「再来一次」重放同一序列。（依据：`README.md` 第 18 行）
- 练习配置：节律提示文字与倒计时、可选轻柔钟声、三套可混音 CC0 音景（雨 / 森林鸟鸣 / 风，独立开关与音量）、3/5/10 分钟计时（默认 5 分钟）。（依据：`README.md` 第 20–23 行；`docs/ROADSHOW.md` §2.2 步骤 3（默认选中 5 分钟）；`store/README.md` 第 79–83 行物料映射）
- 交互：注视云团 + 捏合开始/暂停；等价支持手柄射线扳机、Space/Enter、数字键 1/2/3（分别选 4-7-8/方块/共振）、C 开日历、S 开设置、Esc 走返回链；所有可点区域 ≥ 60dp。（依据：`README.md` 第 21–22、37、92–102 行；`docs/ROADSHOW.md` §2.3、§3 评分对照「交互体验」行与 Q6（所有可点区域 ≥60dp））
- 打卡与多窗口：练习完成自动打卡；独立第二窗口 `cloudbreath_journal`（默认 760×980 dp）含顶部 slim「实时呼吸伴侣条」（脉冲云点 + 吸/停/呼相位 + 本阶段剩余秒数 + 相位进度，与主窗口共享同一 `CloudbreathController`；暂停冻结，无会话时隐藏）、近 7 天趋势柱卡、周一起始 6×7 月历（五档强度、粗对勾、今天标记、可翻历史月不可翻未来月）、连续天数/累计分钟/练习次数/本月天数、最近 20 条记录；活跃时长 ≥ 60 秒才点亮日历日。（依据：`README.md` 第 24–29、87、98 行）
- 隐私：完全离线、无账号、无数据收集；`AndroidManifest.xml` 不声明任何 `uses-permission`（无 INTERNET），也不申请麦克风/相机/位置等运行时权限；不集成统计、广告、崩溃上报或第三方分析 SDK，依赖只有 AndroidX 与 PICO Spatial SDK；设置存 `SharedPreferences("cloudbreath_settings")`；打卡存应用私有目录 `filesDir/cloudbreath/journal.json`，临时文件 + fsync + 原子改名，保留 `.bak` 备份，损坏时隔离并从备份恢复；`android:allowBackup="false"`；可在设置内二次确认清空全部打卡。（依据：`README.md` 第 31–33、156–171 行；`PRIVACY.md` 第 10–24 行）
- 视觉与无障碍：白色液态玻璃主题（暖奶白玻璃面、1dp 渐变反光边、暖墨文字、柔雾云蓝强调色 #4A63E8）；默认简体中文、可即时切换 English；三档字号、减少透明度（切换纯白实底）、减少动效、可关闭触觉与提示音；无 emoji 图标、无黑色/深灰实色描边。（依据：`README.md` 第 35–38 行；`store/README.md` 第 48 行）
- 质量与物料：125 个测试全绿（114 个纯 JVM 核心/状态/UI 测试 + 11 个 Roborazzi/Robolectric 真实 Compose 截图测试，实测 0 失败/错误/跳过）；CI 在 JDK 17 构建 unsigned release 并跑规则校验；`tools/vibelab_check.py` 官方规则检查 0 FAIL。商店物料：横版主海报 `store/poster-2560x1440.jpg`（2560×1440）、Space Program 方海报 `store/square-poster-1024.jpg`（1024×1024）、图标 `store/icon-1024.jpg`（1024×1024）、详情图 `store/detail-1.jpg`…`detail-6.jpg`（均 2560×1440，由 JVM 渲染的真实 Compose 界面按版式合成，非脚本 mock）；海报字体为随仓 OFL Noto Sans SC；三套音景与提示音为 CC0-1.0 公有领域素材并逐条署名。（依据：`README.md` 第 42–65、121–127、175–185 行；`store/README.md` 第 13–20、109–160 行）
- 已知边界（对外答疑须诚实）：当前版本是 PICO Spatial Compose 的平面窗口空间 UI（玻璃材质、视点跟随胶囊、6DoF 控制器），还不是全体积 3D 云或透视空间锚定；仅构建 arm64-v8a，针对 PICO Spatial SDK 6.3.4 与 PICO OS 6 验证；练习序列只有两个、音景三通道；没有账号、云同步、社交、课程或语音引导；未在系统读屏 TalkBack 上做真机专项验证；真机安装、30 分钟 soak 与真机截图由使用者本人在 PICO Space Pro 上执行，现有商店图证明的是同一套 Compose 树与令牌，不等同真机渲染。（依据：`docs/ROADSHOW.md` Q1、Q6、Q7、Q8；`README.md` 第 153–154 行）
- 平台背景（可选钩子）：PICO Space Pro 于 2026-12-02 在中国发布并于当日 17:00 首销；首发期中文社区讨论主战场为贴吧 `pico` 吧、知乎、NGA 与 B 站，「生态内容」与「真实体验、可复现、利益相关披露」是高关注主题。（依据：看板仓库 `docs/research/claude-sweep/cn-social.md` 文首调研窗口与结论 6、10，调研日 2026-12-04）

## 二、健康表述红线（所有平台统一）

- 可以说：呼吸节律练习、跟着云团调整呼吸节奏、放松、慢下来、睡前的一段固定安静时间、工作间隙的几分钟重置、把注意力放回呼吸、用打卡记录练习习惯。
- 不要说：治疗/治愈/根治失眠、焦虑、抑郁、高血压或任何疾病；「医疗级」「临床验证疗效」「X 天改善睡眠/焦虑」；不得把呼吸参数表述为医学处方。
- 统一免责口径（简介、视频结尾、评论区置顶可放）：「云息是呼吸练习工具，不是医疗设备，不提供诊断或治疗建议；如有呼吸或睡眠相关健康问题，请咨询专业人士。」（依据：`docs/ROADSHOW.md` Q2 原文口径）
- UGC 挑战引导用户写「自己的练习感受」，不引导分享病症或疗效；官方转发前审核，出现疗效暗示的笔记/评论不转发、不置顶。

---

## 三、B 站动态（3 条备选，可直接发布）

> 配图统一从来源仓库 `store/` 取：官宣配 `poster-2560x1440.jpg` + `detail-1.jpg`（呼吸舞台）+ `detail-6.jpg`（日历伴侣条）；工程向配 `detail-5.jpg`（无障碍设置）或仓库 README；挑战向配 `detail-3.jpg`（打卡日历）+ `square-poster-1024.jpg`。图片目录：`/Users/ln/Developer/Personal/cloudbreath-xr/store/`。

### 动态 1 · 官宣发布（主推）

【可直接发布】
做了一个只把「呼吸」这件事做透的 PICO 空间应用：云息 Cloudbreath。

主窗口中央是一朵原创的柔白云团，它会跟着呼吸节律缩放、明暗变化——
4-7-8（吸 4 秒 · 屏 7 秒 · 呼 8 秒）、方块呼吸（吸屏呼屏各 4 秒）、共振呼吸（约每分钟 5.5 次，默认模式）。
节奏不是循环动画，而是逐毫秒计算的相位帧，云的形变是时间线的纯函数，暂停会冻结、不跳变。

还有两个无语音序列：「睡前放松」8 分钟、「快速重置」6 分钟，到分段边界自动换节律；
雨 / 森林鸟鸣 / 风三套 CC0 音景可以独立开关、调音量并混音；练习完成自动打卡，
独立的打卡日历窗口里有五档月历、连续天数、累计分钟和近 7 天趋势，窗口顶部还有一条和主舞台实时同步的「呼吸伴侣条」。

最重要的是：完全离线、无账号、不申请任何权限（Manifest 里连 INTERNET 都没有），
打卡数据只存在头显本机。代码 MIT 开源，125 个测试全绿，商店海报和 6 张详情图全部由真实 Compose 界面渲染合成。

开源仓库：https://github.com/Boulea7/cloudbreath-xr
获取方式：{{PICO 商店链接}}（PICO Space Program / Vibe Lab 参赛作品，{{Vibe Lab 页面链接}}）

#PICO #PICOSpacePro #VR #XR #呼吸练习 #开源 #独立开发者

【事实依据】节律与序列：`/Users/ln/Developer/Personal/cloudbreath-xr/README.md` 第 15–18 行；伴侣条与日历：第 24–29 行；零权限离线：第 31–33、158–162 行；测试与物料：第 42–46、121–127 行；仓库地址：`vibelab.yaml` 第 63 行、`docs/ROADSHOW.md` 第 19 行（URL 2026-12-04 实测 HTTP 200）。

### 动态 2 · 工程 / 隐私向（配合代码仓库或开发日志视频）

【可直接发布】
一个「没有网络权限」的 VR 应用是怎么做到的？

云息 Cloudbreath 的 AndroidManifest.xml 不声明任何 uses-permission——没有 INTERNET，
技术上就发不出任何网络请求；没有账号、没有统计 / 广告 / 崩溃上报 SDK，依赖只有 AndroidX 与 PICO Spatial SDK。
打卡记录用 org.json 原子写入应用私有目录（临时文件 + fsync + 改名，带 .bak 备份和损坏隔离恢复），
allowBackup=false，卸载应用即清除全部本地数据。

呼吸节律的时间数学放在无 Android 依赖的纯 Kotlin 核心里，125 个测试全绿：
114 个 JVM 单测覆盖相位边界、序列分段、暂停计时、连续天数、JSON 恢复与设置归一化；
11 个 Roborazzi/Robolectric 测试在 JVM 上渲染真实 Compose 树，商店的 1 张横版海报 + 6 张详情图都来自这些真实界面，不是画的 mock。

MIT 协议，代码、CC0 音景署名与物料管线全部公开：
https://github.com/Boulea7/cloudbreath-xr

#Android开发 #Kotlin #Compose #PICO #开源 #隐私保护 #VR开发

【事实依据】权限与依赖：`README.md` 第 158–169 行、`PRIVACY.md` 第 10–24 行；存储与备份：`README.md` 第 32–33、166–168 行；测试构成：`README.md` 第 121–127 行、`store/README.md` 第 109–160 行；物料管线：`store/README.md` 第 4–11、70–107 行。

### 动态 3 · 打卡挑战联动（配合第八节挑战帖）

【可直接发布】
云息的打卡日历长这样：五档强度月历、粗对勾、连续天数、近 7 天趋势柱，
练习活跃满 60 秒才会点亮当天的格子——所以每一个勾都是真的练过。

我们发起一个小挑战：#云息7天呼吸打卡#
每天用云息练 3–10 分钟（第一次推荐从默认共振呼吸或「快速重置」6 分钟序列开始），
截一张打卡日历或呼吸舞台，带话题发动态，连续 7 天的朋友可参与 {{奖励设置}}。
玩法详情见评论区置顶 / 本期挑战帖。

不卷时长、不比进度，只和昨天的自己一起完成一次深呼吸。
云息仓库：https://github.com/Boulea7/cloudbreath-xr ｜ 获取：{{PICO 商店链接}}

#云息7天呼吸打卡 #PICO #呼吸练习 #打卡挑战 #VR

【事实依据】60 秒点亮规则：`README.md` 第 98 行；日历五档 / 对勾 / 统计：第 27–29、87 行；序列时长：第 18 行；挑战规则与奖励为运营模板，日期 / 奖励 / 账号须由 {{发行主体}} 填写后发布。

> 发布建议：三条动态间隔 2–3 天；动态 1 首图用 `store/poster-2560x1440.jpg`，附图顺序建议 detail-1（舞台）→ detail-6（伴侣条日历）→ detail-2（音景）→ detail-4（完成闭环）。评论区置顶放仓库链接与挑战规则；遇到「能不能治失眠 / 焦虑」类提问，按第十节统一口径回复。

---

## 四、小红书笔记（2 篇：标题 + 正文 + 标签 + 配图顺序）

> 成稿以第一人称体验、短句、分点为主，已避免疗效暗示与 emoji（发布时可按账号风格少量添加平台表情）。平台标题字数、话题数量与图片尺寸规则以发布页当期提示为准（待核）；封面方案见第七节。

### 笔记 A · 场景种草向

**标题候选（任选其一）**
1. 在 PICO 里养了一朵会呼吸的云
2. 睡前 8 分钟，跟着头显里的云慢下来
3. 工位 6 分钟重置：我的 PICO 呼吸小应用

**正文【可直接发布】**

最近在 PICO Space Pro 上发现一个很安静的小应用：云息 Cloudbreath。

它的主界面没有一堆课程和社交，只有一朵悬浮在窗口中央的柔白云团。
云会按照呼吸节奏慢慢变大、再慢慢收回去，旁边有「吸气 / 屏息 / 呼气」的文字和倒计时，
眼睛跟着云走，呼吸的节奏自然就慢了下来。

我常用的两种方式：
· 睡前选「睡前放松」序列：共振呼吸 3 分钟 + 4-7-8 五分钟，一共 8 分钟，没有语音引导，只有云、倒计时和可选的雨声；
· 下午脑子转不动时选「快速重置」：方块呼吸 6 分钟（吸 4 屏 4 呼 4 屏 4），一个周期 16 秒，很容易跟上。

三个细节很戳我：
1. 音景是雨 / 森林鸟鸣 / 风三套，能独立调音量还能混音，我一般开很小的雨声；
2. 练完自动打卡，另一个窗口是月历和近 7 天趋势，连续天数会攒起来，像给「安静时间」记账；
3. 它完全离线、不要账号、不申请网络权限，记录只存在头显里，对在意隐私的人很友好。

界面是暖白玻璃质感，中英双语，字号有三档，还能关掉动效和提示音。
它是一个呼吸练习工具，不是医疗设备；我把它当成每天给自己的几分钟固定仪式。

开源仓库（代码 MIT）：https://github.com/Boulea7/cloudbreath-xr
获取方式：{{PICO 商店链接}}（PICO Space Program / Vibe Lab 参赛作品）

#PICO #PICOSpacePro #VR应用 #呼吸练习 #睡前放松 #数字极简 #离线应用 #独立开发者 #云息Cloudbreath

**配图顺序（6–9 张，素材均在 `/Users/ln/Developer/Personal/cloudbreath-xr/store/`）**
1. 封面：`square-poster-1024.jpg`，或用 `poster-2560x1440.jpg` 裁切 3:4 后加第七节封面字；
2. `detail-1.jpg` 呼吸舞台（吸气进行中，云团 + 倒计时）；
3. `detail-6.jpg` 打卡日历 + 顶部实时伴侣条；
4. `detail-2.jpg` 三通道音景混音；
5. `detail-3.jpg` 月历趋势与连续统计；
6. `detail-5.jpg` 无障碍设置（字号 / 语言 / 动效）；
7. `icon-1024.jpg` 图标 + 由仓库 URL 自行生成的二维码（二维码内容仅含公开仓库地址，勿含个人信息）。

【事实依据】场景与序列时长：`README.md` 第 18 行；节律参数：第 15–17 行；音景：第 20、22 行；打卡窗口：第 24–29 行；离线隐私：第 31–33、158–162 行；视觉 / 无障碍：第 35–38 行；各详情图内容：`store/README.md` 第 76–86、184–194 行。

### 笔记 B · 开发者 / 隐私向

**标题候选**
1. 一个连网络权限都没有的 VR 呼吸 App
2. 125 个测试 + 真实界面渲染：我怎么给 PICO 做应用
3. 开源 PICO 空间应用「云息」开发笔记

**正文【可直接发布】**

作为一个也在做 XR 小工具的人，想认真介绍自己的开源作品：云息 Cloudbreath。

它是面向 PICO Space Pro（PICO OS 6）的完全离线空间呼吸练习应用，Kotlin + PICO Spatial SDK 6.3.4 开发，代码 MIT 协议。

几个我比较在意的工程决定：
· 呼吸节律不是动画：4-7-8、方块、共振的相位时长、半开区间边界、倒计时取整都在纯 Kotlin 核心里逐毫秒计算，云的缩放是相位帧的纯函数，暂停冻结不跳变；
· 隐私是设计出来的：Manifest 不声明任何权限，没有 INTERNET 就没有网络请求；不接统计 / 广告 / 崩溃 SDK；打卡 JSON 原子写入 + 备份 + 损坏隔离恢复；
· 多窗口同一个状态源：主舞台、760×980dp 打卡日历窗、360dp 设置子窗口共享一个 Controller，日历顶部的伴侣条实时镜像相位、秒数与进度；
· 测试与物料不糊弄：125 个测试全绿，其中 11 个用 Roborazzi/Robolectric 在 JVM 上渲染真实 Compose 树，商店海报和 6 张详情图就是这些真实界面合成的，不是画的 mock。

输入也做了三通道等价：注视云团捏合、手柄射线扳机、蓝牙键盘（Space 开始 / 暂停，1/2/3 选节律，C 开日历，S 开设置）。

诚实说局限：目前是 Spatial Compose 的平面窗口空间 UI，还不是全体积 3D 云；只验证了 arm64-v8a + PICO OS 6 / SDK 6.3.4；没有账号、云同步和语音课程；真机验收还在我自己的头显上完成。

仓库（含 README、路演分镜、隐私政策、素材署名）：
https://github.com/Boulea7/cloudbreath-xr
欢迎评审、复现和提 Issue：https://github.com/Boulea7/cloudbreath-xr/issues

#PICO开发 #XR开发 #Kotlin #JetpackCompose #开源项目 #隐私优先 #独立开发 #VR

【事实依据】技术栈：`README.md` 第 4 行；相位纯函数与创新点：`docs/ROADSHOW.md` 第 75 行、Q1；权限：`README.md` 第 160–163 行；多窗口同步：`docs/ROADSHOW.md` Q3；测试与截图管线：`README.md` 第 121–127 行、`store/README.md` 第 111–160 行；输入兜底：`docs/ROADSHOW.md` §2.3；已知局限：`docs/ROADSHOW.md` Q8；Issue 地址：`PRIVACY.md` 第 8、91 行。

---

## 五、X（Twitter）英文帖（3 条单帖 + 1 条发布线程）

> 英文事实口径与中文稿一致；以下 3 条单帖与线程每楼均按原始字符数 ≤ 280 撰写（Python `len()` 实测，2026-12-04：P1 276 / P2 280 / P3 267 / 线程各楼 230–274）；X 会把链接折叠为 t.co 短链，实际计数更宽松，发布前仍以发布页计数器复核（平台字符规则以当期为准，待核）。链接统一使用已核验的公开仓库；商店链接待 `{{PICO 商店链接}}` 确定后替换。

### Post 1 · Launch（单帖）

【可直接发布】（276 字符）
Meet Cloudbreath — an offline breathing app for PICO Space Pro. An original cloud follows 4-7-8, Box (4-4-4-4) and Resonant (~5.5/min) rhythms, ms-precise. No account, no permissions, no tracking. MIT open source.
https://github.com/Boulea7/cloudbreath-xr
#PICO #XR #Breathing

【事实依据】定位与平台：`README.md` 第 1–4 行；节律参数：第 15–17 行；离线零权限：第 31–32、160–162 行；MIT：第 177 行；仓库 URL 2026-12-04 实测 HTTP 200。

### Post 2 · Sequences & soundscapes（单帖）

【可直接发布】（280 字符）
Cloudbreath's voice-free sequences: Wind-down 8m (resonant 3m → 4-7-8 5m) and Quick reset 6m (box 3m → 4-7-8 3m), auto-switch. Plus 3/5/10m timers, chime and 3 mixable CC0 soundscapes; gaze-pinch, controller or keyboard.
https://github.com/Boulea7/cloudbreath-xr
#PICO #Breathwork

【事实依据】序列：`README.md` 第 18 行；音景与计时：第 20–23 行；输入：第 21–22 行、`docs/ROADSHOW.md` §2.3。健康口径：仅使用 breathing / relaxation practice 表述，不出现治疗类词汇（依据 `docs/ROADSHOW.md` Q2）。

### Post 3 · Journal & multi-window（单帖）

【可直接发布】（267 字符）
Cloudbreath auto-checks every session. A second window adds a five-tier calendar, streaks, minutes, 7-day trend and a live bar mirroring phase and countdown from one shared state. Data stays on-device.
https://github.com/Boulea7/cloudbreath-xr
#PICO #XR #PrivacyFirst

【事实依据】第二窗口与伴侣条：`README.md` 第 24–29、87 行；共享状态：`docs/ROADSHOW.md` Q3；存储：`README.md` 第 32–33、166–168 行。

### Thread · Launch thread（5 楼，按顺序发布）

1/5 【可直接发布】（256 字符）
Shipped Cloudbreath: a fully offline spatial breathing app for PICO Space Pro. An original Canvas cloud expands with three verified rhythms; the cloud is a pure function of a ms-precision Kotlin timeline. MIT repo: https://github.com/Boulea7/cloudbreath-xr

2/5（273 字符）
Offline by design: zero manifest permissions, so without INTERNET no network call is possible. No accounts, analytics or ad SDKs. Check-ins use private journal.json with atomic writes, .bak backup and recovery.
https://github.com/Boulea7/cloudbreath-xr/blob/main/PRIVACY.md

3/5（238 字符）
Pick 4-7-8, Box or Resonant (default ~5.5 breaths/min), or run Wind-down (8 min) / Quick reset (6 min), two voice-free sequences that switch rhythms automatically. Optional phase chime and three mixable CC0 soundscapes: rain, birds, wind.

4/5（230 字符）
The journal window adds a five-tier calendar with checkmarks and today marker, 7-day trend, streaks and totals, plus a live companion bar. 125 tests pass (114 JVM + 11 real-Compose screenshot tests); store images are real renders.

5/5（274 字符）
Honest limits: planar Spatial Compose windows (not full-volume 3D yet), arm64-v8a only, validated on PICO OS 6 / SDK 6.3.4, no cloud sync or social. A practice tool, not a medical device. Built for PICO Space Program. Issues: https://github.com/Boulea7/cloudbreath-xr/issues

【事实依据】线程各楼分别对应 `README.md` 核心亮点 / 隐私与数据 / 工程结构、`docs/ROADSHOW.md` Q2、Q7、Q8、`store/README.md`；PRIVACY.md blob URL 2026-12-04 实测 HTTP 200。

> 发布备注：X 帖不与任何第三方头显或呼吸应用做对比、不点名；Post 1 配图用 `store/poster-2560x1440.jpg`（16:9），Thread 第 4 楼配 `detail-3.jpg` 与 `detail-6.jpg`。若 `{{官方社媒账号}}` 已有 X 账号，发布后用该账号回复并置顶仓库链接。

---

## 六、30 秒短视频分镜表（竖版 9:16 主版，可裁横版）

> 用途：小红书 / 抖音 / 视频号 / Reels / Shorts 竖版 1080×1920；B 站可按同脚本剪 16:9 版（素材原图为 2560×1440 横图）。画面优先用 `store/` 中已有的真实 Compose 渲染合成图（与真机同一套 Compose 树、颜色与文案令牌，依据 `store/README.md` 第 4–11、178–194 行）；标注「真机录屏」的镜头须由使用者在 PICO Space Pro 上录制后替换（本任务不运行 adb）。全片不出现第三方 IP 画面；旁白与字幕不做疗效承诺。

| 镜号 | 时间 | 画面（素材 / 拍法） | 屏幕字幕（大字） | 旁白 / 声音 | 制作备注 |
| --- | --- | --- | --- | --- | --- |
| 1 | 0:00–0:03 | 黑场淡入 `store/detail-1.jpg` 中央云团并缓慢推近；云团做缩放呼吸动效（截图 Ken Burns + 缩放，或未来真机录屏 `docs/screenshots/01-stage.png` 口径） | 一朵会呼吸的云，住进 PICO | 安静环境底噪；一声轻柔钟声（应用内 CC0 提示音） | 前 1 秒出标题；竖版把横图置于安全区中部，上下用暖奶白底色 + 原创云形补边 |
| 2 | 0:03–0:07 | 呼吸舞台近景：云团随方块节律缩放，相位文字「吸气 / 屏息 / 呼气」与倒计时切换（`store/detail-1.jpg` / `store/screens/real-stage-inhale-zh.png`） | 吸 4 · 屏 4 · 呼 4 · 屏 4 | 旁白（平静语速）：「跟着云的缩放，把呼吸放慢」；相位切换轻钟声 | 字幕数字与画面倒计时一致；方块周期 16 秒，片中可压缩呈现但参数不得改错。素材核对（2026-12-04）：所引 `store/detail-1.jpg` 与 `store/screens/real-stage-inhale-zh.png` 实为 4-7-8 吸气帧（左侧选中「4-7-8 呼吸」、画面「吸气 2」、剩余 04:58，见 `store/README.md` 第 185 行），与本镜方块 4-4-4-4 字幕不一致；发布前须替换为方块节律真机录屏或补渲染的方块帧，或将本镜字幕与参数改为 4-7-8（吸 4·屏 7·呼 8） |
| 3 | 0:07–0:11 | 三张节律卡依次高亮 + 参数条动画：4-7-8 / 方块 / 共振（`real-stage-ready-zh.png` 左侧面板裁切 + 后期参数标注） | 三种节律：4-7-8｜方块｜共振约 5.5 次/分 | 旁白：「三种常见放松呼吸节律，逐毫秒精确计算」 | 参数严格按 `README.md` 第 15–17 行；「常见放松练习参数」口径见 `docs/ROADSHOW.md` Q2 |
| 4 | 0:11–0:15 | 序列卡「睡前放松 8 分钟 / 快速重置 6 分钟」与舞台胶囊「序列 2/2 · 当前节律」（`real-stage-program-zh.png`） | 睡前放松 8 分钟 · 快速重置 6 分钟 | 雨声渐入（CC0 雨景，低音量） | 展示自动换节律胶囊；可加小字幕「无语音引导 · 只看云」 |
| 5 | 0:15–0:19 | 设置子窗口音景混音：雨 / 森林鸟鸣 / 风三通道滑块（`store/detail-2.jpg` / `real-settings-soundscape-zh.png`） | 三套 CC0 音景，自由混音 | 雨声 + 远处鸟鸣轻混约 2 秒后淡出 | 音景为 CC0-1.0（`ASSET_CREDITS.md` 逐条署名），宣传片使用无署名义务，建议简介致谢 |
| 6 | 0:19–0:23 | 切打卡日历第二窗口：五档月历格 + 粗对勾 + 近 7 天趋势；顶部伴侣条脉冲云点与「吸气 2 秒」（`store/detail-6.jpg`） | 练完自动打卡 · 日历趋势都在本机 | 轻完成音（应用 CC0 完成音） | 伴侣条与主窗口同源同步是差异点，可用分屏 / 连线动画示意同一状态源 |
| 7 | 0:23–0:26 | 完成面板统计（`store/detail-4.jpg`）→ 日历新记录行（`store/detail-3.jpg`） | 每一个勾，都是真的练过 | 旁白：「活跃满 60 秒才点亮一天，不凑数」 | 60 秒规则依据 `README.md` 第 98 行；截图示例统计为测试夹具数据（如 12 天 / 137 分钟），成片若用示例数字须标注「演示数据」或换真实彩排记录 |
| 8 | 0:26–0:28 | 纯色信息卡（暖奶白底 + 雾云蓝 #4A63E8 字），三行卖点逐条弹出 | 无账号 · 无网络权限 · 数据只在本机；MIT 开源 | 旁白：「完全离线，零权限，代码开源可审计」 | 事实依据 `README.md` 第 31–33、158–163、177 行；可叠仓库代码片段或「125 tests」字样 |
| 9 | 0:28–0:30 | 品牌收尾卡：`store/icon-1024.jpg` 居中 +「云息 Cloudbreath」+ 仓库 URL + `{{PICO 商店链接}}` + 话题 | 云息 Cloudbreath｜github.com/Boulea7/cloudbreath-xr | 钟声余韵 + 雨声收束 | 最后 2 秒留足链接可读时间；1080 宽画布上链接字号建议 ≥ 48px |

**制作说明**
- 节奏：9 镜平均约 3.3 秒 / 镜；前 3 秒必须出现云团与标题；旁白总字数建议 ≤ 90 字，留出呼吸感。
- 字幕：全程硬字幕（多数用户静音刷视频）；字体用随仓 OFL Noto Sans SC（`/Users/ln/Developer/Personal/cloudbreath-xr/tools/fonts/NotoSansSC-VF.ttf`，依据 `store/README.md` 第 104–107 行）；颜色令牌见 `app/src/main/kotlin/io/github/boulea7/cloudbreath/tokens/CloudbreathTokens.kt`。
- 声音：优先复用应用内 CC0 OGG（`app/src/main/assets/audio/`，来源清单见 `ASSET_CREDITS.md`）；不得使用未授权流行音乐或第三方影视 / 游戏音效。
- 诚实标注：若画面来自 JVM 渲染图而非真机录屏，简介可写「画面为应用真实 Compose 界面渲染」；不要宣称已在真机拍摄（真机素材待补拍，清单见 `README.md` 第 67–76 行）。
- 合规结尾：第 8–9 镜底部加一行小字「呼吸练习工具，非医疗设备，不提供诊断或治疗建议」。
- 衍生版本：15 秒版保留镜 1、2、6、8、9；60 秒版可在镜 2 后加入约 20 秒完整方块呼吸实演（`docs/ROADSHOW.md` 第 22 行建议的现场演示口径：方块 + 3 分钟，一个周期 16 秒，20 秒可见全部三种相位）。

---

## 七、封面文案（多平台 A/B 方案）

> 视觉基底：横版用 `store/poster-2560x1440.jpg`（2560×1440，16:9），方图用 `store/square-poster-1024.jpg`（1024×1024），图标用 `store/icon-1024.jpg`；品牌强调色 #4A63E8、暖奶白玻璃底、Noto Sans SC 字体（依据 `store/README.md` 第 17–20、48、104–107 行）。封面主标题建议 ≤ 12 个汉字、副标题 ≤ 18 字以保证小图可读；各平台封面尺寸与安全区以发布页当期规范为准（待核）。

### 1. B 站视频封面（16:9，配 30 秒视频或路演剪辑）

方案 A · 产品钩子
- 主标题：在 PICO 里养一朵呼吸云
- 副标题：完全离线 · 零权限 · MIT 开源
- 角标：云息 Cloudbreath ｜ PICO Space Pro

方案 B · 差异点
- 主标题：呼吸节律，变成一朵会动的云
- 副标题：4-7-8 / 方块 / 共振 逐毫秒精确
- 角标：125 个测试全绿的开源 XR 应用

方案 C · 挑战向
- 主标题：7 天，跟着云呼吸打卡
- 副标题：自动打卡 · 日历趋势 · 数据不出头显
- 角标：#云息7天呼吸打卡#

排版建议：主标题放左侧或上方三分之一，暖墨色粗体 + 雾云蓝关键词（如「呼吸云」）；右侧保留海报中的云团舞台画面；右下角放 `icon-1024.jpg` 缩小品牌标；文字不得遮挡云团与倒计时。

### 2. 小红书封面（3:4 竖版，建议 1080×1440）

笔记 A · 场景封面
- 主标题（两行）：头显里 / 有一朵会呼吸的云
- 小字：睡前 8 分钟 · 无账号 · 无网络权限
- 画面：`detail-1.jpg` 舞台裁切竖版 + 顶部 / 底部暖白留白压字

笔记 B · 开发者封面
- 主标题：一个没有网络权限的 VR App
- 副标题：Kotlin + PICO Spatial SDK · MIT 开源
- 画面：`detail-5.jpg` 设置页，或仓库真实代码 / 测试输出拼贴（代码画面须取自仓库真实内容，勿编造）

备选大字报（纯文字卡，暖奶白底 + 雾云蓝）
- 「今天的 3 分钟，还给呼吸」
- 「不联网 · 不注册 · 不收集」

### 3. 抖音 / 视频号 / Reels / Shorts 竖版封面（9:16）

- 主标题（居中偏上大字）：PICO 上的离线呼吸应用
- 副标题：跟着云团，吸 4 屏 4 呼 4
- 底部条：云息 Cloudbreath · 开源 github.com/Boulea7/cloudbreath-xr
- 注意：文字避开右侧互动按钮区与底部账号名区；平台 UI 安全区以各 App 当期界面为准（待核）。

### 4. 商店 / 活动复用图

- PICO Space Program 方海报直接用 `store/square-poster-1024.jpg`（已含「云息 / Cloudbreath」字样，依据 `store/README.md` 第 84 行）。
- 路演 / 直播封面可用 `store/poster-2560x1440.jpg` 原图，或叠加活动名「PICO Space Program 参赛作品 · 云息 Cloudbreath 路演」；活动名称与时间以 `{{活动名称}}`、`{{活动起止日期}}` 为准。
- 所有封面不得加入未授权第三方 IP 形象，不得变形使用平台官方 Logo；PICO 名称仅作平台说明性使用。

---

## 八、打卡挑战玩法帖模板（#云息7天呼吸打卡#）

> 本模板为运营框架；`{{发行主体}}`、`{{活动起止日期}}`、`{{奖励设置}}`、`{{官方社媒账号}}`、`{{PICO 商店链接}}` 须由发布者填写。挑战机制中的产品事实（自动打卡、60 秒点亮、日历统计、序列时长）均来自 `README.md`；不得在规则中承诺产品没有的功能（当前版本无云端排行榜、好友 PK、成就系统、社交与云同步，依据 `docs/ROADSHOW.md` Q8）。

### 1. 挑战设定（建议口径）

- 挑战名称：云息 7 天呼吸打卡（备选：「跟着云呼吸 7 天」「一朵云的 7 次深呼吸」）
- 话题标签：#云息7天呼吸打卡# #云息Cloudbreath# #PICO空间应用#（话题能否创建 / 被搜索以发布时平台状态为准，待核）
- 活动周期：`{{活动起止日期}}`（建议 7 天打卡期 + 3 天评奖期）
- 参与门槛：拥有 PICO Space Pro（PICO OS 6）并安装云息；获取方式 `{{PICO 商店链接}}` 或 `{{Vibe Lab 页面链接}}`；代码与物料公开仓库 https://github.com/Boulea7/cloudbreath-xr
- 打卡口径（与 App 一致）：练习自然完成或提前「结束并记录」都会写入记录；活跃时长 ≥ 60 秒才点亮月历当天格子；建议每天一次、每次 3–10 分钟，节律任选（新手推荐默认共振或 3 分钟方块）。
- 参与方式：
  1. 每天在云息完成至少 1 次练习；
  2. 截取「打卡日历」窗口（月历 / 连续天数 / 近 7 天趋势）或呼吸舞台画面；
  3. 在对应平台发布打卡内容，带主话题 #云息7天呼吸打卡# 并 @`{{官方社媒账号}}`；
  4. 文案使用下方 UGC 模板，写一句自己的真实练习感受；
  5. 连续打卡 7 天并发布 7 条（或按平台规则合并为 1 条合集）视为完成挑战。
- 奖励（占位，由 `{{发行主体}}` 确定并遵守平台活动规则）：`{{奖励设置}}`（例如完成奖 `{{奖品A}}`、优质笔记奖 `{{奖品B}}`、参与抽奖 `{{奖品C}}`；奖品、数量、开奖方式与免责声明由发行主体填写）。
- 合规与隐私：活动规则、开奖与领奖联系由 `{{发行主体}}` 以官方账号发布；收集领奖信息走平台官方私信或表单，不在评论区索取；截图如含头显系统界面，裁掉账号、通知等个人信息；活动文案不出现疗效承诺，不引导分享健康症状。

### 2. 官方主帖模板（B 站动态 / 小红书通用，【可直接发布】）

【可直接发布】
#云息7天呼吸打卡# 挑战开始，时间 {{活动起止日期}}！

玩法很简单：
1. 在 PICO Space Pro 上打开「云息 Cloudbreath」（获取：{{PICO 商店链接}}）；
2. 每天选一个节律或序列练 3–10 分钟——新手推荐默认的共振呼吸，或「快速重置」6 分钟序列；
3. 练完会自动打卡，打开「打卡日历」截一张你的月历或连续天数；
4. 发动态 / 笔记带话题 #云息7天呼吸打卡# 并 @{{官方社媒账号}}，用下面的模板写一句感受。

连续 7 天完成打卡的朋友，可参与 {{奖励设置}}。
不拼时长、不晒疗效，只记录一件小事：今天有没有给自己几分钟，跟着云把呼吸放慢。

云息是完全离线、无账号、零权限的开源呼吸练习应用（MIT）：
https://github.com/Boulea7/cloudbreath-xr
云息是呼吸练习工具，不是医疗设备，不提供诊断或治疗建议。

【事实依据】打卡与 60 秒规则：`README.md` 第 24–29、98 行；序列 / 时长：第 18、21 行；离线开源：第 31–32、177 行；免责口径：`docs/ROADSHOW.md` Q2。

### 3. 用户 UGC 打卡模板（官方帖内给出，降低参与门槛）

【可直接发布 · 模板】
Day {{1–7}} / 7｜#云息7天呼吸打卡#
今天用了【4-7-8 / 方块 / 共振 / 睡前放松 / 快速重置】，练习 {{3/5/8/6/10}} 分钟。
云团在【吸气 / 屏息 / 呼气】时变大变小，我注意到自己的呼吸也跟着慢了一点。
一句话感受：{{今天的真实状态，例如：下班后的几分钟安静 / 午休前的重置}}
配图：我的云息打卡日历截图（第 X 天，连续 {{n}} 天）。
@{{官方社媒账号}}

> 引导要点：模板只问「练习选择 + 一句感受」，不设睡眠 / 情绪改善类填空题；官方评论区可补充「感受因人而异，练习本身没有标准答案」。

### 4. 平台适配与运营节奏

- B 站：官方发动态主帖 + 第六节 30 秒视频作为活动说明视频；合作 UP 主 / 转发时提供统一素材包（`store/` 六张详情图 + 海报 + 分镜脚本），要求标注开源作品与仓库链接。
- 小红书：主笔记用第四节笔记 A 改写为挑战帖（标题加「7 天打卡」），评论区置顶 UGC 模板；每天到参与者笔记下互动（不承诺奖励以外的资源）。
- X：海外可使用标签 `#Cloudbreath7Day`，规则帖链接仓库与第五节英文帖；奖励与参与方式按当地平台规则由 `{{发行主体}}` 补充（待核：X 活动 / 抽奖规则）。
- 节奏建议：D0 发主帖 + 视频；D1–D6 每天转发 / 点评 1–2 条优质 UGC（经作者同意）；D7 晒打卡合集与开奖；D8–D10 开奖公示与复盘（参与人数、UGC 数等数据须真实统计，不编造）。

---

## 九、发布前检查清单

- [ ] 所有 `{{...}}` 占位符均已替换为真实信息：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（商店托管政策页；仓库内已有中文隐私政策 `PRIVACY.md`，公开 URL https://github.com/Boulea7/cloudbreath-xr/blob/main/PRIVACY.md ，2026-12-04 实测 HTTP 200）、`{{PICO 商店链接}}`、`{{Vibe Lab 页面链接}}`、`{{官方社媒账号}}`、`{{活动名称}}`、活动日期与奖励。
- [ ] 健康表述全文过一遍：无「治疗 / 治愈 / 根治 / 疗效 / 医疗级 / 改善失眠 / 缓解焦虑症」等暗示；保留「练习工具，非医疗设备」声明。
- [ ] 无第三方游戏 / 影视 IP 名称、角色、美术；未点名或对比其他呼吸 App / 头显产品（PICO 为目标平台官方名称，属说明性使用）。
- [ ] 无个人信息（姓名、手机号、邮箱、住址）、IP 地址、设备序列号、内部群名 / 人名；GitHub 仓库 URL 为项目公开地址，可保留。
- [ ] 链接逐一打开核验；仓库 URL 与 `/Users/ln/Developer/Personal/cloudbreath-xr/vibelab.yaml` 第 63 行 `build.repo_url` 一致。
- [ ] 配图来自 `cloudbreath-xr/store/` 已核验物料；若用真机录屏 / 截图，须由使用者在 PICO Space Pro 上录制（本任务不运行 adb），并替换分镜表素材。
- [ ] 各平台字数 / 封面尺寸 / 话题数量以发布页当期规则复核（本包未抓取平台官方规则页，相关数值标「待核」）。
- [ ] 活动奖励、抽奖规则、开奖与领奖信息收集方式经 `{{发行主体}}` 确认，符合各平台活动规则。
- [ ] 发布后记录各帖 URL、发布时间与真实数据到看板；本文件不编造播放 / 互动数字。

## 十、评论区高频问题统一口径（精简自 `docs/ROADSHOW.md` 第 82–106 行）

- 「能治失眠 / 焦虑吗？」——云息是呼吸练习工具，不是医疗设备，不提供诊断或治疗建议；它提供三种常见放松呼吸节律和安静的练习环境，感受因人而异；如有呼吸或睡眠相关健康问题，请咨询专业人士。（ROADSHOW Q2）
- 「要联网 / 注册吗？」——不需要。Manifest 不声明任何权限，没有 INTERNET；无账号、无统计 / 广告 SDK；数据只在头显本机，可在设置中清空或卸载清除。（Q5、`PRIVACY.md`）
- 「支持什么设备？」——面向 PICO Space Pro / PICO OS 6，基于 PICO Spatial SDK 6.3.4；当前仅构建 arm64-v8a；其他 PICO 机型兼容性未验证（待核：是否有其他设备实测记录）。（Q8）
- 「怎么操作？」——注视云团捏合，或手柄射线扳机，或键盘 Space 开始 / 暂停、1/2/3 选节律、C 开日历、S 开设置；焦点在控件上时 Tab + Enter 激活。（ROADSHOW §2.2 / §2.3）
- 「截图是真界面还是效果图？」——商店海报与详情图由 Roborazzi/Robolectric 在 JVM 上渲染的真实 Compose 界面合成，与真机同一套 Compose 树、颜色、圆角与文案令牌；真机截图补拍尚未完成，不夸大为真机拍摄。（`store/README.md` 第 4–11、178–194 行；Q7）
- 「开源吗？」——代码 MIT，仓库 https://github.com/Boulea7/cloudbreath-xr ；音景为 CC0-1.0 并在 `ASSET_CREDITS.md` 逐条署名；问题反馈 https://github.com/Boulea7/cloudbreath-xr/issues 。
- 「和手机呼吸 App 有什么不同？」——节律驱动原创空间云团的逐毫秒相位、独立打卡窗口与实时伴侣条、头显内注视 / 手柄 / 键盘三通道操作、完全离线零权限；同时诚实说明当前是平面窗口空间 UI，不是全体积 3D 云。（Q1）

## 十一、来源索引与待核项

**本机来源（2026-12-04 读取核对）**
- `/Users/ln/Developer/Personal/cloudbreath-xr/README.md`：产品功能、隐私与数据、测试、商店物料、许可与素材署名。
- `/Users/ln/Developer/Personal/cloudbreath-xr/docs/ROADSHOW.md`：三分钟分镜、15 步头显手册、评分维度对照、8 个评委问答与已知局限。
- `/Users/ln/Developer/Personal/cloudbreath-xr/store/README.md`：物料规格、截图与海报管线、真实 Compose 渲染说明、品牌色与字体。
- `/Users/ln/Developer/Personal/cloudbreath-xr/PRIVACY.md`、`/Users/ln/Developer/Personal/cloudbreath-xr/vibelab.yaml`：隐私口径、版本与仓库地址。
- `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/research/claude-sweep/cn-social.md`：PICO Space Pro 首发期平台舆情与内容场域背景（调研窗口 2026-12-04）。
- 看板内同项目既有文档：`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/submission/cloudbreath-xr.md`、`/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/store-kit/privacy/cloudbreath-xr.md`（占位符与合规口径先例）。

**公开网页（2026-12-04 实测）**
- https://github.com/Boulea7/cloudbreath-xr ：仓库首页 HTTP 200；本机 `git remote -v` 一致，默认分支 `main`，本地 HEAD `ece59be049d438b85cf638478e88f02bf7c7ff83`（提交日期 2026-12-04）。
- https://github.com/Boulea7/cloudbreath-xr/blob/main/PRIVACY.md ：HTTP 200。
- https://github.com/Boulea7/cloudbreath-xr/issues ：地址见 `PRIVACY.md` 第 8、91 行。

**待核 / 需发布者补充**
1. 云息在 PICO 商店 / Vibe Lab 的实际上架状态与链接：本包只确认参赛物料与清单齐备、`vibelab_check.py` 0 FAIL（依据 `docs/ROADSHOW.md` 第 79 行），未核实商店已上线。
2. 各平台官方账号（B 站 / 小红书 / X / 抖音）名称与主页 URL：本包不编造账号，统一用 `{{官方社媒账号}}`。
3. `{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`（商店托管政策页）、`{{活动起止日期}}`、`{{奖励设置}}`。
4. B 站动态 / 小红书 / X 的当期字数上限、封面尺寸与话题规则：本包未抓取平台官方规则页；英文帖已按原始字符 ≤ 280 自测。
5. 真机录屏与真机截图：`README.md` 第 67–76 行列出 5 张 `docs/screenshots/` 待补拍项；补拍前视频画面应标注为真实 Compose 界面渲染。
6. 挑战活动在各平台的抽奖 / 活动合规规则，需由发行主体按当期平台规则确认。

> 边界声明：本文件仅写入指定输出路径 `/Users/ln/Developer/Personal/pico-space-pro-kit-claude/docs/marketing/posts/cloudbreath-xr.md`；未修改来源仓库或看板仓库的其他文件，未运行 adb，未执行推送或删除操作。
