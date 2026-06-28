@echo off
:: Thin wrapper — delegates to scripts/build-windows.bat
call "%~dp0scripts\build-windows.bat" %*
