# Third-party notices

[简体中文](THIRD_PARTY_NOTICES.md) | [English](THIRD_PARTY_NOTICES.en.md)

Travisher’s own code is licensed under MIT. See [LICENSE](LICENSE).

## FFmpeg

Official releases will bundle FFmpeg. FFmpeg is a separate program. Travisher calls it from the command line and does not link its libraries. FFmpeg and the codec libraries it enables follow their own licenses, usually GPL, which are outside Travisher’s MIT license.

`third_party/ffmpeg` in the development tree is only for local debugging and is not committed. Download steps are in [third_party/ffmpeg/README.en.md](third_party/ffmpeg/README.en.md).

The macOS development script currently fetches the 9.1 release builds from [Martin Riedl’s FFmpeg builds](https://ffmpeg.martin-riedl.de/). Windows and Linux can use the GPL builds from [FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds). A release should pin the version and checksum, and provide the notices required by the FFmpeg license.

Recording the screen or microphone, and streaming, also call a separate ffmpeg process. Keys in stream addresses are hidden in the interface and logs.

## Other components

The app also uses these main dependencies, each under its own license:

- [Wails](https://github.com/wailsapp/wails) v3
- [React](https://github.com/facebook/react)
- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite)

Full Go dependencies are in `go.mod` / `go.sum`. Frontend dependencies are in `frontend/package.json`.
