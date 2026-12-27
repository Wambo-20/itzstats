@echo off
setlocal
set "ITZ_HUB_FOLDER=%~dp0"
powershell.exe -NoProfile -Command "$ErrorActionPreference='Stop'; $d=$env:ITZ_HUB_FOLDER; $image=Join-Path $d 'itzStats-Hub.img.xz'; if (!(Test-Path -LiteralPath $image)) { throw 'Image fehlt. ZIP vollstaendig entpacken.' }; $j=Get-Content -Raw -Encoding UTF8 (Join-Path $d 'imager-template.json') | ConvertFrom-Json; $j.os_list[0].url=([System.Uri]::new($image)).AbsoluteUri; $p=Join-Path $d 'itzStats-Hub.rpi-imager-manifest'; [IO.File]::WriteAllText($p,($j | ConvertTo-Json -Depth 100),[Text.UTF8Encoding]::new($false)); try { Start-Process -FilePath $p } catch { Write-Host ('Imager 2.x installieren, dann diese Datei oeffnen: '+$p); exit 1 }"
if errorlevel 1 (
  echo.
  echo Falls Imager fehlt: https://www.raspberrypi.com/software/
  pause
)
