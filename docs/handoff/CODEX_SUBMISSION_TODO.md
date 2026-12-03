# 交给 Codex：参赛与上架前的待办（2026-12-04 汇总）

> 来自 Claude 泳道的只读核查，Codex 维护的代码和交付包都没有改动。每条后面写了出处，细节和证据看对应文档。需要用户决定或本人操作的事项单独列在最后，Codex 不必等它们就能先做前面的工作。

## GazeDrop XR

1. 商店展示名「GazeDrop XR」与包内 `app_name`「GazeDrop」不一致（aapt2 实测 application-label 为 `GazeDrop`）。二选一统一：改 `strings.xml` 两处，或把商店名、详情图抬头和视频封面改回「GazeDrop」。出处：`reviews/CODEX_STORE_PREP_REVIEW.md` P0-1。
2. 隐私政策草案补三处：`com.picovr.permission.EYE_TRACKING`（`spatial/StageTracking.kt` 实际使用）、`gazedrop://beam?peer=` 深链入口、数据存储地点。出处：同上 P0-2。
3. 审核员拿不到 macOS 伴侣，核心流程无法复现。要准备公开下载地址和安装步骤，并写进审核备注（≤1000 字符）。另外删掉备注末句的内部说明。出处：同上 P0-4、P1-5。
4. 详情图里有烘焙进画面的「macOS」字样，05/06 两张建议重做；提交前用最终签名包在真头显补录配对和系统保存画面。出处：同上第二节。
5. 第三方 IP 名称清理（161 处）。出处：`handoff/IP_NAMING_RISK.md`、`IP_RENAME_MAP.md`；需要用户先定原创名。

## 描图台

1. 审核备注的末句是写给提交人的（「送审前请用最终包核验……」），改成写给审核员的复现说明。版本介绍里的「改为」是相对旧版的说法，首发版不适用，要换掉。出处：`reviews/CODEX_STORE_PREP_REVIEW.md` 描图台节。
2. 隐私草案补一句数据存储地点（不设服务器，图片与标定数据只存头显本地）；填齐占位后由本人发布 HTTPS 中文页。出处：同上 P0-1。
3. 去掉图内 QA 注记，02、05 两张建议重做。出处：同上。
4. 上 Vibe Lab 需要独立仓库和根目录 `vibelab.yaml`，目前在 kit `examples/tracing-table` 下，检查器唯一 FAIL 就是缺根 yaml。出处：`SUBMISSION_READINESS_CODEX_EXAMPLES.md`。
5. 与 Claude 泳道的临摹台同类，只能报一款。两种合并方案见 `reviews/TRACING_APPS_COMPARE.md` 和看板 W53，由用户决定。决定前不必移植。

## 其他 Codex 作品（详见 `SUBMISSION_READINESS.md` 与 `SUBMISSION_READINESS_CODEX_EXAMPLES.md`）

- Neon Coaster：`android/vibelab.yaml` 有 16 个枚举格式 FAIL，release 挂着 debug 签名开关，都是当天能修完的；名字里的「2077」需要收口；赛道更可能属于沉浸内容创作，需要向主办方确认。
- NetSight：IP 名称 142 处；缺中英双语 `PRIVACY.md` 与隐私 URL；清单契约和签名开关待收尾。媒体隐私修复（P1）的位置只记在私有笔记。
- HoloVoice：缺中英双语隐私政策和 2560×1440 真实详情图；315 MB 模型不进安装包，离线核心流程能否走通需要证明。
- Persona：检查器 FAIL（云构建版本契约、Gradle 里调 npm）；占位包名 `com.example.persona.spacepro` 要换成正式 applicationId；商店素材、正式签名、双语隐私政策都缺。
- 点尺、视差放映室、回声花园、引力邮差、借景邮票：要上 Vibe Lab 都得先从 kit 拆出独立仓库；后三款是 WebView + WebXR 混合形态，能报哪条赛道需要主办方确认。
- Buffin：不建议本届提交（依赖未合并的上游 PR、协议版本错配、非独立仓库）。

## 需要用户本人做或决定

- 长期发行签名密钥（所有候选包现在都是 Android Debug 证书）。
- 开发者组织认证、发行商名称、客服邮箱、隐私政策 HTTPS 页、国区分级和备案选项。
- GazeDrop / NetSight 的原创替换名。
- 临摹类应用选哪一款。
- 每款作品的真机 30 分钟验收。
