# agy-patcher

<details open>
<summary><b>English</b></summary>

Utility for patching Antigravity (Desktop, CLI `agy`, VS Code editor extensions, and JetBrains plugin), cleaning up sidecar processes/overrides, and installing the Russian language pack on Windows, Linux, and macOS.

> **Network & Proxy Routing:** `agy-patcher` focuses on binary/JS patching, sidecar cleanup, and Desktop localization. Network and proxy routing is handled by **AIRoute** without conflicts — by default, `agy-patcher` does **not** spawn a background DoH proxy, system tray daemon, or set `AGY_PROXY_U` unless explicitly requested via `--with-proxy`, `proxy`, or `tray`.

## Features

- **Automatic Installation Discovery**: Scans and discovers Antigravity clients and plugins across the OS; custom paths can be added via the TUI panel or `--path` flag.
- **Binary & JS Patching / Rollback**: Patches eligibility and proxy-variable tokens in Antigravity binaries and JS bundles, with full rollback from automated backups.
- **Sidecar Cleanup**: `clean` terminates lingering sidecar helper processes, restores patched files, and removes residual proxy environment variables and autostart entries.
- **Desktop Localization (rupack)**: Downloads, updates, and rolls back the Russian language pack ([SPIDIKSY/antigravity-ru](https://github.com/SPIDIKSY/antigravity-ru)) for Antigravity Desktop.
- **Optional Legacy Proxy / DNS / Tray**: Legacy local HTTP CONNECT proxy (`DoH` / `DoT` / `UDP`), DNS probing, and tray mode remain available behind explicit flags/commands (`--with-proxy`, `proxy`, `tray`) when needed standalone.
- **Real-Time Logging**: Live streaming logs and diagnostic `.log` export.

## Quick Start

Download the executable for your OS from the [Releases](https://github.com/CogniDevs/agy-patcher/releases) page:

- **Windows**: Run `agpatcher-windows-amd64.exe`.
- **Linux / macOS**:
  ```bash
  chmod +x agpatcher-linux-amd64
  ./agpatcher-linux-amd64
  ```

## TUI Keybindings

| Key | Action |
|---|---|
| `↑` / `↓`, `Enter` / `→`, `←` / `Esc` | Navigate menus and tabs |
| `Tab` / `S` | Switch panels and focus targets (`S`) |
| `Enter` / `A` | Toggle item / run item / select all (`A`) |
| `Space` | Configure target path or DNS server parameters |
| `Delete` | Remove custom path or DNS provider |
| `1` / `3` | Apply / rollback patches for selected targets |
| `4` | Clean all changes, sidecar processes, configurations, and autostart |
| `5` | Add path manually |
| `6` / `7` | Install / remove Desktop localization pack |
| `2` / `P` | *(Optional)* Start / stop legacy local proxy |
| `D` / `+` / `[` `]` / `M` / `V` / `U` | *(Optional)* DNS section: add (`+`), reorder (`[`/`]`), mode (`M`), verify (`V`), update catalog (`U`) |
| `T` / `B` | *(Optional)* Minimize to tray / toggle autostart |
| `R` / `L` | Rescan installations / toggle UI language (`RU` / `EN`) |
| `W` / `C` | Save diagnostic `.log` / clear logs |
| `Q` / `Ctrl+C` | Quit |

## CLI Commands

```text
agpatcher [--lang en|ru] [--path <path>] [--force] [command]
```

| Command | Description |
|---|---|
| `tui` | Open interactive console dashboard (standalone by default) |
| `patch` / `restore` | Apply / rollback binary and JS patches |
| `ru-install` / `ru-restore` | Install / remove Russian localization pack for Desktop |
| `install` | *(Linux)* Install Antigravity from `.tar.gz` archive (`--system` for `/opt`, `--no-sandbox`) |
| `clean` | Clean patches, sidecar processes, proxy env vars, config, and autostart |
| `status` | Show status of discovered installations and localization |
| `proxy` | *(Optional)* Run legacy local bypass proxy in foreground mode |
| `dns-check` | *(Optional)* Probe and verify configured DNS resolvers (`--force` to sync from GitHub) |
| `tray` / `autostart` | *(Optional)* Launch system tray daemon / manage OS logon autostart (`on` / `off` / `status`) |
| `version` / `help` | Version / help |

Flags: `--lang en|ru` (`-l`), `--path <path>` (`-p`), `--force` (`-f`), `--with-proxy` (opt-in proxy/daemon autostart in TUI), `--tray`, `--no-proxy`.

</details>

<details>
<summary><b>Русский</b></summary>

Утилита для патчинга Antigravity (Desktop, CLI `agy`, расширения для редакторов на базе VS Code и плагина JetBrains), очистки sidecar-процессов и установки русского языкового пакета (rupack) на Windows, Linux и macOS.

> **Сеть и прокси-маршрутизация:** `agy-patcher` сфокусирован на патчинге бинарников/JS, очистке sidecar-процессов и локализации Desktop. Сетевая маршрутизация и проксирование выполняются через **AIRoute** без конфликтов — по умолчанию `agy-patcher` **не** запускает фоновый DoH-прокси, демон в трее и **не** выставляет `AGY_PROXY_U`, если это не запрошено явно через `--with-proxy`, `proxy` или `tray`.

## Функционал

- **Автопоиск установок**: находит клиенты и плагины Antigravity в системе; дополнительные пути добавляются через панель или флаг `--path`.
- **Патч и откат бинарников и JS**: применяет патчи к бинарным файлам и JS-бандлам Antigravity и поддерживает полный откат из резервных копий.
- **Очистка sidecar-процессов**: команда `clean` завершает зависшие вспомогательные sidecar-процессы, восстанавливает оригинальные файлы и удаляет остаточные переменные прокси и автозапуск.
- **Русификатор Desktop (rupack)**: загрузка, обновление и откат русского языкового пакета ([SPIDIKSY/antigravity-ru](https://github.com/SPIDIKSY/antigravity-ru)) для Antigravity Desktop.
- **Опциональный встроенный прокси / DNS / трей**: локальный HTTP CONNECT-прокси (`DoH` / `DoT` / `UDP`), проверка DNS и режим трея сохранены за явными флагами и командами (`--with-proxy`, `proxy`, `tray`) для автономного использования при необходимости.
- **Логи и диагностика**: вывод событий в реальном времени и сохранение диагностического `.log`-отчёта в файл.

## Быстрый старт

Скачайте сборку для вашей ОС из раздела [Releases](https://github.com/CogniDevs/agy-patcher/releases):

- **Windows**: запустите `agpatcher-windows-amd64.exe`.
- **Linux / macOS**:
  ```bash
  chmod +x agpatcher-linux-amd64
  ./agpatcher-linux-amd64
  ```

## Управление в панели

| Клавиша | Действие |
|---|---|
| `↑` / `↓`, `Enter` / `→`, `←` / `Esc` | Навигация по меню и разделам |
| `Tab` / `S` | Переключение панелей и быстрый переход к целям (`S`) |
| `Enter` / `A` | Переключить выбор / запустить пункт / отметить или снять все (`A`) |
| `Space` | Настроить элемент: изменить путь цели или параметры DNS-сервера |
| `Delete` | Удалить ручной путь / сбросить заменённый путь / удалить DNS |
| `1` / `3` | Применить / откатить патч для выбранных целей |
| `4` | Полная очистка патчей, sidecar-процессов, настроек и автозапуска |
| `5` | Добавить путь вручную |
| `6` / `7` | Установить / удалить русификатор Desktop |
| `2` / `P` | *(Опционально)* Запустить / остановить локальный прокси |
| `D` / `+` / `[` `]` / `M` / `V` / `U` | *(Опционально)* Раздел DNS: добавить (`+`), порядок (`[`/`]`), режим (`M`), проверить (`V`), каталог (`U`) |
| `T` / `B` | *(Опционально)* Свернуть в трей / переключить автозапуск |
| `R` / `L` | Пересканировать установки / сменить язык (`RU` / `EN`) |
| `W` / `C` | Сохранить логи и диагностику в `.log` / очистить логи |
| `Q` / `Ctrl+C` | Выйти |

## Команды CLI

```text
agpatcher [--lang en|ru] [--path <путь>] [--force] [команда]
```

| Команда | Описание |
|---|---|
| `tui` | Открыть интерактивную панель (по умолчанию без фонового демона и прокси) |
| `patch` / `restore` | Применить / откатить патчи бинарников и JS |
| `ru-install` / `ru-restore` | Установить / удалить русификатор Desktop |
| `install` | *(Linux)* Установить Antigravity из архива `.tar.gz` (`--system` для `/opt`, `--no-sandbox`) |
| `clean` | Полностью очистить патчи, sidecar-процессы, переменные прокси, настройки и автозапуск |
| `status` | Показать статус установок и русификатора |
| `proxy` | *(Опционально)* Запустить локальный прокси в консоли |
| `dns-check` | *(Опционально)* Проверить DNS-серверы на подмену и TLS (`--force` — подтянуть из GitHub) |
| `tray` / `autostart` | *(Опционально)* Запустить в трее / управление автозапуском (`on` / `off` / `status`) |
| `version` / `help` | Версия / справка |

Флаги: `--lang en|ru` (`-l`), `--path <путь>` (`-p`), `--force` (`-f`), `--with-proxy` (явный автозапуск прокси/демона в TUI), `--tray`, `--no-proxy`.

## Примечания по ОС

- **Linux**: в разделе «Патчинг и цели» (`[I]`) или командой `agpatcher install` можно установить Antigravity из `.tar.gz` (в `~/.local/share/Antigravity` без `sudo` или в `/opt/Antigravity` с `sudo`), сразу создать `.desktop`-ярлык и пропатчить; для системной сборки в `/opt` или `/usr/share` запускайте `patch`/`restore` с `sudo`.
- **macOS**: при ограничении записи в `.app` разрешите Терминалу доступ в *Системные настройки → Конфиденциальность и безопасность → Управление приложениями*.

## Сборка из исходников

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o agpatcher ./cmd/agpatcher
go test -count=1 ./...
```

## Лицензия

[MIT](LICENSE)
</details>
