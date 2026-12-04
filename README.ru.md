[English](README.md) | **Русский**

<div align="center">
  <h1 style="border-bottom: none">agy-patcher</h1>
  <p>Утилита для патчинга Antigravity (Desktop, CLI <code>agy</code> и расширения для редакторов на базе VS Code), очистки остаточных настроек и установки русского языкового пакета (<code>rupack</code>) на Windows, Linux и macOS.</p>
  <p>
    <a href="https://github.com/CogniDevs/agy-patcher/releases"><img src="https://img.shields.io/badge/Скачать-Releases-0078D4?style=for-the-badge&logo=github" alt="Releases" /></a>
    <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
    <a href="./LICENSE"><img src="https://img.shields.io/github/license/CogniDevs/agy-patcher?style=for-the-badge" alt="MIT License" /></a>
  </p>
  <p>
    <a href="#функционал">Функционал</a> •
    <a href="#быстрый-старт">Быстрый старт</a> •
    <a href="#команды-cli">CLI</a> •
    <a href="#управление-в-панели">Управление</a>
  </p>
</div>

> [!NOTE]
> Для сетевой маршрутизации и проксирования используйте [AIRoute](https://github.com/CogniDevs/AIRoute).

## Функционал

- **Автопоиск установок**: находит Antigravity Desktop, CLI (`agy`) и расширения редакторов в системе; дополнительные пути добавляются через панель или флаг `--path`.
- **Патч и откат бинарников и JS**: применяет патчи к бинарным файлам и JS-бандлам Antigravity с автоматическим бэкапом и полным откатом.
- **Полная очистка (`clean`)**: завершает зависшие процессы, восстанавливает оригинальные файлы из резервных копий и удаляет остаточные изменения.
- **Русификатор Desktop (`rupack`)**: загрузка, обновление и откат русского языкового пакета ([SPIDIKSY/antigravity-ru](https://github.com/SPIDIKSY/antigravity-ru)) для Antigravity Desktop.
- **Логи и диагностика**: вывод событий в реальном времени и сохранение диагностического `.log`-отчёта.

## Быстрый старт

Скачайте сборку для вашей ОС из раздела [Releases](https://github.com/CogniDevs/agy-patcher/releases):

- **Windows**: запустите `agpatcher-windows-amd64.exe`.
- **Linux / macOS**:
  ```bash
  chmod +x agpatcher-linux-amd64
  ./agpatcher-linux-amd64
  ```

## Команды CLI

```text
agpatcher [--lang en|ru] [--path <путь>] [--force] [команда]
```

| Команда | Описание |
| :--- | :--- |
| `tui` | Открыть интерактивную панель |
| `patch` / `restore` | Применить / откатить патчи бинарников и JS |
| `ru-install` / `ru-restore` | Установить / удалить русификатор Desktop |
| `install` | *(Linux)* Установить Antigravity из архива `.tar.gz` (`--system` для `/opt`, `--no-sandbox`) |
| `clean` | Восстановить оригинальные файлы и удалить все патчи и остаточные настройки |
| `status` | Показать статус установок и русификатора |
| `version` / `help` | Версия / справка |

## Управление в панели

<details>
<summary>Горячие клавиши интерактивной панели</summary>

| Клавиша | Действие |
| :--- | :--- |
| `↑` / `↓`, `Enter` / `→`, `←` / `Esc` | Навигация по меню и разделам |
| `Tab` / `S` | Переключение панелей и быстрый переход к целям (`S`) |
| `Enter` / `A` | Переключить выбор / запустить пункт / отметить все (`A`) |
| `Space` | Настроить путь цели |
| `Delete` | Удалить ручной путь |
| `1` / `3` | Применить / откатить патчи для выбранных целей |
| `4` | Полная очистка патчей и остаточных настроек |
| `5` | Добавить путь вручную |
| `6` / `7` | Установить / удалить русификатор Desktop |
| `R` / `L` | Пересканировать установки / сменить язык (`RU` / `EN`) |
| `W` / `C` | Сохранить диагностический `.log` / очистить логи |
| `Q` / `Ctrl+C` | Выйти |

</details>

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
