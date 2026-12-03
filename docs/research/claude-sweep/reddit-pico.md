# Reddit 社区深扫：PICO Space Pro / PICO OS 6 发布周舆情、PICO 4 Ultra 遗产玩法与可落地机会

> 调研日期：**2026-12-04（北京时间）**。本报告是 `docs/research/claude-sweep/` 多 Agent sweep 中**只负责 Reddit 与海外社区讨论**的补充报告，聚焦三类此前文档未按帖子粒度沉淀的信息：① 2026-12-02 中国发布后 `r/PicoXR`、`r/virtualreality`、`r/OculusQuest`、`r/augmentedreality`、`r/PCVR`、`r/AndroidXR` 的发布周原帖与评论；② 发布前（2026-08 至 10 月）泄露/认证/猜测帖的情绪演变；③ PICO 4 Ultra 时代在 Reddit 仍被反复验证、可直接迁移到 Space Pro 的玩法与 hack。
>
> 证据分级：**【官方】** PICO 官方账号/官网/赛事页；**【媒体】** 媒体评测或报道；**【用户经验】** Reddit 用户帖/评论与个人项目自述；**【社区数据】** Reddit 归档 API、GitHub API 等可核验平台数据。所有关键事实附来源 URL；Reddit 分数/评论数为 2026-12-04 抓取时快照。
>
> 与同目录其他报告的分工：开发者账号/上架/结算见 [`pico-dev-account.md`](pico-dev-account.md)；赛事规则与评分细则见 [`pico-contests.md`](pico-contests.md) 与 [`../../CONTESTS_AND_AWARDS.md`](../../CONTESTS_AND_AWARDS.md)；赚钱路线见 [`monetization.md`](monetization.md)；Quest/Homebrew 基础设施迁移见 [`quest-homebrew.md`](quest-homebrew.md)；串流/显示技术见 [`streaming-display.md`](streaming-display.md)；中文社区舆情见 [`cn-social.md`](cn-social.md)。本报告只提供 **Reddit 一手社区信号**，不重复上述报告的规则与技术清单。

---

## 结论速览

