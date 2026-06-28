# Blender Render Manager
[![GitHub release](https://img.shields.io/github/v/release/alexolvin/BlenderRenderManager?include_prereleases&style=flat-square)](https://github.com/alexolvin/BlenderRenderManager/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/alexolvin/BlenderRenderManager)](https://goreportcard.com/report/github.com/alexolvin/BlenderRenderManager)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

[English](README.md) &nbsp;|&nbsp; [Українська](README.ua.md) &nbsp;|&nbsp; [Čeština](README.cz.md) &nbsp;|&nbsp; [Français](README.fr.md)

**Умный менеджер пакетного рендеринга Blender**

Blender Render Manager — это высокопроизводительная утилита для автоматизации и оптимизации рендеринга в Blender через командную строку (CLI). Программа реализует механизм «умного копирования», чтобы пропускать избыточные кадры и существенно сокращать время рендеринга для анимации со статичными или полу-статичными сегментами.

![Интерфейс программы](screenshot.png)

## 🚀 Основные возможности

*   **Профили** — неограниченное количество профилей с отдельными настройками (пути, диапазоны, форматы).
*   **Умные схемы рендеринга** — более 10 оптимизированных шаблонов (напр., рендерить каждый 2-й кадр, копировать предыдущий для остальных).
*   **Автоматическое определение диапазона кадров** — получение кадров `start` и `end` напрямую из `.blend`-файлов через фоновое выполнение Python-скриптов.
*   **Форматы высокой точности** — поддержка PNG, JPEG, TIFF и расширенных HDR/многослойных форматов (EXR, OpenEXR Multilayer).
*   **Умное копирование кадров** — пропущенные кадры автоматически заполняются копированием последнего отрендеренного кадра.
*   **Перезапись или переименование при конфликте** — при совпадении имён файлов: перезаписать или переименовать с суффиксом.
*   **Сохранение состояния окна** — автоматически запоминает размер и положение окна между запусками.
*   **Иконки в соответствии с темой** — переключается между светлым и тёмным режимами в зависимости от системы.
*   **Автоматизация процесса** — опциональная функция «Выключить ПК» после завершения всех задач рендеринга.
*   **Полностью автономный** — работает как единый `.exe` файл без дополнительных зависимостей.
*   **Кроссплатформенность** — написан на Go + Fyne для высокой производительности и нативного вида.

## 🏗 Архитектура и модули

Проект состоит из двух уровней: **Core** (бизнес-логика) и **GUI** (интерфейс).

### 🛠 Модули ядра (`/core`)

| Модуль | Описание |
|:-------|:---------|
| `blender.go` | Координирует CLI Blender: фоновый рендеринг (`-b`), извлечение метаданных через Python (`--python-expr`) |
| `scheme_parser.go` | «Мозг» умного рендеринга. Парсит схемы `"1"`, `"2.5"`, `"3.5"` в детерминированную последовательность действий `render` и `copy` |
| `profile.go` & `config.go` | Управляет сохраняемым состоянием — профили, размер окна, путь к Blender — всё хранится в `BlenderRenderManager.json` |
| `process_*.go` | Платформозависимая логика запуска процессов и диалогов файлов (Windows vs Linux) |

### 🎨 GUI (`/gui`)
Интерфейс на фреймворке **Fyne** — современный, с GPU-ускорением.

| Модуль | Описание |
|:-------|:---------|
| `mainwindow.go` | Главное окно: список профилей, прогресс в реальном времени, журнал |
| `task_dialog.go` | Модальное диалоговое окно для создания и редактирования профилей |
| `settings.go` | Глобальные настройки — путь к Blender, форматы по умолчанию, тема |
| `sysfont_*.go` | Платформозависимое определение системного шрифта |

## 📖 Как пользоваться

1. Запустите `BlenderRenderManager` (или `BlenderRenderManager.exe` на Windows)
2. Создайте или выберите профиль
3. Настройте:
   - Диапазон кадров (или **«Get from Blend file»** для автоматического определения)
   - Схему рендеринга
   - Путь к `.blend`
   - Папку вывода
   - Шаблон имени файла (напр., `Test [0000]`)
   - Формат вывода
4. Нажмите **«Start Rendering»**

Программа рендерит только нужные кадры через CLI Blender и автоматически заполняет пропущенные кадры копированием предыдущего отрендеренного кадра.

## ⚙️ Схемы рендеринга

| Схема | Описание |
|:------|:---------|
| `1` | Каждый кадр |
| `2` | Каждый 2-й кадр (0→1→2→…) |
| `2.5` | Рендерит 2 кадра, пропускает 1 (0→1→2, 3→4, …) |
| `3` | Каждый 3-й кадр |
| `3.5` | Рендерит 3 кадра, пропускает 1 |
| `4` | Каждый 4-й кадр |
| `4.5` | Рендерит 4 кадра, пропускает 1 |
| `5` | Каждый 5-й кадр |
| `5.5` | Рендерит 5 кадров, пропускает 1 |
| `6` | Каждый 6-й кадр |
| `6.5` | Рендерит 6 кадров, пропускает 1 |
| `8` | Каждый 8-й кадр |
| `10` | Каждый 10-й кадр |

## 🛠 Сборка из исходников

### Требования
- [Go](https://golang.org/dl/) 1.20+
- [Blender](https://www.blender.org/download/) 3.x – 5.x

### Windows
```cmd
git clone https://github.com/alexolvin/BlenderRenderManager.git
cd BlenderRenderManager
build.bat
```
Для чистой release-сборки: `build-release.bat`
> *Нужны Go + GCC (MinGW-w64) в PATH.*

### Linux (Ubuntu 24.04 / AlmaLinux 9.7)

1. **Зависимости:**

   **Ubuntu/Debian:**
   ```bash
   sudo apt-get install -y build-essential libx11-dev libxcursor-dev \
       libxrandr-dev libxrender-dev libxi-dev libgl1-mesa-dev zenity
   ```

   **AlmaLinux/RHEL/CentOS:**
   ```bash
   sudo dnf install -y gcc make libX11-devel libXcursor-devel \
       libXrandr-devel libXrender-devel libXi-devel mesa-libGL-devel zenity
   ```

2. **Сборка:**
   ```bash
   git clone https://github.com/alexolvin/BlenderRenderManager.git
   cd BlenderRenderManager
   ./build.sh
   ```
   Для минимальной release-сборки: `./build-release.sh`

3. **Запуск:**
   ```bash
   ./BlenderRenderManager
   ```

> **Примечание:** `zenity` используется для нативных диалогов файлов на Linux. Если не установлен — программа автоматически переключается на диалоги Fyne.

## 📄 Конфигурация

Программа создаёт `BlenderRenderManager.json` рядом с исполняемым файлом:

```json
{
  "blender_path": "C:\\Program Files\\Blender Foundation\\Blender 4.0\\blender.exe",
  "theme": "Dark",
  "profiles": [
    {
      "name": "Project Alpha",
      "blend_file": "scenes/main.blend",
      "output_path": "render/alpha/",
      "scheme": "\"2\" every 2nd frame",
      "format": "Multilayer High Range Format (EXR-ML)"
    }
  ]
}
```

## 🧠 Логика умного копирования

Вместо рендеринга каждого кадра менеджер рендерит «ключевой кадр» и копирует его для последующих в соответствии со **схемой**. Идеально для:

- 2D-анимации («on twos», «on threes»)
- Предварительного просмотра медленных движений камеры
- Снижения нагрузки на GPU для некомерческих последовательностей

## 🐍 Интеграция с Python

Для получения диапазона кадров без открытия интерфейса Blender запускается лёгкий Python-скрипт:

```python
import bpy; scene = bpy.context.scene; print(f"___FR___{scene.frame_start}|{scene.frame_end}___FR___")
```

Вывод перехватывается и парсится в Go для автоматического заполнения конфигурации.

## 📜 Лицензия

MIT — см. [LICENSE](LICENSE).

---
*Создано с ❤️ для сообщества Blender*
