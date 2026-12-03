# PICO 内置创作平台与创作者渠道全景：Vibe Lab / PICO Story / Avatar / WebXR / 社区激励 / 赛事与运营排期

> 调研与整理日期：**2026-12-04（北京时间）**。本文是 `docs/research/claude-sweep/` 系列的创作者平台专篇，回答三件事：① PICO Space Pro / PICO OS 6 自带的各创作平台与外围渠道的事实（格式、发布流程、审核、互动与排行、收益、比赛关系，均附来源）；② 我们自己多代理开发与交件准备中已经验证的经验和踩坑；③ 从 96 个作品点子去重、按「star 潜力 × 获奖潜力 ÷ 工作量」排序的前 25 个作品清单，以及第一批立即制作的 8 个作品和发布运营 SOP。
>
> 证据分级：**【官方】** 官方文档/页面/协议/规则 PDF/官方 APK 静态核验；**【平台数据】** GitHub API、B 站 API、BBS 公开接口等可复核数据；**【社区】** 论坛/社媒/视频评论区口径（标注为待复核）。与本篇互补的同系列文档：[`pico-contests.md`](./pico-contests.md)（赛事规则与评分细则）、[`monetization.md`](./monetization.md)（商店分成与收入路线）、[`cn-social.md`](./cn-social.md)（中文社区与首发舆情）、[`bili-space-pro.md`](./bili-space-pro.md)（B 站视频库与选题空位）、[`pico-dev-account.md`](./pico-dev-account.md)（账号、主体与 Avatar 平台）、[`pico-official-dev.md`](./pico-official-dev.md)（官方开发文档梳理），以及上一级的 [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) 与 [`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)。
>
> 口径提醒：本文面向公开仓库，只写公开事实与我们自己的工程经验；账号登录、报名、条款接受、收款与雇主合规等动作一律由本人完成，文中不包含任何凭据或内部资料。

---

## 0. 结论速览

1. **「PICO 自带软件创作」其实是两条完全不同的生产线，必须分开运营**：
   - **PICO Vibe Lab**（头显内 App 包名 `com.picovr.vibelab`，本机实测 v2.0.3）是**可交互空间应用**的社区与极速分发通道：提交 GitHub 源码 + 完整 Commit，平台云打包（Android Spatial/Unity）+ 人工审核，作品在头显内被搜索、**加 Star**、一键获取。它**免费、无分成**，Star 是上线仅两周的早期社区唯一硬社交货币；获奖作品强制在 Vibe Lab 真实发布。
   - **PICO Story**（头显内桌面名「Story」，包名 `com.ss.android.dreams`，实测 v1.0.3；电脑/网页端为 **PICO Story Studio**，[story.picoxr.com](https://story.picoxr.com/)）是基于 **Seedance Space** 的 **AI 180° 双目沉浸视频创作 + 内容社区**：一句话/参考图/透视实拍生成可走入的沉浸世界，发布后**自动同步 PICO TV、可一键授权发抖音**，互动指标是点赞、收藏、**做同款（模板使用）**、关注。**站内没有创作者分成或 Star 机制**，收益要走 PICO TV 内容池、抖音/B 站播放激励、BBS 现金活动和 PICO 视频创作者计划。
2. **当前确定性最高的现金动作不是比赛也不是商店，而是 PICO 社区两条内容活动**：月度社区帖子激励（抖音钱包 ¥10 保底/稿、月限 2 次 + 抖音/B 站/小红书/视频号四平台 30 日播放阶梯 ¥30–5000/平台，每月 1–7 日申报）和 **Space Pro 花样开箱创作活动第 1 期**（≥3 分钟 Space Pro 实拍视频，¥100 保底 + 加精 ¥200 + 四平台阶梯，官方示例单稿最高 ¥6800；**投稿 2027-01-04 12:00 截止**，数据截图 2027-02-03 12:00）。
3. **最大的奖项窗口是中国区 PICO Space Program 2026：报名与交件均于 2026-12-19 09:00（北京时间）截止，距今 15 天**；奖金池 ¥462,400+，最佳 Spatial 两组各 ¥60,000 + Space Pro，跨赛道最佳创意 5 组各 ¥10,000（学生优先）；允许同一团队提交多件不同作品。我们已有 GazeDrop 等四个成型公开仓和齐备物料，**差距不在作品数量，而在「单应用仓推送 + 本人登录提交 + 同版 30 分钟 soak + <3 分钟真实实录」**。
4. **我们的现状（2026-12-04 用 `gh`/GitHub API 实测）**：`Boulea7/gazedrop-xr`、`Boulea7/netsight-mr`、`Boulea7/holovoice-xr`、`Boulea7/neon-coaster-xr` 四个仓均为 **PUBLIC、0 Star**，最后推送在 2026-12-03 晚间（UTC，即北京时间 12-04 凌晨）；七款应用的 `vibelab.yaml` 曾全部通过 schema 自审；GazeDrop 单应用导出提交已用 JDK17 + Gradle 8.13 + AGP 8.13.2 本地构建通过，但**单应用仓尚未推送到平台可读取的 GitHub 地址，也没有任何登录、云打包、审核或上架回执**。
5. **96 个点子去重归并为 34 个候选后，按 `P = Star潜力(S,1–5) × 获奖/激励对齐(A,1–5) ÷ 工作量档(W,1–5)` 排序的前 25 名见第 3 节**。第一批立即制作的 8 个作品（第 3.3 节）覆盖「1 个 Workflow 模板仓 + 4 件 Vibe Lab 参赛/收星应用 + 2 条 Story 内容/模板线 + 1 支活动视频」，与已就绪的 GazeDrop 提交（Wave 0）共同构成 12 月冲刺组合。
6. **变现路径的完整漏斗**：Vibe Lab/Story/B 站内容攒 Star、粉丝与社会证明 → Space Program 奖金与官方陪跑资源 → PICO Store / Early Access 付费买断与 IAP（个人开发者 2025-04 起可自助付费分发，分成比例协议逐单披露，规划按开发者侧约 70% 量级假设）→ PICO 视频创作者计划与 B2B/企业项目。Vibe Lab 和 Story 本身都不是收银台。

---

## 1. 各内置创作平台与渠道事实卡

### 1.1 PICO Vibe Lab：空间作品社区 + 创作者极速分发通道

**定位与时间线（官方文档 + 真机 APK 核验）**

- 官方开发者博客《从安装、开发、调试到分发至 Vibe Lab，全程用自然语言》（2026-11-19 创建、11-20 更新）定义：「Vibe Lab 是 PICO 头显里的空间作品社区：创作者在这里发布可体验的空间作品，用户在头显里发现和体验这些创意。作品不必先成为完整的商业产品，一个规模不大、但创意成立的作品，通过内容审核，就可以在这里发布。」并明确大赛提交的作品会沉淀到 Vibe Lab。【官方】[博客](https://developer-cn.picoxr.com/blog/vibelab-ai-workflow/)
- 分发落地页定位句：「PICO 面向 AI / Vibe Coding 创作者打造的作品分发与个人成长官方阵地」「**作品在 Vibe Lab 即刻被看见，应用在 PICO Store 即刻可变现**」；极速上架卡片写明「无需组织认证即可提交，审核快速，作品 24 小时内与用户见面」。【官方】[中国分发页](https://developer-cn.picoxr.com/distribute/) · [英文分发页](https://developer.picoxr.com/distribute/)
- 时间线：头显客户端 `com.picovr.vibelab` 2026-11-07 已随量产镜像装机（`firstInstallTime`）→ 2026-11-19 PICO CLI 0.7.0 博客首次系统介绍上传 → 2026-11-25 Space Program 作品提交通道开放 → 2026-12-02 Space Pro 发布、分发页 Vibe Lab 区块上线 → 2026-12-03 客户端更新至 **2.0.3（versionCode 20003，minSdk 29/targetSdk 35，arm64-v8a）**。我们在已连接的零售 Space Pro（PICO OS 6.3.0 / Android 16 / SDK 36）上只读 `dumpsys` 并 `adb pull`  APK 静态核验了上述版本与字符串。【官方/平台数据】
- 三种可见形态：① Web 创作者后台 [developer-cn.picoxr.com/vibelab/myapp](https://developer-cn.picoxr.com/vibelab/myapp)（未登录访问 `/api/vibelab/list` 返回 `10006 please login first`）；② 头显内 Vibe Lab App（启动 Activity `.platform.VibeLabLaunchActivity`）；③ 开发者官网首页「开发者作品/应用画廊」区块，本次解析到 **30 个真实在架作品**（`developerItems.top` 15 + `bottom` 15），海报 CDN 实测可访问。服务端 API 位于 `vibelab.picoxr.com/api/vibelab/v1/...`，直接请求搜索接口返回 `403 signature verification failed: missing_sign`，说明有签名校验。【官方/平台数据】

**谁能发布、什么区域**

- 只需 **PICO 开发者账号**（中国区用手机号注册，手机号用于网络实名制），**个人无需组织（企业）认证**；账号免费。要在 PICO Store 正式上架/收费才需要创建组织并完成主体认证（个人凭身份证约 1 个工作日）。【官方】[发布指南](https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/) · [分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [开发者协议](https://developer-cn.picoxr.com/agreement/)
- **当前可提交通道固定为中国大陆**：指南标题即《PICO Vibe Lab 平台作品发布指南（中国大陆用户）》，表单发布地区固定「中国大陆」；工具链分区上中国区 CLI 为 `pico-release-cli-cn`，美国区暂不可用。英文营销页讲全球受众，但实际提交入口/CLI 目前只有国区。【官方】[发布指南英文同名页](https://developer.picoxr.com/document/distribute/upload-to-vibelab/)
- 用户侧有年龄与地区拦截文案（APK 资源 `vibelab_client_admission_age_blocked_message`）并集成 PICO 账号实名/防沉迷与家长控制 Provider；赛事规则要求参赛者年满 18 周岁。

**作品格式与两条提交路线**

路线 A：**网页表单 + 平台云打包**（我们 GazeDrop 选定的路径，官方指南已本地存档核对）。硬规则：

- 只接受 **GitHub 仓库地址 + 完整 40 位 Commit ID**（`git rev-parse HEAD`），**不接受直接上传 APK**；一个仓库只放一个应用、**仓库根就是工程根**、只有一个 Application module、产物仅 APK（不支持 AAB/Split）；私有库给平台配仓库级只读 Deploy Key。
- Android Spatial 云构建口径：**Gradle wrapper 8.13、AGP 8.13.x、compileSdk/targetSdk 35 或 36、minSdk ≤ 35、云端 JDK 17**（Java/Kotlin target 不高于 17）；依赖必须来自公开 Maven（PICO SDK 坐标在 `https://artifact.bytedance.com/repository/Volcengine`），禁止 `mavenLocal()` 与私有凭据；**云构建过程不能调用 Node**（网页/前端产物必须先构建好入库）；不得提交 `local.properties`、密钥、release 签名配置——**APK 由 Vibe Lab 统一签名**；单文件 < 100 MB（50 MB 起警告）；建议 16 KB ELF 页对齐。
- **仅 Android Spatial 与 Unity 走自动云打包 + 人工审核**；UE/Godot/其他技术栈仅人工审核，官方建议在 GitHub README 写清安装包获取方式。自动审核失败可在作品详情看错误日志，官方甚至建议把日志直接丢给 AI Agent 定位。

来源：[Vibe Lab 发布指南](https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/) · [云打包要求](https://developer-cn.picoxr.com/document/distribute/pico-vibelab-requirements/)

路线 B：**`pico-release-cli-cn` 命令行极速通道**（我们在前期调研中梳理了工作流，但本机当前 shell 未安装该 CLI，两段代理记录中也没有任何执行/登录记录）：

```bash
# 先解析当前区域真实可执行名（pico-cli 1.0.0 曾在 mise node 环境中可用）
pico-cli tool list --format json          # 中国区为 pico-release-cli-cn，美国区暂不可用
pico-release-cli-cn init --json           # 生成 vibelab.yaml（或 --from-app <id>）
# 推送单应用源码到 GitHub（私库配 Deploy Key；单文件 <100MB）
pico-release-cli-cn add --json            # 申请云端草稿 app.id 并回写清单
pico-release-cli-cn commit --json         # 同步 release APK/元数据/宣传图，自动区分资料/版本更新
pico-release-cli-cn push --wait --interval 10s --timeout 30m --json
pico-release-cli-cn state <APP_ID> --json # 轮询审核状态
```

`vibelab.yaml` 顶层为 `app` / `version` / `build`（部分加 `spatial`）。我们实测最全的字段组合（来自 `netsight-mr` 与 `gazedrop-xr` 的清单）：`app.name/slogan/description/tags`（标签用平台字典键如 `vibelab_server_vibe_app_tag_productivity`）、`category: application | Games`、`icon/landscape/detail_images/videos/languages`；`version.name/notes`；`build.repo_url/repo_visibility/tech_stack(android_spatial|unity|ue|godot|webxr_android_hybrid|other)/ai_tool/ai_model/working_dir/command/apk_path/abi/min_sdk/compile_sdk/target_sdk/page_size_kb/features/teammates`；`spatial.sdk: "com.pico.spatial:bom:6.3.4"`、容器 `id/form(planar|stage)`、`icon_spec: PXRC-Package-R1001`、`experimental_api: true`。

**表单字段硬规格（填表前对照）**

| 字段 | 硬规格 |
| --- | --- |
| 作品名 | ≤ 50 字符 |
| 一句话简介 | ≤ 80 字符 |
| 应用简介 / 版本说明 | 各 ≤ 1000 字符；Markdown 仅支持 H1–H3、加粗、列表、链接、代码块 |
| 内容标签 | 最多 10 个；默认字典：办公效率 / 实用工具 / 教育学习 / 社交生活 / 影音娱乐 / 策略 / 角色扮演 / 休闲益智 / 动作射击 / 竞技娱乐；可自定义，每个 ≤ 10 字符 |
| 图标 | 1024×1024 JPG、≤ 4 MB，选填（包内另需 PXRC-Package-R1001 三层立体图标） |
| 宽海报 | **2560×1440 JPG、≤ 5 MB，必填** |
| 方海报 | 1024×1024 JPG、≤ 5 MB（赛事要求，建议同备） |
| 详情截图 | 1–7 张、2560×1440、≤ 5 MB，必填 |
| 详情视频 | 最多 3 个 MP4、≤ 500 MB、1080p 或 1440p（选填但强烈建议） |
| AI IDE / 主要 AI 模型 | **必填单选 + 必填文本，且面向用户展示**：Claude Code / Codex CLI / Cursor / Trae CLI / GitHub Copilot / 其他；按该作品真实生产工具填写 |
| 特性标签 | 至少 1 项：体感追踪 / 手势追踪 / 视线追踪 / 表情模拟 / Avatar / 混合现实 / 混合现实捕捉 / 支持手柄 / 不支持 |
| 队友 | 最多 3 个 |

**审核状态机与回执**：草稿 → 审核中 → 审核拒绝（作品详情可见错误日志，修复后可重新提交）/ 在架（展示版本名）/ 已下架；结果走站内信。**「我的作品」列表出现「已上架」+ 头显内详情页可打开，才是上架回执**；本地任何构建成功都不等于提交成功。

**互动、Star 与排行（真机 APK 字符串核验）**

- 头显 App 内有「推荐 / 全部 / 搜索」发现路径；作品详情包含 Star 计数、加星/取消（资源键 `vibelab_app_detail_star_count`、`star_state_liked`）与「我的收藏」列表（`profile_starred_empty`）；用户点「获取」后走云端构建 → 下载 → 安装。
- 官网首页画廊是**编辑精选位**（本次 30 个在架作品以音乐/传统文化/解谜/小游戏为主：编钟乐坊、风铃重响、黄昏琴村、双偶、SpatialBeats、捏糖人、皮影灯谜、万圣守糖夜、猫咪密室、机械攻心、鲅鱼攻城、MR 战三国、奥术飞盘、空间数独、ShowMe3D、Tripo craft、UnWind、Aquarium 等；高产作者如 damaobu、老豆、davidliuzhibo、yangel、远方已占据民俗文化小品赛道）。
- 平台未公开 Star 排行榜 API 或排序公式；可合理判断 Star/获取/收藏与编辑推荐、搜索排序正相关（运营常识，非官方承诺）。**Star 是早期社区唯一可跨作品比较的公开社交货币，也是我们所有外部视频引流的落点**。
- 官方创作者成长体系为「五维评分 + 作品陪跑 + 分层资源（曝光 / 荣誉 / 奖励 / 技术支持 / 新品体验）+ Discord / Mentor / Tier」。

**收益与比赛关系**

- Vibe Lab 本身**免费、无付费、无分成、无广告**；官方明确的商业化导流是 PICO Store / Early Access（见 1.7）。
- 与 Space Program 强绑定：赛规要求**获奖者必须以真实信息注册 Vibe Lab 并发布获奖作品、保持可下载、配合标注**；未按期发布或擅自删除/下架/隐藏的，PICO 有权要求 15 个工作日内全额退还奖金。赛事素材规格与 Vibe Lab 一致并额外要求 1:1 方海报；参赛作品在 Vibe Lab 简介首行加 `【PICO Space Program 参赛作品】` 标识；赛事报名手机号与 PICO 开发者账号需匹配。【官方】[中国赛规 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf) · [赛事官网](https://spaceprogram-cn.picoxr.com/)

### 1.2 PICO Story / Story Studio：AI 沉浸视频创作与内容社区

**产品矩阵（真机 + 官网 bundle + 协议三重核验）**

- **头显应用 PICO Story**：桌面启动器显示名就叫「Story」，包名 `com.ss.android.dreams`，`versionName=1.0.3`（versionCode 10306，minSdk/targetSdk 35），2026-11-07 随系统镜像首装、2026-12-04 凌晨经系统更新通道更新；启动 Activity `com.ss.android.dreams/.platform.LaunchActivity`；申请权限含录音、读媒体、`com.picovr.permission.EYE_TRACKING`、PICO/豆包矩阵账号读取等；APK 内 `aapt2 badging` 标签为 `Story`。《PICO Story 用户服务协议》2026-12-02 生效，运营主体为海南创见未来科技有限公司，协议定义 PICO Story 包括客户端与官方网站 **story.picoxr.com**。【官方】
- **电脑/网页端 PICO Story Studio**：[story.picoxr.com](https://story.picoxr.com/) 为 React 应用（监控 bid `immersive_studio_web`），主 bundle 路由含 `/canvas`（无限画布/节点系统）、`/conversation`（AI 对话创作）、`/library`、`/tools/2d-to-3d`、`/tools/super-resolution`；API 含 `/pico_creation/v1/story_tree/*`（故事树/分支/续写）、`/creation/add_album_draft`、`/creation/add_episode_draft`、`/creation/episode_release`（专辑/分集发布）、`/creation/v1/workflow_templates/publish`（发布工作流模板）、`/creation/aigc/template/list|use`（AIGC 模板）。发布会口径：Story Studio 面向专业创作者，提供无限画布、节点系统和团队实时协作。【官方】[Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro) · [发布会 B 站直播](https://live.bilibili.com/22057116)
- **底层模型 Seedance Space**：字节 Seed 团队基于 Seedance 2.5 打造的「全球首个沉浸视频生成模型」，规格为 **180° 沉浸画幅、双目独立成像、中心 16K 级、FW-EAC 前向加权投影**（发布会口径最高单眼 8K / 双眼 16K）；官方产品页 slogan「用一句话，做一个可以走进去的世界」，主打「结合透视摄像头拍到的现实场景进行创作」「现实画面，变成全新世界」，并演示经典电影沉浸化、与明星合拍等能力。发布会公布发售当天提供 3000 分钟内容、之后每日新增约 60 分钟官方监制内容及用户创作。【官方】

**作品格式与创作组织**

- 产物是 **180° 双目立体沉浸视频（VR180 类）**，云端生成；高分辨率母版配合 FW-EAC 注视点投影供移动端解码；成片可下载到头显 `DCIM/Dreams` 并保存相册，下载档位受会员/创作点限制（文案「当前视频没有可下载档位」「该内容需要购买后才能下载」）。
- 创作入口能力（APK 字符串与 API 核验）：一句话提示词；参考图上传（`studio_vr_create_popup_reference_image`）；模板选择/使用；分辨率档位；语音输入；透视实拍改造；首尾帧；专辑/分集（album/episode）；故事树多分支与「续写/承接上一故事块」；互动模块（`/creation/update_interactive_modules`）；发布工作流模板与 AIGC 模板。
- 生成成本以**创作点**计：生成前显示「预计消耗 N 创作点」，失败自动返还；价目由服务端下发（`/creation/get_points_config`、`/creation/v1/commerce/subscription/page`），协议明确以产品页面提示为准。【社区】社区用户实测「一条 8K 视频要 5000 多积分，最高档会员一个月额度都紧张」，B 站笔吧评测室视频（[BV15Y1izxEHD](https://www.bilibili.com/video/BV15Y1izxEHD)，8.8 万播放）高赞评论也在问 Seedance 积分门槛与创作方法——**开工前必须用本人账号查价目并做点数预算，策略上一律低清草稿试错、定稿只出 1–2 条高规格母版**。

**发布、审核与分发（最关键的发现）**

- 头显内发布按钮为「发布故事」，可填作品描述（`description`）、标题、封面（`cover_url`）、可见性（`post_permission`）、模板 ID，调 `POST /pico_creation/v1/posts`；状态有「审核中」「已发布」「未通过审核」；审核拒绝原因分 6 类：违法、违背公序良俗、有害未成年人、自残、性内容、令人不适；**未通过审核的故事仅能设置为仅自己可见**。支持私密作品、我的作品/收藏网格、删除、下载、生成任务状态（排队/生成中/已生成/失败）。
- **发布即自动同步 PICO TV**：用户协议原文写明 PICO Story 是 PICO TV 的关联产品、为 PICO TV 提供 AI 生成内容，「你通过 PICO Story 发布的内容，会被同步分发至 PICO TV」；App 发布确认文案更直白：「故事发布后，将自动同步至 PICO TV」「%1$s 是 PICO TV 的内容子版本，你的作品都将同步发布至 PICO TV。发布即视为你同意作品同时在 PICO TV 和 %1$s 中展示。」
- **可一键发布到抖音**：APK 内含抖音开放平台 `https://open.douyin.com/api/douyin/v1/video/create_video/` 与授权链路，文案含「关联抖音账号」「抖音授权」「通过 PICO 账号绑定的手机号查找并关联抖音账号」。
- 站内互动：双列/单列 feed、点赞、收藏、分享（Android Share 面板）、**「拍同款」（App Function `immersive_studio.createSameStyle`，带模板/预填创作）**、关注与好友；另有 `immersive_studio.recommendDreams` 等推荐入口。
- 知识产权：协议约定用户对自己的输入、生成与发布内容保留知识产权（具体授权条款以协议全文为准）。

**收益机制与边界**：**未发现 Story/Story Studio 对创作者的站内分成、付费或 Star 机制**；模板被使用、作品被做同款带来的是账号涨粉与内容池权重。可衔接的收益通道是：① 抖音等外站播放与 PICO 社区月度现金激励（1.6）；② PICO TV 内容池与「本周上新」推荐；③ [PICO 视频创作者激励计划](https://developer-cn.picoxr.com/distribute/)（邮件 `creator@PICOXR.com`，长期收互动叙事/互动演出、6DoF/3DoF/VR180 内容，提供资金、设备、流量、发行与稳定收益，官方口径 20k+ 全景视频创作者、400+ 合作方）；④ PICO×DeoVR 类内容赛事；⑤ 用 Story 样片为 Vibe Lab 应用与 GitHub 仓导流。

**Vibe Lab 与 Story 的边界（不要混为一谈）**

| 维度 | PICO Vibe Lab | PICO Story / Story Studio |
| --- | --- | --- |
| 作品本质 | 可交互空间应用（Kotlin Spatial / Unity / UE / Godot / WebXR） | AI 生成的 180° 双目沉浸视频 / 分支剧集 / 工作流模板 |
| 生产方式 | 写代码 + 引擎 + 素材，GitHub 源码 | 提示词 + 参考图 + 节点画布 + 生成抽卡 + 剪辑 |
| 上架动作 | 源码仓库 + Commit，云打包 + 应用审核 | App/Studio 内发布故事，内容审核（6 类拒绝） |
| 用户互动 | Star、收藏、获取安装、评论 | 点赞、收藏、做同款/模板使用、关注、分享 |
| 分发外溢 | 头显 Vibe Lab App + 官网画廊 | 站内 feed + 自动同步 PICO TV + 一键抖音 |
| 直接收益 | 无（免费社区）；导流 Store 付费 | 无站内分成；走视频激励/社区现金/外站平台 |
| 赛事关系 | Space Program 应用赛道，获奖必须在架 | 内容类赛事/视频创作者计划；可做应用的宣传片与素材 |
| 我们的成熟度 | 4 仓 + 清单 + 物料 + GazeDrop 可提交 | 0 作品、0 模板；机制已静态核验，发布权限待本人账号实测 |

### 1.3 PICO Avatar 资产平台 / 形象中心

- 个人 PICO 账号即获得「个人创作空间」，用 **PICO Avatar Unity 上传工具**（要求 Unity ≥ 2022.3.62f3）提交标准人形骨架、表情 blendshape、动画集与配饰，审核后进入形象中心「发现」页被其他用户获取、穿戴，跨轻世界、社交、PICO TV 多人同看、Vibe Lab 社交类应用常驻。【官方】[Avatar 资产平台入门](https://developer-cn.picoxr.com/document/avatar-asset-platform/get-started-with-avatar-asset-platform/)
- Vibe Lab 表单特性标签把「Avatar」「表情模拟」列为可选项，Space Program 评分也奖励 Avatar/眼动等空间特性的真实运用。
- **未发现 Avatar 资产的付费/分成机制**；回报是使用量（每个穿戴者都是移动展示位）、官方精选与论坛曝光、达人有偿 UGC 群活动（筹备中）与后续付费装扮/IAP/联名的入场券。我们已有 Persona 项目的 Avatar/绑定积累和可商用素材库，适合做「整活宇宙」统一角色资产包（见第 3 节 A 类候选）。

### 1.4 WebXR / WebSpatial：零 APK 最快上线通道

- PICO OS 6 内置 Chromium M138 的 WebApp 运行时（`com.picoxr.webapp.runtime`），标准 WebXR 站点（`app.webmanifest` + HTTPS）可用 `pico-cli url launch --manifest-url <url>` 在真机一键启动，无需云打包与应用审核；可托管 GitHub Pages 或任意 HTTPS。
- 这是官方四条分发路径之一（ADB/`pico-cli` 侧载、WebSpatial 零 APK、Vibe Lab 极速通道、PICO Store/Early Access）；高质量站点可申请 WebXR/Showcase 目录收录，验证玩法后可用 `webxr_android_hybrid` 技术栈提交 Vibe Lab（我们的 Neon Coaster 已有该类 `vibelab.yaml` 先例）。
- 额外价值：**不受 Vibe Lab 中国大陆通道限制**，公开 GitHub 仓 + 在线 Demo 是全球开发者 Star 入口，也可作为 Devpost「No Headset Needed」 submissions 的形态之一。

### 1.5 轻世界 / 梦境世界 UGC 场景

- 头显内轻世界、梦境世界提供应用内创作工具，可搭悬浮场景、小剧场、MV、社交家园，无需写 APK；互动为站内赞/藏/评。本次调研实测该类 UGC 帖量级很小（单帖多为 1–28 赞），竞争极低；官方正在筹备达人有偿 UGC 群活动。
- 定位：**零开发成本验证内容/栏目与听众**（如「星空树洞电台」），把验证过的玩法再做成 Vibe Lab 原生 App 冲赛，形成渠道阶梯；不承担主要 Star/收入目标。

### 1.6 PICO 社区论坛（BBS）与现金激励活动

社区入口 [bbs.picoxr.com](https://bbs.picoxr.com/)（版块示例 [/category/152](https://bbs.picoxr.com/category/152)；PICO 视频分类 id `7075956436018135047`，约 3.5 万帖，官方账号「PICO视频」每周发「本周上新」）。以下两个 2026-12 正在执行的机制是**当前确定性最高的现金/流量动作**，规则来自官方活动帖与前期 BBS 公开接口核验；**活动帖固定 URL、指定版块与话题标签在发布前需用浏览器登录 BBS 按官方五步流程复核（见第 5 节待验证）**。

**A. PICO 社区帖子激励（月度新机制，长期循环）**

- 收稿范围：**必须与 PICO Space Pro 相关的原创视频**，并在 PICO 论坛同步发帖；外站覆盖抖音、B 站、小红书、微信视频号，四平台数据独立计算。
- 奖励：抖音钱包现金 **¥10 保底/稿（每月限 2 次）** + 按外站 **30 日播放量阶梯 ¥30–5000/平台**；论坛侧赞/藏/评与「加精」另有资源倾斜。
- 节奏：**每月 1–7 日提交上月数据截图**；需要自建数据归档表（平台、链接、发布日、30 日播放、截图路径）。

**B. Space Pro 花样开箱创作活动（第 1 期，限时）**

- 内容要求：**≥ 3 分钟开箱/初体验视频，必须配音 + 字幕，必须用 PICO Space Pro 拍摄**；按官方五步投稿：拍视频 → 带指定话题 → 在论坛指定版块发帖 → 至少同步 1 个社媒平台 → 提交活动表单。
- 奖励：投稿即 **¥100 保底**；论坛帖加精额外 **¥200**；四个社媒平台按 30 日播放量各给 **¥30–5000** 阶梯，官方给出的单稿奖励示例最高 **¥6800**。
- 截止：**投稿 2027-01-04 12:00（北京时间）**；**播放数据截图 2027-02-03 12:00 前提交**。时间窗正好覆盖我们 12 月开发、1 月初作品上架后的真实使用周期。

**C. 可复用的历史赛事样本**

- 「PICO 中国山海游漂流瓶计划」空间视频挑战赛（2024-09-30–2025-01-31）：作品 ≤10 分钟且含空间视频版本；发布链路为头显 PICO 视频 App → 拍摄创作 → 发布（经关联抖音账号；App 内 <1 分钟可直接发，超长传网盘交链接）；评分 100 分（立意策划 30/叙事节奏 20/空间媒介利用 20/画面 10/艺术感染力 10/视听语言 10）；奖金一等 ¥10,000、二等 ¥5,000、三等 ¥2,000、最佳创意/拍摄各 ¥1,000（PICO 代扣个税）。我们的《空间漂流瓶》点子直接借用了这一官方母题。
- PICO × DeoVR「IF YOU WERE HERE」全球创作者大赛（2025-12-15–2026-01-16 提交，已结束）：收 VR180/VR360/SBS 3D/平面 2D、时长 ≥3 分钟；前十决赛选手按 DeoVR 平台**播放量、点赞、评论、收藏、分享** + 四维评审（沉浸感/情感连接/视觉表现/叙事设计各 25%）选出；奖金 $3,000/$1,500/$1,000，第 4–10 名各 $100。官方帖：[bbs.picoxr.com/post/7586512391450394650](https://bbs.picoxr.com/post/7586512391450394650)。这是 Story 互动叙事剧集未来投稿的评分与互动机制样本。

**D. PICO 视频创作者激励计划（长期 B 端/创作者合作）**

- 服务三类对象：VR 内容制作机构、VR 技术型公司、VR 内容创作者 & 主播/MCN/公会；明确收「互动叙事、互动演出等具备互动体验的内容；新颖交互、独特艺术表现、主题明确、故事可看性强；格式 6DoF、3DoF」（VR180 属 3DoF 立体格式）。
- 支持包：制作资金与工具、发行渠道、流量曝光与媒体资源、技术/运营/内容指导、稳定创作收益；报名邮件命名「合作类型+公司名称」发 **creator@PICOXR.com**（个人创作者按页面要求附介绍与联系方式）。该页今天仍被 PICO 开发者分发页作为全景视频创作者官方链接引用。

### 1.7 PICO Store / Early Access：唯一直接付费变现层

- 旧版 **PICO Lab** 免费测试分区（不支持支付）的独立提交通道已于 2024-11 取消，并入 PICO Store 的 **Early Access** 标签；Early Access 支持付费买断、IAP、搜索、上新榜与编辑推荐。【官方】[Early Access 博客](https://developer.picoxr.com/blog/en_pico-store-early-access/)
- 中国区自 **2025 年 4 月起个人开发者可线上自助完成上架并分发付费内容**；个人创建组织资质审核约 1 个工作日（身份证），付费内容在线签署分发协议；审核 5–7 个工作日；商店每周四（UTC+8）为标准发布日，国区首次发布只能选某个周四 10:00 定时上线；频繁撤回会降低审核优先级；付费应用必须开启 Entitlement Check。【官方】[分发概览](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [正式应用发布](https://developer-cn.picoxr.com/document/distribute/formal-app/) · [个人自助付费博客](https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/)
- 结算：每月 15 日前出结算单、20 日自动打款（最低门槛未公开）；国区个人收款走**抖音 UID / 抖音钱包**（账号需开通钱包并绑大陆实名银行卡），PICO 代扣个税；海外收入统一预提 10% 新加坡预提税（可凭税收居民证明申请协定优惠）。**官方文档未写固定分成比例**，结算单按订单列示 `Sharing ratio`，规划按「开发者侧约 70% 量级、以签署协议与首月结算单为准」做假设。【官方】[自动结算](https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/)
- IAP Pack 支持消耗型/非消耗型/自动续期订阅与系统收银台；但《应用信息审核标准》中存在「中国区暂不支持 IAP/DLC」表述，与 IAP 文档并存，**国区 IAP 对个人/游戏类目的实际开放范围需开工单向平台核实**（详见 [`monetization.md`](./monetization.md)）。
- 对我们的用法：Vibe Lab 免费版先攒 Star、评论与真实使用数据 → 把验证过的作品做成 Early Access 付费完整版（情感/治愈/工具类建议 ¥12–28 低决策门槛买断 + 季节 DLC），用 Vibe Lab 详情页、B 站视频与 Story 内容导流；赛事获奖强制 Vibe Lab 在架与商店版不冲突，已发布作品经重大迭代后可以差异版本参评。

### 1.8 比赛关系总表（2026–2027 两个赛区 + 行业奖）

| 赛事/计划 | 截止（北京时间除非注明） | 形态与门槛 | 奖励 | 与创作平台的关系 | 来源 |
| --- | --- | --- | --- | --- | --- |
| **PICO Space Program 中国区 2026** | 报名+交件 **2026-12-19 09:00**；评审 12/19–23；12/24 公布入围；**12/26 北京大钟寺决赛路演** | 三条赛道（Spatial 空间应用创作/Unity 空间应用创作/沉浸内容创作）、四种作品类型（Android Spatial(Kotlin)/Unity Spatial/Unity OpenXR/Unreal XR；官方规则 PDF（2026-12-04 核对））；1–4 人队；GitHub + 完整 Commit；30 分钟无崩；多窗口（空间赛道交互评分明确「多窗口是基本要求」）；六维 100 分：创新 25 / 功能设计 25 / 界面视觉 15 / 交互体验 15 / 完成度 10（开源可二次开发加分）/ 路演 10 | 池 **¥462,400+**：最佳 Spatial 2 组各 ¥60,000 + Space Pro；最佳 Unity Spatial 2 组各 ¥20,000 + 设备；最佳沉浸内容 2 组各 ¥20,000 + 设备；优秀 Spatial 5 组各 ¥10,000；跨赛道最佳创意 5 组各 ¥10,000（学生优先）；另 6 台 Space Pro | **获奖必须在 Vibe Lab 真实发布**；素材按 Vibe Lab 规格 + 方海报；作品描述首行参赛标识；允许同队多件不同作品 | [官网](https://spaceprogram-cn.picoxr.com/) · [规则 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf) · [条款](https://spaceprogram-cn.picoxr.com/terms) |
| 线下真机调试 | 2026-12-04–12-18 仅周五/六/日，京/沪/穗字节办公室，每天 3 时段×2 小时、每城每时段最多 3 组，先约先得 | 无设备团队/协作方主要通道；我们自有零售机，可用于验收与现场素材 | — | 也是创作者线下聚集、互加 Star/名片（GazeMeet 场景）与路演彩排 | 赛事官网 FAQ |
| **PICO Space Program 全球 Devpost「Build with AI」** | 提交 **2027-02-01 12:00 PT**（北京 2/2 凌晨）；评审 2/1–2/15；约 2/25 公布；Q1 San Jose 决赛 | Android Kotlin Spatial / Unity 等 + GitHub + APK + <3 分钟实录；**No Headset Needed**（官方模拟器可跑）；18+；团队代表须为美/加(除魁北克)/EU-EEA/英/瑞士/土耳其及若干欧洲国家合法居民，**中国大陆不在合格地区**；非合格成员可贡献但不能领奖 | $50,000 / 30+ 奖；Best Use of Frontier Models $1,500、Best Use of Agentic Workflow $1,500、Most Viral on Social 4×$500（X/LinkedIn/Instagram/TikTok/YouTube 发帖带 `@PICOXR` + `#PICOSpaceProgram`，2/2 快照公开互动；现金奖仍要求 Section 3 合格代表） | 与国区作品可复用同一工程；Agentic Workflow 专项正好对应我们的多代理 Workflow 资产；中国大陆团队需先核资格/COI，否则定位为英文曝光与作品集 | [Devpost](https://pico-space-program.devpost.com/) · 本地存档《国际场规则》 |
| 第十一届金陀螺奖 | 报名 **2026-12-06**（VR 陀螺/游戏陀螺） | 14 个 XR 细分奖项；Space Pro 已参评硬件类；我们的作品可冲年度最佳 VR/AR 新游（Neon Coaster）、XR 技术创新、AI 3D 应用 | 行业背书/曝光 | 时间极紧，今天需核查是否可补报或延期 | [VR 陀螺倒计时文](https://www.vrtuoluo.net/546549.html) |
| PICO 视频创作者激励计划 | 长期开放 | 机构/技术公司/创作者/MCN；互动叙事与演出、6DoF/3DoF/VR180 | 资金/设备/流量/发行/稳定收益（一事一议） | Story 剧集与 VR180 短片的主要官方收益通道 | 开发者分发页引用；邮箱 creator@PICOXR.com |
| PICO×DeoVR 类内容赛事 | 按届（上届 2025-12–2026-01） | VR180/360/SBS，≥3 分钟；互动数据 + 四维评审 | 上届 $3,000/$1,500/$1,000 + 4–10 名各 $100 | Story 分支剧/神话系列的投稿母版 | [官方帖](https://bbs.picoxr.com/post/7586512391450394650) |

> 合规提醒（公开文档口径）：中国区参赛条款排除直接参与办赛的主办/承办人员、评审及其直系亲属；每位获奖团队成员都需提供姓名与身份证号（PICO 代扣个税）；入选作品授予 PICO 全球、免费、非独占、可转授权的使用许可。**我们团队成员与本职雇主的利益冲突/参赛合规、报名手机号与账号归属，由本人按实际关系核对并操作**，代理不代接受条款。

### 1.9 渠道一页速查

| 渠道 | 作品形态 | 上线门槛 | 审核 | 核心互动指标 | 直接收益 | 近期硬截止 |
| --- | --- | --- | --- | --- | --- | --- |
| Vibe Lab | 空间应用 APK/源码 | PICO 开发者账号 + GitHub Commit；个人免组织认证 | 云打包自动校验 + 人工审核 | Star、收藏、获取、评论 | 无（导流 Store） | 赛事 12/19 |
| PICO Story | 180° AI 沉浸视频/模板 | PICO 账号（创作点/会员） | 内容审核（6 类拒绝） | 赞、藏、做同款、关注 | 无站内分成 | 内容长期；活动 1/4 |
| Story Studio 模板 | 节点工作流/AIGC 模板 | story.picoxr.com 账号 | 发布权限待实测 | 模板使用量/拍同款 | 无 | 早期占位窗口 |
| Avatar 形象中心 | Avatar/骨架/动画 | Unity ≥2022.3.62f3 + 上传工具 | 平台审核 | 获取/穿戴量 | 未发现分成 | 长期 |
| WebXR 目录 | HTTPS WebXR 站点 | 域名 + manifest | 无应用审核（目录收录另审） | 访问/GitHub Star | 无 | 长期 |
| 轻世界/梦境世界 | 应用内 UGC 场景 | 头显内创作工具 | 平台内容规则 | 站内赞藏评 | 暂无（有偿 UGC 筹备） | 长期 |
| BBS 月度激励 | Space Pro 相关视频 + 论坛帖 | 原创、四平台分发 | 活动规则核验 | 30 日播放阶梯 + 论坛互动 | ¥10 保底 + ¥30–5000/平台/月 | 每月 1–7 日申报 |
| 花样开箱第 1 期 | ≥3 分钟实拍视频 | Space Pro 拍摄 + 论坛帖 + 社媒 | 活动审核 | 播放阶梯 + 加精 | ¥100 保底 + ¥200 加精 + 阶梯（示例最高 ¥6800） | 投稿 2027-01-04 |
| PICO Store/Early Access | 正式应用/付费内容 | 组织主体认证（个人约 1 工作日）+ 协议 + Entitlement | 5–7 工作日 | 评分、评论、榜单、转化 | 买断/IAP/订阅（分成按协议） | 每周四发布日 |
| Space Program 国区 | 四类 SDK 应用 | 团队 + GitHub + Commit | 六维评审 + 准入 | 专家评分（无 Star 投票） | ¥462,400+ 奖池 + 设备 | 2026-12-19 09:00 |
| Devpost 全球赛 | AI 空间应用 | 合格地区代表（大陆不可作代表） | 专家 + 专项 | Most Viral 公开互动 | $50,000 池 | 2027-02-01 PT |

---

## 2. 我们代理已有的经验与踩坑（多代理开发与交件复盘）

> 本节只沉淀可复用的工程与流程经验；账号、手机号、报名、合规决定与凭据不在本文范围。仓库与产物均为公开资产。

### 2.1 已有资产与成熟度（2026-12-04 实测）

- **四个公开 Vibe Lab 候选仓**（`gh` 实测均 PUBLIC、0 Star）：
  - [Boulea7/gazedrop-xr](https://github.com/Boulea7/gazedrop-xr)：**GazeDrop 空间收件箱**。眼动注视选中 + Android 系统分享 + 头显/Go 伴侣六位配对码局域网收发文件，含完整性校验与双端收据；主仓候选 `32332b8e9787a820af28b8cc7d3f7417e501379a`（四项 CI 通过）；导出的单应用提交 `47f25b7fec2b4a59797c51dc022a290aaf28679c`（默认分支 `vibelab`，以 Git Bundle 保存），从干净克隆用 JDK 17 + Gradle 8.13 + AGP 8.13.2 跑通 46 项任务，产出 `dev.gazedrop.xr` 0.1.0 / code 1、arm64-v8a APK（云端签名前 26,572,654 字节）；评审安装包通过 v2 签名与 16 KB 对齐核验。**它是 12/19 赛事的保底首选，也是第一批新作品的技术底座。**
  - [Boulea7/netsight-mr](https://github.com/Boulea7/netsight-mr)：**NetSight MR**，PICO Spatial SDK `com.pico.spatial:bom:6.3.4` 多容器（planar/stage）+ Subwindow 多窗口 + 配对电脑指标读取；`vibelab.yaml` 字段最全，是清单模板基准。
  - [Boulea7/holovoice-xr](https://github.com/Boulea7/holovoice-xr)：**HoloVoice XR**，零售 Space Pro 上跑通端侧 sherpa-onnx + VAD + SenseVoice/X-ASR 离线双语字幕（ARM64 模型加载/SIGILL 兼容坑已解决），含说话人锚定。
  - [Boulea7/neon-coaster-xr](https://github.com/Boulea7/neon-coaster-xr)：**Neon Coaster XR**，Three.js/WebXR 过山车 + 薄 Android 壳，清单 `tech_stack: webxr_android_hybrid`；已有 1920×1080 showcase MP4 与对象池/计分经验。**注意：按中国 Space Program 官方规则 PDF（2026-12-04 核对），赛事设三条赛道（Spatial 空间应用创作、Unity 空间应用创作、沉浸内容创作）与四种作品类型（Kotlin Spatial / Unity Spatial / Unity OpenXR / Unreal XR）；纯 WebXR 网页不属于四种作品类型任一 SDK 形态，能否参评需向官方社群确认**（可先走 Vibe Lab hybrid 上架收 Star）。
- 另有 Persona（空间会话/Avatar 管线，协作公开仓 `nwverse/persona`）、Buffin（AI 终端，`buffin-ai/buffin`）、OpenLark（飞书空间客户端）的 PICO 模块与 `vibelab.yaml` 实践，证明「头显 App + Go/Web 伴侣 + 配对码 + 局域网」架构可跨产品复用。
- **清单与物料管线已跑通**：累计归纳 15 份 `vibelab.yaml`，其中为 7 款应用编写的清单曾全部通过官方 schema 自审；各仓具备 `PXRC-Package-R1001` 三层 1024 立体图标声明、2560×1440 宽海报、1024 方海报、1–7 张详情图、1080p 详情视频与 `docs/CONTEST_SUBMISSION_KIT.md`。GazeDrop 已备齐六件投稿物料（1024 JPG 图标约 100 KB、2560×1440 宽海报约 357 KB、1024 方海报约 144 KB、详情图约 230 KB、6.2 秒 1080p MP4 约 100 KB + 视频封面），全部远低于体积上限并已移除 EXIF。
- **真机与素材能力**：持有已连接的零售 PICO Space Pro（OS 6.3.0），可做眼动/手势/MR/录屏/透视采集与 ADB 只读核验；本机整理有可商用素材库（赛博 HUD/街道/glitch 包 1478 文件带 manifest 与署名表、Kenney/Quaternius/Polyhaven CC0 模型与图标、CC0 音频与音效），新作品美术边际成本低。

### 2.2 踩坑清单（按类别，新作品直接规避）

**A. 提交链路与云构建**

1. **主仓 ≠ 单应用仓**。GazeDrop 主仓把 Gradle 放在 `android/`、带主仓追踪配置与本地调试签名，而云打包要求仓库根即工程根、单一 Application module、只出 APK。解法是导出独立单应用提交（源码与资源原样、移除本地调试签名与指向综合仓的旧海报配置），用 Git Bundle 留档并可脚本重导出。**当前关键缺口：这个单应用提交只在本地 Bundle/工作区，尚未推送到评审与云打包可读取的 GitHub 地址；40 位 Commit 也未在平台侧验证。** 这是本周第一动作。
2. **签名与密钥绝不入库**：不提交 `local.properties`、keystore、release 签名配置、`.env`；Vibe Lab 统一签名，本地测试签名 APK 只用于真机评审。通知/验证码类功能必须做内容脱敏（GazeDrop 已实现疑似密钥/验证码遮盖逻辑）。
3. **版本口径一次对齐**：Gradle wrapper 8.13、AGP 8.13.x、JDK 17、Kotlin/Java target ≤17、compileSdk/targetSdk 35/36、minSdk ≤35；依赖只走公开 Maven（含 PICO 的 Volcengine 仓库），不使用 `mavenLocal()`/私有凭据；云构建不执行 Node——WebXR/前端产物必须先构建并提交入库（Neon Coaster 路线尤其注意）。
4. **两套图标规范不能互相替代**：投稿表单/赛事要的是 1024×1024 JPG 位图（≤4 MB）+ 2560×1440/1024 JPG 海报；包体启动器要的是 `PXRC-Package-R1001` 1024 分层立体 PNG（内切圆背景 alpha=255）；另有 16 KB ELF 页对齐（`page_size_kb: 16`）。
5. **Commit 锁定**：网页表单手填完整 40 位 SHA，必须与推送 HEAD 一致；赛事「最后一次有效提交」进评审，截止前可反复更新但不得新增参评功能；同名/同仓库地址重复交件会覆盖。
6. **CLI 路线不要假设命令存在**：本机当前 shell `which pico-cli pico-release-cli-cn` 均无；CLI 曾在 mise Node 26 环境中被调研调用。要用先 `pico-cli tool list --format json` 解析区域真实可执行名；**网页表单路线不依赖本地 CLI，是当前更稳的主路径**，CLI 留作批量/CI 备选。

**B. 清单与物料质量**

7. 早期 `vibelab.yaml` 有三类不一致，新建清单必须避免：① Neon Coaster/HoloVoice 的 `build` 段缺 `command/apk_path/abi/min_sdk/compile_sdk/target_sdk`，`tags` 用自由文本而非平台字典键，`features` 写长句而非枚举；② Persona 清单引用的 `icon-1024.jpg`、`landscape-2560x1440.png`、4 张详情图在目录中不存在；③ Buffin 的 9 份快照 8 份内容完全相同且指向同一公开仓，另一份是旧 `0.0.0-dev` + private + 双 AI 工具。**对策：以 NetSight/GazeDrop 清单为模板，提交前跑「字段完整性 + 物料文件存在性 + 尺寸/体积」自检。**
8. **AI IDE 与主要模型是必填且面向用户展示的字段**：各仓清单里 `ai_tool` 曾出现 Antigravity/Claude Code/Codex 等不同记录；每件作品按其**实际生产**工具与模型填写（我们的主力是 Claude Code + 多代理 swarm，按实记录并保留 journal/提交记录备查；Devpost 两个 AI 专项还可能要求 prompt 日志）。
9. **特性标签必须与真机能力一致并提供降级**：眼动受光照、佩戴、瞳距校准影响，眼动核心玩法必须有手柄射线/凝视兜底路径并在 QA 验证；标签可同时勾「视线追踪 + 手势追踪 + 混合现实 + 支持手柄」以获得多重筛选曝光，但不要虚标。
10. **物料体积与格式红线**：宽海报/方海报/详情图均 JPG、≤5 MB（图标 ≤4 MB）；详情视频 MP4 ≤500 MB、1080p/1440p、最多 3 个；图片转 sRGB 并移除 EXIF。

**C. 流程、账号与合规**

11. **代理能做到「可提交」，不能代替「已提交」**：两段代理工作记录（47-worker swarm + Codex 接续）完成了调研、7 款应用构建、公开 Release、清单自审与 GazeDrop 交件包，但全记录没有一次真实 Vibe Lab 登录、云端打包、提交审核或上架；本地回执明确 `publicVibeLabUpload: false`、`officialSubmissionMade: false`、`platformSigningPending: true`。报名手机号、开发者账号登录、表单提交、条款接受、赛事报名、获奖身份/税务信息、雇主合规核查都必须本人完成。
12. **调研取证的有效方法**：官方文档是 Next.js RSC/Quill 渲染，WebFetch/网页工具抓不全时，用 `curl`/Python urllib 直接抓 HTML 并解码 RSC  flight 与正文（部分官网对 curl 的 TLS 握手失败，urllib 可成功；Devpost 对脚本返回 Cloudflare 403，不要硬闯）；平台客户端机制用 `adb` 只读 + `adb pull` APK + `aapt2`/dex strings 核验（Star 字段、抖音接口、Story 包名、权限）比二手文章可靠；所有抓取件落盘存档并标注日期。
13. **证据边界要诚实**：Story Studio 模板发布接口虽在 Web bundle 中实测存在，但发布权限、审核口径与是否有激励规则没有发布回执；月度 BBS 激励与开箱活动的当期帖 URL 未在本轮取得固定链接——这些列入发布前实测/复核，不在文档里写成已确认的操作承诺。

**D. 可直接复用的技术底座与 QA 经验**

14. 已验证的空间工程栈：Kotlin Spatial Compose + `com.pico.spatial:bom:6.3.4`（planar/stage 容器 + Subwindow 多窗口 + Spatial Tokens/玻璃材质）；眼动校准、注视 dwell 启信/选中、捏合拖拽；Android 系统 Share 面板（`com.picovr.share` 内含抖音分享面板）；Go daemon + 六位配对码 + mDNS/局域网发现的头显-电脑伴侣架构（GazeDrop/HoloVoice/NetSight 共用）；sherpa-onnx 端侧 ASR/TTS 与空间音频；对象池/粒子/计分（Neon Coaster）；Three.js/WebXR 混合壳与 `pico-cli url launch --manifest-url` 真机验收。
15. **赛事准入红线是连续 30 分钟无崩溃/卡死/数据丢失**：GazeDrop 已验证的是较早图标版与系统分享链路，新单应用候选包还缺**同版 30 分钟佩戴回归记录**；新作品排期必须把 soak + 周末真机调试场（12/4–12/18 京沪深穗）或自有真机时段写进计划，不能只做构建通过。
16. **传播素材要在开发期按交付规格采集**：每个作品至少留 2–3 个「15 秒名场面」高光镜头、一条 <3 分钟真实实录（赛事路演片严禁 AI 概念片）、2560×1440 海报帧与 1024 图标源；采集用头显录屏 + 透视/相机 + 屏摄双机位，家人/室友真实 reaction 需取得同意。
17. **B 站选题空位已被数据确认**：Space Pro 发布两天头部测评播放顶格（影视飓风 [BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6) 62.5 万播放/4.1 万赞、极客湾 [BV1KJkvzvEfP](https://www.bilibili.com/video/BV1KJkvzvEfP) 39.9 万、笔吧 [BV15Y1izxEHD](https://www.bilibili.com/video/BV15Y1izxEHD) 8.8 万），但开发者视角内容极少；XR 老关两个多月 vibe coding 做出 Vibe Lab 游戏《平面事务局》的纪实视频 [BV1Tik1zeEy6](https://www.bilibili.com/video/BV1Tik1zeEy6) 已验证「AI 做 XR + 上架」叙事有观众。我们的 47 代理 swarm、15 天倒计时、真实云打包踩坑与交件回执是独有戏剧素材。

---

## 3. 96 个作品点子：去重、Top 25 排序与第一批 8 个

### 3.1 去重与评分方法

- 原始 96 条点子跨 Vibe Lab 应用、PICO Story 内容/模板、Avatar、WebXR、轻世界、BBS/社媒视频、GitHub Workflow、Store 付费、视频创作者计划九类。先按「平台 + 核心钩子 + 交付物」归并重复项，例如：5 条「开箱/初体验视频」合并为 1 支花样开箱主片 + 切片矩阵；5 条「周更栏目/vlog」合并为《PICO 整活实验室》栏目；7 条「Story 工作流模板」合并为 1 个模板产品族；5 条「房间变世界」Story 合并为 Room-to-World 系列；2 条「凌晨三点便利店」合并；5 条 Avatar 包合并为「整活宇宙 Avatar 天团」分阶段交付；3 条 WebXR 快闪合并为 1 个三件套站点；2 条内容流水线合并为 Spatial Story Pipeline。**96 条归并为 34 个候选**，下表为综合优先级前 25。
- 评分（每条在表中以 `S/A/W` 标注）：
  - **S = Star/传播潜力（1–5）**：钩子的 3 秒可懂度、品类是否被 Vibe Lab 画廊/B 站/抖音数据验证、UGC 裂变（录屏/同款/合影）强度。
  - **A = 获奖/官方激励/收益对齐（1–5）**：与 Space Program 六维评分（创新 25/功能 25/视觉 15/交互 15/完成度 10/路演 10）的匹配、是否命中 BBS 现金活动/视频创作者计划/Devpost 专项、是否通向 Store 付费。
  - **W = 首批可交付工作量档（AI swarm 并行口径，人日）**：W1 ≤3 人日；W2 = 4–6；W3 = 7–10；W4 = 11–15；W5 >15。
  - **优先级指数 P = S × A ÷ W**（W 取档位数 1–5）。排序以 P 为主，同分按硬时间窗（12/19 赛事、1/4 开箱、2/6 春节）与平台多样性微调。P 是排期工具而非质量判决：重型冲奖旗舰（回声小屋等）P 靠后但 A=5，列入第二梯队主攻。

### 3.2 Top 25 作品清单

| # | 平台 | 标题 | 卖点 | 排序理由（Star × 奖，S/A/W 与逻辑） | 工作量 |
| --- | --- | --- | --- | --- | --- |
| 1 | GitHub / Workflow | **VibeLab Starter**——AI 一句话产出可云打包上架的 PICO 空间应用模板仓 | Gradle 8.13/AGP 8.13/JDK17 骨架 + 合规 `vibelab.yaml` + R1001 三层图标/2560×1440 海报脚本 + CI 自检 + Claude/Codex Skill，MIT 公开 | `S4 A4 W1`，P=16.0 全场最高。12/19 前大批参赛者卡在云打包硬规格（commit 锁定、单 module、公开 Maven、16KB、素材尺寸），合规模板是赛期刚需，GitHub Star 最可能先破零；赛规「开源可二次开发加分」+ 官方「全程自然语言」叙事双重命中；同时是我们全部作品的工程底座 | 2–4 人日 |
| 2 | PICO Story | **《云鲸梦游 Cloud Whale》** 治愈奇观系列 | 骑在温柔云鲸背上穿过金色云海/极光/水母星海，180° 鲸歌环绕，90 秒把人从白天捞进夜里 | `S4 A3 W1`，P=12.0。云鲸是跨文化治愈符号，单集画面天然驱动点赞/转发/收藏与「做同款」；固定主角形成追更；可邮件申请视频创作者计划；与《云息》《暖屋》共用视觉母题，视频结尾导流 Vibe Lab | 首条 2–4 人日，之后每集 3–5 天 |
| 3 | PICO Story | **《雨廊 Rain Veranda》** 180° 雨天白噪音系列 | 山间木屋廊下听雨，雨滴近在眼前，3 分钟循环陪睡；8–12 个场景（雨林/咖啡馆/寺庙檐角/帐篷/江南雨巷） | `S4 A3 W1`，P=12.0。雨声/助眠是抖音、小红书、B 站、PICO TV 长期高完播高收藏品类，180° 双目「雨在脸前」是 2D 复制不了的独占点；模板化生产 + 四平台播放阶梯对冲创作点成本 | 首条 2–4 人日，系列 8–12 条 |
| 4 | Vibe Lab | **《眼神退退退！》** | 目光锁定飘来的周一闹钟、「在吗」气泡、KPI 大山，瞪眼蓄力发「退！退！退！」眼神波把它们瞪出真实房间，裸手比「退」补刀 | `S5 A4 W2`，P=10.0。国民级肢体梗变成真实输入，玩家瞪眼挥掌的 reaction 录屏天然是鬼畜素材；一次勾齐视线+手势+MR 三特性标签；直接复用 GazeDrop 已验证的 gaze 命中与云构建管线，无后端无版权音乐，一次过审率高；可冲跨赛道最佳创意（学生优先 5×¥10,000）与 12/19 Spatial 赛道 | 5–7 人日 |
| 5 | Vibe Lab | **《抽象名画馆：黄团修复师》** | 走进环形名画馆，用视线锁定 + 裸手捏合把原创抽象黄团从《呐喊》《蒙娜丽莎》《星月夜》等公版名画里修回原样，修好一幅名画活化一段并盖修复证书梗卡 | `S5 A4 W2`，P=10.0。踩中 2026 年 11–12 月「抽象黄团/奶蛙式」迷因最高峰且现有形态只是网页可看不可玩；原创黄团形象 + 公版名画戏仿，IP 风险可控，同时击中梗圈/艺术科普/亲子；6 画三谜题闭环 + 画廊地图窗/证书卡双窗满足多窗口；官网 30 精选无整活向作品，占位红利明确 | MVP（3 画）4–6 人日；完整版 8–12 |
| 6 | Vibe Lab | **《注视即魔法 GazeSpell MR》** | 「看向谁，谁就被冻住」：眼动锁定 + 手势施法，把自家客厅变成魔法战场的 3 分钟一局 MR 波次防守 | `S5 A5 W3`，P=8.3。15 秒切片第一帧就是眼珠转动 + 真实沙发前怪物被冰霜定格，钩子极强；眼动是 Space Pro 发布会头号卖点而画廊 30 作几乎全是手柄/触屏玩法，眼动原生大作是明确空白；波次/法术成长/失败秒开对齐创新 25 + 功能 25；赛规允许同队多件，作为 GazeDrop 之外的第二主攻 | 8–10 人日 |
| 7 | 视频/BBS+四平台 | **《Space Pro 整活开箱：这台头显是用来整活的》**（合并 5 个开箱/14 天实测/家人初体验点子） | ≥3 分钟、配音+字幕、全程 Space Pro 实拍：黄团修复师、眼神退退退、MR 老板、赛博财神轮流「接待」新头显，配室友/家人真实反应与密集梗字幕 | `S4 A4 W2`，P=8.0。花样开箱第 1 期现金确定性最高：¥100 保底 + 加精 ¥200 + 四平台阶梯（官方示例单稿最高 ¥6800），2027-01-04 截止；一支片同时是全部 Vibe Lab 作品总预告片、赛事 <3 分钟实录与 Devpost 演示素材；数码开箱全是参数测评，「整活群像 + AI 作品」差异化极强 | 3–5 人日（素材大部分已存在） |
| 8 | PICO Story Studio | **《PICO Story 十分钟出片 Workflow》** 公开模板 + 节点流 + B 站教程（合并 7 个模板类点子） | 把「提示词结构 → 参考图风格锁 → 分辨率/积分档位 → 故事树 → 超分/2D 转 3D → 录屏切片」固化为 Story Studio 一键节点模板与 Story 内模板，新手 10 分钟复刻自己的沉浸世界 | `S4 A4 W2`，P=8.0。模板被 use/拍同款是 Story 最强网络效应指标，平台上线仅两周模板供给极少，优质模板易进官方模板位与陪跑资源；成体系教程是当前 B 站空白（笔吧视频高赞在问方法）；教程简介挂四个 Vibe Lab 仓把创作流量转成 Star/GitHub Star；直接落实「搞点 Workflow」 | 3–5 人日 |
| 9 | Vibe Lab | **《云息 Cloudbreath》** 眼动呼吸引导 | 跟着一朵会呼吸的发光云做 4-7-8 呼吸：视线注视核心起步，麦克风听呼吸，3/5/10 分钟会话 + 三套空间音景 + 打卡日历 | `S4 A4 W2`，P=8.0。最快上架的收星先锋：极短会话、戴上即玩、眼动启动无需手柄、躺卧可用，契合睡前场景；打卡制造日回访；特性标签可同时勾视线/麦克风/空间音频获得多重筛选曝光；体量小反而容易拿满完成度；英文版可投 Devpost（资格先核） | MVP 4–6 人日；增强版 8–10 |
| 10 | Vibe Lab | **《来信 NotifyBridge》** 手机通知空间卡片 | 安卓伴侣把微信/短信/验证码/日历通知经局域网推成共享空间里的卡片，按应用/联系人锚定在房间不同位置，扫一眼 + 捏合即可已读/稍后/快捷回复 | `S4 A4 W2`，P=8.0。通知是每人每天几十次的刚需，社区一手吐槽「头显里手机通知用不了」；「消息弹进真实客厅」一秒看懂、极易切片；与 GazeDrop 同构的配对码+LAN+Go 通道让 30 分钟闭环风险最低；验证码脱敏复用现成逻辑；实用工具+无障碍叙事利于编辑推荐 | 4–6 人日 |
| 11 | Vibe Lab | **《EchoNote 空间速记》** 全离线语音笔记 | 戴上头显说句话即离线转文字，自动分段、提取待办、按时间线空间回看，一键导出 Markdown 到 Mac/手机 | `S4 A4 W2`，P=8.0。HoloVoice 已在零售机解决 ARM64 端侧 ASR，是新提案中技术风险最低、最快能上架的一个；全离线语音不出头显是审核与口碑双加分；与 HoloVoice 形成「字幕 + 速记」矩阵互导 Star；笔记时长与内容积累直接对应功能设计 25 | 4–6 人日 |
| 12 | PICO Story | **《热梗反转剧场》** 分支互动短剧 | 把「退退退」「听我说谢谢你」「恐龙抗狼」拍成两个结局的 180° 互动短剧，你的选择决定名场面主角是击退赛博僵尸还是被 glitch 同化 | `S4 A4 W2`，P=8.0。分支结局驱动评论区站队与二刷，互动率高于线性视频；故事树 + 互动模块是 Story 差异化能力且早期稀缺，最易被选精选/模板；精准对口视频创作者计划明文征集的「互动叙事」；首集跑通 `update_interactive_modules` 配置后再批量 | 首集 4–6 人日；每集 1–2 天 |
| 13 | Vibe Lab | **《CineSpace 空间片库》** Emby/Jellyfin/Plex 客户端 | 直连 Jellyfin/Emby/Plex 与 SMB/NAS 片库，海报墙、详情、断点续播与服务器进度同步，2D/3D/SBS/VR180 在悬浮影院窗或透视客厅播放 | `S4 A4 W2`，P=8.0。首销群有明确等待用户（官方答复暂无一方支持、可装安卓版）；观影是头显最高频日常场景，复访与收藏率高；海报墙 + 空间影院画面天然适配必填宽海报与详情图，画廊 30 作缺媒体服务器类，易进精选；「登录→浏览→播放→续播」闭环正中完成度/功能分，是最清晰的 Store 付费升级路径之一 | 5–7 人日 |
| 14 | PICO Story | **《可以走进去的回忆》** 老照片沉浸系列 | 上传一张老照片，AI 把它变成能走进去的 180° 回忆世界；固定片尾「评论区发你最想走进的照片」，参数存为模板开放做同款 | `S5 A3 W2`，P=7.5。老照片活化是抖音/B 站反复验证的强情绪品类，180°「走进去」是 Space Pro 独占形态；平台极早期优质标杆稀缺，易进 feed 与 PICO TV 推荐池；人物以背影/剪影/光影呈现，规避 AI 人脸恐怖谷与肖像风险 | 首批 3 期 3–5 人日 |
| 15 | PICO Story | **《一句话把我家变成魔法世界》** Room-to-World 透视改造系列 | 拍一张真实客厅透视参考图，一句话让同一房间长成 180° 可走入世界：沙发变长椅、台灯变漂浮烛火；首期《出租屋变霍格沃茨》，矩阵含赛博出租屋/海底客厅/故宫大殿/太空舱/国风山水 | `S5 A3 W2`，P=7.5。「真实房间 0.5 秒 vs AI 沉浸世界 3 秒」是短视频最稳爆款结构，且「结合透视实拍现实场景」正是 Story 发布会主打、纯文生视频竞品无法复制；模板 + 话题挑战让观众用自己房间做同款形成 UGC 裂变；同步 BBS 月度激励与开箱活动；风格词替代版权角色名规避审核 | 单期 1–2 人日；首批 3–5 人日 |
| 16 | Vibe Lab | **《灯下回信 Letters Under the Lamp》** | 写下的话变成房间里的一盏灯；注视它展开一封来自未来或远方的回信；灯龛 Stage + 书信 Subwindow + 写作窗三窗口 | `S4 A5 W3`，P=6.7。书信/时间胶囊是普世情感，MR 真实房间锚定 + 眼动注视启信是只有眼动头显能实现的叙事语法，画廊 30 作无一做情感向眼动叙事；暗房暖灯是 2560×1440 海报与详情视频的爆款构图；多窗口结构直接满足赛事硬门槛；衔接冬至、元旦与 2027 春节「给新年的自己写封信」话题，12/17 前可交参赛 | 5–7 人日 |
| 17 | Vibe Lab | **《眼神牌局 Gaze Table》** MR 2–4 人眼神桌游 | 透视客厅变悬浮牌桌：视线选牌、捏合出牌、手势抢道具；牌桌主窗 + 计分副窗；内置 AI 牌友与本地热座，单人也能 10 秒跑通高光 | `S4 A5 W3`，P=6.7。视线+手势直接命中创新 25 与交互 15，多窗口是基本要求；多人真实反应是头显录屏最易出「第一次体验」反差的素材；零后端 Demo 模式保证评委/模拟器可玩；插件化牌组开源再拿完成度加分；沿「短视频→论坛→Vibe Lab 搜名加星→拉朋友开局」闭环传播 | 赛事版 7–9 人日 |
| 18 | Vibe Lab | **《枯山水·掌心庭 Palm Karesansui MR》** | 在透视里的真实桌面耙一座枯山水：指尖划砂纹、捏合召雨雪、一炷香后钟声收尾；花园存档保留每次纹路与季节 | `S4 A5 W3`，P=6.7。枯山水是全球认知度最高的放松符号而画廊治愈向只有声音玩具/观赏缸，搜「治愈/禅/冥想」几乎无竞品；30 秒划出第一道砂纹零失败无压力，天然心流与回访；MR 录屏（真实书桌+虚拟砂庭）和海报是社媒硬通货；主 Full Space + 计时音景面板 + 禅意卡满足多窗口；砂面 shader 开源加分；MVP 4–5 天即可赶 12/19 | 8–12 人日（MVP 4–5） |
| 19 | Vibe Lab | **《梗舞空间 Meme Dance Floor》** | 客厅升起 MR 霓虹舞池，裸手复刻科目三摇手、退退退推掌、挖呀挖刨坑、哈基米招手，规则式手势识别实时判定打分并自动录下社死高光 | `S5 A4 W3`，P=6.7。四个手势都是千万级播放国民梗，看标题即懂、零学习成本，是最可能被「一眼加星」的作品；自动录屏形成「刷到视频→头显搜 Vibe Lab→Star→录自己版本」裂变；每周加一个梗包构成持续更新与官方推荐理由；原创节拍/CC0 音乐规避版权 | 7–10 人日 |
| 20 | Vibe Lab | **《老板别站我身后！》** MR 办公室潜行 | 透视把真实工位变成办公室：卡通老板在身后/门口巡逻，他突然回头前用一个眼神把摸鱼游戏窗切成 Excel 工作窗；被抓触发「老板微笑拍肩」社死处决，结算今日摸鱼时长 | `S5 A4 W3`，P=6.7。「老板站身后」是打工人集体肌肉记忆、中文互联网最大公约数梗，评论区会自发 @同事；MR 里「我房间真有个老板」的虚实混淆是完播密码；核心机制就是摸鱼窗/工作窗视线切换 + 警戒窗 + 结算卡，天然满足多窗口；卡通化不影射真实公司，审核安全；可快速出宿舍查寝/教室后门变体承接学生奖 | 单关卡 V1 约 8–10 人日；完整版 10–14 |
| 21 | Vibe Lab | **《赛博财神上门啦！》** 春节限定 MR | 戴头显、骑机械锦鲤的 Q 版赛博财神从真实客厅穿墙进场撒红包；裸手接红包开 2027 搞钱签，集福禄寿喜财五福召唤电子貔貅，生成专属空间财神符合影 | `S5 A4 W3`，P=6.7。时间窗精准：2027 春节 2/6、初五迎财神 2/10，1 月上旬上架正好覆盖春运/除夕/初五全民仪式；Vibe Lab 节日内容空白，应季作品最易进上新榜与编辑推荐；签文 + 财神符海报是可截图可 @好友的社交货币，制造回访收藏与 Star；财神 Avatar/素材可被 Avatar 包与视频复用 | 7–10 人日 |
| 22 | B 站（主）+ PICO 论坛 | **《15 天，我让 47 个 AI 代理做了 4 款 PICO 应用》** 纪实系列（6–8 集） | 47 个 AI 代理连夜写码、云打包踩坑、真机 QA、赶 12·19 大赛的全程纪实：每集一个作品或一个坑（眼神传文件、离线字幕、赛博 HUD、过山车、云打包审核） | `S4 A3 W2`，P=6.0（同分按独有素材与 GitHub 漏斗上调）。开发者视角 B 站供给空白（头部测评 62.5 万 vs 个人开发者日志数千播放），XR 老关叙事已被验证；素材戏剧化且已落盘，边际成本低；每集结尾引导四个 0-star 公开仓与 Vibe Lab 加星；同步论坛帖吃月度激励；系列声量为 12/26 决赛路演蓄力 | 首批 3 集约 6 人日；之后每周 1 集 1.5–2 天 |
| 23 | BBS + 抖音/B站/小红书/视频号 | **《PICO 整活实验室》** 周更栏目（合并 5 个栏目/vlog 点子） | 每周一集 60–90 秒「用 Space Pro 整一个离谱东西」：一个热梗 → AI 写码 → 真机翻车 → 成片上线；Agent 流水线自动产出脚本、字幕、封面与四平台文案，配 BBS 长帖 | `S3 A4 W2`，P=6.0。直接对接月度现金机制（¥10 保底 + 四平台阶梯）并形成稳定现金流；栏目化培养追更，是 Star 的持续引流引擎（短视频→头显搜索→加星→获取）；「Claude Code/Codex 自然语言做 XR」正是官方博客主推叙事，易获转发/加精/陪跑资源；每月 1–7 日固定申报 | 流水线 2–3 人日；每集 0.5–1 人日 |
| 24 | PICO Story | **《走进山海经》** 180° 国风沉浸剧集（故事树多分支） | 站在昆仑山下看九尾狐从雾中走来；追狐还是祭天由观众选择，多结局可续写；每集一种神兽，系列化 | `S4 A3 W2`，P=6.0。《山海经》公有领域零版权风险；国风神话 + 16K 双目同时打中 B 站/抖音国风区与 AI 创作区，壁纸级画面驱动收藏；故事树分支/续写是 Story 独有能力而站内多为单条生成，系列分支剧稀缺，最易拿官方精选与 PICO TV 推荐；成片可投视频创作者计划 | 首集 5–7 人日；模板化后每集 2–3 天 |
| 25 | GitHub + Story Studio | **《Spatial Story Pipeline》** 空间叙事 Workflow 流水线（合并内容流水线点子） | 输入一句情感创意，自动产出 Vibe Lab 工程骨架、Story 分镜与节点模板、参赛套件、四平台社媒物料与截止日 checklist 的多 Agent 流水线（MIT/Apache） | `S3 A4 W2`，P=6.0。赛规开源加分 + Devpost Best Use of Agentic Workflow（$1,500，需合格代表）双重命中；与 #1 VibeLab Starter 分工：#1 是工程模板，#25 是「创意→内容+物料」流水线；对自身是产能杠杆，让「创作→上架→收 Star→参赛→收益」可复跑 | 5–7 人日 |

**未进前 25 的去重候选（第二梯队，按用途排队）**：

- **冲奖重型旗舰（A=5，工作量 W4–W5，建议赛后或 swarm 并行主攻）**：《回声小屋 Echo House》（12–15 人日，搬家前夜六件旧物拼出家庭三十年告别，记忆剧场副窗把多窗口变成叙事装置，最直接对标六维与 12/26 路演）、《瞳签世界 Eye-Label World》（12–15 人日，眼动 + dToF/网格 + 端侧识别 + 离线跟读评分的 MR 语言学习旗舰，画廊无语言学习类）、《我家是迷宫 Room Maze》（14–21 天，房间级网格 + 真实家具碰撞遮挡，MR 炫技最大空白）、《目光防线 Ocular Defense》（14–21 天，纯眼手塔防）、《空气指挥家 Air Maestro》（8–12 人日，裸手指挥 + 视线选声部 + 空间音频，一次拉满三个稀缺特性标签）。
- **Vibe Lab 品类扩展（P 5–6.7）**：AirKeys 空气琴房（桌面裸手 88 键，音乐品类已被画廊验证）、RoomPals 客厅精灵屋（MR 宠物养成 + 空间合影，跨圈层爆款公式）、AirDraw Party 空中你画我猜（头显 3D 画 + 手机零安装猜词，复用配对架构）、DeskFleet 浮窗舰队（Mac/PC HEVC 串流多屏，生产力蓝海 + 最硬多窗口）、GazeMeet 对视名片（复用 GazeDrop 配对层，12 月线下调试场/决赛的社交枢纽）、AI 局主·空间派对房（AI 主持 + AI 玩家解决社交冷启动）、空间漂流瓶（官方「山海漂流瓶」母题的异步 UGC）、外婆的菜谱（亲情美食 + 可录入家传菜谱/家人声音）、两个人的星空（记忆星座 + 眼动叙事，情侣传播链）、暖屋 Hearthside（可抚摸猫 + 每日浇花的 Cozy 陪伴，Store 付费旗舰候选）、声之庭 Resonance Garden（MR 水晶钵生成音疗）、热梗空间工坊 MemeForge（前三款梗作品的 UGC 出口）、肥龙阿黄：摸鱼大作战、霓虹梗城 NEON MEME CITY（复用 cyber-fan 清版权素材库）。
- **Story 内容矩阵（低成本批量）**：《把我家猫变成神兽》（宠物照片参考图，首批 10 条约 1 周，评论区翻牌选题）、《每日一境 DailyRealm》（每日 90 秒呼吸仪式）、《专注舱 FocusWorlds》（可住进去的白噪音书房，20–40 分钟氛围场）、《开口世界 SpeakWorld》（180° 场景学口语 + 分支）、《肥龙闯霓虹城》（原创胖龙 8 集职场修仙/赛博短剧）、《热梗博物馆·赛博分馆》（单梗单集）、《神话的温柔一面 Tender Myths》（嫦娥放灯/织女理衣等温柔瞬间）、《深夜便利店》（观众投票分支单元剧，与 #12 同属互动叙事线）、《露珠里的文明 Microverse》（16K 微观深度奇观）、《入画·千里江山》（公版古画 2D 转 3D/超分系列）、《最后一班深空列车》（三结局长分支）、《最后一班渡轮 The Last Ferry》与《赛博胖龙宇宙》（面向视频创作者计划的商业提案样片）、《西游串门：神仙进我家》（公版西游角色进真实房间 + 评论点单）、《离谱动物打工记》（动物人格单元剧 + 模板裂变）。
- **渠道卡位与变现**：整活 Avatar 天团（6 角色 + 表情/手势动画，合并 5 个 Avatar 点子）、《赛博邻里》社交 Avatar 包、《云眠精灵》治愈 Avatar、通勤数字分身包；WebXR《PICO 整活快闪站》三件套（表情包发射器/今日发疯签/180° 梗剧场）与《潮汐呼吸 Tidebreath》（零 APK 呼吸海面，云息的网页原型）；轻世界《星空树洞电台》；PICO Store 付费版《时空灯邮 Lantern Post》（灯下回信完整版，¥18–28 + 季节 DLC）、《呼吸之境 Lumen Breath》（云息付费 Pro）、《静境 Stillness》（6 场景睡前治愈合集）；小红书《用 PICO 给娃造了一个能走进去的山海经》亲子笔记；《每天都用得上》Space Pro 12 个工作流教程系列。

### 3.3 第一批建议立即制作的 8 个（Wave 1，2026-12-05 → 12-19）

> **Wave 0（本周并行，不占新作品开发）**：把 GazeDrop 单应用仓推到 GitHub 公开地址 → 本人登录 [Vibe Lab 我的作品](https://developer-cn.picoxr.com/vibelab/myapp) 填表、锁定 `47f25b7f…` 完整 Commit、触发云打包 → 完成同版 30 分钟 soak → 在 [Space Program](https://spaceprogram-cn.picoxr.com/) 用报名手机号提交 GazeDrop。这是 12/19 的保底参赛件，也是跑通「云打包→审核→上架→Star」全链路的第一单。

| 序 | 平台 | 标题 | 一句话制作方案 | 交付节点 |
| --- | --- | --- | --- | --- |
| 1 | GitHub / Workflow | **VibeLab Starter** | 从 gazedrop-xr/netsight-mr 抽取最小可构建骨架，固化 JDK17+Gradle 8.13+AGP 8.13.2、合规 `vibelab.yaml`、R1001 三层图标与 2560×1440 海报生成脚本、CI 自检和 Claude/Codex Skill，建 Boulea7 名下 MIT 公开仓并跑通一次 `assembleRelease`，README 写「10 分钟生成可提交 Vibe Lab 的空间应用」 | 12-08 前发布，先收 GitHub Star |
| 2 | Vibe Lab | **《眼神退退退！》** | 直接复用 GazeDrop 的眼动校准/注视命中与云构建管线，做 60–90 秒波次循环（眼神蓄力发波 + 裸手推掌补刀 + 连击结算卡 + 分享图），CC0 音效、手柄射线兜底，出齐六件物料与单应用仓 | 12-15 前提交 Vibe Lab + 赛事（描述首行参赛标识） |
| 3 | Vibe Lab | **《抽象名画馆：黄团修复师》** | 6 幅公版名画选 3 幅做 MVP，原创黄团用 AI 生成 + 简单 3D/2D 层，实现「注视锁定→捏合修复→名画活化→证书梗卡」三谜题，画廊地图窗 + 证书窗双窗口，接系统分享 | 12-16 前提交赛事 |
| 4 | Vibe Lab | **《云息 Cloudbreath》** | 用呼吸节律驱动发光云缩放（4-7-8），做 3/5/10 分钟计时、3 套 CC0 空间音景、眼动注视开始与打卡日历，Kotlin Spatial 轻量实现，作为团队**第二个在架作品**先跑通审核与收星 | 12-12 前提交 Vibe Lab（不强制赶赛事） |
| 5 | Vibe Lab | **《灯下回信 Letters Under the Lamp》** | 暖灯 shader + 眼动 dwell 启信 + 灯龛 Stage/书信 Subwindow/写作窗三窗口，内置 3 封离线示例信与季节视觉，保证评委 10 秒跑通高光、30 分钟无崩 | 12-17 前提交赛事 |
| 6 | PICO Story | **《一句话把我家变成魔法世界》首期《出租屋变霍格沃茨》** | 用 Space Pro 透视/手机拍 3 张真实房间参考图，先低清档迭代 5–10 次提示词、定稿出 1–2 条高规格 180° 成片，头显录屏 + 剪 2D 前后对比切片，发布故事并存为模板、一键发抖音、同步 BBS 帖 | 12-06 出首期，之后隔日更 |
| 7 | PICO Story Studio | **《PICO Story 十分钟出片 Workflow》模板** | 在 story.picoxr.com 画布搭「参考图→风格前缀→180° 镜头表→生成参数→超分→分集/封面」节点链，用房间改造/雨廊/云鲸 3 个样片验证后，由本人登录账号调 `workflow_templates/publish` 发布模板，同步开源提示词库并录 1 条 B 站教程 | 12-10 前模板上线、教程 12-14 前 |
| 8 | 视频 / BBS + 四平台 | **《Space Pro 整活开箱》≥3 分钟投稿主片** | 汇总已有真机录屏、QA、构建与交件素材，本周补拍四件 Wave 1 作品高光和家人/室友真实 reaction，剪配音+字幕主片与 4 条竖切，按活动五步发 BBS 指定版块 + 抖音/B 站/小红书/视频号并登记数据表 | 12 月下旬成片，2027-01-04 前投稿 |

**Wave 2（12 月下旬–1 月）**：GazeSpell、枯山水、眼神牌局、老板别站身后（赛事冲刺/迭代）；赛博财神 1 月上旬上架吃春节；《云鲸》《雨廊》《老照片》《山海经》Story 系列周更；47-agent B 站纪实系列 EP1–EP3；Avatar 整活天团第一批；1 月下旬启动 Echo House 等冲奖旗舰与 Store 付费版认证（个人组织认证约 1 工作日，可与开发并行）。

---

## 4. 发布与运营清单（SOP）

### 4.1 Vibe Lab 发布前 Checklist（每件作品过一遍）

**工程与仓库**

- [ ] 独立 GitHub 仓：一仓一应用、仓库根即工程根、仅一个 Application module、仅出 APK；公开仓优先（私仓配平台只读 Deploy Key）。
- [ ] `git rev-parse HEAD` 取完整 40 位 Commit 并确认已推送；表单/赛事填写同一 SHA。
- [ ] Gradle wrapper 8.13、AGP 8.13.x、JDK 17、Java/Kotlin target ≤17；`compileSdk/targetSdk` 35 或 36、`minSdk ≤35`。
- [ ] 依赖全部来自公开 Maven（PICO SDK 用 `https://artifact.bytedance.com/repository/Volcengine`）；无 `mavenLocal()`、无私有凭据；云构建不调 Node（前端产物已构建入库）。
- [ ] 无 `local.properties`、keystore、签名配置、`.env`、个人 QA 原图与配对码；密钥类功能走代理或用户自填。
- [ ] 16 KB ELF 页对齐；`abi: [arm64-v8a]`；单文件 <100 MB（50 MB 警告线）。
- [ ] 干净克隆上 `./gradlew assembleRelease` 通过；产出 APK 路径与 `vibelab.yaml` 的 `apk_path` 一致。
- [ ] 同版本完成连续 30 分钟 soak（或重复完整流程验证）+ 眼动/手势异常时手柄降级路径验证；真机 90Hz 帧率与崩溃日志留档。
- [ ] `vibelab.yaml` 字段完整（以 NetSight/GazeDrop 为模板），tags 用字典键或合规自定义词，features 用枚举；AI 工具/模型按实填写。

**物料与文案**

- [ ] 图标 1024×1024 JPG ≤4 MB（sRGB、去 EXIF）；包内 `PXRC-Package-R1001` 三层 PNG 已声明。
- [ ] 宽海报 2560×1440 JPG ≤5 MB（必填）；方海报 1024×1024 JPG ≤5 MB（赛事）。
- [ ] 详情截图 1–7 张 2560×1440 ≤5 MB，按「钩子→玩法→特性→多窗口→美术→分享」排序。
- [ ] 详情视频 ≤3 个 MP4、1080p/1440p、≤500 MB，前 3 秒是能力奇观；另备 15 秒竖版切片。
- [ ] 名称 ≤50 字符；一句话 ≤80；简介/版本说明 ≤1000 且只用允许的 Markdown；赛事作品简介首行 `【PICO Space Program 参赛作品】`。
- [ ] 标签 ≤10：2–3 个字典大类 + 3–5 个自定义搜索词（每个 ≤10 字符）；特性标签 ≥1 且与真机一致。
- [ ] 队友 ≤3；AI IDE/模型必填且与实际生产一致。

**提交与回执**

- [ ] 本人登录 `developer-cn.picoxr.com` → [我的作品](https://developer-cn.picoxr.com/vibelab/myapp) → 发布作品 → 选 Android Spatial → 填仓库 URL + Commit → 触发云打包；失败按详情日志修复重提（日志可喂 AI 定位）。
- [ ] 提交审核后记录提交时间；站内信结果截图；「已上架」列表 + 头显详情页双回执存档；记录作品在 Vibe Lab 内的准确搜索名（供所有视频引导）。
- [ ] 赛事：先在 [Space Program](https://spaceprogram-cn.picoxr.com/) 用本人手机号完成报名意向 → Vibe Lab 在架后回赛事页「提交作品」（手机号 + 仓库 + Vibe Lab 状态）→ 12/19 09:00 前确认最后有效版本；准备 <3 分钟真实实录与评委 Demo 脚本（零后端、10 秒跑通高光）。

### 4.2 封面与视觉规范

- **宽海报是 Star 转化第一杠杆**。MR 类用「真实房间透视背景 + 单一主角/钩子动作 + 3–6 字大标题」构图；标题字号 ≥ 画面高度 6%，保证在头显双列 feed 缩略图（约 320 px 宽）和 B 站/抖音缩略图上仍可读；右下角预留平台 UI 安全区；sRGB JPG、去 EXIF、压到 ≤5 MB。
- 每作品出两版海报做投放 A/B：**钩子版**（名场面瞬间，如眼神冻怪/黄团被修/财神穿墙）与**玩法版**（三步骤或多窗口全貌）；海报帧同时作为视频封面（2560×1440）。
- 图标用单一高对比符号（GazeDrop 的「收件槽」、退退退的「眼神波」、黄团的「抽象黄团」），与包内 R1001 三层图标保持同一视觉；避免在图标里堆文字。
- 详情图叙事顺序固定：① 15 秒名场面钩子帧；② 核心玩法 3 步；③ Space Pro 独有能力标注（眼动/手势/MR/空间音频）；④ 多窗口/数据/成长；⑤ 美术与场景；⑥ 分享/成就卡；⑦ 团队与 AI 制作说明（平台要求 AI 字段面向用户，可顺势讲「Claude Code + 多代理」故事）。
- 视频规格：详情片 30–90 秒、1080p H.264、≤500 MB、前 3 秒无片头；竖切 1080×1920、15–45 秒供抖音/视频号/小红书/B 站动态；所有音乐用 CC0/授权或自制，AI 生成画面按平台规则标注。

### 4.3 标题、标签与文案公式

- **Vibe Lab 名称**：品牌名 + 品类钩子，建议 12–20 字、≤50 硬限内留搜索词，例如 `《眼神退退退！》——用眼神把周一焦虑瞪出房间`；国区 feed 优先中文梗名，英文生造名仅作副标题；名称本身不加赛事前缀（前缀放简介首行，与 GazeDrop 交件草稿口径一致）。
- **一句话简介（≤80 字）公式**：谁 + 在什么真实场景 + 用 Space Pro 什么独有能力 + 得到什么情绪/结果。例：「戴上 PICO，用目光锁定飘来的 KPI 气泡，瞪眼发出退退退波，把周一焦虑瞪出你的真实客厅。」
- **标签组合**：字典大类按内容选（整活/派对选「休闲益智」「动作射击」；工具选「实用工具」「办公效率」；亲子/学习选「教育学习」；音乐/治愈选「影音娱乐」），自定义词覆盖搜索：`眼动`、`手势`、`混合现实`、`MR`、`热梗`、`派对`、`治愈`、`离线`、`国风`。
- **Story 标题**：`真实房间/熟悉 IP + 180° 反差结果`，带系列名与集数（《把我家变成魔法世界 01｜出租屋变霍格沃茨》）；话题在发布 App 内核对当期官方话题后使用，常备 `#PICOStory`、`#PICOSpacePro`、`#把我家变成世界`、`#180度沉浸`。
- **外站标题**：B 站用「数字 + 反差 + 身份」（《我让 47 个 AI 代理连夜做了 4 款 PICO 应用，赶 12 月 19 日大赛》）；抖音前 12 字必须出钩子（「我在自家客厅用眼神放了个冰系魔法」）；小红书埋搜索词（寒假遛娃、AI 亲子、VR 教育、治愈系、Space Pro 体验）。

### 4.4 发布时间与作战日历

- **Vibe Lab 提交节奏**：审核与云打包留 3–5 天缓冲（官方口径 24 小时见面是理想值，首次提交按返工预留）；建议**周二至周四提交**，使作品在周末头显使用高峰前在架；正式 PICO Store 发布则遵守每周四 10:00 发布日。
- **Story/社媒发布时间**：工作日 12:00–13:00、19:00–23:00；周末 10:00–12:00 加发；系列固定更新日培养追更；新账号期隔日更，先用低清草稿跑通管线再上高规格。
- **数据申报**：每月 1–7 日提交上月 BBS 月度激励数据；开箱活动数据截图 2027-02-03 前；所有外站发布即登记链接与发布时间，30 日节点截图。

| 日期（2026–2027） | 动作 |
| --- | --- |
| 12-04（今天） | 核查金陀螺奖 12-06 截止能否补报；预约 12/4–12/18 周末真机调试场；本人确认账号/报名/合规事项 |
| 12-05–12-08 | Wave 0：GazeDrop 单应用仓推送 + 填表云打包；#1 VibeLab Starter 仓发布；Story Room-to-World 首期出片 |
| 12-09–12-14 | #7 Story 工作流模板发布 + B 站教程；#4 云息提交 Vibe Lab；#2 退退退、#3 黄团 MVP 完成可录版本；B 站纪实 EP1 上线 |
| 12-15–12-18 | #2/#3/#5 物料、soak、单应用仓与云打包全部完成；四件赛事作品 + GazeDrop 在 12-18 前提交（留一天返工）；补拍开箱视频素材 |
| **12-19 09:00** | **中国区 Space Program 报名+交件截止**；确认最后有效 Commit |
| 12-19–12-24 | 评审期；准备 12/26 路演（<3 分钟实录 + Demo 脚本 + 路演 slides）；12-24 09:00 入围公布 |
| 12-26 | 北京决赛路演（如入围）；现场拍创作者互动物料（GazeMeet/集章思路） |
| 12 月下旬 | #8 开箱主片剪辑完成并按活动五步投稿（赶 2027-01-04）；Story 春节/新年信笺内容生产；启动 Avatar 天团与 Echo House |
| 2027-01 上旬 | 赛博财神上架（衔接 2/6 春节、2/10 初五）；每月 1–7 日首次 BBS 数据申报；Store 个人主体认证与付费版配置并行 |
| **2027-01-04 12:00** | 花样开箱第 1 期投稿截止 |
| 2027-02-01 12:00 PT | Devpost 全球赛提交截止（先核资格/COI；无合格代表则作英文曝光资产） |
| 2027-02-03 12:00 | 开箱活动 30 日播放数据截图截止 |
| 长期 | 每月 1–7 日 BBS 申报；Story 周更；Vibe Lab 双周迭代；用山海经/便利店/渡轮样片邮件申请视频创作者计划 |

### 4.5 B 站同步视频策略（每个作品的标准动作）

- **三层内容矩阵**：① 每个 Vibe Lab 作品 1 条 60–90 秒高光切片（竖版为主，发抖音/视频号/小红书/B 站动态）；② 每个作品 1 条 5–10 分钟 B 站长片（玩法实测 + 开发故事 + 踩坑）；③ 系列化长片：《15 天，47 个 AI 代理做了 4 款 PICO 应用》6–8 集（每集一个作品/一个坑）、《每天都用得上的 Space Pro 工作流》12 期教程、Story 幕后《我用一句话做出 16K 山海经》。
- **选题空位与对标**：头部测评已证明题材流量（影视飓风 62.5 万、极客湾 39.9 万、笔吧 8.8 万且评论区在问创作方法），但开发者/创作者视角供给极少；XR 老关 [BV1Tik1zeEy6](https://www.bilibili.com/video/BV1Tik1zeEy6) 的「两个多月 vibe coding 上 Vibe Lab」是最近的成功叙事；我们的差异化是真实 swarm 工程、真实交件回执与多作品矩阵，不做参数复读。
- **B 站发布配套**：标题带 `PICO Space Pro`、`Vibe Lab`、`AI 开发` 等搜索词；简介第一行放 Vibe Lab 作品准确搜索名与「头显 Vibe Lab 搜《xxx》加星」路径，第二行放 GitHub 仓链接；评论区置顶搜索指引与合集；视频中出现的每个作品给 2–3 秒名称卡。
- **一鱼多吃采集管线**：一次真机采集同时产出 Vibe Lab 详情视频（≤3 个 MP4）、赛事 <3 分钟实录、B 站长片、3–4 条竖切、四平台文案与 BBS 帖；用 ffmpeg 模板（统一片头/字幕样式/封面）+ ASR 字幕 + 封面模板 + 文案模板固化进 #25 Pipeline 仓，单条切片边际成本压到 0.5–1 人日。
- **收益预期摆正**：B 站创作激励单价低且有月度封顶（第三方口径约 ¥1–5/千播放、单创作者月封顶 ¥2,000，需在创作者中心核实），B 站的角色是**搜索长尾 + 开发者品牌 + 向 Vibe Lab/GitHub 导流**；现金主通道是 PICO 社区阶梯与开箱活动，长期是赛事/视频计划/Store/外包。
- **合规**：AI 生成画面按平台要求标注；音乐用 CC0/授权；不使用未授权影视/动漫片段与在世演员形象；家人/朋友出镜取得同意；不刷量、不买播放（Devpost 与 PICO 活动均明确取消异常互动资格）。

### 4.6 运营飞轮与每周指标

- **Vibe Lab 飞轮**：外站视频 → BBS 帖/评论 → 头显 Vibe Lab 搜索/画廊 → Star + 获取 → 真实复玩/收藏 → 评论反馈 → 双周迭代（加关卡/加梗包/加曲目）→ 新切片。冷启动动作：上架后请队友与真机调试场创作者真实加星评论（禁止刷量）；在 BBS 对应版块发开发帖并挂 GitHub；通过官方社群/Discord/Mentor 提交作品陪跑申请；把「AI 多代理做空间应用」的开发故事投给 PICO 开发者博客选题（与 [Vibe Lab AI Workflow 博客](https://developer-cn.picoxr.com/blog/vibelab-ai-workflow/) 叙事同构）。
- **Story 飞轮**：精品成片 → 站内赞藏 + PICO TV 推荐 + 抖音分发 → 发布同款模板/工作流 → 模板使用量与拍同款 → 粉丝与系列追更 → 反哺下一条生成的选题（评论区点单）。
- **每周看板**：Vibe Lab 各作品 Star/获取/评论数与搜索排名（头显内人工记录）、官网画廊是否收录、GitHub Star/Fork、Story 赞藏/模板使用、四平台 30 日播放与 BBS 赞藏评加精、活动数据归档；每周五复盘并决定下周迭代与切片选题。
- **红线清单**：不刷 Star/播放/互动；IP 只用原创、公有领域或已授权（「奶龙/奶蛙」类热梗只借风格与情绪，不使用受保护名称与具体形象）；审核拒绝按 6 类原因整改，被拒 Story 不强行公开；所有发布/登录/报名/收款/COI 动作由本人执行；公开仓库与视频不含密钥、个人信息与内部资料。

---

## 5. 待验证清单（证据边界与发布前实测）

1. BBS「社区帖子激励（月度）」与「Space Pro 花样开箱创作活动第 1 期」的**当期官方帖 URL、指定版块、话题标签与五步表单**：用 ego-browser 登录 BBS 复核（本文金额/截止来自前期 BBS 公开接口调研与活动文案，日期以官方帖为准）。
2. PICO Story Studio `workflow_templates/publish` 的**发布权限、审核口径、模板是否有创作者激励/分成**：需本人 PICO 账号登录 [story.picoxr.com](https://story.picoxr.com/) 实测；头显端互动模块 `update_interactive_modules` 对观众分支选择的实际支持形态（不支持则降级为评论区投票连载）。
3. Story/Seedance 的**创作点价目、分辨率档位与会员额度**：账号内 `/creation/get_points_config` 与订阅页查看，做单条成本预算；关注失败返还规则。
4. Devpost 全球赛对中国大陆团队的**代表资格、奖金发放与本人雇主 COI**：按 [官方规则](https://pico-space-program.devpost.com/) 与本人合规要求核对；Most Viral 奖同样要求 Section 3 合格参赛身份。
5. 中国区 **IAP/DLC 对个人开发者与游戏类目的开放范围**（文档并存矛盾表述）：开工单向平台确认。
6. Vibe Lab 推荐/搜索排序与 Star 数的关系、创作者后台是否提供曝光/获取数据：上架后观察后台与头显列表。
7. 金陀螺奖 2026-12-06 截止是否仍可补报/延期。
8. **WebXR 作品能否以 WebXR 形态参评中国区 Space Program**（官方规则 PDF（2026-12-04 核对）：三条赛道、四种作品类型，作品类型按 SDK 形态定义）：在官方社群/赛事咨询确认；Neon Coaster 先以 Vibe Lab hybrid 上架。
9. Vibe Lab「24 小时内与用户见面」的实际审核时长与云打包失败率：GazeDrop 首次提交后记录真实回执时间，更新本文 SOP。
10. PICO Avatar 平台是否开放资产付费/分成与达人 UGC 群报名入口。

---

## 6. 主要来源

**PICO 官方**

- [PICO Vibe Lab 作品发布指南（中国大陆）](https://developer-cn.picoxr.com/document/distribute/upload-to-vibelab/)
- [PICO Vibe Lab 云打包要求](https://developer-cn.picoxr.com/document/distribute/pico-vibelab-requirements/)
- [Vibe Lab 创作者后台「我的作品」](https://developer-cn.picoxr.com/vibelab/myapp)
- [PICO 开发者分发页（中国）](https://developer-cn.picoxr.com/distribute/) / [英文分发页](https://developer.picoxr.com/distribute/)
- [开发者博客：全程用自然语言从安装到分发至 Vibe Lab](https://developer-cn.picoxr.com/blog/vibelab-ai-workflow/)
- [PICO Space Program 中国区官网](https://spaceprogram-cn.picoxr.com/) · [赛规 PDF](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf) · [参赛条款](https://spaceprogram-cn.picoxr.com/terms)
- [PICO Space Program 全球 Devpost「Build with AI」](https://pico-space-program.devpost.com/)
- [PICO Story Studio 官网](https://story.picoxr.com/) · [PICO Space Pro 产品页](https://www.picoxr.com/cn/products/pico-space-pro) · [2026-12-02 发布会 B 站直播](https://live.bilibili.com/22057116)
- [PICO 应用分发概览（个人自助付费）](https://developer-cn.picoxr.com/document/distribute/app-distribution-overview/) · [正式应用发布](https://developer-cn.picoxr.com/document/distribute/formal-app/) · [自动结算与付款](https://developer.picoxr.com/document/distribute/automatic-settlement-and-payment/) · [IAP 简介](https://developer-cn.picoxr.com/document/platform_service/iap-intro/)
- [个人开发者自助发布与付费分发博客](https://developer.picoxr.com/blog/en_self-publishing-and-paid-distribution/) · [PICO Store Early Access 博客](https://developer.picoxr.com/blog/en_pico-store-early-access/)
- [PICO Avatar 资产平台入门](https://developer-cn.picoxr.com/document/avatar-asset-platform/get-started-with-avatar-asset-platform/)
- [PICO 社区论坛 BBS](https://bbs.picoxr.com/) · [PICO×DeoVR 大赛官方帖](https://bbs.picoxr.com/post/7586512391450394650)
- [第十一届金陀螺奖启动/倒计时报道](https://www.vrtuoluo.net/546549.html)

**平台数据与第三方**

- 我们的公开仓库（GitHub API/`gh` 2026-12-04 核验）：[gazedrop-xr](https://github.com/Boulea7/gazedrop-xr) · [netsight-mr](https://github.com/Boulea7/netsight-mr) · [holovoice-xr](https://github.com/Boulea7/holovoice-xr) · [neon-coaster-xr](https://github.com/Boulea7/neon-coaster-xr)
- B 站视频（播放/点赞为 2026-12-04 前后 API 抓取，详见 [`bili-space-pro.md`](./bili-space-pro.md)）：[影视飓风 BV1Sv1CzTEX6](https://www.bilibili.com/video/BV1Sv1CzTEX6) · [极客湾 BV1KJkvzvEfP](https://www.bilibili.com/video/BV1KJkvzvEfP) · [笔吧评测室 BV15Y1izxEHD](https://www.bilibili.com/video/BV15Y1izxEHD) · [XR 老关《平面事务局》BV1Tik1zeEy6](https://www.bilibili.com/video/BV1Tik1zeEy6)
- 同仓调研：[`pico-contests.md`](./pico-contests.md) · [`monetization.md`](./monetization.md) · [`cn-social.md`](./cn-social.md) · [`bili-space-pro.md`](./bili-space-pro.md) · [`pico-dev-account.md`](./pico-dev-account.md) · [`pico-official-dev.md`](./pico-official-dev.md) · [`../CONTESTS_AND_AWARDS.md`](../CONTESTS_AND_AWARDS.md) · [`../DISTRIBUTION_AND_STORE.md`](../DISTRIBUTION_AND_STORE.md)

> 本文所有平台规则与奖励数字均以 2026-12-04 可抓取的官方页面/规则/客户端版本为准；平台处于上线早期（Vibe Lab 客户端 2.0.3、Story 1.0.3 均为 2026-12 初版本），字段、活动与分成政策可能快速变化，提交前请按第 5 节清单复核当期页面。
