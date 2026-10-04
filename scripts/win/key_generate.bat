@echo off
setlocal EnableExtensions

set "PROJECT_ROOT=%~dp0..\.."
for %%I in ("%PROJECT_ROOT%") do set "PROJECT_ROOT=%%~fI"
set "ENV_FILE=%PROJECT_ROOT%\.env"

powershell -NoProfile -Command "$path=$env:ENV_FILE; $rng=[Security.Cryptography.RandomNumberGenerator]::Create(); $bytes=New-Object byte[] 32; $rng.GetBytes($bytes); $hex=-join ($bytes | ForEach-Object { $_.ToString('x2') }); $line='APP_KEY='+$hex; if (-not (Test-Path -LiteralPath $path)) { New-Item -ItemType File -Path $path | Out-Null }; $lines=@(); if ((Get-Item -LiteralPath $path).Length -gt 0) { $lines=@(Get-Content -LiteralPath $path) }; $found=$false; $result=@(foreach ($item in $lines) { if ($item -like 'APP_KEY=*') { $found=$true; $line } else { $item } }); if (-not $found) { $result += $line }; Set-Content -LiteralPath $path -Value $result -Encoding ascii; Write-Output ('updated ' + $path)"
if errorlevel 1 exit /b 1

echo APP_KEY updated in %ENV_FILE%
exit /b 0
