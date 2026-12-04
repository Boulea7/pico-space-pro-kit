# INTENT_GAPS 20261204 — 16 节缺口合并对账报告（公开版）

- 合并日期：2026-12-04（CST）。
- 来源：`/tmp/claude-takeover/gaps/` 下 16 份分节对账：A-cli、B7-unlock、C-games、D-clones、E1-cast、E2-audio、E3-wireless、E4-dock、E5-stream、E6-macxr、E7-periph、F-knowledge、G-research、H-biz、I-design、J-process。已逐份用 cat 通读全文，未猜读、未省略。
- 排序依据：`~/Developer/Personal/pico-private-notes/INTENT_MAP.md` 第 459–479 行「用户最在意的 Top 15」。
- 性质：本件是对账合并与执行编排，不新增设备操作；源审计全程只读（只读 adb、只读 gh、文件核查），未安装、未启动应用、未改设置、未推送文件。
- 脱敏：全文不含 IP 地址、设备序列号、内部主机名/群名、人名、令牌/Cookie/密钥；设备以型号代号 B3110 指代，路径用 `~` 或仓库相对名。

## 一、总览表

符号：✅ 已完成且有可复核证据｜🟡 部分完成（产物或证据在，验收/合流/闭环未完成）｜❌ 未做｜❓ 无法核实。

计数取自各分节报告自报，合并方逐条加总：16 节共 114 个可验收条目，合计 ✅ 45、🟡 62、❌ 7、❓ 0。F2 内「怎么打开数据扩展」一子项为 ❓（整条 F2 计 🟡）。

| 节 | 条目数 | ✅ | 🟡 | ❌ | ❓ | 最关键未闭合 |
|---|---:|---:|---:|---:|---:|---|
| A 工具链与 CLI | 15 | 10 | 5 | 0 | 0 | 官方 pico-cli 未装；mcp install 分支未合；root/Unity/DP 复测待授权或硬件 |
| B7 自动解锁与授权 | 2 | 0 | 2 | 0 | 0 | 佩戴守护从未安装；修复 PR 未合并；Watch 与 1Password 佩戴闭环未验 |
| C 游戏 | 4 | 0 | 4 | 0 | 0 | 全机无 1800s soak；无佩戴前台验收；2077 内部标识残留 102 行 |
| D 商店复刻 | 3 | 0 | 2 | 1 | 0 | Depthray 复刻无仓无代码（D1）；新仓发布刚收尾；全量 API 台账缺 |
| E1 投屏 | 11 | 4 | 6 | 1 | 0 | FLV 断流保活未落地（E1.10）；接收端、60fps、B 站开播未验收 |
| E2 音频与麦克风 | 4 | 1 | 3 | 0 | 0 | 无一次真实双端会议音频签收；抢麦根因配置仍在 |
| E3 无线对齐 | 5 | 1 | 4 | 0 | 0 | parity-check 命令未实现；原生 Layer2 配对未闭环；断线保活缺 |
| E4 坞与外接显示 | 7 | 4 | 2 | 1 | 0 | Windows 经坞验收未做（E4.4）；Mac→DP IN 4K60 未测；HDMI 30Hz 根因未定 |
| E5 串流与家庭网络 | 3 | 0 | 3 | 0 | 0 | 国行环境无 6GHz；握手速率未做优化对照；网络反馈包未成稿 |
| E6 Mac 互通 | 5 | 1 | 4 | 0 | 0 | 统一能力清单与数据扩展指南缺；root 生命周期未实现；成套 parity 未验 |
| E7 外设与主机 | 2 | 0 | 2 | 0 | 0 | 主机手柄与 Remote Play 零实测；官方手柄腰带到货调试零归档 |
| F 知识沉淀 | 11 | 8 | 3 | 0 | 0 | PIT 统一台账、FLV guard、视频台账、OpenLark 实践索引缺 |
| G 调研 | 12 | 8 | 4 | 0 | 0 | 历史帖与仓库 issue 挖掘缺；XR 组件库未集成；内部知识裁决待用户 |
| H 商业与比赛 | 7 | 0 | 3 | 4 | 0 | 报名、账号、上架、案例、提交全未做；雇主合规口径是总闸门 |
| I 设计系统与质量 | 10 | 1 | 9 | 0 | 0 | 统一令牌未嫁接在途客户端；d5 图标未出包；kit PR#1 未合；真机视觉验收缺 |
| J 协作流程 | 13 | 7 | 6 | 0 | 0 | Draft PR 待转；清理待授权；AGY 模型策略未落盘；并发规模待决策 |
| 合计 | 114 | 45 | 62 | 7 | 0 | — |

七个 ❌ 明细：D1 Depthray 开源复刻未建仓；E1.10 投屏 HTTP-FLV 断流自动检测保活未落地；E4.4 Windows 经拓展坞在头显看到桌面未验收；H1 大赛报名与交件、H2 获奖与奖金动作、H3 开发者账号申请与商店上架、H5 官方 good case 投递均为零。

总体判断：产物层（超级 CLI、145+ 份文档、13+ 个自研应用、10 个新开源仓、调研与 QA 证据、四视角评审体系）完成度高，多数有测试、CI 或真机 SHA 读回证据；动作层（发布收尾、报名、账号、外发反馈、PR 合并）与现场层（佩戴验收、30 分钟 soak、外设配对、硬件切换、真实会议）集中卡在用户授权与设备时间窗。16 节中 13 节无 ❌，但没有任何一节的全部条目达到可签收。

排序方法：队列以 Top15 名次为基础权重，乘以未完成度（❌=3、🟡=2、✅=1）与时间紧迫系数（2026-12-06 金陀螺截止 ×2；2026-12-19 中国区截止 ×1.5）；同一诉求内把 Claude 可独立交付的工作包排在用户闸门之前。Q01–Q40 中 Q01–Q38 为 Claude 可立即独立完成（是），Q39、Q40 为必须用户在场或本人操作的闸门项（否），其去重清单见第三节。

---

## 二、执行队列（Q01–Q40）

**Q01 生成缺口索引与「一缺口一 haiku agent」修复波 workflow**
- 做什么：把 16 份报告各节 A 段动作去重，生成 `gaps/INDEX.md`（动作、依赖、可否无设备执行、验收命令），并按 `/tmp/claude-takeover/_wf_script_extract.js` 的 parallel + `model:'haiku'` 形态生成修复波脚本，先派文档/测试/本地构建/只读核查项。
- 为什么：Top15 #1（并行拉满、方向不丢）与 #11（回扫全部提示词并补完）；本次合并本身就是该波的编排步骤。
- Claude 可独立完成：是
- 涉及目录：`/tmp/claude-takeover/gaps`、`~/Developer/Personal/pico-space-pro-kit-claude`
- 验收方式：INDEX 覆盖全部 A 段动作（≥40 条）；workflow 干跑给出分派清单与每条验收命令；不触发任何外部写。

**Q02 核对 10 个新仓公开发布收尾与尾注/泄漏扫描**
- 做什么：只读复核发布进程已结束、10 个新仓（vibelab-starter、wordspace、cloudbreath、gaze-repel、lamp-letters、meme-museum、focusspace、tracespace、laser-party、spatialfiles）均已公开；比对远端 SHA 与 `/tmp/claude-takeover/sha-map/*.tsv`；复跑 `prepush_scan.py` 与各仓 zero-leak 审计；核对海报中的仓库链接可打开。
- 为什么：Top15 #14（开源复刻与平权）与 J10；D/H 审计 13:05 所见「无 remote」是发布在途的时间差，合并时已实测 10/10 PUBLIC（13:02–13:04 CST）。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/{tracespace-xr,focusspace-xr,spatialfiles-xr,wordspace-xr,cloudbreath-xr,gaze-repel-xr,lamp-letters-xr,meme-museum-xr,laser-party-xr,vibelab-starter}`、`/tmp/claude-takeover/sha-map`
- 验收方式：一份发布核对 JSON（仓名、可见性、远端 HEAD、与 sha-map 新 SHA 一致性、尾注计数 0、泄漏扫描结果）。

