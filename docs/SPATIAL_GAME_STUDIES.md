# PICO OS 6 的七种短局游戏

《引力邮差》已有三条可试玩的邮路，同一次发射可以比较预报和真实轨迹。《回声花园》让玩家接奏一句乐谱，《借景邮票》让人调整取景位置，拼出想象中的图案。下文保留首局设计和验收条件。项目入口记录已实现的玩法和实测范围。[试玩引力邮差](../examples/orbit-courier/README.md) · [试玩回声花园](../examples/echo-garden/README.md) · [试玩借景邮票](../examples/perspective-postcards/README.md)

公开产品给出了可以借鉴的具体机制。《Cubism》让玩家旋转积木、对准空缺，《拼图巡游》让拼好的立体片段逐渐还原为一个地方。Open Brush 则把个人绘制的空间作品保存在本地，并让作者自行决定是否发布。这里沿用“**一次动作看得见变化，一局结束留下可带走的内容**”这个设计选择。以下关卡、谜面和分享方式均为本项目的提案。商店图、关卡、配乐和玩家创作各自的权利仍归原作者。[Cubism 官方商店页](https://store-global.picoxr.com/global/detail/1/2367) · [拼图巡游官方商店页](https://store-global.picoxr.com/cn/detail/1/2870) · [Open Brush 作者的保存与分享说明](https://docs.openbrush.app/user-guide/saving-and-sharing-your-open-brush-sketches)

## 三个先做的方向

### 引力邮差 · 调整一次发射

**前 30 秒。** 0–6 秒，桌面上只有一颗星体、邮船和接收站。6–13 秒，捏住发射点，向后拖，船前方出现短段预测轨迹，松开即发射。13–20 秒，第一次从站旁掠过，镜头留在原地，上一笔轨迹逐渐变淡。20–30 秒，再试一次，只改拖动方向或距离，看船能否进站。若第一次就成功，可以同一局试着用更短的拖距送达。

**为什么适合头显。** 固定在桌面上的轨道盘可以从上方和侧面观察。手在三维空间中移动，输入投射到清楚可见的发射平面。侧身观察只换视角，初始速度由玩家的拖距与方向决定。手柄射线和裸手捏合走同一套按住、预览、释放动作。丢失追踪时撤销这次拉动。

**怎样让朋友想接手。** 现有三关依次使用单月、双引力和巡航收件站。移动收件站让最后一关同时考验方向和抵达时机。重试保留上一条轨迹，用虚线和实线区分两次尝试。录一段固定机位的“擦过空间站 → 调整 → 送达”，关底留一张带关卡号和两条轨迹的明信片，朋友能在相同布局复现。[Kenney Space Kit，作者发布的 CC0 船与空间站部件](https://kenney-assets.itch.io/space-kit)

**原型先验这两件事。** 同一发射输入分别以两档渲染节奏运行，预览线和真实模拟要落到相同的位置并产生相同胜负。进入和退出沉浸后，静止桌面仍应留在原位。作者已接入 Canvas 2D 轨道盘、方向与力度按钮、可选 WebXR 固定桌面，以及重试时保留上一笔轨迹。预览与飞行共用 120 Hz 固定步长和扫掠碰撞检测。这里的 120 Hz 属于物理计算。明信片是后续提案，轨迹一致性、头显帧率、手柄和裸手分别记录实测。

### 回声花园 · 听一句，再回奏

**前 30 秒。** 0–5 秒，玩家面前三株高度与轮廓不同的植物分别发出一个短音。5–12 秒，从左叶、右花到中间苇管依次演奏第一句。12–20 秒，玩家指向对应植物，逐个回奏。20–30 秒，回奏正确就添一个音，答错可立即重听本句。先让玩家收到一次完整的音乐回应，再扩到六株或自由演奏。

**为什么适合头显。** 声音固定在每株植物的位置。玩家转头后，右花仍在原来的花盆里发声。手或手柄指向同一朵花即可回奏。静音时保留与乐句等长的可见脉冲、形状和编号。录屏时，一个动作、一个音和一个花瓣变化要能对应上。原型可用程序生成的三音组，加入 Kenney 木、金属等短击音做区分。Web Audio 的监听位置和朝向用于驱动声像，首版不需要使用玩家麦克风。[PICO 官方空间音频示例](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialAudio) · [Web Audio 的空间声源](https://www.w3.org/TR/webaudio/#PannerNode) · [Kenney Impact Sounds，CC0](https://kenney.nl/assets/impact-sounds)

**怎样演示和验收。** 录制同一局的有声和静音版本，让旁观者凭画面也能跟出“2、1、3”。两个玩家输入同一关卡种子时应听到同一乐句，错误后重听应从句首开始。作者正在制作 WebXR、Web Audio 和离线窗口入口。植物世界定位、静音通关、完成后的短谱分享分别验收。

### 借景邮票 · 移动视点，让散件成为一个图案

**前 30 秒。** 0–5 秒，给玩家一张只有鲸尾轮廓的邮票。5–15 秒，透过小取景框看桌上的拱桥、叶片和孤立的石块，左右偏头就能看出三者的深度。15–24 秒，固定取景框，小幅调整视点，让三件物体拼出鲸尾。24–30 秒，按下快门，得到一组“鲸尾照片”和“散件侧视图”。两张图之间的反差就是谜底。

**为什么适合头显。** 两只眼睛和前后视差提供线索，玩家的观看位置会改变物体的重合关系。坐姿模式可拖动整座景台，把正确视点移到舒适距离。首版只做一处几何布景、一个目标轮廓和一个锁定相机，照片只渲染虚拟物体。用 Kenney 树叶、岩石和自己搭的桥即可做完。若增加环境光照，可采用 Poly Haven 的低对比摄影棚素材。[Kenney Nature Kit，CC0](https://kenney.nl/assets/nature-kit) · [Poly Haven Studio 环境光](https://polyhaven.com/a/poly_haven_studio) · [Poly Haven 素材许可](https://polyhaven.com/license)

**怎样演示和验收。** 先给旁观者看成品，然后用一个连续镜头从正面揭晓散件，最后从侧面回到成品。一关只判定取景框里的预定轮廓覆盖率，设短暂稳定时间，避免头部微动导致成功状态跳变。站着能找到的解，坐着通过移动景台也应找得到。用三个视点核对成功、接近和明显失败，成立后再做第二张邮票。

成品提供鲸落湾、橘帆港和苔原谷三景。桌面和手机宽度的浏览器均完成过取景；相册在断网重开后保存三张构图，也能导出玩家这次拍下的 1600 × 1000 像素明信片。[借景邮票操作和验收](../examples/perspective-postcards/README.md)

## 四种不同的备选玩法

| 游戏循环 | 玩家前 30 秒做什么 | 头显提供的动作 | 如何演示、复玩及复用素材 |
| --- | --- | --- | --- |
| **潮汐灯塔**，在变动条件中调度 | 0–6 秒看到两艘船和交叉航道。6–13 秒转动桌边信号灯放行第一艘。13–23 秒潮线改变，玩家让第二艘在浮标边等待。23–30 秒再次放行，在小航图上看到两船安全靠岸或发生冲突的位置。 | 从桌侧辨认船首方向，从上方看航道交点。玩家拨动面前两座有实体朝向的灯塔，视点与航程分开。 | 用同一潮汐表录两次，一次抢行、一次等船。结果保留两条航迹与等待时间供朋友挑战。原型只需两船两灯，采用作者发布的船、岛和码头，航线自行绘制。[Kenney Pirate Kit，CC0](https://kenney.nl/assets/pirate-kit) |
| **影子裁缝**，制作可从两个方向阅读的雕塑 | 0–5 秒看到墙上的蘑菇剪影。5–15 秒捏住圆盘和短柱拼出帽子和梗。15–24 秒打开侧灯，第二面墙出现不完整的钥匙孔。24–30 秒只移动一块，让两面同时接近目标。 | 两块投影面互成直角，玩家转头就能对比。换手或单手旋转工作台均可，一次移动会同时改变两幅影子。 | 视频保留转头的连续过程，成品导出正影、侧影与雕塑三张小图。首关用原创几何轮廓、解析投影，省去灯光贴图库。若复用 A-Painter 的笔划交互代码，保留 MIT 许可。其作品库只用作观察。[A-Painter 源码](https://github.com/aframevr/a-painter) · [代码许可证](https://github.com/aframevr/a-painter/blob/master/LICENSE) |
| **弹珠补桥**，放件、试跑、局部返工 | 0–5 秒，落下一颗球露出断点。5–15 秒抓起两段轨道接在断点两端。15–23 秒试跑，球从过高的第二个接头弹出。23–30 秒压低该接头、再放球。 | 玩家从下游侧面看高度差，从正上方看弯道偏移，伸手改变部件俯仰。允许旋转模型观察背面。 | 只做一条轨道和两件可换零件。第一颗飞出、第二颗通过的对照适合短片。分享部件布局可让别人换一种接法。初版可用吸附接口限制自由度。[Kenney Marble Kit，CC0](https://kenney.nl/assets/marble-kit) |
| **微缩侦探**，比较两次演出并指出矛盾 | 0–7 秒看列车模型从柜前经过，售票员将一把椅子推入桌下。7–16 秒场景倒回、第二遍演出。16–24 秒观察桌下空隙或从侧面查看。24–30 秒圈出本次被换位置的凳子，得到前后两幅证据。 | 观察点决定道具是否被柜门遮住，抬高或挪近模型可替代蹲下。锁定桌面后，玩家移动头部不会改变剧场内的陈设。 | 手工编排一次移动，仅换一个道具，记录同一观察角度的前后帧。先给朋友看十秒无字幕谜面，再揭晓。场景用自制几何，椅、桌、柜可选 Kenney 家具包。[Kenney Furniture Kit，CC0](https://kenney.nl/assets/furniture-kit) |

## 从窗口原型到头显体验

桌面鼠标或触屏足以验算轨迹、乐序、投影和得分。上头显后，另外核验手柄射线、捏合、短暂追踪丢失、暂停与恢复，并记下实际启用的输入模式。PICO 文档区分由系统处理的眼手选择与直接使用手部关节数据。Unity 可通过 XR Hands 读取关节，WebXR 样例会询问可选手部能力，丢失姿态或设备缺少该能力时需提供能完成同一局的输入。桌面版成绩不能用于证明头显输入或双目帧率。[PICO 交互说明](https://developer.picoxr.com/document/web/interaction/) · [PICO Unity 手追踪](https://developer.picoxr.com/document/unity/hand-tracking/) · [Unity XR Hands](https://docs.unity3d.com/Packages/com.unity.xr.hands@1.5/manual/index.html) · [WebXR 关节示例与可用性判断](https://github.com/immersive-web/webxr-samples/blob/main/immersive-hands.html)

每款都可以先用固定虚拟景台。需要记住真实桌面的位置时，再按 SDK 文档核对场景状态、权限和能力支持。一次放置被拒绝或追踪丢失，应能回到手动摆放。游戏截图只渲染虚拟场景，分享前先看本地预览。路线和测试环境单列为浏览器窗口、头显窗口、浏览器沉浸或原生沉浸。当前 Space Program 中国区赛规按实际 SDK 与应用形态划分赛道，WebXR 原型的参赛归属需另行确认。[PICO 空间容器](https://developer.picoxr.com/document/spatial-sdk/learn-about-spatial-containers-and-space-states/) · [PICO 空间锚点](https://developer.picoxr.com/document/spatial-sdk/spatial-anchor/) · [WebXR 放置样例](https://immersive-web.github.io/webxr-samples/hit-test-anchors.html) · [赛事规则第 2–3 页](https://spaceprogram-cn.picoxr.com/docs/pico-space-program-rules.pdf)

社区试玩可以只做本地交换。轨迹卡包含关卡版本、初始条件与拖动向量。短谱记录种子、音序与节拍。邮票记录虚拟景台和取景相机参数。拿另一份干净安装打开同一份数据，核对是否得到相同轨迹、乐句或构图。展示素材与截图可以独立发布，玩家房间画面、个人账号、设备标识均不进入这些挑战数据。

**素材许可。** 本文链接的 Kenney 资源是具体资产包，作者标为 CC0。Poly Haven 的 CC0 覆盖其 HDRI、纹理和模型。采用 WebXR Samples 或 A-Painter 的 MIT 代码，应随分发保留相应版权与许可文本。PICO 空间音频样例仓库的代码采用 Apache-2.0，应一并核对该项目随附资源的说明。若邮差后续使用 NASA 的真实模型或照片，按单个资源署名、第三方权利和 NASA 媒体指南核对。当前用 Kenney 部件即可完成三关。[Kenney 许可说明](https://kenney.nl/support) · [WebXR 样例许可证](https://github.com/immersive-web/webxr-samples/blob/main/LICENSE.md) · [PICO 音频样例许可证](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialAudio/blob/main/LICENSE.txt) · [NASA 3D 资源](https://www.nasa.gov/3D-resources/) · [NASA 媒体使用指南](https://www.nasa.gov/nasa-brand-center/images-and-media/)
