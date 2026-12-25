# Developer build only. No Go or NSIS installation is required on the printing computers.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:GOOS='windows'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'
go build -trimpath -ldflags '-s -w' -o dist/printaudit.exe .
if ($LASTEXITCODE -ne 0) { throw 'Console build failed' }
go build -trimpath -ldflags '-s -w -H=windowsgui' -o dist/printauditw.exe .
if ($LASTEXITCODE -ne 0) { throw 'GUI build failed' }
$nsis = Get-Command makensis.exe -ErrorAction SilentlyContinue
if ($nsis) { $compiler=$nsis.Source } else { $compiler=Join-Path ${env:ProgramFiles(x86)} 'NSIS\makensis.exe' }
if (!(Test-Path $compiler)) { throw 'Install NSIS first' }
& $compiler setup.nsi
if ($LASTEXITCODE -ne 0) { throw 'NSIS build failed' }