**Q03 整理金陀螺申报包（12-06 截止，最紧窗口）**
- 做什么：按 `CONTEST_LEDGER.md` §4 把 Neon Coaster 的 14 类目映射、现有短片、海报、`android/vibelab.yaml` 整理为 `contest/jintuoluo/` 可粘贴材料；维护回执登记区与倒计时。
- 为什么：Top15 #14（商业闭环、参赛赚钱）与 H2；金陀螺报名 2026-12-06 截止，距今不足 2 天，报名主体信息只能用户填。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/neon-coaster-xr`、`~/Developer/Personal/pico-space-pro-kit-claude/docs`
- 验收方式：字段表逐项有素材路径；片/海报可打开；生成「用户只需填主体信息并提交」的一页清单。

**Q04 起草雇主合规（COI）问询函与参赛路径选项**
- 做什么：写 `docs/handoff/COI_INQUIRY_DRAFT.md`：岗位与赛事规则冲突点、三路径（A 以员工身份参评并取得书面口径／B 仅开源展示不参赛／C 外部组队）、各自后果与待填信息；只成稿不发送。
- 为什么：Top15 #14 与 H 节共同硬闸门；用户为设备厂商在职员工，COI 书面口径未落地前，报名、提交、Vibe Lab、收款、社媒全部冻结。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/pico-space-pro-kit-claude/docs/handoff`
- 验收方式：问询函可直接转发合规/HR；三路径清单含决策所需全部事实；不含任何个人敏感字段。

**Q05 中国区大赛交件包：字段表、≤180s 真实片、本地 tag 模板**
- 做什么：为 5 款主推（WordSpace、专注舱、眼神退退退、云息、灯下回信）生成每作品 `contest/REGISTRATION_FIELDS.md`（姓名/手机/邮箱留空）；用 ffmpeg 从各仓 store/media 与 QA 素材剪 ≤180s 真实片并 ffprobe 核验；生成 `contest-cn-2026` 本地 tag 方案与 SHA256/签名登记模板（不推 tag）。
- 为什么：Top15 #14 与 H1；中国区截止 2026-12-19 09:00，备料已达可提交，缺的是用户账号动作与成片。
- Claude 可独立完成：是
- 涉及目录：`~/Downloads/PICO-XR-QA-2026-12-04/SpaceProgram`、各新仓 `store/` 与 `docs/media`、KCL `docs/contest`
- 验收方式：每作品字段包齐全；成片时长/分辨率经 ffprobe 记录；tag 与 SHA 模板可在交件时一键锁定。

**Q06 开发者上架包与签名/隐私补丁**
- 做什么：为 GazeDrop 与 5 主推生成 `store/STORE_SUBMISSION_PACK.md`（中英字段、审核复现说明）；补齐隐私草案三项（眼动权限用途、深链、数据存储地点）；出 Gradle release 签名改造（从 `keystore.properties`/环境变量读密钥，缺省回退 debug 并告警，不接触密码）；跑 spatial-lint、preflight、zero-leak 并归档。
- 为什么：Top15 #14（上架赚钱）与 #6（真实数据、真实流程，不要演示态）；H3 账号注册是用户动作，但材料与工程补丁可先完成。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/pico-space-pro-kit-claude`、`~/Developer/Personal/gazedrop-xr` 等在途仓、`~/Downloads/PICO-XR-UI-2026-12-04/上架准备`
- 验收方式：签名补丁后 debug 构建与单测通过；提交包字段与隐私项完整；审计 JSON 归档。

**Q07 Depthray 对标复刻 Slice-0 本地建仓（OpenStereo-XR）**
- 做什么：建 `~/Developer/Personal/openstereo-xr`（git init、Apache-2.0、README/THIRD_PARTY_NOTICES/CI，模板取 vibelab-starter）；从 kit `examples/stereo-viewer`（MIT）抽取深度/DIBR 内核并保留归属；按 `DEPTHRAY_COMPARISON.md` §2 写 `docs/MAPPING.md`；实现 Slice-0：Media3 硬解、SBS/OU/180/360 布局、SAF/USB、眼序按文件记忆、基础控制、中英双语、多窗；跑单测与 assembleDebug 产出 release APK+SHA256（只落本地）。
- 为什么：Top15 #14（开源复刻收费应用、平权）与 D1 ❌；调研与取证齐备，唯独无仓无代码。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/openstereo-xr`（新建）、`~/Developer/Personal/pico-space-pro-kit/examples/stereo-viewer`、KCL `docs/clones/DEPTHRAY_COMPARISON.md`
- 验收方式：`./gradlew testDebugUnitTest assembleDebug` 绿；APK SHA256 登记；许可分轨复核（FFmpeg LGPL/GeckoView MPL/GPL 代码零拷贝）。

**Q08 第二批复刻开工：PhotoSpace 与 FitCounter/SpatialPuzzle 规格**
- 做什么：建 `~/Developer/Personal/photospace-xr`（相册懒加载、SBS/JPS/MPO 识别、眼序记忆、MR 相框锚定，复用 stereo-viewer 深度输出）；派 haiku 子代理把 Depthray 评论与 `pico-sweep2` 差评转成 FitCounter、SpatialPuzzle 的 SPEC 与回归验收项，评估 SpatialPuzzle 与 PhotoSpace 共壳；复跑发布干跑门禁。
- 为什么：Top15 #12（idea 应用做到极致）与 D2 🟡；RANKING 前 5 中 4 款已建成，#4/#7/#8 等候选未开工。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/photospace-xr`（新建）、`/tmp/claude-takeover/pico-sweep2`、KCL `docs/clones/RANKING.md`
- 验收方式：PhotoSpace 测试与 Vibe Lab 检查器 0 FAIL；两份 SPEC 含可追溯差评条目；干跑与泄漏审计通过。

**Q09 官方 good case 案例投递包与案例片**
- 做什么：制作 `docs/creator/OFFICIAL_CASE_PACK.md`（项目故事、六维评分亮点、真机证据索引、一条命令复现、脱敏截图 contact sheet、中英一页 pitch），用 ffmpeg 从 QA 产品评审目录与各仓 media 剪 2–3 分钟案例片；成稿放本地供审，不发送。
- 为什么：Top15 #14 与 H5 ❌；用户明确要求为官方提供优秀案例，目前零投递。
- Claude 可独立完成：是
- 涉及目录：KCL `docs/creator`、`~/Downloads/PICO-XR-QA-2026-12-04/产品评审`、`/tmp/claude-takeover/pr-media`
- 验收方式：案例包每亮点挂证据路径；案例片 ffprobe 核验；过 zero-leak 扫描；发送动作留第三节。

**Q10 12 月发布日历与变现主页文案**
- 做什么：把 `docs/creator/story/` 19 期中英提示词排成 12 月发布日历；从现有素材剪 15–60s 钩子切片与 ≤3min 完整片；起草爱发电/GitHub Sponsors 主页与 B 站/抖音/小红书/视频号文案（不建账户、不发布）；建平台数据归档表模板。
- 为什么：Top15 #14（想尽办法赚钱）与 H4 🟡；计划与资产齐备，零变现动作。
- Claude 可独立完成：是
- 涉及目录：KCL `docs/creator`、`docs/MONETIZATION_PLAN.md`
- 验收方式：日历覆盖 12 月每一期；文案与切片落盘且过脱敏扫描；无任何账户写操作。

**Q11 实现投屏断流保活 cast keepalive / flv-guard**
- 做什么：在 KCL 泳道分支的 `internal/cast` 新增 keepalive 子命令：周期探测 FLV 游标、cast_status 与 OBS 媒体状态；断流时按「重发 `/api/cast_initiative`（复用整数业务码判定）→ 必要时经 obs-websocket 重启媒体源」恢复；支持 `--interval`、退避、`--install-launchagent`（plist 模板入仓）；用 httptest 覆盖 200 与业务码 -2/-4/404 及恢复序列；同步补 `flv-guard` 周期监测与 JSONL 事件。
- 为什么：Top15 #15（投屏流畅不断）与 E1.10 ❌、F2 缺口 3；两次断流均靠人工恢复，CLI_PROPOSALS 已列待建。
- Claude 可独立完成：是
- 涉及目录：KCL `internal/cast`（主树 wireless/cast 有 Codex 单一写入约定，只在泳道分支提 PR）、`docs/handoff/CLI_PROPOSALS.md`
- 验收方式：`go test ./...` 与新单测全绿；`make audit`/zero-leak 通过；命令对模拟断流夹具完成恢复序列。

