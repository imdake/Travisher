# Travisher

[简体中文](README.md) | [English](README.en.md)

Travisher 是一款在本机运行的音视频处理工具。它用图形界面调用独立的 FFmpeg 进程，覆盖转码、压缩、剪切、合并、音频、字幕、图像、画面、媒体信息、全部参数、滤镜、命令导入、录制与推流，以及任务队列和预设。

支持 macOS（Apple 芯片与 Intel）、Windows 和 Linux。可以先选任务再加文件，也可以先把文件拖进首页再选任务。本软件与 FFmpeg 官方无关。

![Travisher 首页](docs/images/home.png)

当前版本：`0.1.0`。应用代码使用 [MIT](LICENSE) 许可证。

项目主页：[github.com/imdake/Travisher](https://github.com/imdake/Travisher)

## 为什么用 Travisher

- **文件留在本机。** 处理过程不上传媒体文件，也不收集使用数据。
- **尽量露出 FFmpeg 的能力。** 常用任务有表单，进阶需求可以用全部参数、滤镜链，或直接导入 ffmpeg 命令。
- **先看再跑。** 可以预览结果，也可以展开底部命令，确认将要执行的参数。
- **适合连续处理。** 任务进入队列后，可以暂停、继续、取消、重试，并打开输出文件或日志。
- **界面接近桌面应用。** 支持 8 种常用语言和浅色、深色、跟随系统主题；菜单栏跟随当前语言。

## 功能

| 类别 | 能力 |
|---|---|
| 快捷任务 | 转码、压缩、剪切、合并、音频、字幕、图像、画面 |
| 进阶工具 | 媒体信息、全部参数、滤镜链、导入 ffmpeg 命令 |
| 采集与输出 | 录制屏幕和麦克风，或推流到网络地址 |
| 工作流 | 任务队列、预设、预览、日志、硬件编码检测 |
| 界面 | English、简体中文、繁體中文、日本語、한국어、Español、Français、Deutsch；默认跟随系统 |
| 本地数据 | SQLite 保存任务、预设和设置 |

![转码任务页](docs/images/transcode.png)

### 快捷任务

- **转码**：更换封装格式、视频编码或音频编码。
- **压缩**：按画质、码率或目标大小减小体积。
- **剪切**：选取片段导出，默认可尽量无损。
- **合并**：把多个视频接成一个，至少需要两个文件。
- **音频**：提取音轨、更换音频格式或统一响度。
- **字幕**：把字幕封进文件，或烧进画面。
- **图像**：改图片格式、转视频或导出 GIF。
- **画面**：旋转、裁剪或缩放。

### 更多工具

- **媒体信息**：查看格式、流和编码。
- **全部参数**：映射流、选择编码器，并编辑更细的参数。
- **滤镜**：按顺序组合滤镜链。
- **导入命令**：粘贴 ffmpeg 命令。程序只解析参数，不会交给 shell。若命令会访问网络或存在其他风险，会先提示确认。
- **录制与推流**：录制屏幕和麦克风，或推到网络地址。这两类任务不进入普通队列。

更细的操作步骤见 [使用说明](docs/USAGE.md)。

## 系统要求

运行应用：

- macOS 12 或更高版本，Apple 芯片或 Intel
- Windows 10/11，需要 WebView2
- Linux：默认使用 GTK4 与 WebKitGTK 6.0，例如 Ubuntu 24.04 及更新版本
- 运行时需要 `ffmpeg` 和 `ffprobe`。macOS 发行包会内置；Windows 和 Linux 可放到程序旁，或安装到系统 PATH，也可在设置里指定目录

从源码开发还需要：

- Go 1.26 或更高版本
- Node.js 22 或更高版本
- pnpm 9 或更高版本
- [Wails v3.1.0](https://v3.wails.io/)

## 安装与首次打开

发行包见 [Releases](https://github.com/imdake/Travisher/releases)。当前发行包不做 Apple 公证，也不做 Windows 代码签名。

macOS 首次打开：

1. 把 `Travisher.app` 放到应用程序文件夹。
2. 在 Finder 中按住 Control 点击应用，选择“打开”，再确认一次。
3. 若仍被拦截，打开“系统设置 → 隐私与安全性”，选择“仍要打开”。

Windows 首次打开时，若出现 SmartScreen 提示，选择“更多信息”，再选择“仍要运行”。

打开后先到设置页确认能看到 FFmpeg 版本。找不到时，把 `ffmpeg` 和 `ffprobe` 放到同一目录，再在设置中选择该目录。

## 从源码运行

克隆仓库：

```bash
git clone https://github.com/imdake/Travisher.git
cd Travisher
```

安装 Wails：

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

准备前端依赖和绑定：

```bash
cd frontend
pnpm install
cd ..
wails3 generate bindings -ts -i -clean=true
```

把 `ffmpeg` 和 `ffprobe` 放到 `third_party/ffmpeg/<系统>-<架构>/`。macOS 可以运行：

```bash
scripts/fetch-ffmpeg.sh darwin arm64
scripts/fetch-ffmpeg.sh darwin amd64
```

启动开发模式：

```bash
wails3 dev
```

只跑核心测试：

```bash
go test ./internal/...
```

Linux 开发依赖、目录说明和调试方式见 [开发指南](docs/DEVELOPMENT.md)。

## 打包

推荐使用仓库脚本。macOS 会下载对应架构的 FFmpeg，生成 `.app`，并做临时签名：

```bash
scripts/package.sh
scripts/package.sh amd64
scripts/package.sh universal
```

磁盘镜像、Windows 安装包和 Linux 产物说明见 [打包与首次打开](docs/PACKAGING.md)。

## 工作方式

Travisher 在界面里收集参数，由 Go 端生成参数数组，再启动独立的 `ffmpeg` / `ffprobe` 进程。界面不会通过 shell 拼接并执行用户输入的命令。

查找 FFmpeg 的顺序是：

1. 设置里指定的目录
2. 应用程序内置的 FFmpeg
3. 开发目录 `third_party/ffmpeg/<系统>-<架构>/`
4. 系统 PATH

任务、预设和设置保存在系统配置目录下的 `Travisher/travisher.db`。

## 文档

| 文档 | 简体中文 | English |
|---|---|---|
| 项目介绍 | [README.md](README.md) | [README.en.md](README.en.md) |
| 使用说明 | [docs/USAGE.md](docs/USAGE.md) | [docs/USAGE.en.md](docs/USAGE.en.md) |
| 开发指南 | [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) | [docs/DEVELOPMENT.en.md](docs/DEVELOPMENT.en.md) |
| 打包与首次打开 | [docs/PACKAGING.md](docs/PACKAGING.md) | [docs/PACKAGING.en.md](docs/PACKAGING.en.md) |
| 第三方组件与 FFmpeg 许可 | [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) | [THIRD_PARTY_NOTICES.en.md](THIRD_PARTY_NOTICES.en.md) |
| 更新日志 | [CHANGELOG.md](CHANGELOG.md) | [CHANGELOG.en.md](CHANGELOG.en.md) |
| 参与贡献 | [CONTRIBUTING.md](CONTRIBUTING.md) | [CONTRIBUTING.en.md](CONTRIBUTING.en.md) |
| 安全报告 | [SECURITY.md](SECURITY.md) | [SECURITY.en.md](SECURITY.en.md) |
| 行为准则 | [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | [CODE_OF_CONDUCT.en.md](CODE_OF_CONDUCT.en.md) |

文档目录见 [docs/README.md](docs/README.md)。`design/` 里的方案、HTML 原型和截图用于早期讨论，界面以当前应用为准。

## 隐私

Travisher 在本机处理媒体文件，不收集使用数据。检查更新尚未自动联网。只有在你打开项目主页、主动推流或打开网络地址时，才会访问外部网络。推流密钥会从界面和日志中隐藏。

## 常见问题

**必须安装 FFmpeg 吗？**  
需要。Travisher 通过独立进程调用 `ffmpeg` 和 `ffprobe`。macOS 发行包会内置；其他平台请自行准备，或在设置里指定目录。

**文件会上传吗？**  
不会。处理发生在本机。只有你主动推流或打开网络地址时，才会访问外部网络。

**为什么 macOS 提示无法验证开发者？**  
当前发行包没有 Apple 公证。按上面的首次打开步骤即可启动。

**检查更新会联网吗？**  
目前不会自动联网。发行说明见 [Releases](https://github.com/imdake/Travisher/releases)。

## 参与贡献

欢迎在 [github.com/imdake/Travisher](https://github.com/imdake/Travisher) 提交问题和改进。开始之前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 和 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。改动用户可见文档时，请同时更新简体中文和 English 版本。

## 许可证

Travisher 自身代码使用 MIT 许可证，见 [LICENSE](LICENSE)。

若发行版内置 FFmpeg，FFmpeg 仍按其自身许可证分发。Travisher 通过命令行调用独立的 ffmpeg 进程，不链接 FFmpeg 库。详见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
