# E-T31 交接单：README 四条上手路径已重组，Path B 的 `install.sh` 接口请与 T16 对齐

- E 区 T31 已在 `claude/kit-E` 把 `README.md` 的 Quick Start 重组为四条路径：
  - **Path A — Download a Release binary**：v0.3.0 资产名与 `SHA256SUMS.txt` 校验命令，已在干净临时目录按文档逐步走通（`spacepro-darwin-arm64` 哈希 `OK`，`spacepro version 0.3.0`）。
  - **Path B — One-command `install.sh`**：文档按 T16 预期接口书写，并明确标注「in progress / T16（A 区）」；E 区未创建仓库根 `install.sh`（根目录新文件属 A 区 T16 范围，不在 E 分区目录内）。
  - **Path C — Build from source**：保留原有 `make build / build-all / test / audit` 内容，补充 Go 1.24+ 前置与 `./bin/spacepro` 路径说明。
  - **Path D — AI Agent 三行提示词**：链接 README 顶部 Agent-First 段、`docs/AGENT_ONBOARDING_PLAYBOOK.md`、`skills/spacepro-zero-to-hero/SKILL.md` 与 `scripts/one-click-setup.sh`。
- 同提交新增 README `## Data & Privacy (数据与隐私)` 段（显式锚点 `#data-and-privacy`），并给 `## Security & Zero-Leak Notes` 加了 `#security-zero-leak-notes` 锚点与互链；`docs/AGENT_ONBOARDING_PLAYBOOK.md` 与 `skills/spacepro-zero-to-hero/SKILL.md` 顶部各加了一条指向四条路径与隐私段的对齐说明。

## 给 A 区 T16（根 `install.sh` + `Makefile`）的接口约定

README Path B 当前对外书写的调用形式（T16 合入默认分支后即成为可用命令）：

```bash
# 预览（不下载、不改写）
curl -fsSL https://raw.githubusercontent.com/Boulea7/pico-space-pro-kit/main/install.sh | bash -s -- --dry-run

# 正式安装
curl -fsSL https://raw.githubusercontent.com/Boulea7/pico-space-pro-kit/main/install.sh | bash
```

请 T16 实现满足以下与文档一致的契约（也是 KIT_BACKLOG T16 验收的细化）：

1. **平台资产映射与 Path A 完全一致**：`darwin/arm64 → spacepro-darwin-arm64`；`linux/amd64 → spacepro-linux-amd64`；`linux/arm64 → spacepro-linux-arm64`。同时下载同 release 的 `SHA256SUMS.txt`，对所选资产做 SHA-256 校验（macOS 用 `shasum -a 256`，Linux 用 `sha256sum`；注意清单含四个资产，只下载一个时应按资产名取清单行校验，避免对缺失兄弟文件报 FAILED）。
2. **校验失败即中止**：哈希不匹配、下载失败、清单缺失都必须非零退出，且不得 `chmod +x` 或移动未通过校验的二进制。
3. **`--dry-run`**：打印将下载的 release tag/资产 URL、校验方式、安装目标目录与 PATH 引导，不写任何安装位置（可只做只读探测）；`bash -n install.sh` 通过。
4. **安装位置与 PATH**：默认安装到 `~/.local/bin/spacepro`（无需 sudo）；若该目录不在 PATH，幂等提示或追加 shell rc（`~/.zshrc`/`~/.bashrc`）并给出 `source` 指引；提供 `--system`（或等价开关）时才用 sudo 安装到 `/usr/local/bin/spacepro`。安装后执行 `spacepro --version` 冒烟。
5. **不要求本机先有 Go**；仅依赖 `curl`/`bash`/`shasum` 或 `sha256sum`。支持 `SPACEPRO_VERSION=vX.Y.Z` 覆盖默认最新 release（默认建议取 GitHub 最新 release tag，避免硬编码）。
6. **安全语义**：`curl -fL`；脚本不得包含任何令牌/密钥/个人路径；管道执行场景下参数经 `bash -s --` 传入；不要在脚本里静默 sudo 或改系统网络配置。
7. **CI 接线建议（A 区 T04）**：现有 `docs-scripts-and-audit` job 只 `bash -n scripts/*.sh`，可把根 `install.sh` 纳入 `bash -n`，并加一个 FakeRunner/夹具式测试（如伪造校验清单验证 mismatch 退出码、`--dry-run` 不落盘）。

## 合入后的文档收尾（第二轮 E 或集成轨）

- T16 合入 `main` 后，把 README Path B 的「in progress」状态说明改为正式步骤；若 T16 先合入特性分支而 E 分支集成时 `main` 尚无该文件，集成者需核对上面的 raw URL 与实际默认分支。
- README Path A 的版本示例当前钉在已实测的 `v0.3.0`；T62 重建并发布下一版后，把 `VERSION=v0.3.0` 与「v0.3.0 实测 33/61、开发基线 39/68」的说明更新为新 release 的实测计数（计数以 `spacepro mcp tools --json` 为准，真值表 `docs/MCP_TOOL_COUNTS.md` 同步）。
- T31 的隐私段是技术数据处理说明；T29 的正式中英隐私政策仍阻塞于用户提供发行主体/隐私邮箱/生效日/适龄渠道（U4），定稿后在该段补正式政策链接。
