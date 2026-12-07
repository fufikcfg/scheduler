@echo off
setlocal EnableExtensions EnableDelayedExpansion

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

set "VERSION=%~1"
if not defined VERSION set "VERSION=snapshot"
set "RESOURCE_VERSION=!VERSION!"
if /I "!RESOURCE_VERSION:~0,1!"=="v" set "RESOURCE_VERSION=!RESOURCE_VERSION:~1!"

cd /d "%PROJECT_ROOT%"
go tool goversioninfo -64 ^
    -o "%PROJECT_ROOT%\cmd\schedulerapp\resource_windows_amd64.syso" ^
    -file-version "!RESOURCE_VERSION!" ^
    -product-version "!RESOURCE_VERSION!" ^
    "%PROJECT_ROOT%\versioninfo.json"
if errorlevel 1 exit /b 1

exit /b 0