1. **Reddit 上 PICO 的活跃主阵地是 `r/PicoXR`（约数万订阅量级的小而密社区），不是任务清单里的 `r/PICO`**：`r/PICO` 最新内容大量是韩国贷款垃圾帖与 2023–2025 年旧帖，基本失活；`r/AndroidXR` 几乎没有 PICO 讨论（该版以 Samsung Galaxy XR 为中心，仅 2 条泛 PICO 结果）；Hacker News Algolia 以 "PICO Space Pro" 检索**未返回任何相关热帖**（截至 2026-12-04），说明中国首发后英文极客圈层尚未在 HN 形成讨论。【社区数据】[r/PicoXR 新帖列表](https://www.reddit.com/r/PicoXR/new/) · [HN Algolia 检索](https://hn.algolia.com/api/v1/search?query=PICO%20Space%20Pro&tags=story&hitsPerPage=20)
2. **发布周（12-02 至 12-03）`r/PicoXR` 出现 20 个以上 Space Pro 新帖，互动量集中在四条主线**：官方置顶公告《Make Space for What's Next》81 分/48 评论（[帖](https://www.reddit.com/r/PicoXR/comments/1yatumr/make_space_for_whats_next/)）；爆料汇总《Info from Pico Space Pro reveal today》44 分/47 评论（[帖](https://www.reddit.com/r/PicoXR/comments/1yat74m/info_from_pico_space_pro_reveal_today/)）；《The PICO Space Pro has DISPLAYPORT!》48 分/27 评论（[帖](https://www.reddit.com/r/PicoXR/comments/1yazbvk/the_pico_space_pro_has_displayport/)）；`r/virtualreality` 的量化评测指引帖《Really good review… Real FOV/NITS/binocular overlap/Glare》（抓取快照约 55–56 条评论；原记"56 分"在原始浏览器提取中无分数字段，2026-12-04 核查时 Reddit 对本机 curl/WebFetch/无头浏览器均返回反爬拦截，实时分数未能核实，[帖](https://www.reddit.com/r/virtualreality/comments/1ybp871/really_good_review_of_the_pico_space_pro_shows/)）。
3. **社区情绪的第一兴奋点是 DisplayPort 直连 PCVR**，而非 AI：DP 帖在 `r/PicoXR` 与 `r/PCVR` 双版传播（[r/PCVR 原帖 24 条评论](https://www.reddit.com/r/PCVR/comments/1yb2mjp/pico_space_pro_apparently_supports_pcvr_over/)、[r/PicoXR 交叉帖](https://www.reddit.com/r/PicoXR/comments/1yb2n1v/pico_space_pro_apparently_supports_pcvr_over/)）；模拟飞行/赛车玩家在 r/PicoXR 交叉帖下明确表示"sim rig drivers and flight-simers will be delighted"（u/geo_gan，8 赞）；这与 PICO 4 Ultra 时代"USB-C 不支持 DP Alt-Mode、串流必压缩"的长期痛点形成直接对照（[r/PicoXR 长帖 35 条评论](https://www.reddit.com/r/PicoXR/comments/1namuuq/pico_4_4_ultra_as_pcvr_has_anyone_managed_to/)）。
4. **最大不满是"中国独占 + 海外 2027"与价格**：发布帖评论区最高频问题是 "US release date?"；用户从发布会现场整理的价格为 **256GB 预购/首发 ¥13,499、原价 ¥15,999；512GB ¥14,999/¥17,499；手柄 ¥699；国际版 2027**（[u/remosito 汇总帖](https://www.reddit.com/r/PicoXR/comments/1yat74m/info_from_pico_space_pro_reveal_today/)，【用户经验】，与媒体核验的国行定价一致：[The Ghost Howls 2026-12-02](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)、[C114Pro 转 TechTimes](https://www.c114pro.com/terminal/220325.html)）。英文社区普遍按 **约 $2,400–2,600** 理解国行价，并有"欧美到手可能 $3,000 且手柄/DP 盒另购"的担忧（[r/virtualreality 汇总帖评论](https://www.reddit.com/r/virtualreality/comments/1yb4e6f/everything_you_need_to_know_about_the_pico_space/)，【用户推测】）。
5. **光学规格辩论已经具体化到 FOV/亮度/眩光**：社区整理的对比为 Space Pro **水平 105°/垂直 85°**，而 PICO 4 Ultra 垂直 FOV 约 103°、Quest 3 约 110°/96°、Vision Pro 垂直低于 80°（[u/Yavga 对比评论](https://www.reddit.com/r/PicoXR/comments/1yat74m/info_from_pico_space_pro_reveal_today/)）；面板标称 9,000 nits 被质疑是光学前峰值，评论区流传"过 Pancake 后约 150 nits 有效亮度（Quest 3/Steam Frame 约 100 nits）"的用户估算（同帖及 [SkarredGhost 帖评论](https://www.reddit.com/r/virtualreality/comments/1yb4e6f/everything_you_need_to_know_about_the_pico_space/)，【用户经验，未实测】）；有帖指向含**真实 FOV/NITS/双目重叠/眩光测量**的评测视频（[1ybp871](https://www.reddit.com/r/virtualreality/comments/1ybp871/really_good_review_of_the_pico_space_pro_shows/)），但测量数值在视频内，本报告未转写，列入待验证。
6. **隐私/地缘政治叙事已进入英文主流 VR 版**：`r/virtualreality` 出现《The CCP Spy Pro seems to be a decent alternative…》帖（13 评论，[链接](https://www.reddit.com/r/virtualreality/comments/1yb23t8/the_ccp_spy_pro_seems_to_be_a_decent_alternative/)），媒体侧 C114Pro/TechTimes 报道指出发布时**尚无独立安全审计**、并援引中国《国家情报法》背景（[报道](https://www.c114pro.com/terminal/220325.html)，【媒体】）。但评论区主流态度是"Meta/Google/ByteDance 都收集数据，选一个"的犬儒，以及"等 AI hack 把 PICO OS 换成 SteamOS"的极客路线——**这正是我们全本地、开源、局域网优先产品叙事的差异化窗口**。
7. **PICO 4 Ultra 遗产工具链在发布周被社区当作"现在就能用"的答案反复推荐**：**GamePort**（开源，把已购 Steam 游戏匹配为 Pico/Quest 原生 APK，0.9.1 已支持多人，[r/OculusQuest 发布帖](https://www.reddit.com/r/OculusQuest/comments/1xg69jz/your_steam_library_on_quest_and_pico_now_with/) · [GitHub 49★，2026-12-03 仍推送](https://github.com/gameport-project/gameport-app)）、**DroidDeck**（[Pico 4 Ultra 实测帖](https://www.reddit.com/r/PicoXR/comments/1x00n0f/for_those_wondering_droiddeck_works_with_vr/)）、**WinlatorXR/HWXR**（头显本地跑 Windows 游戏并实时 3D，Halo CE，[r/OculusQuest 63 分帖](https://www.reddit.com/r/OculusQuest/comments/1qscooi/winlatorxr_hwxr_v10_halo_in_3d_vr_meta_quest_3/)）、**Virtual Desktop / ALVR / WiVRn**（[WiVRn 1,900★ Linux 串流](https://github.com/WiVRn/WiVRn)，评论证实 Pico 追踪器在 Linux 可用）、**gnirehtet USB 反向 tether**（[PCVR 长帖](https://www.reddit.com/r/PicoXR/comments/1namuuq/pico_4_4_ultra_as_pcvr_has_anyone_managed_to/)）、**PICO Motion Trackers 2/3/5 全身追踪**（[2 只 Pico 追踪器优于 5 只 Slime 的 37 评论帖](https://www.reddit.com/r/PicoXR/comments/1vlionj/2x_pico_motion_trackers_are_really_good_for_vrchat/)）。
8. **PICO 官方正在 Reddit 做社区运营，但官方帖互动弱、开发者自述帖互动强**：官方账号 `u/PICOXR` 在置顶帖下只回复 "Stay tuned."、在 OverayDesk 开发者帖下回复 "Love that!!"（[虚拟显示器帖](https://www.reddit.com/r/PicoXR/comments/1y5wxgc/you_can_now_adjust_virtual_monitors_individually/)）；PICO 社区经理 Nick（`u/Dorazion`）发布的 **Build with AI × PICO Space Program** 大赛帖（[原帖](https://www.reddit.com/r/PicoXR/comments/1y3vquu/join_pico_and_xr_bootcamp_in_the_first_build_with/)）引导至 [Devpost 赛事页](https://pico-space-program.devpost.com/)（$50,000 奖池、32 个奖项、抓取时 **647 名参与者**、2027-02-01 截止、模拟器评审无需头显、San Jose 决赛），但该帖 **0 评论**；反观 PiEEG 开源 EEG 面具帖 57 分/10 评论（[帖](https://www.reddit.com/r/PicoXR/comments/1y3nqn2/the_world_first_opensource_eeg_mask_for_vr_diy/)）、GamePort/Winlator 帖 60+ 分——**Reddit 的分发奖励的是"可验证的作品 + 过程"，不是官方公告**。
9. **发布周开发者生态信号密集且与我们的项目矩阵高度重合**：12-02 当天出现 [PICO Connect VRCFT 兼容补丁](https://github.com/George-Bai-VDS/pico-space-pro-vrcft)（眼/面追踪进 VRChat）、[Unity SDK 样例仓](https://github.com/xgrids/LCCSDK_PicoSpacePro_Sample)；11–12 月涌现 [SpatialDraw](https://github.com/Khlros/SpatialDraw)、[Dice House 空间骰子](https://github.com/bingxueyeah/dice-house-pico-space)、[Floralis Garden MR 花园](https://github.com/Xuechun-Hu/floralis-garden)、[Reality Team 八件套](https://github.com/jason-jm/reality-team)、[awesome-pico-space-pro 资源清单](https://github.com/lazygunner/awesome-pico-space-pro) 等新仓；社区首发内容包括 4D 高斯泼溅 MR 黑色电影《Coltrane》（[帖](https://www.reddit.com/r/PicoXR/comments/1ybar1p/our_now_coltrane_our_mixed_reality_noir_series/)）、亲子气味 MR《Scentsorium》（[帖](https://www.reddit.com/r/PicoXR/comments/1ybu05f/turning_smells_into_mixed_reality_with_my_kid/)）、独立沙盒《Ballee: The Sandbox》登陆 PICO 全球（[帖](https://www.reddit.com/r/PicoXR/comments/1y60h19/ballee_the_sandbox_is_now_available_in_china_and/)）。
10. **对我们最直接的行动结论**：Reddit 需求与我们已有资产的交集是"**把社区验证过的工具链一键化 + 用开源/本地/隐私叙事承接英文社区信任焦虑 + 用 Reddit build-log 配合双赛区比赛做传播**"。中国区 Space Program 提交 **2026-12-19 截止（仅剩 15 天）**、海外 Devpost **2027-02-01 截止**且专设 "Most Viral on Social" 与 "Best Use of Agentic Workflow" 奖项——Reddit 正是这两个奖项的主战场（赛事细则见 [`pico-contests.md`](pico-contests.md)）。

---

## 详细发现

### 一、样本与方法：Reddit 数据是怎么拿到的，边界在哪

本次调研遇到一个实际的渠道问题，记录在此供后续 sweep 复用：

- 本机直连 `www.reddit.com/*.json`、`api.reddit.com` 均返回 **403 反爬页**（即使更换 UA、关闭沙箱走真实网络亦然）；WebFetch 对 `www.reddit.com` 与 `old.reddit.com` 均返回 "unable to fetch"；公共 Redlib 实例普遍 429/418。
- **可行通道有两条**：① 用 Ego Lite 真实 Chromium（`ego-browser nodejs` 脚本）直接导航 Reddit **HTML 页面**，`shreddit-post` / `shreddit-comment` 自定义元素里可提取标题、分数、评论数、时间戳、正文与全部已加载评论（JSON/fetch 端点在浏览器内同样被 403，但 HTML 导航与滚动懒加载正常）；② [Pullpush 归档 API](https://api.pullpush.io/reddit/search/submission/)（Pushshift 继任者）可批量取历史帖与正文，但**归档滞后约 7 周**——本次覆盖到 2026-10-13，拿不到 12 月发布周帖子；其评论检索在批量请求后触发 429。
- 实际样本：浏览器完整提取 **16 个发布周 `r/PicoXR` 核心帖（含 300+ 条评论）+ 7 个 PICO 4 Ultra 时代高价值帖 + 6 个跨版发布周帖**；8 个搜索结果页（`r/virtualreality`、`r/OculusQuest`、`r/augmentedreality`、`r/PCVR`、`r/AndroidXR` 及全站周搜索）；Pullpush 13 个提交查询去重后 **655 个帖子**（覆盖 `r/PicoXR`、`r/PICO`、`r/virtualreality`、`r/OculusQuest`、`r/augmentedreality`、`r/PCVR`、`r/AndroidXR` 等）；另核验 Devpost、PICO 官网、OFweek 评测全文、The Ghost Howls 全文、C114Pro/TechTimes、GitHub API 与 HN API。
- 边界：Reddit 分数为抓取快照（新帖分数仍在涨）；视频评测内的实测数值未做字幕转写（任务允许 `yt-dlp` 字幕，但本次优先保证帖子与评论覆盖，视频测量项列入待验证）；未登录状态下 Reddit 只展示部分评论，"View more comments" 已尝试点击但楼中楼深度有限。

### 二、社区版图：哪个版有人，哪个版没人

| 社区 | 与 PICO Space Pro 的相关度 | 本次观察 |
| --- | --- | --- |
| `r/PicoXR` | 最高，PICO 官方账号常驻 | 发布周每日 10+ 新帖；官方 `u/PICOXR` 有置顶公告与回复；开发者/CM `u/Dorazion`（自称 PICO Nick）发活动帖；帖子以英文为主，评论区混有德/法/西/葡/中文用户 |
| `r/virtualreality` | 高，英文 VR 舆论主版 | 发布周至少 8 个 Space Pro 帖，含量化评测指引（56 分）、SkarredGhost 本人发帖（21 评论）、安全情绪帖、眼/面追踪+追踪器消息帖；评论区价格争论激烈 |
| `r/OculusQuest` | 中高，迁移工具的发源地 | Space Pro 直接讨论少，但 **GamePort 系列更新帖（0.7/0.8/0.9.1）与 WinlatorXR/HWXR 帖**在该版高互动，且明确标注支持 Pico 4 Ultra/未来 PICO 机型 |
| `r/augmentedreality` | 中 | 发布日 3 个 Space Pro 帖，焦点是**自动对焦透视摄像头**（含 poLight TLens 供应链指认）与 <10ms 延迟 |
| `r/PCVR` | 中高，DP 话题的真正主场 | DP 交叉帖 24 评论，讨论 GPU 性能（RTX 5080/5090）、渲染分辨率 vs 面板分辨率、模拟飞行 30–45fps 策略、"Pico 不是游戏向而是 Vision Pro 竞品"的定位之争 |
| `r/AndroidXR` | 低 | 搜 "PICO" 仅 2 条无关结果（Galaxy XR 开发机借用、SIGGRAPH AndroidXR hackathon）；该版生态叙事属于 Samsung/Google |
| `r/PICO` | 极低 | 近一年有效帖稀少，最新页被韩文贷款/垃圾推广占据；**不应作为运营主阵地** |
| Hacker News | 暂无 | Algolia 全文检索无 Space Pro 相关故事（返回的均为 PICO-8、RPi Pico 等噪声）；中国首发 + 海外未售导致英文极客媒体/ HN 尚未发酵 |

发布前的情绪曲线（Pullpush 归档，【社区数据】）显示期待在 8–10 月持续累积：8-19 传"Swan 定名 Space Pro、9 月 2 日发布"（[帖](https://www.reddit.com/r/PicoXR/comments/1vsfb0m/apparently_swan_is_called_space_pro_and_is_coming/)）；8-23 俄语试用传闻称"画质是见过最好、极轻极舒适，但 FOV 很小，可能小于 Vision Pro"（[帖](https://www.reddit.com/r/PicoXR/comments/1vw65iw/pico_space_proproject_swan_fov_and_pcvr_usability/)，【用户经验/传闻】）；8-24 价格泄露约 $2,500 与延期消息（[$2,500 帖](https://www.reddit.com/r/PicoXR/comments/1vx74b4/picos_next_gen_mixed_reality_headset_to_cost/) · [延期帖](https://www.reddit.com/r/PicoXR/comments/1vx2vqi/pico_swan_space_pro_announcement_delayed/)）；9-27 `r/virtualreality` 用户发帖《all eyes will be on Pico SpacePro now》，把它置于 Steam Frame 翻车、Meta VR Glasses 70° FOV、Galaxy XR bug 多、Pimax 有线、Vive 失声的市场空档中，列出社区愿望单（microOLED、pancake、4K/眼、约 100° FOV）（[帖](https://www.reddit.com/r/virtualreality/comments/1wrvfz6/all_eyes_will_be_on_pico_spacepro_now/)）；9-25 出现"Steam Frame / Dream Air / Space Pro 三选一"购买决策帖（[帖](https://www.reddit.com/r/virtualreality/comments/1wq7zcp/steamframe_or_dream_air_or_pico_space_pro/)）；10-10 日本用户在总务省电波认证库发现外观与拆解照片（[帖](https://www.reddit.com/r/PicoXR/comments/1x2btxg/pico_space_pro_spotted_in_japans_radio/)）。**即发布前社区已经把 Space Pro 视为"高端无线 OLED PCVR/MR 唯一希望"，期待值拉得很高——发布后的 FOV/价格/区域三连争议本质是高期待的兑现摩擦。**

### 三、价格与区域：发布周第一争议

**可核验的价格事实（多源一致）**：中国区 256GB 标价 ¥15,999（约 $2,399）、512GB ¥17,499（约 $2,624）；首发窗口价 ¥13,499（约 $2,024）/¥14,999（约 $2,249），前 5 天、每天限 1,000 台（共 5,000 台），首发期附赠手柄与配镜垫（[C114Pro/TechTimes](https://www.c114pro.com/terminal/220325.html)，【媒体】；[The Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)，【媒体】）。Reddit 现场汇总帖还记录**手柄单卖 ¥699**、国际版 2027（[u/remosito](https://www.reddit.com/r/PicoXR/comments/1yat74m/info_from_pico_space_pro_reveal_today/)，【用户经验】）；OFweek 评测文侧边相关报道标题亦为"13499 元起售"（[OFweek 评测](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html)，【媒体】）。

**Reddit 上的价格认知混乱本身是传播事件**：一个标题党帖《Better Than Apple Vision Pro for $1,300...》拿到 40 评论，最高赞纠正（23 赞）："Uh I think it's $2k not $1300"；解释是"13k RMB 按中文'万'单位是 1.3 万，不是 $1,300"（[帖评论](https://www.reddit.com/r/PicoXR/comments/1yb3bi5/pico_space_pro_review_in_depth_better_than_apple/)）。法国用户在 DP 帖下称看到法国网站标价约 €2,500（[评论](https://www.reddit.com/r/PicoXR/comments/1yazbvk/the_pico_space_pro_has_displayport/)，【用户经验】）；有用户预估欧美到手约 $3,000 且需另购手柄与 DP 盒（[评论](https://www.reddit.com/r/virtualreality/comments/1yb4e6f/everything_you_need_to_know_about_the_pico_space/)，【用户推测】）。

**区域可得性焦虑是跨帖的主旋律**：官方置顶帖下高赞评论（u/Friendly_Recover286）："I have space and money. I was ready to buy and then you went ahead and launched it in China only. So much for a 2026 global release."；`r/PicoXR` 一天内出现《Will the Pico Space Pro be sold in the United States?》（[帖](https://www.reddit.com/r/PicoXR/comments/1ybdnfr/will_the_pico_space_pro_be_sold_in_the_united/)）与《New headset, where to buy?》（[帖](https://www.reddit.com/r/PicoXR/comments/1yane6b/new_headset_where_to_buy/)）。社区已知信息只有"International Rollout starting in 2027, Chinese units ship on December 6"（u/Javs2469 评论）与"传闻 CES 2027"。灰色渠道讨论中，有人提醒**中国版在海外可能存在账号/商店区域锁定**（u/Yavga 引述），也有人认为除购买/支付类功能外一切可用（[us_sale 帖评论](https://www.reddit.com/r/PicoXR/comments/1ybdnfr/will_the_pico_space_pro_be_sold_in_the_united/)）；"Ali Express for the win"是典型调侃。对我们的含义：**海外开发者/玩家的"中国版到手后怎么注册、怎么侧载、怎么支付"是一个真实且尚无权威英文指南的内容空位**（PICO 4 Ultra 时代美区用户的绕行方案见第六节）。

### 四、规格辩论：FOV、亮度、光学、线缆与实测诉求

- **FOV 是最尖锐的参数争议**。发布会口径 105° 水平 × 85° 垂直（[官方产品页](https://www.picoxr.com/cn/products/pico-space-pro/) 与 [OFweek 实测文](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html)一致）。Reddit 用户迅速做出横向表：Quest 3 为 110/96、Space Pro 为 105/85、Vision Pro 垂直 <80；并指出 PICO 4 Ultra 的垂直 FOV 达约 103°，"SpacePro is significantly shorter at 85°"（[slowlyun 长评论](https://www.reddit.com/r/PicoXR/comments/1yat74m/info_from_pico_space_pro_reveal_today/)）。光学爱好者解释：小尺寸 4K Micro-OLED 要做高 FOV 需要更厚/更复杂的光学，轻薄分体机在物理上受限；Pimax Dream Air 用凹透镜设计拿到约 110° uOLED 水平 FOV，但做工口碑差（同帖及 [DP 帖](https://www.reddit.com/r/PicoXR/comments/1yazbvk/the_pico_space_pro_has_displayport/)讨论）。
- **亮度/PPD**：官方称单眼 3840×3552、3875 PPI、中心 >45 PPD（[官方页](https://www.picoxr.com/cn/products/pico-space-pro/)）；媒体实测中心 PPD 45.82、中心像素密度约为 PICO 4 Ultra 的 2 倍，并称"入眼亮度最高 6000 尼特"（[OFweek](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html)，【媒体实测】）；发布会/社区流传面板 9,000 nits（[Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)）。Reddit 对"面板峰值 vs 过 Pancake 后有效亮度"高度敏感，u/remosito 估算有效约 150 nits（[评论](https://www.reddit.com/r/virtualreality/comments/1yb4e6f/everything_you_need_to_know_about_the_pico_space/)，【用户估算】）；量化评测视频被期待给出真实 nits/眩光/双目重叠数据（[1ybp871](https://www.reddit.com/r/virtualreality/comments/1ybp871/really_good_review_of_the_pico_space_pro_shows/)）。
- **透视与自动对焦**：`r/augmentedreality` 帖子聚焦眼动驱动的透视自动对焦（[帖](https://www.reddit.com/r/augmentedreality/comments/1yayzn9/pico_space_pro_autofocus_passthrough_cameras/)），有评论指认可变焦镜片供应商为 **poLight TLens**（u/St-A-Vanger，【用户经验/供应链指认，未获官方确认】），另有评论引评测称传感器尺寸大约 3 倍。OFweek 实机发现 **VST 快速转头有拖影、算法待改善**，但官方延迟 <10ms、打乒乓球/羽毛球跟球精准；空间拍照夜间噪点明显（[OFweek](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html)，【媒体实测】）。
- **线缆与计算盒是耐久性焦虑焦点**：多位用户反对光纤线**永久固定不可拆**，认为"一根线损坏可能让 $2k+ 头显变砖"，希望像 Galaxy XR 那样可插拔（[review 帖评论串](https://www.reddit.com/r/PicoXR/comments/1yb3bi5/pico_space_pro_review_in_depth_better_than_apple/)）；也有人担心 100Gbps 细线脆弱、未来能否升级计算盒（[reveal 帖](https://www.reddit.com/r/PicoXR/comments/1yat74m/info_from_pico_space_pro_reveal_today/)）。OFweek 实测计算盒约 **412g**（官方口径 390g）、塑料外壳易刮花、放密闭口袋会触发散热受限、7000mAh 沉浸观影可超 3 小时（[OFweek](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html)）；社区已知 PICO 售卖斜挎带携带计算盒（[where_to_buy 帖评论](https://www.reddit.com/r/PicoXR/comments/1yane6b/new_headset_where_to_buy/)）。
- **多窗口性能边界**：OFweek 实测全沉浸动态壁纸下开 4–5 个应用窗口，系统提示渲染压力并建议关闭主窗口外应用；注视点渲染在多开下压力仍大（[OFweek](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html)）。这对我们"多 Agent 环形驾驶舱/多屏工作流"的设计是直接约束：**Space Pro 的多窗口体验需要弹性降级与窗口数量策略**（与本仓 `APP_FUNCTIONS_CATALOG.md` 记录的三屏编码限制互相印证）。
- **芯片命名在媒体间不一致**：Ghost Howls 称主芯片为 Snapdragon Elite、社区更正 likely Snapdragon 8 Elite Gen 5（[Ghost Howls](https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/)）；OFweek 写作"3nm 高通骁龙 Reality Elite 空间计算芯片 + PICO 自研 Luna 协处理器（8 核 Oryon + Adreno 840 + Hexagon NPU，16GB LPDDR5X）"（[OFweek](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html)）；本仓背景记录设备型号 B3110 / SM8850P。**报告中统一以"SM8850P（Adreno 840）+ Luna 协处理器"为工作口径，营销引用时保留媒体原名并标注冲突，待官方规格页/真机 `ro.board` 核验。**

### 五、DisplayPort 与 PCVR：社区最买账的差异化

DP 是发布周技术帖的绝对主角。发布会信息显示官方拓展坞/线缆支持 DisplayPort 直连 PC，同时无线 PCVR 标称约 600 MBit/s（[r/PCVR 帖正文](https://www.reddit.com/r/PCVR/comments/1yb2mjp/pico_space_pro_apparently_supports_pcvr_over/)，【用户整理发布会信息】）；`r/PicoXR` 的 DP 帖作者（u/daydreamdist）把它与 Dream Air/Bigscreen Beyond 类比："plug this into our gaming PCs just like a Dream Air or a Bigscreen Beyond. That should give us the best visuals possible. But if we want some roomscale action: no problem, wireless PCVR streaming is built in."（[帖](https://www.reddit.com/r/PicoXR/comments/1yazbvk/the_pico_space_pro_has_displayport/)）

评论区的有价值信号：

- **核心受众是模拟/飞行/赛车玩家**："Sim rig drivers and flight-simers will be delighted."（u/geo_gan）；讨论 Elite Dangerous、Star Citizen、DCS；r/hoggit 此前已有《Meta Quest 3 vs Pico 4 Ultra for DCS》帖（[2025-11](https://www.reddit.com/r/hoggit/comments/1p8ruk4/meta_quest_3_vs_pico_4_ultra_for_dcs/)）与 r/dcsworld 46 分的紧凑型 DCS 座舱帖（[2026-06](https://www.reddit.com/r/dcsworld/comments/1tydwgr/my_compact_apartmentfriendly_dcs_vr_sim_pit/)）。
- **"Pico 到底是不是游戏头显"的定位之争**：r/PCVR 有评论引 RoadToVR 文章称 Pico 明确把 Space Pro 定位为 Vision Pro 竞品（媒体/生产力/影音）而非游戏设备（[评论引 RoadToVR](https://roadtovr.com/pico-space-pro-launch-date-specs-price/)，该 URL 本次返回 200）；反对者认为 DP + 4K OLED 就是为高端 PCVR 准备的。
- **性能焦虑真实存在**：RTX 5080 用户称在 4K Quest 3 上很多游戏/模组难稳 90–120fps；资深玩家建议"渲染分辨率 ≠ 面板分辨率，2K/眼渲染在 4K 面板上仍更锐利"，并依赖 Quad Views 注视点渲染/DLSS；有 5080+8K 头显用户称 70–80% 分辨率下多数游戏无压力（[r/PCVR 评论串](https://www.reddit.com/r/PCVR/comments/1yb2mjp/pico_space_pro_apparently_supports_pcvr_over/)）。
- **技术保留意见**：有用户指出未见 DP 2.1，"No dp2.1 => compressed signal anyway"（u/shuozhe，【用户技术判断】）；PICO 4 Ultra 时代的核心痛点记录在 [r/PicoXR 长帖](https://www.reddit.com/r/PicoXR/comments/1namuuq/pico_4_4_ultra_as_pcvr_has_anyone_managed_to/)：Pico 4/4U 的 USB-C 为 USB 3.2 Gen 2x2（20Gbps）但**不支持 DP Alt-Mode**，官方串流助手仍走 H.264/H.265 压缩；高玩方案包括 Virtual Desktop（有线/无线）、**gnirehtet  Java 版 USB 反向 tether + VD 实现约 4ms 延迟并可关闭头显 Wi-Fi**（u/Pipimi）、专用 Wi-Fi 7 路由器 + 有线回程 + USB-C 千兆网卡带 PD 供电（[Tips 帖](https://www.reddit.com/r/PicoXR/comments/1ot0cpd/tips_on_pico_4_ultra_settings/)）。
- **可直接复用的 Pico Connect 设置经验**（[Tips on Pico 4 Ultra settings](https://www.reddit.com/r/PicoXR/comments/1ot0cpd/tips_on_pico_4_ultra_settings/)，【用户经验】）：有线用 H.264 并把码率拉满（楼主 AV1 130Mbps 觉得"画面脏"，评论建议换 H.264 高码率）；锐度从 90% 降到 **65–75%**、gamma 约 **0.9** 观感更好；无线 H.264 约 400Mbps。这些应进入本仓 `spacepro` 的串流向导与文档。

### 六、PICO 4 Ultra 时代仍有效的玩法与 hack（发布周被社区重新确认）

发布周的《Anything a future pico 4 ultra owner should know?》帖（[19 评论](https://www.reddit.com/r/PicoXR/comments/1yb9qap/anything_a_future_pico_4_ultra_owner_should_know/)）几乎是一份"PICO 入门避坑 + 玩法清单"，结合归档帖可整理为：

1. **不 Root 也能活得很好**：高赞建议（u/petes117 13 赞、u/fdruid）是"先用官方 PicoOS + 官方 PCVR 串流/Virtual Desktop，不要到手就 root/刷 SteamOS"；系统设置里可直接关闭更新而无需 root；侧载 APK 完全开放。楼主最初想 root 刷 SteamOS，讨论后被说服保持 stock。
2. **Steam 游戏三条原生路线**：① **GamePort**（见下）；② **DroidDeck** 从 Steam 库直接玩平面游戏；③ **WinlatorXR/HWXR** 用 Turnip 驱动在头显本地转译 Windows 游戏（Quest 2 也能跑，[指南视频](https://www.reddit.com/r/OculusQuest/comments/1qscooi/winlatorxr_hwxr_v10_halo_in_3d_vr_meta_quest_3/)）。另有用户提到"Steam Frame 的 Android 版游戏也能在 Pico/Quest 上通过 GamePort 玩"。
3. **GamePort 是当前社区最推荐的"Steam 库→Pico"桥梁**：开源（[gameport-project/gameport-app](https://github.com/gameport-project/gameport-app)，49★，描述"Play your Android version of Steam games on Quest, Pico and any Android device. Free and open source"，2026-12-03 仍有推送）；0.9.1（2026-10-26）实现多人联机（Ancient Dungeon VR、Archery Pro、PAYDAY: Aces High 经 EOS 登录），用开源 JavaSteam 库走与官方 Steam 客户端相同协议，支持 Steam App 扫码登录（密码不经过第三方，作者在评论中回应账号安全顾虑）；支持逐游戏透视开关、大数据包权限修复（特别提到 Pico 的数据文件写入限制）、启动参数、商店截图/预告；**已知 VRChat 因 APK 保护几秒后自退**（[发布帖全文](https://www.reddit.com/r/OculusQuest/comments/1xg69jz/your_steam_library_on_quest_and_pico_now_with/)）。发布周的原生游戏讨论帖中，GamePort 被多位用户作为"不必二次购买"的答案（[native_games 帖](https://www.reddit.com/r/PicoXR/comments/1ybohzy/are_there_still_many_native_vr_games_available_on/)）。
4. **美区/不支持地区的商店绕行（PICO 4 Ultra 经验，Space Pro 海外版前仍适用）**：`r/PicoXR`《United States Pico users?》23 评论给出完整路径——在手机侧载 PICO App（可信 APK 索引推荐 [owomushi.com/Pico-Apps/](https://owomushi.com/Pico-Apps/)，本次 curl 返回 200），用 App 注册账号并添加支付方式（评论建议用预付卡/Privacy 虚拟卡），之后头显内或官网即可购买；老用户称此前在美区可正常购买（[帖](https://www.reddit.com/r/PicoXR/comments/1vj1rwy/united_states_pico_users/)，【用户经验】）。注意这是社区既有做法，报告只做事实记录，不构成对地区条款的规避建议。
5. **全身追踪生态**：PICO Motion Tracker 在 `r/PicoXR` 口碑稳定——《2x pico motion trackers are really good for vrchat》（27 分/37 评论）作者有 5 只 Slime 追踪器，结论是 2 只 Pico 追踪器追踪身体更好、更便宜、更轻、设置更简单（[帖](https://www.reddit.com/r/PicoXR/comments/1vlionj/2x_pico_motion_trackers_are_really_good_for_vrchat/)）；《2→3→5 只升级体验》详述"2 只腿追踪时髋部冻结、加腰部第 3 只后髋部立刻流畅"（[帖](https://www.reddit.com/r/PicoXR/comments/1rpf4tl/my_experience_upgrading_pico_4_ultra_from_2_to_3/)）。Linux 用户证实 Pico 追踪器可经 **WiVRn** 工作，且 WiVRn 有"Unprocessed microphone audio"选项可强制关闭降噪（[评论串](https://www.reddit.com/r/PicoXR/comments/1vlionj/2x_pico_motion_trackers_are_really_good_for_vrchat/)；[WiVRn 仓库](https://github.com/WiVRn/WiVRn)）。Space Pro 发布消息称支持眼/面追踪与 Pico Body Trackers 用于 VRCFT/VRChat（[日文 X 消息帖](https://www.reddit.com/r/virtualreality/comments/1yc0g2i/pico_space_pro_is_said_to_support_eye_and_face/)，【用户转述社媒】），且已有第三方 [pico-space-pro-vrcft](https://github.com/George-Bai-VDS/pico-space-pro-vrcft) 兼容补丁（2026-12-02 建仓，【社区数据】）。
6. **网络与音频老问题仍在**：《My pico 4 ultra is having freezes every 10 seconds》（[帖](https://www.reddit.com/r/PicoXR/comments/1vlepgt/my_pico_4_ultra_is_having_freezes_every_10_seconds/)）、《PCVR Streaming Stuttering on Pico 4 Ultra over 5GHz (WiFi 7 Router)》（[r/OculusQuest 帖](https://www.reddit.com/r/OculusQuest/comments/1rhumjp/pcvr_streaming_stuttering_on_pico_4_ultra_over/)，该帖被版主以低质/非 Quest 相关移除但评论有有效排查）、《So. 3 years later, and i still have the same mic issue.》（[帖](https://www.reddit.com/r/PicoXR/comments/1x0bycu/so_3_years_later_and_i_still_have_the_same_mic/)）、《Pico 4 input delay with Pico Connect》（[帖](https://www.reddit.com/r/PicoXR/comments/1wzrh4w/pico_4_input_delay_with_pico_connect/)）——与本仓 `PITFALLS_AND_HARDWARE_BUGS.md`、`spacepro mac audio-guard` 的经验方向一致，说明这些坑在 OS 6/Space Pro 上仍需实测回归。
7. **其他值得收录的社区工具/玩法**：开源 EEG/EMG/EOG 面具 **PiEEG pieeg-xr**（DIY 手册+论文+Pico APK+Kickstarter，已集成 VRChat，[11 月帖 57 分](https://www.reddit.com/r/PicoXR/comments/1y3nqn2/the_world_first_opensource_eeg_mask_for_vr_diy/) · [8 月首发帖 50 分](https://www.reddit.com/r/PicoXR/comments/1vpbqcx/mask_for_pico_to_transfer_emotions_and_mimics_to/)）；XR 工作区商业应用 **OverayDesk**（PC/Mac 串流最多 5 块虚拟显示器、单屏最高 4K、可单独调节、Linux 版开发中、PICO 商店全球页 [7627089734803881989](https://store-global.picoxr.com/global/detail/1/7627089734803881989)，11/27–1/2 促销最高 52% off，[开发者帖](https://www.reddit.com/r/PicoXR/comments/1y5wxgc/you_can_now_adjust_virtual_monitors_individually/)）；独立 VR 播放器 **immerGallery**（五年迭代、五个 XR 平台、黑五 36% off，[r/virtualreality 帖](https://www.reddit.com/r/virtualreality/comments/1y7m5a6/five_years_of_developing_my_vr_media_player/)）；Mac 开源 SteamVR 串流 **VRmin**（[r/virtualreality 帖](https://www.reddit.com/r/virtualreality/comments/1xty8cp/vrmin_a_free_and_opensource_way_to_play_your/)）；把 IKEA PDF 手册用代码生成 3D 零件的原生 MR 指南（[帖](https://www.reddit.com/r/virtualreality/comments/1y4g150/i_turned_an_ikea_pdf_manual_into_a_native_mixed/)）——后者与本仓文档/工具链的"PDF→空间指引"方向直接同构。

### 七、开发者与比赛信号：官方运营、Devpost 与新仓潮

- **官方社区运营形态**：PICO 官方 Reddit 账号 `u/PICOXR` 在发布周活跃但话术克制（置顶帖正文只有"Behind the scenes, we've been exploring new ideas… Stay tuned."，[帖](https://www.reddit.com/r/PicoXR/comments/1yatumr/make_space_for_whats_next/)）；CM Nick 以 `u/Dorazion` 发布的 ["Build with AI" Live Session](https://www.reddit.com/r/PicoXR/comments/1y3vquu/join_pico_and_xr_bootcamp_in_the_first_build_with/) 给出关键信息：PICO XR/ByteDance 团队与 XR Bootcamp 合办每周实战课，分 **Android（Kotlin Spatial SDK + 前沿模型 Opus/Astra 等）** 与 **Unity** 两轨，**无需头显、用 PICO Emulator 完成**，参与者有免费 AI token 与 1:1 导师，**20 名入围者获全额资助赴 San Jose + $50k 奖金**，注册入口 `pico-space-program.devpost.com`。
- **Devpost 页面一手核验（2026-12-04 抓取）**：赛事全称 "Build with AI - PICO Space Program"，副标题 "Frontier AI can now do spatial design and development. Build with your favorite agents and the PICO CLI. 30+ ways to win. No Headset Needed."；提交窗口 **2026-11-18 至 2027-02-01 12:00 PST**；**$50,000 现金、32 个奖项、单项最高 $10,000**；抓取时 **647 名参与者**；18+；合格地区为美/加（不含魁北克）/EU-EEA/英/瑞士/土耳其，其他地区可加入合格代表的队伍；两赛道 Android（PICO Spatial SDK/Kotlin）与 Unity（推荐，Godot 等可构建到 PICO 的引擎也可）；五个附加奖类：**Best Use of Frontier Models、Best Use of Agentic Workflow、Best Mobile App Port、Best XR App Port、Most Viral on Social**；硬要求含 GitHub 仓库（私有库邀请 `@picospaceprogram-judge`）+ 可安装 APK Release；明确鼓励用 Claude Code/Codex/Cursor/Copilot + PICO CLI；决赛最多 20 组 2027 年 2 月在 San Jose 现场路演、每人差旅覆盖（[Devpost](https://pico-space-program.devpost.com/)，【官方】；规则细节与利益冲突边界见 [`pico-contests.md`](pico-contests.md)）。
- **Reddit 传播效率的反差**：官方大赛帖 0 评论，而同一社区里"开发者自述 + 可验证产物（开源仓库/APK/视频）"的帖子普遍 10–60 分。PiEEG 帖甚至主动声明"I know it can look like an ad, but it is open source, so please criticize"——**Reddit 对自我推广的容忍度取决于是否给出可检验的东西与坦诚姿态**。
- **GitHub 新仓潮（2026-11 至 12-04，`gh search` 核验）**：除本仓上游 [Boulea7/pico-space-pro-kit](https://github.com/Boulea7/pico-space-pro-kit) 与 [Boulea7/neon-coaster-xr](https://github.com/Boulea7/neon-coaster-xr) 外，发布前后出现：[George-Bai-VDS/pico-space-pro-vrcft](https://github.com/George-Bai-VDS/pico-space-pro-vrcft)（VRCFT 兼容补丁，中英说明，12-02）、[xgrids/LCCSDK_PicoSpacePro_Sample](https://github.com/xgrids/LCCSDK_PicoSpacePro_Sample)（Unity SDK 样例，12-02）、[dailystudio/primer-tour-skills](https://github.com/dailystudio/primer-tour-skills)（场景启动器技能，12-03）、[Khlros/SpatialDraw](https://github.com/Khlros/SpatialDraw)（空间绘画）、[bingxueyeah/dice-house-pico-space](https://github.com/bingxueyeah/dice-house-pico-space)（Unity 空间骰子，12-01）、[Xuechun-Hu/floralis-garden](https://github.com/Xuechun-Hu/floralis-garden)（MR 花园，11-25）、[SearchUpon/corner](https://github.com/SearchUpon/corner)（空间多窗口判据板，11-05）、[jason-jm/reality-team](https://github.com/jason-jm/reality-team)（Office/Image Studio/Video Editor/CAD/NAS Player 八件套，11-26）、[lazygunner/awesome-pico-space-pro](https://github.com/lazygunner/awesome-pico-space-pro)（资源清单，8-26）。**生态处于"早期、无 dominant app、质量参差"的阶段，与 Vibe Lab 数百个简陋 UGC 应用的媒体描述一致**（[OFweek](https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html) 列举《我是哈士奇》《我是蜘蛛侠》等手势小游戏）。
- **内容侧的 Reddit 首发样本**：《Our Now: Coltrane》是 4D 高斯泼溅拍摄的 MR 黑色电影系列、自称 Space Pro 首发标题（[帖](https://www.reddit.com/r/PicoXR/comments/1ybar1p/our_now_coltrane_our_mixed_reality_noir_series/)）；《Scentsorium》是开发者与孩子一起做的"把厨房气味变成可触摸/品尝/游玩的 MR 体验"，评论问 Unreal 支持，作者答"Unreal 在 PSP 上表现不错但需要一些 workaround；AVP 的 M5 芯片仍更强，但除此之外我几乎一切都更愿意用 PSP"（[帖](https://www.reddit.com/r/PicoXR/comments/1ybu05f/turning_smells_into_mixed_reality_with_my_kid/)，【用户经验】）；《Ballee: The Sandbox》作者感谢 PICO XR 给机会把实验项目带上平台并覆盖 PICO 4 Ultra 与未来机型（[帖](https://www.reddit.com/r/PicoXR/comments/1y60h19/ballee_the_sandbox_is_now_available_in_china_and/)）。这些样本说明**小团队靠一个强钩子 + 一条 Reddit 帖就能获得官方关注与跨区上架机会**。

### 八、隐私情绪与我们的叙事位置

`r/virtualreality` 的安全情绪帖标题直接用 "CCP Spy Pro"（[1yb23t8](https://www.reddit.com/r/virtualreality/comments/1yb23t8/the_ccp_spy_pro_seems_to_be_a_decent_alternative/)），但评论区的真实水位是：

- "either meta or china or google spies on you. pick one. or none."（u/DoubleOwl7777）
- "I tend to choose the devil I know."（u/insufficientmind）
- 楼主自己的对策："Or wait until an AI hack replaces the pico os with steam OS like on the pico 4."
- 同帖中 DP 直连被认为是"state of the art PCVR 最高画质无可替代"，模拟玩家甚至讨论 Simucube 主动踏板 $2,500。

媒体侧，C114Pro 转载 TechTimes 的长文系统梳理了发布日已确认/未确认事项，明确指出**截至发布尚无独立评测实验室或安全审计测试该设备**，并介绍中国《国家情报法》要求组织支持国家情报工作、ByteDance 2021 年收购 Pico、设备追踪眼/面部并绘制房间（[C114Pro](https://www.c114pro.com/terminal/220325.html)，【媒体，立场偏质疑】）。另一方面，`r/PicoXR`《Future 4U owner》帖中 u/RebelLeaderKuato 的评论代表了另一派事实判断："Pico only collects minimal telemetry data. Just because the parent company also happens to own TikTok - doesn't mean Pico is going full Meta/Facebook."（[帖评论](https://www.reddit.com/r/PicoXR/comments/1yb9qap/anything_a_future_pico_4_ultra_owner_should_know/)，【用户经验】）。

**对我们的含义不是参与地缘争论，而是把工程事实变成可传播的信任资产**：HoloVoice 四级算力路由中 Tier 1 为 100% 端侧离线（sherpa-onnx + SenseVoice + CAM++ + 本地翻译模型）、GazeDrop 仅在局域网广播仓库名/分支且 X25519 + 四符号印记 + 显式同意门禁、NetSight 全部协议走本地局域网与用户自有 Home Assistant/Matter/米家、pico-space-pro-kit 本身 rootless 且不内置任何遥测。在英文 Reddit/Devpost 材料中，"runs fully offline / LAN-only / open source / no account required" 应成为与硬件参数并列的第一卖点——这恰好命中 Devpost "Best Use of Frontier Models"（端侧模型也算 frontier 能力）与社区对隐私的焦虑。

---

## 来源表（标题 | URL | 日期 | 要点）

| 标题 | URL | 日期 | 要点 |
| --- | --- | --- | --- |
| Make Space for What's Next（PICO 官方置顶公告，u/PICOXR） | https://www.reddit.com/r/PicoXR/comments/1yatumr/make_space_for_whats_next/ | 2026-12-02 | 官方"Stay tuned"；81 分/48 评论；海外用户不满中国独占、问美国/国际时间 |
| Info from Pico Space Pro reveal today（u/remosito 现场汇总） | https://www.reddit.com/r/PicoXR/comments/1yat74m/info_from_pico_space_pro_reveal_today/ | 2026-12-02 | ¥13,499/15,999（256）、¥14,999/17,499（512）、手柄 ¥699、国际 2027；105×85 FOV、9000 nits、90Hz、10bit、58–72mm IPD、264g、10ms Luna；FOV/亮度/线缆辩论 |
| The PICO Space Pro has DISPLAYPORT!（u/daydreamdist） | https://www.reddit.com/r/PicoXR/comments/1yazbvk/the_pico_space_pro_has_displayport/ | 2026-12-02 | DP 直连 PCVR 是最大惊喜；约 €2,200/$2,400；与 Dream Air 对比；线缆不可拆担忧；27 评论 |
| Pico Space Pro apparently supports PCVR over DisplayPort（r/PicoXR 交叉帖） | https://www.reddit.com/r/PicoXR/comments/1yb2n1v/pico_space_pro_apparently_supports_pcvr_over/ | 2026-12-02 | 转 r/PCVR 同题帖（40 赞/23 评论）；模拟飞行玩家兴奋 |
| 同题 r/PCVR 原帖（u/JohnSmith886886） | https://www.reddit.com/r/PCVR/comments/1yb2mjp/pico_space_pro_apparently_supports_pcvr_over/ | 2026-12-02 | 无线 600Mbps + DP；4K mOLED、45 PPD 中心/40 平均；24 评论：GPU 性能、定位之争、RoadToVR 来源 |
| Pico Space Pro Review In Depth: Better Than AVP for $1,300（u/Murky-Course6648） | https://www.reddit.com/r/PicoXR/comments/1yb3bi5/pico_space_pro_review_in_depth_better_than_apple/ | 2026-12-02 | "$1,300"系 1.3 万人民币误读；翻译版评测视频合集；永久线缆批评；自动对焦透视视频时间点 |
| Really good review… Real FOV/NITS/overlap/Glare（u/pc9000，r/virtualreality） | https://www.reddit.com/r/virtualreality/comments/1ybp871/really_good_review_of_the_pico_space_pro_shows/ | 2026-12-03 | 评论约 55–56 条（原始提取 comment-count=56、实抓评论 55 条；原记"56 分"无分数字段，实时分数本次核查未能核实）；含实测对比视频（英配）；评论聚焦 $1k+ 定价常态、GPU/注视点渲染 |
| Everything you need to know（u/SkarredGhost，r/virtualreality） | https://www.reddit.com/r/virtualreality/comments/1yb4e6f/everything_you_need_to_know_about_the_pico_space/ | 2026-12-02 | 作者本人发帖导流其全文；评论：欧美或 $3k、真实 nits 缺失、进口可行性、与 Steam Frame 抉择 |
| The CCP Spy Pro seems to be a decent alternative（u/SlowDragonfruit9718） | https://www.reddit.com/r/virtualreality/comments/1yb23t8/the_ccp_spy_pro_seems_to_be_a_decent_alternative/ | 2026-12-02 | 隐私/地缘情绪帖；DP 对模拟玩家价值；"换 SteamOS"对策；13 评论 |
| Pico Space Pro is said to support eye/face tracking + Body Trackers（u/JohnSmith886886） | https://www.reddit.com/r/virtualreality/comments/1yc0g2i/pico_space_pro_is_said_to_support_eye_and_face/ | 2026-12-03 | 转述日本 X @pichikyo：VRCFT/VRChat 眼面追踪 + Pico 追踪器；附 X 原帖链接 |
| Will the Pico Space Pro be sold in the United States? | https://www.reddit.com/r/PicoXR/comments/1ybdnfr/will_the_pico_space_pro_be_sold_in_the_united/ | 2026-12-02 | 美国用户等待；CES 2027 传闻；中国版海外锁定担忧；AliExpress |
| New headset, where to buy?（u/jcwolf2003） | https://www.reddit.com/r/PicoXR/comments/1yane6b/new_headset_where_to_buy/ | 2026-12-02 | 美国购买渠道空白；官方 "Stay tuned."；计算盒 390g 与斜挎带讨论；评测视频清单 |
| Anything a future pico 4 ultra owner should know?（u/bird-_-bird） | https://www.reddit.com/r/PicoXR/comments/1yb9qap/anything_a_future_pico_4_ultra_owner_should_know/ | 2026-12-02 | 首台 VR；root/SteamOS 之争；GamePort/DroidDeck/Steam Link；关更新免 root；Pico 隐私评价 |
| Are there still many native VR games available on PICO?（u/Vegetable-dob） | https://www.reddit.com/r/PicoXR/comments/1ybohzy/are_there_still_many_native_vr_games_available_on/ | 2026-12-03 | 商店内容 parity 辩论；GamePort 推荐；缺失大作清单；部分开发者停更（Walkabout） |
| You can now adjust virtual monitors individually on PICO（OverayInc 官方开发者） | https://www.reddit.com/r/PicoXR/comments/1y5wxgc/you_can_now_adjust_virtual_monitors_individually/ | 2026-11-26 | OverayDesk 最多 5 屏、单屏 4K、PC/Mac、Linux 在路上；促销 11/27–1/2 最高 52% |
| World first Open-source EEG mask for VR: DIY manual, paper and APK（PiEEG） | https://www.reddit.com/r/PicoXR/comments/1y3nqn2/the_world_first_opensource_eeg_mask_for_vr_diy/ | 2026-11-23 | 57 分；开源 EEG/EMG/EOG 面具适配 Pico；Kickstarter；已集成 VRChat |
| Join PICO and XR Bootcamp "Build with AI" Live Session（u/Dorazion，PICO CM） | https://www.reddit.com/r/PicoXR/comments/1y3vquu/join_pico_and_xr_bootcamp_in_the_first_build_with/ | 2026-11-23 | Android/Unity 两轨、模拟器、AI token、导师、20 人赴 San Jose + $50k；pico-space-program.devpost.com；0 评论 |
| Turning smells into mixed reality with my kid（u/iBrews，Scentsorium） | https://www.reddit.com/r/PicoXR/comments/1ybu05f/turning_smells_into_mixed_reality_with_my_kid/ | 2026-12-03 | 亲子气味 MR 开发中；Unreal 可用但有 workaround；作者对比 AVP/M5 |
| Our Now: Coltrane — 4D Gaussian splatting launch title（u/newCanvasXr） | https://www.reddit.com/r/PicoXR/comments/1ybar1p/our_now_coltrane_our_mixed_reality_noir_series/ | 2026-12-02 | 4DGS MR 黑色电影系列自称首发标题 |
| Ballee: The Sandbox 登陆 PICO 4 Ultra 与未来机型（u/emulo2） | https://www.reddit.com/r/PicoXR/comments/1y60h19/ballee_the_sandbox_is_now_available_in_china_and/ | 2026-11-26 | 独立开发者感谢 PICO XR 平台机会；性能更新 |
| Next gen Pico（u/BethStarMartin892） | https://www.reddit.com/r/PicoXR/comments/1y770a5/next_gen_pico/ | 2026-11-27 | 社区在发布前一周的期待；12-02 日期猜测；VRChat 用户要求完整面追 |
| PICO SPACE PRO autofocus passthrough cameras（r/augmentedreality） | https://www.reddit.com/r/augmentedreality/comments/1yayzn9/pico_space_pro_autofocus_passthrough_cameras/ | 2026-12-02 | 眼动对焦透视；评论指认 poLight TLens、传感器大 3 倍（评测视频） |
| PICO SPACE PRO was announced today（r/augmentedreality） | https://www.reddit.com/r/augmentedreality/comments/1yatsfr/pico_space_pro_was_announced_today_mixed_reality/ | 2026-12-02 | 自动对焦透视、<10ms 延迟的发布日讨论 |
| GamePort 0.9.1: Steam library on Quest and Pico, now with multiplayer（u/Moi952） | https://www.reddit.com/r/OculusQuest/comments/1xg69jz/your_steam_library_on_quest_and_pico_now_with/ | 2026-10-26 | 多人联机、JavaSteam、扫码登录、逐游戏透视、Pico 大文件修复；仓库 github.com/gameport-project/gameport-app |
| WinlatorXR: HWXR v1.0, Halo in 3D VR! Quest 3 & Pico 4 Ultra（u/GmoLargey） | https://www.reddit.com/r/OculusQuest/comments/1qscooi/winlatorxr_hwxr_v10_halo_in_3d_vr_meta_quest_3/ | 2026-01-31 | 63 分/22 评论；头显本地跑 Windows、AER 3D、双手武器；Quest 2 亦可；开源转换 |
| Tips on Pico 4 Ultra settings（u/YuzukiNiggethCore） | https://www.reddit.com/r/PicoXR/comments/1ot0cpd/tips_on_pico_4_ultra_settings/ | 2025-11-10 | 有线 H.264 高码率；锐度 65–75%；gamma 0.9；专用 Wi-Fi7 路由/有线回程方案 |
| United States Pico users?（u/TG1970） | https://www.reddit.com/r/PicoXR/comments/1vj1rwy/united_states_pico_users/ | 2026-08-08 | 美区商店绕行：手机侧载 PICO App、账号+支付、owomushi APK 索引、预付卡 |
| Upgrading Pico 4 Ultra from 2 to 3 to 5 Trackers（u/AskHealthy6479） | https://www.reddit.com/r/PicoXR/comments/1rpf4tl/my_experience_upgrading_pico_4_ultra_from_2_to_3/ | 2026-03-09 | 2/3/5 追踪器体感差异；腰部追踪是质变；VRChat/Bonelab |
| 2x pico motion trackers are really good for vrchat（u/reeeeeeduardo） | https://www.reddit.com/r/PicoXR/comments/1vlionj/2x_pico_motion_trackers_are_really_good_for_vrchat/ | 2026-08-11 | 2 只 Pico 追踪器优于 5 只 Slime；Linux+WiVRn 可用；关闭麦克风降噪选项 |
| Pico 4/4 Ultra as PCVR: match Rift S quality?（u/VenomDrake） | https://www.reddit.com/r/PicoXR/comments/1namuuq/pico_4_4_ultra_as_pcvr_has_anyone_managed_to/ | 2025-09-07 | USB3.2 Gen2x2 无 DP Alt；压缩串流；VD；gnirehtet 反向 tether 4ms |
| PCVR Streaming Stuttering on Pico 4 Ultra over 5GHz WiFi 7 | https://www.reddit.com/r/OculusQuest/comments/1rhumjp/pcvr_streaming_stuttering_on_pico_4_ultra_over/ | 2026-03-01 | 印尼双频路由排查；Steam Link/ALVR 免费替代；帖被版主移除但评论有效 |
| My pico 4 ultra is having freezes every 10 seconds | https://www.reddit.com/r/PicoXR/comments/1vlepgt/my_pico_4_ultra_is_having_freezes_every_10_seconds/ | 2026-08-11 | 周期性冻结故障样本 |
| So. 3 years later, and i still have the same mic issue. | https://www.reddit.com/r/PicoXR/comments/1x0bycu/so_3_years_later_and_i_still_have_the_same_mic/ | 2026-10-07 | Pico 麦克风长期问题，与 audio-guard 经验相关 |
| For those wondering, DroidDeck works with VR devices (Tested on Pico 4 Ultra) | https://www.reddit.com/r/PicoXR/comments/1x00n0f/for_those_wondering_droiddeck_works_with_vr/ | 2026-10-07 | DroidDeck 在 Pico 4 Ultra 可用 |
| Five years of developing my VR media player immerGallery, across five XR platforms | https://www.reddit.com/r/virtualreality/comments/1y7m5a6/five_years_of_developing_my_vr_media_player/ | 2026-11-30 | 独立播放器长期主义样本；黑五 36% off |
| I turned an IKEA PDF manual into a native mixed reality guide | https://www.reddit.com/r/virtualreality/comments/1y4g150/i_turned_an_ikea_pdf_manual_into_a_native_mixed/ | 2026-11 | PDF→代码生成 3D 零件的 MR 指南，与本仓文档工具方向同构 |
| VRmin: free open-source SteamVR on Quest from Mac (and Windows) | https://www.reddit.com/r/virtualreality/comments/1xty8cp/vrmin_a_free_and_opensource_way_to_play_your/ | 2026-11 | Mac 用户串流新选项，与本仓 macOS 工作流相关 |
| all eyes will be on Pico SpacePro now（u/slowlyun） | https://www.reddit.com/r/virtualreality/comments/1wrvfz6/all_eyes_will_be_on_pico_spacepro_now/ | 2026-09-27 | 发布前市场空档分析与社区愿望单 |
| Steamframe or Dream air or Pico Space Pro（u/Golmoriss） | https://www.reddit.com/r/virtualreality/comments/1wq7zcp/steamframe_or_dream_air_or_pico_space_pro/ | 2026-09-25 | 高端三选一购买决策；OLED 独立头显稀缺 |
| PICO Space Pro spotted in Japan radio certification（u/Deep-Caregiver-3662） | https://www.reddit.com/r/PicoXR/comments/1x2btxg/pico_space_pro_spotted_in_japans_radio/ | 2026-10-10 | 日本总务省认证库外观/拆解照片；认证番号检索方法 |
| Pico Swan (Space Pro) announcement delayed!（u/BleamX） | https://www.reddit.com/r/PicoXR/comments/1vx2vqi/pico_swan_space_pro_announcement_delayed/ | 2026-08-24 | 原定 9 月发布延期，引 X @Lunayian |
| PICO's next gen headset to cost about $2,500（u/Murky-Course6648） | https://www.reddit.com/r/PicoXR/comments/1vx74b4/picos_next_gen_mixed_reality_headset_to_cost/ | 2026-08-24 | 早期价格泄露 |
| Pico Space Pro possible price ($3000) and release date leaked | https://www.reddit.com/r/PicoXR/comments/1wtylga/pico_space_pro_possible_price_3000_and_release/ | 2026-09-30 | 发布前高价传闻 |
| The Ghost Howls：Pico unveils the Space Pro（全文） | https://skarredghost.com/2026/12/02/pico-space-pro-launch-price/ | 2026-12-02 | 【媒体】价格/SKU/规格/OS6/AI/Vibe Lab/Seedance/对比 AVP 最全英文报道之一 |
| OFweek 可穿戴：【评测】不到 300g，比 AVP 更清晰，主打 AI 的 PICO Space Pro 实测（追焦Focus XR/山子） | https://wearable.ofweek.com/2026-12/ART-8330-5011-30714885.html | 2026-12-03 | 【媒体实测】298/265g、计算盒 412g、13 传感器、PPD 45.82、6000 nits、VST 拖影、手势误触、多窗压力、650 款内容、Seedance ¥948–5988/年、80 分 |
| C114Pro 转 TechTimes：Pico Space Pro Sells in China… No Audit Exists | https://www.c114pro.com/terminal/220325.html | 2026-12-03/04 | 【媒体】定价复核、日限 1000 台、OS6 超 900 应用、安全审计空白与情报法背景 |
| PICO Space Pro 官方产品页（中国） | https://www.picoxr.com/cn/products/pico-space-pro/ | 2026-12-04 抓取 | 【官方】264g、SGS 舒适认证 95 分/超 2 小时（SH-CERT260807324-01）、3840×3552、3875 PPI、>45 PPD、EP4500 Pancake、dToF、眼/面追踪 |
| Build with AI - PICO Space Program（Devpost） | https://pico-space-program.devpost.com/ | 2026-12-04 抓取 | 【官方】窗口 11/18–2/1、$50k/32 奖/最高 $10k、647 参与者、两轨五奖类、模拟器、San Jose 决赛、资格地区 |
| gameport-project/gameport-app（GitHub） | https://github.com/gameport-project/gameport-app | 2026-12-04 核验 | 【社区数据】开源 49★，Quest/Pico/Android 玩 Steam 安卓版，2026-12-03 推送 |
| WiVRn/WiVRn（GitHub） | https://github.com/WiVRn/WiVRn | 2026-12-04 核验 | 【社区数据】1,900★ Linux 开源 OpenXR 串流，兼容 Pico Neo3/4 与 Galaxy XR |
| George-Bai-VDS/pico-space-pro-vrcft（GitHub） | https://github.com/George-Bai-VDS/pico-space-pro-vrcft | 2026-12-04 核验 | 【社区数据】Space Pro 的 PICO Connect VRCFT 兼容补丁，中英说明 |
| HN Algolia 检索 PICO Space Pro | https://hn.algolia.com/api/v1/search?query=PICO%20Space%20Pro&tags=story&hitsPerPage=20 | 2026-12-04 | 【社区数据】无相关 HN 故事（检索结果为 PICO-8/RPi Pico 噪声） |
| Pullpush Reddit 归档 API | https://api.pullpush.io/reddit/search/submission/ | 2026-12-04 | 【工具/数据】本报告 655 个历史帖来源；归档滞后至 2026-10-13 |

---

## 可落地的点子（按价值排序，写清做法与所需能力）

### 1. `spacepro hub`：把 Reddit 验证过的 PICO 工具链做成一键目录 + B3110 实测矩阵（价值最高，M 工作量）

- **Reddit 证据**：发布周新用户在同一帖里被反复指路 GamePort、DroidDeck、WinlatorXR、Virtual Desktop、WiVRn、gnirehtet、owomushi；这些工具分散在 Discord/YouTube/个人站，安装与兼容状态靠口口相传；`quest-homebrew.md` 已提出 hub 目录构想，本报告补充了**来自 Reddit 的需求频次与具体条目**。
- **做法**：在本仓 `internal/gaming` recipe 注册表之上新增 `hub/catalog.json`（字段：id/name/repo/license/category/tags/asset_pattern/sha256/min_os/`tested_devices{B3110,Pico4U}`/install_hint/post_install/reddit_threads）；CLI 增加 `spacepro hub search|install|update|list|doctor`，复用现有 adb/无线连接与 SHA-256 校验；首批收录 gameport-app、droiddeck（先做指引+APK 探测）、winlatorxr/hwxr、alvr、wivrn、artemis、moonlight-xr、pico-space-pro-vrcft、EasyUVCStreamer、scrcpy 配套，以及我们自己的 GazeDrop/HoloVoice/NetSight/Neon Coaster。每条目附"Reddit 口碑帖"链接与已知坑（如 GamePort 不支持 VRChat、WiVRn 协议版本必须严格一致）。
- **关键差异化**：建一个 `spacepro hub matrix` 实测表，在自有 B3110 上逐项记录 OS 6.3.0 安装、OpenXR runtime、编码器、16KB 对齐、眼/手/面追踪、延迟；向 ALVR/WiVRn/GamePort 上游提交设备 profile 与 issue/PR。Reddit 上"谁先给出 Space Pro 实测兼容表，谁就是社区入口"。
- **所需能力**：Go CLI 开发（本仓已有 recipe 框架）、adb/APK 处理、GitHub Release 资产匹配、真机测试时间；可由 1 名工程师 1–2 周出 MVP。

### 2. 隐私优先的"全本地空间 AI"打包叙事 + Devpost Agentic 赛道投稿（高价值，M/L）

- **Reddit 证据**：英文社区已有 "CCP Spy Pro" 信任叙事与"选哪个都被监控"的犬儒；同时 PICO 官方豆包被 OFweek 实测出"不能滑动商店、尚未拿到眼动落点"等能力边界；Devpost 专设 Best Use of Frontier Models 与 Best Use of Agentic Workflow 奖类，且明确鼓励 PICO CLI + Claude Code/Codex。
- **做法**：把 HoloVoice（端侧离线双语字幕+说话人锚定）、GazeDrop（局域网对视传文件/Agent 上下文胶囊+同意门禁）、NetSight（本地协议控制智能家居/摄像头）打包为一个可演示的"Local-First Spatial Agent Suite"参赛包：一条 2 分 45 秒实录视频突出"飞行模式下仍可用、无账号、无云"；README/商店描述首屏放隐私架构图与抓包/权限说明；用 `spacepro mcp serve` 把三个 daemon 暴露给 Claude Code/Codex，正好对应 Agentic Workflow 评审。海外 Devpost 截止 2027-02-01，时间充裕；中国区 12-19 可用同一作品的中文版本投 Space Program（注意双赛区主体/资格差异，见 [`pico-contests.md`](pico-contests.md)）。
- **所需能力**：现有四个仓库已成型；主要工作是材料包（Commit ID 锁定、30 分钟 soak、视频、隐私说明、Devpost 仓库邀请 `@picospaceprogram-judge`）与英文文案。

### 3. 双作品冲刺中国区 12-19：Neon Coaster 冲技术/创意奖 + 一个手势原生轻量 MR 小游戏冲"最佳创意创作者"（高时效，M）

- **Reddit 证据**：Vibe Lab 数百应用质量简陋但《我是哈士奇》《我是蜘蛛侠》（手势发射蛛网粘在真实物体上）等强钩子小游戏被媒体点名；Reddit 上过山车品类有持续讨论（[Epic Roller Coasters 更新帖](https://www.reddit.com/r/PicoXR/comments/1y4pnf5/epic_roller_coasters_release_notes/)、国区商店已有《高空冒险》）；Neon Coaster 已有双世界 WebXR + 舒适晕动 vignette + 透视座舱 + 离线 APK，且本仓有 spatial-lint/16KB 合规基础。
- **做法**：① Neon Coaster 按中国赛六维 rubric 补 30 分钟无崩溃 soak、真实实录 Demo、多窗口/空间锚点展示，投 Unity/OpenXR 赛道；② 新做一个 2–3 周可完成的手势原生 MR 小作品（候选："手势蛛网/光剑在真实房间物体上交互"或"厨房气味/声音触发的亲子 MR"式强钩子），主打跨赛道最佳创意；③ 两个作品都带 `【PICO Space Program 参赛作品】` 前缀走 Vibe Lab，并备齐 1024×1024 立体图标与两套海报（规格见 [`pico-contests.md`](pico-contests.md)）。
- **所需能力**：Unity/WebXR 开发、空间交互设计、真机验收；12-19 前每天一个冲刺节点。

### 4. Reddit 社区运营流水线：周更 build-log + 可复用"光学/性能测量套件"（中高价值，S/M）

- **Reddit 证据**：高互动帖的共同公式是"具体产物 + 数据/视频 + 坦诚求批评"（PiEEG、GamePort、Winlator、OverayDesk）；官方公告帖反而 0 评论（大赛帖）；发布周用户最想要的实测数据（真实 FOV/nits/重叠/眩光）目前只有第三方视频。
- **做法**：① 建立 `docs/research/claude-sweep/` 之外的**社区发布日历**：每个项目每周在 `r/PicoXR` 发一条"build log + GIF/短视频 + 开源链接"，标题用具体结果（如"我们把离线双语字幕跑在 Space Pro 上：100% 端侧、XX ms"），交叉发布 `r/virtualreality`、`r/OculusQuest`（工具类）、`r/augmentedreality`（透视/感知类）；② 做一个开源 **Space Pro 测量卡/测试 App**（或脚本化方案）：显示已知 FOV 标记网格、亮度灰阶、PPD 文字卡、眩光光源卡，配合 `spacepro xr capture-shot/video` 与 XR Profiling Toolkit 导出，产出可复现的 FOV/清晰度/帧率报告——既服务我们自己的验收，又是 Reddit 上会被收藏的工具帖；③ 参赛作品同步发 Devpost Updates 与 Reddit，直接积累 "Most Viral on Social" 奖项所需的公开互动证据。
- **所需能力**：内容制作（录屏/剪辑）、一个轻量 Unity/Android 测试场景、社区账号与持续运营；测量方法学需与现有 `SM8850P_OFFLINE_BENCHMARKS.md` 对齐。

### 5. 海外用户"中国版 Space Pro 上手指南"内容 + CLI 区域引导（中价值，S）

- **Reddit 证据**：美/欧/巴西用户在多个帖子追问"哪里买、能不能买、中国版会不会锁区、怎么装商店"；PICO 4 Ultra 美区绕行路径已有成熟社区经验但分散。
- **做法**：写一份英文公开指南（仓库 docs 或 GitHub Pages）：国行 vs 海外版差异、发货（12-06 起）、转运/进口、首次开机语言/账号区域选择、开发者模式与无线 ADB、GamePort/owomushi 等侧载路径、支付与商店限制的事实边界（不教规避监管，只陈述公开机制）；在 `spacepro doctor`/`preflight` 中增加"区域/账号/开发者模式"检查项；把指南作为 Reddit 帖子与 Devpost 资源。**注意合规**：不提供任何绕过地区支付/实名/内容监管的方法，只整理官方机制与社区公开经验，并标注待验证项。
- **所需能力**：文档与真机流程验证；可与 `pico-dev-account.md` 的双区账号内容互链。

### 6. 面向模拟/飞行玩家的 DP/串流验收包（中价值，M）

- **Reddit 证据**：DP 帖最高赞评论来自模拟玩家；r/hoggit、r/dcsworld 有持续 DCS 帖；社区已有 Pico Connect 码率/锐度经验与 gnirehtet/VD/WiVRn 方案。
- **做法**：在 `spacepro gaming` 增加 `dp-check`（检测官方拓展坞 DP 协商、分辨率/刷新率、是否压缩、延迟）与 `stream-wizard`（PICO Connect/Artemis/ALVR/WiVRn 自动探测 + 信道 149/有线回程/码率/锐度/gamma 预设），产出一份"Space Pro × DCS/Elite Dangerous"实测报告（帧率、码率、输入延迟、DP vs 无线对比），发 r/PCVR、r/hoggit、r/DCS。这与 [`streaming-display.md`](streaming-display.md) 的深度调研互补，且是 Reddit 上精准受众的高传播内容。
- **所需能力**：串流协议知识、真机+PC 环境、抓日志能力。

---

## 对现有项目的启示

### pico-space-pro-kit CLI（本仓）

- **recipe 目录应从"我们的四个项目 + 少数游戏工具"扩展为社区 catalog**：Reddit 证据表明用户的心智是"GamePort/DroidDeck/Winlator/WiVRn/VRCFT 我都要"，而本仓已有 `internal/gaming` 的注册表、资产匹配、SHA-256 校验与 `spacepro gaming install` 体验，最适合承接 `spacepro hub`（点子 1）。建议把每条 recipe 增加 `reddit` 口碑链接与 `tested_devices` 矩阵字段，并用 `spacepro system verify-apk` 做安装后校验。
- **把 Reddit 沉淀的设置经验固化为向导默认值**：Pico Connect 有线 H.264 高码率、锐度 65–75%、gamma 0.9、无线约 400Mbps、5GHz 非 DFS 信道 149、专用路由/有线回程、gnirehtet Java 版反向 tether——这些应进入 `spacepro wireless`/`gaming` 的 doctor 建议与文档（部分已有，如信道 149 与 audio-guard）。
- **新增发布周硬件现象的检查/记录项**：多窗口 4–5 个触发渲染压力（OFweek）、计算盒密闭口袋热限、VST 快速转头拖影、手势算法 12-02 版本大迭代——`spacepro doctor` 可加"系统版本/手势算法版本/热状态/窗口数"采集；`PITFALLS_AND_HARDWARE_BUGS.md` 应补这批发布周媒体/社区观察并标注证据等级。
- **研究流程资产化**：本次验证的"Reddit HTML + Ego browser 提取 + Pullpush 归档"组合可沉淀为 `scripts/research/` 下的可复用脚本（本次脚本在 `/tmp/claude-takeover/research-scripts/`，未写入仓库；如需要可由主会话整理进 `scripts/` 或 skills），供后续舆情 sweep 复用。
- **MCP/Agent 叙事对齐赛事**：`spacepro mcp serve` 已是 Agent 友好面；Devpost "Best Use of Agentic Workflow" 要求演示"用 AI coding agent + PICO CLI 构建"，本仓本身就是最好的参赛证据（CLI + MCP + 技能 + 零接触 provisioning）。

### GazeDrop XR

- Reddit 的隐私焦虑与"局域网/无账号"偏好是 GazeDrop 的天然战场：建议在英文介绍中把 X25519 + 四符号 Cyber-Sigil、Consent Gate、仅广播仓库名/分支、无云端中继写成首屏信任卖点，并准备一条"在 r/PicoXR 现场演示对视传文件"的短视频帖。
- 功能上可吸收 `quest-homebrew.md` 已提的方向：投递 APK/工具包后一键调起 PackageInstaller，使 GazeDrop 成为黑客松/办公室现场的**点对点 hub 分发通道**（与 `spacepro hub` 联动：`hub install` 支持 `gazedrop://` 来源）。
- 参赛定位：GazeDrop 的 `.agctx.json` Agent 上下文胶囊 + `gazedrop mcp` 是 "Best Use of Agentic Workflow" 的强候选；中国区可投"最佳创意创作者"或工具赛道。

### HoloVoice XR

- 发布周 Reddit 评论区的多语言现象（德语"我会先看看 Pico 商店"、法语讨论价格、葡语/西语帖）与跨国会议/无障碍刚需一致；端侧离线架构直接回应隐私帖情绪。
- 建议补一条面向 Reddit 的实测内容：在 Space Pro 上飞行模式演示中英双语说话人锚定字幕，给出延迟/功耗/模型体积数据；并与本 sweep 的 [`captions-offline.md`](captions-offline.md) 技术调研互相引用。
- 历史赛事获奖谱系中无障碍/听障类是甜区（见 [`pico-contests.md`](pico-contests.md)），HoloVoice 应在参赛材料中强化无障碍场景与真实用户流程。

### NetSight MR

- Reddit 极客文化对"黑客视野/开源硬件/真实协议"买账（PiEEG、IKEA MR 指南、HomePanel 类讨论在既有文档中已记录）；NetSight 的多协议真实控制 + 长按安全门禁与这种审美一致。
- 建议增加 XR 串流/追踪服务发现适配器（ALVR/WiVRn/PICO Connect/VRCFT UDP、GamePort 不适用网络发现但可识别已安装包），把"同一局域网里的 Space Pro 是否在跑 WiVRn/VRCFT"纳入 Kiroshi 雷达；这与 `quest-homebrew.md` 的建议一致，本报告补充了 Reddit 侧的需求证据。
- 内容营销可做"NetSight 发现并控制一间真实智能家居/机房"的 60 秒视频，发 r/homeassistant、r/PicoXR、r/selfhosted。

### Neon Coaster XR

- 过山车/眩晕舒适是 Reddit VR 永恒话题，且 Space Pro 的轻量化（264g）+ 舒适认证（SGS >2h）让长时间乘坐类体验更成立；Neon Coaster 的 Comfort Vignette、坐姿启停、透视座舱应在 Reddit 帖中用"晕动症友好"数据/选项演示。
- 双世界（Night-City 2077 / Arcane Castle Express）+ WebXR 与离线 APK 双形态，适合中国区比赛（Unity/OpenXR 赛道需确认 APK 构建路径）与 Devpost（可报 Best XR App Port / Unity Track；WebXR→PICO 的移植叙事）。
- 传播上配合点子 4 的测量套件，给出帧率/帧时间实测（README 已有"frame timing 待测量"的诚实标注，应在真机补齐）。

### Persona / Buffin / OpenLark 客户端

- Reddit 空间办公信号明确：OverayDesk 单帖 39 分、用户追问 4K/屏与 Space Pro 适配；PICO 官方豆包的"看我所看"但不能操作页面/未接眼动落点（OFweek 实测）留下了**第三方 Agent 空间助手**的空位。Persona/Buffin 的 PICO 空间模块与 OpenLark 的会议/文档能力应组合成"空间办公 Agent"叙事：多屏 + 会议字幕（联动 HoloVoice）+ 飞书/Lark 文档/消息的空间面板。
- 隐私叙事同样适用：OpenLark 走用户自有本地后端与企业授权，不经过 PICO/字节云；在英文社区需谨慎表述企业场景（公开报告不涉及任何公司内部信息），以"self-hosted Lark/Feishu client"的开源形态对外。
- 参赛可走 Devpost "Best Mobile App Port"（现有 Android 客户端移植）或 Agentic Workflow；中国区注意企业/个人主体与 COI 合规（[`pico-contests.md`](pico-contests.md) 已详述）。

### 空间小游戏矩阵

- Reddit/Vibe Lab 信号表明：**手势原生、一个强钩子、3 分钟可懂、买断低价（国区 ¥18–69 区间）**的小作品最容易获得自然传播；避免与商业大作拼内容量。
- 建议优先验证三个钩子：① 真实物体交互的手势蛛网/光剑（利用眼手交互 + 空间网格）；② 基于真实环境的"测量/贴画/解谜"工具型小游戏（呼应 AirScan/金冉画板等商店验证过的需求与 OS6 文档的四个可复现项目）；③ 亲子/教育向多感官体验（Scentsorium 证明该方向在 Reddit 能获得官方账号点赞）。
- 所有小游戏统一接入本仓的打包/签名/素材规格与参赛前缀流程，并在发布时同步 Reddit build-log；定价与变现参照 [`monetization.md`](monetization.md) 的小品类基准（日本独立开发者 Chupa Chupa VR 年利润约 $3.3 万的案例）。

---

## 待验证

1. **量化评测视频中的实测数值**（真实 FOV 测量、过镜 nits、双目重叠、眩光、与 Quest 3/Vision Pro/Pico 4 Ultra/Galaxy XR/Pimax 的对比表）：对应 [r/virtualreality 帖 1ybp871](https://www.reddit.com/r/virtualreality/comments/1ybp871/really_good_review_of_the_pico_space_pro_shows/) 与其引用的 YouTube 评测；需用 `yt-dlp --write-auto-subs` 转写字幕或观看核验，本报告只记录了评论区用户估算（有效约 150 nits）。
2. **芯片确切型号与命名**：媒体存在 "Snapdragon Reality Elite" / "Snapdragon 8 Elite Gen 5" / 本仓 SM8850P 三种口径；需真机 `adb shell getprop` / 内核日志与官方规格页最终确认。
3. **价格与捆绑的区域差异**：¥699 手柄是否在首发期随主机附赠（媒体称首发附赠控制器+配镜垫，Reddit 汇总单列 ¥699）；海外定价（€2,500/$3,000 均为用户/站点推测）与 DP 盒是否标配/另售，待 2027 海外官网或 CES 信息。
4. **中国版海外使用的账号/商店/支付限制**：Reddit 上"可能锁区"与"除购买外一切可用"两种说法均无官方文档；需用中国版真机 + 海外网络/账号实测（本仓已有首批真机，可做只读验证）。
5. **Space Pro（B3110）对社区工具的兼容性**：GamePort/DroidDeck/WinlatorXR/ALVR/WiVRn/VRCFT 补丁在 OS 6.3.0 的实际安装与运行（尤其 16KB 原生库对齐、PICO OpenXR runtime 扩展、眼/面追踪权限、VRChat 保护冲突）；`quest-homebrew.md` 与本报告均将其列为首要实测项。
6. **Reddit 分数与评论数的时效性**：本报告快照于 2026-12-04，发布周帖子仍在涨分；官方大赛帖（1y3vquu）0 评论可能随每周 Live Session 变化；Devpost 参与者 647 为抓取时数字（同 sweep 早先报告记录 646；2026-12-04 事实核查稍后重新抓取 Devpost 页面显示 651，属同日正常增长，$50,000 奖池、32 个获奖名额、各奖项金额经独立重算一致）。
7. **Pullpush 归档缺口**：归档 API 数据滞后至 2026-10-13 且评论接口在批量请求后 429；12 月发布周的 Reddit 讨论以 Ego 浏览器实时 HTML 提取为准，但未覆盖登录后可见的全部评论与 `r/PCVR` 等版的全部新帖分页。
8. **poLight TLens 自动对焦镜片、传感器大 3 倍**等供应链说法仅来自 Reddit 评论/评测视频转述，未获 PICO 或 poLight 官方确认。
9. **HN 与英文长文社区的后续发酵**：截至 2026-12-04 HN 无相关帖；随着海外 2027 上市与 CES，`r/VisionPro`、HN、`r/AndroidXR` 的讨论量可能快速变化，建议赛前（12-19 前）再扫一次。
10. **WebSearch 共享预算在本次调研中耗尽**（同会话多 Agent 共用 200 次额度），WebSearch 仅完成 5 次查询；本报告主要依赖 Reddit 实时页面、归档 API 与直接抓取，检索广度已由 40+ 来源覆盖，但搜索引擎侧的补充发现（如更多评测视频、X 原帖）可能不全。
