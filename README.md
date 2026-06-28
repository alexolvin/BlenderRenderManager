# Blender Render Manager
[![GitHub release](https://img.shields.io/github/v/release/yourname/BlenderRenderManager?include_prereleases&style=flat-square)](https://github.com/yourname/BlenderRenderManager/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yourname/BlenderRenderManager)](https://goreportcard.com/report/github.com/yourname/BlenderRenderManager)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**Smart Batch Rendering Manager for Blender**

Blender Render Manager is a high-performance utility designed to optimize and automate the rendering process in Blender using its Command Line Interface (CLI). It introduces "Smart Copying" mechanisms to skip redundant frames and drastically reduce rendering time for animations with static or semi-static segments.

![Main Interface](screenshot.png)

## 🚀 Key Features

*   **Multi-Profile Management**: Create and save unlimited profiles with unique settings (paths, ranges, formats).
*   **Smart Rendering Schemes**: Choose from over 10 optimized patterns (e.g., render every 2nd frame, copy previous for others).
*   **Automatic Frame Range Extraction**: Fetch `start` and `end` frame data directly from `.blend` files via background Python execution.
*   **High-Fidelity Formats**: Full support for PNG, JPEG, TIFF, and advanced HDR/Multi-layer formats (EXR, OpenEXR Multilayer).
*   **Theme-Aware Icons**: Seamlessly switches between light and dark modes to match your system theme.
*   **Process Automation**: Includes an optional "Shutdown PC" feature upon completion of all rendering tasks.
*   **Cross-Platform Ready**: Built with Go and the Fyne framework for high performance and native feel.

## 🏗 Architecture & Modules

The project is structured into two main layers: **Core** (Business Logic) and **GUI** (User Interface).

### 🛠 Core Modules (`/core`)

| Module | Description |
| :--- | :--- |
| `blender.go` | Orchestrates the Blender CLI. Handles background rendering (`-b`) and metadata extraction using custom Python expressions (`--python-expr`). |
| `scheme_parser.go` | The "brain" of the smart rendering logic. Parses complex "1.5", "2.5", "3.5" patterns into a deterministic sequence of `render` and `copy` actions. |
| `profile.go` & `config.go` | Manages the application's persistent state. All profiles and global settings are stored in a human-readable `BlenderRenderManager.json`. |

### 🎨 GUI Module (`/gui`)

The UI is built using the **Fyne** framework, providing a modern, GPU-accelerated interface.

*   `mainwindow.go`: Implements the main dashboard, real-time progress tracking, and log console.
*   `task_dialog.go`: A modal configuration window for creating and editing rendering profiles.
*   `settings.go`: Global configuration interface for Blender paths and UI preferences.

## ⚙️ Core Mechanisms

### 🧠 Smart Copying Logic
Instead of rendering every single frame, the manager can render a "key frame" and copy it to subsequent frames based on the selected **Scheme**. This is ideal for:
- 2D animation styles (e.g., "On Twos").
- Previews of slow-moving camera movements.
- Reducing GPU load for non-essential frame sequences.

### 🐍 Python Integration
To extract frame ranges without opening the Blender UI, the manager executes a lightweight Python snippet within the Blender process:
```python
import bpy; scene = bpy.context.scene; print(f"___FR___{scene.frame_start}|{scene.frame_end}___FR___")
```
This is captured and parsed in Go to pre-fill your task configuration.

## 🛠 Installation & Build

### Prerequisites
- [Go](https://golang.org/dl/) (1.20 or later)
- [Blender](https://www.blender.org/download/) (3.x - 4.x recommended)

### Build on Windows
1. Clone the repository:
   ```bash
   git clone https://github.com/yourname/BlenderRenderManager.git
   cd BlenderRenderManager
   ```
2. Run the build script:
   ```cmd
   build.bat
   ```
   Or for a clean release build:
   ```cmd
   build-release.bat
   ```
   *Prerequisites: Go + GCC (MinGW-w64) in PATH.*

### Build on Linux (Ubuntu 24.04 / AlmaLinux 9.7)

1. **Install build dependencies:**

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

2. **Clone the repository:**
   ```bash
   git clone https://github.com/yourname/BlenderRenderManager.git
   cd BlenderRenderManager
   ```

3. **Build the executable:**
   ```bash
   ./build.sh
   ```
   Or for a minimal release build:
   ```bash
   ./build-release.sh
   ```

4. **Run:**
   ```bash
   ./BlenderRenderManager
   ```

> **Note:** `zenity` is used for native file dialogs on Linux. If not installed, the app falls back to Fyne's built-in file dialogs automatically.

## 📄 Configuration
The application generates a `BlenderRenderManager.json` in its root folder. Example structure:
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

## 📜 License
This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---
*Created with ❤️ by the Blender Community.*
