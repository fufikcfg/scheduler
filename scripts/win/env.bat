@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

copy /Y "%PROJECT_ROOT%\settings\.env.example" "%PROJECT_ROOT%\.env" >nul
if errorlevel 1 exit /b 1

echo .env copied from settings\.env.example
exit /b 0
