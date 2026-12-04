# E-T28 交接单：`store/` 素材库入库后的 .gitignore 例外与 CI 接线（致 A 区 T04 / T61）

- E 区 T28 已在 `claude/kit-E` 分支完成首批 25 件商店素材入库：`store/gazedrop/`（14 件）与 `store/tracing-table/`（11 件），含图标/R1001 图层、2560×1440 海报与详情图、1024×1024 方图、1 段 1080p MP4；配套 `store/README.md`（命名约定与脱敏审查记录）、`store/LEDGER.json`（哈希/尺寸/审查标记）、`store/SHA256SUMS`、零依赖校验器 `store/validate-store-assets.mjs` 与 `store/validate-store-assets.test.mjs`（`node --test store/` 6/6 通过，校验器对真实树 25/25 通过）。README 仓库布局表与 `docs/DISTRIBUTION_AND_STORE.md` 已登记 `store/` 入口。

## 需要 A 区处理的两件共享文件事项（E 区无权改）

1. **`.gitignore` 例外（T61 范围）**：根 `.gitignore` 第 14–16 行全局忽略 `*.png`、`*.jpg`、`*.mp4`，因此 `store/` 媒体本次以 `git add -f` 强制入库（与仓内已有 42 个被跟踪 PNG/JPG/MP4 资源的先例一致）。建议在 `.gitignore` 增加显式例外，使后续素材更新无需 `-f` 且不会误伤根目录二进制，例如：
   ```gitignore
   !store/
   !store/**/*.jpg
   !store/**/*.jpeg
   !store/**/*.png
   !store/**/*.mp4
   ```
   （请按 gitignore 规则验证目录未被忽略时的取反写法；`store/` 下文本文件本就不被忽略。）
2. **CI 接线（T04 范围，可选但建议）**：在 `.github/workflows/ci.yml` 的 docs/脚本/零泄漏 job 中增加两步（Node 18+ 即可，零依赖）：
   ```yaml
   - name: Store asset ledger validation
     run: node store/validate-store-assets.mjs
   - name: Store validator unit tests
     run: node --test store/
   ```
   这样素材命名/尺寸/哈希漂移会在 PR 阶段阻断；E 区后续替换 T11/T12 后的描图台截图时会重跑同一门禁并更新台账。

## 不属本次交接的事项

- T29 双语隐私政策正式稿仍卡在用户提供法定主体/隐私邮箱/生效日/适龄渠道（U4）；泳道 `docs/store-kit/privacy/` 已有 9 个应用的证据版草案（含 `{{发行主体}}` 等占位与本机路径，不能直接公开迁入）。
- 最终签名包实拍与佩戴端到端商店画面为真机待验；GazeDrop 素材中公开照片的许可复核见 `store/README.md` 第 6 节。
