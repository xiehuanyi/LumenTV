# LumenTV

基于 **Go + 系统原生 WebView (`webview_go`)** 构建的极低占用、Apple TV 风格跨平台影视聚合播放器。

![LumenTV Preview](docs/preview-home.png)

## 特性

- **极低占用**：不内置 Chromium / Electron，直接复用系统自带 WebView（macOS `WKWebView` / Windows `Edge WebView2` / Linux `WebKitGTK`），打包后仅 ~3 MB。
- **Apple TV 风格**：顶部悬浮毛玻璃胶囊导航、动态氛围光巨幕轮播、今日 Top 10 排行榜、横向海报墙、继续观看进度条、自动隐藏控制栏的沉浸式播放器。
- **高清元数据 + 多源聚合**：默认免 Key 接入豆瓣高清热门榜（可选填免费 TMDB API Key 解锁 16:9 4K 宽屏剧照）；点击影片自动并发聚合本地导入的 MacCMS V10 影视源，支持详情页一键换源。
- **便捷导入**：支持远程订阅链接、本地路径、拖拽 `.json` 文件、直接粘贴 JSON（原生兼容 LibreTV 导出文件与 MoonTV `config.json`）。
- **纯本地存储**：源配置、我的片单、继续观看进度全部保存在本地配置目录，无需额外数据库。

## 下载与使用

前往 [Releases](https://github.com/xiehuanyi/LumenTV/releases) 下载对应平台安装包：

- **macOS**：下载 `LumenTV-macOS-arm64.zip`，解压后将 `LumenTV.app` 拖入「应用程序」文件夹即可。
- **Windows**：下载 `LumenTV-Windows-amd64.exe` 直接运行（Win10/11 默认自带 Edge WebView2）。
- **Linux**：下载 `LumenTV-Linux-amd64` 赋予执行权限后运行（需系统已安装 WebKitGTK）。

## 本地构建

### macOS（打包为 `.app`）
```bash
chmod +x scripts/build-macos-app.sh
./scripts/build-macos-app.sh
open dist/LumenTV.app
```

### Windows
```bash
go build -ldflags="-s -w -H windowsgui" -o LumenTV.exe .
```

### Linux
```bash
sudo apt install libwebkit2gtk-4.1-dev
go build -ldflags="-s -w" -o LumenTV .
```

### 纯 Web 模式（浏览器打开）
```bash
go run . -web -addr 127.0.0.1:8080
```

## 赞赏与支持

如果 **LumenTV** 对你有帮助，欢迎点一颗 **Star ⭐**，也可以请作者喝杯咖啡：

- **GitHub Sponsors**：点击仓库右上角的 **♡ Sponsor** 按钮
- **Buy Me a Coffee**：[buymeacoffee.com/bigersmaller](https://buymeacoffee.com/bigersmaller)
- App 内点右上角 **♡** 也能直接扫码

| 微信支付 | Buy Me a Coffee |
| :---: | :---: |
| <img src="docs/sponsor-wechat.png" width="200" alt="微信支付赞赏码" /> | <img src="docs/sponsor-bmc.png" width="200" alt="Buy Me a Coffee" /> |

## 免责声明

本项目为空壳聚合播放器，不内置、不存储、不分发任何影视资源。请仅导入你有权访问的合法资源接口，并遵守所在地区的相关法律法规。
