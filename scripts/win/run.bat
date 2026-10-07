@echo off
setlocal EnableExtensions EnableDelayedExpansion

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

if exist "%PROJECT_ROOT%\.env" (
    for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%PROJECT_ROOT%\.env") do (
        if not "%%A"=="" set "%%A=%%B"
    )
)

set "LOGGER_PATH=%PROJECT_ROOT%\out\runtime"
cd /d "%PROJECT_ROOT%"

go mod tidy
if errorlevel 1 exit /b 1

if /I "!APP_BIN!"=="service" (
    echo Running cmd\schedulerapp ^(mode: service^)
    go run -tags service "%PROJECT_ROOT%\cmd\schedulerapp"
) else (
    echo Running cmd\schedulerapp ^(mode: binary^)
    go run "%PROJECT_ROOT%\cmd\schedulerapp"
)
exit /b %ERRORLEVEL%
