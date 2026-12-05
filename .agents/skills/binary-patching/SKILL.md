---
name: binary-patching
description: Safety checklist for agy-patcher changes covering backup/rollback invariants, locked binaries, ASAR/JS patching, and cross-OS builds.
---

# Binary & ASAR Patching Checklist

1. **Backup & rollback**: Never overwrite Antigravity binaries, ASAR archives, or JS bundles in `pkg/patcher/` or `pkg/rupack/` without verifiable backups and working `restore`.
2. **Locked-file & updater guards**: Handle locked executables and active updater states gracefully rather than corrupting partial writes.
3. **Cross-OS compilation**: Keep `windows`, `linux`, and `darwin` (`amd64`/`arm64`) build tags and path discovery intact.
4. **Localization parity**: When changing UI strings or CLI output, update both `locales/en.json` and `locales/ru.json`.
5. **Verification**:
   ```bash
   go test ./...
   go vet ./...
   ```
