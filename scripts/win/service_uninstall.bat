@echo off
setlocal EnableExtensions

set "SCRIPTS_DIR=%~dp0"
for %%I in ("%SCRIPTS_DIR%..") do set "APP_DIR=%%~fI"
set "BIN=%APP_DIR%\scheduler.exe"

if not exist "%BIN%" (
    echo Binary not found: %BIN%
    exit /b 1
)

net session >nul 2>&1
if errorlevel 1 (
    echo Requesting administrator privileges...
    powershell -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%~f0' -WorkingDirectory '%APP_DIR%' -Verb RunAs -Wait"
    exit /b %ERRORLEVEL%
)

cd /d "%APP_DIR%"
"%BIN%" uninstall
set "ERR=%ERRORLEVEL%"
if not "%ERR%"=="0" (
    echo service uninstall failed with exit code %ERR%
    pause
    exit /b %ERR%
)

echo service uninstall ok
exit /b 0
