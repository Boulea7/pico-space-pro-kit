# E-T54 交接单：断网 OS6 矩阵已交付，冷测采集器与三场景真机窗口请 F/U3 接续

- 任务：E 区 T54（`docs/OFFLINE_OS6_MATRIX.md` 新建 + `docs/OFFLINE_AI_AND_AIRGAP_WORKFLOWS.md` 互链 + README 文档索引登记），提交分支 `claude/kit-E`。
- 已完成（不需真机部分）：
  - 矩阵按 S1（断外网留 LAN）/ S2（飞行模式断 LAN，仅 USB）/ S3（飞行模式 + 重启冷测）三场景，覆盖六类能力：商店与分发、助手与语音、云数据/账号/本地媒体、投屏与传输、账号与开发者链路、空间锚点/网格/外设；每格给 `可用 / 降级 / 云端依赖 / 待冷测` 状态与证据等级（实测 / 代码 / 文档 / 待冷测），所有结论引用仓内已有文档、`internal/offline` 命令与 `docs/APP_FUNCTIONS_CATALOG.md` 的包/函数计数，未虚构断网回执。
  - 含 §2 冷测 Runbook（联网基线采集、S1/S2/S3 步骤、只读命令、证据归档与回写规则）与 §3 对外口径（可承诺 / 待冷测 / 云端依赖三档）。
  - 验证：CI 同款 Markdown 链接检查通过；新增文本过 zero-leak 五类模式定向扫描（全树审计唯一既有命中仍是 `examples/orbit-courier/test/logbook.test.cjs:125` 测试负例，见 `E-T01-gate-zero-leak-test-fixture.md`）。

## 给 F 区（T19 / T41）的可选采集器接口约定

矩阵 §2.5 提到的 `scripts/offline-system-check.sh` 属 F 区 `scripts/` 范围，E 区未创建。若实现，建议：

1. 纯只读采集：`spacepro offline probe --json`、`spacepro doctor --json`、`spacepro wireless status --json`、`adb devices -l`、`adb shell` 的 connectivity/settings/包版本/进程只读查询、Mac 侧端口与 `offline tunnel --list`；不做任何网络/系统变更。
2. 参数 `--scenario S1|S2|S3`、`--out <dir>`、`--dry-run`（默认）；无 TTY 不触发任何写动作；所有 adb 调用带 `-s` transport；输出 JSON + Markdown，字段对齐矩阵行（`domain / item / scenario / status / evidence / command / observed_at`）。
3. 测试用 FakeRunner/夹具（不真调 adb）：三场景夹具输出、脱敏断言（序列号/RFC1918/CGNAT/token 不入库）、`bash -n` 通过；CI 接线归 A 区 T04。
4. 报告 schema 与 `docs/DEVICE_ACCEPTANCE_SPEC.md` §5.2 `report.json` 兼容，可加 `offline_matrix` 字段；证据媒体按该规范脱敏后入 `docs/device-evidence/`。

## 必须用户时间窗完成（U3，Agent 不代勾）

- S1/S2/S3 三场景切换、飞行模式开关、S3 整机重启、佩戴内 Assistant 语音/空间示例/投屏观感与账号操作；建议与 T19 八步验收、T41 重启自启验证、T27/T47 外设窗口合并为一次 30–45 分钟 QA 窗。
- 冷测后把矩阵中 `待冷测` 格回写为实测状态并加日期/证据链接；若发现新缺陷，按 T35 台账格式登记 `docs/BUG_REPORTS.md` 或坑库主表（T32 骨架）。
- 矩阵中引用的 2026-12-03/04 离线验收回执在本机私有证据包（含真实设备信息），公开文档只保留结论；如需把脱敏摘要入库，由 E 区后续轮次按零泄漏审计处理。

## 与在途任务的衔接

- B 区 T38（动作级写注解/只读门禁）与 T52（`xr assistant` 104 函数域）合并后，矩阵 1.2 的 Assistant 行可从「文档+在途」升级为命令契约证据。
- B 区 T46（`xr anchors`）落地后更新 1.6 锚点行；T40（无线桥诊断解析）与 T41（`/data/local/tmp` 自启）落地后更新 1.4 的 S3 自启行。
- 本文件与矩阵均不要求改动 `cmd/spacepro/main.go`、`.github/` 或 `scripts/`。