**Q12 投屏三段只读验收脚本与 sample-check 复跑**
- 做什么：组合 `obs-metrics.mjs`、`flv-cadence.py` 与 `spacepro cast sample-check`，写 `cast-acceptance.sh`：源 PTS/画面变化、OBS 统计、音频块指标三段汇总；对受控运动与测试音标定片复跑 `--min-motion-fps 55 --seconds 8 --require-audio`；只读核对 OBS 场景文件的投影窗与媒体源配置。
- 为什么：Top15 #15 与 #9（真机/受控视觉验收）；E1.1/E1.2 的接收端验收需要可重复脚本。
- Claude 可独立完成：是
- 涉及目录：`~/Downloads/PICO-XR-QA-2026-12-04/投屏`、`~/Developer/Personal/pico-space-pro-kit`
- 验收方式：脚本 `bash -n` 通过；对标定片输出 ok=true 且运动帧率达标；场景核对结果归档。

**Q13 PicoCast 60fps 上限取证与采集侧 126 帧全同定位**
- 做什么：在 `pico-apk-strings/` 与 `Settings.java.txt` 检索 `WEB_ABR_TARGET_FPS`、`sourceFps`、`renderInterval`，给出是否存在 60 档的结论与文件:行证据；扩展 flv-cadence 做 ABR 参数对照采样；复查合成源工程的独立 display ID 选择，定位 scrcpy 1080p60 相邻画面变化为 0 的采集侧原因；汇总「90Hz 面板 vs 30fps 投屏源」证据页。
- 为什么：Top15 #15（30 底线已达、争取 60）与 E1.2/E1.8 🟡；60fps 从未在真机链路达成。
- Claude 可独立完成：是
- 涉及目录：`/tmp/claude-takeover/pico-apk-strings`、`/tmp/claude-takeover/Settings.java.txt`、QA04 `投屏/合成源`
- 验收方式：结论带可复跑命令与证据行；若确认封顶，产出可选高帧率路线（PDC/DP-PCVR）的对比说明。

**Q14 投屏音频路由文档与双端验收脚本**
- 做什么：汇编 PITFALLS §3.5 与 TOOLCHAIN §4.2 成 `docs/CAST_AUDIO_ROUTING.md`（S60 为会议输入、输出走耳机或 Mac 扬声器、OBS 关监听、会议不勾共享音频、回声排查清单、设备矩阵）；写 `e2-audio-acceptance.sh` 串联 `audio-guard audit --prefer-mic S60`、CoreAudio 只读探针与 sample-check `--require-audio`，输出汇总 JSON。
- 为什么：Top15 #8（麦克风不被抢占、自己声音不外放）与 #15（投屏要有声音）；E2.1 🟡 的工具与拓扑已就位，缺文档入口与验收脚本。
- Claude 可独立完成：是
- 涉及目录：KCL 与主仓 `docs`、`/tmp/claude-takeover/gaps`
- 验收方式：文档过链接检查；脚本对当前链路实测输出 ok（审计时 sample-check 已 80/80 音频块有信号）。

**Q15 有线/无线同条件投屏对照脚本与回环底层考证**
- 做什么：写同一合成源、同时长、同指标的 USB/WiFi-tailcat 两列对照采样脚本；只读检查 `com.boulea7.spacepro-wireless.plist` 与 `internal/wireless/bridge.go`，查清回环端口 13342 底层是 tailcat 隧道还是 adb forward 并在 WIRELESS 文档补端口归属；现在即可只读跑 `wireless status --wifi-only --json` 与 `cast flv-check` 存证。
- 为什么：Top15 #10（无线对齐有线）与 #15；E1.11/E3.3 缺同条件 A/B 表，且 00:58 流量底层无直接记录。
- Claude 可独立完成：是
- 涉及目录：`~/Library/LaunchAgents/com.boulea7.spacepro-wireless.plist`、KCL `internal/wireless`、QA04 `投屏`
- 验收方式：脚本产出两列 JSON 模板；文档明确三回环端口（15555 ADB/12222 SSH/13342 FLV）归属。

**Q16 拓展坞 B1–B14 矩阵空表、DP 预检与三侧对时采集包**
- 做什么：按 `DOCK_AND_DISPLAY_GUIDE.md` §8.2 生成可填矩阵与 B5（Mac→DP IN）只读预检脚本（EDID/链路/模式枚举，不切换）；写 `cadence-capture.sh` 在停顿窗口并行采 display-check、SurfaceFlinger latency、logcat 时间窗、system_profiler，输出脱敏时间戳包；整理 HDMI/USB-C/编码/呈现五列根因决策表。
- 为什么：Top15 #5（4K60+三屏、HDMI 30Hz 卡顿根因）与 E4.1/E4.2 🟡；硬件窗到来前应把全部采集工具备好。
- Claude 可独立完成：是
- 涉及目录：`/tmp/claude-takeover/gaps`、KCL `docs/DOCK_AND_DISPLAY_GUIDE.md`、`examples/display-cadence`
- 验收方式：脚本 `bash -n` 并只读试跑；矩阵字段与 guide 一致；根因表每格标证据/排除/待验。

**Q17 Windows 经坞验收 Runbook 与基线摘要**
- 做什么：写 `E4.4-Windows-B9-runbook.md`（接线、Windows 显示设置/dxdiag 记录项、坞实体键单次切换与 2–4 分钟等待、头显外部输入入口、脱敏截图命名、头显侧只读核验命令）；把现有 Windows JSON 整理成无 PII 基线摘要与 B9 待补字段清单。
- 为什么：Top15 #5 与 E4.4 ❌；验收动作从未发生，但 Runbook 可先交付，用户硬件窗照单执行。
- Claude 可独立完成：是
- 涉及目录：`/tmp/claude-takeover/gaps`、`~/Downloads/PICO-XR-QA-2026-12-04/Windows`
- 验收方式：Runbook 步骤可由非作者照做；基线摘要只含显示能力字段、无主机名/账号信息。

**Q18 泳道文档拆 docs-only PR 合流**
- 做什么：把仅存在于 KCL `claude/takeover-board` 的 DOCK_AND_DISPLAY_GUIDE、WIRED_VS_WIRELESS_PARITY、BUG_REPORTS、CAPABILITY 类文档按主题拆成 docs-only 分支/PR 推向主仓；先解决该分支领先 origin/main 约 92 提交无 PR、kit PR#1 混杂无线代码与白玻璃材料的问题；过 zero-leak 与文档链接检查。
- 为什么：Top15 #3（开源 kit 知识库）与 #5；E5.3/E3.3/F5 反复指出最新文档未合主树，公开仓读者拿不到。
- Claude 可独立完成：是（建分支、提交、开草稿 PR；合并留授权）
- 涉及目录：`~/Developer/Personal/pico-space-pro-kit-claude`、`~/Developer/Personal/pico-space-pro-kit`
- 验收方式：每个 docs PR 仅含文档与必要脚本；CI/泄漏审计通过；PR 描述列清来源与脱敏口径。

**Q19 搜寻 12-03 雷电直连高刷原始读数**
- 做什么：在 QA-2026-12-03、`/tmp/claude-takeover`、`~/Developer/Personal/pico-xr-qa-m7_y8f7h` 等允许目录检索 12-03 雷电 5 直连 ≥60/可能 90Hz 的原始读数文件；找到则固化为 E4.2 的 B8 基线，找不到则在矩阵中标注该线索无原始证据。
- 为什么：Top15 #5 与 E4.2；「前一日直连 ≥60」是判断坞 HDMI 30Hz 是坞/线/EDID 问题的关键对照。
- Claude 可独立完成：是
- 涉及目录：`~/Downloads/PICO-XR-QA-2026-12-03`、`/tmp/claude-takeover`、`~/Developer/Personal` 下指定 QA 目录
- 验收方式：检索命令与命中清单归档；结论二选一（固化基线或标注无证据），不臆造读数。

