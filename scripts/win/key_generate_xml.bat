@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"
set "XML_FILE=%PROJECT_ROOT%\settings.xml"

if not exist "%XML_FILE%" (
    echo settings.xml not found. Run: Makefile.bat xml
    exit /b 1
)

powershell -NoProfile -Command ^
  "$path=$env:XML_FILE;" ^
  "$rng=[Security.Cryptography.RandomNumberGenerator]::Create();" ^
  "$bytes=New-Object byte[] 32; $rng.GetBytes($bytes);" ^
  "$hex=-join ($bytes | ForEach-Object { $_.ToString('x2') });" ^
  "$xml=[xml](Get-Content -LiteralPath $path -Raw);" ^
  "$nodes=$xml.SelectNodes('//*[local-name()=\"APP_KEY\"]');" ^
  "if ($nodes.Count -eq 0) { Write-Error 'APP_KEY node not found'; exit 1 };" ^
  "foreach ($n in $nodes) { $n.InnerText=$hex };" ^
  "$xml.Save($path);" ^
  "Write-Output ('updated ' + $path)"
if errorlevel 1 exit /b 1

echo APP_KEY updated in %XML_FILE%
exit /b 0
