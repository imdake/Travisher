# 开发指南

[简体中文](DEVELOPMENT.md) | [English](DEVELOPMENT.en.md)

## 环境

| 工具 | 版本 |
|---|---|
| Go | 1.26 或更高 |
| Node.js | 22 或更高，CI 使用 22 |
| pnpm | 9 或更高 |
| Wails | v3.1.0 |

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 doctor
```

### 各平台额外依赖

- macOS：Xcode Command Line Tools
- Windows：WebView2
- Linux（Ubuntu 24.04 / Debian 13 及更新，默认 GTK4 栈）：

```bash
sudo apt-get update
sudo apt-get install -y build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev
```

Wails v3.1 默认使用 GTK4 与 WebKitGTK 6.0。

## 第一次运行

```bash
git clone https://github.com/imdake/Travisher.git
cd Travisher
cd frontend
pnpm install
cd ..
wails3 generate bindings -ts -i -clean=true
```

`frontend/bindings` 由 Wails 生成，不进入版本库。改过 Go 服务接口后需要重新生成。

准备 FFmpeg：

```bash
# macOS Apple 芯片
scripts/fetch-ffmpeg.sh darwin arm64

# macOS Intel
scripts/fetch-ffmpeg.sh darwin amd64
```

Windows 和 Linux 请把对应平台的 `ffmpeg` 与 `ffprobe` 放到：

```text
third_party/ffmpeg/windows-amd64/
third_party/ffmpeg/linux-amd64/
```

也可以使用系统 PATH 中的版本。说明见 [third_party/ffmpeg/README.md](../third_party/ffmpeg/README.md)。

启动：

```bash
wails3 dev
```

## 常用命令

```bash
# 核心测试
go test ./internal/...

# 前端类型检查和生产构建
cd frontend && pnpm build

# 生产构建
wails3 build

# 打包当前系统
wails3 package
```

macOS 推荐直接运行 `scripts/package.sh`，它会准备 FFmpeg 并生成应用包。细节见 [PACKAGING.md](PACKAGING.md)。

## 目录

| 路径 | 作用 |
|---|---|
| `main.go`、`service.go` | 应用入口和界面可调用的服务 |
| `internal/job` | 任务模型和命令生成 |
| `internal/ffrun` | 查找、扫描和执行 FFmpeg |
| `internal/queue` | 任务队列 |
| `internal/store` | SQLite 存储 |
| `internal/record` | 录制与推流 |
| `frontend/` | React + TypeScript 界面 |
| `scripts/` | 下载 FFmpeg、打包 |
| `build/` | Wails 打包资源 |
| `third_party/ffmpeg/` | 本机开发用的 FFmpeg，二进制不入库 |
| `design/` | 早期方案和 HTML 原型 |

Go 模块路径是 `github.com/imdake/travisher`。Go 要求模块路径全部小写，对外仓库地址是 [github.com/imdake/Travisher](https://github.com/imdake/Travisher)。

## 约定

- 命令在 Go 端生成参数数组，界面不通过 shell 拼接执行。
- 用户可见的错误信息使用中文。
- 新增或修改核心逻辑时，补充 `internal/` 下的测试。
- 提交前至少运行 `go test ./internal/...`。
- 不要把个人媒体文件、FFmpeg 二进制或本地数据库提交进仓库。
- 改动用户可见文档时，同时更新简体中文和 English 版本。

## 持续集成

`.github/workflows/ci.yml` 会在 Ubuntu、Windows 和 macOS 上安装依赖、生成绑定、运行测试并构建打包。目前只有 macOS 任务会下载 FFmpeg。
