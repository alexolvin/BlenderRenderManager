# Blender Render Manager
[![GitHub release](https://img.shields.io/github/v/release/alexolvin/BlenderRenderManager?include_prereleases&style=flat-square)](https://github.com/alexolvin/BlenderRenderManager/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/alexolvin/BlenderRenderManager)](https://goreportcard.com/report/github.com/alexolvin/BlenderRenderManager)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

[English](README.md) &nbsp;|&nbsp; [Українська](README.ua.md) &nbsp;|&nbsp; [Русский](README.ru.md) &nbsp;|&nbsp; [Français](README.fr.md)

**Chytrý správce dávkového renderování pro Blender**

Blender Render Manager je vysoce výkonný nástroj pro automatizaci a optimalizaci renderování v Blenderu přes příkazový řádek (CLI). Aplikace implementuje mechanismus „chytrého kopírování", který přeskočí zbytečné snímky a významně zkrátí dobu renderování pro animace se statickými nebo částečně statickými segmenty.

![Rozhraní aplikace](screenshot.png)

## 🚀 Hlavní funkce

*   **Správa profilů** — vytvářejte a ukládejte neomezený počet profilů s unikátními nastaveními (cesty, rozsahy, formáty).
*   **Chytré schéma renderování** — výběr z 10+ optimalizovaných šablon (např. renderovat každý 2. snímek, zkopírovat předchozí pro ostatní).
*   **Automatické určení rozsahu snímků** — získání `start`/`end` přímo z `.blend` prostřednictvím pozadí Python.
*   **Formáty vysoké přesnosti** — PNG, JPEG, TIFF, EXR, OpenEXR Multilayer.
*   **Chytré kopírování snímků** — přeskočené snímky jsou automaticky vyplněny kopií posledního vyrenderovaného snímku.
*   **Přejmenovat nebo přepsat** — při konfliktu názvů: přepsat nebo přidat příponu.
*   **Uložení stavu okna** — velikost a pozice okna se pamatují mezi relacemi.
*   **Ikony dle motivu** — automatické přepínání mezi světlým a tmavým režimem.
*   **Automatické vypnutí PC** po dokončení všech úkolů.
*   **Plně autonomní** — jediný `.exe` soubor bez závislostí.
*   **Křížová platforma** — Go + Fyne pro vysoký výkon a nativní vzhled.

## 🏗 Architektura a moduly

Projekt se skládá ze dvou vrstev: **Core** (obchodní logika) a **GUI** (rozhraní).

### 🛠 Moduly jádra (`/core`)

| Modul | Popis |
|:-------|:-----|
| `blender.go` | Koordinuje CLI Blenderu: pozadí renderování (`-b`), extrakce metadat přes Python (`--python-expr`) |
| `scheme_parser.go` | „Mozelek" chytrého renderování. Parzuje schéma `"1"`, `"2.5"`, `"3.5"` do deterministické sekvence akcí `render` a `copy` |
| `profile.go` & `config.go` | Řídí trvalý stav aplikace — profily, velikost okna, cesta k Blenderu — vše se ukládá do `BlenderRenderManager.json` |
| `process_*.go` | Platform-dependent logika pro spuštění procesů a dialogů souborů (Windows vs Linux) |

### 🎨 GUI (`/gui`)
Rozhraní na frameworku **Fyne** — moderní, s GPU-akcelerací.

| Modul | Popis |
|:-------|:-----|
| `mainwindow.go` | Hlavní okno: seznam profilů, progres v reálném čase, protokol |
| `task_dialog.go` | Modální dialogové okno pro vytvoření a úpravu profilů |
| `settings.go` | Globální nastavení — cesta k Blenderu, formáty výchozí, motiv |
| `sysfont_*.go` | Platform-dependent detekce systémového fontu |

## 📖 Jak používat

1. Spusťte `BlenderRenderManager` (nebo `BlenderRenderManager.exe` na Windows)
2. Vytvořte nebo vyberte profil
3. Nastavte:
   - Rozsah snímků (nebo **„Get from Blend file"** pro automatické detekci)
   - Schéma renderování
   - Cesta k `.blend`
   - Výstupní složka
   - Šablona názvu souboru (např., `Test [0000]`)
   - Výstupní formát
4. Klikněte **„Start Rendering"**

Aplikace vyrenderuje pouze požadované snímky přes CLI Blenderu a automaticky vyplní přeskočené snímky kopií předchozího vyrenderovaného snímku.

## ⚙️ Schéma renderování

| Schéma | Popis |
|:------|:-----|
| `1` | Každý snímek |
| `2` | Každý 2. snímek (0→1→2→…) |
| `2.5` | Renderuje 2 snímky, přeskočí 1 (0→1→2, 3→4, …) |
| `3` | Každý 3. snímek |
| `3.5` | Renderuje 3 snímky, přeskočí 1 |
| `4` | Každý 4. snímek |
| `4.5` | Renderuje 4 snímky, přeskočí 1 |
| `5` | Každý 5. snímek |
| `5.5` | Renderuje 5 snímků, přeskočí 1 |
| `6` | Každý 6. snímek |
| `6.5` | Renderuje 6 snímků, přeskočí 1 |
| `8` | Každý 8. snímek |
| `10` | Každý 10. snímek |

## 🛠 Sestavení ze zdrojového kódu

### Požadavky
- [Go](https://golang.org/dl/) 1.20+
- [Blender](https://www.blender.org/download/) 3.x – 5.x

### Windows
```cmd
git clone https://github.com/alexolvin/BlenderRenderManager.git
cd BlenderRenderManager
build.bat
```
Pro čistou sestavu verze: `build-release.bat`
> *Potřebujete Go + GCC (MinGW-w64) v PATH.*

### Linux (Ubuntu 24.04 / AlmaLinux 9.7)

1. **Závislosti:**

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

2. **Sestavení:**
   ```bash
   git clone https://github.com/alexolvin/BlenderRenderManager.git
   cd BlenderRenderManager
   ./build.sh
   ```
   Pro minimální sestavu verze: `./build-release.sh`

3. **Spuštění:**
   ```bash
   ./BlenderRenderManager
   ```

> **Poznámka:** `zenity` je používáno pro nativní dialogy souborů na Linuxu. Pokud není nainstalováno, aplikace automaticky přepne na dialogy Fyne.

## 📄 Konfigurace

Aplikace vytvoří `BlenderRenderManager.json` vedle spustitelného souboru:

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

## 🧠 Logika chytrého kopírování

Místo renderování každého snímku správce vyrenderuje „klíčový snímek" a zkopíruje jej pro další v souladu s **schématem**. Ideální pro:

- 2D animaci („on twos", „on threes")
- Náhledy pomalých pohybů kamery
- Snížení zátěže GPU pro nekomerční sekvence

## 🐍 Integrace Python

Pro získání rozsahu snímků bez otevření rozhraní Blenderu je spuštěn lehký Python skript:

```python
import bpy; scene = bpy.context.scene; print(f"___FR___{scene.frame_start}|{scene.frame_end}___FR___")
```

Výstup je zachycen a parsován v Go pro automatické vyplnění konfigurace.

## 📜 Licence

MIT — viz [LICENSE](LICENSE).

---
*Vytvořeno s ❤️ pro komunitu Blender*