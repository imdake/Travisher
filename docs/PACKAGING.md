# 打包

[简体中文](PACKAGING.md) | [English](PACKAGING.en.md)

Travisher 用 Wails v3 打包。应用本身是 MIT；若安装包内置 FFmpeg，FFmpeg 仍按它自己的许可证单独分发，见仓库根目录的 [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)。

## 准备 FFmpeg

把对应平台的 `ffmpeg` 和 `ffprobe` 放到 `third_party/ffmpeg/<系统>-<架构>/`。

macOS：

```bash
scripts/fetch-ffmpeg.sh darwin arm64
scripts/fetch-ffmpeg.sh darwin amd64
```

Apple 芯片和 Intel 都使用 Martin Riedl 的 9.1 正式版。Intel 正式版目前提供到 2027 年 1 月；之后需要另找来源或自行编译。

Windows 和 Linux 目前需要自行放入二进制。可用 FFmpeg-Builds 的 GPL 构建，并只保留 `ffmpeg` 和 `ffprobe`。

## 本机打包

推荐：

```bash
scripts/package.sh
```

只打 Intel 包时用 `scripts/package.sh amd64`；同时支持两种 Mac 时用 `scripts/package.sh universal`。在 Apple 芯片机器上打 Intel 包，需要本机已安装对应的 macOS SDK。

也可以分步执行：

```bash
wails3 build
wails3 package
```

macOS 的 `wails3 package` 会生成 `.app`，把 FFmpeg 放进 `Contents/Resources/ffmpeg`，并做临时签名。通用包会同时放入 Apple 芯片和 Intel 的 FFmpeg。需要磁盘镜像时：

```bash
wails3 task darwin:package:dmg
wails3 task darwin:package:universal:dmg
```

Windows 会生成 NSIS 安装包，Linux 会生成 AppImage、deb、rpm 等产物，输出在 `bin/`。

Windows 和 Linux 的打包步骤目前不会自动下载或内置 FFmpeg。发行前请把 `ffmpeg` 和 `ffprobe` 放到可执行文件旁边的 `ffmpeg` 目录，或确认目标机器的 PATH 中已有这两个程序。用户也可以在设置里指定目录。

## 签名

当前没有 Apple 开发者账号，也没有 Windows 代码签名证书。发行包保持未签名。本机可以直接启动；从网络下载后，系统可能提示来源未知。

macOS 首次打开：

1. 把 `Travisher.app` 放到应用程序文件夹。
2. 在 Finder 中按住 Control 点击应用，选择“打开”，再确认一次。
3. 若仍被拦截，打开“系统设置 → 隐私与安全性”，选择“仍要打开”。

Windows 首次打开时，若出现 SmartScreen 提示，选择“更多信息”，再选择“仍要运行”。

## 更新检查

设置页可以检查更新。当前版本是 `0.1.0`。发行说明见 [github.com/imdake/Travisher/releases](https://github.com/imdake/Travisher/releases)。检查更新尚未自动联网。
