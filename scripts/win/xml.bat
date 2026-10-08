@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

copy /Y "%PROJECT_ROOT%\settings\settings.xml.example" "%PROJECT_ROOT%\settings.xml" >nul
if errorlevel 1 exit /b 1

echo settings.xml copied from settings\settings.xml.example
exit /b 0
