@echo off
rem Создаёт файл миграции internal\migrations\<timestamp>_<name>.sql с goose-заготовкой.
rem
rem Использование:
rem   create_migration.bat <name>          (name: a-z, 0-9, _)
rem   Makefile.bat create-migration create_name_table
setlocal EnableExtensions

set "SCRIPTS_DIR=%~dp0"
for %%I in ("%SCRIPTS_DIR%..\..") do set "MIGRATIONS_DIR=%%~fI\internal\migrations"

set "NAME=%~1"
if "%NAME%"=="" (
    echo usage: create_migration.bat ^<name^> ^(example: create_migration.bat create_name_table^)
    exit /b 2
)

echo %NAME%| findstr /R /C:"^[a-z0-9_][a-z0-9_]*$" >nul
if errorlevel 1 (
    echo invalid name: %NAME% ^(allowed: a-z, 0-9, _^)
    exit /b 2
)

if exist "%MIGRATIONS_DIR%\*_%NAME%.sql" (
    echo migration already exists: %MIGRATIONS_DIR%\*_%NAME%.sql
    exit /b 1
)

rem goose не принимает две миграции с одной версией: ждём свободный timestamp
:next_ts
for /f %%T in ('powershell -NoProfile -Command "[DateTime]::UtcNow.ToString('yyyyMMddHHmmss')"') do set "TS=%%T"
if exist "%MIGRATIONS_DIR%\%TS%_*.sql" (
    powershell -NoProfile -Command "Start-Sleep -Milliseconds 1100" >nul
    goto next_ts
)
set "FILE=%MIGRATIONS_DIR%\%TS%_%NAME%.sql"

(
    echo -- +goose Up
    echo.
    echo.
    echo -- +goose Down
    echo.
) > "%FILE%"

echo created %FILE%
exit /b 0
