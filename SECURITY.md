# 安全说明

[简体中文](SECURITY.md) | [English](SECURITY.en.md)

## 支持的版本

| 版本 | 是否接收安全修复 |
|---|---|
| 0.1.x | 是 |

## 报告漏洞

请不要在公开 issue、讨论区或聊天里披露可被利用的漏洞细节。

请使用 GitHub 的私下漏洞报告：[github.com/imdake/Travisher/security/advisories/new](https://github.com/imdake/Travisher/security/advisories/new)。如果该入口尚未开启，请私下联系仓库维护者。报告时尽量提供：

- 受影响的版本和操作系统
- 复现步骤
- 可能的影响
- 你已经尝试过的缓解办法

我们会尽快确认问题，并在修复可用前尽量减少公开细节。

## 范围

Travisher 会在本机调用 FFmpeg 处理用户选择的文件，并在用户主动操作时访问推流地址或网络媒体地址。下面这些情况通常属于安全问题：

- 导入的命令或文件路径导致执行非预期程序
- 日志、界面或本地数据库泄露推流密钥
- 读取任务日志时越出应用日志目录
- 打包产物被替换或夹带非预期的 FFmpeg 二进制

FFmpeg 自身的漏洞请同时关注上游项目。发行时内置的 FFmpeg 应固定版本，并核对来源。

## 使用建议

- 只处理你信任的媒体文件和命令
- 从可信来源获取发行包和 FFmpeg
- 未签名的 macOS / Windows 包首次打开时，先确认文件来源
