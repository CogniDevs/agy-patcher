**English** | [Русский](README.ru.md)

<div align="center">
  <h1 style="border-bottom: none">agy-patcher</h1>
  <p>Utility for patching Antigravity (Desktop, CLI <code>agy</code>, and VS Code-based editor extensions), cleaning up residual configs, and installing the Russian language pack on Windows, Linux, and macOS.</p>
  <p>
    <a href="https://github.com/CogniDevs/agy-patcher/releases"><img src="https://img.shields.io/badge/Download-Releases-0078D4?style=for-the-badge&logo=github" alt="Releases" /></a>
    <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
    <a href="./LICENSE"><img src="https://img.shields.io/github/license/CogniDevs/agy-patcher?style=for-the-badge" alt="MIT License" /></a>
  </p>
  <p>
    <a href="#features">Features</a> •
    <a href="#quick-start">Quick Start</a> •
    <a href="#cli-commands">CLI</a> •
    <a href="#tui-keybindings">Keybindings</a>
  </p>
</div>

> [!NOTE]
> For network and proxy routing, use [AIRoute](https://github.com/CogniDevs/AIRoute).

## Features

- **Automatic Installation Discovery**: Scans Antigravity Desktop, CLI (`agy`), and editor extensions across the OS; custom paths can be added via the TUI or `--path`.
- **Binary & JS Patching / Rollback**: Patches Antigravity binaries and JS bundles with automatic backups and one-click rollback.
- **Clean Reset (`clean`)**: Terminates lingering helper processes, restores original files from backups, and removes residual overrides.
- **Desktop Localization (`rupack`)**: Downloads, updates, and rolls back the Russian language pack ([SPIDIKSY/antigravity-ru](https://github.com/SPIDIKSY/antigravity-ru)) for Antigravity Desktop.
- **Real-Time Logging**: Live streaming logs in TUI and diagnostic `.log` export.

## Quick Start

Download the executable for your OS from the [Releases](https://github.com/CogniDevs/agy-patcher/releases) page:

- **Windows**: Run `agpatcher-windows-amd64.exe`.
- **Linux / macOS**:
  ```bash
  chmod +x agpatcher-linux-amd64
  ./agpatcher-linux-amd64
  ```

## CLI Commands

```text
agpatcher [--lang en|ru] [--path <path>] [--force] [command]
```

| Command | Description |
| :--- | :--- |
| `tui` | Open interactive console dashboard |
| `patch` / `restore` | Apply / rollback binary and JS patches |
| `ru-install` / `ru-restore` | Install / remove Russian localization pack for Desktop |
| `install` | *(Linux)* Install Antigravity from `.tar.gz` archive (`--system` for `/opt`, `--no-sandbox`) |
| `clean` | Restore original files and remove residual patches and overrides |
| `status` | Show status of discovered installations and localization |
| `version` / `help` | Version / help |

## TUI Keybindings

<details>
<summary>Show interactive TUI keyboard shortcuts</summary>

| Key | Action |
| :--- | :--- |
| `↑` / `↓`, `Enter` / `→`, `←` / `Esc` | Navigate menus and tabs |
| `Tab` / `S` | Switch panels and focus targets (`S`) |
| `Enter` / `A` | Toggle item / run item / select all (`A`) |
| `Space` | Configure target path |
| `Delete` | Remove custom path |
| `1` / `3` | Apply / rollback patches for selected targets |
| `4` | Clean all patches and residual overrides |
| `5` | Add path manually |
| `6` / `7` | Install / remove Desktop localization pack |
| `R` / `L` | Rescan installations / toggle UI language (`RU` / `EN`) |
| `W` / `C` | Save diagnostic `.log` / clear logs |
| `Q` / `Ctrl+C` | Quit |

</details>

## License

[MIT](LICENSE)
