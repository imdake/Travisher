# 参与贡献

[简体中文](CONTRIBUTING.md) | [English](CONTRIBUTING.en.md)

感谢你考虑改进 Travisher。提交问题和改动前，请先阅读 [行为准则](CODE_OF_CONDUCT.md)。

## 报告问题

请尽量提供：

- 操作系统和架构，例如 macOS 15 / Apple 芯片
- Travisher 版本
- 设置页显示的 FFmpeg 版本和来源
- 复现步骤
- 预期结果和实际结果
- 相关任务日志。日志里如果有本地路径或推流地址，请先去掉敏感信息

安全问题请按 [SECURITY.md](SECURITY.md) 私下报告，不要直接开公开 issue。普通问题和建议可以提交到 [github.com/imdake/Travisher](https://github.com/imdake/Travisher)。

## 开发

环境准备和常用命令见 [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)。

建议流程：

1. 从当前主分支新建分支。
2. 做尽量小、目标清楚的改动。
3. 运行 `go test ./internal/...`。
4. 若改了界面，在 `wails3 dev` 里实际走一遍相关页面。
5. 若改了 Go 服务接口，重新生成绑定：`wails3 generate bindings -ts -i -clean=true`。
6. 提交说明写清楚改了什么、为什么改。

## 代码约定

- 保持现有目录划分：界面在 `frontend/`，命令生成、队列、存储和 FFmpeg 调用在 `internal/`。
- 用户可见文案使用中文。
- 不要通过 shell 执行用户输入的命令。
- 不要提交 FFmpeg 二进制、构建产物、本地数据库或个人媒体文件。
- 新增第三方依赖时，同步更新许可证说明。

## 文档

改了安装、打包、FFmpeg 查找方式或用户可见行为时，请一起更新 README 和 `docs/` 中的对应说明，并同时维护简体中文和 English 版本。

## 许可证

提交到本仓库的应用代码将按 MIT 许可证发布。FFmpeg 及其编码库仍遵循它们各自的许可证。
