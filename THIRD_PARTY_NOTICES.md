# 第三方说明

[简体中文](THIRD_PARTY_NOTICES.md) | [English](THIRD_PARTY_NOTICES.en.md)

Travisher 自身的代码使用 MIT 许可证，见 [LICENSE](LICENSE)。

## FFmpeg

正式发布时会内置 FFmpeg。FFmpeg 是独立程序，Travisher 通过命令行调用它，不链接它的库。FFmpeg 及其启用的编码库遵循各自的许可证，通常是 GPL，不在 Travisher 的 MIT 范围内。

当前开发目录里的 `third_party/ffmpeg` 仅供本机调试，不会提交到版本库。下载方式见 [third_party/ffmpeg/README.md](third_party/ffmpeg/README.md)。

macOS 开发脚本目前从 [Martin Riedl 的 FFmpeg 构建](https://ffmpeg.martin-riedl.de/) 获取 9.1 正式版。Windows 和 Linux 可使用 [FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) 的 GPL 构建。发行时应固定版本和校验值，并按 FFmpeg 许可证提供对应说明。

录制屏幕、麦克风和推流时，Travisher 同样只调用独立的 ffmpeg 进程。推流地址中的密钥会从界面和日志里隐藏。

## 其他组件

应用还使用了这些主要依赖，它们各自遵循原许可证：

- [Wails](https://github.com/wailsapp/wails) v3
- [React](https://github.com/facebook/react)
- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite)

完整的 Go 依赖见 `go.mod` / `go.sum`，前端依赖见 `frontend/package.json`。