**Q20 抢麦配置根治脚本与双守护源合并**
- 做什么：写 `fix-pico-change-default-mic.sh`（先备份 PICO Connect 的 settings.json 到 gaps 证据目录，再用 `python3 -I` 把 `audio.changeDefaultMic` 置 false，不打印文件其余内容；检测 PICO Connect 进程并提示窗口）；比对仓内 `internal/mac/audio_guard_swift.go` 内嵌 Swift 与运行中的仓库外 `s60-mic-guard` 实现，统一为单一嵌入源，补 LaunchAgent 安装/自启测试，`go test ./internal/mac/...` 并重建 spacepro。
- 为什么：Top15 #8（强诉求、用户称已不想强调）与 E2.3 🟡；守护今日仍在 262 次自愈干预，根因配置未除、两份守护未合并。
- Claude 可独立完成：是（脚本、合并、测试、构建；实际改配置与重装 LaunchAgent 需用户窗口授权）
- 涉及目录：`~/Library/Application Support/PICO Connect TMP/settings.json`（只读核对）、KCL/主仓 `internal/mac`、`~/Library/LaunchAgents/com.boulea7.s60-mic-guard.plist`
- 验收方式：脚本 dry-run 输出变更计划；合并后 Go 测试绿；新二进制版本与守护源一致。

**Q21 麦克风守护日志统计与音频长测记录器**
- 做什么：写 `s60-guard-stats.py` 解析 `~/Library/Logs/s60-mic-guard.log`，输出干预次数与近 24 小时分布的脱敏 JSON；写 `e2-audio-cadence.py` 复用 FLV/AAC 解析与 sample-check 的 100ms 块指标，输出音频包间隔与缺口分布；写 30 分钟音频 soak 记录脚本（ffmpeg 录指定输入到 /tmp 后跑 sample-check）；在 `internal/cast` 补长音频缺口回归用例。
- 为什么：Top15 #8 与 E2.2 🟡；「工具与成因修复到位、结果未验收」，需要可在真实会议时直接运行的测量器。
- Claude 可独立完成：是
- 涉及目录：`~/Library/Logs/s60-mic-guard.log`（只读）、KCL `internal/cast`、`/tmp/claude-takeover/gaps`
- 验收方式：统计脚本对真实日志产出 JSON（今日已见 262 次恢复记录）；新回归用例通过；记录器干跑可用。

**Q22 PICO 抢麦缺陷英文反馈包**
- 做什么：把 PITFALLS §1.1 的官方级缺陷专条抽成 `docs/vendor-feedback/pico-ps-server-mic-grab.md`（现象、settings 实证、机制、Repro/Actual/Expected、三条厂商修复要求，中英对照），跑 prepush_scan 与 zero-leak 确认无序列号/IP/凭据；只成稿不发送。
- 为什么：Top15 #8 与 E2.4 收尾、G11；缺陷已完整记录但独立反馈包未形成、无工单回执。
- Claude 可独立完成：是
- 涉及目录：KCL `docs/vendor-feedback`、`docs/PITFALLS_AND_HARDWARE_BUGS.md`、`docs/BUG_REPORTS.md`
- 验收方式：反馈包通过全部脱敏扫描；用户预览并授权后才由本人或 Agent 发送（第三节）。

**Q23 实现 wireless parity-check 与断线保活 up --watch**
- 做什么：在 KCL 分支按 PARITY 文档 §9 实现 `spacepro wireless parity-check --json`（只读探针、临时文件用完清理）与 `wireless up --watch`（10–15s 巡检回环 transport 与期望 reverse 集合，缺失即重连/重绑，严格只对回环 transport）；doctor 增加 reverse 齐全性与 UsbFfs 归属校验；修 `tls_status.go` 的 `strtonum`（改 `ss -ltn` 或十六进制转换，兼容设备 toybox）；补单测后提 PR。
- 为什么：Top15 #10（无线对齐有线）与 E3.1/E3.2/E6.5；命令在文档中被引用但不存在，P12 缺陷今日 live 复现。
- Claude 可独立完成：是
- 涉及目录：KCL `internal/wireless`、`cmd/spacepro`、`docs/WIRED_VS_WIRELESS_PARITY.md`
- 验收方式：`go test ./internal/wireless/...` 绿；新命令对在线三 transport 输出合法 JSON；`strtonum` 路径在 toybox 语义下有测试。

**Q24 无线文档勘误与 WiFi7/速率优化两份报告**
- 做什么：勘误 `WIRELESS_AND_NETWORKING.md` Layer 2（降级为「本固件未闭环备选」、修正开发设置 Activity 组件名、补 2026-12-04 否定探针值 adb_wifi_enabled=0/TLS 端口空/mDNS 空）；新建 `docs/WIFI7_STREAMING_VERIFICATION.md`（三重 6GHz 限制证据、B 站案例纠偏、现环境 5GHz ch44/160 冲 600 档、第三方解限风险实验、真 6GHz 前置条件、A/B 矩阵）与 `docs/WIFI_RATE_OPTIMIZATION_REPORT.md`（1200 档解释、根因假设、路由器备份→拆 SSID→锁信道→MLO→每步采样→回滚协议、目标 MLO 聚合 ≥3000）。
- 为什么：Top15 #10 与 E3.2/E5.1/E5.2 🟡；文档把未闭环路径写成可用，且优化从未执行。
- Claude 可独立完成：是
- 涉及目录：KCL `docs`、QA04 `显示与卡顿/家庭接入点核验.json`
- 验收方式：两份报告过 zero-leak 与链接检查；每条结论挂证据；优化协议含回滚步骤且不执行网络变更。

**Q25 WiFi 采样工具产品化与吞吐方案**
- 做什么：把 `urgent-wireless-mlo.py` 产品化为仓库脚本与 `spacepro wifi sample`；写 `scripts/wifi-throughput/`（Mac iperf3 服务端编排 + 头显静态 Go bench 代码，只写代码与构建、不推送设备）；现在即可连续 60–120s 只读采样 MLO 分链速率与 logcat DFS/漫游事件，脱敏 JSON 存 gaps。
- 为什么：Top15 #10 与 E5.1/E5.2；受控吞吐从未测量，「几千」握手目标无基线。
- Claude 可独立完成：是
- 涉及目录：KCL `scripts/wifi-throughput`、`internal/wireless`、`~/Downloads/PICO-XR-QA-2026-12-04/urgent-wireless-mlo.py`
- 验收方式：Go 代码构建与测试通过；采样 JSON 含 ch44/ch149/2.4G 分链字段；iperf3 安装与设备推送留授权窗口。

**Q26 网络与坞三份对外文档成稿**
- 做什么：建 `docs/feedback/`，产出 `FEEDBACK_TO_PICO_20261204.md`（合并 BUG-001 跟进、BUG-002 四条、BUG-013 渠道项，新增网络三条：国行 6G 空信道表需书面确认、MLO 速率诊断入口、600Mbps 实测方法；中英对照、标注未发送）、`EXPERIENCE_REPORT_SPACE_PRO_20261204.md`（整合 field report 与 WIRELESS §六的体验报告）、`QA_E5_NETWORK_DOCK_MANIFEST.md`（QA 证据清单与仓库文档对应表）；跑泄漏审计。
- 为什么：Top15 #10 与 E5.3 🟡、F4；实际外发仅三屏一封，网络问题未进反馈包，独立体验报告未成稿。
- Claude 可独立完成：是
- 涉及目录：KCL `docs/feedback`、`docs/BUG_REPORTS.md`、QA04 网络与坞目录
- 验收方式：三份成稿脱敏通过、证据路径可核；外发动作列入第三节授权。

