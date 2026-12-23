# Travisher

[简体中文](README.md) | [English](README.en.md)

Travisher is a local audio and video tool. It uses a graphical interface to call a separate FFmpeg process for transcoding, compression, trimming, merging, audio, subtitles, images, picture adjustments, media info, full parameters, filters, command import, recording, streaming, a job queue, and presets.

It supports macOS (Apple silicon and Intel), Windows, and Linux. You can pick a task first and then add files, or drop files on Home and choose a task later. This app is not affiliated with the FFmpeg project.

![Travisher Home](docs/images/home.png)

Current version: `0.1.0`. The application code is licensed under [MIT](LICENSE).

Project page: [github.com/imdake/Travisher](https://github.com/imdake/Travisher)

## Why Travisher

- **Files stay on this computer.** Media is not uploaded, and the app does not collect usage data.
- **FFmpeg stays reachable.** Common tasks have forms. Advanced work can use full parameters, a filter chain, or an imported ffmpeg command.
- **Check before you run.** You can preview the result, or expand the command at the bottom to inspect the arguments.
- **Built for repeated jobs.** Queued tasks can be paused, resumed, canceled, or retried. You can also open the output file or the log.
- **Desktop-style interface.** Eight common languages are available, with light, dark, or system theme. Menus follow the current language.

## Features

| Area | What you can do |
|---|---|
| Quick tasks | Transcode, compress, trim, merge, audio, subtitles, images, picture |
| Advanced tools | Media info, full parameters, filter chain, import an ffmpeg command |
| Capture and output | Record the screen and microphone, or stream to a network address |
| Workflow | Job queue, presets, preview, logs, hardware encoder detection |
| Interface | English, 简体中文, 繁體中文, 日本語, 한국어, Español, Français, Deutsch; follows the system by default |
| Local data | SQLite stores jobs, presets, and settings |

![Transcode task](docs/images/transcode.png)

### Quick tasks

- **Transcode**: change the container, video codec, or audio codec.
- **Compress**: reduce size by quality, bitrate, or target size.
- **Trim**: export a selected range. Lossless trim is the default when possible.
- **Merge**: join multiple videos into one file. At least two files are required.
- **Audio**: extract a track, change the audio format, or normalize loudness.
- **Subtitles**: mux subtitles into the file, or burn them into the picture.
- **Images**: convert image formats, make a video, or export a GIF.
- **Picture**: rotate, crop, or scale.

### More tools

- **Media info**: inspect format, streams, and codecs.
- **Full parameters**: map streams, choose encoders, and edit finer options.
- **Filters**: build a filter chain in order.
- **Import command**: paste an ffmpeg command. The app parses arguments and does not pass them to a shell. If a command may access the network or has other risks, it asks for confirmation first.
- **Record and stream**: record the screen and microphone, or stream to a network address. These jobs do not enter the regular queue.

See the [usage guide](docs/USAGE.en.md) for step-by-step instructions.

## Requirements

To run the app:

- macOS 12 or later, Apple silicon or Intel
- Windows 10/11 with WebView2
- Linux: GTK4 and WebKitGTK 6.0 by default, for example Ubuntu 24.04 or later
- `ffmpeg` and `ffprobe` at runtime. macOS packages bundle them. On Windows and Linux, place them next to the app, install them on PATH, or choose a folder in Settings.

To develop from source, you also need:

- Go 1.26 or later
- Node.js 22 or later
- pnpm 9 or later
- [Wails v3.1.0](https://v3.wails.io/)

## Install and first launch

Release packages are on [Releases](https://github.com/imdake/Travisher/releases). Current packages are not Apple-notarized and are not Windows code-signed.

First launch on macOS:

1. Move `Travisher.app` to the Applications folder.
2. In Finder, Control-click the app, choose Open, then confirm.
3. If macOS still blocks it, open System Settings → Privacy & Security and choose Open Anyway.

On Windows, if SmartScreen appears, choose More info, then Run anyway.

After launch, open Settings and confirm that an FFmpeg version is shown. If it is missing, put `ffmpeg` and `ffprobe` in the same folder and choose that folder in Settings.

## Run from source

Clone the repository:

```bash
git clone https://github.com/imdake/Travisher.git
cd Travisher
```

Install Wails:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

Install frontend dependencies and generate bindings:

```bash
cd frontend
pnpm install
cd ..
wails3 generate bindings -ts -i -clean=true
```

Place `ffmpeg` and `ffprobe` in `third_party/ffmpeg/<os>-<arch>/`. On macOS you can run:

```bash
scripts/fetch-ffmpeg.sh darwin arm64
scripts/fetch-ffmpeg.sh darwin amd64
```

Start development mode:

```bash
wails3 dev
```

Run the core tests:

```bash
go test ./internal/...
```

Linux development packages, the directory layout, and debugging notes are in the [development guide](docs/DEVELOPMENT.en.md).

## Package

The repository script is the recommended path. On macOS it downloads FFmpeg for the chosen architecture, builds a `.app`, and applies an ad-hoc signature:

```bash
scripts/package.sh
scripts/package.sh amd64
scripts/package.sh universal
```

Disk images, Windows installers, and Linux artifacts are described in [Packaging and first launch](docs/PACKAGING.en.md).

## How it works

Travisher collects options in the interface, builds an argument list in Go, and starts a separate `ffmpeg` / `ffprobe` process. The interface does not assemble user input into a shell command.

FFmpeg is searched in this order:

1. The folder chosen in Settings
2. FFmpeg bundled with the application
3. The development folder `third_party/ffmpeg/<os>-<arch>/`
4. The system PATH

Jobs, presets, and settings are stored in `Travisher/travisher.db` under the system config directory.

## Documentation

| Document | 简体中文 | English |
|---|---|---|
| Project overview | [README.md](README.md) | [README.en.md](README.en.md) |
| Usage | [docs/USAGE.md](docs/USAGE.md) | [docs/USAGE.en.md](docs/USAGE.en.md) |
| Development | [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) | [docs/DEVELOPMENT.en.md](docs/DEVELOPMENT.en.md) |
| Packaging and first launch | [docs/PACKAGING.md](docs/PACKAGING.md) | [docs/PACKAGING.en.md](docs/PACKAGING.en.md) |
| Third-party components and FFmpeg licensing | [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) | [THIRD_PARTY_NOTICES.en.md](THIRD_PARTY_NOTICES.en.md) |
| Changelog | [CHANGELOG.md](CHANGELOG.md) | [CHANGELOG.en.md](CHANGELOG.en.md) |
| Contributing | [CONTRIBUTING.md](CONTRIBUTING.md) | [CONTRIBUTING.en.md](CONTRIBUTING.en.md) |
| Security | [SECURITY.md](SECURITY.md) | [SECURITY.en.md](SECURITY.en.md) |
| Code of conduct | [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | [CODE_OF_CONDUCT.en.md](CODE_OF_CONDUCT.en.md) |

The documentation index is [docs/README.en.md](docs/README.en.md). Files in `design/` are early proposals, HTML prototypes, and screenshots. The current app is the source of truth for the interface.

## Privacy

Travisher processes media files on this computer and does not collect usage data. Update checks do not go online automatically yet. The app contacts the network only when you open the project page, start a stream, or open a network address. Stream keys are hidden in the interface and logs.

## FAQ

**Do I need FFmpeg?**  
Yes. Travisher calls `ffmpeg` and `ffprobe` as separate processes. macOS packages bundle them. On other platforms, provide them yourself or choose a folder in Settings.

**Are files uploaded?**  
No. Processing happens on this computer. The app uses the network only when you start a stream or open a network address.

**Why does macOS say the developer cannot be verified?**  
Current packages are not notarized. Follow the first-launch steps above.

**Does Check for updates go online?**  
Not automatically yet. Release notes are on [Releases](https://github.com/imdake/Travisher/releases).

## Contributing

Issues and improvements are welcome at [github.com/imdake/Travisher](https://github.com/imdake/Travisher). Please read [CONTRIBUTING.en.md](CONTRIBUTING.en.md) and [CODE_OF_CONDUCT.en.md](CODE_OF_CONDUCT.en.md) first. When you change user-facing documentation, update both the Simplified Chinese and English versions.

## License

Travisher’s own code is licensed under MIT. See [LICENSE](LICENSE).

If a release bundles FFmpeg, FFmpeg is still distributed under its own license. Travisher calls a separate ffmpeg process from the command line and does not link FFmpeg libraries. See [THIRD_PARTY_NOTICES.en.md](THIRD_PARTY_NOTICES.en.md).
