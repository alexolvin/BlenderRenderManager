#!/usr/bin/env bash
set -euo pipefail

# ── Resolve directories ────────────────────────────────────────────────────
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

APP_NAME="BlenderRenderManager"
ICON_PATH="${PROJECT_DIR}/assets/icon-light.png"
RELEASE_DIR="${PROJECT_DIR}/release"

echo "============================================================"
echo "  ${APP_NAME} — Linux Build"
echo "  Project: ${PROJECT_DIR}"
echo "============================================================"

# ── Prerequisites ──────────────────────────────────────────────────────────
if ! command -v go &> /dev/null; then
    echo "[ERROR] Go is not installed or not in PATH!"
    echo "  Install from: https://go.dev/dl/"
    exit 1
fi
echo "[INFO] Go: $(go version)"

if ! command -v gcc &> /dev/null; then
    echo "[ERROR] GCC not found! CGO is required for Fyne on Linux."
    echo "  Ubuntu:  sudo apt-get install build-essential"
    echo "  AlmaLinux: sudo dnf groupinstall 'Development Tools'"
    exit 1
fi

MISSING_DEPS=()
for pkg in x11 xcursor xrandr gl; do
    if ! pkg-config --exists "$pkg" 2>/dev/null; then
        MISSING_DEPS+=("$pkg")
    fi
done

if [ ${#MISSING_DEPS[@]} -gt 0 ]; then
    echo ""
    echo "[WARNING] Missing development libraries: ${MISSING_DEPS[*]}"
    echo "  Ubuntu/Debian:"
    echo "    sudo apt-get install libx11-dev libxcursor-dev libxrandr-dev libxrender-dev libxi-dev libgl1-mesa-dev"
    echo "  AlmaLinux/RHEL:"
    echo "    sudo dnf install libX11-devel libXcursor-devel libXrandr-devel libXrender-devel libXi-devel mesa-libGL-devel"
    echo "  Continuing anyway (build may fail)…"
fi

# ── Optional helpers ────────────────────────────────────────────────────────
if ! command -v fyne &> /dev/null; then
    echo "[INFO] Fyne CLI not found. Installing…"
    go install fyne.io/fyne/v2/cmd/fyne@latest
    export PATH="$HOME/go/bin:$PATH"
fi

# ── Build (from project root) ──────────────────────────────────────────────
cd "${PROJECT_DIR}"

echo ""
echo "[1/3] go mod tidy…"
go mod tidy

echo "[2/3] Building executable…"

if command -v fyne &> /dev/null; then
    if fyne package -os linux -icon "${ICON_PATH}" -name "${APP_NAME}" 2>/dev/null; then
        echo "[OK] Built with 'fyne package'"
    else
        echo "[INFO] 'fyne package' failed. Falling back to 'go build'…"
    fi
fi

if [ ! -f "${APP_NAME}" ]; then
    go build -trimpath -o "${APP_NAME}" .
    echo "[OK] Built with 'go build'"
fi

# ── Package into release/ ──────────────────────────────────────────────────
mkdir -p "${RELEASE_DIR}"
cp -f "${APP_NAME}" "${RELEASE_DIR}/"
cp -f app.manifest "${RELEASE_DIR}/"
rm -f "${APP_NAME}"   # don't leave the binary in the project root

# ── Done ───────────────────────────────────────────────────────────────────
if [ -f "${RELEASE_DIR}/${APP_NAME}" ]; then
    echo ""
    echo "============================================================"
    echo "  ✓ Built successfully!"
    echo "  Output: ${RELEASE_DIR}/${APP_NAME}"
    echo "  Size:   $(ls -lh "${RELEASE_DIR}/${APP_NAME}" | awk '{print $5}')"
    echo "============================================================"
else
    echo "[ERROR] Build failed — no output."
    exit 1
fi
