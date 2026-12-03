# Spatial Compose 空间练习

这个 Kotlin 示例使用 PICO Spatial SDK 6.3.4。捏合或按手柄扳机会增加计数，可单独试听提示音。打开侧窗后可以在主窗口继续计数，也可以用系统返回键先关闭侧窗。界面默认使用简体中文，底部工具栏可切换英语。

主窗口使用浅色阅读面，侧窗显示明细。浮动工具栏使用 PICO 的系统材质背景，左上高光与右下补光沿表面渐隐。在“规格”页打开“减少透明度”，主窗、侧窗、立体窗和工具栏会换成实底，选择会保留到下次启动。示例保留 60 dp 点击区域、16 dp 控件间距和 24 dp 重置间距。交互参数、色彩和字号集中在同一份文件。[SpatialTokens.kt](app/src/main/kotlin/com/example/spacepro/tokens/SpatialTokens.kt)

## 构建和检查

在本目录使用 JDK 21 和 Android SDK 35 构建。

```sh
./gradlew assembleDebug
node ../../tools/spatial-lint/cli.mjs --strict .
```

APK 位于 `app/build/outputs/apk/debug/app-debug.apk`。连接已授权的头显后可用 `adb install -r` 安装该文件。在头显上分别检查确认手势、手柄返回和提示音。编译可以检查 API 和资源，空间体验需要佩戴设备验证。
