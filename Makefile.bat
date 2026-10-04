@echo off
setlocal EnableExtensions

cd /d "%~dp0"

if "%~1"=="" goto usage
if /I "%~1"=="env" goto env
if not exist ".env" (
    echo .env not found. Run: Makefile.bat env
    exit /b 1
)

for /f "usebackq eol=# tokens=1,* delims==" %%A in (".env") do (
    if not "%%A"=="" set "%%A=%%B"
)

if /I "%~1"=="run" goto run
if /I "%~1"=="key-generate" goto key_generate
if /I "%~1"=="sqlite" goto sqlite
if /I "%~1"=="migrate" goto migrate

echo Unknown command: %~1
goto usage

:env
call "%~dp0scripts\win\env.bat"
exit /b %ERRORLEVEL%

:run
call "%~dp0scripts\win\run.bat"
exit /b %ERRORLEVEL%

:key_generate
call "%~dp0scripts\win\key_generate.bat"
exit /b %ERRORLEVEL%

:sqlite
call "%~dp0scripts\win\sqlite.bat"
exit /b %ERRORLEVEL%

:migrate
call "%~dp0scripts\win\migrate.bat"
exit /b %ERRORLEVEL%

:usage
echo Usage: Makefile.bat ^<env^|key-generate^|sqlite^|migrate^|run^>
exit /b 1
