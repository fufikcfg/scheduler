@echo off
setlocal EnableExtensions

cd /d "%~dp0"

if "%~1"=="" goto usage

if /I "%~1"=="xml" goto xml
if /I "%~1"=="env" goto env
if /I "%~1"=="bat" goto env
if /I "%~1"=="key-generate-xml" goto key_generate_xml
if /I "%~1"=="key-generate-env" goto key_generate_env
if /I "%~1"=="key-generate-bat" goto key_generate_env
if /I "%~1"=="key-generate" goto key_generate_env

if not exist ".env" if not exist "settings.xml" (
    if /I not "%~1"=="build" if /I not "%~1"=="build-dist" if /I not "%~1"=="test" if /I not "%~1"=="lint" if /I not "%~1"=="fmt" if /I not "%~1"=="xml" if /I not "%~1"=="env" if /I not "%~1"=="bat" if /I not "%~1"=="create-migration" (
        echo No settings found. Run: Makefile.bat xml  and/or  Makefile.bat env
        exit /b 1
    )
)

if exist ".env" (
    for /f "usebackq eol=# tokens=1,* delims==" %%A in (".env") do (
        if not "%%A"=="" set "%%A=%%B"
    )
)

if /I "%~1"=="run" goto run
if /I "%~1"=="migrate" goto migrate
if /I "%~1"=="create-migration" goto create_migration
if /I "%~1"=="seed" goto seed
if /I "%~1"=="seed-adhoc" goto seed_adhoc
if /I "%~1"=="test" goto test
if /I "%~1"=="lint" goto lint
if /I "%~1"=="fmt" goto fmt
if /I "%~1"=="build" goto build
if /I "%~1"=="build-dist" goto build_dist
if /I "%~1"=="service-install" goto service_install
if /I "%~1"=="service-uninstall" goto service_uninstall
if /I "%~1"=="service-start" goto service_start
if /I "%~1"=="service-stop" goto service_stop

echo Unknown command: %~1
goto usage

:xml
call "%~dp0scripts\win\xml.bat"
exit /b %ERRORLEVEL%

:env
call "%~dp0scripts\win\env.bat"
exit /b %ERRORLEVEL%

:key_generate_xml
call "%~dp0scripts\win\key_generate_xml.bat"
exit /b %ERRORLEVEL%

:key_generate_env
call "%~dp0scripts\win\key_generate_env.bat"
exit /b %ERRORLEVEL%

:run
call "%~dp0scripts\win\run.bat"
exit /b %ERRORLEVEL%

:migrate
call "%~dp0scripts\win\migrate.bat"
exit /b %ERRORLEVEL%

:create_migration
call "%~dp0scripts\win\create_migration.bat" %~2
exit /b %ERRORLEVEL%

:seed
call "%~dp0scripts\win\seed.bat"
exit /b %ERRORLEVEL%

:seed_adhoc
if /I "%APP_BIN%"=="service" (
    go run -tags service "%~dp0cmd\schedulerapp" seed:adhoc %~2
) else (
    go run "%~dp0cmd\schedulerapp" seed:adhoc %~2
)
exit /b %ERRORLEVEL%

:test
go test ./...
exit /b %ERRORLEVEL%

:lint
for /f "delims=" %%G in ('go env GOPATH') do set "LINTER=%%G\bin\golangci-lint.exe"
"%LINTER%" run ./...
exit /b %ERRORLEVEL%

:fmt
go fmt ./...
exit /b %ERRORLEVEL%

:build
call "%~dp0scripts\win\build.bat"
exit /b %ERRORLEVEL%

:build_dist
call "%~dp0scripts\win\build_dist.bat" %~2
exit /b %ERRORLEVEL%

:service_install
if /I not "%APP_BIN%"=="service" (
    echo APP_BIN must be "service" for this command
    exit /b 1
)
if not exist "%~dp0bin\scripts\service_install.bat" call "%~dp0scripts\win\build.bat"
if errorlevel 1 exit /b 1
call "%~dp0bin\scripts\service_install.bat"
exit /b %ERRORLEVEL%

:service_uninstall
if not exist "%~dp0bin\scripts\service_uninstall.bat" (
    echo Run: Makefile.bat build with APP_BIN=service
    exit /b 1
)
call "%~dp0bin\scripts\service_uninstall.bat"
exit /b %ERRORLEVEL%

:service_start
if not exist "%~dp0bin\scripts\service_start.bat" (
    echo Run: Makefile.bat build with APP_BIN=service
    exit /b 1
)
call "%~dp0bin\scripts\service_start.bat"
exit /b %ERRORLEVEL%

:service_stop
if not exist "%~dp0bin\scripts\service_stop.bat" (
    echo Run: Makefile.bat build with APP_BIN=service
    exit /b 1
)
call "%~dp0bin\scripts\service_stop.bat"
exit /b %ERRORLEVEL%

:usage
echo Usage: Makefile.bat ^<xml^|env^|key-generate-xml^|key-generate-env^|migrate^|create-migration^|seed^|seed-adhoc^|test^|lint^|fmt^|run^|build^|build-dist^|service-install^|service-uninstall^|service-start^|service-stop^> [name]
exit /b 1
