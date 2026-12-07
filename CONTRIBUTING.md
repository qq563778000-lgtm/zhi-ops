# Contributing to ZhiOps (Zhi运维平台)

Contributions of all kinds are welcome, including bug fixes, documentation improvements, security enhancements, and feature pull requests.

## Create a Pull Request

1. Before starting significant changes, please open an issue to discuss the design and scope.
2. Keep pull requests focused and incremental so changes are easy to review and verify.
3. Ensure relevant builds, type checks, and unit tests pass before submitting (`npm run type-check`, `npm run build:pro`, `go build ./...`, `go test ./...`).
4. Follow [Conventional Commits](https://www.conventionalcommits.org/) for commit messages.

## Report Issues

Reports with clear reproduction steps and sanitized logs are always welcome. Before opening a new issue, please search existing issues to avoid duplicates.

When reporting an issue, please include:

- Version of ZhiOps (`zhiops-core` / `zhiops-agent`) and OS distribution
- Clear steps to reproduce the issue
- Relevant logs or screenshots (with credentials, tokens, IP addresses, and sensitive paths redacted)
