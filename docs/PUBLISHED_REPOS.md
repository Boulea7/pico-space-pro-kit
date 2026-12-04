# 已发布的仓库与提交 ID（2026-12-04 午后）

> 用户已授权，由 `scripts/publish-new-repos.sh --yes` 以个人账号公开发布，只推 `main`，不推标签；推送前已对本地历史去掉所有联名尾注，并清理了本机绝对路径。表中提交 ID 是**首次发布时**的 `main` 头；后续迭代会产生新提交，**比赛提交时要以提交当天的最新提交 ID 为准**（见各仓库 `git rev-parse main`）。

| 仓库 | 作品 | 首次发布的 main 提交 ID |
|---|---|---|
| [Boulea7/vibelab-starter](https://github.com/Boulea7/vibelab-starter) | Vibe Lab 起手模板与检查器 | `7d8615ba8446db57f213890b5931c33eea05e8b2` |
| [Boulea7/wordspace-xr](https://github.com/Boulea7/wordspace-xr) | 空间单词卡 WordSpace | `d1796a22e2ded31cb16ec40abe70f835f8accc2a` |
| [Boulea7/focusspace-xr](https://github.com/Boulea7/focusspace-xr) | 专注舱 FocusSpace | `270bed7cef373ff2501144130e510b38bf44cfb3` |
| [Boulea7/gaze-repel-xr](https://github.com/Boulea7/gaze-repel-xr) | 眼神退退退 Gaze Repel | `b4d90ed1aa93b13e1ff565d4a3051bf382922daa` |
| [Boulea7/cloudbreath-xr](https://github.com/Boulea7/cloudbreath-xr) | 云息 CloudBreath | `ece59be049d438b85cf638478e88f02bf7c7ff83` |
| [Boulea7/lamp-letters-xr](https://github.com/Boulea7/lamp-letters-xr) | 灯下回信 Lamp Letters | `06682da9395a0c944b9e87d8f596544988ffdde8` |
| [Boulea7/spatialfiles-xr](https://github.com/Boulea7/spatialfiles-xr) | 空间文件 SpatialFiles | `13764918f2a07ffb6e70b6f10f5988e24a01cbbb` |
| [Boulea7/meme-museum-xr](https://github.com/Boulea7/meme-museum-xr) | 抽象名画馆 Meme Museum | `37cbcabb4f8d4e5637861478a6624b16828b5449` |
| [Boulea7/tracespace-xr](https://github.com/Boulea7/tracespace-xr) | 临摹台 TraceSpace（含 MR 运行时） | `c9bacca2611ae67a0655a6b2fc714edba097968d` |
| [Boulea7/laser-party-xr](https://github.com/Boulea7/laser-party-xr) | 激光派对 Laser Party（WebXR） | `58d079c112f3eab03699e26df774e23ff266d805` |
| [Boulea7/tracing-table-xr](https://github.com/Boulea7/tracing-table-xr) | 描图台 Tracing Table（独立成仓，取自套件示例目录；12-04 14:35 发布） | `6ea99bb28a51880a77f5bd21aff8faca2c2f8892` |
| [Boulea7/photospace-xr](https://github.com/Boulea7/photospace-xr) | 空间相册 PhotoSpace（新建，白色液态玻璃；12-04 17:00 发布，Apache-2.0） | `7cccef720512d7416dbca46a5f8ba596fd2a61ee` |
| [Boulea7/fitcounter-xr](https://github.com/Boulea7/fitcounter-xr) | 健身计数 FitCounter（新建，仅用头部与双手柄 6DoF 计数；12-04 19:00 发布，MIT） | `44353c1a2fb6eb1ebf462040b7d750e5c0e25680` |
| [Boulea7/spatialpuzzle-xr](https://github.com/Boulea7/spatialpuzzle-xr) | 空间拼图 SpatialPuzzle（新建，14 张原创场景 + 自有照片，面板模式，离线零权限；12-04 20:00 发布，MIT） | `456b2f8748cb9a46782041911817547577ba385a` |
| [Boulea7/musicspace-xr](https://github.com/Boulea7/musicspace-xr) | 空间音乐 MusicSpace（新建，25/37/49 键空间钢琴 + 8 垫鼓组 + 跟练瀑布，原创合成音频，零权限；12-04 21:00 发布，MIT） | `15e7779e8316efea7207dd2adb86e39d6f3ec85b` |
| [Boulea7/openstereo-xr](https://github.com/Boulea7/openstereo-xr) | OpenStereo 开源2D转立体（新建，本地照片/视频经 CPU DIBR + MiDaS Small 生成双眼 SBS，离线零权限；12-04 21:30 发布，MIT；MiDaS 权重不入库） | `de8566960ac5a6eb7a2af46a4a110dd088ce2fa2` |
| [Boulea7/slidespace-xr](https://github.com/Boulea7/slidespace-xr) | 空间课件 SlideSpace（新建，离线 PDF 课件：W1 观众窗 + W2 演讲者窗 + 380dp 设置子窗，三色激光与聚光灯，备注/计时/缩略图，白纱/书签/最近库，零权限无 INTERNET；12-05 00:00 发布，MIT） | `44d16e2e2021d3f06d8cb3d0fc725fbdf9283811` |

## 说明

- 提交 ID 全 40 位，用于官网提交表单的「GitHub 仓库及对应版本」字段。
- 每款作品的安装包必须由提交当天的最新 `main` 构建并签名，二者对应后再提交。
- 看板仓库 `pico-space-pro-kit` 的 `claude/takeover-board` 分支同日也重写过历史（去联名尾注），树内容未变。

## 迭代推送记录（只记最新一次，提交当天仍以 `git rev-parse main` 为准）

| 仓库 | 推送时间 | main 头 | 内容 |
|---|---|---|---|
| wordspace-xr | 12-04 14:55 | `fefa6892365e` | 第三、四轮：引导重做、法律页、玻璃材质、数据视觉、评级音效、45 分钟稳定性模拟，175 个测试；CI 改用 runner 自带 SDK |
| focusspace-xr | 12-04 14:55 | `20d40068d983` | 第三、四轮：12 枚成就墙、教练引导、统计空状态、稳定性模拟，173 个测试；英文锁定提示改短避免截断 |
| tracing-table-xr | 12-04 14:55 | `6223af34aed4` | CI 改用 runner 自带 SDK |
| gaze-repel-xr | 12-04 15:05 | `823e8aafe9be` | 第四轮：挑战码弹窗按钮对比、首页重排、首局教练气泡移到顶部、蓄力色谱、键盘准星、减弱动态补全，148 个测试 |
| tracespace-xr | 12-04 15:05 | `06e9153d9eae` | 第四轮：三步引导、权限说明、标定角点编号、双窗口海报、分段胶囊导航，222 个测试 |
| meme-museum-xr | 12-04 15:10 | `b3c71c7bac1f` | 第三、四轮：45 分钟稳定性模拟、证书面板防碰撞、手柄提示与常驻射线点，157 个 Web 测试 |
| spatialfiles-xr | 12-04 16:25 | `62c56b4339dc` | 第四轮：首启死路修复与终稿文案、键盘兜底、长按拖拽整理、传输协作取消、SAF 浏览移出主线程、减弱动效接线、首启图加高不再裁字，222 个测试 |
| lamp-letters-xr | 12-04 15:20 | `79bd0426f2c7` | 第四轮：翻页箭头移到页脚分页区，不再遮挡书写框；稳定性模拟与清单，166 个测试 |
| cloudbreath-xr | 12-04 19:45 | `a132f5a639aa` | 第四轮：配置面板折叠与选中态修复、全量中英文案与非医疗声明、首启三步引导、云团体积光影重做、打卡日历按日下钻、截图扩到 18 张，163 个测试；商店简介里未填的占位已改成 GitHub 作者与 Issues |
| photospace-xr | 12-04 17:00 | `7cccef720512` | 首次发布：原生 SBS/JPS/MPO、端侧 2D 转 3D（快速深度，MiDaS 权重不入库）、360° 全景、相册墙与双窗口，229 个测试 |
| fitcounter-xr | 12-04 19:00 | `44353c1a2fb6` | 首次发布：16 个动作模板（A 级 8 个自动计数）、组数与休息、手动修正、MET 估算、W1/W2/训练 Stage 三窗口，236 个测试；BLE 心率与真机标定未做 |
| spatialpuzzle-xr | 12-04 20:00 | `456b2f8748cb` | 首次发布：3×3/4×4/5×5 拼图、14 张原创场景 + 导入照片、图库与战绩、三步引导、中英双语，268 个测试；MR 房间模式未做 |
| musicspace-xr | 12-04 21:00 | `15e7779e8316` | 首次发布：25/37/49 键钢琴（触摸/手柄/键盘/USB MIDI 四通道）、8 垫鼓组与 3 套原创鼓谱、三档跟练瀑布与错音统计、7 首公版/原创曲、双窗口 + 设置子窗，223 个测试，28 张真实渲染帧；真机延迟与 USB-MIDI 门禁未做 |
| openstereo-xr | 12-04 21:30 | `8d3bbd773557` | 首次发布：本地照片与视频 2D 转立体（快速估深 / MiDaS / 灰度图三档）、CPU DIBR 重投影、播放条与键盘等价、库窗 + 放映窗 + 设置/调整子窗，199 个测试；真机帧率、MiDaS 时延、双眼融合未做 |
| openstereo-xr | 12-04 22:00 | `de8566960ac5` | 首次 CI 失败修复：脚手架测试把「本机 git 身份、无远端」当断言，CI 全新检出必挂；改为仅本机运行，199 个测试不变 |
| musicspace-xr / openstereo-xr | 12-04 22:10 | — | 首次 CI 均已通过（musicspace 首跑被 Maven Central 429 限流，重跑通过） |
| slidespace-xr | 12-05 00:00 | `685ce919783` | 首次发布：P0 十二项（PDF 导入与哈希去重、四通道等价翻页、激光/聚光灯、W2 备注计时缩略图、中英双语、零权限）、243 个测试含 45 分钟种子化 soak 模拟；图片幻灯、白纱、书签、最近库、三步引导、字幕条（P1）与真机 30 分钟 soak 未做；发布前修了图标灰带与矩形阴影 |
| slidespace-xr | 12-05 00:15 | `1374be6` | 首次 CI 门禁作业失败修复：全新检出没有 `app/build` 目录，依赖报告重定向失败；先建目录再导出，五个作业全绿 |
| slidespace-xr | 12-05 01:30 | `44d16e2e2021` | 评委评审后迭代：商店帧改用真实 11 页样片，新增 S10 白纱遮屏（B）、S11 书签（K）、S13 最近课件书架与回首页，271 个测试；书签面板改实底；S02 图片幻灯、S15 引导、S17 字幕条与真机 soak 未做；CI 五作业全绿 |
