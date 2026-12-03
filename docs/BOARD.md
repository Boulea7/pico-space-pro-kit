# 协作看板 · Claude 泳道

> 维护者：Claude Code（调度）＋ haiku/sonnet 子代理。Codex 会话并行进行，主工作树 `pico-space-pro-kit` 归 Codex；Claude 在独立 worktree `pico-space-pro-kit-claude`（分支 `claude/takeover-board`）工作，只新增文件或在独立分支修改，避免与 Codex 同时写同一文件。
>
> 状态图例：⏳ 进行中 · ✅ 完成并验证 · 🧪 已完成待实机 · 🔁 交叉评审中 · ⛔ 阻塞（需用户）

## 当前工作流

最后更新：2026-12-04 03:15 CST（自动落库：每 5 分钟审计后提交推送 `docs/`）

| # | 工作流 | 模型 | 状态 | 产出位置 |
|---|---|---|---|---|
| W1 | 深读两段会话 + 审计全部项目仓库与设备（只读） | haiku→sonnet | ⏳ | `docs/handoff/`（汇总后） |
| W2 | 全网调研 27 主题 + 逐篇事实核查 | haiku | ⏳ 7/27 已落库 | `docs/research/claude-sweep/` |
| W3 | 三段会话全部用户提示词的抽象与拆分（意图地图） | haiku→opus | ⏳ | 私有笔记；脱敏版进看板 |
| W4 | OpenLark 只读回扫（近 4 天 + 指定文档） | haiku | ⏳ | 私有笔记 + 可公开经验 |
| W5 | 两段 trace 复盘 + 115 条提示词逐条验收 + 自我改进手册 | haiku→sonnet | ⏳ | `docs/handoff/TRACE_CRITIQUE.md` `PROMPT_FULFILLMENT.md` `AGENT_LESSONS.md` `SOURCES_FROM_TRACES.md` |
| W6 | 交付物视觉评审（94 组截图/视频 + 7 个 PR） | haiku→sonnet | ⏳ | `docs/handoff/VISUAL_REVIEW.md` |
| W7 | 头脑风暴 ×6 领域（每领域 24 画像×6 点子→去重→三维评审） | haiku | ⏳ | `docs/research/claude-brainstorm/` |
| W8 | OpenLark 热门群聊发现与排序（只读） | haiku | ⏳ | 私有笔记 |
| W9 | 从 trace 挖掘重复手工操作 → spacepro CLI 新命令方案 | haiku | ⏳ | `docs/handoff/CLI_PROPOSALS.md` |
| W10 | 免费素材库（Poly Haven/Kenney/Quaternius/ambientCG/Khronos/音效/字体/图标） | haiku | ⏳ | 本机 `pico-asset-library/`（含许可清单） |
| W11 | 白色液态玻璃设计系统：4 队竞争 → 评委 → 嫁接 v1 | haiku | ⏳ | `pico-design-lab/glass/` + `docs/design/GLASS_DESIGN_SYSTEM.md` |
| W12 | GazeDrop 图标：6 位设计师竞争 → 两轮迭代 → 导出 | haiku | ⏳ | `pico-design-lab/gazedrop-icon/` |
| W13 | 头脑风暴 +3 领域（商店复刻与变现、AI 原生 XR、跨设备生态） | haiku | ⏳ | `docs/research/claude-brainstorm/` |
| W14 | FlClash 同步失败原因与免泄露同步方案（只读分析；头显操作由 Codex 执行） | haiku | ⏳ | `docs/handoff/FLCLASH_SYNC_ANALYSIS.md` |
| W15–W20 | 未完成/没做好核查 ×6 主题（连接网络、Agent 客户端、自研应用、游戏与复刻、Kit/CLI/文档、点子与生态）：双提取→逐项对照真实状态→怀疑论者复核“已完成” | haiku | ⏳ | `docs/handoff/GAPS_*.md` |
| W21 | 内置创作平台调研（Vibe Lab / Story / 其他渠道）→ 作品清单与首批 8 个 | haiku | ⏳ | `docs/research/claude-sweep/creator-platforms.md` |
| W22 | OpenLark 热门群深读：兴趣、惊叹点、FAQ、痛点、愿望、好点子（只读） | haiku | ⏳ | 私有笔记 + `docs/community/COMMUNITY_PULSE.md` |
| W23 | CLI：`spacepro app` 生命周期 + `app accept` 一键验收 | haiku | ⏳ 实现中 | 分支 `claude/cli-app-lifecycle` |
| W24 | CLI：`spacepro mcp install/status`（四家 Agent 自动注册 + 工具策略） | haiku | ⏳ 实现中 | 分支 `claude/cli-mcp-install` |
| W25 | CLI：`spacepro device snapshot` 只读巡检 + 健康结论 | haiku | ⏳ 实现中 | 分支 `claude/cli-device-snapshot` |
| W26 | MCP 运行时：并发、超时、取消、写操作串行、图片返回 | haiku | ⏳ 实现中 | 分支 `claude/cli-mcp-concurrency` |

## 已落库

- `docs/research/claude-sweep/`：15 篇已核查调研（比赛、开发者账号与上架、变现、官方能力、GitHub 仓库、游戏灵感、visionOS 设计迁移、AVP 踩坑/愿望/商店模式、B 站、YouTube、极客湾、商店收费应用复刻候选、Quest 自制生态）
- `docs/research/claude-brainstorm/iot-hack.md`：IoT/设备 hack 领域 Top 10（GhostHand、LensWard、HomeBreach…）
- `docs/community/EARLY_USER_THEMES.md`：早期用户关心的主题（去标识化）

## 下一批（意图地图与审计完成后启动）

- 头脑风暴：数百个 haiku 以不同用户画像/视角发散，评审团打分收敛
- 各应用多视角评审（UI/UX、交互逻辑、首次上手、无障碍、性能、真实设备），问题回流修复，必要时推翻重构
- 商店收费应用开源复刻（以 Depthray 为首）
- 游戏：基于成熟 CC0 素材的高质量空间游戏
- CLI 提效工具与 Agent 技能
- 知识沉淀：踩坑与自行探索得到的知识同步到 `docs/`
- 开发者账号、上架与比赛路线

## 与 Codex 的分工约定

- Codex 正在改：`examples/orbit-courier`、`examples/stereo-viewer`、`examples/tracing-table`、`examples/perspective-postcards`、`examples/echo-garden`、各应用仓库当前 PR 分支。Claude 不直接改这些工作树，评审意见以文档形式交付。
- 头显正被用户以三屏方式使用：Claude 的设备操作仅限只读查询；安装、启动应用、切换显示等需要与用户确认时间窗口。
