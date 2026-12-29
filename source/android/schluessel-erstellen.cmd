@echo off
rem Erzeugt einmalig den dauerhaften Android-Schluessel fuer itzStats. Doppelklick genuegt.
rem Schluessel und Passwort bleiben auf diesem PC. Das Skript laedt nichts hoch.
setlocal
set "ITZ_SELF=%~f0"
rem Beim Start aus PowerShell 7 wuerden sonst deren unpassende Module geladen.
set "PSModulePath="
powershell -NoProfile -ExecutionPolicy Bypass -Command "$t = Get-Content -Raw -Encoding UTF8 -LiteralPath $env:ITZ_SELF; & ([scriptblock]::Create(($t -split ('#' + 'POWERSHELL#'), 2)[1]))"
set "ITZ_CODE=%errorlevel%"
if not "%ITZ_CODE%"=="0" echo Es wurde kein vollstaendiger Schluessel eingerichtet.
if not defined ITZ_TEST_DIR pause
exit /b %ITZ_CODE%
#POWERSHELL#
$ErrorActionPreference = 'Stop'
$test = $env:ITZ_TEST_DIR
$folder = if ($test) { $test } else { Join-Path ([Environment]::GetFolderPath('MyDocuments')) 'itzStats-Android-Schluessel' }
$file = Join-Path $folder 'itzstats-android.p12'

try {
    if (Test-Path -LiteralPath $file) {
        throw "Es gibt schon einen Schlüssel: $file`nEr wird nicht überschrieben. Brich hier ab und frag im Zweifel nach."
    }
    New-Item -ItemType Directory -Force -Path $folder | Out-Null

    # 40 zufällige Zeichen aus dem Zufallsgenerator des Systems.
    $chars = 'abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789'
    $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
    $byte = New-Object byte[] 1
    $password = ''
    while ($password.Length -lt 40) {
        $rng.GetBytes($byte)
        if ($byte[0] -lt 4 * $chars.Length) { $password += $chars[$byte[0] % $chars.Length] }
    }

    Write-Host 'Schlüssel wird erzeugt ...'
    $cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=itzStats' -FriendlyName 'itzstats' `
        -KeyAlgorithm RSA -KeyLength 4096 -HashAlgorithm SHA256 -KeyExportPolicy Exportable `
        -KeyUsage DigitalSignature -NotAfter (Get-Date).AddYears(50) -CertStoreLocation 'Cert:\CurrentUser\My'
    try {
        $secure = ConvertTo-SecureString $password -AsPlainText -Force
        Export-PfxCertificate -Cert $cert -FilePath $file -Password $secure -ChainOption EndEntityCertOnly | Out-Null
    } finally {
        # Nur die Datei bleibt übrig, nichts im Zertifikatspeicher von Windows.
        Remove-Item -LiteralPath $cert.PSPath -DeleteKey
    }
    $value = [Convert]::ToBase64String([IO.File]::ReadAllBytes($file))
    if ($test) {
        [IO.File]::WriteAllText((Join-Path $folder 'password.txt'), $password)
        [IO.File]::WriteAllText((Join-Path $folder 'base64.txt'), $value)
        exit 0
    }

    $page = 'https://github.com/Wambo-20/itzstats/settings/secrets/actions/new'
    Write-Host "`nFertig. Jetzt drei kurze Schritte. Gib nichts davon in einem Chat ein." -ForegroundColor Green

    Set-Clipboard $password
    Write-Host "`nSCHRITT 1: Sicherung" -ForegroundColor Cyan
    Write-Host 'Das Passwort ist in der Zwischenablage. Speichere es in deinem Passwortmanager.'
    Write-Host "Lege diese Datei dazu oder auf einen USB-Stick: $file"
    Start-Process explorer.exe "/select,`"$file`""
    Read-Host 'Gespeichert? Dann Enter drücken'

    Set-Clipboard $value
    Start-Process $page
    Write-Host "`nSCHRITT 2: Schlüssel bei GitHub" -ForegroundColor Cyan
    Write-Host 'Im Browser bei Name eintippen:   ANDROID_KEYSTORE_BASE64'
    Write-Host 'Bei Secret einfügen (Strg+V), dann auf "Add secret" klicken.'
    Read-Host 'Erledigt? Dann Enter drücken'

    Set-Clipboard $password
    Start-Process $page
    Write-Host "`nSCHRITT 3: Passwort bei GitHub" -ForegroundColor Cyan
    Write-Host 'Im Browser bei Name eintippen:   ANDROID_KEYSTORE_PASSWORD'
    Write-Host 'Bei Secret einfügen (Strg+V), dann auf "Add secret" klicken.'
    Read-Host 'Erledigt? Dann Enter drücken'

    Set-Clipboard ' '
    Write-Host "`nGeschafft. Bewahre Datei und Passwort dauerhaft auf." -ForegroundColor Green
    Write-Host 'Ohne sie lassen sich installierte Android-Apps nicht mehr aktualisieren.'
    exit 0
} catch {
    Write-Host "`n$($_.Exception.Message)" -ForegroundColor Red
    exit 1
}
