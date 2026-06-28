# Blender Render Manager
[![GitHub release](https://img.shields.io/github/v/release/alexolvin/BlenderRenderManager?include_prereleases&style=flat-square)](https://github.com/alexolvin/BlenderRenderManager/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/alexolvin/BlenderRenderManager)](https://goreportcard.com/report/github.com/alexolvin/BlenderRenderManager)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

[English](README.md) &nbsp;|&nbsp; [Русский](README.ru.md) &nbsp;|&nbsp; [Čeština](README.cz.md) &nbsp;|&nbsp; [Français](README.fr.md)

**Розумний менеджер пакетного рендерингу в Blender**

Blender Render Manager — це інструмент високої продуктивності для оптимізації та автоматизації рендерингу в Blender через командний рядок (CLI). Програма реалізує механізм «розумного копіювання» — пропускає непотрібні кадри та істотно скорочує час рендерингу для анімації зі статичними або напівстатичними сегментами.

![Інтерфейс програми](screenshot.png)

## 🚀 Основні можливості

*   **Керування профілями** — створюйте та зберігайте необмежену кількість профілів із унікальними налаштуваннями (шляхи, діапазони, формати).
*   **Розумні схеми рендерингу** — вибір із 10+ оптимізованих шаблонів (напр., рендерити кожен 2-й кадр, копіювати попередній для решти).
*   **Автоматичне визначення діапазону кадрів** — отримання `start`/`end` безпосередньо з `.blend` через фонове виконання Python.
*   **Формати високої точності** — PNG, JPEG, TIFF, EXR, OpenEXR Multilayer.
*   **Розумне копіювання кадрів** — пропущені кадри автоматично заповнюються копіюванням останнього відрендереного кадру.
*   **Перезапис або перейменування** — при конфлікті імен: перезаписати або додати прифікс.
*   **Збереження стану вікна** — розмір і позиція вікна запам'ятовуються між сеансами.
*   **Іконки відповідно до теми** — автоматичне перемикання між світлим і темним режимами.
*   **Автоматичне вимкнення ПК** після завершення всіх завдань.
*   **Повністю автономний** — єдиний `.exe` файл без залежностей.
*   **Крос-платформність** — Go + Fyne для високої продуктивності та нативного вигляду.

## 🏗 Архітектура та модулі

Проєкт складається з двох рівнів: **Core** (бізнес-логіка) та **GUI** (інтерфейс).

### 🛠 Модулі ядра (`/core`)

| Модуль | Опис |
|:-------|:-----|
| `blender.go` | Координує CLI Blender: фоновий рендеринг (`-b`), витягування метаданих через Python (`--python-expr`) |
| `scheme_parser.go` | «Мозок» розумного рендерингу. Розбирає схеми `"1"`, `"2.5"`, `"3.5"` у детерміновану послідовність дій `render` і `copy` |
| `profile.go` & `config.go` | Керує сталим станом програми — профілі, розмір вікна, шлях до Blender — все зберігається у `BlenderRenderManager.json` |
| `process_*.go` | Платформозалежна логіка запуску процесів та діалогів файлів (Windows vs Linux) |

### 🎨 GUI (`/gui`)
Інтерфейс на фреймворку **Fyne** — сучасний, з GPU-прискоренням.

| Модуль | Опис |
|:-------|:-----|
| `mainwindow.go` | Головне вікно: список профілів, прогрес у реальному часі, журнал |
| `task_dialog.go` | Модальне діалогове вікно для створення та редагування профілів |
| `settings.go` | Глобальні налаштування — шлях до Blender, формати за замовчуванням, тема |
| `sysfont_*.go` | Платформозалежне визначення системного шрифту |

## 📖 Як користуватися

1. Запустіть `BlenderRenderManager` (або `BlenderRenderManager.exe` на Windows)
2. Створіть або виберіть профіль
3. Налаштуйте:
   - Діапазон кадрів (або **«Get from Blend file»** для автоматичного визначення)
   - Схему рендерингу
   - Шлях до `.blend`
   - Папку виводу
   - Шаблон імені файлу (напр., `Test [0000]`)
   - Формат виводу
4. Натисніть **«Start Rendering»**

Програма рендерить лише потрібні кадри через CLI Blender і автоматично заповнює пропущені кадри копіюванням попереднього відрендереного кадру.

## ⚙️ Схеми рендерингу

| Схема | Опис |
|:------|:-----|
| `1` | Кожен кадр |
| `2` | Кожен 2-й кадр (0→1→2→…) |
| `2.5` | Рендерить 2 кадри, пропускає 1 (0→1→2, 3→4, …) |
| `3` | Кожен 3-й кадр |
| `3.5` | Рендерить 3 кадри, пропускає 1 |
| `4` | Кожен 4-й кадр |
| `4.5` | Рендерить 4 кадри, пропускає 1 |
| `5` | Кожен 5-й кадр |
| `5.5` | Рендерить 5 кадрів, пропускає 1 |
| `6` | Кожен 6-й кадр |
| `6.5` | Рендерить 6 кадрів, пропускає 1 |
| `8` | Кожен 8-й кадр |
| `10` | Кожен 10-й кадр |

## 🛠 Збірка з вихідного коду

### Вимоги
- [Go](https://golang.org/dl/) 1.20+
- [Blender](https://www.blender.org/download/) 3.x – 5.x

### Windows
```cmd
git clone https://github.com/alexolvin/BlenderRenderManager.git
cd BlenderRenderManager
build.bat
```
Для чистої release-збірки: `build-release.bat`
> *Потрібні Go + GCC (MinGW-w64) у PATH.*

### Linux (Ubuntu 24.04 / AlmaLinux 9.7)

1. **Залежності:**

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

2. **Збірка:**
   ```bash
   git clone https://github.com/alexolvin/BlenderRenderManager.git
   cd BlenderRenderManager
   ./build.sh
   ```
   Для мінімальної release-збірки: `./build-release.sh`

3. **Запуск:**
   ```bash
   ./BlenderRenderManager
   ```

> **Примітка:** `zenity` використовується для нативних діалогів файлів на Linux. Якщо не встановлений — програма автоматично перемикається на діалоги Fyne.

## 📄 Конфігурація

Програма створює `BlenderRenderManager.json` поруч із виконуваним файлом:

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

## 🧠 Логіка розумного копіювання

Замість рендерингу кожного кадру, менеджер рендерить «ключовий кадр» і копіює його до наступних відповідно до **схеми**. Ідеально для:

- 2D-анімації («on twos», «on threes»)
- Попереднього перегляду повільних рухів камери
- Зменшення навантаження на GPU для некомерційних послідовностей

## 🐍 Інтеграція з Python

Для отримання діапазону кадрів без відкриття інтерфейсу Blender запускається легкий Python-скрипт:

```python
import bpy; scene = bpy.context.scene; print(f"___FR___{scene.frame_start}|{scene.frame_end}___FR___")
```

Вивід захоплюється та парситься в Go для автоматичного заповнення конфігурації.

## 📜 Ліцензія

MIT — див. [LICENSE](LICENSE).

---
*Створено з ❤️ для спільноти Blender*
