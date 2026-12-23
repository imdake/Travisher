# 更新日志

[简体中文](CHANGELOG.md) | [English](CHANGELOG.en.md)

本文件记录 Travisher 的用户可见变化。版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [0.1.0] - 2026-12-23

首个可用版本。

### 新增

- 本地图形界面，支持转码、压缩、剪切、合并、音频、字幕、图像和画面
- 媒体信息、全部参数、滤镜链和 ffmpeg 命令导入
- 录制屏幕与麦克风，以及推流
- 任务队列、预设、预览、日志和硬件编码检测
- 界面语言默认跟随系统，支持 English、简体中文、繁體中文、日本語、한국어、Español、Français、Deutsch
- 主题支持浅色、深色和跟随系统
- 菜单栏提供打开文件、任务切换、设置和标准编辑命令，并跟随界面语言
- 关于对话框显示应用图标、版本、MIT 许可证、FFmpeg 说明、当前 FFmpeg 版本和项目主页，并跟随界面语言
- 应用图标改为蓝色胶片框、播放键和声波，侧栏品牌同步使用同一图标
- 帮助菜单的使用说明改为显示基本操作步骤；Windows 和 Linux 的帮助菜单同时提供关于
- macOS、Windows、Linux 开发与打包流程
- 通过独立进程调用 FFmpeg，应用代码使用 MIT 许可证
- README 和说明文档提供简体中文与 English 版本

### 说明

- 当前版本号为 `0.1.0`
- 发行包未做 Apple 公证和 Windows 代码签名
- 项目主页是 https://github.com/imdake/Travisher
- 检查更新尚未自动联网；发行说明见项目主页的 Releases
