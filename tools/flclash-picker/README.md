# FlClash 私有文件选择器

这个临时 Android 文档提供方把一个本地 YAML 交给 FlClash。使用现有 ADB 连接和 FlClash 的「配置 → 添加 → 文件」。它没有 Activity、网络服务或申请权限。Android 文件选择器能读取固定名称及大小。正文同时校验获授的单文件 URI、`com.follow.clash` 的 UID，以及官方 Android 发行版的签名证书。Android 的受信签名轮换沿用系统校验。[上游 v0.9.5](https://github.com/concord-net/FlClash/releases/tag/v0.9.5)

## 在自己的机器构建

安装 JDK 21、Android SDK 35 和 Build Tools，并将 SDK 路径设置为 `ANDROID_HOME`。从仓库根目录运行以下命令。Gradle 使用本机 Android 调试证书为 APK 签名。保留这个本地构建，CLI 交付时会验证 APK 签名并逐字节核对已安装包。

```bash
examples/stereo-viewer/gradlew -p tools/flclash-picker assembleDebug
```

产物在 `tools/flclash-picker/build/outputs/apk/debug/`。检查 [Android manifest](src/main/AndroidManifest.xml) 和[读取授权实现](src/main/java/dev/spacepro/privateprofile/qa/PrivateProfileProvider.java)。本工具申请的 Android 权限数为零，关闭应用备份，调试开关支持已授权 ADB 对**本工具**定向写入私有文件。

## 从 FlClash 导入

先用 `adb devices -l` 在自己终端确认目标。以下示例的 `TARGET`、`PICKER_APK`、`PROFILE` 分别指本人选定的头显、审过的本地 APK 和本人有权使用的 Android 配置。首次使用先确认临时包名 `dev.spacepro.privateprofile.qa` 空闲。若已安装，核对归属和完整 APK。

```bash
adb -s "$TARGET" install "$PICKER_APK"
spacepro --device "$TARGET" wireless flclash stage \
  --profile "$PROFILE" --picker-apk "$PICKER_APK" --dry-run
spacepro --device "$TARGET" wireless flclash stage \
  --profile "$PROFILE" --picker-apk "$PICKER_APK" --confirm
```

保持最后一条命令运行，在两分钟内从 FlClash 的文件选择器进入「PICO 私有配置」，选择 `PICO-personal-matched.yaml`。命令通过 stdin 把内容写入该辅助包的 0600 私有文件，核验远端摘要后才向选择器公布文件。CLI 只在同一文件描述符关闭或时间到后清理本次文件。输出 `read_to_end` 表示接收方的读取位置到达文件结尾，`opened_and_closed` 表示接收方已打开并关闭它。请在 FlClash 中核对新配置是否通过校验、是否被选中，再核实访问规则、VPN 授权与出站。此前的活动配置由 FlClash 自己管理。

同机多条 ADB 连接必须明确选择目标。包签名不通过、已装和选定 APK 不同、已有另一项待取，均会在覆盖既有文件前返回错误。连接中断令 CLI 无法确认清理时，恢复相同设备后可卸载本人为这次交付安装的临时包。提供方再次运行或访问文件时也会清理超过三分钟的本工具临时项。正常导入完成后，卸载辅助包可去掉系统「文件」中的临时来源。

```bash
adb -s "$TARGET" uninstall dev.spacepro.privateprofile.qa
```

实际 HTTPS 入站可使用 `spacepro wireless flclash probe --port 7890 --json`，端口取头显当前设置。证书由运行 CLI 的操作系统校验。FlClash「连接」页用于确认这条请求实际命中的规则与出站。[无线工作流](../../docs/WIRELESS_AND_NETWORKING.md)
