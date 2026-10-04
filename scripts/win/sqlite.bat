@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"
set "ENV_FILE=%PROJECT_ROOT%\.env"

if not exist "%ENV_FILE%" (
    echo .env not exits in %PROJECT_ROOT%
    exit /b 1
)

for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%ENV_FILE%") do (
    if not "%%A"=="" set "%%A=%%B"
)

if "%DB_NAME%"=="" (
    echo DB_NAME not exits in .env
    exit /b 1
)

if not exist "%PROJECT_ROOT%\storage" mkdir "%PROJECT_ROOT%\storage"

set "DB_PATH=%PROJECT_ROOT%\storage\%DB_NAME%.db"
sqlite3 "%DB_PATH%" "VACUUM;"
if errorlevel 1 exit /b 1

echo SQLite create: %DB_PATH%
exit /b 0
