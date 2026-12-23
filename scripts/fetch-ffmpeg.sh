#!/usr/bin/env bash
# 下载各平台开发用 ffmpeg。正式发行应固定版本和校验值。
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
os="${1:-}"
arch="${2:-}"
if [[ -z "$os" || -z "$arch" ]]; then
  echo "用法: scripts/fetch-ffmpeg.sh <darwin|windows|linux> <arm64|amd64>"
  exit 1
fi
dest="$root/third_party/ffmpeg/${os}-${arch}"
mkdir -p "$dest"

fetch_zip() {
  local url="$1"
  local name="$2"
  local tmp
  tmp="$(mktemp -d)"
  curl -fsSL "$url" -o "$tmp/$name.zip"
  unzip -qo "$tmp/$name.zip" -d "$tmp"
  local bin
  bin="$(find "$tmp" -type f -name "$name" | head -n 1)"
  if [[ -z "$bin" ]]; then
    echo "压缩包里没有 $name: $url" >&2
    rm -rf "$tmp"
    exit 1
  fi
  cp "$bin" "$dest/$name"
  chmod +x "$dest/$name"
  rm -rf "$tmp"
}

if [[ "$os" == "darwin" ]]; then
  if [[ "$arch" != "arm64" && "$arch" != "amd64" ]]; then
    echo "macOS 架构只支持 arm64 或 amd64"
    exit 1
  fi
  echo "下载 Martin Riedl 的 macOS $arch 9.1 正式版到 $dest"
  fetch_zip "https://ffmpeg.martin-riedl.de/redirect/latest/macos/${arch}/release/ffmpeg.zip" ffmpeg
  fetch_zip "https://ffmpeg.martin-riedl.de/redirect/latest/macos/${arch}/release/ffprobe.zip" ffprobe
  "$dest/ffmpeg" -hide_banner -version | head -n 1
  if [[ "$arch" == "amd64" ]]; then
    echo "Intel 正式版目前可用到 2027 年 1 月；之后需要另找来源或自行编译。"
  fi
  exit 0
fi

echo "请把 ffmpeg 和 ffprobe 放到 $dest"
echo "Windows 和 Linux 可用 FFmpeg-Builds 的 GPL 共享库版，并删去 ffplay 等不需要的文件。"
