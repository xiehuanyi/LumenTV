<p align="center">
  <img src="docs/icon.png" width="88" alt="LumenTV">
</p>

<h1 align="center">LumenTV</h1>

<p align="center">
  <b>原生。极轻量。Apple TV 味道。</b><br>
  Native Apple TV–style media player, powered by Go and the system WebView.
</p>

<p align="center">
  不内嵌 Chromium，不背 Electron 的体积。<br>
  打开就是一台小电视：毛玻璃导航、巨幕轮播、今日 Top 10。
</p>

<p align="center">
  <a href="https://github.com/xiehuanyi/LumenTV/releases"><img src="https://img.shields.io/github/v/release/xiehuanyi/LumenTV?style=flat-square&color=111" alt="Release"></a>
  <a href="https://github.com/xiehuanyi/LumenTV/releases"><img src="https://img.shields.io/badge/size-~3%20MB-111?style=flat-square" alt="~3 MB"></a>
  <img src="https://img.shields.io/badge/macOS-Windows-Linux-111?style=flat-square" alt="macOS Windows Linux">
  <img src="https://img.shields.io/badge/Go-webview__go-111?style=flat-square" alt="Go webview">
</p>

<p align="center">
  <a href="https://github.com/xiehuanyi/LumenTV/releases">下载</a> ·
  <a href="#欢迎使用fork一起改">Fork</a> ·
  <a href="#本地构建">构建</a>
</p>

<p align="center">
  <img src="docs/preview-home.png" alt="LumenTV 首页：氛围光巨幕与今日 Top 10" width="920">
</p>

---

## 它好在哪

### 1. 原生，而且真的轻

市面上不少影视聚合客户端，本质是把一个网站塞进 Chromium。安装包动辄一百多 MB，内存再乘一个浏览器内核。

LumenTV 不走这条路。它是 **Go + 系统自带 WebView**：

- macOS 用 `WKWebView`
- Windows 用 Edge `WebView2`
- Linux 用 `WebKitGTK`

没有内置浏览器，没有 Node runtime，没有额外的 UI 框架。macOS 安装包大约 **3 MB**，打开就能看。HLS 走系统能力解码，该硬解的硬解。

> 你要的是播放器，不是再装一个 Chrome。

### 2. Apple TV 风格，而不是又一个后台页面

首页不是表格，不是卡片墙堆砌，是按 tvOS 的逻辑来的：

- 顶部悬浮 **毛玻璃胶囊导航**
- 全幅 **氛围光巨幕轮播**（海报浸染整屏）
- **今日 Top 10** 大数字排行
- 横向海报轨，悬停放大
- 详情一键换源，播放器自动隐藏控制栏

关灯之后，它应该看起来像一台电视。

<p align="center">
  <img src="docs/preview-shelves.png" alt="LumenTV 海报墙与 Top 10" width="920">
</p>

### 3. 高清元数据 + 多源并发聚合

首页默认免 Key 接入 **豆瓣高清热门榜**；可选填免费 TMDB API Key，解锁 16:9 4K 宽屏剧照。

点进一部片子，LumenTV 会自动并发搜索你导入的全部 MacCMS V10 源，详情里直接换线路、选集。源是你的，匹配是自动的。

<p align="center">
  <img src="docs/preview-detail.png" alt="LumenTV 详情：多源聚合与一键换源" width="920">
</p>

### 4. 导入友好，数据只留在你机器上

- 远程订阅链接、本地路径、拖拽 `.json`、直接粘贴 JSON
- 原生兼容 **LibreTV** 导出文件和 **MoonTV** `config.json`
- 源、片单、继续观看进度全部写在本地配置目录，没有账号，没有云，没有额外数据库

---

## 欢迎使用、Fork、一起改

LumenTV 是开源的，拿去用就好。

- **用**：下载对应平台包，导入你有权访问的源，当日常播放器
- **Fork**：主题、交互、平台适配、源管理，你觉得别扭的地方都可以拆了重做
- **改**：修 bug、补翻译、加功能，直接开 Pull Request。小改动也欢迎

不一定要一次做完美。你改了一点点让它更好用，就值得合进来。

有想法、吐槽、截图反馈，去 [Issues](https://github.com/xiehuanyi/LumenTV/issues) 说一声。觉得还行的话，点一颗 Star，让更多人看见这个 3 MB 的小电视。

---

## 下载与使用

前往 [Releases](https://github.com/xiehuanyi/LumenTV/releases) 下载对应平台安装包：

- **macOS**：`LumenTV-macOS-arm64.zip`，解压后把 `LumenTV.app` 拖进「应用程序」
- **Windows**：`LumenTV-Windows-amd64.exe` 直接运行（Win10 / 11 自带 Edge WebView2）
- **Linux**：`LumenTV-Linux-amd64`，赋予执行权限后运行（需已安装 WebKitGTK）

---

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

---

## 赞赏与支持

如果 LumenTV 对你有帮助，欢迎点一颗 **Star**，也可以请作者喝杯咖啡：

- **GitHub Sponsors**：仓库右上角 **Sponsor**
- **Buy Me a Coffee**：[buymeacoffee.com/bigersmaller](https://buymeacoffee.com/bigersmaller)
- App 内点右上角 **♡** 也能直接扫码

| 微信支付 | Buy Me a Coffee |
| :---: | :---: |
| <img src="docs/sponsor-wechat.png" width="200" alt="微信支付赞赏码" /> | <img src="docs/sponsor-bmc.png" width="200" alt="Buy Me a Coffee" /> |

---

## 免责声明

本项目是空壳聚合播放器，不内置、不存储、不分发任何影视资源。请只导入你有权访问的合法资源接口，并遵守所在地区的法律法规。
