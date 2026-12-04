# 云息 Cloudbreath · 社媒与短视频内容包

> 任务：为「云息 Cloudbreath」（PICO Space Pro / PICO OS 6 空间呼吸练习应用）撰写 B 站动态、小红书笔记、X 英文帖、30 秒短视频分镜表、封面文案与打卡挑战玩法帖模板。
> 事实核对日期：2026-12-04。产品事实全部来自来源仓库 `/Users/ln/Developer/Personal/cloudbreath-xr` 的 `README.md`、`docs/ROADSHOW.md`、`store/README.md`（另核对 `PRIVACY.md`、`vibelab.yaml`）；公开仓库 https://github.com/Boulea7/cloudbreath-xr 首页与 `PRIVACY.md` 页面当日实测 HTTP 200。
> 用法：标注【可直接发布】的区块可复制后替换占位符；「事实依据」行供编辑核对，不随帖发布。
> 占位符：`{{发行主体}}`、`{{联系邮箱}}`、`{{隐私政策网址}}`、`{{PICO 商店链接}}`、`{{Vibe Lab 页面链接}}`、`{{官方社媒账号}}`、`{{活动起止日期}}`、`{{奖励设置}}`。
> 合规口径：健康表述只描述练习节奏与放松体验，不暗示治疗或疗效；不出现第三方游戏/影视 IP 的名称、角色与美术；不含姓名、手机号、邮箱、住址、IP、设备序列号等个人信息；PICO 等平台官方名称仅作目标平台说明性使用。

## 一、产品事实卡（写稿唯一事实口径）

- 定位：完全离线的 PICO 空间呼吸练习应用，Kotlin + PICO Spatial SDK 6.3.4 Spatial Compose 开发；代码 MIT 开源（Copyright (c) 2026 Boulea7）。（依据：`cloudbreath-xr/README.md` 第 1–4、177 行；`docs/ROADSHOW.md` 第 5 行）
- 核心画面：主窗口中央一朵原创 Canvas 绘制的发光柔白云团，随呼吸节律缩放与明暗变化；云形变是纯 Kotlin 时间线逐毫秒计算的相位帧函数，暂停冻结不跳变。（依据：`README.md` 第 13–18 行；`docs/ROADSHOW.md` 第 15 行、Q1）
- 三种节律（均为常见放松呼吸练习参数；云息是练习工具，不是医疗设备）：4-7-8 吸 4s/屏 7s/呼 8s（周期 19s）；方块呼吸吸/屏/呼/屏各 4s（周期 16s）；共振呼吸吸 5.5s/呼 5.4s（周期 10.9s，约 5.5 次/分，默认模式）。（依据：`README.md` 第 15–17 行；`docs/ROADSHOW.md` Q2）
- 两个无语音练习序列：「睡前放松」= 共振 3 分钟 → 4-7-8 5 分钟（共 8 分钟）；「快速重置」= 方块 3 分钟 → 4-7-8 3 分钟（共 6 分钟）；按累计时间的半开分段边界自动切换节律，舞台底部显示「序列 i/n · 当前节律」胶囊，打卡记录携带 programId，「再来一次」重放同一序列。（依据：`README.md` 第 18 行）
- 练习配置：节律提示文字与倒计时、可选轻柔钟声、三套可混音 CC0 音景（雨 / 森林鸟鸣 / 风，独立开关与音量）、3/5/10 分钟计时（默认 5 分钟）。（依据：`README.md` 第 20–23 行；`store/README.md` 第 79–83 行物料映射）
- 交互：注视云团 + 捏合开始/暂停；等价支持手柄射线扳机、Space/Enter、数字键 1/2/3（分别选 4-7-8/方块/共振）、C 开日历、S 开设置、Esc 走返回链；所有可点区域 ≥ 60dp。（依据：`README.md` 第 21–22、92–102 行；`docs/ROADSHOW.md` §2.3）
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

> 英文事实口径与中文稿一致；单帖按 X 常见 280 字符以内撰写（发布前用发布页计数器复核，平台字符规则以当期为准，待核）。链接统一使用已核验的公开仓库；商店链接待 `{{PICO 商店链接}}` 确定后替换。

### Post 1 · Launch（单帖）

【可直接发布】
Meet Cloudbreath — a fully offline breathing app for PICO Space Pro (PICO OS 6).

An original Canvas-drawn soft-white cloud breathes with you, driven millisecond-by-millisecond by real rhythm math:
- 4-7-8 (4s in, 7s hold, 8s out)
- Box breathing (4-4-4-4)
- Resonant (~5.5 breaths/min, default)

