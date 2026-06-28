@echo off
setlocal enabledelayedexpansion

:: ── Resolve directories ──────────────────────────────────────────────────
set "SCRIPT_DIR=%~dp0"
set "PROJECT_DIR=%SCRIPT_DIR%.."
set "APP_NAME=BlenderRenderManager"
set "ICON_PATH=%PROJECT_DIR%\assets\logo-nik.png"
set "GO_LDFLAGS=-H windowsgui -s -w"
set "RELEASE_DIR=%PROJECT_DIR%\release"

echo ============================================================
echo   %APP_NAME% — Windows Build
echo   Project: %PROJECT_DIR%
echo ============================================================

:: 1. Check for Go
go version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Go is not installed or not in PATH!
    echo   Install from: https://go.dev/dl/
    pause
    exit /b 1
)
for /f "tokens=*" %%v in ('go version') do echo [INFO] %%v

:: 2. Check for GCC (CGO required for Fyne)
gcc --version >nul 2>&1
if errorlevel 1 (
    echo [WARNING] GCC ^(MinGW-w64^) not found in current session!
    echo If you just installed it, please RESTART this terminal or IDE.
    echo.
    echo Trying to proceed anyway ^(CGO might fail^)...
)

:: 3. Install Fyne CLI helper if missing
where fyne >nul 2>&1
if errorlevel 1 (
    echo [INFO] Fyne CLI not found. Installing...
    go install fyne.io/fyne/v2/cmd/fyne@latest
)

:: 4. Install goversioninfo if missing
where goversioninfo >nul 2>&1
if errorlevel 1 (
    echo [INFO] goversioninfo not found. Installing...
    go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
)

:: ── Build (from project root) ─────────────────────────────────────────────
pushd "%PROJECT_DIR%"

echo.
echo [1/4] go mod tidy...
go mod tidy

echo [2/4] Generating Windows version resources...
if exist "resource.syso" del "resource.syso"
goversioninfo -icon "%ICON_PATH%" versioninfo.json

echo [3/4] Building executable...
go build -ldflags "%GO_LDFLAGS%" -trimpath -o "%APP_NAME%.exe" .

:: 5. Copy to release/
if not exist "%RELEASE_DIR%" mkdir "%RELEASE_DIR%"

if exist "%APP_NAME%.exe" (
    copy /y "%APP_NAME%.exe" "%RELEASE_DIR%\" >nul
    del "%APP_NAME%.exe"
)
copy /y app.manifest "%RELEASE_DIR%\" >nul

popd

:: ── Done ───────────────────────────────────────────────────────────────────
if exist "%RELEASE_DIR%\%APP_NAME%.exe" (
    echo.
    echo ============================================================
    echo   ^> Built successfully!
    for %%I in ("%RELEASE_DIR%\%APP_NAME%.exe") do echo   ^> Output: %%~dpnxI (%%~zI bytes^)
    echo ============================================================
) else (
    echo [ERROR] Build produced no output.
)

pause
