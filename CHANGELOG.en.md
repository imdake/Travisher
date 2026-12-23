# Changelog

[简体中文](CHANGELOG.md) | [English](CHANGELOG.en.md)

This file records user-visible changes in Travisher. Version numbers follow [Semantic Versioning](https://semver.org/).

## [0.1.0] - 2026-12-23

First usable release.

### Added

- Local graphical interface for transcoding, compression, trimming, merging, audio, subtitles, images, and picture adjustments
- Media info, full parameters, filter chains, and ffmpeg command import
- Screen and microphone recording, plus streaming
- Job queue, presets, preview, logs, and hardware encoder detection
- Interface language follows the system by default, with English, 简体中文, 繁體中文, 日本語, 한국어, Español, Français, and Deutsch
- Light, dark, and system themes
- Menu bar commands for opening files, switching tasks, settings, and standard editing, following the interface language
- About dialog with the app icon, version, MIT license, FFmpeg note, current FFmpeg version, and project page, following the interface language
- App icon with a blue film frame, play button, and waveform; the sidebar brand uses the same icon
- Help → Usage now shows the basic steps; Windows and Linux Help menus also include About
- Development and packaging flow for macOS, Windows, and Linux
- FFmpeg runs as a separate process; the application code uses the MIT license
- README and documentation are available in Simplified Chinese and English

### Notes

- Current version is `0.1.0`
- Release packages are not Apple-notarized and are not Windows code-signed
- Project page: https://github.com/imdake/Travisher
- Update checks do not go online automatically yet; release notes are on the project Releases page