**Q27 GLASS 设计令牌嫁接 GazeDrop 并清理旧品牌残留**
- 做什么：在 gazedrop-xr 新建 `glass-token-graft` 分支（不碰现有写入树），先把 `GazeDropTheme.kt` 色板/描边对齐 `GLASS_DESIGN_SYSTEM` 令牌（Paper 近白、GlassEdge 白→透明→冷灰反光、无黑边），跑 Android 单测与 web npm test，前后对比图存 gaps/i1-token-graft；用 git grep 列旧 IP 品牌词与旧霓虹海报清单并在分支清理。
- 为什么：Top15 #7（liquid glass、纯白、无黑边、打光）与 #2（生产级水准）；I1 🟡 的统一令牌未嫁接在途客户端，三套主色并存。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/gazedrop-xr`、KCL `docs/design/GLASS_DESIGN_SYSTEM.md`、`~/Developer/Personal/pico-design-lab/glass`
- 验收方式：测试全绿；令牌对比图归档；旧词 grep 结果归零或形成明确保留清单。

**Q28 GazeDrop d5 终稿图标集成与像素断言**
- 做什么：按 `brand/derive_icon.py` 流程把 `pico-design-lab/gazedrop-icon/final/` 的 store-1024/512、mipmap-mdpi~xxxhdpi、adaptive、monochrome 资产落到 gazedrop-xr 各图标目录与 web favicon/192/512；给 LauncherIconTest 加 16/32/48 像素方差与小尺寸辨识度断言；跑单测与 assembleDebug，前后联系表存 gaps/i4-icon。
- 为什么：Top15 #7（复用 icon、图标要精致）与 I4 🟡；三位评委两轮定稿的 d5 资产已定稿但未集成、未出包。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/pico-design-lab/gazedrop-icon/final`、`~/Developer/Personal/gazedrop-xr`
- 验收方式：单测与 APK 构建通过；生成各密度图标与联系表；最终选版由用户拍板（第三节）。

**Q29 GazeDrop 对标 AirDrop 的 P0 体验补丁与进度动效**
- 做什么：按 recon/gazedrop/parity 25 条在新分支做无设备 P0：危险按钮间距 ≥20dp、热区 ≥60dp、自定义控件 gaze/hover 态、Web 触控 ≥48px；实现多选分享（ACTION_SEND_MULTIPLE）与传输取消/重试；把 Android 进度卡改为 Compose tween+光泽+ETA/速率、统一 1024/1000 单位并加 reduced-motion 降级；补 Robolectric/Playwright 断言。
- 为什么：Top15 #2 与 #7、#12（GazeDrop 要炫酷好用）；I5/I7/I10 🟡 列出的碎片化与进度细节落后。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/gazedrop-xr`、`/tmp/claude-takeover/recon/gazedrop/parity.md`
- 验收方式：新增断言全绿；前后截图对比；不引入真机依赖。

**Q30 i18n 一致性脚本、中文默认补齐与 kit PR 中文说明**
- 做什么：写 i18n parity 脚本逐仓比对默认 strings、zh-rCN 与 web locale key，生成缺失清单；在各仓新分支补中文默认与英文回退（重点 Buffin/OpenLark/Persona/kit 的默认语言缺口）；为 kit PR#1 起草约万言中文 PR 说明（含截图/视频来源标签与验证命令）存 gaps/i6-pr-zh.md。
- 为什么：Top15 #7（PR 要素齐全、默认中文）与 #3；I6 🟡 指出 kit PR#1 正文中文 0 字、多仓语言键不齐。
- Claude 可独立完成：是
- 涉及目录：`~/Developer/Personal/` 下各应用仓、`/tmp/claude-takeover/gaps/i6-pr-zh.md`
- 验收方式：脚本输出各仓缺失清单；至少 GazeDrop/kit 补齐并测试；PR 说明成稿可粘贴。

**Q31 AffectUI 许可审计、Blender 玻璃脚本与视频台账门禁**
- 做什么：把私有 affectui-components 只读克隆到 `/tmp/claude-takeover/affectui-audit`，逐组件核许可并产出 i3 许可审计（可商用子集/令牌与交互映射）；仿 tracing-table 新建 `examples/glass-material/artwork/glass_studio.py`（玻璃面板+双面积灯 rim/softbox），用本机 Blender 实跑产出 PNG 与复现 README；写 `tools/media-registry.py` 扫描 QA 与 docs/media 生成 VIDEO_REGISTRY（sha256/时长/采集方式/隐私状态）与 `scripts/release-media-check.sh` 发版门禁。
- 为什么：Top15 #7（复用已购组件与成熟素材、Blender 打光）与 F6 🟡；I3 私有库零克隆零审计，视频资产无台账。
- Claude 可独立完成：是
- 涉及目录：`/tmp/claude-takeover/affectui-audit`、`~/Developer/Personal/pico-space-pro-kit/examples/glass-material`、KCL `tools` 与 `scripts`
- 验收方式：许可审计 md 给出 vendoring 结论；Blender 脚本实跑生成图片；registry JSON 覆盖现有 mp4 且哈希可校验。

**Q32 1800s soak 自动化、Runbook 与对齐 APK 清单**
- 做什么：在 KCL `scripts/` 增 `game-soak.sh`，对候选包调 `spacepro xr soak-test --duration 1800 --interval 20`，每 5 分钟注入核心闭环操作，JSON 落各仓 `docs/soak/`，判据含 PID 稳定、FATAL/ANR=0、PSS 无单调泄漏；为 Neon、gaze-repel、lamp-letters、cloudbreath、wordspace 写 SOAK_RUNBOOK；对 5 主推与 8 新仓复跑测试与检查器、用 JDK 重建与 HEAD 对齐的本地签名 APK 并记录 SHA。
- 为什么：Top15 #9（真机视觉/稳定性验收）与 #2、#12；C4/H7 共同硬缺口是全机无一份 1800s soak，12-19 参赛多窗口+30 分钟无崩溃是硬门槛。
- Claude 可独立完成：是（脚本、Runbook、构建；真机执行需 Q39 窗口）
- 涉及目录：KCL `scripts`、各游戏仓 `docs/soak`、`~/Developer/Personal` 各新仓
- 验收方式：脚本语法与干跑通过；APK SHA 清单与 HEAD 对应；Runbook 含操作序列与通过判据。

**Q33 真机证据索引与只读截图归档**
- 做什么：把三个 QA 目录的 852 个截图/视频按来源标签（device-window/offscreen-compose/emulator/macos-browser/blender）整理为 KCL `docs/device-evidence/INDEX.md`（新分支）；固定 USB 传输做只读 `dumpsys`/包信息与 `exec-out screencap` 静态截图归档到 gaps/i9-device-readonly（不启动应用、不安装）；完善 `spacepro app accept` 视觉验收脚本并只读演练。
- 为什么：Top15 #9（每个 PR 附完整截图与带 VR 感视频）与 I9 🟡；现有视觉证据多为 JVM 渲染/桌面帧，缺来源台账与真机前台证据索引。
- Claude 可独立完成：是
- 涉及目录：`~/Downloads/PICO-XR-QA-2026-12-0{3,4}`、`~/Downloads/PICO-XR-UI-2026-12-04`、KCL `docs/device-evidence`
- 验收方式：INDEX 覆盖媒体并标注证据等级；只读截图归档不含标识；脚本演练输出 JSON。

**Q34 时间窗内一键真机验收包**
- 做什么：按 `docs/DEVICE_ACCEPTANCE_SPEC.md` 为 7 款日用 + 5 主推 + 8 新游戏生成逐应用签收勾选单与启动前检查单；把 `spacepro app accept` 串成「安装最新本地签名 APK → 启动 → 截图 → logcat FATAL/ANR → soak 采样」的窗口脚本与清单；准备 Persona/Buffin/OpenLark/HoloVoice/GazeDrop 的专项验收字段。
- 为什么：Top15 #6（真实登录与真实数据）、#9 与 E6.4 🟡；03:59 读回批次明确 `foregroundApplicationTested=false`。
- Claude 可独立完成：是（脚本与清单；执行需 Q39 窗口与用户佩戴）
- 涉及目录：KCL `docs/DEVICE_ACCEPTANCE_SPEC.md`、`scripts`、QA04 `产品评审`
- 验收方式：脚本干跑产出每应用签收模板；检查单含账号登录、真实数据、佩戴交互字段。

