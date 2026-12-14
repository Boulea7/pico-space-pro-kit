# 贡献者 / CONTRIBUTORS

本文件记录 `pico-space-pro-kit` 的维护者、社区贡献来源，以及开发过程中使用的 AI 编程助手工具。

## 维护者

- **Boulea7** — 项目作者与唯一维护者，负责架构设计、`spacepro` CLI / MCP 服务、脚本与守护程序、示例、真机验证、文档和发布。
  - GitHub：<https://github.com/Boulea7>

## 社区贡献

感谢所有以以下方式参与的人：

- 通过 Issue 表单提交**发现、踩坑、工具需求、硬件问题、应用想法**；
- 报告 CLI / MCP / 安装脚本 / 文档缺陷；
- 提交 Pull Request（代码、测试、文档、示例、素材）；
- 在社区讨论中补充复现步骤、新版本验证和 workaround。

合并的 PR 会在 PR 记录和 Release Notes 中署名。如果你希望以特定名称（GitHub 用户名或其他公开署名）出现，请在 PR 中说明；本仓库不收集、不公开贡献者的真实姓名、邮箱或联系方式。

## AI 编程助手工具致谢

本仓库是 Agent-First 项目，开发与文档工作流中把以下 AI 编程助手作为**工具**使用，用于起草代码、测试、文档和排查思路。所有产出都由维护者审查、运行测试与真机验证，并对最终内容负责；这些工具不是作者，也不承担维护责任。

| 工具 | 厂商 / 来源 | 在本仓库中的角色 |
| :--- | :--- | :--- |
| Claude Code | Anthropic | 主要的代码、测试、文档与工作流协作工具 |
| Codex | OpenAI | 集成轨开发与跨仓整合协作 |
| Cursor | Anysphere | 编辑器内代码辅助（兼容本仓库的 Agent 工作流） |
| Google Antigravity | Google | Agent 开发环境之一，可通过 `spacepro skill export --target antigravity` 接入本仓库技能 |

`spacepro skill export` 同时支持把本仓库的操作技能导出给 `claude-code`、`codex`、`cursor`、`antigravity` 或全部目标。

## 开源依赖与素材

- Go 模块依赖见 [`go.mod`](go.mod) / [`go.sum`](go.sum)（包括 Cobra、`golang.org/x/crypto`、`golang.org/x/sys`、`gopkg.in/yaml.v3`、`creack/pty` 等），各自遵循其开源许可证。
- `tools/spatial-lint` 是零运行时依赖的 Node.js 工具。
- `examples/` 中使用的第三方模型、贴图、音频、字体等素材，许可与来源记录在各示例目录的 `CREDITS` / 素材清单中；素材库目录与许可总览不在本仓库内时，以各示例的 CREDITS 为准。
- 本仓库代码以 [MIT License](LICENSE) 发布，版权声明为 `Copyright (c) 2026 Boulea7`。

## 如何加入

阅读 [CONTRIBUTING.md](CONTRIBUTING.md)，从一个 Issue 表单或一个 `good first issue` 开始；行为期望见 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。
