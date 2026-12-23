# Contributing

[简体中文](CONTRIBUTING.md) | [English](CONTRIBUTING.en.md)

Thank you for considering an improvement to Travisher. Please read the [Code of Conduct](CODE_OF_CONDUCT.en.md) before opening issues or sending changes.

## Report a problem

Please include as much of the following as you can:

- Operating system and architecture, for example macOS 15 / Apple silicon
- Travisher version
- FFmpeg version and source shown on the Settings page
- Steps to reproduce
- Expected result and actual result
- Related job logs. Remove local paths and stream addresses first if they appear in the log.

Report security issues privately as described in [SECURITY.en.md](SECURITY.en.md). Do not open a public issue for them. Regular bugs and suggestions can go to [github.com/imdake/Travisher](https://github.com/imdake/Travisher).

## Development

Environment setup and common commands are in [docs/DEVELOPMENT.en.md](docs/DEVELOPMENT.en.md).

Suggested flow:

1. Create a branch from the current main branch.
2. Keep the change small and focused.
3. Run `go test ./internal/...`.
4. If you changed the UI, walk through the related pages in `wails3 dev`.
5. If you changed a Go service API, regenerate bindings: `wails3 generate bindings -ts -i -clean=true`.
6. Write a commit message that says what changed and why.

## Code conventions

- Keep the current layout: UI in `frontend/`; command generation, queue, storage, and FFmpeg calls in `internal/`.
- User-visible copy is in Chinese.
- Do not run user-supplied commands through a shell.
- Do not commit FFmpeg binaries, build output, local databases, or personal media files.
- When adding a third-party dependency, update the license notes.

## Documentation

If you change install, packaging, FFmpeg lookup, or user-visible behavior, update the matching README and `docs/` pages, and keep both the Simplified Chinese and English versions in sync.

## License

Application code submitted to this repository is released under the MIT license. FFmpeg and its codec libraries still follow their own licenses.
