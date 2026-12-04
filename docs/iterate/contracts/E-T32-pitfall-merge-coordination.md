# E-T32 交接单：坑库三条强坑 + USB 固化条目已并入主干 PITFALLS（与 PR #7 文档 hunk 的去重）

- E 区 T32 已在 `claude/kit-E` 分支完成：`docs/PITFALLS_AND_HARDWARE_BUGS.md` 快速总览表新增第 12–15 行，正文新增四个带稳定锚点的主表条目：
  - `#pit-reboot-tmp-services` → §2.6 整机重启后无线端口归零、`/data/local/tmp` 守护不自启（现象→只读检测命令→恢复→T41/U3 真机边界）；
  - `#pit-usb-pin-wear-guard` → §2.7 长驻 wear-guard 的 USB serial 固化与拔线失效（即待办所指「#7 USB 固化坑」，含 launchd PATH、多 transport、拔线不重解析三根因与当前基线的手工 plist 修补步骤）；
  - `#pit-microdroid-watchdog` → §3.7 Microdroid 受保护虚拟机强拉触发看门狗复位（含 pstore/dropbox/tombstone 取证命令）；
  - `#pit-flv-stream-drop` → §3.8 FLV 投屏断流/HTTP 200 静帧（检测链含 `cast flv-check --idle-url` 与 `cast sample-check --require-audio`，恢复分层）。
- 同步加锚点交叉引用：`docs/BUILTIN_TOOLS_AND_ARCHITECTURE.md` §4 Microdroid 工程结论、`docs/WIRELESS_AND_NETWORKING.md` Layer 1 锁机限制说明、PITFALLS 延伸阅读补 `CAST_SAMPLE_CHECK.md`/`DEVELOPER_FIELD_NOTES.md`/`store/`。

## 与 T01 合并轨的重叠提示（致 A 区）

1. PR #7（`origin/claude/cli-wear-guard-fix`，head `dcea377`）自身也修改了 `docs/PITFALLS_AND_HARDWARE_BUGS.md`：新增快速总览第 12 行与 `### 2.6 mac keepawake install 两个静默失效缺陷…`（缺陷一 PATH、缺陷二 serial 不透传、缺陷三 USB 拔线故障转移），并大改 `docs/MAC_WATCH_1PASSWORD_UNLOCK.md` §5.2。E 区 §2.7 已按 T32 要求把同一「USB 固化」主题并入主干，并**按 E 基点 `9e9a46c` 的真实代码行为**撰写（本基线 `keepawake install` 生成的 plist 不含 `EnvironmentVariables`、不透传 `--device`，PR #7 的 `internal/mac/wear_poller.go` 与安装固化尚未在基点）。
2. T01 串行合并 PR #7 时，PITFALLS 与 MAC_WATCH 可能与本提交冲突或出现重复 §2.6/总览第 12 行。建议：PITFALLS 以 E 区 T32 的四条主表条目为骨架，把 PR #7 §2.6 中「修复实现与单测名」「安装结果 JSON 字段（`serial/serial_source/program_arguments/warnings`）」作为合并后状态补进 §2.7 的「在途修复」段（届时把「在途 PR #7」改为「已随 T01 合并」并删除手工 plist 修补的临时口径）；总览表只保留一行 wear-guard 条目；`MAC_WATCH_1PASSWORD_UNLOCK.md` 以 PR #7 版本为准（E 区本轮未改该文件）。
3. 计数闭环不受本任务影响；T32 纯文档，无 Go 改动。验证：CI 同款 Markdown 链接检查（含锚点文件）通过；`scripts/zero-leak-audit.sh` 全树唯一命中仍是基点既有的 `examples/orbit-courier/test/logbook.test.cjs:125` 测试负例（见 `E-T01-gate-zero-leak-test-fixture.md`），T32 新增文本无泄漏模式。