**Q35 安装官方 pico-cli 并准备 MCP/技能写入计划**
- 做什么：用 mise Node 22 安装 `@picoxr/pico-cli@1.0.0` 并跑 `pico-cli doctor --format json`；激活 A1.1/A1.4/A3.1 中所有 pico-cli 包装命令；把 `claude/cli-mcp-install-v2` 的 `mcp install` cherry-pick 到 kit PR 分支，跑 mcp 测试后执行 `spacepro mcp install --target all --dry-run` 出计划；实际改写 `~/.claude.json`、`~/.codex/config.toml` 前先备份并列入授权批次。
- 为什么：Top15 #3（一键 CLI + Agent 上手）与 #4（自动接入本机真实 Agent 会话）；A1.4 🟡 的 pico-cli 闭环至今缺失。
- Claude 可独立完成：是（安装、体检、测试、dry-run；写客户端配置需授权）
- 涉及目录：`~/Developer/Personal/pico-space-pro-kit`、KCL、`~/.claude.json` 与 `~/.codex/config.toml`（仅备份）
- 验收方式：pico-cli doctor JSON 归档；`go test ./internal/mcp/...` 绿；dry-run 计划列出将修改的配置项。

**Q36 四个单一入口文档与 PIT 统一台账**
- 做什么：新建 `docs/PIT_REGISTRY.md`（PIT-001 起：症状/根因/修复/证据文件:行/CLI 命令/测试/状态）并给各 doctor JSON 加 `pitRefs` 与测试；新建 `docs/CAPABILITY_INVENTORY.md`（基线+四层矩阵+三态+日期+证据）、`docs/DATA_EXTENSION_AND_INTEROP.md`（数据扩展入口、存储边界、四通道地图、伴侣端口台账）、`docs/OPENLARK_PRACTICE.md`（只读命令清单、接线与 Cookie 安全做法、当日坑、证据路径）；把只读探针输出脱敏落 `docs/probes/2026-12-04-*.txt`。
- 为什么：Top15 #3、#13（OpenLark XR 1:1 对齐的实践入口）与 F2/F8/E6.2/E6.5 🟡 的共同短板「知识大量产出但无统一台账/索引」。
- Claude 可独立完成：是
- 涉及目录：KCL `docs`、`internal/cli`、`/Users/ln/open-lark/skills/openlark-spacepro`
- 验收方式：四份文档互链且过链接检查；`go test ./...` 绿；zero-leak 通过。

**Q37 调研补做：仓库 issue、历史帖索引、系统离线矩阵**
- 做什么：用已登录 gh 只读拉取 Pico-Developer Samples、PICO-Unity-SDK、webspatial-sdk、PICO-Intelligent-Plugins 的 issue（state=all，limit 200）汇总 `repo-issues-inspo.md`；用无头 Ego QA 补采 MacRumors/Reddit 旧帖并把现有语料重编年份索引 `historical-threads-inspo.md`；据 App Functions 与架构文档起草 `docs/SYSTEM_OFFLINE_MODES.md` 矩阵与 `scripts/offline-system-check.sh`（默认 dry-run，飞行模式/重启步骤单列人工确认）。
- 为什么：Top15 #11 与 G3/G12 🟡；调研 8/12 已完成，剩余补做均为公开只读或本地文档。
- Claude 可独立完成：是
- 涉及目录：KCL `docs/research/claude-sweep`、`/tmp/claude-takeover/avp-wishlist`、`/tmp/claude-takeover/research-dl`
- 验收方式：issue 报告含数量与链接；离线矩阵每格标已验证/待真机；脚本 `bash -n` 与 dry-run 通过。

**Q38 在途 PR 与评审收尾包**
- 做什么：更新 kit PR #2–#11 正文测试计数并把已有截图/视频以附件或链接补入（#4 当前无图）；复跑 OpenLark #4304 失败测试并把归因评论写成草稿；把 persona #21972 评审 B1（真机验收）/B2（环回 DNS）转成修复任务与清单；整理 4 个绿 CI 个人仓 PR 与 Buffin #569 的合并清单及合并后验证步骤；核对 10 新仓远端 SHA。
- 为什么：Top15 #2（可对外演示水准）、#13 与 J7/H7 🟡；大量 PR 为 Draft 或有闸门，评审结论未全部闭环。
- Claude 可独立完成：是（本地整理、测试复跑、评论草稿；转 Ready/合并/发评论需授权）
- 涉及目录：KCL `docs/handoff/reviews`、`/tmp/claude-takeover/recon`、各仓
- 验收方式：每个 PR 一份更新稿或清单；CI 归因有日志依据；合并清单含合并后 SHA/CI 验证命令。

**Q39 闸门：12-05/12-06 真机 QA 专场（soak＋佩戴＋多窗＋双端签收）**
- 做什么：用户让出 60–90 分钟不占三屏的头显窗口（建议 12-05/12-06），Claude 执行 Q32/Q34 脚本：5 主推与 7 日用应用佩戴主旅程、1800s soak、多窗口同屏录屏、Neon 三路线双目帧率；同期开受控飞书会议让第二账号入会签收方向/帧率/清晰度/音频，B 站直播间由用户建号填 RTMP 后做开播核对；E1/E2/E3/E6 的现场项一次跑完。
- 为什么：Top15 #9、#15、#8、#2 与 C4/H7/I9 的共同硬闸门；所有 🟡 的「真机验收」子项都收敛到这一个窗口。
- Claude 可独立完成：否（需用户给窗口、佩戴、生物/账号操作与会议/直播配合；Claude 负责执行命令、录屏、采样与出报告）
- 涉及目录：QA04 各评审目录、各仓 `docs/soak`、`/tmp/claude-takeover/gaps`
- 验收方式：产出每应用 soak JSON（PID/FATAL/ANR/PSS）、多窗同屏录屏、佩戴签收表、第二端音频/画面回执；未达标项回写队列。

**Q40 闸门：硬件外设专场与账号/授权批次**
- 做什么：一个 45–60 分钟坞/显示窗完成 Mac 雷雳→坞 DP IN 4K60/90、坞键切换、四场景 cadence 对时、Windows RTX 主机 DP→坞 B9 验收；一个外设窗完成 2 手柄+3 追踪器配对校准与 PS5/Switch/Xbox 手柄/Remote Play 闭环；同批由用户完成 COI 路径拍板、金陀螺报名（12-06）、中国区报名与开发者账号、LaunchAgent 安装授权、反馈/案例外发授权、PR 合并授权、清理授权。
- 为什么：Top15 #5、#7、#14、#4 与 E4.4/E7/B7/H 节的全部 B 类事项；这些动作物理或身份上不可由 Agent 替代。
- Claude 可独立完成：否（Claude 可备好全部脚本/Runbook/字段包并在现场做只读核验与记录）
- 涉及目录：`~/Downloads/PICO-XR-QA-2026-12-04/{显示与卡顿,Windows}`、KCL `docs`、`~/Library/LaunchAgents`
- 验收方式：每项有现场记录 JSON/截图/回执；授权事项有明确范围；结果回写本报告与 INTENT_MAP。

---

## 三、必须由用户本人做的事项汇总（去重，按日期紧迫度）

> 附带核验（用户本次直连请求）：本机 Claude Code 配置中「Co-authored-by」已处于要求的置空目标态——`~/.claude/settings.json` 的 `attribution` 为 `{"commit":"","pr":"","sessionUrl":false}`，且 env 含 `CLAUDE_CODE_ATTRIBUTION_HEADER=0`；该变更于 2026-12-04 12:55 写入，事前备份在 `~/.claude/settings.json.bak-20261204-attribution`，JSON 合法（依据本机 Claude Code 2.1.332 配置 schema，空串即隐藏提交/PR 署名）。10 个个人仓历史的 Co-authored-by 尾注也已于 12:55 经 filter-branch 剥离并留 bundle 备份与 SHA 对照。此项无需再操作；若还要求 Codex/Antigravity 等其他客户端同样去署名，需另行确认其配置位置。

