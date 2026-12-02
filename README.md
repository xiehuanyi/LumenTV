# LumenTV

基于 **Go + 系统原生 WebView (`webview_go`)** 构建的极低占用、Apple TV 风格跨平台影视聚合播放器。

## 特性

- **极低占用**：不内置 Chromium / Electron，直接复用系统自带 WebView（macOS `WKWebView` / Windows `Edge WebView2` / Linux `WebKitGTK`），单二进制体积约 7 MB。
- **Apple TV 风格**：顶部悬浮毛玻璃胶囊导航、全宽 Hero 沉浸横幅、横向海报墙、继续观看进度条、沉浸式全屏播放器。
- **多源聚合搜索**：兼容苹果 CMS (MacCMS V10 JSON API) 协议，多源并发检索、支持单条添加或 JSON 批量导入。
- **纯本地存储**：源配置、我的片单、继续观看进度全部保存在本地配置目录，无需额外数据库。

## 构建与运行

### macOS（打包为 `.app`）
```bash
chmod +x scripts/build-macos-app.sh
./scripts/build-macos-app.sh
open dist/LumenTV.app
```

### Windows（Win10/11 默认自带 WebView2）
```bash
go build -ldflags="-s -w -H windowsgui" -o LumenTV.exe .
```

### Linux（需安装 WebKitGTK）
```bash
sudo apt install libwebkit2gtk-4.1-dev
go build -ldflags="-s -w" -o LumenTV .
```

### 纯 Web 模式（浏览器打开）
```bash
go run . -web -addr 127.0.0.1:8080
```
