# 协作看板 · Claude 泳道

> 维护者：Claude Code（调度）＋ haiku/sonnet 子代理。Codex 会话并行进行，主工作树 `pico-space-pro-kit` 归 Codex；Claude 在独立 worktree `pico-space-pro-kit-claude`（分支 `claude/takeover-board`）工作，只新增文件或在独立分支修改，避免与 Codex 同时写同一文件。
>
> 状态图例：⏳ 进行中 · ✅ 完成并验证 · 🧪 已完成待实机 · 🔁 交叉评审中 · ⛔ 阻塞（需用户）

最后更新：2026-12-04 02:45 CST

## 当前工作流

| # | 工作流 | 模型 | 状态 | 产出位置 |
|---|---|---|---|---|
| W1 | 深读 Antigravity 与 Codex 两段会话 + 审计全部项目仓库与设备（只读） | haiku → sonnet | ⏳ | 本机 `/tmp/claude-takeover/understand/` → 汇总后写入 `docs/handoff/` |
| W2 | 全网调研 27 个主题（YouTube/B 站/论坛/商店/GitHub/素材/开发者账号/上架/变现/比赛），逐篇事实核查 | haiku → sonnet | ⏳ | `docs/research/claude-sweep/` |
| W3 | 三段会话全部用户提示词的抽象与拆分（意图地图，多视角 + 查漏） | haiku → opus | ⏳ | 本机私有笔记（含个人信息，不入库）；脱敏版进本看板 |
| W4 | OpenLark 只读回扫近 4 天 PICO Space Pro 相关讨论 | haiku → sonnet | ⏳ | 本机私有笔记；仅可公开的通用经验日后入库 |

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