### A. 48 小时内（2026-12-05 至 12-06）

1. **COI 与参赛路径拍板**：以在职员工身份向合规/开发者关系取得书面口径，选择 A 参评／B 仅开源展示／C 外部组队；这是报名、提交、Vibe Lab、收款、社媒、奖金的总开关（H 共同闸门、C1、H7）。
2. **金陀螺报名（12-06 截止）**：本人登录申报、填申报主体信息；材料包 Q03 已备；若放弃需明确，避免台账空转（H2）。
3. **给出 60–90 分钟头显窗口（建议 12-05/12-06）**：退出三屏/PICO Connect 互斥会话，执行 Q39 真机专场；头显当前被用户正常使用，审计全程未启动应用。
4. **确认 10 个新仓发布授权范围与后续**：10 仓已全部 PUBLIC（合并时只读实测）；核对海报链接与仓库内容，决定是否打 Release/tag，以及 GazeDrop/NetSight 第三方 IP 词与 2077/奶蛙路线的改名拍板（J10、H6、C1/C2）。

### B. 2026-12-19 中国区截止前（12-07 至 12-18 官方真机测期）

5. **中国区大赛报名与最终交件（12-19 09:00 截止）**：本人在官网完成参赛意向与交件（手机号、条款同意、姓名等），锁定参赛 commit SHA 与 `contest-cn-2026` tag，提交 APK/≤180s 视频/海报；12-24 入围公布、12-26 北京决赛路演需预留行程；Devpost 全球赛 2027-02-01 截止但规则排除关联员工与大陆个人代表，需先过 COI（H1、G5）。
6. **开发者账号与商店上架**：注册 developer-cn、创建个人组织、完成身份证实名（约 1 工作日）与财务收款；生成并保管长期 release keystore（建议存入 1Password）；发布可访问的中文隐私政策 HTTPS 页；决定软著/备案口径；本人登录 Vibe Lab 与消费者商店控制台提交（H3）。
7. **坞与显示硬件专场（45–60 分钟）**：Mac 雷雳/USB-C 经支持 DP Alt 的线转坞 DP IN，按坞实体键切 DP（按一次等 2–4 分钟重建，勿连按），在 Mac 显示器设置选 4K60/90 并戴头显确认；Windows（RTX 4070 Ti）主机开机、切 DP、确认枚举后戴头显看桌面并截图（E4.4 B9）；跑仅线/1 虚拟/2 虚拟/3 虚拟四场景 cadence 卡并标记停顿时点；配合换线/直连对照定位 HDMI 30Hz 根因；收到 PICO 对第三屏反馈的工单/回复后转交归档（E4.1/E4.2/E4.3）。
8. **外设与主机专场**：拆箱并配对两只官方 6DoF 手柄与 3 颗追踪器（双踝+腰部，系统体感追踪器 App 2.4GHz 配对、5 秒看脚校准），在 harness 内逐面板操作并记录手感/漂移；提供 2×PS5、2×Switch、1×Xbox 与全部手柄现场蓝牙或 OTG 配对，每平台 ≥10 分钟真实游戏闭环并录屏；PXPlay 等商业 APK 需用户自行购买安装；PSN/Xbox 账号登录由本人完成（E7.1/E7.2）。
9. **真实会议与直播签收**：开受控飞书会议并让第二台设备/第二账号入会，共享 OBS「投影-预览」窗口，按合成片 L/R 标记回报方向、卡顿、4K 小字可读性；佩戴者对 S60 念随机口令，第二端复述并确认无返听；在 B 站直播中心创建直播间、把 RTMP 地址/推流码填入 OBS（密钥不经过 Agent）后开始试播，Claude 只读核对 OBS 统计与直播间页面（E1.1/E1.2/E1.3/E2.1）。
10. **无线与网络窗口及变更授权**：若要闭环原生无线调试，在头显设置打开折叠入口并输入 6 位配对码完成 `adb pair`，或正式确认以 tailcat 回环为唯一主线；在场完成物理拔线终验与冷重启恢复；授权网络维护窗（先在路由器管理界面导出三节点配置备份，再拆 2.4/5G 同名 SSID、锁 ch44 160MHz 或非 DFS ch149、每步采样、异常按备份回滚）；决策 6GHz 路径（国行设备 6G 信道表为空，需海外设备+合规 AP 或接受 5GHz 160MHz 冲档）；告知「握手 1200」是在哪个界面看到的；安排曾进入会话日志的家庭 WiFi 口令轮换（E3.2/E3.1/E5.1/E5.2）。
11. **Mac/Watch/1Password 解锁闭环**：在系统设置目视确认「Apple Watch 解锁 Mac」开关 ON 并完成一次真实近距解锁；明确授权写入用户级 LaunchAgent `local.spacepro.wear-guard`，本人戴上并唤醒 Pico 约 1 分钟再摘下，配合 R3 时间戳验收（Claude 执行命令记录，佩戴与生物批准只能用户做）；在 1Password 设置确认「Unlock using Apple Watch」并由 Watch 双击批准一次 `op` 取密；决定是否启用全局 Git SSH 签名；如需无人值守取密，本人创建最小只读 Service Account 并把 token 存入 Keychain（token 不得进入对话/文件/日志）；iPhone 在场时实测戴头显经 iPhone Mirroring 读验证码（B7.1/B7.2）。
12. **设计与产品方向拍板**：在四套玻璃方向（`pico-design-lab/glass/{a-visionos,b-paper-white,c-liquid,v1}` 的 shot 图）中选主方向；在 GazeDrop 已上线「收件槽」图标与 d5「眼-水滴-广播弧-落点」终稿间拍板；确认 GazeDrop 靛蓝家族是否并入统一令牌；定默认语言策略（默认中文 vs 跟随系统）；定 12-19 参赛/首发组合与对标功能优先级；对「不用 2077/霍格沃茨/奶蛙等现成 IP、改原创角色」路线拍板并完成雇主合规核对（I1/I4/I5/I10、C1/C2）。
13. **反馈、案例与问卷的外发授权**：预览 Q22/Q26/Q09 产出的抢麦英文反馈包、PICO 网络/坞三份成稿、官方 good case 包，指定渠道并明确授权后由本人或 Agent 发送、登记工单；第三屏反馈邮件已发一封但无工单号，留意回复；DP-PCVR 公测问卷（含个人信息、已填未提交）是否提交、是否增补 EVT 坞实测经验由本人决定（E2.4/E5.3/H5/E4.6）。
14. **PR 与分支治理决策**：决定 kit PR #2–#11 何时转 Ready/合并、wear-guard PR #7 是否合并（合并后 Claude 可同步 main 重建二进制）；persona #21972 须先过真机闸门并解决冲突与 3 个 ANR（排期 Codex）；OpenLark #4304 是否合并、Linux CI 红灯是否由我方修；KCL `claude/takeover-board` 约 92 个提交的 docs 合流 PR 授权；4 个绿 CI 个人仓 PR 的合并（J7、Q38、Q18）。

### C. 赛后与持续事项

15. **资源清理授权**：确认 12:44 提出的「890GB 可压缩清理」任务范围（大头在主目录，超出本报告搜索范围）；授权删除经核对的重复 Buffin/Persona 检出、改写历史后的 10 个 bundle 备份（约 291MB，sha-map 已对照）与 `/tmp/claude-takeover` 可再生成缓存（venv、chrome-profile、__pycache__、构建产物）；清理按清单执行、禁用 `rm -rf`、删除前留回滚位置（J6、Q04）。
16. **其他本人动作**：通过 Unity Hub 安装 Unity 6 LTS 并登录 Personal 许可才能出 Unity APK（A3.1）；若要官方 Tailscale 组网需在头显 App 登录并接受与 FlClash 唯一 VpnService 二选一（A2.1）；指认 AGY#71 所指「数据扩展」的确切菜单/功能名或给只读探针窗口（F2 ❓ 子项）；授权旗舰应用最终版佩戴视频录制与分发渠道（Git LFS/Release/B 站/抖音）及 W48 两处 P1 视频修复件是否上传（F6）；决定是否重启 AGY 泳道并在 Antigravity 界面选 Gemini 4 Neon Extra High 与配额（J4a）；裁决内部发布会/群聊经验能否蒸馏进个人公开仓（G10/R1）。

