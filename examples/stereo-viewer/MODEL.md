# 单目深度

「模型」模式直接在设备上运行 MiDaS v2.1 small。每次推理把当前 RGB 帧缩放到 256 × 256，使用 ImageNet 通道均值与标准差归一化，得到浮点相对逆深度。应用把结果缩放回输入尺寸，再根据同一时刻的彩色帧合成双眼图像。白色表示估计较近，黑色表示较远。模型无法给出米数，遮挡背后的细节也需要重建。[模型卡](https://huggingface.co/litert-community/MiDaS-small/blob/60029dd423757afaed8f7a38fb4042b105ca1f6e/README.md)

Android 使用 LiteRT 1.4.2，在同一后台线程创建、调用和释放推理器。应用先尝试 GPU 委托。设备驱动不支持或首次执行失败时，会尝试启用 XNNPACK 的 CPU 路径，再回退到内置 CPU 算子。快速模式有独立的图像线索算法。视频会短时间复用相邻的深度图，场景切换和快速运动可能出现短暂错位。佩戴时可以减弱视差或将其归零。

首次构建会把固定版本的权重校验后装入 APK。权重为 33,507,904 字节，SHA-256 为 `bec9bce704789e504ec306196fcb0aabe90fd25c2b9d7db382339741950890ca`。已下载过的文件也可以用 `python3 scripts/prepare_model.py --source /path/to/midas_small_256_fp16.tflite` 预置。模型运行无需联网。[准备脚本](scripts/prepare_model.py)

MiDaS 原始权重采用 MIT，EfficientNet-Lite3 主干采用 Apache-2.0。APK 内随附原始许可、转换出处、权重摘要和 Android 运行库声明。[署名与许可证](app/src/main/assets/model-licenses/ATTRIBUTION.txt)

## 本机验证

安装 FFmpeg 后，以下命令可在桌面用 CPU 执行实际推理。它检查沙丘照片的近远层次、水平翻转一致性与重复运行误差，再比较演示视频两个时间点的深度图。输出的时延只描述运行这条命令的计算机。

```sh
python3 scripts/prepare_model.py
uv run --isolated --with ai-edge-litert==2.2.0 --with pillow python scripts/check_model.py
```

添加 `--report report.json --depth-image dunes-depth.png` 可保存数值和灰度图。头显的 Android 测试会另外报告实际使用的后端和推理用时。[设备测试](app/src/androidTest/kotlin/dev/spacepro/stereoviewer/DeviceMediaTest.kt)
