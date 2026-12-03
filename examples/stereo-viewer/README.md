# 视差放映室 · Parallax Studio

在 PICO OS 6 的共享空间里打开自己的照片或视频，比较原图、单目估深和双眼立体效果。所有解码和转换都在设备上完成。首次启动展示美国国家公园管理局的一张公共领域照片，还可选择两段各 4 秒的原创运动样片。「光影习作」可用来比较两眼视差，「声画同步」用三盏灯和三个音符检查视频与音轨。[素材与许可](art/README.md)

## 在头显中使用

![视差放映室的双眼照片、深度估计与立体强度设置](../../docs/media/parallax-studio-adjustments.webp)

图中是 Android API 35 离屏渲染的正式 Compose 界面，使用内置公共领域照片。PICO Space Pro 上的后台测试另外验证了本地图像解码、视频跳转、两眼图像差异和 MiDaS 推理。佩戴时的双眼融合仍待体验。

打开「视差放映室」后选择本地照片或视频。在「调整」中可以改变立体强度、交换双眼，或并排查看两眼画面。将强度降到零，两眼会得到完全相同的原图。视频支持暂停和跳转。有音轨时可切换静音，播放进度按 Android 媒体时钟更新。其他应用取得音频焦点后，可以恢复声音或选择静音继续；音轨解码失败时仍可看画面。无音轨的视频会直接播放画面。

| 深度来源 | 使用方法 |
| --- | --- |
| 快速估深 | 根据画面色彩、纹理和位置估算前后层次。适合从视频中快速观察运动与遮挡，背景与主体颜色接近时容易误判。 |
| MiDaS 模型 | 在设备上运行 MiDaS Small 256。模型估计相对深度；开销随芯片和输入而变化。视频会在动态帧上重新估计，并短暂复用邻近的深度。 |
| 灰度深度图 | 为当前照片选择另一张相同宽高比且已经对齐的灰度图。白色代表近，黑色代表远。可以用自己制作的标定图检查左右眼位移。 |

转换器按深度对每个像素重投影，近处内容覆盖远处内容。遮挡后露出的区域向相邻背景取样。完整左右眼视差在最大强度时限于单眼画宽的 2%。透明图片保留 Alpha 通道。照片处理尺寸上限为每眼长边 1024 像素。0.2.1 连续解码视频，播放时从每眼长边 384 像素开始，按实际处理时间在 256–640 像素间调整，暂停时恢复较高分辨率。首次切换到 MiDaS 会显示模型准备状态，首帧就绪后才开始走播放时钟。界面中的转换帧率按应用实际发布的新画面计数。

逐眼输出使用 PICO Spatial SDK 6.3.4 的 `StereoImage(ImageBitmap, TextureLayout.SideBySide)`。系统将合成图的左、右半幅分别送往对应眼睛。除了内置样片，可用系统文件选择器打开媒体，也可在其他应用里通过「打开方式」把已授权的图片或视频 content URI 交给放映室。Android 包名为 `dev.spacepro.stereoviewer`。[PICO StereoImage](https://developer.picoxr.com/spatial-api/6.3.4/spatialui/design/com.pico.spatial.ui.design.stereoImage/-stereo-image.html) · [PICO 空间视频维度模式](https://developer.picoxr.com/document/spatial-sdk/use-video-material/)

## 构建

需要 JDK 17 或更高版本、Android SDK 35 和 Python 3。首次构建会下载在脚本中固定到特定版本的 MiDaS FP16 权重，并核对文件长度与完整 SHA-256。随后可离线构建。模型与许可证随 APK 提供，应用运行期间无需联网。[模型准备脚本](scripts/prepare_model.py)

从本目录运行：

```sh
./gradlew :app:assembleDebug :app:testDebugUnitTest :app:assembleDebugAndroidTest
```

产品安装包位于 `app/build/outputs/apk/debug/app-debug.apk`。Android 测试包位于 `app/build/outputs/apk/androidTest/debug/app-debug-androidTest.apk`。仅需模型或 Maven 离线预置时，可用 `python3 scripts/prepare_model.py --source /path/to/midas_small_256_fp16.tflite`，然后使用已缓存依赖运行 Gradle。

## 验证

JVM 测试检查样片尺寸、取帧时间、双眼视差方向、关闭/交换效果、透明边缘、前景遮挡和缺失背景补齐。设备测试只读取本应用的已知测试媒体，覆盖系统解码、多个不同视频时刻、双眼图对比，以及本机神经网络推理。测试使用专用 Application，不打开空间窗口。

```sh
adb install -r app/build/outputs/apk/debug/app-debug.apk
adb install -r -t app/build/outputs/apk/androidTest/debug/app-debug-androidTest.apk
adb shell am instrument -w dev.spacepro.stereoviewer.test/dev.spacepro.stereoviewer.MediaTestRunner
```

在一台 PICO Space Pro 上，用 0.2.1 的正式播放控制器播放内置 480 × 270、24 fps 样片，立体强度保持默认 0.45。2.681 秒的采样中发布 62 帧，其中 61 帧内容不同，相邻发布间隔的中位数为 43.11 毫秒，95 分位为 58.73 毫秒。按 61 个发布间隔计算为 22.75 帧/秒。60 帧的每眼尺寸为 384 × 216，其余两帧为 320 × 180。该后台测试没有测量头显合成器或佩戴时的呈现帧率。

0.3.0 在 Android API 35 模拟器上通过了全部 14 项测试。57 对音频时钟和双眼画面时间记录中，音频时钟领先的中位数为 19 毫秒，绝对偏差的 95 分位为 33 毫秒。模型冷启动时，画面与音轨均从零开始，随后分别推进至 214 和 236 毫秒。测试还覆盖跳转、进入后台、静音恢复和音轨失败。模拟器以零音量运行；头显扬声器与眼内图像的最终延迟仍需佩戴测量。

![视差放映室的有声样片、暂停及静音控件](../../docs/media/parallax-studio-sound.webp)

图为正式 Android Compose 离屏渲染。样片中的三盏灯与三个原声音符均可在本地重新生成。[声音与画面标记](art/README.md)

体验层的完整验收还包括系统文件选择器、佩戴时的双眼融合、控制器操作和不同视频的持续帧率。该应用为共享空间独立作品，使用其自己的资源、转换代码及图标。
