@echo off
rem Печатает версию, которую нужно вшить в бинарник (cli.Version через -ldflags -X).
rem Приоритет:
rem   1) аргумент скрипта или переменная окружения VERSION;
rem   2) первая версия из CHANGELOG.md (Keep a Changelog: "## [1.2.3]");
rem   3) первая semver-подобная строка из changelog.txt (текущий формат);
rem   4) "snapshot".
setlocal EnableExtensions EnableDelayedExpansion

set "ROOT=%~dp0..\.."
for %%I in ("%ROOT%") do set "ROOT=%%~fI"

set "V=%~1"
if not "!V!"=="" goto print
if defined VERSION (
    set "V=!VERSION!"
    goto print
)

if exist "%ROOT%\CHANGELOG.md" (
    for /f "usebackq delims=" %%L in (`findstr /R /C:"^## \[[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*" "%ROOT%\CHANGELOG.md"`) do (
        set "LINE=%%L"
        goto md
    )
)
goto txt

:md
rem LINE выглядит как "## [1.2.3] - 2026-01-01"
set "LINE=!LINE:## [=!"
for /f "delims=]" %%V in ("!LINE!") do set "V=%%V"
goto print

:txt
if exist "%ROOT%\changelog.txt" (
    for /f "usebackq delims=" %%L in (`findstr /R "^[0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*" "%ROOT%\changelog.txt"`) do (
        set "V=%%L"
        goto print
    )
)
set "V=snapshot"

:print
echo(!V!
