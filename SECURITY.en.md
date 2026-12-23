# Security

[简体中文](SECURITY.md) | [English](SECURITY.en.md)

## Supported versions

| Version | Security fixes |
|---|---|
| 0.1.x | Yes |

## Report a vulnerability

Please do not disclose exploitable details in a public issue, discussion, or chat.

Use GitHub’s private vulnerability report: [github.com/imdake/Travisher/security/advisories/new](https://github.com/imdake/Travisher/security/advisories/new). If that entry point is not enabled yet, contact the repository maintainer privately. Please include:

- Affected version and operating system
- Steps to reproduce
- Possible impact
- Mitigations you already tried

We will confirm the issue as soon as we can, and keep public details limited until a fix is available.

## Scope

Travisher calls FFmpeg on this computer to process files the user chooses, and contacts stream addresses or network media addresses only when the user starts that action. The following are usually security issues:

- An imported command or file path causes an unexpected program to run
- A stream key leaks through the UI, logs, or local database
- Reading a job log escapes the application log directory
- A packaged artifact is replaced or ships an unexpected FFmpeg binary

Please also watch the upstream FFmpeg project for FFmpeg’s own vulnerabilities. Bundled FFmpeg in a release should be pinned to a version and checked against its source.

## Usage advice

- Process only media files and commands you trust
- Get release packages and FFmpeg from a trusted source
- Confirm the file source before first launch of an unsigned macOS or Windows package
