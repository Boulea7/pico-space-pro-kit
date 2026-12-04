# 交接单 A-T64：示例拆独立仓的发布工程边界与本地快照

- 任务：T64（P1，A 区，release F26/F27）。
- 边界事实：创建新示例仓、加远程、推送属外部写操作，按 KIT_BACKLOG U2 必须由用户授权并亲自执行；本轮工作流明确禁止推送/加远程/建仓。C/D 分区正在 `examples/` 内迭代（Codex 会话等），A 区按指令不触碰 `examples/`。因此本轮 T64 交付 A 区可独立完成的「拆分工程边界」：可复现快照目标、自校验、拆分步骤与新仓 CI 模板、切换门禁清单。新仓 CI 转绿与实际建仓推送列入 U2/跨区后续。

## 一、本轮已落地（A 区范围）

- `Makefile` 新增 `examples-snapshot` 目标并加入 `.PHONY`：
  - 用 `git archive --format=tar.gz --prefix=spacepro-examples/ -o dist/spacepro-examples-snapshot-$(VERSION).tar.gz HEAD examples` 导出**仅受跟踪**的 `examples/` 树，天然排除 Gradle/Node/Python 构建产物、`node_modules`、缓存与 APK。
  - 内置自校验：14 个示例根目录全部存在；归档条目不得含 `/build/`、`/node_modules/`、`/__pycache__/` 段或 `.apk/.aab/.class/.pyc` 产物后缀；生成同名 `.sha256` sidecar 并打印条目数与哈希。
  - 产物在 `dist/`（gitignored），不入库；目标可在任意检出重复执行。
- 本交接单给出拆分操作手册与新仓 CI 模板（见下）。

## 二、本机验证证据（A worktree，2026-12-04）

- `make examples-snapshot` 退出 0：`dist/spacepro-examples-snapshot-0.3.0.tar.gz`（约 5.96 MB），归档 608 个条目（对应 `examples/` 下 376 个受跟踪文件加目录条目），`sha256=44275e505225b36d1787734986cf91737d51a45fb05297c694899480dcad11e9`，sidecar `shasum -c` OK。
- 归档根下 14 个示例目录齐全：`controller-tracker-harness`、`display-cadence`、`echo-garden`、`openxr-native`、`orbit-courier`、`perspective-postcards`、`spatial-compose-kotlin`、`spatial-measure`、`spatialml-litert`、`stereo-viewer`、`tracing-table`、`unity-spatial`、`webspatial-react`、`webxr-webspatial`。
- 归档内无 `node_modules`、`/build/`、`*.apk` 等产物；受跟踪的 `gradle/wrapper/gradle-wrapper.jar` 与图片/媒体源资源按源码保留（快照自校验不把 wrapper jar 与资源图误判为产物）。
- 说明：D 区 T07 的 `examples/shared/glass-tokens/` 尚未进入本集成分支，故当前快照不含统一令牌包；拆分切换应在 T07 合入后重新生成快照。

## 三、用户授权后的拆分步骤（U2，Agent 不代执行）

推荐保留历史的子树拆分（在 kit 仓的集成分支或其克隆中执行；以下命令仅为手册）：

```sh
# 1) 从集成分支把 examples/ 历史拆成独立分支（examples 内容提升到新仓根）
git subtree split --prefix=examples -b examples-standalone
# 2) 用户用已登录的 gh 创建新仓（可见性由用户决定；示例含占位包名与第三方题材，建议先 private 或按 T29/T30 口径处理）
gh repo create <examples-repo-slug> --private --source=. --branch=examples-standalone --remote=examples-new
# 3) 推送拆分分支为新仓 main（外部写，需用户明确授权）
git push examples-new examples-standalone:main
```

若不要历史，可直接用本轮 `make examples-snapshot` 的 tarball 解包作为新仓初始快照（归档内带 `spacepro-examples/examples/` 前缀，解包后把内层 `examples/*` 移到仓根即可）。拆分后 kit 仓的 `examples/` 建议暂时保留为可构建镜像，直到新仓 CI 全绿且 C/D 区切换工作流；是否从 kit 仓删除 examples 由编排与 C/D/E 后续决定（属跨区协调，不在本轮）。

