# Usage

[简体中文](USAGE.md) | [English](USAGE.en.md)

Travisher processes video, audio, and images on this computer. It calls separate `ffmpeg` / `ffprobe` processes and does not upload files to a server.

## Before you start

Open Settings and confirm that an FFmpeg version is shown. Search order:

1. The folder you chose in Settings
2. FFmpeg bundled with the application
3. The development folder `third_party/ffmpeg/<os>-<arch>/`
4. The system PATH

If FFmpeg is missing, put `ffmpeg` and `ffprobe` in the same folder, then choose that folder in Settings.

## Basic flow

1. Open Home and drop files, or open a task page first and add files later. You can also use File → Open Files.
2. Adjust the options on the right. Preview first if needed, or expand the command at the bottom to check the arguments.
3. Choose Add to queue or Start now.
4. On the Queue page, watch progress, pause, resume, cancel, retry, and open the output file or log.

Multiple files can share the same options. Merge needs at least two videos. Subtitle tasks need a video and a subtitle file.

## Quick tasks

| Task | Use it to |
|---|---|
| Transcode | Change the container, video codec, or audio codec |
| Compress | Reduce size by quality, bitrate, or target size |
| Trim | Export a selected range; lossless trim is the default when possible |
| Merge | Join multiple videos into one file |
| Audio | Extract a track, change the audio format, or normalize loudness |
| Subtitles | Mux subtitles into the file, or burn them into the picture |
| Images | Convert image formats, make a video, or export a GIF |
| Picture | Rotate, crop, or scale |

## More tools

- **Media info**: inspect format, streams, and codecs.
- **Full parameters**: map streams, choose encoders, and edit finer options.
- **Filters**: build a filter chain in order.
- **Import command**: paste an ffmpeg command. The app parses arguments and does not pass them to a shell. If a command may access the network or has other risks, it asks for confirmation first.
- **Record and stream**: record the screen and microphone, or stream to a network address. Recording and streaming do not enter the regular queue.

## Queue

- Output is written to a temporary file first, then renamed to the final name after success.
- If a finished output file is moved or deleted, the list shows that the file is missing.
- After an unexpected exit, jobs that were running are marked interrupted. You decide whether to retry.
- If jobs are still running when you close the window, the app asks whether to keep processing or stop.

## Settings

- Choose the interface language. The default follows the system. Supported languages: English, 简体中文, 繁體中文, 日本語, 한국어, Español, Français, Deutsch. If the system language is not in the list, English is used.
- Choose a theme: light, dark, or follow the system.
- Choose a custom FFmpeg folder.
- Set how many jobs can run at the same time.
- See whether hardware encoders are available.
- See the app version. Release notes are at [github.com/imdake/Travisher/releases](https://github.com/imdake/Travisher/releases). Update checks do not go online automatically yet.
- About Travisher in the menu bar (Help → About Travisher on Windows and Linux) shows the version, license, current FFmpeg, and project page.
- Help → Usage shows the basic steps.

## Data location

Jobs, presets, and settings are stored in the system config directory:

- macOS: `~/Library/Application Support/Travisher/`
- Windows: `%AppData%\Travisher\`
- Linux: `~/.config/Travisher/`

The database file is `travisher.db`. History is kept for 90 days by default. You can also clear it on the Queue page.
