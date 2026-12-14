# 点尺 · Point Ruler

在 PICO Space Pro 的透视空间中，用头部瞄准地面、墙面或桌面，量出两个表面点之间的直线距离。共享空间里的启动页支持中文和英文。

![点尺实际测量面板，合成测试中首测 50 厘米、复测 48 厘米，相差 2 厘米](artwork/repeat-measurement.webp)

这张图来自 0.2.0 正式 Compose 控件的离屏操作，用合成坐标验证两次独立读数。PICO Space Pro 的后台测试加载了 SDK 类型，并用合成平面验证 1 米射线命中和 0.50 米两点距离。房间内实物与标尺的误差仍需佩戴测量。

## 使用

1. 在启动器打开「点尺」，选择「开始测量」。首次使用时允许访问空间数据，应用随后打开混合透视的全空间。
2. 缓慢转头，让头显识别周围的平面。霜白色光点显示头部正前方最近的有效交点。此时显示「头显到扫描平面」，可选择的表面距离上限为 12 米。
3. 对准起点按右手柄 **A** 或左手柄 **X**。第一个点显示为青绿色。移动准星时读数切换为「起点到准星」，可先看跨度再取点。两端不足 1 厘米时会保留起点，可直接移动准星再标记终点。1 厘米是此工具的最小标记跨度。选错起点可点「撤销起点」。仅用手势时，点击「三秒后取点」，再转头瞄准。倒计时结束时采样。
4. 用相同方式标记金色终点。结果可切换米、厘米。点「复测两点」会只保留首测长度，请对准同一实物重新标记两个端点。面板并排显示首测长度和两次直线距离的绝对差。差值反映重复性；实物尺寸准确度须用实体标尺验证。
5. 点「新测量」清空两次读数。退出或暂挂全空间会清除本轮测量；所选平面被移除时撤下对应点。应用只在本次会话内保留数据。

## 坐标与测量范围

应用订阅 SensePack 的 `PlaneTrackingManager`，按锚点的变换矩阵把顶点映射到全空间，用索引三角形限定可测表面。头部姿态来自 `HMDTrackingProvider`。程序将头部的前向射线投到识别出的三角形上，记录最近的正向交点，然后计算两端点的欧氏距离。没有命中或最近一次头部姿态回调超过 300 毫秒时会拒绝取点。跟踪恢复后会重新获取平面。[官方平面检测](https://developer.picoxr.com/document/spatial-sdk/plane-detection/) · [PICO 头部姿态与前向向量示例](https://github.com/Pico-Developer/PICO-Spatial-SDK-Sample-SpatialMesh/blob/c0d7090a7749e765371e55f852327a362ac73201/app/src/main/java/com/pico/spatial/sample/spatialmesh/ecs/systems/ShooterSystem.kt)

适合头显能识别的平面。曲面、透明物体和没有完成扫描的区域可能无法取点。结果按厘米取整显示，实际误差与头部定位、平面重建和瞄准有关。与实物尺的误差应在目标机型和房间中评估。此示例展示重建平面的测距；逐像素 dToF 深度与深度置信度属于另一类输入。

共享窗口只在用户选择「开始测量」时请求 `com.picovr.permission.SPATIAL_DATA`。测量只在前台全空间工作，坐标及距离仅保存在当前会话的内存中。应用未申请相机、麦克风、存储或联网权限。

## 构建与验证

需要 JDK 17 或 21、Android SDK 35 和 PICO OS 6 设备。Gradle 通过 PICO 公共 Maven 仓库解析 Spatial SDK BOM 6.3.4。首次从源码构建需要能访问 Gradle、Google Maven、Maven Central 和 PICO 的公开制品。

```sh
./gradlew :app:assembleDebug :app:testDebugUnitTest :app:assembleDebugAndroidTest :app:lintDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

从启动器选择「点尺」，或运行 `adb shell am start -n dev.spacepro.measure/.RulerActivity` 打开共享窗口。实际空间测量需要佩戴设备并授权。

无界面设备用例以空 Android Application 加载 APK 中的正式 SDK 类型和测量算法，输入合成平面，核对一米命中、五十厘米点距和未命中。它不启动 Activity 或采集空间数据。

```sh
adb install -r -t app/build/outputs/apk/androidTest/debug/app-debug-androidTest.apk
adb shell am instrument -w \
  -e class 'dev.spacepro.measure.PointRulerDeviceTest#verifiesRuntimeBindingsAndMetresWithoutStartingTracking' \
  dev.spacepro.measure.test/dev.spacepro.measure.QuietTestRunner
```

原创建模、Kotlin 实现和图标按[仓库 MIT 许可](../../LICENSE)提供。PICO SDK 及 Android 工具链分发条款以各自上游为准。图标设计源文件和导出说明见[图标说明](artwork/README.md)。
