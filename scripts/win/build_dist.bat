@echo off
setlocal EnableExtensions EnableDelayedExpansion

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"
set "SCRIPTS_DIR=%~dp0"

set "VERSION="
for /f "usebackq delims=" %%V in (`call "%SCRIPTS_DIR%version.bat" "%~1"`) do set "VERSION=%%V"
if "!VERSION!"=="" set "VERSION=snapshot"
set "STORAGE_SELECT=%~2"
if not defined STORAGE_SELECT set "STORAGE_SELECT=!STORAGE!"

set "ENV_SRC=%PROJECT_ROOT%\.env"
set "XML_SRC=%PROJECT_ROOT%\settings.xml"
if not exist "%ENV_SRC%" if not exist "%XML_SRC%" (
    echo No settings found. Run: Makefile.bat xml and/or Makefile.bat env
    exit /b 1
)

if exist "%ENV_SRC%" (
    for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%ENV_SRC%") do (
        if /I "%%A"=="APP_BIN" set "APP_BIN=%%B"
    )
)
if not defined APP_BIN if exist "%XML_SRC%" (
    for /f "tokens=*" %%L in ('findstr /C:"<APP_BIN>" "%XML_SRC%"') do (
        if not defined APP_BIN (
            for /f "tokens=2 delims=<>" %%A in ("%%L") do set "APP_BIN=%%A"
        )
    )
)

if /I not "!APP_BIN!"=="service" if /I not "!APP_BIN!"=="binary" (
    echo APP_BIN must be "service" or "binary", got: "!APP_BIN!"
    exit /b 1
)

set "OUT_DIR=%PROJECT_ROOT%\dist\%VERSION%"
set "OUT_BIN=%OUT_DIR%\scheduler.exe"

if not exist "%OUT_DIR%" mkdir "%OUT_DIR%"
del /q "%OUT_DIR%\service_*.bat" 2>nul
if exist "%OUT_DIR%\scripts" rmdir /s /q "%OUT_DIR%\scripts"

cd /d "%PROJECT_ROOT%"
set "RESOURCE_SYSO=%PROJECT_ROOT%\cmd\schedulerapp\resource_windows_amd64.syso"
call "%SCRIPTS_DIR%versioninfo.bat" "!VERSION!"
if errorlevel 1 (
    del /q "%RESOURCE_SYSO%" 2>nul
    exit /b 1
)

if /I "!APP_BIN!"=="service" (
    go build -tags service -ldflags "-X github.com/fufikcfg/scheduler/internal/transport/cli.Version=!VERSION!" -o "%OUT_BIN%" "%PROJECT_ROOT%\cmd\schedulerapp"
) else (
    go build -ldflags "-X github.com/fufikcfg/scheduler/internal/transport/cli.Version=!VERSION!" -o "%OUT_BIN%" "%PROJECT_ROOT%\cmd\schedulerapp"
)
if errorlevel 1 (
    del /q "%RESOURCE_SYSO%" 2>nul
    exit /b 1
)
del /q "%RESOURCE_SYSO%" 2>nul

del /q "%OUT_DIR%\.env" "%OUT_DIR%\settings.xml" 2>nul
if exist "%ENV_SRC%" (
    copy /Y "%ENV_SRC%" "%OUT_DIR%\.env" >nul
    if errorlevel 1 exit /b 1
    echo Copied %OUT_DIR%\.env
)
if exist "%XML_SRC%" (
    copy /Y "%XML_SRC%" "%OUT_DIR%\settings.xml" >nul
    if errorlevel 1 exit /b 1
    echo Copied %OUT_DIR%\settings.xml
)

rem Повторная сборка не должна оставлять файлы от прежнего STORAGE-набора.
if exist "%OUT_DIR%\storage" rmdir /s /q "%OUT_DIR%\storage"
if not defined STORAGE_SELECT (
    echo Storage copy skipped ^(STORAGE is not set^)
    goto storage_done
)
if /I "!STORAGE_SELECT!"=="all" (
    xcopy /E /I /Y "%PROJECT_ROOT%\storage" "%OUT_DIR%\storage\" >nul
    if errorlevel 1 exit /b 1
    echo Copied %OUT_DIR%\storage
    goto storage_done
)
for %%D in (!STORAGE_SELECT!) do (
    call :copy_storage_dir "%%D"
    if errorlevel 1 exit /b 1
)
goto storage_done

:storage_done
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

echo Built %OUT_BIN% ^(mode: !APP_BIN!, version: !VERSION!^)
exit /b 0

:copy_storage_dir
set "DIR=%~1"
if "!DIR:~-1!"=="/" set "DIR=!DIR:~0,-1!"
if not "!DIR!"=="!DIR:..=!" goto invalid_storage_dir
if not "!DIR!"=="!DIR:\=!" goto invalid_storage_dir
if "!DIR!"=="" goto invalid_storage_dir
if "!DIR!"=="." goto invalid_storage_dir
if "!DIR:~0,1!"=="/" goto invalid_storage_dir
if "!DIR:~1,1!"==":" goto invalid_storage_dir

set "DIR_WIN=!DIR:/=\!"
if not exist "%PROJECT_ROOT%\storage\!DIR_WIN!" (
    echo Storage subdirectory not found: %PROJECT_ROOT%\storage\!DIR_WIN!
    exit /b 1
)
set "DEST_DIR=%OUT_DIR%\storage\!DIR_WIN!"
if exist "!DEST_DIR!" rmdir /s /q "!DEST_DIR!"
for %%I in ("!DEST_DIR!") do set "DEST_PARENT=%%~dpI"
if not exist "!DEST_PARENT!" mkdir "!DEST_PARENT!"
xcopy /E /I /Y "%PROJECT_ROOT%\storage\!DIR_WIN!" "!DEST_DIR!\" >nul
if errorlevel 1 exit /b 1
echo Copied storage subdirectory: !DIR!
exit /b 0

:invalid_storage_dir
echo Invalid storage subdirectory: "!DIR!" ^(expected relative paths like scripts/py^)
exit /b 1
