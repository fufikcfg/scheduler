@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

if not exist "%PROJECT_ROOT%\storage" mkdir "%PROJECT_ROOT%\storage"

cd /d "%PROJECT_ROOT%"
goose -dir migrations sqlite3 ".\storage\scheduler.db" up
exit /b %ERRORLEVEL%
