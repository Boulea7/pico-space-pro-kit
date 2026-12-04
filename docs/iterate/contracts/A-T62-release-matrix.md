# 交接单 A-T62：发布产物重建、SHA256 矩阵流水线与计数同源

- 任务：T62（P1，A 区，release F25⑤/C13；v0.3.0 口径过期）。
- 本轮在 A worktree（分支 `claude/kit-A`）落地本地可复现的五资产构建＋统一校验和清单，以及可选的 Release 工作流；不推送、不建 Release、不上传资产（U2 由用户授权后点击）。

## 一、落地内容（均在 A 区范围）

1. `Makefile` 新增：
   - `release-checksums`：依赖 `build-all build-windows dist-windows`，把 T17 的 Windows zip 复制进 `bin/` 作为统一暂存目录，对五个发布资产生成 `bin/SHA256SUMS.txt`（格式 `<sha256>  <filename>`，与 `install.sh` 下载后用 awk 按资产名取哈希、再用 `shasum -c`/`sha256sum -c` 校验的约定一致），随后立即自校验全部 OK。
   - `release-counts`：构建宿主 `spacepro` 并打印 T05 同源计数真值表，供 Release 说明引用。
   - `.PHONY` 同步。
2. `.github/workflows/ci.yml` 的 `go-test-and-build` 作业在 T61 `git-hygiene` 步骤后新增「Release matrix rebuild and SHA256SUMS verification (T62)」步骤执行 `make release-checksums`，使矩阵目标在每次 CI 用真实交叉构建验证。
3. 新增 `.github/workflows/release.yml`（`Release`）：
   - 触发：`v*` 标签推送或 `workflow_dispatch`（输入 `version`，默认 0.3.0）；权限 `contents: write`。
   - 步骤：checkout、setup-go 1.24 缓存、确保 `zip`、解析版本/标签、`make release-checksums VERSION=<ver>`、`make build-spacepro` 后用 `./bin/spacepro mcp counts` 生成计数表并拼装 `bin/RELEASE_NOTES.md`（含计数代码块、资产清单、校验命令、install.sh 一行命令），最后用 `softprops/action-gh-release@v2` 上传 `install.sh`、五个资产与 `SHA256SUMS.txt`。
   - `draft: true` 恒定：只创建草稿 Release，发布点击归用户（U2）。A 区本轮不运行该工作流、不推送标签。
4. `bin/`、`dist/` 均被 `.gitignore` 忽略，`SHA256SUMS.txt` 与产物不入库；清单生成约定以本单与 Makefile 目标为准。

## 二、本机重建与校验证据（A worktree，2026-12-04，含 T37/T55/T56/T61 代码）

`make release-checksums` 退出 0，五个资产均为预期格式且清单自校验全部 OK：

| 资产 | 格式 | SHA-256（本机本次构建） |
|---|---|---|
| `bin/spacepro-darwin-arm64` | Mach-O 64-bit arm64 | `0709a01c9c49aaed5c1370b860984203cb871fc2bf6cfee88e4c909abc1de665` |
| `bin/spacepro-linux-amd64` | ELF x86-64 static | `be3e42a4065dcc131cd0ef6c891223fe75948a64331144b2d2b7b34e3db4d4ec` |
| `bin/spacepro-linux-arm64` | ELF ARM aarch64 static | `043463eeef087828ee7e7a4bf11cef8368f22c1707f1c34f9ec80e2bc3e22a0e` |
| `bin/spacepro-sshd-arm64` | ELF ARM aarch64 static（设备守护） | `af3a8d9783818d70818c8790bc42409a2b6d8c71ffae8bd5972c7f20cf7db02b` |
| `bin/spacepro-windows-amd64.zip` | ZIP，内含 PE32+ x86-64 `spacepro-windows-amd64.exe`（约 15.7 MB） | `7cee2295303954bd47700ac05d7b9b8f6d4aec692f7709f54b8b28cfe8c3611e` |

- `cd bin && shasum -a 256 -c SHA256SUMS.txt`：5/5 `OK`。
- 用 `install.sh` 同款 awk（`$2` 取文件名、去 `*` 前缀、按资产名匹配）对四个代表性资产名取哈希，均命中上表对应值；清单格式与安装器兼容。
- 版本 ldflags 为 `-X main.version=0.3.0`（`VERSION ?= 0.3.0`，工作流可按标签覆盖）。本轮未改版本号；是否发 v0.3.1/v0.4.0 由用户发布决策（U2）。
- 两个 YAML 经解析校验；Release notes 拼装块在本机用真实计数表模拟生成成功。

## 三、计数同源真值（T05，供 E 区 T06 与 Release 说明引用）

当前注册表（含本轮新增但标注 NoMCP 的 `mcp status`，不进 MCP 目录）实测：**只读 52 / 写 39 / 总计 91**，与 `cmd/spacepro/testdata/mcp_counts.json` 黄金台账一致（`TestMCPCountGoldenGate` 等通过）。分组 TOTAL：app 10、wireless 10、xr 17、mac 9、system 8、gazedrop 5、cast 5、captions 4、gaming 4、netdeck 4、recipe 3、offline 3、device 2、docs 2、toolchain 1、qa 1、doctor 1、redact 1、repo 1。E 区更新 README/SKILL/发布说明时以此为准，旧数 64/61/41/70/68/39 不得残留（T06）。

## 四、仍需用户/后续闭环

- U2：授权推送 `v*` 标签或手动运行 `Release` 工作流；检查草稿 Release 的资产与计数说明后亲自点击发布；发布后 `install.sh` 的 `releases/latest/download/install.sh` 与各资产 URL 才对公众可用（工作流已把根 `install.sh` 列为资产）。
- 本机哈希是本轮 worktree 构建的证据；正式 Release 资产以 CI（ubuntu）重建产物的 `SHA256SUMS.txt` 为准（Go 可复现构建用了 `-trimpath` 与固定 ldflags，但不同宿主/工具链的 BuildID 可能不同，哈希不必与本单相同；清单自校验与 install.sh 端到端校验才是门禁）。
- U7：Windows 宿主解压 zip、校验 sidecar/清单、运行 `MACOS_ONLY` 提示的实测仍待用户机器。
- 本单不含 IP、序列号、凭据或本机绝对路径；哈希为公开校验值。
