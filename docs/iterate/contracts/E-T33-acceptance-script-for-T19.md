# E-T33 交接单：质量门与设备验收规范已迁入主干，供 F 区 T19 实现可执行脚本

- E 区 T33 已在 `claude/kit-E` 分支把泳道两份规范去内部化后迁入主干并登记 README 索引：
  - `docs/DOD_QUALITY_GATE.md`：公开的 DoD 质量门（两档闸门、裁决规则、L1–L9 阈值表、九镜头评审锚点、证据命令速查、发布自检、PR 勾选清单）；所有命令/文件引用均按 E 基点 `9e9a46c` 实测核对（CI 三个 job、`xr soak-test/capture-shot/capture-video/interact/a11y-audit`、`system verify-apk`、spatial-lint 规则文件、`store/` 校验器）。
  - `docs/DEVICE_ACCEPTANCE_SPEC.md`：公开的设备验收规范（八步流水线、可照做的 runbook 蓝本 bash、场景卡序列、快窗/标准窗 SOP、单一写者队列规则、只读白名单、`report.json` 与 `DEVICE_QUEUE.jsonl` schema、媒体脱敏标准、窗口后三屏/显示恢复 10 步、待实测清单）。
- 迁移时删除/改写了泳道专属内容：七个兄弟应用的装机哈希/PR head/时间戳表、本机临时工作目录与 Downloads/Developer 下的绝对路径、泳道分工与 worker 名、在途应用状态、内部评审 prompt；跨仓评审索引改为指向仓内 `BUG_REPORTS.md`/`PITFALLS...`/`DISTRIBUTION_AND_STORE.md`。

## 给 F 区 T19（`scripts/acceptance/` 或 `scripts/accept-*.sh`）的实现约定

1. 以 `docs/DEVICE_ACCEPTANCE_SPEC.md` §2.1 的蓝本为规格：环境变量 `APP_PKG/APK/APP_SLUG/EXPECT_SHA256/SOAK_SEC/INTERVAL/TRANSPORT/SPACEPRO_BIN/LANE`；证据目录 `docs/device-evidence/<slug>/<YYYYMMDD-HHMM>-<lane>/`；八步产物文件名与 §5.2 `report.json` 字段保持一致。
2. 必须保留仓库脚本安全语义：`bash -n` 通过；`--dry-run` 全段预览；无 TTY 时写操作不自动批准（exit 4 对齐 CLI）；所有 adb 调用带 `-s "$TRANSPORT"`；禁止对 USB serial 做 `adb reverse`；禁用 `rm -rf`，清理只精确删除本任务产物。
3. 测试用 FakeRunner/夹具（不真调 adb）：哈希不符 exit 2、dry-run 不写设备、JSON schema 字段齐全、队列事件追加；可参照 `internal/mac` 与 `internal/xr` 现有 fake runner 测试风格。
4. 脚本驱动的 CLI 优先用已存在命令：`spacepro system verify-apk`、`xr capture-shot/capture-video/soak-test/a11y-audit`、`cast sample-check`、`mac display-check`；PR #4 `spacepro app accept`/PR #3 `device snapshot` 经 T01 合并后可替换蓝本中的手工 adb 段（文档已留注释）。
5. T19 验收要求的「用已有 CLI 回执样本（display/wireless/apk/cast）校验模板字段」可直接用仓内测试夹具与本规范 schema；真机八步执行与勾选仍属用户时间窗（U3），Agent 不代勾。
6. CI 接线（在 `.github/workflows/ci.yml` 增加 acceptance 脚本 `bash -n` 与夹具测试）属 A 区 T04；F 区只维护 `scripts/`。E 区本轮未改 `.github/` 与 `scripts/`。
