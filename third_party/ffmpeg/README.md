# 开发用 FFmpeg

[简体中文](README.md) | [English](README.en.md)

开发时把对应平台的 `ffmpeg` 和 `ffprobe` 放在下面这些子目录中：

```text
darwin-arm64/
darwin-amd64/
windows-amd64/
windows-arm64/
linux-amd64/
linux-arm64/
```

程序启动时会优先使用这里的版本。这两个文件必须放在同一目录。

macOS 可用：

```bash
scripts/fetch-ffmpeg.sh darwin arm64
scripts/fetch-ffmpeg.sh darwin amd64
```

Windows 和 Linux 请自行放入二进制。可用 FFmpeg-Builds 的 GPL 构建，并删去 `ffplay` 等不需要的文件。

这些二进制不进入版本库。许可证说明见仓库根目录的 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md)。
