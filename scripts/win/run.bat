@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

echo Running %PROJECT_ROOT%\cmd\schedulerapp\main.go

if exist "%PROJECT_ROOT%\.env" (
    for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%PROJECT_ROOT%\.env") do (
        if not "%%A"=="" set "%%A=%%B"
    )
)

set "LOGGER_PATH=%PROJECT_ROOT%\out\runtime"
cd /d "%PROJECT_ROOT%"

go mod tidy
if errorlevel 1 exit /b 1

go run "%PROJECT_ROOT%\cmd\schedulerapp\main.go"
exit /b %ERRORLEVEL%
