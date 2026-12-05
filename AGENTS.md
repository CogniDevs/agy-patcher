# AGENTS.md — agy-patcher

## Overview
Cross-platform Go (`go 1.25`) utility (`agpatcher`) for patching Antigravity (Desktop, CLI `agy`, and editor extensions), cleaning residual configs, and installing the Russian language pack (`rupack`) on Windows, Linux, and macOS.

## Repository Layout
- `cmd/agpatcher/` — CLI entrypoint and command routing (`tui`, `patch`, `restore`, `clean`).
- `pkg/patcher/`, `pkg/asar/`, `pkg/cleaner/` — binary/JS patching with backup/rollback, ASAR handling, and residual cleanup.
- `pkg/discovery/`, `pkg/rupack/`, `pkg/tui/`, `pkg/i18n/` — installation discovery, `rupack` localization, TUI dashboard, and translations (`locales/`).
- `pkg/daemon/`, `pkg/proxy/`, `pkg/tray/`, `pkg/autostart/` — legacy daemon/proxy/tray/autostart support.
- `dns/` — DNS provider configs (`providers.json`).
- `internal/hostenv/` — OS host environment helpers.

## Commands
- Run tests: `go test ./...`
- Build binary: `go build ./cmd/agpatcher`
- Vet code: `go vet ./...`

## Engineering Rules
- **Backup before mutate**: Always preserve backups and clean rollback paths in `pkg/patcher/` and `pkg/rupack/`.
- **Cross-OS safety**: Keep `windows`, `linux`, and `darwin` build paths intact (check locked files / updater busy states before patching).
- **Commit discipline**: English Conventional Commits (`feat(scope): ...`, `fix(scope): ...`, `docs(scope): ...`). Zero emojis in commits, code, and docs.

## Tooling & MCP
- **CLI-first**: Verify changes with `go test ./...` and `go vet ./...`.
- **Proactive MCP offer**: For OS-specific Go syscalls, Bubbletea TUI, or ASAR format details, use `Context7` if connected or proactively offer connecting it instead of guessing.
