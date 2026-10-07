@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"

cd /d "%PROJECT_ROOT%"

if not exist "%PROJECT_ROOT%\.env" (
    echo .env not exits in %PROJECT_ROOT%
    exit /b 1
)

for /f "usebackq eol=# tokens=1,* delims==" %%A in ("%PROJECT_ROOT%\.env") do (
    if not "%%A"=="" set "%%A=%%B"
)

if "%DB_HOST%"=="" (
    echo DB_HOST not exits in .env
    exit /b 1
)
if "%DB_USER%"=="" (
    echo DB_USER not exits in .env
    exit /b 1
)
if "%DB_PASSWORD%"=="" (
    echo DB_PASSWORD not exits in .env
    exit /b 1
)
if "%DB_NAME%"=="" (
    echo DB_NAME not exits in .env
    exit /b 1
)
if "%DB_PORT%"=="" (
    echo DB_PORT not exits in .env
    exit /b 1
)

goose -dir migrations postgres "host=%DB_HOST% user=%DB_USER% password=%DB_PASSWORD% dbname=%DB_NAME% port=%DB_PORT% sslmode=disable" up
exit /b %ERRORLEVEL%
