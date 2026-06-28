# Blender Render Manager

[![GitHub release](https://img.shields.io/github/v/release/alexolvin/BlenderRenderManager?include_prereleases&style=flat-square)](https://github.com/alexolvin/BlenderRenderManager/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/alexolvin/BlenderRenderManager)](https://goreportcard.com/report/github.com/alexolvin/BlenderRenderManager)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Smart batch rendering manager for Blender**

Blender Render Manager is a high-performance utility designed to automate and optimize Blender rendering via the Command Line Interface (CLI). It supports advanced rendering schemes, smart frame copying, and full automation of the rendering pipeline.

📖 [Українська](README.ua.md) · [Русский](README.ru.md) · [Čeština](README.cz.md) · [Français](README.fr.md)

![Main Interface](screenshot.png)

## 🚀 Features

- **Profiles** — unlimited number of profiles, each with its own settings
- **Smart Rendering Schemes** (10+ presets):
  | Scheme | Description |
  |--------|-------------|
  | `"1"` | Every frame |
  | `"2"` | Every 2nd frame (0→1) |
  | `"2.5"` | 0→1→2, 3→4 — combined patterns |
  | `"3"` | Every 3rd frame |
  | `"3.5"` | 0→1→2→3, 4→5→6→7 |
  | `"4"` | Every 4th frame |
- **Automatic Frame Range Detection** — extracts frame start/end directly from a `.blend` file via a built-in Python call
- **Output Formats** — PNG, JPEG, TIFF, EXR (HDR), OPEN_EXR_MULTILAYER
- **Smart Frame Copying** — skipped frames are automatically filled by copying the last rendered frame
- **Rename or Overwrite** — when a filename already exists, the app can either overwrite it or rename with a suffix
- **Auto-shutdown** — optional PC shutdown after all rendering tasks complete
- **Window Position & Size** — the application remembers the window layout between launches
- **Single Executable** — fully self-contained `.exe` (one file, no dependencies)
- **Cross-Platform** — runs on Windows 10/11 and Linux (Ubuntu, AlmaLinux, RHEL)

## 🏗 Architecture

The project is structured into two main layers:

### Core (`/core`)
| Module | Description |
|:-------|:------------|
| `blender.go` | Orchestrates the Blender CLI: background rendering (`-b`), Python-based metadata extraction (`--python-expr`) |
| `scheme_parser.go` | Parses rendering scheme strings (`"1"`, `"2.5"`, `"3.5"`, …) into a deterministic sequence of `render` and `copy` actions |
| `profile.go` & `config.go` | Manages persistent application state — profiles, window size, Blender path — all stored in `BlenderRenderManager.json` |
| `process_*.go` | Platform-specific process launch and file dialog helpers (Windows vs Linux) |

### GUI (`/gui`)
Built with the **Fyne** framework for a modern, GPU-accelerated interface.

| Module | Description |
|:-------|:------------|
| `mainwindow.go` | Main dashboard with profile list, real-time progress tracking, and log console |
| `task_dialog.go` | Modal dialog for creating and editing rendering profiles |
| `settings.go` | Global configuration — Blender path, output defaults, UI theme |
| `sysfont_*.go` | Platform-specific system font detection for crisp text rendering |

## ⚙️ How to Use

1. Launch `BlenderRenderManager` (or `BlenderRenderManager.exe` on Windows)
2. Create or select a profile
3. Configure:
   - Frame range (or click **"Get from Blend file"** to auto-detect)
   - Rendering scheme
   - Path to the `.blend` file
   - Output directory
   - Filename template (e.g. `Test [0000]`)
   - Output format
4. Click **"Start Rendering"**

The app will render only the required frames via Blender CLI and automatically fill in skipped frames by copying the previous rendered frame.

## 🛠 Build from Source

### Prerequisites
- [Go](https://golang.org/dl/) 1.20+
- [Blender](https://www.blender.org/download/) 3.x – 5.x

### Windows
```cmd
git clone https://github.com/alexolvin/BlenderRenderManager.git
cd BlenderRenderManager
build.bat
```
For a clean release build: `build-release.bat`
> *Requires Go + GCC (MinGW-w64) in PATH.*

### Linux (Ubuntu 24.04 / AlmaLinux 9.7)

1. **Install dependencies:**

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

2. **Clone & build:**
   ```bash
   git clone https://github.com/alexolvin/BlenderRenderManager.git
   cd BlenderRenderManager
   ./build.sh
   ```
   For a minimal release build: `./build-release.sh`

3. **Run:**
   ```bash
   ./BlenderRenderManager
   ```

> **Note:** `zenity` is used for native file dialogs on Linux. If not installed, the app falls back to Fyne's built-in dialogs automatically.

## 📄 Configuration

The application generates a `BlenderRenderManager.json` file next to the executable:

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

## 🧠 Smart Copying Logic

Instead of rendering every single frame, the manager renders a "key frame" and copies it to subsequent frames based on the selected **scheme**. This is ideal for:

- 2D animation ("on twos", "on threes")
- Preview renders of slow camera movements
- Reducing GPU load for non-critical frame sequences

## 🐍 Python Integration

To extract frame ranges without opening the Blender UI, the app runs a lightweight Python snippet:

```python
import bpy; scene = bpy.context.scene; print(f"___FR___{scene.frame_start}|{scene.frame_end}___FR___")
```

The output is captured and parsed in Go to pre-fill the task configuration.

## 📜 License

MIT — see [LICENSE](LICENSE) for details.

---
*Created with ❤️ for the Blender Community*
