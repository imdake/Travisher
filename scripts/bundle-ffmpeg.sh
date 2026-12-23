#!/usr/bin/env bash
# 把当前架构或通用包需要的 ffmpeg 放进应用目录。
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
target="${1:-}"
arch="${2:-}"
if [[ -z "$target" ]]; then
  echo "用法: scripts/bundle-ffmpeg.sh <目标目录> [arm64|amd64|universal]"
  exit 1
fi
mkdir -p "$target"

copy_pair() {
  local plat="$1"
  local src="$root/third_party/ffmpeg/$plat"
  if [[ ! -x "$src/ffmpeg" || ! -x "$src/ffprobe" ]]; then
    echo "缺少 $src 下的 ffmpeg 和 ffprobe" >&2
    return 1
  fi
  mkdir -p "$target/$plat"
  cp "$src/ffmpeg" "$src/ffprobe" "$target/$plat/"
  chmod +x "$target/$plat/ffmpeg" "$target/$plat/ffprobe"
}

if [[ "$(uname -s)" == "Darwin" ]]; then
  have_arm=0
  have_intel=0
  [[ -x "$root/third_party/ffmpeg/darwin-arm64/ffmpeg" && -x "$root/third_party/ffmpeg/darwin-arm64/ffprobe" ]] && have_arm=1
  [[ -x "$root/third_party/ffmpeg/darwin-amd64/ffmpeg" && -x "$root/third_party/ffmpeg/darwin-amd64/ffprobe" ]] && have_intel=1

  if [[ "$arch" == "universal" || -z "$arch" ]]; then
    [[ "$have_arm" == 1 ]] && copy_pair darwin-arm64
    [[ "$have_intel" == 1 ]] && copy_pair darwin-amd64
  elif [[ "$arch" == "amd64" || "$arch" == "x86_64" ]]; then
    copy_pair darwin-amd64
  else
    copy_pair darwin-arm64
  fi

  # 两种架构都在时，通用包按运行架构选择；否则放入当前目标架构。
  host="$arch"
  if [[ -z "$host" || "$host" == "universal" ]]; then
    host="$(uname -m)"
  fi
  if [[ "$host" == "x86_64" || "$host" == "amd64" ]]; then
    cp "$root/third_party/ffmpeg/darwin-amd64/ffmpeg" "$root/third_party/ffmpeg/darwin-amd64/ffprobe" "$target/"
  else
    cp "$root/third_party/ffmpeg/darwin-arm64/ffmpeg" "$root/third_party/ffmpeg/darwin-arm64/ffprobe" "$target/"
  fi
  chmod +x "$target/ffmpeg" "$target/ffprobe"
  exit 0
fi

echo "请按目标系统把 ffmpeg 放到 $target"
exit 1
