# 在电脑上试玩社区游戏

第一次试玩《引力邮差》，可直接下载并解压，在浏览器里完成一封投递，再把挑战码发给朋友。[十分钟试玩指南](COMMUNITY_PLAYTEST.md)

在仓库根目录首次运行以下命令。如果已把 `spacepro` 加入 PATH，可以直接使用 `spacepro gaming demo`。

```sh
make build-spacepro
./bin/spacepro gaming demo --list
./bin/spacepro gaming demo orbit-courier
```

在这台电脑的浏览器中打开终端打印的地址。页面和游戏资源都来自已下载的仓库。服务器只监听本机回环地址，按 **Ctrl-C** 即可关闭。

| 游戏 ID | 试玩方式 |
| --- | --- |
| `orbit-courier` · 引力邮差 | 点击「投递」发射邮件，也可以拖动星图调整方向。 |
| `echo-garden` · 回声花园 | 开始合奏后跟随旋律点奏植物，或选择自由演奏。 |
| `perspective-postcards` · 借景邮票 | 拖动或按方向键调整取景，点击「拍摄」试拍。 |

命令从当前目录或可执行文件附近寻找仓库，也可显式指定 `--repo /path/to/pico-space-pro-kit`。默认自动选择空闲端口，固定地址可用 `--port 8765`。`gaming demo --list --json` 返回本次 checkout 包含的游戏。新的游戏目录采用 `examples/<id>/web/index.html` 即可被发现。

此入口运行桌面浏览器版本，可验证鼠标、键盘及游戏逻辑。在头显体验空间模式，请使用对应游戏的 Android 包；追踪、控制器和头显内实际画面需要在设备上验证。