## 四、新仓 CI 模板（随拆分落地，供 A/用户在新仓 `.github/workflows/ci.yml` 使用）

边界要点：`tools/spatial-lint`（A 区所有、零 npm 依赖、node:test 34 项）当前在 kit 仓；拆分时把 `tools/spatial-lint/` 一并 vendor 到新仓同名路径，或后续发布为独立 lint 包。Web 游戏的 node 测试位于各示例 `test/` 目录，随 `examples/` 子树一起迁移；子树拆分后这些路径相对新仓根。

```yaml
name: Examples CI
on:
  push:
    branches: [main]
  pull_request:
jobs:
  lint-and-web-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: "20" }
      - name: Spatial UI linter unit tests
        run: npm --prefix tools/spatial-lint test
      - name: Strict spatial lint over the examples tree
        run: node tools/spatial-lint/cli.mjs --strict .
      - name: Browser game logic tests
        run: |
          node --test orbit-courier/test/*.test.cjs \
            echo-garden/test/*.test.mjs \
            perspective-postcards/tests/*.test.mjs
  android-unit-tests:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    strategy:
      fail-fast: false
      matrix:
        app: [tracing-table, stereo-viewer, controller-tracker-harness,
              spatial-measure, spatial-compose-kotlin]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-java@v4
        with: { distribution: temurin, java-version: "21" }
      - uses: android-actions/setup-android@v3
      - uses: gradle/actions/setup-gradle@v4
      - name: Accept SDK licenses
        run: yes | sdkmanager --licenses >/dev/null || true
      - name: Debug unit tests (offline after dependency cache warm)
        working-directory: ${{ matrix.app }}
        run: ./gradlew testDebugUnitTest
  web-visual-regression:
    if: false # 待 D 区 T21 Playwright 套件入仓后启用
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: "20" }
      - working-directory: webspatial-react
        run: |
          npm ci
          npx playwright install --with-deps chromium
          npm test
  compose-screenshots:
    if: false # 待 C 区 T15 Roborazzi 快照入仓后启用
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-java@v4
        with: { distribution: temurin, java-version: "21" }
      - uses: android-actions/setup-android@v3
      - name: Compose screenshot regression
        run: |
          for app in tracing-table stereo-viewer; do
            (cd "$app" && ./gradlew testDebugUnitTest)
          done
```

## 五、切换门禁清单（T64 验收要求「就位后再切」）

- [ ] U2：用户授权建仓/推送并完成第三节操作（Agent 不代做）。
- [ ] C/D 区在途 `examples/` 改动（T02/T03 阻断缺陷、T07 令牌包、T08–T15、T20–T27 等）先合入集成分支，再重新 `make examples-snapshot`。
- [ ] D 区 T21 Web 视觉套件与 C 区 T15 Compose 截图回归入仓后，启用模板中两个 `if: false` 作业并跑绿。
- [ ] C 区 T63：占位包名 `com.example.*`/`.debug` 改为正式包名，release 签名从环境/本地属性读取、keystore 不入库；`assembleRelease` 成功。
- [ ] E 区 T29：双语隐私政策定稿（法定主体/隐私邮箱/生效日由 U4 用户提供）；T28 商店素材入库与台账。
- [ ] 零泄漏：按 `A-T61-gitignore-hygiene.md` 第三节，先修 D 区 `orbit-courier` 测试中的连续私网 IP 字面量（否则新仓 grep 审计同样红），并处置 B/F 夹具 allowlist。
- [ ] 新仓 CI（lint + node 测试 + Gradle 单测）全绿后，再对外宣布独立仓；kit 仓与新仓的示例归属/镜像策略由编排协调。

## 六、本轮边界声明

- 未创建任何远程仓库、未添加 remote、未推送、未打标签；未修改 `examples/`、`scripts/`、`cmd/spacepro-sshd`。
- T64 在 A 区可自主完成的工程边界（快照目标、校验、手册、CI 模板、门禁清单）已提交；任务表中「新仓 CI 绿」的完整验收依赖 U2 外部授权与 C/D/E 区前置任务，按工作流规则在此交接，不计为 A 区遗留代码任务。