---

## 四、对账过程中发现的与现有文档/状态的冲突

1. **新仓发布状态的时间差（已只读复核消解）**：J 报告（13:04）记录发布脚本在跑、6/10 新仓已 PUBLIC；D/H 报告（13:05）仍记 10 仓均无 remote、干跑 `PUBLISHED=0`。合并时只读 `gh repo list` 实测 10/10 均已公开（时间戳对应 13:02–13:04 CST），发布进程已退出。二者不是事实矛盾，而是并发审计的时间切片；D/H 的发布计数应以 Q02 核对结果更新。
2. **双仓双分支文档合流断裂**：Claude 泳道仓 `pico-space-pro-kit-claude` 的 `claude/takeover-board` 领先其 origin/main 约 92 个提交且无 PR；DOCK_AND_DISPLAY_GUIDE、WIRED_VS_WIRELESS_PARITY、BUG_REPORTS、OPENLARK_PARITY_MATRIX 等最新专章只在该分支。主仓 `pico-space-pro-kit` 在 `feat/white-spatial-starters`（HEAD 564f960）仅有部分文档；公开 kit PR #1 把无线代码与白玻璃材料混杂且仍 OPEN，PR #2–#11 全为 Draft。F5 判「新信息及时入库 ✅」与 E5.3/F2 判「合流未闭环 🟡」是粒度差异：入库与自动同步已完成，入主线与公开评审未完成。同理 F4 判反馈文档体系 ✅ 与 E5.3 判网络/坞反馈包 🟡 也是范围差异（前者含 BUG_REPORTS 与 QA  corpus，后者要求三份成稿与 `docs/feedback/` 台账）。
3. **文档承诺与代码现状不一致**：PARITY 文档与 E6.5 引用 `spacepro wireless parity-check`，但已装 CLI v0.3.0 无此子命令；WIRELESS_AND_NETWORKING 仍把原生 Layer-2 TLS 无线调试写成可用层，且开发设置 Activity 组件名 `Settings$DevelopmentSettingsDashboardActivity` 有误，今日 live 复核 `adb_wifi_enabled=0`、TLS 端口空、mDNS 空；`internal/wireless/tls_status.go` 仍用设备 toybox awk 不支持的 `strtonum`，真机 TLS 状态恒 null；F1 引 README 称 MCP「64 工具/36 只读」，A1.1 实测 `mcp tools` 为 39 个，计数口径需在 Q35/Q36 统一。
4. **知识入库位置滞后与重复**：受保护 microdroid 导致头显复位、重启后 `/data/local/tmp` 服务不自启两条已写入 BUILTIN_TOOLS_AND_ARCHITECTURE、AGENT_LESSONS、WIRELESS，但 PITFALLS 主表未收（该文件 mtime 停在 02:33，04:30 后评审结论未回灌）；踩坑知识分散在 6+ 文档，无 PIT-id 统一台账，各 doctor JSON 输出无 pitRefs 双向引用（Q36）。
5. **合规红线与代码残留冲突**：团队制度（IP_RENAME_MAP、ASSET_LICENSE_POLICY、GAME_MATRIX）把 2077/赛博朋克、霍格沃茨、奶蛙等现成 IP 列为红线；Neon Coaster 完成改名提交后，`game/src` 与 `android` 仍有 102 行 `2077/cyberpunk/nightCity` 内部标识（C1）；tracespace-xr 的 LICENSE 附录 boilerplate 误写为另一应用的贡献者署名（H6）；已购私有 affectui-components 在本机无克隆、无依赖、许可未审计，目前仅作行为参考（I3）。
6. **两个守护的状态反差**：S60 麦克风守护 LaunchAgent 真实 running（约 26 小时、KeepAlive），日志显示今日仍有 262 次把默认输入恢复到 S60、261 次取消静音，但 PICO Connect 配置根因 `audio.mic=false` 与 `changeDefaultMic=true` 仍在，守护是事后自愈；运行中的二进制是 12-03 仓库外独立构建，与仓内 Swift 嵌入版未合并。B7 佩戴保活守护则相反：脚本、Go CLI、PR #7、字段报告模板齐备，但 LaunchAgent 从未安装、PR #7 仍 OPEN（Draft），佩戴闭环零证据。
7. **INTENT_MAP 状态滞后**：地图主体线索写于 2026-12-04 03:17；此后主仓 67 个提交、Claude 泳道仓 104 个提交（最新 13:01），16 节对账完成。G 节 12 条中 8 条地图原标「未知/部分」实际已完成；Top15 状态列仍多为「用户仍不满/未做」；J2 指出 02:44 后新增的 Claude 侧提示尚未回写地图（Q03）。
8. **并发写入风险**：对账期间工作流扇出多份兄弟报告、发布脚本与 autosync3 每 5 分钟的 docs 脱敏提交推送同时在跑，KCL 工作树 12:45–13:01 仍有并行提交；E7.1 已提醒同仓多流程须建分支、只新增自己的文件。本报告写入 `docs/handoff/` 后会进入既有 autosync 流水线（脱敏→零泄漏审计→提交到 `claude/takeover-board`），合并方未自行提交或推送。
9. **Co-authored-by 整改旁证（与 J10 末注对应，非冲突）**：12:55 `rewrite_all.py` 对 10 个个人仓执行 filter-branch 剥离 Co-authored-by 尾注，留有 10 份新旧 SHA 对照与 bundle 备份，J10/H6 逐仓复核尾注计数为 0；同日 12:55:50 全局 Claude 配置写入空 attribution 对象，本次合并只读复核仍为目标态（详见第三节引注）。该整改与 16 节需求无直接条目关系，但属于同一时段的并行收尾，故在此留痕。

---

## 五、未覆盖说明

- 任务指定的 16 个文件全部存在、全部用 cat 逐份通读并合并，成功 16/16，无缺失、无跳过、无猜测补写。`gaps/` 目录另有 `_audio_probe.swift`，是 E2 审计使用的 CoreAudio 只读探针脚本，不是分节报告，其结论已并入 E2。
- 本报告覆盖的 INTENT_MAP 章节：A（77–108 行）、B7（183–189）、C（194–202）、D（203–210）、E1（213–230）、E2（231–239）、E3（240–249）、E4（250–261）、E5（262–269）、E6（274–278）、E7（280–286）、F（287–302）、G（303–319）、H（商业与比赛）、I（332–346）、J（J1–J12）。
- 主题覆盖缺口：本批没有 B1–B6 的独立分节报告（Persona、Buffin、HoloVoice、OpenLark 等自有应用深审，以及 Top15 #4 的多 Agent 会话免配对接入、#13 的 OpenLark XR 与主分支 1:1 对齐专审）。这些主题在本报告中仅经 H、I、J、E6、F 的交叉证据进入队列（Q34/Q36/Q38/Q39），建议后续补 B 节专审，素材可复用 `docs/handoff/GAPS_own-apps.md`、`OPENLARK_PARITY_MATRIX.md`、`reviews/persona-21972.md` 与 `CODEX_SUBMISSION_TODO.md`。
- 时点局限：所有设备与进程读数为 2026-12-04 13:00–13:15 的只读快照；发布、PR、守护与设备状态在并发流程中持续变化，本报告的计数与状态以各源报告自报加合并时可只读复核的事实为准。
- 权限边界：本次合并为只读写作代理任务，未对设备、仓库、配置或外部服务做任何写操作（本报告文件除外）；队列 Q01–Q40 是后续执行建议，凡涉及安装、推送、合并、外发、设备设置变更、LaunchAgent 部署、账号与支付的动作，均须按第三节取得用户本人授权或由用户本人执行。

（报告完）
