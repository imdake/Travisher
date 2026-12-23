#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
arch="${1:-}"
if [[ "$(uname -s)" == "Darwin" && "$arch" == "universal" ]]; then
  scripts/fetch-ffmpeg.sh darwin arm64
  scripts/fetch-ffmpeg.sh darwin amd64
  wails3 task darwin:package:universal:dmg
  echo "已生成通用 macOS 应用和磁盘镜像：bin/travisher.app 、 bin/travisher.dmg"
  exit 0
fi
if [[ "$(uname -s)" == "Darwin" && "$arch" == "amd64" ]]; then
  scripts/fetch-ffmpeg.sh darwin amd64
  wails3 task darwin:build ARCH=amd64
  wails3 task darwin:package ARCH=amd64
  echo "已生成 Intel macOS 应用：bin/travisher.app"
  exit 0
fi
if [[ "$(uname -s)" == "Darwin" ]]; then
  scripts/fetch-ffmpeg.sh darwin arm64
fi
wails3 build
wails3 package
if [[ "$(uname -s)" == "Darwin" ]]; then
  scripts/bundle-ffmpeg.sh "bin/travisher.app/Contents/Resources/ffmpeg" arm64
  codesign --force --deep --sign - "bin/travisher.app"
fi
echo "已生成当前系统的安装包或应用目录，见 bin/"
