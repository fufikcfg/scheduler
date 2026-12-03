@echo off
setlocal EnableExtensions EnableDelayedExpansion

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"
set "SCRIPTS_DIR=%~dp0"

set "OUT_DIR=%PROJECT_ROOT%\bin"
set "OUT_BIN=%OUT_DIR%\scheduler.exe"
set "ENV_SRC=%PROJECT_ROOT%\.env"
set "XML_SRC=%PROJECT_ROOT%\settings.xml"

if not exist "%ENV_SRC%" if not exist "%XML_SRC%" (
    echo No settings found. Run: Makefile.bat xml and/or Makefile.bat env
    exit /b 1
)
if not exist "%ENV_SRC%" (
    echo .env not found — copying example for APP_BIN detection
    copy /Y "%PROJECT_ROOT%\settings\.env.example" "%ENV_SRC%" >nul
)
if not exist "%XML_SRC%" (
    echo settings.xml not found — copying example
    copy /Y "%PROJECT_ROOT%\settings\settings.xml.example" "%XML_SRC%" >nul
)

set "APP_BIN="
for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%ENV_SRC%") do (
    if /I "%%A"=="APP_BIN" set "APP_BIN=%%B"
)

if /I not "!APP_BIN!"=="service" if /I not "!APP_BIN!"=="binary" (
    echo APP_BIN must be "service" or "binary", got: "!APP_BIN!"
    exit /b 1
)

if not exist "%OUT_DIR%" mkdir "%OUT_DIR%"
del /q "%OUT_DIR%\service_*.bat" 2>nul
if exist "%OUT_DIR%\scripts" rmdir /s /q "%OUT_DIR%\scripts"

set "BUILD_VERSION="
for /f "usebackq delims=" %%V in (`call "%SCRIPTS_DIR%version.bat" "%~1"`) do set "BUILD_VERSION=%%V"
if "!BUILD_VERSION!"=="" set "BUILD_VERSION=snapshot"

cd /d "%PROJECT_ROOT%"
if /I "!APP_BIN!"=="service" (
    go build -tags service -ldflags "-X github.com/fufikcfg/scheduler/internal/transport/cli.Version=!BUILD_VERSION!" -o "%OUT_BIN%" "%PROJECT_ROOT%\cmd\schedulerapp"
) else (
    go build -ldflags "-X github.com/fufikcfg/scheduler/internal/transport/cli.Version=!BUILD_VERSION!" -o "%OUT_BIN%" "%PROJECT_ROOT%\cmd\schedulerapp"
)
if errorlevel 1 exit /b 1

copy /Y "%ENV_SRC%" "%OUT_DIR%\.env" >nul
if errorlevel 1 exit /b 1
copy /Y "%XML_SRC%" "%OUT_DIR%\settings.xml" >nul
if errorlevel 1 exit /b 1

if /I "!APP_BIN!"=="service" (
    mkdir "%OUT_DIR%\scripts"
    copy /Y "%SCRIPTS_DIR%service_install.bat" "%OUT_DIR%\scripts\" >nul
    if errorlevel 1 exit /b 1
    copy /Y "%SCRIPTS_DIR%service_uninstall.bat" "%OUT_DIR%\scripts\" >nul
    if errorlevel 1 exit /b 1
    copy /Y "%SCRIPTS_DIR%service_start.bat" "%OUT_DIR%\scripts\" >nul
    if errorlevel 1 exit /b 1
    copy /Y "%SCRIPTS_DIR%service_stop.bat" "%OUT_DIR%\scripts\" >nul
    if errorlevel 1 exit /b 1
    echo Copied service scripts to %OUT_DIR%\scripts
)

echo Built %OUT_BIN% ^(mode: !APP_BIN!, version: !BUILD_VERSION!^)
echo Copied %OUT_DIR%\.env
echo Copied %OUT_DIR%\settings.xml
exit /b 0
