@echo off
setlocal EnableExtensions EnableDelayedExpansion

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

if exist "%PROJECT_ROOT%\.env" (
    for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%PROJECT_ROOT%\.env") do (
        if not "%%A"=="" set "%%A=%%B"
    )
)

cd /d "%PROJECT_ROOT%"

if "%~1"=="" (
    set "MIGRATE_ARGS=up"
) else (
    set "MIGRATE_ARGS=%*"
)

if /I "!APP_BIN!"=="service" (
    go run -tags service "%PROJECT_ROOT%\cmd\schedulerapp" migrate %MIGRATE_ARGS%
) else (
    go run "%PROJECT_ROOT%\cmd\schedulerapp" migrate %MIGRATE_ARGS%
)
exit /b %ERRORLEVEL%
