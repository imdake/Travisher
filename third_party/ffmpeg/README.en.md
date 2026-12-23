# Development FFmpeg

[简体中文](README.md) | [English](README.en.md)

For development, place the matching `ffmpeg` and `ffprobe` in these folders:

```text
darwin-arm64/
darwin-amd64/
windows-amd64/
windows-arm64/
linux-amd64/
linux-arm64/
```

The app prefers these copies at startup. Both files must be in the same folder.

On macOS you can run:

```bash
scripts/fetch-ffmpeg.sh darwin arm64
scripts/fetch-ffmpeg.sh darwin amd64
```

On Windows and Linux, place the binaries yourself. You can use the GPL builds from FFmpeg-Builds and remove unused files such as `ffplay`.

These binaries are not committed. License notes are in [THIRD_PARTY_NOTICES.en.md](../../THIRD_PARTY_NOTICES.en.md) at the repository root.
