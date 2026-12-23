# Packaging

[简体中文](PACKAGING.md) | [English](PACKAGING.en.md)

Travisher is packaged with Wails v3. The app itself is MIT. If a package bundles FFmpeg, FFmpeg is still distributed under its own license. See [THIRD_PARTY_NOTICES.en.md](../THIRD_PARTY_NOTICES.en.md) in the repository root.

## Prepare FFmpeg

Place the matching `ffmpeg` and `ffprobe` in `third_party/ffmpeg/<os>-<arch>/`.

macOS:

```bash
scripts/fetch-ffmpeg.sh darwin arm64
scripts/fetch-ffmpeg.sh darwin amd64
```

Apple silicon and Intel both use Martin Riedl’s 9.1 release builds. The Intel release builds are currently available through January 2027. After that, another source or a local build will be needed.

Windows and Linux currently need the binaries placed by hand. You can use the GPL builds from FFmpeg-Builds and keep only `ffmpeg` and `ffprobe`.

## Package locally

Recommended:

```bash
scripts/package.sh
```

Use `scripts/package.sh amd64` for an Intel-only package, or `scripts/package.sh universal` to support both Mac architectures. Building an Intel package on Apple silicon requires the matching macOS SDK.

You can also run the steps separately:

```bash
wails3 build
wails3 package
```

On macOS, `wails3 package` creates a `.app`, copies FFmpeg into `Contents/Resources/ffmpeg`, and applies an ad-hoc signature. A universal package includes both Apple silicon and Intel FFmpeg. For a disk image:

```bash
wails3 task darwin:package:dmg
wails3 task darwin:package:universal:dmg
```

Windows produces an NSIS installer. Linux produces AppImage, deb, rpm, and similar artifacts in `bin/`.

Windows and Linux packaging does not download or bundle FFmpeg yet. Before a release, put `ffmpeg` and `ffprobe` in an `ffmpeg` folder next to the executable, or confirm that both programs are already on the target machine’s PATH. Users can also choose a folder in Settings.

## Signing

There is currently no Apple Developer account and no Windows code-signing certificate. Release packages stay unsigned. They can start on the machine that built them. After a download, the system may warn that the source is unknown.

First launch on macOS:

1. Move `Travisher.app` to the Applications folder.
2. In Finder, Control-click the app, choose Open, then confirm.
3. If macOS still blocks it, open System Settings → Privacy & Security and choose Open Anyway.

On Windows, if SmartScreen appears, choose More info, then Run anyway.

## Update checks

Settings can check for updates. The current version is `0.1.0`. Release notes are at [github.com/imdake/Travisher/releases](https://github.com/imdake/Travisher/releases). Update checks do not go online automatically yet.