No account. No INTERNET permission. No tracking. MIT open source.
https://github.com/Boulea7/cloudbreath-xr
#PICO #PICOSpacePro #XR #Breathing #OpenSource

【事实依据】定位与平台：`README.md` 第 1–4 行；节律参数：第 15–17 行；离线零权限：第 31–32、160–162 行；MIT：第 177 行；仓库 URL 2026-12-04 实测 HTTP 200。

### Post 2 · Sequences & soundscapes（单帖）

【可直接发布】
Cloudbreath is built for short, repeatable sessions in a headset:

- Two voice-free sequences: Wind-down (resonant 3 min then 4-7-8 5 min, 8 min total) and Quick reset (box 3 min then 4-7-8 3 min, 6 min), auto-switching at segment boundaries.
- 3/5/10-minute timers, a gentle phase chime, and three mixable CC0 soundscapes: rain, forest birds, wind.
- Gaze + pinch the cloud, controller trigger, or keyboard (Space / 1-2-3 / C / S).

https://github.com/Boulea7/cloudbreath-xr
#PICO #Breathwork #SpatialComputing #IndieDev

【事实依据】序列：`README.md` 第 18 行；音景与计时：第 20–23 行；输入：第 21–22 行、`docs/ROADSHOW.md` §2.3。健康口径：仅使用 breathing / relaxation practice 表述，不出现治疗类词汇（依据 `docs/ROADSHOW.md` Q2）。

### Post 3 · Journal & multi-window（单帖）

【可直接发布】
After every session Cloudbreath auto-checks in. A second 760x980dp window shows a five-tier monthly calendar, streak days, cumulative minutes, a 7-day trend, and a live companion bar mirroring the inhale/hold/exhale phase and countdown from the same state source as the main stage.

Journal data stays in app-private storage with atomic writes and a .bak backup.

https://github.com/Boulea7/cloudbreath-xr
#PICO #XR #PrivacyFirst #Kotlin

【事实依据】第二窗口与伴侣条：`README.md` 第 24–29、87 行；共享状态：`docs/ROADSHOW.md` Q3；存储：`README.md` 第 32–33、166–168 行。

### Thread · Launch thread（5 楼，按顺序发布）

1/5 【可直接发布】
Shipped Cloudbreath: a completely offline spatial breathing app for PICO Space Pro. An original Canvas-drawn cloud expands and fades with three verified breathing rhythms — the cloud is a pure function of a millisecond-precision Kotlin timeline. MIT repo: https://github.com/Boulea7/cloudbreath-xr

2/5
Offline by design: the manifest declares zero uses-permissions, so without INTERNET no network request is possible. No accounts, no analytics, no ad SDKs. Settings live in SharedPreferences; check-ins go to a private journal.json with atomic writes, a .bak backup and corruption recovery.
https://github.com/Boulea7/cloudbreath-xr/blob/main/PRIVACY.md

3/5
The practice loop: pick 4-7-8, Box or Resonant (default ~5.5 breaths/min), or run one of two voice-free sequences — Wind-down 8 min and Quick reset 6 min — that switch rhythms automatically. Optional phase chime and three mixable CC0 soundscapes: rain, forest birds, wind.

4/5
The journal is its own window: a five-tier calendar with bold checkmarks and today marker, 7-day trend, streaks and totals, plus a slim live companion bar mirroring phase, seconds and progress from the same controller. 125 tests pass (114 JVM + 11 Roborazzi/Robolectric real-Compose screenshot tests); store images are composites of those real renders.

5/5
Honest limits: planar Spatial Compose windows rather than full-volume 3D yet; arm64-v8a only; validated on PICO OS 6 with Spatial SDK 6.3.4; no cloud sync or social. It is a practice tool, not a medical device. Built for PICO Space Program / Vibe Lab. Issues welcome: https://github.com/Boulea7/cloudbreath-xr/issues

【事实依据】线程各楼分别对应 `README.md` 核心亮点 / 隐私与数据 / 工程结构、`docs/ROADSHOW.md` Q2、Q7、Q8、`store/README.md`；PRIVACY.md blob URL 2026-12-04 实测 HTTP 200。

> 发布备注：X 帖不与任何第三方头显或呼吸应用做对比、不点名；Post 1 配图用 `store/poster-2560x1440.jpg`（16:9），Thread 第 4 楼配 `detail-3.jpg` 与 `detail-6.jpg`。若 `{{官方社媒账号}}` 已有 X 账号，发布后用该账号回复并置顶仓库链接。
